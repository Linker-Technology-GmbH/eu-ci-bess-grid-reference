# European C&I BESS Grid Compliance Thresholds (DE / AT / CH / DK)

This technical manual documents statutory European grid-connection thresholds and cross-border compliance boundaries for commercial and industrial battery energy storage systems (`30 kW – 5 MWh`). All tabular values match the machine-readable `CC-BY-4.0` CSV tables in [`data/vde-4105-vs-4110-thresholds.csv`](https://linker-technology-gmbh.github.io/eu-ci-bess-grid-reference/data/vde-4105-vs-4110-thresholds.csv) and [`data/de-at-ch-dk-grid-rules.csv`](https://linker-technology-gmbh.github.io/eu-ci-bess-grid-reference/data/de-at-ch-dk-grid-rules.csv).

> **Live Authoritative Documentation on `de-linker.com`:**
>
> - [EU Grid Compliance Hub (EN)](https://de-linker.com/eu-grid-compliance/) · [EU-Netzkonformität (DE)](https://de-linker.com/de/eu-netzkonformitaet/)
> - [VDE-AR-N 4105 vs VDE-AR-N 4110 Thresholds (EN)](https://de-linker.com/eu-grid-compliance/vde-ar-n-4105-vs-4110/) · [Schwellenwerte & E.1–E.17 (DE)](https://de-linker.com/de/eu-netzkonformitaet/vde-ar-n-4105-vs-4110/)
> - [DE / AT / CH / DK Boundaries (EN)](https://de-linker.com/eu-grid-compliance/de-at-ch-dk-boundaries/) · [Abgrenzung (DE)](https://de-linker.com/de/eu-netzkonformitaet/de-at-ch-dk-abgrenzung/)

______________________________________________________________________

## 1. Germany: `VDE-AR-N 4105` (Low Voltage) vs `VDE-AR-N 4110` (Medium Voltage / `>= 135 kW`)

German distribution system operators (DSOs / `VNB`) evaluate **connection voltage**, **cumulative installed active power (kW)**, **cumulative inverter apparent power (kVA)**, **continuous phase current (A)**, and **agreed export power** independently. Crossing any single limit changes switchgear, metering hardware, or certification evidence—even when nominal battery capacity remains identical.

| Engineering Dimension           | `VDE-AR-N 4105` (Low Voltage)                                           | Hard German Transition Threshold                                                                      | `VDE-AR-N 4110` (Medium Voltage / `>= 135 kW`)                                                      | Authoritative Reference                                                             |
| ------------------------------- | ----------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------- |
| **`single_phase_unbalance`**    | `<= 4.6 kVA` (`20 A`) max per single-phase inverter                     | `> 4.6 kVA` requires symmetric three-phase inverter                                                   | Strictly balanced three-phase operation                                                             | [VDE 4105 vs 4110](https://de-linker.com/eu-grid-compliance/vde-ar-n-4105-vs-4110/) |
| **`grid_protection_na_schutz`** | Integrated internal NS switch valid up to `<= 30 kVA` cumulative AC     | `> 30 kVA` mandates external central `zNAS` + dual series contactors                                  | Full MV / 4110 protection relay and trip architecture                                               | [VDE 4105 vs 4110](https://de-linker.com/eu-grid-compliance/vde-ar-n-4105-vs-4110/) |
| **`metering_architecture`**     | Direct-connected meter up to `<= 44 A` continuous (`~30.5 kVA @ 400 V`) | `> 44 A` continuous mandates semi-indirect CT cabinet (`Wandlermessung`)                              | MV metering / 15-min four-quadrant RLM (`> 100000 kWh/yr`)                                          | [VDE 4105 vs 4110](https://de-linker.com/eu-grid-compliance/vde-ar-n-4105-vs-4110/) |
| **`plant_certification_forms`** | `E.1/E.2/E.3` + `E.4/E.6/E.7` via `ZEREZ-ID` + `E.8` commissioning      | `>= 135 kW` check `NELEV Sec 2(4)` simplified conditions (up to `270 kW` export / `500 kW` installed) | `E.13` unit cert + `E.14` `EZA-Regler` component cert + `E.15` accredited plant cert where required | [VDE 4105 vs 4110](https://de-linker.com/eu-grid-compliance/vde-ar-n-4105-vs-4110/) |

### Key German Statutory Notes (`ZEREZ-ID`, `§ 2(4) NELEV`, `§ 14a EnWG`)

1. **`30 kVA` vs `44 A` Cumulative Aggregation**:
1. External central grid-and-plant protection (`zNAS`) with redundant series contactors is triggered above **`30 kVA` cumulative apparent power** at the point of common coupling.
1. Direct metering under `VDE-AR-N 4100` ends at **`44 A` continuous current** (`~30.5 kVA` at `400 V` three-phase), above which a semi-indirect current-transformer cabinet (`Wandlermessung`) is mandatory.
1. **`ZEREZ-ID` Unit Certificate Verification**:
1. German DSOs validate unit certificates (`Einheitenzertifikate`, `E.4`) and component certificates (`E.6` / `E.7`) against the central `ZEREZ` registry. Confirm active `ZEREZ-ID` entries for the exact inverter/all-in-one SKU and firmware revision before ordering switchgear.
1. **`>= 135 kW` & `§ 2(4) NELEV` Simplified Type B Route**:
1. Plants at or above `135 kW` enter `VDE-AR-N 4110` Type B requirements unless `§ 2(4) NELEV` simplified conditions apply (up to `270 kW` agreed export and `500 kW` cumulative installed active power, subject to local DSO short-circuit and voltage checks).
1. **`§ 14a EnWG` Controllable Consumption**:
1. Commercial battery storage systems capable of grid charging above `4.2 kW` fall under `§ 14a EnWG` DSO dimmability and telemetry rules (`Steuerbox` / EMS interface).

______________________________________________________________________

## 2. Cross-Border Boundaries: Germany (`DE`), Austria (`AT`), Switzerland (`CH`), Denmark (`DK`)

National certificates from Germany (`VDE-AR-N 4105` / `4110`) do not automatically satisfy grid-connection filings in neighboring DACH and Nordic markets.

| `country_code` | Market      | Governing Technical Framework                                              | Critical Verification Boundary                                                                                                | Reference URL                                                                              |
| -------------- | ----------- | -------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------ |
| **`DE`**       | Germany     | `VDE-AR-N 4105` / `VDE-AR-N 4110` / `VDE-AR-N 4100` / `EnWG 14a` / `NELEV` | Verify active `ZEREZ-ID`, cumulative `kW`, `kVA`, `44 A` metering current, and `NELEV` route per project                      | [DE/AT/CH/DK Boundaries](https://de-linker.com/eu-grid-compliance/de-at-ch-dk-boundaries/) |
| **`AT`**       | Austria     | `TOR Erzeuger Type A v1.4 (< 250 kW, < 110 kV)` / `OVE R 25`               | `VDE 4105` alone requires supplementary `OVE R 25` `Q(U)/P(U)`, `Anhang A3` proof, and `Oesterreichs Energie` whitelist check | [DE/AT/CH/DK Boundaries](https://de-linker.com/eu-grid-compliance/de-at-ch-dk-boundaries/) |
| **`CH`**       | Switzerland | `VSE/AES NA/EEA-NE7 - CH 2025`                                             | Swiss installation authorization, customs clearance, VAT, and `INOBAT` battery recovery apply separately from EU rules        | [DE/AT/CH/DK Boundaries](https://de-linker.com/eu-grid-compliance/de-at-ch-dk-boundaries/) |
| **`DK`**       | Denmark     | `Energinet TR 3.2.1 / TR 3.3.1 & GPD Positivliste`                         | Base `EN 50549-1` does not equal `GPD Positivliste` listing; confirm exact SKU and firmware with local DSO                    | [DE/AT/CH/DK Boundaries](https://de-linker.com/eu-grid-compliance/de-at-ch-dk-boundaries/) |

______________________________________________________________________

## 3. Pre-Engineering Verification Checklist

1. Aggregate existing and planned inverters/PCS separately by **active power (kW)** and **apparent power (kVA)** at the grid connection point.
1. Check continuous phase current against the **`44 A`** direct-metering threshold before finalizing meter cabinet design.
1. Confirm national grid-code evidence (`ZEREZ-ID`, `Oesterreichs Energie` whitelist + `OVE R 25`, `VSE NA/EEA-NE7`, or `Energinet GPD Positivliste`) for the **exact SKU and firmware revision**.
1. For `30 kW – 5 MWh` commercial system architectures or written B2B project quotations, contact `chester@de-linker.com` or visit [de-linker.com/solution/commercial-storage/](https://de-linker.com/solution/commercial-storage/).
