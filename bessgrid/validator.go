package bessgrid

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// VDEThreshold holds the published text and the first comparison in its transition field.
type VDEThreshold struct {
	Dimension, LowVoltage, Transition, MediumVoltage, ReferenceURL string
	Operator, Unit                                                 string
	Limit                                                          float64
}

// Reached evaluates a nonnegative, finite measurement in the threshold's stated unit.
func (t VDEThreshold) Reached(value float64, unit string) (bool, error) {
	if unit != t.Unit {
		return false, fmt.Errorf("%s requires %s, got %s", t.Dimension, t.Unit, unit)
	}
	switch strconv.FormatFloat(value, 'g', -1, 64) {
	case "NaN", "+Inf", "-Inf":
		return false, fmt.Errorf("measurement must be finite")
	}
	if value < 0 {
		return false, fmt.Errorf("measurement must be nonnegative")
	}
	switch t.Operator {
	case ">":
		return value > t.Limit, nil
	case ">=":
		return value >= t.Limit, nil
	default:
		return false, fmt.Errorf("unsupported comparison %q", t.Operator)
	}
}

// CountryGridRule records the framework and evidence boundary for one market.
type CountryGridRule struct {
	Code, Market, Framework, VerificationBoundary, ReferenceURL string
}

// CNClassification keeps the eight-digit codes and the source's wording about alternatives.
type CNClassification struct {
	EquipmentClass, CodeDescription, ADRStatus, EngineeringNote, ReferenceURL string
	Codes                                                                     []string
}

type row map[string]string

func readTable[T any](r io.Reader, key string, fields []string, convert func(row) (T, error)) ([]T, error) {
	reader := csv.NewReader(r)
	header, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("read CSV header: %w", err)
	}
	positions := make(map[string]int)
	for i, name := range header {
		name = strings.TrimSpace(strings.TrimPrefix(name, "\uFEFF"))
		if _, exists := positions[name]; exists {
			return nil, fmt.Errorf("duplicate CSV field %q", name)
		}
		positions[name] = i
	}
	for _, name := range fields {
		if _, exists := positions[name]; !exists {
			return nil, fmt.Errorf("missing CSV field %q", name)
		}
	}
	var results []T
	seen := make(map[string]bool)
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		line, _ := reader.FieldPos(0)
		values := make(row, len(fields))
		for _, name := range fields {
			value := strings.TrimSpace(record[positions[name]])
			if value == "" {
				return nil, fmt.Errorf("line %d: empty %s", line, name)
			}
			values[name] = value
		}
		if seen[values[key]] {
			return nil, fmt.Errorf("line %d: duplicate %s %q", line, key, values[key])
		}
		seen[values[key]] = true
		result, err := convert(values)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", line, err)
		}
		results = append(results, result)
	}
	if len(results) == 0 {
		return nil, fmt.Errorf("CSV contains no records")
	}
	return results, nil
}

// ParseVDEThresholds reads the VDE comparison matrix and extracts its numeric transition limits.
func ParseVDEThresholds(r io.Reader) ([]VDEThreshold, error) {
	fields := []string{"dimension", "vde_ar_n_4105_lv", "transition_threshold", "vde_ar_n_4110_mv_or_135kw", "reference_url"}
	return readTable(r, fields[0], fields, func(v row) (VDEThreshold, error) {
		t := VDEThreshold{Dimension: v[fields[0]], LowVoltage: v[fields[1]], Transition: v[fields[2]], MediumVoltage: v[fields[3]], ReferenceURL: v["reference_url"]}
		parts := strings.Fields(t.Transition)
		if len(parts) < 3 || (parts[0] != ">" && parts[0] != ">=") {
			return t, fmt.Errorf("invalid transition %q", t.Transition)
		}
		t.Operator, t.Unit = parts[0], parts[2]
		limit, err := strconv.ParseFloat(parts[1], 64)
		if err != nil || strings.Trim(parts[1], "0123456789.") != "" || limit <= 0 {
			return t, fmt.Errorf("invalid limit %q", parts[1])
		}
		switch t.Unit {
		case "A", "kW", "kVA":
		default:
			return t, fmt.Errorf("unknown threshold unit %q", t.Unit)
		}
		t.Limit = limit
		return t, nil
	})
}

// ParseCountryGridRules reads one rule per two-letter market code.
func ParseCountryGridRules(r io.Reader) ([]CountryGridRule, error) {
	fields := []string{"country_code", "market", "governing_framework", "verification_boundary", "reference_url"}
	return readTable(r, fields[0], fields, func(v row) (CountryGridRule, error) {
		code := v[fields[0]]
		if len(code) != 2 || strings.Trim(code, "ABCDEFGHIJKLMNOPQRSTUVWXYZ") != "" {
			return CountryGridRule{}, fmt.Errorf("invalid country code %q", code)
		}
		return CountryGridRule{Code: code, Market: v["market"], Framework: v["governing_framework"], VerificationBoundary: v["verification_boundary"], ReferenceURL: v["reference_url"]}, nil
	})
}

// ParseCN2026Classification reads CN alternatives and preserves the shipment-specific ADR notes.
func ParseCN2026Classification(r io.Reader) ([]CNClassification, error) {
	fields := []string{"equipment_class", "eu_cn_2026_hs_code", "adr_transport_status", "engineering_note", "reference_url"}
	return readTable(r, fields[0], fields, func(v row) (CNClassification, error) {
		c := CNClassification{EquipmentClass: v[fields[0]], CodeDescription: v[fields[1]], ADRStatus: v[fields[2]], EngineeringNote: v[fields[3]], ReferenceURL: v["reference_url"]}
		codes, _, _ := strings.Cut(c.CodeDescription, " (")
		for _, alternative := range strings.Split(codes, " or ") {
			groups := strings.Fields(alternative)
			digits := strings.Join(groups, "")
			if len(groups) != 3 || len(groups[0]) != 4 || len(groups[1]) != 2 || len(groups[2]) != 2 || strings.Trim(digits, "0123456789") != "" {
				return c, fmt.Errorf("invalid CN code %q", alternative)
			}
			c.Codes = append(c.Codes, digits)
		}
		return c, nil
	})
}
