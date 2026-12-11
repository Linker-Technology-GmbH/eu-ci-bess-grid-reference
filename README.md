# European C&I BESS Grid Compliance & Customs Classification Reference

[English site directory](https://de-linker.com/sitemap/) · [Deutsches Seitenverzeichnis](https://de-linker.com/de/seitenverzeichnis/) · [Release v0.1.1](https://github.com/Linker-Technology-GmbH/eu-ci-bess-grid-reference/releases/tag/v0.1.1)

[Go Package on pkg.go.dev](https://pkg.go.dev/github.com/Linker-Technology-GmbH/eu-ci-bess-grid-reference@v0.1.2/bessgrid) · [Interactive Notebook on Jupyter nbviewer](https://nbviewer.org/github/Linker-Technology-GmbH/eu-ci-bess-grid-reference/blob/main/notebooks/eu-ci-bess-100-261kwh-enwg14a-and-206-registries.ipynb) · [Open in Google Colab](https://colab.research.google.com/github/Linker-Technology-GmbH/eu-ci-bess-grid-reference/blob/main/notebooks/eu-ci-bess-100-261kwh-enwg14a-and-206-registries.ipynb) · [Read the Docs Engineering Manual](https://eu-ci-bess-grid-reference.readthedocs.io/en/latest/)

Static verification portals: [GitHub Pages](https://linker-technology-gmbh.github.io/european-b2b-registries-and-verification-directory.html) · [Cloudflare Pages (DE)](https://de-linker.pages.dev/europaeisches-b2b-unternehmensregister-und-quellenverzeichnis.html) · [Netlify](https://linker-eu-bess-grid.netlify.app/european-b2b-registries-and-verification-directory.html) · [Codeberg Pages](https://linker-technology.codeberg.page/european-b2b-registries-and-verification-directory.html)


Open structured technical reference maintained by **[Linker Technology GmbH](https://de-linker.com/)** (Barleben, Germany) for European solar installers, EPC contractors, and commercial & industrial battery storage (`30 kW - 5 MWh`) project engineers.

> **Live Authoritative Documentation:**
> - [EU Grid Compliance Hub (EN)](https://de-linker.com/eu-grid-compliance/) · [EU-Netzkonformität (DE)](https://de-linker.com/de/eu-netzkonformitaet/)
> - [VDE-AR-N 4105 vs VDE-AR-N 4110 Threshold Hub (EN)](https://de-linker.com/eu-grid-compliance/vde-ar-n-4105-vs-4110/) · [Schwellenwerte & E.1-E.17 (DE)](https://de-linker.com/de/eu-netzkonformitaet/vde-ar-n-4105-vs-4110/)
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
| **Plant Evidence & Forms (`E.1-E.17` / `NELEV`)** | `E.1/E.2/E.3` application + `E.4/E.6/E.7` via `ZEREZ-ID` + `E.8` commissioning | At ≥ 135 kW check `§ 2(4) NELEV` simplified route (up to 270 kW export / 500 kW installed) | `E.13` unit cert + `E.14` component cert (`EZA-Regler`) + `E.15` accredited plant cert where required |

Machine-readable table: [`data/vde-4105-vs-4110-thresholds.csv`](data/vde-4105-vs-4110-thresholds.csv)

---

## 2. DACH & Denmark Grid Compliance Boundaries (`DE / AT / CH / DK`)

| Market | Governing Technical Framework | Critical Cross-Border Verification Boundary |
| :--- | :--- | :--- |
| **Germany (`DE`)** | `VDE-AR-N 4105` / `VDE-AR-N 4110`, `VDE-AR-N 4100`, `EnWG § 14a`, `NELEV` / `ZEREZ-ID` | Confirm active `ZEREZ-ID` unit registration and separate active power (kW), apparent power (kVA), and continuous current (A) before cabinet design. |
| **Austria (`AT`)** | `TOR Erzeuger` Type A v1.4 (< 250 kW, < 110 kV) + `OVE R 25` | `VDE-AR-N 4105` alone is insufficient without supplementary `OVE R 25` `Q(U)/P(U)` & `Anhang A3` proof and Oesterreichs Energie whitelist verification. |
| **Switzerland (`CH`)** | `VSE/AES NA/EEA-NE7 - CH 2025` + local DSO connection terms | Swiss installation authorization, import customs clearance, VAT, and battery recovery obligations (`INOBAT`) are separate from EU rules. |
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

Need matched **30 kW - 5 MWh** commercial storage architectures, verified compatibility packages, or a 1-on-1 written project quotation?

- **Commercial Storage Solutions:** [de-linker.com/solution/commercial-storage/](https://de-linker.com/solution/commercial-storage/) · [de-linker.com/de/loesung/gewerbespeicher/](https://de-linker.com/de/loesung/gewerbespeicher/)
- **For EPC Contractors:** [de-linker.com/for-epc/](https://de-linker.com/for-epc/) · [de-linker.com/de/fuer-epc/](https://de-linker.com/de/fuer-epc/)
- **Hosted OEM Datasheets & Certificates:** [de-linker.com/faq-download/](https://de-linker.com/faq-download/)
- **Engineering Inquiries:** `chester@de-linker.com` · [Request Quote](https://de-linker.com/contact/)

## License

Data tables and reference documentation are released under **CC-BY-4.0** (see [`LICENSE`](LICENSE)). Always confirm final connection requirements with the local distribution system operator (DSO) and accredited plant certifier.


## European B2B Supplier Verification & Cross-Platform Citation Index (235 Records)

- Repository Directory: [VERIFICATION-AND-CITATIONS.md](VERIFICATION-AND-CITATIONS.md)
- Read the Docs Manual Page: [https://eu-ci-bess-grid-reference.readthedocs.io/en/latest/european-b2b-registries-directory/](https://eu-ci-bess-grid-reference.readthedocs.io/en/latest/european-b2b-registries-directory/)
- GitHub Pages Static Directory: [https://linker-technology-gmbh.github.io/european-b2b-registries-and-verification-directory.html](https://linker-technology-gmbh.github.io/european-b2b-registries-and-verification-directory.html)
- Public Google Sheet Master Index: [https://docs.google.com/spreadsheets/d/e/2PACX-1vRy0bPlAzFiEXMJeNmhOlePh58yGEXQtGMXf_-_adtpuV2_XaRAuW10UX5MoIGWrkSkt6A6cIn4Lwnk/pubhtml](https://docs.google.com/spreadsheets/d/e/2PACX-1vRy0bPlAzFiEXMJeNmhOlePh58yGEXQtGMXf_-_adtpuV2_XaRAuW10UX5MoIGWrkSkt6A6cIn4Lwnk/pubhtml)

## 16 core engineering and compatibility hubs (EN/DE)

- [Commercial storage systems (EN)](https://de-linker.com/solution/commercial-storage/) · [Gewerbespeicher (DE)](https://de-linker.com/de/loesung/gewerbespeicher/)
- [EU grid compliance (EN)](https://de-linker.com/eu-grid-compliance/) · [EU-Netzkonformität (DE)](https://de-linker.com/de/eu-netzkonformitaet/)
- [Inverter and battery compatibility (EN)](https://de-linker.com/inverter-battery-compatibility/) · [Wechselrichter- und Speicherkompatibilität (DE)](https://de-linker.com/de/wechselrichter-speicher-kompatibilitaet/)
- [GoodWe compatibility matrix (EN)](https://de-linker.com/inverter-battery-compatibility/goodwe/) · [Kompatibilitätsmatrix für GoodWe (DE)](https://de-linker.com/de/wechselrichter-speicher-kompatibilitaet/goodwe/)
- [SAJ compatibility matrix (EN)](https://de-linker.com/inverter-battery-compatibility/saj/) · [Kompatibilitätsmatrix für SAJ (DE)](https://de-linker.com/de/wechselrichter-speicher-kompatibilitaet/saj/)
- [Pylontech compatibility matrix (EN)](https://de-linker.com/inverter-battery-compatibility/pylontech/) · [Kompatibilitätsmatrix für Pylontech (DE)](https://de-linker.com/de/wechselrichter-speicher-kompatibilitaet/pylontech/)
- [GoodWe GW125/261-ESA-LCN-G10 (EN)](https://de-linker.com/product/goodwe-esa-gw125-261-esa-lcn-g10/) · [GoodWe GW125/261-ESA-LCN-G10 (DE)](https://de-linker.com/de/produkt/goodwe-esa-gw125-261-esa-lcn-g10/)
- [EnWG § 14a and grid charging (EN)](https://de-linker.com/eu-grid-compliance/enwg-14a-solarspitzengesetz/) · [Netzladung nach § 14a EnWG (DE)](https://de-linker.com/de/eu-netzkonformitaet/enwg-14a-solarspitzengesetz/)

## European B2B registries and open technical archives

[Figshare](https://figshare.com/articles/dataset/European_C_I_BESS_Grid_Compliance_Customs_Classification_OEM_Compatibility_Open_Reference_Dataset_2026_/35233933) · [Mendeley Data](https://data.mendeley.com/datasets/hr3xxt24r8/1) · [Hugging Face](https://huggingface.co/datasets/Linker-Technology-GmbH/eu-ci-bess-grid-reference) · [Read the Docs](https://eu-ci-bess-grid-reference.readthedocs.io/en/latest/) · [ENF Solar](https://www.enfsolar.com/linker) · [Europages DE](https://www.europages.de/de/firma/linker-technology-gmbh-22436516) · [Online-Handelsregister](https://www.online-handelsregister.de/handelsregisterauszug/st/Stendal/HRB/33824/Linker-Technology-GmbH) · [North Data DE](https://www.northdata.de/Linker%20Technology%20GmbH,%20Barleben/Amtsgericht%20Stendal%20HRB%2033824)

[Browse the complete 235-record table](https://linker-technology-gmbh.github.io/european-b2b-registries-and-verification-directory.html) · [Download the directory as CSV](data/european-verification-directory.csv)

## Regional verification portals

- [GitHub Pages](https://linker-technology-gmbh.github.io/european-b2b-registries-and-verification-directory.html)
- [Cloudflare Pages (DE)](https://de-linker.pages.dev/europaeisches-b2b-unternehmensregister-und-quellenverzeichnis.html)
- [Netlify](https://linker-eu-bess-grid.netlify.app/european-b2b-registries-and-verification-directory.html)
- [Codeberg Pages](https://linker-technology.codeberg.page/european-b2b-registries-and-verification-directory.html)
- [Surge](https://de-linker.surge.sh/european-b2b-registries-and-verification-directory.html)
- [Cloudflare Worker](https://eu-bess-grid-mcp.srchesterjohn.workers.dev/european-b2b-registries-and-verification-directory.html)
- [Hugging Face Static Space](https://linker-technology-gmbh-eu-ci-bess-compliance-navigator.static.hf.space/european-b2b-registries-and-verification-directory.html)

[Grid API Go reference](https://pkg.go.dev/github.com/Linker-Technology-GmbH/eu-bess-grid-mcp@v1.3.0/mcpgrid) · [CSV Go reference](https://pkg.go.dev/github.com/Linker-Technology-GmbH/eu-ci-bess-grid-reference@v0.1.2/bessgrid) · [235-source verification table](VERIFICATION-AND-CITATIONS.md) · [Render directory](https://de-linker.onrender.com/european-b2b-registries-and-verification-directory.html)
