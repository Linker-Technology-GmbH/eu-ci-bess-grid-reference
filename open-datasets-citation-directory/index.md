# Open Datasets, DOI Registry & External Citation Directory (2026)

[235 public records](https://linker-technology-gmbh.github.io/eu-ci-bess-grid-reference/european-b2b-registries-directory/index.md) in four groups. [English site directory](https://de-linker.com/sitemap/) · [Deutsches Seitenverzeichnis](https://de-linker.com/de/seitenverzeichnis/)

[English site directory](https://de-linker.com/sitemap/) · [Deutsches Seitenverzeichnis](https://de-linker.com/de/seitenverzeichnis/)

**Version:** `v2026.12` | **Reviewed:** `2026-12-09` | **License:** CC-BY-4.0 | **Maintainer:** [Linker Technology GmbH](https://de-linker.com/about/) | **Deutsche Fassung:** [Offene Datensätze & Quellenverzeichnis](https://linker-technology-gmbh.github.io/eu-ci-bess-grid-reference/de/offene-datensaetze-quellenverzeichnis/index.md)

What this directory covers

Open datasets with DOIs, third-party company profiles and self-published engineering documents that refer to Linker Technology GmbH (Barleben, Germany). Each entry is paired with the de-linker.com page that holds the current engineering content, so installers and EPC contractors working on commercial and utility storage projects from 30 kW to 5 MWh can cite a fixed dataset version or check a supplier record in one place.

______________________________________________________________________

## 1. Scope & methodology

### Inclusion rules

A record is listed here when it meets all of the following:

1. It names Linker Technology GmbH as publisher, author or listed company.
1. It is reachable without a login on the review date (`2026-12-09`).
1. It can be paired with one canonical page on de-linker.com that covers the same subject in more depth.

This documentation site is not listed as its own external record. Its source tables appear in Section 2 as repository CSV files instead.

### How the pairing works

Each external record points to exactly one canonical page. Dataset records map to the engineering hub whose tables they contain. Directory and review profiles map to the company or audience page that matches the profile category (for example, an electrical wholesale listing maps to the installer page). Documentation mirrors map to the download index or the PDF they summarise.

### How to cite

| Record type                                      | What to cite                                                             | Why                                                                                                    |
| ------------------------------------------------ | ------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------ |
| Dataset with a registered DOI                    | The version-specific DOI (for example `10.6084/m9.figshare.35233933.v3`) | A versioned DOI keeps pointing at the same files after a newer version is published.                   |
| Open dataset mirror without a DOI (Hugging Face) | The dataset URL, plus the commit revision and access date                | The `main` branch of a dataset repository can change; the revision hash pins the exact files you used. |
| Company or directory profile                     | URL plus access date                                                     | Profiles change without version numbers.                                                               |
| Repository CSV in `data/`                        | GitHub URL of the file plus the release tag or commit                    | Files in `main` can change between releases.                                                           |

______________________________________________________________________

## 2. Open datasets & DOI version registry

### 2.1 Registered DOIs and open dataset mirrors

| Record                                                                                                                                                                     | Identifier                                                                               | Version                    | Files                                    | License   | Canonical page                                                                                      |
| -------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------- | -------------------------- | ---------------------------------------- | --------- | --------------------------------------------------------------------------------------------------- |
| [Figshare dataset](https://figshare.com/articles/dataset/European_C_I_BESS_Grid_Compliance_Customs_Classification_OEM_Compatibility_Open_Reference_Dataset_2026_/35233933) | DOI [`10.6084/m9.figshare.35233933.v3`](https://doi.org/10.6084/m9.figshare.35233933.v3) | 3                          | 19                                       | CC BY 4.0 | [EU Grid Compliance Hub](https://de-linker.com/eu-grid-compliance/)                                 |
| [Mendeley Data dataset](https://data.mendeley.com/datasets/hr3xxt24r8/1)                                                                                                   | DOI [`10.17632/hr3xxt24r8.1`](https://doi.org/10.17632/hr3xxt24r8.1)                     | 1                          | 7 (3 CSV, 2 Markdown, README, CITATION)  | CC BY 4.0 | [Inverter & HV Battery Compatibility Matrix](https://de-linker.com/inverter-battery-compatibility/) |
| [Hugging Face Datasets `eu-ci-bess-grid-reference`](https://huggingface.co/datasets/Linker-Technology-GmbH/eu-ci-bess-grid-reference)                                      | Dataset repository `Linker-Technology-GmbH/eu-ci-bess-grid-reference` (no DOI)           | `main`, revision `4043362` | 6 (3 CSV, README, CITATION.cff, LICENSE) | CC BY 4.0 | [DE / AT / CH / DK Boundaries](https://de-linker.com/eu-grid-compliance/de-at-ch-dk-boundaries/)    |

Record titles on `2026-12-09` (DataCite for the two DOIs, dataset card for Hugging Face):

- Figshare v3: *European C&I BESS Grid Compliance, 100-261 kWh Cabinets, ZEREZ-ID, EnWG § 14a & OEM Compatibility Open Reference Dataset (2026, v2)*
- Mendeley Data v1: *European Commercial Battery Energy Storage (C&I BESS) Grid Compliance Thresholds, DACH/DK Boundaries, and EU CN 2026 / ADR Classification Reference Tables*
- Hugging Face Datasets: *European C&I BESS Grid Compliance & EU CN 2026 / ADR Reference*. Its three CSV files (`vde-4105-vs-4110-thresholds.csv`, `de-at-ch-dk-grid-rules.csv`, `eu-cn2026-adr-bess-classification.csv`) were byte-identical to the files in `data/` on the review date. Cite the dataset URL with the revision hash.

### 2.2 Repository CSV files (`data/`)

All six files are UTF-8, comma-separated, with `snake_case` headers. Row counts exclude the header.

| File                                                                                                                                                                                                        | Rows x columns | Content                                                                                                                                                                                                       | Canonical page                                                                                                |
| ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------- |
| [`vde-4105-vs-4110-thresholds.csv`](https://github.com/Linker-Technology-GmbH/eu-ci-bess-grid-reference/blob/main/data/vde-4105-vs-4110-thresholds.csv)                                                     | 4 x 5          | German low-voltage vs medium-voltage transition lines: single-phase unbalance (4.6 kVA), NA protection (30 kVA zNAS), direct metering (44 A) and plant certification forms (E.1 to E.15, 135 kW NELEV route). | [VDE-AR-N 4105 vs 4110](https://de-linker.com/eu-grid-compliance/vde-ar-n-4105-vs-4110/)                      |
| [`de-at-ch-dk-grid-rules.csv`](https://github.com/Linker-Technology-GmbH/eu-ci-bess-grid-reference/blob/main/data/de-at-ch-dk-grid-rules.csv)                                                               | 4 x 5          | Governing framework and verification boundary for Germany, Austria, Switzerland and Denmark.                                                                                                                  | [DE / AT / CH / DK Boundaries](https://de-linker.com/eu-grid-compliance/de-at-ch-dk-boundaries/)              |
| [`eu-cn2026-adr-bess-classification.csv`](https://github.com/Linker-Technology-GmbH/eu-ci-bess-grid-reference/blob/main/data/eu-cn2026-adr-bess-classification.csv)                                         | 6 x 5          | EU CN 2026 tariff code and ADR status (UN 3480 / UN 3481 or non-dangerous) for six BESS equipment classes.                                                                                                    | [DE / AT / CH / DK Boundaries](https://de-linker.com/eu-grid-compliance/de-at-ch-dk-boundaries/)              |
| [`eu-ci-bess-100-261-kwh-cabinets-specs-2026.csv`](https://github.com/Linker-Technology-GmbH/eu-ci-bess-grid-reference/blob/main/data/eu-ci-bess-100-261-kwh-cabinets-specs-2026.csv)                       | 9 x 21         | Nine outdoor C&I cabinets from eight brands: capacity, 50 kW runtime with and without auxiliary load, TA Lärm setbacks, warranty split and VDE certificates.                                                  | [100-261 kWh Cabinets Compared](https://de-linker.com/commercial-battery-storage-cabinet-100-261-kwh-europe/) |
| [`de-zerez-id-nelev4-series-registry-matrix-2026.csv`](https://github.com/Linker-Technology-GmbH/eu-ci-bess-grid-reference/blob/main/data/de-zerez-id-nelev4-series-registry-matrix-2026.csv)               | 12 x 17        | Twelve inverter and BESS series (50 SKUs) with VDE-AR-N 4105 / 4110 certificate numbers, ZEREZ-ID scope and evidence status.                                                                                  | [ZEREZ-ID & NELEV Hub](https://de-linker.com/eu-grid-compliance/zerez-id-nelev/)                              |
| [`de-enwg-14a-solarspitzengesetz-compliance-matrix-2026.csv`](https://github.com/Linker-Technology-GmbH/eu-ci-bess-grid-reference/blob/main/data/de-enwg-14a-solarspitzengesetz-compliance-matrix-2026.csv) | 10 x 12        | Four EnWG § 14a tariff regimes (Modul 1, 2, 3 and C&I RLM) and six equipment and control interface rows, including the 60% export cap under § 9 EEG.                                                          | [EnWG § 14a & Solarspitzengesetz Hub](https://de-linker.com/eu-grid-compliance/enwg-14a-solarspitzengesetz/)  |

### 2.3 BibTeX

```
@dataset{linker_figshare_2026_v2,
  author    = {John, Chester},
  organization = {Linker Technology GmbH},
  title     = {European C\&I BESS Grid Compliance, 100-261 kWh Cabinets, ZEREZ-ID,
               EnWG § 14a \& OEM Compatibility Open Reference Dataset (2026, v2)},
  publisher = {figshare},
  year      = {2026},
  version   = {3},
  doi       = {10.6084/m9.figshare.35233933.v3},
  url       = {https://doi.org/10.6084/m9.figshare.35233933.v3},
  note      = {CC BY 4.0}
}

@dataset{linker_mendeley_2026_v1,
  author    = {John, Chester},
  organization = {Linker Technology GmbH},
  title     = {European Commercial Battery Energy Storage (C\&I BESS) Grid Compliance
               Thresholds, DACH/DK Boundaries, and EU CN 2026 / ADR Classification
               Reference Tables},
  publisher = {Mendeley Data},
  year      = {2026},
  version   = {1},
  doi       = {10.17632/hr3xxt24r8.1},
  url       = {https://doi.org/10.17632/hr3xxt24r8.1},
  note      = {CC BY 4.0}
}

@misc{linker_huggingface_2026,
  author       = {{Linker Technology GmbH}},
  title        = {European C\&I BESS Grid Compliance \& EU CN 2026 / ADR Reference},
  howpublished = {\url{https://huggingface.co/datasets/Linker-Technology-GmbH/eu-ci-bess-grid-reference}},
  publisher    = {Hugging Face},
  year         = {2026},
  note         = {CC BY 4.0; 3 CSV files; revision 404336216f090ce0b2efc8c79dae812d132f989d; accessed 2026-12-09}
}
```

### 2.4 `CITATION.cff` (proposed update for `v2026.12`)

```
cff-version: 1.2.0
message: "If you use these European C&I battery storage reference tables, please cite the versioned dataset DOI."
title: "European C&I BESS Grid Compliance & Customs Classification Reference (VDE-AR-N 4105/4110, DE/AT/CH/DK, EU CN 2026, ADR)"
type: dataset
authors:
  - name: "Linker Technology GmbH"
    address: "Steinfeldstraße 3"
    post-code: "39179"
    city: "Barleben"
    country: "DE"
    website: "https://de-linker.com/"
    email: "chester@de-linker.com"
version: "2026.12"
date-released: "2026-12-02"
license: CC-BY-4.0
url: "https://de-linker.com/eu-grid-compliance/"
repository-code: "https://github.com/Linker-Technology-GmbH/eu-ci-bess-grid-reference"
identifiers:
  - type: doi
    value: "10.6084/m9.figshare.35233933.v3"
    description: "Figshare dataset, version 3 (19 files)"
  - type: doi
    value: "10.17632/hr3xxt24r8.1"
    description: "Mendeley Data dataset, version 1 (7 files)"
  - type: url
    value: "https://huggingface.co/datasets/Linker-Technology-GmbH/eu-ci-bess-grid-reference"
    description: "Hugging Face Datasets mirror (3 CSV files, CC-BY-4.0)"
keywords:
  - "commercial battery storage"
  - "VDE-AR-N 4105"
  - "VDE-AR-N 4110"
  - "ZEREZ-ID"
  - "EnWG 14a"
  - "EU grid compliance"
```

______________________________________________________________________

## 3. Verified European industry & corporate profiles

Each note says what the profile is useful for during supplier checks. A profile supports due diligence on the company; it does not replace grid-code evidence such as ZEREZ-ID entries or unit certificates.

| Profile                                                                                                             | Record type                                             | Engineering verification note                                                                                                                     | Canonical page                                                                            |
| ------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------- |
| [ENF Solar](https://www.enfsolar.com/linker)                                                                        | Solar and storage trade directory                       | Compare the listed company name and address with your vendor master data before you send a request for quotation on a commercial storage package. | [Commercial Storage Solutions](https://de-linker.com/solution/commercial-storage/)        |
| [SecondSol](https://www.secondsol.com/de/business_directory_list/view_user_vendor,Linker-Technology-GmbH,75802.htm) | PV marketplace business directory                       | Vendor record 75802 lets you match marketplace offers for storage components to the same legal entity.                                            | [C&I Storage Systems Catalog](https://de-linker.com/product-category/commercial-storage/) |
| [ProvenExpert](https://www.provenexpert.com/de-de/linker-technology-gmbh/)                                          | Customer review profile                                 | Check the date and project context of individual reviews when you assess delivery and support history.                                            | [About Linker Technology GmbH](https://de-linker.com/about/)                              |
| [11880.com](https://www.11880.com/branchenbuch/barleben/250424085B114309018/linker-technology-gmbh.html)            | German business directory (Barleben)                    | Use the entry to confirm the trading address Steinfeldstraße 3, 39179 Barleben against delivery and invoicing records.                            | [About Linker Technology GmbH](https://de-linker.com/about/)                              |
| [TheOrg](https://theorg.com/org/linker-technology-gmbh)                                                             | Organisation profile                                    | Shows who represents the company, which helps when you schedule a technical clarification before design freeze.                                   | [Company Capability](https://de-linker.com/about/capability/)                             |
| [LinkCentre](https://www.linkcentre.com/profile/linkertechnology/)                                                  | Web directory profile                                   | The profile links to de-linker.com, so you can confirm the official domain before accepting documents sent by email.                              | [de-linker.com](https://de-linker.com/)                                                   |
| [CitableESG](https://www.citableesg.com/org/linker-technology-gmbh)                                                 | ESG organisation record                                 | Tender teams on utility-scale storage projects can cite this record in the supplier section of sustainability questionnaires.                     | [Utility-Scale Storage Solutions](https://de-linker.com/solution/utility-storage/)        |
| [EnergyStartups.co](https://www.energystartups.co/startups/427d751b-083b-405d-894c-82b047e229ae)                    | Energy company database                                 | EPC prequalification forms that ask for independent company references can point to this entry.                                                   | [For EPC Contractors](https://de-linker.com/for-epc/)                                     |
| [Finderr.de](https://www.finderr.de/linker.com-elektrogrosshandel-barleben-linker-technology-gmbh-101982282)        | German business directory (Elektrogroßhandel, Barleben) | The listing classifies the company as electrical wholesale, which installers can check before opening a trade account.                            | [For Installers](https://de-linker.com/for-installer/)                                    |

______________________________________________________________________

## 4. Technical documentation & self-published PDF toolkits

### 4.1 External documentation mirrors

| Mirror                                                                                    | Content                                                                                             | Canonical page                                                                                                                                             |
| ----------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------- |
| [GitBook](https://linker-technology-gmbh.gitbook.io/de-linker)                            | Engineering FAQ and parameter matrices with links to hosted datasheets and certificates.            | [FAQ & Downloads](https://de-linker.com/faq-download/)                                                                                                     |
| [Slides.com deck](https://slides.com/delinker/european-bess-inverter-supply-architecture) | *European BESS inverter supply architecture*: slide version of the storage and inverter comparison. | [B2B Storage & Inverter Comparison 2026 (PDF, EN)](https://de-linker.com/downloads/engineering-toolkit/linker-b2b-storage-inverter-comparison-2026-en.pdf) |

The guides on this documentation site (Read the Docs) render the repository CSV files listed in Section 2.2.

### 4.2 Engineering toolkit PDFs on de-linker.com

| Topic                                         | English                                                                                                                   | German                                                                                                                       |
| --------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------- |
| Storage and inverter comparison 2026          | [PDF (EN)](https://de-linker.com/downloads/engineering-toolkit/linker-b2b-storage-inverter-comparison-2026-en.pdf)        | [PDF (DE)](https://de-linker.com/downloads/engineering-toolkit/linker-gewerbe-heimspeicher-vergleich-2026-de.pdf)            |
| C&I storage project intake sheet              | [PDF (EN)](https://de-linker.com/downloads/engineering-toolkit/linker-ci-storage-project-intake-sheet-en.pdf)             | [PDF (DE)](https://de-linker.com/downloads/engineering-toolkit/linker-projekterfassungsbogen-gewerbespeicher-de.pdf)         |
| Inverter-battery compatibility list (2026-11) | [PDF (EN)](https://de-linker.com/downloads/engineering-toolkit/linker-inverter-battery-compatibility-list-2026-11-en.pdf) | [PDF (DE)](https://de-linker.com/downloads/engineering-toolkit/linker-speicher-freigabeliste-kompatibilitaet-2026-11-de.pdf) |
| Suite 5: 100-261 kWh C&I battery cabinets     | [PDF (EN)](https://de-linker.com/downloads/engineering-toolkit/linker-eu-ci-battery-cabinets-100-261-kwh-2026-en.pdf)     | [PDF (DE)](https://de-linker.com/downloads/engineering-toolkit/linker-eu-gewerbespeicher-100-261-kwh-2026-de.pdf)            |
| Suite 6: ZEREZ-ID & NELEV § 4                 | [PDF (EN)](https://de-linker.com/downloads/engineering-toolkit/linker-eu-zerez-id-nelev-4-compliance-2026-en.pdf)         | [PDF (DE)](https://de-linker.com/downloads/engineering-toolkit/linker-eu-zerez-id-nelev-4-leitfaden-2026-de.pdf)             |
| Suite 7: EnWG § 14a & Solarspitzengesetz      | [PDF (EN)](https://de-linker.com/downloads/engineering-toolkit/linker-eu-enwg-14a-solarspitzengesetz-guide-2026-en.pdf)   | [PDF (DE)](https://de-linker.com/downloads/engineering-toolkit/linker-eu-enwg-14a-solarspitzengesetz-leitfaden-2026-de.pdf)  |

______________________________________________________________________

## 5. CC-BY-4.0 license, legal imprint & maintenance log

### License

Text and tables on this page and the CSV files in `data/` are published under [Creative Commons Attribution 4.0 International (CC-BY-4.0)](https://creativecommons.org/licenses/by/4.0/). Attribute as "Linker Technology GmbH, EU C&I BESS Grid Compliance & Compatibility Reference, v2026.12". Third-party profiles listed in Section 3 remain under the terms of their platforms.

### Imprint

Linker Technology GmbH\
Steinfeldstraße 3, 39179 Barleben, Germany\
Email: [chester@de-linker.com](mailto:chester@de-linker.com)\
Company pages: [About](https://de-linker.com/about/) · [Capability](https://de-linker.com/about/capability/) · [Contact](https://de-linker.com/contact/)

Scope: B2B commercial and utility battery storage from 30 kW to 5 MWh for installers and EPC contractors. Final grid-connection approval stays with the local distribution system operator (DSO / VNB) and the accredited plant certifier.

### Maintenance log

| Date       | Version  | Change                                                                                                                                                                                                                                                                      |
| ---------- | -------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 2026-12-02 | v2026.12 | `CITATION.cff` released with version 2026.12.                                                                                                                                                                                                                               |
| 2026-12-09 | v2026.12 | Directory added: three dataset records (Figshare v2, Mendeley Data v1, Hugging Face Datasets mirror), nine company profiles, two documentation mirrors and six repository CSV summaries. DataCite metadata for both registered DOIs checked.                                |
| 2026-12-09 | v2026.12 | Dataset record 3 replaced: the earlier university repository collection and its reserved DOI were withdrawn by the host and returned HTTP 404. The record now points to the Hugging Face Datasets mirror (HTTP 200, CC-BY-4.0); BibTeX and `CITATION.cff` examples updated. |

Next review: with the next dataset version, or when a DOI is registered for the Hugging Face mirror, whichever comes first.
