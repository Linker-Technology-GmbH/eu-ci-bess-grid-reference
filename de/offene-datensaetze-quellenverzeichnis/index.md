# Offene Datensätze, DOI-Register & externes Quellenverzeichnis (2026)

Im [Quellenverzeichnis mit 235 Einträgen](https://linker-technology-gmbh.github.io/eu-ci-bess-grid-reference/european-b2b-registries-directory/index.md) finden Sie die vier Quellengruppen. [Deutsches Seitenverzeichnis](https://de-linker.com/de/seitenverzeichnis/) · [Englisches Seitenverzeichnis](https://de-linker.com/sitemap/)

[Deutsches Seitenverzeichnis](https://de-linker.com/de/seitenverzeichnis/) · [Englisches Seitenverzeichnis](https://de-linker.com/sitemap/)

**Version:** `v2026.12` | **Prüfstand:** `09.12.2026` | **Lizenz:** CC-BY-4.0 | **Herausgeber:** [Linker Technology GmbH](https://de-linker.com/de/ueber-uns/) | **English version:** [Open Datasets & Citation Directory](https://linker-technology-gmbh.github.io/eu-ci-bess-grid-reference/open-datasets-citation-directory/index.md)

Inhalt dieses Verzeichnisses

Offene Datensätze mit DOI, Unternehmensprofile auf Drittplattformen und selbst veröffentlichte Engineering-Dokumente, die sich auf die Linker Technology GmbH (Barleben, Deutschland) beziehen. Jeder Eintrag ist der Fachseite auf de-linker.com zugeordnet, die den aktuellen technischen Inhalt enthält. So können Sie als Installateur oder EPC-Partner in Gewerbe- und Großspeicherprojekten von 30 kW bis 5 MWh eine feste Datensatzversion zitieren oder einen Lieferanteneintrag an einer Stelle prüfen.

______________________________________________________________________

## 1. Geltungsbereich & Methodik

### Aufnahmekriterien

Ein Eintrag wird hier geführt, wenn alle folgenden Punkte zutreffen:

1. Er nennt die Linker Technology GmbH als Herausgeber, Autor oder gelistetes Unternehmen.
1. Er ist am Prüfstichtag (`09.12.2026`) ohne Anmeldung abrufbar.
1. Er lässt sich genau einer Fachseite auf de-linker.com zuordnen, die dasselbe Thema ausführlicher behandelt.

Diese Dokumentationsseite wird nicht als eigener externer Eintrag geführt. Ihre Quelltabellen erscheinen stattdessen in Abschnitt 2 als CSV-Dateien des Repositorys.

### Zuordnungsregel

Jeder externe Eintrag verweist auf genau eine Referenzseite. Datensätze zeigen auf den Fachbereich, dessen Tabellen sie enthalten. Verzeichnis- und Bewertungsprofile zeigen auf die Unternehmens- oder Zielgruppenseite, die zur Profilkategorie passt (ein Eintrag als Elektrogroßhandel zeigt zum Beispiel auf die Seite für Installateure). Dokumentations-Mirrors zeigen auf den Dokumentenindex oder das PDF, das sie zusammenfassen.

### Zitierweise

| Eintragstyp                                      | Zitieren Sie                                                     | Begründung                                                                                                         |
| ------------------------------------------------ | ---------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------ |
| Datensatz mit registrierter DOI                  | Die versionsgenaue DOI (z. B. `10.6084/m9.figshare.35233933.v3`) | Eine versionierte DOI verweist auch nach Erscheinen einer neuen Version auf dieselben Dateien.                     |
| Offener Datensatz-Mirror ohne DOI (Hugging Face) | Die Datensatz-URL, ergänzt um Commit-Revision und Abrufdatum     | Der Zweig `main` eines Datensatz-Repositorys kann sich ändern; der Revisions-Hash fixiert die verwendeten Dateien. |
| Unternehmens- oder Verzeichnisprofil             | URL und Abrufdatum                                               | Profile ändern sich ohne Versionsnummer.                                                                           |
| CSV-Datei im Repository (`data/`)                | GitHub-URL der Datei sowie Release-Tag oder Commit               | Dateien im Zweig `main` können sich zwischen Releases ändern.                                                      |

______________________________________________________________________

## 2. Offene Datensätze & DOI-Versionsregister

### 2.1 Registrierte DOIs und offene Datensatz-Mirrors

| Eintrag                                                                                                                                                                      | Kennung                                                                                  | Version                    | Dateien                                  | Lizenz    | Referenzseite                                                                                               |
| ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------- | -------------------------- | ---------------------------------------- | --------- | ----------------------------------------------------------------------------------------------------------- |
| [Figshare-Datensatz](https://figshare.com/articles/dataset/European_C_I_BESS_Grid_Compliance_Customs_Classification_OEM_Compatibility_Open_Reference_Dataset_2026_/35233933) | DOI [`10.6084/m9.figshare.35233933.v3`](https://doi.org/10.6084/m9.figshare.35233933.v3) | 3                          | 19                                       | CC BY 4.0 | [EU-Netzkonformität](https://de-linker.com/de/eu-netzkonformitaet/)                                         |
| [Mendeley-Data-Datensatz](https://data.mendeley.com/datasets/hr3xxt24r8/1)                                                                                                   | DOI [`10.17632/hr3xxt24r8.1`](https://doi.org/10.17632/hr3xxt24r8.1)                     | 1                          | 7 (3 CSV, 2 Markdown, README, CITATION)  | CC BY 4.0 | [Wechselrichter-Speicher-Kompatibilität](https://de-linker.com/de/wechselrichter-speicher-kompatibilitaet/) |
| [Hugging-Face-Datensatz `eu-ci-bess-grid-reference`](https://huggingface.co/datasets/Linker-Technology-GmbH/eu-ci-bess-grid-reference)                                       | Datensatz-Repository `Linker-Technology-GmbH/eu-ci-bess-grid-reference` (ohne DOI)       | `main`, Revision `4043362` | 6 (3 CSV, README, CITATION.cff, LICENSE) | CC BY 4.0 | [DE / AT / CH / DK Abgrenzung](https://de-linker.com/de/eu-netzkonformitaet/de-at-ch-dk-abgrenzung/)        |

Titel der Einträge (Stand `09.12.2026`; DataCite für beide DOIs, Datensatzkarte für Hugging Face):

- Figshare v3: *European C&I BESS Grid Compliance, 100-261 kWh Cabinets, ZEREZ-ID, EnWG § 14a & OEM Compatibility Open Reference Dataset (2026, v2)*
- Mendeley Data v1: *European Commercial Battery Energy Storage (C&I BESS) Grid Compliance Thresholds, DACH/DK Boundaries, and EU CN 2026 / ADR Classification Reference Tables*
- Hugging Face Datasets: *European C&I BESS Grid Compliance & EU CN 2026 / ADR Reference*. Die drei CSV-Dateien (`vde-4105-vs-4110-thresholds.csv`, `de-at-ch-dk-grid-rules.csv`, `eu-cn2026-adr-bess-classification.csv`) waren am Prüfstichtag bytegleich mit den Dateien in `data/`. Zitieren Sie die Datensatz-URL mit Revisions-Hash.

### 2.2 CSV-Dateien im Repository (`data/`)

Alle sechs Dateien sind UTF-8-kodiert, kommagetrennt und verwenden `snake_case`-Spaltennamen. Die Zeilenzahl versteht sich ohne Kopfzeile.

| Datei                                                                                                                                                                                                       | Zeilen x Spalten | Inhalt                                                                                                                                                                                                  | Referenzseite                                                                                                       |
| ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------- |
| [`vde-4105-vs-4110-thresholds.csv`](https://github.com/Linker-Technology-GmbH/eu-ci-bess-grid-reference/blob/main/data/vde-4105-vs-4110-thresholds.csv)                                                     | 4 x 5            | Übergangsgrenzen zwischen Nieder- und Mittelspannung in Deutschland: Schieflast (4,6 kVA), NA-Schutz (30 kVA, zNAS), Direktmessung (44 A) sowie Anlagennachweise (E.1 bis E.15, 135-kW-Weg nach NELEV). | [VDE-AR-N 4105 vs. 4110](https://de-linker.com/de/eu-netzkonformitaet/vde-ar-n-4105-vs-4110/)                       |
| [`de-at-ch-dk-grid-rules.csv`](https://github.com/Linker-Technology-GmbH/eu-ci-bess-grid-reference/blob/main/data/de-at-ch-dk-grid-rules.csv)                                                               | 4 x 5            | Regelwerk und Prüfgrenze für Deutschland, Österreich, die Schweiz und Dänemark.                                                                                                                         | [DE / AT / CH / DK Abgrenzung](https://de-linker.com/de/eu-netzkonformitaet/de-at-ch-dk-abgrenzung/)                |
| [`eu-cn2026-adr-bess-classification.csv`](https://github.com/Linker-Technology-GmbH/eu-ci-bess-grid-reference/blob/main/data/eu-cn2026-adr-bess-classification.csv)                                         | 6 x 5            | KN-2026-Zolltarifnummer und ADR-Status (UN 3480 / UN 3481 oder kein Gefahrgut) für sechs Geräteklassen.                                                                                                 | [DE / AT / CH / DK Abgrenzung](https://de-linker.com/de/eu-netzkonformitaet/de-at-ch-dk-abgrenzung/)                |
| [`eu-ci-bess-100-261-kwh-cabinets-specs-2026.csv`](https://github.com/Linker-Technology-GmbH/eu-ci-bess-grid-reference/blob/main/data/eu-ci-bess-100-261-kwh-cabinets-specs-2026.csv)                       | 9 x 21           | Neun Outdoor-Gewerbespeicher von acht Marken: Kapazität, Laufzeit bei 50 kW mit und ohne Hilfsenergie, TA-Lärm-Abstände, Garantieaufteilung und VDE-Zertifikate.                                        | [Gewerbespeicher 100 bis 261 kWh im Vergleich](https://de-linker.com/de/gewerbespeicher-100-bis-261-kwh-vergleich/) |
| [`de-zerez-id-nelev4-series-registry-matrix-2026.csv`](https://github.com/Linker-Technology-GmbH/eu-ci-bess-grid-reference/blob/main/data/de-zerez-id-nelev4-series-registry-matrix-2026.csv)               | 12 x 17          | Zwölf Wechselrichter- und Speicherserien (50 SKUs) mit Zertifikatsnummern nach VDE-AR-N 4105 / 4110, ZEREZ-ID-Bereich und Nachweisstatus.                                                               | [ZEREZ-ID & NELEV](https://de-linker.com/de/eu-netzkonformitaet/zerez-id-nelev/)                                    |
| [`de-enwg-14a-solarspitzengesetz-compliance-matrix-2026.csv`](https://github.com/Linker-Technology-GmbH/eu-ci-bess-grid-reference/blob/main/data/de-enwg-14a-solarspitzengesetz-compliance-matrix-2026.csv) | 10 x 12          | Vier Netzentgeltmodelle nach § 14a EnWG (Modul 1, 2, 3 und Gewerbe-RLM) und sechs Zeilen zu Geräten und Steuerschnittstellen, einschließlich der 60-%-Einspeisegrenze nach § 9 EEG.                     | [EnWG § 14a & Solarspitzengesetz](https://de-linker.com/de/eu-netzkonformitaet/enwg-14a-solarspitzengesetz/)        |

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

### 2.4 `CITATION.cff` (vorgeschlagene Aktualisierung für `v2026.12`)

Den vollständigen Block finden Sie in der [englischen Fassung, Abschnitt 2.4](https://linker-technology-gmbh.github.io/eu-ci-bess-grid-reference/open-datasets-citation-directory/index.md). Er ergänzt die bestehende Datei um die Anschrift Steinfeldstraße 3, 39179 Barleben sowie um die Kennungen `10.6084/m9.figshare.35233933.v3`, `10.17632/hr3xxt24r8.1` und die URL des Hugging-Face-Datensatzes. Version (`2026.12`), Veröffentlichungsdatum (`2026-12-02`) und Lizenz (`CC-BY-4.0`) bleiben unverändert.

______________________________________________________________________

## 3. Geprüfte europäische Branchen- & Unternehmensprofile

Jeder Hinweis beschreibt, wofür Sie das Profil bei der Lieferantenprüfung nutzen können. Ein Profil unterstützt die Prüfung des Unternehmens; Netzanschlussnachweise wie ZEREZ-ID-Einträge oder Einheitenzertifikate ersetzt es nicht.

| Profil                                                                                                              | Eintragstyp                                       | Technischer Prüfhinweis                                                                                                                | Referenzseite                                                                                   |
| ------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------- |
| [ENF Solar](https://www.enfsolar.com/linker)                                                                        | Branchenverzeichnis Solar und Speicher            | Gleichen Sie Firmenname und Anschrift mit Ihren Lieferantenstammdaten ab, bevor Sie ein Angebot für ein Gewerbespeicherpaket anfragen. | [Gewerbespeicher-Lösungen](https://de-linker.com/de/loesung/gewerbespeicher/)                   |
| [SecondSol](https://www.secondsol.com/de/business_directory_list/view_user_vendor,Linker-Technology-GmbH,75802.htm) | Händlerverzeichnis eines PV-Marktplatzes          | Mit der Anbieternummer 75802 ordnen Sie Marktplatzangebote für Speicherkomponenten derselben juristischen Person zu.                   | [Produktkategorie Gewerbespeicher](https://de-linker.com/de/produkt-kategorie/gewerbespeicher/) |
| [ProvenExpert](https://www.provenexpert.com/de-de/linker-technology-gmbh/)                                          | Bewertungsprofil                                  | Prüfen Sie Datum und Projektbezug einzelner Bewertungen, wenn Sie Liefer- und Servicehistorie einschätzen.                             | [de-linker.com/de/](https://de-linker.com/de/)                                                  |
| [11880.com](https://www.11880.com/branchenbuch/barleben/250424085B114309018/linker-technology-gmbh.html)            | Branchenbuch (Barleben)                           | Gleichen Sie die Geschäftsanschrift Steinfeldstraße 3, 39179 Barleben mit Ihren Liefer- und Rechnungsdaten ab.                         | [Über uns](https://de-linker.com/de/ueber-uns/)                                                 |
| [TheOrg](https://theorg.com/org/linker-technology-gmbh)                                                             | Organisationsprofil                               | Zeigt, wer das Unternehmen vertritt; das hilft Ihnen, eine technische Abstimmung vor dem Planungsabschluss anzusetzen.                 | [Leistungsfähigkeit](https://de-linker.com/de/ueber-uns/leistungsfaehigkeit/)                   |
| [LinkCentre](https://www.linkcentre.com/profile/linkertechnology/)                                                  | Webverzeichnisprofil                              | Das Profil verweist auf de-linker.com; so bestätigen Sie die offizielle Domain, bevor Sie per E-Mail erhaltene Unterlagen übernehmen.  | [de-linker.com/de/](https://de-linker.com/de/)                                                  |
| [CitableESG](https://www.citableesg.com/org/linker-technology-gmbh)                                                 | ESG-Organisationseintrag                          | Ausschreibungsteams in Großspeicherprojekten können diesen Eintrag im Lieferantenteil von Nachhaltigkeitsfragebögen angeben.           | [Großspeicher-Lösungen](https://de-linker.com/de/loesung/grossspeicher/)                        |
| [EnergyStartups.co](https://www.energystartups.co/startups/427d751b-083b-405d-894c-82b047e229ae)                    | Unternehmensdatenbank Energie                     | Präqualifikationsbögen für EPC-Vergaben, die unabhängige Unternehmensreferenzen verlangen, können auf diesen Eintrag verweisen.        | [Für EPC-Partner](https://de-linker.com/de/fuer-epc/)                                           |
| [Finderr.de](https://www.finderr.de/linker.com-elektrogrosshandel-barleben-linker-technology-gmbh-101982282)        | Branchenverzeichnis (Elektrogroßhandel, Barleben) | Der Eintrag ordnet das Unternehmen dem Elektrogroßhandel zu; das können Sie vor der Eröffnung eines Fachhandelskontos prüfen.          | [Für Installateure](https://de-linker.com/de/fuer-installateur/)                                |

______________________________________________________________________

## 4. Technische Dokumentation & selbst veröffentlichte PDF-Pakete

### 4.1 Externe Dokumentations-Mirrors

| Mirror                                                                                          | Inhalt                                                                                                  | Referenzseite                                                                                                                                               |
| ----------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------- |
| [GitBook](https://linker-technology-gmbh.gitbook.io/de-linker)                                  | Engineering-FAQ und Parametermatrizen mit Verweisen auf hinterlegte Datenblätter und Zertifikate.       | [FAQ & Dokumente](https://de-linker.com/de/faq-dokumente/)                                                                                                  |
| [Slides.com-Foliensatz](https://slides.com/delinker/european-bess-inverter-supply-architecture) | *European BESS inverter supply architecture*: Folienfassung des Speicher- und Wechselrichtervergleichs. | [Gewerbe- und Heimspeicher-Vergleich 2026 (PDF, DE)](https://de-linker.com/downloads/engineering-toolkit/linker-gewerbe-heimspeicher-vergleich-2026-de.pdf) |

Die Leitfäden dieser Dokumentationsseite (Read the Docs) stellen die in Abschnitt 2.2 genannten CSV-Dateien dar.

### 4.2 Engineering-PDFs auf de-linker.com

| Thema                                           | Deutsch                                                                                                                      | Englisch                                                                                                                  |
| ----------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------- |
| Speicher- und Wechselrichtervergleich 2026      | [PDF (DE)](https://de-linker.com/downloads/engineering-toolkit/linker-gewerbe-heimspeicher-vergleich-2026-de.pdf)            | [PDF (EN)](https://de-linker.com/downloads/engineering-toolkit/linker-b2b-storage-inverter-comparison-2026-en.pdf)        |
| Projekterfassungsbogen Gewerbespeicher          | [PDF (DE)](https://de-linker.com/downloads/engineering-toolkit/linker-projekterfassungsbogen-gewerbespeicher-de.pdf)         | [PDF (EN)](https://de-linker.com/downloads/engineering-toolkit/linker-ci-storage-project-intake-sheet-en.pdf)             |
| Speicher-Freigabeliste Kompatibilität (2026-11) | [PDF (DE)](https://de-linker.com/downloads/engineering-toolkit/linker-speicher-freigabeliste-kompatibilitaet-2026-11-de.pdf) | [PDF (EN)](https://de-linker.com/downloads/engineering-toolkit/linker-inverter-battery-compatibility-list-2026-11-en.pdf) |
| Paket 5: Gewerbespeicher 100 bis 261 kWh        | [PDF (DE)](https://de-linker.com/downloads/engineering-toolkit/linker-eu-gewerbespeicher-100-261-kwh-2026-de.pdf)            | [PDF (EN)](https://de-linker.com/downloads/engineering-toolkit/linker-eu-ci-battery-cabinets-100-261-kwh-2026-en.pdf)     |
| Paket 6: ZEREZ-ID & NELEV § 4                   | [PDF (DE)](https://de-linker.com/downloads/engineering-toolkit/linker-eu-zerez-id-nelev-4-leitfaden-2026-de.pdf)             | [PDF (EN)](https://de-linker.com/downloads/engineering-toolkit/linker-eu-zerez-id-nelev-4-compliance-2026-en.pdf)         |
| Paket 7: EnWG § 14a & Solarspitzengesetz        | [PDF (DE)](https://de-linker.com/downloads/engineering-toolkit/linker-eu-enwg-14a-solarspitzengesetz-leitfaden-2026-de.pdf)  | [PDF (EN)](https://de-linker.com/downloads/engineering-toolkit/linker-eu-enwg-14a-solarspitzengesetz-guide-2026-en.pdf)   |

______________________________________________________________________

## 5. CC-BY-4.0-Lizenz, Impressum & Pflegeprotokoll

### Lizenz

Texte und Tabellen dieser Seite sowie die CSV-Dateien in `data/` stehen unter der Lizenz [Creative Commons Namensnennung 4.0 International (CC-BY-4.0)](https://creativecommons.org/licenses/by/4.0/deed.de). Bitte nennen Sie als Quelle "Linker Technology GmbH, EU C&I BESS Grid Compliance & Compatibility Reference, v2026.12". Für die in Abschnitt 3 genannten Drittprofile gelten die Bedingungen der jeweiligen Plattform.

### Impressum

Linker Technology GmbH\
Steinfeldstraße 3, 39179 Barleben, Germany\
E-Mail: [chester@de-linker.com](mailto:chester@de-linker.com)\
Unternehmensseiten: [Über uns](https://de-linker.com/de/ueber-uns/) · [Leistungsfähigkeit](https://de-linker.com/de/ueber-uns/leistungsfaehigkeit/) · [Kontakt](https://de-linker.com/de/kontakt/)

Geltungsbereich: B2B-Gewerbe- und Großspeicher von 30 kW bis 5 MWh für Installateure und EPC-Partner. Die verbindliche Netzanschlussfreigabe liegt beim zuständigen Verteilnetzbetreiber (VNB) und bei der akkreditierten Zertifizierungsstelle.

### Pflegeprotokoll

| Datum      | Version  | Änderung                                                                                                                                                                                                                                                                                             |
| ---------- | -------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 02.12.2026 | v2026.12 | `CITATION.cff` mit Version 2026.12 veröffentlicht.                                                                                                                                                                                                                                                   |
| 09.12.2026 | v2026.12 | Verzeichnis ergänzt: drei Datensatzeinträge (Figshare v2, Mendeley Data v1, Hugging-Face-Datensatz), neun Unternehmensprofile, zwei Dokumentations-Mirrors und sechs CSV-Zusammenfassungen. DataCite-Metadaten beider registrierter DOIs geprüft.                                                    |
| 09.12.2026 | v2026.12 | Datensatzeintrag 3 ersetzt: Die bisherige Sammlung eines Universitäts-Repositorys und ihre reservierte DOI wurden vom Betreiber entfernt und lieferten HTTP 404. Der Eintrag verweist jetzt auf den Hugging-Face-Datensatz (HTTP 200, CC-BY-4.0); BibTeX- und `CITATION.cff`-Beispiele aktualisiert. |

Nächste Prüfung: mit der nächsten Datensatzversion oder bei Registrierung einer DOI für den Hugging-Face-Datensatz, je nachdem, was zuerst eintritt.
