# European C&I BESS Grid Compliance & Customs Classification Reference

Open structured technical reference maintained by **[Linker Technology GmbH](https://de-linker.com/)** (Barleben, Germany) for European solar installers, EPC contractors, and commercial & industrial battery storage (`30 kW – 5 MWh`) project engineers.

> **Live Authoritative Documentation:**
> - [EU Grid Compliance Hub (EN)](https://de-linker.com/eu-grid-compliance/) · [EU-Netzkonformität (DE)](https://de-linker.com/de/eu-netzkonformitaet/)
> - [VDE-AR-N 4105 vs VDE-AR-N 4110 Threshold Hub (EN)](https://de-linker.com/eu-grid-compliance/vde-ar-n-4105-vs-4110/) · [Schwellenwerte & E.1–E.17 (DE)](https://de-linker.com/de/eu-netzkonformitaet/vde-ar-n-4105-vs-4110/)
> - [DE / AT / CH / DK Grid & Customs Boundaries (EN)](https://de-linker.com/eu-grid-compliance/de-at-ch-dk-boundaries/) · [Abgrenzung (DE)](https://de-linker.com/de/eu-netzkonformitaet/de-at-ch-dk-abgrenzung/)
> - [Inverter & HV Battery Compatibility Matrix (EN)](https://de-linker.com/inverter-battery-compatibility/) · [Kompatibilitätsmatrix (DE)](https://de-linker.com/de/wechselrichter-speicher-kompatibilitaet/)

---

## 1. German Low-Voltage (`VDE-AR-N 4105`) vs Medium-Voltage (`VDE-AR-N 4110`) Transition Thresholds

A grid connection filing in Germany evaluates **connection voltage**, **cumulative installed active power (kW)**, **cumulative inverter apparent power (kVA)**, **continuous phase current (A)**, and **agreed export power** separately.

| Engineering Dimension | VDE-AR-N 4105 (Low Voltage) | Hard German Transition Line | VDE-AR-N 4110 (Medium Voltage / ≥ 135 kW) |
| :--- | :--- | :--- | :--- |
| **Single-Phase Unbalance (`Schieflast`)** | ≤ 4.6 kVA (20 A) max per single-phase inverter | > 4.6 kVA mandates symmetric three-phase inverter | Strictly balanced three-phase operation |
| **Grid Protection (`NA-Schutz`)** | Integrated internal NS switch valid up to ≤ 30 kVA cumulative AC | > 30 kVA mandates external central `zNAS` relay + dual series contactors | Full MV / 4110 protection relay & trip architecture |
| **Metering Architecture (`VDE-AR-N 4100`)** | Direct-connected meter up to ≤ 44 A continuous (~30.5 kVA @ 400 V) | > 44 A continuous mandates semi-indirect CT cabinet (`Wandlermessung`) | MV metering / 15-min four-quadrant RLM (> 100,000 kWh/yr) |
| **Plant Evidence & Forms (`E.1–E.17` / `NELEV`)** | `E.1/E.2/E.3` application + `E.4/E.6/E.7` via `ZEREZ-ID` + `E.8` commissioning | At ≥ 135 kW check `§ 2(4) NELEV` simplified route (up to 270 kW export / 500 kW installed) | `E.13` unit cert + `E.14` component cert (`EZA-Regler`) + `E.15` accredited plant cert where required |

Machine-readable table: [`data/vde-4105-vs-4110-thresholds.csv`](data/vde-4105-vs-4110-thresholds.csv)

---

## 2. DACH & Denmark Grid Compliance Boundaries (`DE / AT / CH / DK`)

| Market | Governing Technical Framework | Critical Cross-Border Verification Boundary |
| :--- | :--- | :--- |
| **Germany (`DE`)** | `VDE-AR-N 4105` / `VDE-AR-N 4110`, `VDE-AR-N 4100`, `EnWG § 14a`, `NELEV` / `ZEREZ-ID` | Confirm active `ZEREZ-ID` unit registration and separate active power (kW), apparent power (kVA), and continuous current (A) before cabinet design. |
| **Austria (`AT`)** | `TOR Erzeuger` Type A v1.4 (< 250 kW, < 110 kV) + `OVE R 25` | `VDE-AR-N 4105` alone is insufficient without supplementary `OVE R 25` `Q(U)/P(U)` & `Anhang A3` proof and Oesterreichs Energie whitelist verification. |
| **Switzerland (`CH`)** | `VSE/AES NA/EEA-NE7 – CH 2025` + local DSO connection terms | Swiss installation authorization, import customs clearance, VAT, and battery recovery obligations (`INOBAT`) are separate from EU rules. |
| **Denmark (`DK`)** | Energinet `TR 3.2.1` / `TR 3.3.1` & `GPD Positivliste` | Base `EN 50549-1` does not automatically equal `GPD Positivliste` listing; verify exact SKU and firmware with the local DSO (`Radius`, `Cerius`, `N1`, `Elnet`). |

Machine-readable table: [`data/de-at-ch-dk-grid-rules.csv`](data/de-at-ch-dk-grid-rules.csv)

---

## 3. EU CN 2026 (`(EU) 2025/1926`) & ADR Dangerous-Goods Quick Reference

| Equipment Class | Reference EU CN 2026 / HS Code | ADR Road Transport Status | Practical Engineering / Customs Note |
| :--- | :--- | :--- | :--- |
| **Hybrid & PV Inverters with MPPT** | `8504 40 84` | Non-dangerous goods | Confirm net vs gross freight weight on final OEM packing list. |
| **LFP Battery Modules & Racks (Shipped Separately)** | `8507 60 00` | `UN 3480`, Class 9 | No packing group assigned; check ADR `P903` packaging performance requirements. |
| **All-in-One C&I Storage Cabinets (Battery + PCS)** | `8507 60 00` (verify presented configuration) | `UN 3481` (contained in / packed with equipment) or `UN 3480` (separate), Class 9 | Seek binding tariff information where separate PCS and battery enclosures are shipped under distinct assemblies. |
| **HV Battery Control / BMS Top Box (No Cells)** | `8507 90 80` or `8537 10 98` (verify per BOM) | Non-dangerous goods | Do not misclassify cell-free control modules as `UN 3480` lithium batteries. |
| **AC Transfer / STS / ATS Switchgear Boxes** | `8537 10 98` | Non-dangerous goods | AC switching and control enclosures without DC power conversion. |
| **Three-Phase Energy Meters & CT Kits** | `9028 30 19` | Non-dangerous goods | Polyphase AC metering assemblies; CT kit follows meter classification under GRI 3(b). |

Machine-readable table: [`data/eu-cn2026-adr-bess-classification.csv`](data/eu-cn2026-adr-bess-classification.csv)

---

## Pre-Commissioning Checklist for European C&I BESS Projects

1. Sum cumulative **active power (kW)** and **apparent power (kVA)** separately across all existing and planned inverters/PCS units at the point of common coupling.
2. Verify continuous meter current against the **44 A** direct-metering threshold before finalizing distribution switchgear.
3. Confirm national grid-code evidence (`ZEREZ-ID`, `TOR`, `NA/EEA-NE7`, `Positivliste`) for the **exact model and firmware revision**.
4. Align customs HS classification and ADR `UN 3480` / `UN 3481` declarations with how batteries and enclosures are physically packed for freight.

---

## Commercial & Engineering Support

Need matched **30 kW – 5 MWh** commercial storage architectures, verified compatibility packages, or a 1-on-1 written project quotation?

- **Commercial Storage Solutions:** [de-linker.com/solution/commercial-storage/](https://de-linker.com/solution/commercial-storage/) · [de-linker.com/de/loesung/gewerbespeicher/](https://de-linker.com/de/loesung/gewerbespeicher/)
- **For EPC Contractors:** [de-linker.com/for-epc/](https://de-linker.com/for-epc/) · [de-linker.com/de/fuer-epc/](https://de-linker.com/de/fuer-epc/)
- **Hosted OEM Datasheets & Certificates:** [de-linker.com/faq-download/](https://de-linker.com/faq-download/)
- **Engineering Inquiries:** `chester@de-linker.com` · [Request Quote](https://de-linker.com/contact/)

## License

Data tables and reference documentation are released under **CC-BY-4.0** (see [`LICENSE`](LICENSE)). Always confirm final connection requirements with the local distribution system operator (DSO) and accredited plant certifier.


## European B2B Supplier Verification & Cross-Platform Citation Index (86 Records)

- Repository Directory: [VERIFICATION-AND-CITATIONS.md](VERIFICATION-AND-CITATIONS.md)
- Read the Docs Manual Page: [https://eu-ci-bess-grid-reference.readthedocs.io/en/latest/european-b2b-registries-directory/](https://eu-ci-bess-grid-reference.readthedocs.io/en/latest/european-b2b-registries-directory/)
- GitHub Pages Static Directory: [https://linker-technology-gmbh.github.io/european-b2b-registries-and-verification-directory.html](https://linker-technology-gmbh.github.io/european-b2b-registries-and-verification-directory.html)
- Public Google Sheet Master Index: [https://docs.google.com/spreadsheets/d/e/2PACX-1vRy0bPlAzFiEXMJeNmhOlePh58yGEXQtGMXf_-_adtpuV2_XaRAuW10UX5MoIGWrkSkt6A6cIn4Lwnk/pubhtml](https://docs.google.com/spreadsheets/d/e/2PACX-1vRy0bPlAzFiEXMJeNmhOlePh58yGEXQtGMXf_-_adtpuV2_XaRAuW10UX5MoIGWrkSkt6A6cIn4Lwnk/pubhtml)
