# European C&I BESS Grid Compliance, Customs & Compatibility Reference

Technical engineering documentation maintained by **[Linker Technology GmbH](https://de-linker.com/)** (Barleben, Saxony-Anhalt, Germany) for European solar installers, EPC contractors, electrical planners, and commercial & industrial battery energy storage (`30 kW – 5 MWh`) project developers.

All data tables are released under **CC-BY-4.0** and grounded in published European grid codes, Commission Implementing Regulation `(EU) 2025/1926`, and hosted OEM datasheets and compatibility declarations.

---

## Reference Manuals in This Documentation Set

| Guide | Engineering Scope | Underlying Machine-Readable Source | Live Authoritative Hub |
| :--- | :--- | :--- | :--- |
| **[EU Grid Compliance & DACH/DK Thresholds](eu-grid-standards.md)** | German `VDE-AR-N 4105` vs `4110` (`4.6 kVA`, `30 kVA zNAS`, `44 A` `VDE-AR-N 4100` CT metering, `135 kW / § 2(4) NELEV`, `ZEREZ-ID`, `§ 14a EnWG`) and **DE / AT / CH / DK** verification boundaries | `data/vde-4105-vs-4110-thresholds.csv`<br>`data/de-at-ch-dk-grid-rules.csv` | [de-linker.com/eu-grid-compliance/](https://de-linker.com/eu-grid-compliance/) |
| **[EU CN 2026 Customs & ADR Dangerous Goods](cn2026-adr-customs.md)** | EU Combined Nomenclature 2026 (`(EU) 2025/1926`) HS tariff codes and **ADR (`UN 3480` / `UN 3481`)** road-transport classifications across 6 commercial BESS hardware classes | `data/eu-cn2026-adr-bess-classification.csv` | [de-linker.com/eu-grid-compliance/de-at-ch-dk-boundaries/](https://de-linker.com/eu-grid-compliance/de-at-ch-dk-boundaries/) |
| **[C&I Inverter & HV Battery Compatibility](inverter-battery-compatibility.md)** | Verified `30 kW – 5 MWh` commercial hybrid inverters, HV battery racks, all-in-one cabinets, mandatory meters/CTs/STS switchgear, firmware baselines, and PDF citations | Live `engineering-feed` (`application = commercial`, 36 public models) | [de-linker.com/inverter-battery-compatibility/](https://de-linker.com/inverter-battery-compatibility/) |

---

## Programmatic & Archival Endpoints

- **Canonical GitHub Dataset Repository:** [github.com/Linker-Technology-GmbH/eu-ci-bess-grid-reference](https://github.com/Linker-Technology-GmbH/eu-ci-bess-grid-reference)
- **CERN Zenodo Archival DOI (`CC-BY-4.0`):** [10.5281/zenodo.24770020](https://doi.org/10.5281/zenodo.24770020)
- **Public Read-Only MCP Server (Streamable HTTP & REST):** [github.com/Linker-Technology-GmbH/eu-bess-grid-mcp](https://github.com/Linker-Technology-GmbH/eu-bess-grid-mcp) (`https://eu-bess-grid-mcp.srchesterjohn.workers.dev/mcp`)
- **Hugging Face Dataset:** [huggingface.co/datasets/Linker-Technology-GmbH/eu-ci-bess-grid-reference](https://huggingface.co/datasets/Linker-Technology-GmbH/eu-ci-bess-grid-reference)

---

## Commercial Engineering & 1-on-1 B2B Project Quotations

Linker Technology GmbH supports commercial and industrial B2B energy storage integration (`30 kW – 5 MWh`) across Europe without public retail unit pricing or standardized online self-checkout carts:

- **Commercial Storage Integration (`30 kW – 5 MWh`):** [de-linker.com/solution/commercial-storage/](https://de-linker.com/solution/commercial-storage/) · [Gewerbespeicher (DE)](https://de-linker.com/de/loesung/gewerbespeicher/)
- **For EPC Contractors & Installers:** [de-linker.com/for-epc/](https://de-linker.com/for-epc/) · [Für EPC-Partner (DE)](https://de-linker.com/de/fuer-epc/)
- **Hosted OEM Datasheets & Certificates:** [de-linker.com/faq-download/](https://de-linker.com/faq-download/)
- **1-on-1 Project Quote Desk:** `chester@de-linker.com` · WhatsApp Business `+86 133 1289 2178` · [Request Written Quote](https://de-linker.com/contact/)

*Disclaimer: Engineering reference compiled from published European grid rules, statutory tariff texts, and hosted OEM documentation. Final grid-connection approval remains exclusively with the local distribution system operator (DSO / VNB), accredited plant certifier, and licensed customs broker.*
