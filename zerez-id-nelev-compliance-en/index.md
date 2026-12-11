# ZEREZ-ID & NELEV § 4 Grid Compliance Verification Guide (Germany)

**Scope:** Germany LV / MV / HV (NELEV § 4, VDE-AR-N 4105 / 4110 / 4120 / 4130) | **Verified:** November 2026 (2026-11-29) | **Authoritative Hub:** [de-linker.com/eu-grid-compliance/zerez-id-nelev/](https://de-linker.com/eu-grid-compliance/zerez-id-nelev/) | **Printable Engineering Toolkit PDF (Suite 6):** [Download 2026 EN Compliance Guide](https://de-linker.com/downloads/engineering-toolkit/linker-eu-zerez-id-nelev-4-compliance-2026-en.pdf)

Mandatory NELEV § 4 Cutover (01 Feb 2025)

Under Germany's NELEV § 4 (Abs. 3 and Abs. 10), every newly commissioned PV inverter, hybrid inverter, or integrated battery storage PCS connected to the German public grid since 1 February 2025 requires an active ZEREZ-ID (ZE-XXXX-XXXX-XXXX) registered on [zerez.net](https://www.zerez.net/). Without an active ZEREZ-ID, German distribution system operators (DSOs / VNB) reject commissioning and permission to operate (Betriebserlaubnis). Under § 4 Abs. 10 NELEV, network operators are explicitly prohibited from requesting 120–164 page third-party test reports by email outside the central ZEREZ register.

Engineering Scope & Role Boundary

[Linker Technology GmbH](https://de-linker.com/) (Barleben, Germany; B2B integration scope: 30 kW – 5 MWh) supplies verified hardware bills of materials, OEM datasheets, EU declarations of conformity, hosted VDE unit certificates, and inverter-battery compatibility records. Linker is not an accredited certification body (Zertifizierungsstelle / ZS) and does not issue E.13 unit certificates or E.15 Anlagenzertifikate. On-site electrical installation, DSO portal filings, and commissioning signatures (E.8 / E.10) remain exclusively with the qualified electrical contractor (Anlagenerrichter / AE) or EPC.

______________________________________________________________________

## 1. Dual-Track ZEREZ Verification Workflow

The workflow below separates manual engineering checks performed by the installer, EPC, or electrical design engineer (dashed lines) from automated DSO and certification-body lookups inside the ZEREZ portal (solid lines).

```
Legend:
  -- - ->  Manual action (Installer / EPC / Electrical Design Engineer)
  ------>  Portal verification (DSO / VNB / Accredited Certifier ZS)

[1. BOM & Nameplate Lock]
  Exclude DC-only cabinets (BAT-AC / CB2);
  lock suffix (W-PX vs G-PX) and firmware family
    |
    + -- - -> [2. Query zerez.net Before NAB]
    |           Verify status = Valid or Ongoing;
    |           flag PTCER or -1-CER updates
    |             |
    |             + -- - -> [3. Submit NAB / E.1 / E.8]
    |             |           Enter ZE-XXXX-XXXX-XXXX;
    |             |           skip 120-164p PDF emails
    |             |             |
    |             |             + ------> [4. ZEREZ Central Pull]
    |             |                         VNB / ZS fetches protected
    |             |                         FGW-TR3/TR8 test annexes
    |             |                           |
    |             |                           v
    |             |               [5. Connection Decision Gate]
    |             |                 |- <135 kW LV (4105): E.8 sign-off
    |             |                 |- >=135 kW / MV (4110): Sec 2(4)
    |             |                 |  NELEV or E.13 + E.14 + E.15 Cert
    |             |                 '- Missing ZEREZ-ID: Hold / Reject
```

______________________________________________________________________

## 2. ZEREZ-ID Format Pre-Check & Status Enumeration

Before entering unit identifiers into a grid-connection portal or VDE form E.8, validate the four-segment string structure against the pattern `^ZE-[A-Z0-9]{4}-[A-Z0-9]{4}-[A-Z0-9]{4}$`.

```
import re

ZEREZ_ID_PATTERN = re.compile(r"^ZE-[A-Z0-9]{4}-[A-Z0-9]{4}-[A-Z0-9]{4}$")


def validate_zerez_syntax(identifier: str) -> bool:
    """Return True only when the identifier matches the 4-block ZEREZ string syntax."""
    return bool(ZEREZ_ID_PATTERN.match(identifier.strip()))


# Examples from the verified November 2026 matrix:
assert validate_zerez_syntax("ZE-XBO0-2MNO-0001") is True   # GoodWe ESA 261 (4105)
assert validate_zerez_syntax("ZE-T3PX-NSO1-0006") is True   # SAJ CHS2-29.9K (4110)
assert validate_zerez_syntax("250008RECO14-CER") is False   # Certificate no., not ZE-ID
```

Syntax Match Does Not Equal Active ZEREZ Status

Passing `^ZE-[A-Z0-9]{4}-[A-Z0-9]{4}-[A-Z0-9]{4}$` catches formatting errors and prevents submitting a TÜV or SGS certificate number in place of a register ID. It does not prove live grid eligibility. Before locking procurement, verify three items directly in [zerez.net](https://www.zerez.net/): live register state (Valid or Ongoing), the exact nameplate suffix (for example W-PX vs G-PX on SAJ HS3-T2), and the permitted firmware version family. Datasheet claims marked "Partial application in progress" do not satisfy NELEV § 4.

### Connection Evidence Status Tiers

| Status Tier                      | Meaning on Linker Hub & ZEREZ                                                                                    | Required Pre-NAB Action                                                                                          |
| -------------------------------- | ---------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------- |
| **Hosted VDE PDF**               | Unit certificate PDF is hosted directly on de-linker.com and active in ZEREZ for the listed SKUs                 | Record exact ZE-ID and firmware family; reference hosted PDF during design and E.8 filing                        |
| **ZEREZ active, PDF on inquiry** | Active ZEREZ entry exists on zerez.net; full manufacturer VDE PDF is coordinated per project inquiry             | Confirm exact SKU suffix in ZEREZ and request project PDF verification via chester@de-linker.com before BOM lock |
| **PTCER / Revision Check**       | Series holds transitional prototype confirmation (PTCER) or a newer -1-CER register revision than the hosted PDF | Confirm PTCER acceptance timeline with your accredited ZS early; always submit the active ZEREZ successor ID     |
| **Blocked in DE**                | No active ZEREZ entry (or violates German VDE-AR-N 4105 technical limits such as 4.6 kVA single-phase unbalance) | Do not specify for grid-tied projects in Germany; substitute a compliant three-phase model from the matrix below |

______________________________________________________________________

## 3. Four-Step Pre-NAB Checklist & Pure DC Battery Rule

Follow these four project filing steps before submitting a German grid connection inquiry (Netzanschlussbegehren / NAB) or releasing switchgear drawings:

1. **Exclude pure DC battery cabinets from ZEREZ lookup:** Standalone DC battery cabinets and modules without grid-forming or grid-tied power conversion hardware (such as GoodWe BAT-AC, BAT-C, BAT-D, Lynx C, or SAJ CB2, B2, BU2, BC2, and BU3) are not generating units under NELEV § 4 and carry no standalone ZEREZ-ID. Register and verify the paired hybrid inverter or integrated all-in-one PCS.
1. **Pre-check ZEREZ-ID, exact suffix, and firmware family at NAB:** Query [zerez.net](https://www.zerez.net/) before locking the bill of materials. Match the physical nameplate code down to suffix level (for example SAJ HS3 W-PX vs G-PX, which hold separate ZE codes) and document the installed inverter firmware version family at commissioning.
1. **Match voltage level, power limits, and evidence route:** Evaluate connection voltage, cumulative installed active power in kW, cumulative apparent power in kVA, continuous phase current in A, and agreed export power to select VDE-AR-N 4105 vs VDE-AR-N 4110 and determine whether § 2(4) NELEV or an E.15 Anlagenzertifikat applies.
1. **Confirm transitional documentation early:** Verify in advance whether all required VDE PDFs are hosted or coordinated per inquiry, and confirm written acceptance of any prototype confirmation (PTCER) with the accredited plant certifier before equipment dispatch.

### Pre-Commissioning Verification Checklist

- Record the exact inverter or PCS model suffix and delivered firmware version family.
- Cross-check the ZEREZ-ID and certificate revision number against live zerez.net status.
- Log whether the supporting VDE PDF is directly hosted or requested for the project file.
- Confirm treatment of any PTCER prototype confirmation with the accredited ZS in writing.

______________________________________________________________________

## 4. 12-Series / 50-SKU German ZEREZ-ID & VDE Certificate Matrix

The table below preserves all 12 active inverter and all-in-one PCS series (covering 50 grid-tied SKUs) verified on the [Linker ZEREZ-ID Verification Hub](https://de-linker.com/eu-grid-compliance/zerez-id-nelev/) as of November 2026. Pure DC cabinets and balance-of-system accessories (41 additional SKUs in the live engineering feed) hold no standalone ZEREZ-IDs.

| Series & Active SKUs                                      | VDE-AR-N 4105 Cert & ZEREZ-ID                                               | VDE-AR-N 4110/4120(/4130) & ZEREZ-ID                                                          | Status Tier                                                                                  | Product & Hosted PDF Links                                                                                                                                                                                                                                                                                                                  |
| --------------------------------------------------------- | --------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **GoodWe ETA-G20** (GW5K–30K, 11 SKUs)                    | A3 50706429 0001; ZE-XBO0-0GJE-0001 to 0011                                 | N/A (\<= 30 kW LV)                                                                            | **Hosted VDE PDF** (all 11 SKUs active in ZEREZ)                                             | GW10K-ETA-G20 ([GOODWE product range](https://de-linker.com/brand/goodwe/)) · [GW29.999K-ETA-G20](https://de-linker.com/product/goodwe-esa-gw29-999k-eta-g20-29-999-kw-three-phase-power-module/) · [4105 PDF (document on reference page)](https://de-linker.com/product/goodwe-esa-gw29-999k-eta-g20-29-999-kw-three-phase-power-module/) |
| **GoodWe EHA-G20** (GW3K–10K 1P, 6 SKUs)                  | Not listed in ZEREZ                                                         | Not listed in ZEREZ                                                                           | **Blocked in DE** (outside ZEREZ; 5–10 kVA 1-phase exceeds 4.6 kVA unbalance limit)          | [GW5K-EHA-G20](https://de-linker.com/product/goodwe-esa-gw5k-eha-g20-5-kw-single-phase-power-module/) · [GoodWe Matrix](https://de-linker.com/inverter-battery-compatibility/goodwe/)                                                                                                                                                       |
| **GoodWe ET-10** (GW50K-ET-10, 1 SKU)                     | A3 50626232 0001; ZE-XBO0-AQPM-0001                                         | 968/GI 2226.01/25; ZE-T3PX-FP42-0002 (until 11 Jun 2030)                                      | **Hosted VDE PDF** (both 4105 & 4110/4120 PDFs hosted)                                       | [GW50K-ET-10](https://de-linker.com/product/goodwe-gw50k-et-10/) · [4105 PDF (document on reference page)](https://de-linker.com/product/goodwe-gw50k-et-10/) · [4110/4120 PDF (document on reference page)](https://de-linker.com/product/goodwe-gw50k-et-10/)                                                                             |
| **GoodWe ET-G10** (GW75K–100K, 4 SKUs)                    | A3 50694726 0001; ZE-XBO0-1CWG-0001 to 0004                                 | 250008RECO14-CER; ZE-PWRY-PB3X-0001 / 03 / 05 / 07 (until 30 Jan 2031)                        | **Hosted VDE PDF** (4105 & 4110 cover hosted; 164-page annex inside ZEREZ)                   | GW99.99K-ET-G10 ([GOODWE product range](https://de-linker.com/brand/goodwe/)) · [4110/4120 PDF (document on reference page)](https://de-linker.com/product/goodwe-gw100k-et-g10/)                                                                                                                                                           |
| **GoodWe ETR-G10** (GW80K–125K, 6 SKUs)                   | A3 50734294 0001 (4105/03.26); ZE-XBO0-OQ9C-0004 to 0009                    | 260046RECH14-PTCER (Prototype Confirmation); ZE-PWRY-N9W9-0022, 0024–0028 (until 10 Aug 2028) | **PTCER Transitional** (4105/03.26 PDF hosted; 4110 PTCER PDF upload pending)                | GW124.99K-ETR-G10 ([GOODWE product range](https://de-linker.com/brand/goodwe/)) · GW125K-ETR-G10 ([GOODWE product range](https://de-linker.com/brand/goodwe/)) · [4105 PDF (document on reference page)](https://de-linker.com/product/goodwe-gw100k-etr-g10-100-kw-three-phase-hybrid-inverter/)                                           |
| **GoodWe HT 1100 V** (GW100K / 120K-HT, 2 SKUs)           | A3 50531237 0001; ZE-XBO0-UQQA-0001 / 0003                                  | 2621/0136-1-CER; ZE-X3NN-LPSK-0004 / 0002 (until 16 Aug 2029)                                 | **Revision Check** (4110 2621/0136-CER hosted; ZEREZ -1-CER & 4105 PDF pending upload)       | GW100K-HT ([GOODWE product range](https://de-linker.com/brand/goodwe/)) · [GW120K-HT](https://de-linker.com/product/goodwe-gw120k-ht/) · [4110 PDF (document on reference page)](https://de-linker.com/product/goodwe-gw120k-ht/)                                                                                                           |
| **GoodWe ESA 261 kWh** (GW125/261-ESA-LCN-G10, 1 SKU)     | A3 50677141 0001; ZE-XBO0-2MNO-0001                                         | 250008RECO10-E1-CER; ZE-X3NN-NMMR-0005 (4110/4120/4130 until 12 Dec 2030)                     | **Hosted VDE PDF** (full 4105 + 4110/4120/4130 + IEC 62619; extended by -E1 in ZEREZ)        | [GW125/261-ESA-LCN-G10](https://de-linker.com/product/goodwe-esa-gw125-261-esa-lcn-g10/) · [4110/4120/4130 PDF (document on reference page)](https://de-linker.com/product/goodwe-esa-gw125-261-esa-lcn-g10/)                                                                                                                               |
| **SAJ CHS2** (29.9K / 30K / 50K, 3 SKUs)                  | A3 50661614 0001; ZE-XD9R-FHK0-0001 / 0002 / 0004                           | 968/GI 2291.01/25; ZE-T3PX-NSO1-0006 / 0005 / 0002 (until 6 Nov 2030)                         | **ZEREZ active, PDF on inquiry** (4105 PDF hosted; 4110 PDF coordinated on inquiry)          | CHS2-29.9K-T4-X ([SAJ product range](https://de-linker.com/brand/saj/)) · [CHS2-50K-T6-X](https://de-linker.com/product/saj-chs2-50k-t6-x/) · [4105 PDF (document on reference page)](https://de-linker.com/product/saj-chs2-50k-t6-x/)                                                                                                     |
| **SAJ H2-T3** (10–25K & 30K-DE, 6 SKUs)                   | A3 50617818; ZE-XD9R-TDTA-0001 / 09 / 03 / 05 / 07 / 08                     | N/A (\<= 30 kW LV)                                                                            | **ZEREZ active, PDF on inquiry** (EU DoC hosted; 4105 PDF on inquiry)                        | H2-30K-T3-DE ([SAJ product range](https://de-linker.com/brand/saj/)) · [SAJ Matrix](https://de-linker.com/inverter-battery-compatibility/saj/)                                                                                                                                                                                              |
| **SAJ HS2-T2-X** (5–10K, 4 SKUs)                          | A3 50586831; ZE-XD9R-FCS1-0001 to 0004                                      | N/A (\<= 10 kW LV)                                                                            | **ZEREZ active, PDF on inquiry** (EU DoC hosted; 4105 PDF on inquiry)                        | [HS2-10K-T2-X](https://de-linker.com/product/saj-hs2-10k-t2-x/) · [SAJ Matrix](https://de-linker.com/inverter-battery-compatibility/saj/)                                                                                                                                                                                                   |
| **SAJ HS3-T2** (5–12K W/G-PX, 5 SKUs)                     | A3 50681505 (0001); W-PX: ZE-XD9R-QBVE-0001 to 0005; G-PX separate ZE codes | N/A (\<= 12 kW LV)                                                                            | **ZEREZ active, PDF on inquiry** (match exact W-PX vs G-PX suffix; EU DoC hosted)            | HS3-10K-T2-W/G-PX ([SAJ product range](https://de-linker.com/brand/saj/)) · [SAJ Matrix](https://de-linker.com/inverter-battery-compatibility/saj/)                                                                                                                                                                                         |
| **Pylontech OPTIMUS L260-OMNI** (125 kW / 260 kWh, 1 SKU) | Not listed in ZEREZ                                                         | Not listed in ZEREZ                                                                           | **Blocked in DE** (no German ZEREZ entry; datasheet notes "Partial application in progress") | [L260-OMNI](https://de-linker.com/product/pylontech-optim-us-l260-omni/) · [Pylontech Matrix](https://de-linker.com/inverter-battery-compatibility/pylontech/)                                                                                                                                                                              |

______________________________________________________________________

## 5. Transitional Confirmations & Certificate Revision Notices

Active PTCER & Register Revision Watchlist (ETR-G10 & HT 1100 V)

Two active GoodWe C&I lines carry valid ZEREZ entries with specific transitional or revision conditions that EPC engineers must resolve before filing:

- **GoodWe ETR-G10 (GW80K–125K, 6 SKUs):** Low-voltage VDE-AR-N 4105/03.26 holds full unit certification (A3 50734294 0001, hosted PDF). Medium-voltage VDE-AR-N 4110 coverage operates on transitional prototype confirmation 260046RECH14-PTCER (ZE-PWRY-N9W9-0022 and 0024–0028, valid until 10 August 2028; PDF upload pending). Confirm PTCER acceptance windows with the project's accredited ZS certifier before locking MV or >= 135 kW designs.
- **GoodWe HT 1100 V (GW100K-HT / GW120K-HT):** The hosted VDE-AR-N 4110 PDF displays 2621/0136-CER, while the live ZEREZ register has advanced to successor 2621/0136-1-CER (ZE-X3NN-LPSK-0004 / 0002, valid until 16 August 2029; updated -1-CER and 4105 PDFs pending upload). Always record the active -1-CER register code in DSO forms and confirm the revision state directly on [zerez.net](https://www.zerez.net/).

______________________________________________________________________

## 6. Statutory Form Mapping (VDE-AR-N 4105 / 4110 Annex E) & § 2(4) NELEV Thresholds

*Source Attribution Note:* The specific form codes (E.1–E.17), four-party statutory role definitions (AN, AE, VNB, ZS), EEG 8-week clock, FGW-TR3/TR8 rules, and § 2(4) NELEV power limits below are compiled from statutory German regulations (**NELEV § 2 Abs. 4 and § 4**, **EEG 2023 § 8 Abs. 6**, **VDE-AR-N 4100**, **VDE-AR-N 4105 / 4110 Annex E**) and Linker's companion hub [VDE-AR-N 4105 vs VDE-AR-N 4110 Thresholds](https://de-linker.com/eu-grid-compliance/vde-ar-n-4105-vs-4110/), extending beyond the 12-series hardware matrix page.

### Statutory Role Boundaries (AN / AE / VNB / ZS / Equipment Supplier)

| Role         | Full German / English Term                               | Filing & Signing Responsibility                                                                                                                   |
| ------------ | -------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------- |
| **AN**       | Anschlussnehmer (Grid Connection Customer / Owner)       | Legal counterparty to the DSO connection contract; holds MaStR asset registration duty (separate from ZEREZ; due within 1 month of commissioning) |
| **AE**       | Anlagenerrichter (Qualified Electrical Contractor / EPC) | Executes physical installation; prepares and signs E.1–E.8 / E.10 commissioning protocols and protection tests                                    |
| **VNB**      | Verteilnetzbetreiber (Distribution System Operator)      | Runs grid compatibility study (NVP under § 8 Abs. 6 EEG, 8-week clock starts upon complete documents), issues E.9, grants Betriebserlaubnis       |
| **ZS**       | Zertifizierungsstelle (DIN EN ISO/IEC 17065 Body)        | Issues E.13 unit certificates, E.14 component certificates, and E.15 Anlagenzertifikate; independent from EPC and distributor                     |
| **Supplier** | Linker Technology GmbH (B2B Hardware Partner)            | Supplies matched C&I storage BOMs, OEM datasheets, EU DoCs, hosted VDE PDFs, and ZEREZ references; never signs E.8 / E.10 or issues E.15          |

### VDE-AR-N 4105 / 4110 Annex E Form Mapping (E.1–E.8 & E.9–E.17 Closure)

| Form Code      | Title (VDE-AR-N 4105 / 4110 Annex E)                                                                                                | Primary Owner        | ZEREZ-ID & Auditability (Prüffähigkeit) Gate                                                                                                                                                  |
| -------------- | ----------------------------------------------------------------------------------------------------------------------------------- | -------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **E.1**        | Antragstellung (Grid Connection Application / NAB)                                                                                  | AN / AE              | Opens the DSO filing; pre-check exact ZEREZ-ID suffix before submitting                                                                                                                       |
| **E.2**        | Datenblatt Netzrückwirkungen / Erzeugungsanlagen                                                                                    | AE / Design Engineer | Declares inverter/PCS electrical data; must match ZEREZ unit entry without contradiction                                                                                                      |
| **E.3**        | Netzanschlussplanung (or storage datasheet B.2/E.3)                                                                                 | AE / Design Engineer | Aligns point of common coupling, SLD, and grid-reactive behavior                                                                                                                              |
| **E.4**        | Errichtungsplanung (4110) / Unit & Storage Certificates (4105)                                                                      | AE / ZS              | Under VDE 4105, unit certificates (E.4) are indexed via ZEREZ-ID                                                                                                                              |
| **E.5**        | Inbetriebsetzungsauftrag (Commissioning Order)                                                                                      | AE                   | Initiates meter exchange (MSB) and grid energization sequence                                                                                                                                 |
| **E.6**        | Erdungsprotokoll (4110) / External NA-Schutz Proof (4105)                                                                           | AE                   | Confirms earthing (4110) or certified external zNAS protection above 30 kVA (4105)                                                                                                            |
| **E.7**        | Inbetriebsetzungsprotokoll Übergabestation (MV Substation)                                                                          | AE                   | Required for medium-voltage switchgear handover under VDE-AR-N 4110                                                                                                                           |
| **E.8**        | MV Plant Datasheet (4110) / LV Commissioning Protocol (4105)                                                                        | AE + AN (4105)       | **Critical gate:** 4110 E.8 requires *Nachweis der Ernsthaftigkeit* and complete fields; 4105 E.8 mandates "ZEREZ-ID der Einheitenzertifikate", EnFluRi test, and dual AE/AN signatures       |
| **E.9 – E.17** | VNB Questionnaire (E.9), E.10/E.11 Commissioning, E.12 Conformity, E.13 Unit, E.14 EZA-Regler, E.15 Plant Cert, E.16/E.17 Operation | VNB / AE / ZS        | ZEREZ-ID indexes E.13 unit certs (updated under FGW-TR3/TR8 since 01 Mar 2025) and E.14 component certs feeding E.15; VDE 4110/4120 specifies E.11 within 2 weeks of final unit commissioning |

### German Power Thresholds & § 2(4) NELEV Simplified Route Ladder

| Threshold Dimension               | Regulatory Boundary                      | Governing Rule & Engineering Consequence                                                                                                                                                                                       |
| --------------------------------- | ---------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| **Single-Phase Unbalance**        | \<= 4.6 kVA (20 A)                       | VDE-AR-N 4105 Schieflast cap; blocks 5–10 kVA single-phase models (e.g., GoodWe EHA-G20) in Germany                                                                                                                            |
| **Internal NA-Schutz**            | \<= 30 kVA cumulative AC                 | Above 30 kVA inverter apparent power (ΣSAmax), external central zNAS with dual series contactors is mandatory                                                                                                                  |
| **Direct Metering Cap**           | \<= 44 A continuous (~30.5 kVA @ 400 V)  | Above 44 A continuous phase current under VDE-AR-N 4100, a semi-indirect CT cabinet (Wandlermessung) is required                                                                                                               |
| **LV vs MV / Plant Cert**         | < 135 kW vs >= 135 kW active power       | Below 135 kW LV uses VDE-AR-N 4105 unit certificates via ZEREZ-ID (no E.15 plant cert); >= 135 kW or MV connection enters VDE-AR-N 4110                                                                                        |
| **§ 2(4) NELEV Simplified Route** | \<= 270 kW export & \<= 500 kW installed | Qualifying installations under § 2(4) NELEV / EAAV may bypass an external E.15 Anlagenzertifikat; per VDE FNN, full system verification and documentation liability then rests 100% with the plant design engineer and erector |

______________________________________________________________________

## 7. Project Questions (FAQ)

### 1. Do installers still need to email 160-page SGS or TÜV annexes to German grid operators?

No. Under NELEV § 4, entering the valid ZEREZ-ID (ZE-XXXX-XXXX-XXXX) lets German DSOs and accredited certifiers retrieve protected evaluation reports directly inside the ZEREZ portal.

### 2. Do standalone high-voltage battery cabinets such as GoodWe BAT-AC or SAJ CB2 have a ZEREZ-ID?

No. Pure DC battery modules and cabinets without grid-connected power conversion hardware are not generating units under NELEV § 4. ZEREZ registration applies to the paired hybrid inverter or integrated all-in-one PCS.

### 3. What does GoodWe ETR-G10's PTCER status mean for a >= 135 kW commercial project?

A Prototypenbestätigung (PTCER, here 260046RECH14-PTCER valid until 10 August 2028) is an officially recognized transitional confirmation in ZEREZ while full VDE-AR-N 4110 unit certification completes. Confirm acceptance of prototype confirmation timelines with your accredited plant certifier early.

### 4. Why does SAJ HS3 list different ZEREZ codes for W-PX and G-PX suffixes?

ZEREZ tracks distinct hardware and communication variant suffixes individually. Verify the exact nameplate model code (W-PX vs G-PX) on the delivered HS3 unit before entering the ZE-code into the DSO portal.

### 5. Can a datasheet certification row replace a ZEREZ-ID for Pylontech L260-OMNI or GoodWe EHA-G20?

No. Standards printed in a datasheet summary, especially when marked "Partial application in progress", do not satisfy NELEV § 4. Without an active ZEREZ-ID, German DSOs reject commissioning.

______________________________________________________________________

## 8. Authoritative Statutory Sources & 1-on-1 B2B Engineering Verification

### Official German Statutory & Registry References

- **ZEREZ Central Register Portal:** [zerez.net](https://www.zerez.net/)
- **NELEV Statutory Ordinance (Full Text, § 2 & § 4):** [gesetze-im-internet.de/nelev/](https://www.gesetze-im-internet.de/nelev/) · [NELEV § 2](https://www.gesetze-im-internet.de/nelev/__2.html) · [NELEV § 4](https://www.gesetze-im-internet.de/nelev/__4.html)
- **EEG § 8 Grid Connection & 8-Week Study Rule:** [gesetze-im-internet.de/eeg_2014/\_\_8.html](https://www.gesetze-im-internet.de/eeg_2014/__8.html) · [Clearingstelle EEG|KWKG FAQ 68](https://www.clearingstelle-eeg-kwkg.de/haeufige-rechtsfrage/68)
- **VDE|FNN TAR Mittelspannung & Annex E Forms:** [vde.com TAR Mittelspannung (VDE-AR-N 4110)](https://www.vde.com/de/fnn/themen/tar/tar-mittelspannung-vde-ar-n-4110) · [VDE-AR-N 4110 Annex E Form List (PDF)](https://www.vde.com/resource/blob/1798770/5630224a6a17c4a2ce11867ed66fd77b/vde-ar-n-4110-formulare-anhang-e-data.pdf)
- **Bundesnetzagentur Grid Connection Portal:** [bundesnetzagentur.de Netzanschluss](https://www.bundesnetzagentur.de/DE/Fachthemen/ElektrizitaetundGas/ErneuerbareEnergien/Netzanschluss/start.html)

### Linker Authoritative Hubs & 1-on-1 Project Quote Desk (30 kW – 5 MWh)

- **Live Matrix & Companion Compliance Hubs:** [ZEREZ-ID Verification Hub](https://de-linker.com/eu-grid-compliance/zerez-id-nelev/) · [EU Grid Compliance Overview](https://de-linker.com/eu-grid-compliance/) · [VDE-AR-N 4105 vs 4110](https://de-linker.com/eu-grid-compliance/vde-ar-n-4105-vs-4110/) · [§ 14a EnWG & Solarspitzengesetz](https://de-linker.com/eu-grid-compliance/enwg-14a-solarspitzengesetz/) · [DE / AT / CH / DK Boundaries](https://de-linker.com/eu-grid-compliance/de-at-ch-dk-boundaries/)
- **System Compatibility & Engineering Downloads:** [Inverter-Battery Compatibility](https://de-linker.com/inverter-battery-compatibility/) · [Commercial Storage Solutions (30 kW – 5 MWh)](https://de-linker.com/solution/commercial-storage/) · [For EPC Contractors](https://de-linker.com/for-epc/) · [Documents & Engineering Toolkit](https://de-linker.com/faq-download/)
- **Direct B2B Engineering & Certificate Coordination:** [chester@de-linker.com](mailto:chester@de-linker.com) · WhatsApp Business [+86 133 1289 2178](https://wa.me/8613312892178) · [Request Written Project Quote](https://de-linker.com/contact/)

*Disclaimer: Technical reference verified against official ZEREZ records, published statutory rules, and hosted OEM documentation as of November 2026. Final grid-connection approval remains exclusively with the local distribution system operator (DSO / VNB) and accredited certifier.*
