# EU CN 2026 Customs Classification & ADR Dangerous-Goods Reference for C&I BESS

This manual documents European customs tariff headings under **EU Combined Nomenclature 2026** (Commission Implementing Regulation `(EU) 2025/1926`, effective 1 January 2026) and **ADR road dangerous-goods** transport status across six commercial & industrial battery energy storage (`30 kW – 5 MWh`) hardware classes.

All tabular values match the machine-readable `CC-BY-4.0` dataset in [`data/eu-cn2026-adr-bess-classification.csv`](https://linker-technology-gmbh.github.io/eu-ci-bess-grid-reference/data/eu-cn2026-adr-bess-classification.csv).

> **Live Authoritative Documentation on `de-linker.com`:**
>
> - [DE / AT / CH / DK Grid & Customs Boundaries (EN)](https://de-linker.com/eu-grid-compliance/de-at-ch-dk-boundaries/)
> - [EU Grid Compliance Hub (EN)](https://de-linker.com/eu-grid-compliance/) · [Hosted OEM Datasheets & MSDS (EN)](https://de-linker.com/faq-download/)

______________________________________________________________________

## 1. EU CN 2026 HS Codes & ADR Road Transport Matrix

| `equipment_class`                           | EU CN 2026 HS Code                            | ADR Road Transport Status                                   | Engineering & Customs Note                                                                    | Reference URL                                                                               |
| ------------------------------------------- | --------------------------------------------- | ----------------------------------------------------------- | --------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------- |
| **`mppt_hybrid_and_pv_inverters`**          | `8504 40 84`                                  | Non-dangerous goods                                         | Verify gross freight weight and pallet dimensions from OEM packing list                       | [CN 2026 & ADR Reference](https://de-linker.com/eu-grid-compliance/de-at-ch-dk-boundaries/) |
| **`lfp_battery_modules_and_racks`**         | `8507 60 00`                                  | `UN 3480 Class 9 (no packing group)`                        | Separate lithium-ion battery shipment; confirm ADR `P903` packaging requirements              | [CN 2026 & ADR Reference](https://de-linker.com/eu-grid-compliance/de-at-ch-dk-boundaries/) |
| **`all_in_one_ci_storage_cabinets`**        | `8507 60 00 (verify presented configuration)` | `UN 3481 (with/in equipment) or UN 3480 (separate) Class 9` | Assess presented assembly configuration; confirm separate PCS classification if shipped apart | [CN 2026 & ADR Reference](https://de-linker.com/eu-grid-compliance/de-at-ch-dk-boundaries/) |
| **`hv_battery_control_top_unit_no_cells`**  | `8507 90 80 or 8537 10 98`                    | Non-dangerous goods                                         | Contains no lithium cells; do not declare under `UN 3480`                                     | [CN 2026 & ADR Reference](https://de-linker.com/eu-grid-compliance/de-at-ch-dk-boundaries/) |
| **`sts_ats_switchgear_and_ac_ev_chargers`** | `8537 10 98`                                  | Non-dangerous goods                                         | AC switching/control hardware without DC power conversion                                     | [CN 2026 & ADR Reference](https://de-linker.com/eu-grid-compliance/de-at-ch-dk-boundaries/) |
| **`three_phase_energy_meters_and_ct_kits`** | `9028 30 19`                                  | Non-dangerous goods                                         | Polyphase AC energy meters; bundled CT kit follows meter classification under `GRI 3(b)`      | [CN 2026 & ADR Reference](https://de-linker.com/eu-grid-compliance/de-at-ch-dk-boundaries/) |

______________________________________________________________________

## 2. Practical Logistics & Customs Separation Rules

1. **Cell-Free BMS / HV Control Boxes Are Non-Dangerous Goods**:
1. High-voltage battery control units (`BMS` top boxes) shipped **without lithium-ion cells inside** fall under `8507 90 80` or `8537 10 98` depending on BOM functional classification and are **non-dangerous goods** under ADR. Do not misclassify them under `UN 3480`.
1. **`UN 3480` vs `UN 3481` for Integrated Cabinets**:
1. Standalone LFP battery modules and racks always travel as **`UN 3480`, Class 9** (no packing group assigned; verify `ADR P903` / `LP903` packaging instructions and UN 38.3 test summaries).
1. Factory-integrated all-in-one C&I cabinets (battery + PCS/converter inside one presented assembly) require configuration-level verification between **`UN 3481`** (batteries contained in or packed with equipment) and **`UN 3480`** when battery modules ship separately from the PCS enclosure.
1. **Inverters, STS Switchgear, and Metering Kits**:
1. MPPT hybrid inverters (`8504 40 84`), STS/ATS transfer boxes (`8537 10 98`), and three-phase energy meters with bundled CT kits (`9028 30 19`, classified as a set under `GRI 3(b)`) are **non-dangerous goods** when dispatched separately from battery packs.
1. **Swiss (`CH`) Cross-Border Movements**:
1. Shipments into Switzerland require independent Swiss customs import clearance, Swiss VAT handling, and **`INOBAT`** battery recovery fee registration outside EU intra-community rules.

______________________________________________________________________

## 3. Compliance Notice & Engineering Contact

Always verify final binding tariff information (`BTI` / `vZTA`) and OEM Material Safety Data Sheets (`MSDS`) with a licensed European customs broker prior to dispatch.

- **Hosted OEM Certificates & Documents:** [de-linker.com/faq-download/](https://de-linker.com/faq-download/)
- **Commercial Storage Solutions (`30 kW – 5 MWh`):** [de-linker.com/solution/commercial-storage/](https://de-linker.com/solution/commercial-storage/)
- **B2B Project Desk:** `chester@de-linker.com` · [Request Written Project Quote](https://de-linker.com/contact/)
