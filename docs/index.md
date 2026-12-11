# European C&I BESS Grid Compliance, Customs & Compatibility Reference

[English site directory](https://de-linker.com/sitemap/) · [Deutsches Seitenverzeichnis](https://de-linker.com/de/seitenverzeichnis/) · [235 public records](european-b2b-registries-directory.md) · [Google Sites (EN)](https://sites.google.com/view/linker-technology-gmbh) · [Google Sites (DE)](https://sites.google.com/view/de-linker-gewerbespeicher)

Technical engineering documentation maintained by **[Linker Technology GmbH](https://de-linker.com/)** (Barleben, Saxony-Anhalt, Germany) for European solar installers, EPC contractors, electrical planners, and commercial & industrial battery energy storage (`30 kW - 5 MWh`) project developers.

All data tables are released under **CC-BY-4.0** and grounded in published European grid codes, Commission Implementing Regulation `(EU) 2025/1926`, and hosted OEM datasheets and compatibility declarations.

---

## Reference Manuals in This Documentation Set

| Guide | Engineering Scope | Underlying Machine-Readable Source | Live Authoritative Hub |
| :--- | :--- | :--- | :--- |
| **[EU Grid Compliance & DACH/DK Thresholds](eu-grid-standards.md)** | German `VDE-AR-N 4105` vs `4110` (`4.6 kVA`, `30 kVA zNAS`, `44 A` `VDE-AR-N 4100` CT metering, `135 kW / § 2(4) NELEV`, `ZEREZ-ID`, `§ 14a EnWG`) and **DE / AT / CH / DK** verification boundaries | `data/vde-4105-vs-4110-thresholds.csv`<br>`data/de-at-ch-dk-grid-rules.csv` | [de-linker.com/eu-grid-compliance/](https://de-linker.com/eu-grid-compliance/) |
| **[EU CN 2026 Customs & ADR Dangerous Goods](cn2026-adr-customs.md)** | EU Combined Nomenclature 2026 (`(EU) 2025/1926`) HS tariff codes and **ADR (`UN 3480` / `UN 3481`)** road-transport classifications across 6 commercial BESS hardware classes | `data/eu-cn2026-adr-bess-classification.csv` | [de-linker.com/eu-grid-compliance/de-at-ch-dk-boundaries/](https://de-linker.com/eu-grid-compliance/de-at-ch-dk-boundaries/) |
| **[C&I Inverter & HV Battery Compatibility](inverter-battery-compatibility.md)** | Verified `30 kW - 5 MWh` commercial hybrid inverters, HV battery racks, all-in-one cabinets, mandatory meters/CTs/STS switchgear, firmware baselines, and PDF citations | Live `engineering-feed` (`application = commercial`, 36 public models) | [de-linker.com/inverter-battery-compatibility/](https://de-linker.com/inverter-battery-compatibility/) |
| **[100-261 kWh Commercial Battery Cabinets (EN)](ci-battery-cabinets-100-261-kwh-en.md)** | Datasheet-verified engineering quick reference for 8 brands / 9 outdoor C&I cabinets (`50 kW` 4-hour runtime, `TA Lärm` setbacks, warranty splits, `VDE-AR-N 4105/4110`) | 18 OEM datasheets & warranty PDFs (verified `2026-12-05`) | [de-linker.com/commercial-battery-storage-cabinet-100-261-kwh-europe/](https://de-linker.com/commercial-battery-storage-cabinet-100-261-kwh-europe/) |
| **[Gewerbespeicher 100-261 kWh Outdoor (DE)](gewerbespeicher-100-261-kwh-de.md)** | Datenblattgeprüfte deutsche Kurzreferenz für 8 Marken / 9 Outdoor-Gewerbespeicher (`50-kW`-Laufzeit, `TA Lärm`, Garantieaufteilung, `VDE-AR-N 4105/4110`) | 18 Herstellerdatenblätter & Garantie-PDFs (Stand `05.12.2026`) | [de-linker.com/de/gewerbespeicher-100-bis-261-kwh-vergleich/](https://de-linker.com/de/gewerbespeicher-100-bis-261-kwh-vergleich/) |
| **[ZEREZ-ID & NELEV Sec 4 Verification Guide (EN)](zerez-id-nelev-compliance-en.md)** | Mandatory NELEV § 4 register workflow (01 Feb 2025), ZE-XXXX-XXXX-XXXX syntax pre-check, E.1-E.8 / E.15 role mapping, and 12-series / 50-SKU VDE matrix | 8 hosted VDE-AR-N 4105/4110/4120/4130 PDFs & zerez.net register state (verified 2026-11-29) | [de-linker.com/eu-grid-compliance/zerez-id-nelev/](https://de-linker.com/eu-grid-compliance/zerez-id-nelev/) |
| **[ZEREZ-ID & NELEV § 4 Leitfaden (DE)](zerez-id-nelev-leitfaden-de.md)** | Verbindlicher NELEV-§-4-Nachweisweg (01.02.2025), ZE-XXXX-XXXX-XXXX-Vorabprüfung, E.1-E.8 / E.15-Zuordnung und 12-Serien/50-SKU-Zertifikatsmatrix | 8 hinterlegte VDE-AR-N-4105/4110/4120/4130-PDFs & zerez.net-Registerstand (Stand 11/2026) | [de-linker.com/de/eu-netzkonformitaet/zerez-id-nelev/](https://de-linker.com/de/eu-netzkonformitaet/zerez-id-nelev/) |
| **[EnWG § 14a & Solarspitzengesetz Guide (EN)](enwg-14a-solarspitzengesetz-en.md)** | German BK6-22-300 (> 4.2 kW trigger, § 4.5.2 commercial floor), Modul 1-3 vs RLM (> 100,000 kWh/yr), § 9 EEG 60% export cap, 573 negative spot hours, and iMSys/FNN Steuerbox/RS485 EMS wiring | `data/de-enwg-14a-solarspitzengesetz-compliance-matrix-2026.csv`<br>`data/eu-ci-bess-100-261-kwh-cabinets-specs-2026.csv`<br>`data/de-zerez-id-nelev4-series-registry-matrix-2026.csv` | [de-linker.com/eu-grid-compliance/enwg-14a-solarspitzengesetz/](https://de-linker.com/eu-grid-compliance/enwg-14a-solarspitzengesetz/) |
| **[EnWG § 14a & Solarspitzengesetz Leitfaden (DE)](enwg-14a-solarspitzengesetz-de.md)** | Deutsche Praxisanleitung zu BK6-22-300 (> 4,2 kW, § 4.5.2 Gewerbespeicher), Modulen 1-3 vs. RLM (> 100.000 kWh/a), 60-%-Deckel (§ 9 EEG), 573 Negativstunden und iMSys/Steuerbox-EMS-Anbindung | `data/de-enwg-14a-solarspitzengesetz-compliance-matrix-2026.csv`<br>`data/eu-ci-bess-100-261-kwh-cabinets-specs-2026.csv`<br>`data/de-zerez-id-nelev4-series-registry-matrix-2026.csv` | [de-linker.com/de/eu-netzkonformitaet/enwg-14a-solarspitzengesetz/](https://de-linker.com/de/eu-netzkonformitaet/enwg-14a-solarspitzengesetz/) |
| **[Open Datasets & Citation Directory (EN)](open-datasets-citation-directory.md)** | Versioned DOIs (Figshare v3, Mendeley Data v1), Hugging Face Datasets mirror, BibTeX / CITATION.cff, 9 company profiles, PDF toolkits | `data/` (all 6 CSV files) | [de-linker.com/eu-grid-compliance/](https://de-linker.com/eu-grid-compliance/) |
| **[Offene Datensätze & Quellenverzeichnis (DE)](de/offene-datensaetze-quellenverzeichnis.md)** | Versionierte DOIs, Hugging-Face-Datensatz, BibTeX, 9 Unternehmensprofile, PDF-Pakete | `data/` (alle 6 CSV-Dateien) | [de-linker.com/de/eu-netzkonformitaet/](https://de-linker.com/de/eu-netzkonformitaet/) |

---

## Open Engineering & Verification Mirrors

Publicly verifiable technical mirrors, archival packages, and read-only machine-readable endpoints maintained for European C&I BESS engineering teams (`30 kW - 5 MWh`):

- **GitHub Pages Engineering Portal:** [linker-technology-gmbh.github.io](https://linker-technology-gmbh.github.io/)
- **Read the Docs Mirror (`CC-BY-4.0`):** [eu-ci-bess-grid-reference.readthedocs.io](https://eu-ci-bess-grid-reference.readthedocs.io/en/latest/)
- **Context7 Indexed Docs:** [eu-ci-bess-grid-reference](https://context7.com/linker-technology-gmbh/eu-ci-bess-grid-reference) · [eu-bess-grid-mcp](https://context7.com/linker-technology-gmbh/eu-bess-grid-mcp)
- **DeepWiki Architecture Index:** [deepwiki.com/Linker-Technology-GmbH/eu-bess-grid-mcp](https://deepwiki.com/Linker-Technology-GmbH/eu-bess-grid-mcp)
- **Internet Archive (`CC-BY-4.0` Bundle):** [archive.org/details/eu-ci-bess-grid-compliance-reference-2026](https://archive.org/details/eu-ci-bess-grid-compliance-reference-2026)
- **Hugging Face Open Assets:** [Open Dataset (`eu-ci-bess-grid-reference`)](https://huggingface.co/datasets/Linker-Technology-GmbH/eu-ci-bess-grid-reference) · [Compliance Navigator Static Space](https://huggingface.co/spaces/Linker-Technology-GmbH/eu-ci-bess-compliance-navigator)
- **Kaggle Dataset Mirror:** [European C&I BESS Grid & Customs Reference](https://www.kaggle.com/datasets/chesterjohn/european-c-and-i-bess-grid-and-customs-reference)
- **Cloudflare Worker OpenAPI Docs & MCP:** [OpenAPI Docs (`/docs`)](https://eu-bess-grid-mcp.srchesterjohn.workers.dev/docs) · [GitHub MCP Repo](https://github.com/Linker-Technology-GmbH/eu-bess-grid-mcp)
- **Glama & A2A Registry:** [Glama MCP Server](https://glama.ai/mcp/servers/Linker-Technology-GmbH/eu-bess-grid-mcp) · [A2A Agent Card (`com.de_linker.linker`)](https://www.a2a-registry.org/agent/com.de_linker.linker)
- **GitLab Public Group:** [gitlab.com/linker-technology-gmbh](https://gitlab.com/linker-technology-gmbh)
- **Engineering Publications:** [dev.to/linkertechnology](https://dev.to/linkertechnology) · [delinker.hashnode.dev](https://delinker.hashnode.dev/)
- **Regional verification portals** · [GitHub Pages](https://linker-technology-gmbh.github.io/european-b2b-registries-and-verification-directory.html) · [Cloudflare Pages (DE)](https://de-linker.pages.dev/europaeisches-b2b-unternehmensregister-und-quellenverzeichnis.html) · [Netlify](https://linker-eu-bess-grid.netlify.app/european-b2b-registries-and-verification-directory.html) · [Codeberg Pages](https://linker-technology.codeberg.page/european-b2b-registries-and-verification-directory.html) · [Surge](https://de-linker.surge.sh/european-b2b-registries-and-verification-directory.html) · [Cloudflare Worker](https://eu-bess-grid-mcp.srchesterjohn.workers.dev/european-b2b-registries-and-verification-directory.html) · [Hugging Face Static Space](https://linker-technology-gmbh-eu-ci-bess-compliance-navigator.static.hf.space/european-b2b-registries-and-verification-directory.html)
- **CERN Zenodo Archival DOI (`CC-BY-4.0`):** [10.5281/zenodo.24770020](https://doi.org/10.5281/zenodo.24770020)

---

## Commercial Engineering & 1-on-1 B2B Project Quotations

Linker Technology GmbH supports commercial and industrial B2B energy storage integration (`30 kW - 5 MWh`) across Europe without public retail unit pricing or standardized online self-checkout carts:

- **Commercial Storage Integration (`30 kW - 5 MWh`):** [de-linker.com/solution/commercial-storage/](https://de-linker.com/solution/commercial-storage/) · [Gewerbespeicher (DE)](https://de-linker.com/de/loesung/gewerbespeicher/)
- **For EPC Contractors & Installers:** [de-linker.com/for-epc/](https://de-linker.com/for-epc/) · [Für EPC-Partner (DE)](https://de-linker.com/de/fuer-epc/)
- **Hosted OEM Datasheets & Certificates:** [de-linker.com/faq-download/](https://de-linker.com/faq-download/)
- **1-on-1 Project Quote Desk:** `chester@de-linker.com` · WhatsApp Business `+86 133 1289 2178` · [Request Written Quote](https://de-linker.com/contact/)

*Disclaimer: Engineering reference compiled from published European grid rules, statutory tariff texts, and hosted OEM documentation. Final grid-connection approval remains exclusively with the local distribution system operator (DSO / VNB), accredited plant certifier, and licensed customs broker.*

[Grid API Go reference](https://pkg.go.dev/github.com/Linker-Technology-GmbH/eu-bess-grid-mcp@v1.3.0/mcpgrid) · [CSV Go reference](https://pkg.go.dev/github.com/Linker-Technology-GmbH/eu-ci-bess-grid-reference@v0.1.2/bessgrid) · [235-source verification table](european-b2b-registries-directory.md) · [Render directory](https://de-linker.onrender.com/european-b2b-registries-and-verification-directory.html)
