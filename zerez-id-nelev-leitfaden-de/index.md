# ZEREZ-ID & NELEV § 4 Leitfaden zur Netzkonformität (Deutschland)

**Geltungsbereich:** Deutschland NS / MS / HS (NELEV § 4, VDE-AR-N 4105 / 4110 / 4120 / 4130) | **Prüfstand:** November 2026 (2026-11-29) | **Referenzseite:** [de-linker.com/de/eu-netzkonformitaet/zerez-id-nelev/](https://de-linker.com/de/eu-netzkonformitaet/zerez-id-nelev/) | **Druckbares Engineering-PDF (Paket 6):** [DE-Leitfaden 2026 herunterladen](https://de-linker.com/downloads/engineering-toolkit/linker-eu-zerez-id-nelev-4-leitfaden-2026-de.pdf)

Verbindlicher NELEV-§-4-Start (01.02.2025)

Gemäß NELEV § 4 Abs. 3 und Abs. 10 benötigen seit dem 1. Februar 2025 alle neu ans deutsche Stromnetz angeschlossenen PV-Wechselrichter, Hybrid-Wechselrichter und integrierten Speicher-PCS eine aktive ZEREZ-ID (ZE-XXXX-XXXX-XXXX) im Zentralregister [zerez.net](https://www.zerez.net/). Ohne aktive ZEREZ-ID lehnen deutsche Verteilnetzbetreiber (VNB) die Inbetriebnahme und die Betriebserlaubnis ab. Nach § 4 Abs. 10 NELEV ist es den Netzbetreibern ausdrücklich untersagt, 120- bis 164-seitige Prüfberichte per E-Mail außerhalb des ZEREZ-Registers anzufordern.

Leistungsumfang & Rollentrennung im Projekt

Die [Linker Technology GmbH](https://de-linker.com/de/) (Barleben, Deutschland; B2B-Leistungsbereich: 30 kW – 5 MWh) stellt geprüfte Geräte-Stücklisten, Herstellerdatenblätter, EU-Konformitätserklärungen, hinterlegte VDE-Einheitenzertifikate sowie Kompatibilitätsnachweise bereit. Linker ist keine akkreditierte Zertifizierungsstelle (ZS) und stellt weder E.13-Einheitenzertifikate noch E.15-Anlagenzertifikate aus. Elektroinstallation vor Ort, VNB-Meldungen und Inbetriebnahme-Unterschriften (E.8 / E.10) liegen ausschließlich beim beauftragten Elektrofachbetrieb (Anlagenerrichter / AE) oder EPC.

______________________________________________________________________

## 1. Zweigleisiger Prüfworkflow über das ZEREZ-Portal

Das Ablaufdiagramm trennt manuelle Prüfschritte durch Installateur, EPC oder Elektroplaner (gestrichelte Linien) von automatisierten Registerabrufen durch VNB und Zertifizierungsstelle (durchgezogene Linien).

```
Legende:
  -- - ->  Manueller Projektschritt (Installateur / EPC / Elektroplaner)
  ------>  Portalabruf (VNB / Akkreditierte Zertifizierungsstelle ZS)

[1. Stückliste & Typenschild fixieren]
  Reine DC-Schränke (BAT-AC / CB2) ausklammern;
  Suffix (W-PX vs. G-PX) und Firmwarefamilie festlegen
    |
    + -- - -> [2. Abfrage auf zerez.net vor NAB]
    |           Status = Valid oder Ongoing prüfen;
    |           PTCER oder -1-CER-Stand markieren
    |             |
    |             + -- - -> [3. NAB / E.1 / E.8 einreichen]
    |             |           Exakte ZE-XXXX-XXXX-XXXX melden;
    |             |           keine 120-164-S.-PDFs mailen
    |             |             |
    |             |             + ------> [4. ZEREZ-Direktabruf]
    |             |                         VNB / ZS lädt geschützte
    |             |                         FGW-TR3/TR8-Prüfanhänge
    |             |                           |
    |             |                           v
    |             |               [5. Freigabe-Entscheidung]
    |             |                 |- <135 kW NS (4105): E.8-Protokoll
    |             |                 |- >=135 kW / MS (4110): § 2 Abs. 4
    |             |                 |  NELEV oder E.13 + E.14 + E.15
    |             |                 '- Keine ZEREZ-ID: Abnahmestopp
```

______________________________________________________________________

## 2. Syntax-Vorabprüfung der ZEREZ-ID & Statusstufen

Prüfen Sie vor dem Eintrag in das Netzanschlussportal oder in das Formular E.8 die viergliedrige Zeichenstruktur anhand des regulären Ausdrucks `^ZE-[A-Z0-9]{4}-[A-Z0-9]{4}-[A-Z0-9]{4}$`.

```
import re

ZEREZ_ID_PATTERN = re.compile(r"^ZE-[A-Z0-9]{4}-[A-Z0-9]{4}-[A-Z0-9]{4}$")


def pruefe_zerez_syntax(kennung: str) -> bool:
    """Gibt nur bei korrekter 4-teiliger ZEREZ-ID-Syntax True zurück."""
    return bool(ZEREZ_ID_PATTERN.match(kennung.strip()))


# Beispiele aus der geprüften Matrix (Stand November 2026):
assert pruefe_zerez_syntax("ZE-XBO0-2MNO-0001") is True   # GoodWe ESA 261 (4105)
assert pruefe_zerez_syntax("ZE-T3PX-NSO1-0006") is True   # SAJ CHS2-29.9K (4110)
assert pruefe_zerez_syntax("250008RECO14-CER") is False   # Zertifikatsnr., keine ZE-ID
```

Korrekte Syntax ersetzt keine aktive ZEREZ-Zulassung

Das Muster `^ZE-[A-Z0-9]{4}-[A-Z0-9]{4}-[A-Z0-9]{4}$` fängt Tippfehler ab und verhindert die Verwechslung mit TÜV- oder SGS-Zertifikatsnummern. Über die tatsächliche Netzanschlussfähigkeit entscheidet allein der Registerstand auf [zerez.net](https://www.zerez.net/). Prüfen Sie vor Projektfreigabe drei Punkte direkt im Register: Status Valid oder Ongoing, exaktes Typenschild-Suffix (z. B. W-PX gegenüber G-PX beim SAJ HS3-T2) sowie die freigegebene Firmwarefamilie. Datenblatt-Hinweise wie „Partial application in progress“ erfüllen NELEV § 4 nicht.

### Statusstufen der Anschlussnachweise

| Statusstufe                       | Bedeutung im Linker-Hub & ZEREZ                                                                                              | Erforderliche Maßnahme vor NAB                                                                               |
| --------------------------------- | ---------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------ |
| **VDE-PDF hinterlegt**            | Einheitenzertifikat liegt als PDF direkt auf de-linker.com vor und ist im ZEREZ für alle genannten SKUs aktiv                | Exakte ZE-ID und Firmwarefamilie erfassen; hinterlegtes PDF für Planung und E.8-Einreichung beilegen         |
| **ZEREZ aktiv · PDF auf Anfrage** | Aktiver Eintrag auf zerez.net vorhanden; Hersteller-VDE-PDF wird projektbezogen koordiniert                                  | Genaue SKU-Endung im ZEREZ prüfen und PDF-Abruf vor Stücklistenfreigabe über chester@de-linker.com anfordern |
| **PTCER / Registerstand prüfen**  | Serie nutzt befristete Prototypenbestätigung (PTCER) oder besitzt einen neueren -1-CER-Registerstand als das hinterlegte PDF | PTCER-Anerkennung frühzeitig schriftlich mit der ZS abstimmen; stets den aktiven ZEREZ-Nachfolgecode melden  |
| **Nicht für DE**                  | Kein aktiver ZEREZ-Eintrag (oder Verstoß gegen VDE-AR-N 4105 wie die 4,6-kVA-Schieflastgrenze)                               | Nicht für deutsche Netzanschlüsse einplanen; passendes Dreiphasen-Modell aus Abschnitt 4 wählen              |

______________________________________________________________________

## 3. Vier Schritte vor dem NAB & Regel für reine DC-Schränke

Arbeiten Sie vor dem Netzanschlussbegehren (NAB) und vor der Freigabe der Schaltplanunterlagen folgende vier Prüfschritte ab:

1. **Reine DC-Batterieschränke aus der ZEREZ-Suche ausnehmen:** Eigenständige DC-Batterieschränke und -module ohne eigene Netzumrichtung (wie GoodWe BAT-AC, BAT-C, BAT-D, Lynx C oder SAJ CB2, B2, BU2, BC2, BU3) sind keine Erzeugungseinheiten nach NELEV § 4 und tragen keine eigene ZEREZ-ID. Maßgeblich ist der gekoppelte Hybrid-Wechselrichter oder das integrierte PCS-Komplettsystem.
1. **ZEREZ-ID, exaktes Suffix und Firmwarefamilie bereits im NAB prüfen:** Fragen Sie [zerez.net](https://www.zerez.net/) vor Festlegung der Stückliste ab. Gleichen Sie das Typenschild bis auf den letzten Buchstabenzusatz ab (etwa SAJ HS3 W-PX vs. G-PX mit getrennten ZE-Codes) und dokumentieren Sie bei Inbetriebnahme die installierte Firmwarefamilie.
1. **Spannungsebene, Leistungsgrenzen und Nachweisweg zuordnen:** Prüfen Sie Anschlussspannung, installierte Gesamtwirkleistung in kW, summierte Scheinleistung in kVA, Dauerstrom je Phase in A und vereinbarte Einspeiseleistung zur Abgrenzung von VDE-AR-N 4105 und 4110 sowie § 2 Abs. 4 NELEV gegenüber dem E.15-Anlagenzertifikat.
1. **Übergangsnachweise frühzeitig schriftlich klären:** Halten Sie fest, welche VDE-PDFs direkt online liegen oder projektbezogen beschafft werden, und klären Sie die Akzeptanz einer PTCER-Prototypenbestätigung vor Lieferabruf schriftlich mit der Zertifizierungsstelle.

### Prüfliste vor der Inbetriebnahme

- Exaktes Typenschild-Suffix und ausgelieferte Firmwarefamilie im Protokoll festhalten.
- ZEREZ-ID und Zertifikatsversion direkt mit dem tagesaktuellen Stand auf zerez.net abgleichen.
- Bereitstellungsweg des Hersteller-PDFs (direkter Download oder Projektkoordination) dokumentieren.
- Umgang mit einer PTCER-Prototypenbestätigung schriftlich durch die akkreditierte ZS bestätigen lassen.

______________________________________________________________________

## 4. 12-Serien / 50-SKU-Zertifikatsmatrix für Deutschland

Die folgende Matrix bildet alle 12 aktiven Wechselrichter- und PCS-Serien (insgesamt 50 netzgekoppelte SKUs) ab, die im [Linker ZEREZ-ID-Prüfzentrum](https://de-linker.com/de/eu-netzkonformitaet/zerez-id-nelev/) mit Stand November 2026 hinterlegt sind. Die übrigen 41 SKUs im Live-Feed betreffen reine DC-Batterieschränke und Systemzubehör ohne eigene ZEREZ-ID.

| Serie & aktive SKUs                                       | VDE-AR-N 4105 Zertifikat & ZEREZ-ID                                        | VDE-AR-N 4110/4120(/4130) & ZEREZ-ID                                                      | Statusstufe                                                                                    | Produkt- & PDF-Links                                                                                                                                                                                                                                                                                                                                              |
| --------------------------------------------------------- | -------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **GoodWe ETA-G20** (GW5K–30K, 11 SKUs)                    | A3 50706429 0001; ZE-XBO0-0GJE-0001 bis 0011                               | Nicht zutreffend (\<= 30 kW NS)                                                           | **VDE-PDF hinterlegt** (alle 11 SKUs im ZEREZ aktiv)                                           | GW10K-ETA-G20 ([GOODWE Produktübersicht](https://de-linker.com/de/marke/goodwe/)) · [GW29.999K-ETA-G20](https://de-linker.com/de/produkt/goodwe-esa-gw29-999k-eta-g20-29-999-kw-dreiphasiges-leistungsmodul/) · [4105-PDF (Dokument auf der Referenzseite)](https://de-linker.com/de/produkt/goodwe-esa-gw29-999k-eta-g20-29-999-kw-dreiphasiges-leistungsmodul/) |
| **GoodWe EHA-G20** (GW3K–10K 1P, 6 SKUs)                  | Kein aktiver ZEREZ-Eintrag                                                 | Kein aktiver ZEREZ-Eintrag                                                                | **Nicht für DE** (ohne ZEREZ-Eintrag; 5–10 kVA einphasig verletzen 4,6-kVA-Schieflast)         | [GW5K-EHA-G20](https://de-linker.com/de/produkt/goodwe-esa-gw5k-eha-g20-5-kw-einphasiges-leistungsmodul/) · [GoodWe-Matrix](https://de-linker.com/de/wechselrichter-speicher-kompatibilitaet/goodwe/)                                                                                                                                                             |
| **GoodWe ET-10** (GW50K-ET-10, 1 SKU)                     | A3 50626232 0001; ZE-XBO0-AQPM-0001                                        | 968/GI 2226.01/25; ZE-T3PX-FP42-0002 (bis 11.06.2030)                                     | **VDE-PDF hinterlegt** (4105- und 4110/4120-PDFs direkt online)                                | [GW50K-ET-10](https://de-linker.com/de/produkt/goodwe-gw50k-et-10/) · [4105-PDF (Dokument auf der Referenzseite)](https://de-linker.com/de/produkt/goodwe-gw50k-et-10/) · [4110/4120-PDF (Dokument auf der Referenzseite)](https://de-linker.com/de/produkt/goodwe-gw50k-et-10/)                                                                                  |
| **GoodWe ET-G10** (GW75K–100K, 4 SKUs)                    | A3 50694726 0001; ZE-XBO0-1CWG-0001 bis 0004                               | 250008RECO14-CER; ZE-PWRY-PB3X-0001 / 03 / 05 / 07 (bis 30.01.2031)                       | **VDE-PDF hinterlegt** (4105 + 4110 Deckblatt online; 164-S.-Anhang im ZEREZ)                  | GW99.99K-ET-G10 ([GOODWE Produktübersicht](https://de-linker.com/de/marke/goodwe/)) · [4110/4120-PDF (Dokument auf der Referenzseite)](https://de-linker.com/de/produkt/goodwe-gw100k-et-g10/)                                                                                                                                                                    |
| **GoodWe ETR-G10** (GW80K–125K, 6 SKUs)                   | A3 50734294 0001 (4105/03.26); ZE-XBO0-OQ9C-0004 bis 0009                  | 260046RECH14-PTCER (Prototypenbestätigung); ZE-PWRY-N9W9-0022, 0024–0028 (bis 10.08.2028) | **PTCER-Übergang** (4105/03.26-PDF online; 4110 als befristete PTCER, PDF offen)               | GW124.99K-ETR-G10 ([GOODWE Produktübersicht](https://de-linker.com/de/marke/goodwe/)) · GW125K-ETR-G10 ([GOODWE Produktübersicht](https://de-linker.com/de/marke/goodwe/)) · [4105-PDF (Dokument auf der Referenzseite)](https://de-linker.com/de/produkt/goodwe-gw100k-etr-g10-100-kw-dreiphasiger-hybridwechselrichter/)                                        |
| **GoodWe HT 1100 V** (GW100K / 120K-HT, 2 SKUs)           | A3 50531237 0001; ZE-XBO0-UQQA-0001 / 0003                                 | 2621/0136-1-CER; ZE-X3NN-LPSK-0004 / 0002 (bis 16.08.2029)                                | **Registerstand prüfen** (4110 2621/0136-CER online; ZEREZ -1-CER & 4105-PDF offen)            | GW100K-HT ([GOODWE Produktübersicht](https://de-linker.com/de/marke/goodwe/)) · [GW120K-HT](https://de-linker.com/de/produkt/goodwe-gw120k-ht/) · [4110-PDF (Dokument auf der Referenzseite)](https://de-linker.com/de/produkt/goodwe-gw120k-ht/)                                                                                                                 |
| **GoodWe ESA 261 kWh** (GW125/261-ESA-LCN-G10, 1 SKU)     | A3 50677141 0001; ZE-XBO0-2MNO-0001                                        | 250008RECO10-E1-CER; ZE-X3NN-NMMR-0005 (4110/4120/4130 bis 12.12.2030)                    | **VDE-PDF hinterlegt** (4105 + 4110/4120/4130 + IEC 62619; ZEREZ-Erweiterung -E1)              | [GW125/261-ESA-LCN-G10](https://de-linker.com/de/produkt/goodwe-esa-gw125-261-esa-lcn-g10/) · [4110/4120/4130-PDF (Dokument auf der Referenzseite)](https://de-linker.com/de/produkt/goodwe-esa-gw125-261-esa-lcn-g10/)                                                                                                                                           |
| **SAJ CHS2** (29,9K / 30K / 50K, 3 SKUs)                  | A3 50661614 0001; ZE-XD9R-FHK0-0001 / 0002 / 0004                          | 968/GI 2291.01/25; ZE-T3PX-NSO1-0006 / 0005 / 0002 (bis 06.11.2030)                       | **ZEREZ aktiv · PDF auf Anfrage** (4105-PDF online; 4110 im ZEREZ aktiv)                       | CHS2-29.9K-T4-X ([SAJ Produktübersicht](https://de-linker.com/de/marke/saj/)) · [CHS2-50K-T6-X](https://de-linker.com/de/produkt/saj-chs2-50k-t6-x/) · [4105-PDF (Dokument auf der Referenzseite)](https://de-linker.com/de/produkt/saj-chs2-50k-t6-x/)                                                                                                           |
| **SAJ H2-T3** (10–25K & 30K-DE, 6 SKUs)                   | A3 50617818; ZE-XD9R-TDTA-0001 / 09 / 03 / 05 / 07 / 08                    | Nicht zutreffend (\<= 30 kW NS)                                                           | **ZEREZ aktiv · PDF auf Anfrage** (EU-DoC online; 4105-PDF auf Anfrage)                        | H2-30K-T3-DE ([SAJ Produktübersicht](https://de-linker.com/de/marke/saj/)) · [SAJ-Matrix](https://de-linker.com/de/wechselrichter-speicher-kompatibilitaet/saj/)                                                                                                                                                                                                  |
| **SAJ HS2-T2-X** (5–10K, 4 SKUs)                          | A3 50586831; ZE-XD9R-FCS1-0001 bis 0004                                    | Nicht zutreffend (\<= 10 kW NS)                                                           | **ZEREZ aktiv · PDF auf Anfrage** (EU-DoC online; 4105-PDF auf Anfrage)                        | [HS2-10K-T2-X](https://de-linker.com/de/produkt/saj-hs2-10k-t2-x/) · [SAJ-Matrix](https://de-linker.com/de/wechselrichter-speicher-kompatibilitaet/saj/)                                                                                                                                                                                                          |
| **SAJ HS3-T2** (5–12K W/G-PX, 5 SKUs)                     | A3 50681505 (0001); W-PX: ZE-XD9R-QBVE-0001 bis 0005; G-PX eigene ZE-Codes | Nicht zutreffend (\<= 12 kW NS)                                                           | **ZEREZ aktiv · PDF auf Anfrage** (Typenschild-Suffix W-PX vs. G-PX abgleichen; EU-DoC online) | HS3-10K-T2-W/G-PX ([SAJ Produktübersicht](https://de-linker.com/de/marke/saj/)) · [SAJ-Matrix](https://de-linker.com/de/wechselrichter-speicher-kompatibilitaet/saj/)                                                                                                                                                                                             |
| **Pylontech OPTIMUS L260-OMNI** (125 kW / 260 kWh, 1 SKU) | Kein aktiver ZEREZ-Eintrag                                                 | Kein aktiver ZEREZ-Eintrag                                                                | **Nicht für DE** (ohne ZEREZ-Eintrag; Datenblatt nennt „Partial application in progress“)      | [L260-OMNI](https://de-linker.com/de/produkt/pylontech-optim-us-l260-omni/) · [Pylontech-Matrix](https://de-linker.com/de/wechselrichter-speicher-kompatibilitaet/pylontech/)                                                                                                                                                                                     |

______________________________________________________________________

## 5. Hinweise zu Übergangsbestätigungen & Register-Fortschreibungen

Beobachtungsliste für PTCER & Nachfolgezertifikate (ETR-G10 & HT 1100 V)

Zwei aktive GoodWe-Gewerbeserien führen gültige ZEREZ-Einträge mit besonderen Übergangs- oder Versionsauflagen, die vor der VNB-Anmeldung geklärt sein müssen:

- **GoodWe ETR-G10 (GW80K–125K, 6 SKUs):** Für Niederspannung nach VDE-AR-N 4105/03.26 liegt ein reguläres Einheitenzertifikat vor (A3 50734294 0001, PDF hinterlegt). Für Mittelspannung nach VDE-AR-N 4110 greift derzeit die befristete Prototypenbestätigung 260046RECH14-PTCER (ZE-PWRY-N9W9-0022 sowie 0024–0028, gültig bis 10.08.2028; PDF-Upload offen). Klären Sie die Anerkennungsfristen frühzeitig mit der zuständigen Zertifizierungsstelle (ZS), bevor Projekte ab 135 kW oder am Mittelspannungsnetz vergeben werden.
- **GoodWe HT 1100 V (GW100K-HT / GW120K-HT):** Das hinterlegte 4110-PDF trägt die Kennung 2621/0136-CER, während im ZEREZ-Register bereits die Nachfolgeversion 2621/0136-1-CER (ZE-X3NN-LPSK-0004 / 0002, gültig bis 16.08.2029) geführt wird (PDF-Upload zu -1-CER und 4105 offen). Tragen Sie in VNB-Formularen stets die aktuelle ZEREZ-Nachfolgekennung ein und prüfen Sie den Registerstand auf [zerez.net](https://www.zerez.net/).

______________________________________________________________________

## 6. Formularzuordnung (VDE-AR-N 4105 / 4110 Anhang E) & § 2 Abs. 4 NELEV

*Quellenhinweis:* Die nachfolgende Zuordnung der Formulare E.1–E.17, der vier gesetzlichen Projektrollen (AN, AE, VNB, ZS), der 8-Wochen-Frist nach § 8 Abs. 6 EEG, der FGW-TR3/TR8-Vorgaben sowie der Schwellenwerte nach § 2 Abs. 4 NELEV stammt aus den deutschen Norm- und Gesetzestexten (**NELEV § 2 Abs. 4 und § 4**, **EEG 2023 § 8 Abs. 6**, **VDE-AR-N 4100**, **VDE-AR-N 4105 / 4110 Anhang E**) sowie aus der vertiefenden Linker-Übersicht [VDE-AR-N 4105 vs. 4110 Schwellenwerte](https://de-linker.com/de/eu-netzkonformitaet/vde-ar-n-4105-vs-4110/).

### Gesetzliche Rollenabgrenzung (AN / AE / VNB / ZS / Lieferant)

| Kürzel        | Gesetzliche Rolle                                              | Aufgabenbereich & Unterschriftskompetenz                                                                                                                                     |
| ------------- | -------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **AN**        | Anschlussnehmer (Anlagenbetreiber / Eigentümer)                | Vertragspartner des VNB im Netzanschlussvertrag; verantwortlich für die separate MaStR-Meldung binnen 1 Monat nach Inbetriebnahme                                            |
| **AE**        | Anlagenerrichter (Eingetragener Elektrofachbetrieb / EPC)      | Führt Errichtung, Schutzprüfung sowie die Unterzeichnung der Formulare E.1–E.8 und E.10 aus                                                                                  |
| **VNB**       | Verteilnetzbetreiber                                           | Führt die Netzverträglichkeitsprüfung (8-Wochen-Frist nach § 8 Abs. 6 EEG ab vollständigen Unterlagen), füllt E.9 aus und erteilt die Betriebserlaubnis                      |
| **ZS**        | Zertifizierungsstelle (akkreditiert nach DIN EN ISO/IEC 17065) | Prüft Gesamtdokumentation auf Prüffähigkeit und erstellt E.13, E.14 sowie E.15-Anlagenzertifikate                                                                            |
| **Lieferant** | Linker Technology GmbH (B2B-Systempartner)                     | Liefert abgestimmte Gewerbespeicher-Stücklisten, Datenblätter, EU-DoCs, hinterlegte VDE-PDFs und ZEREZ-IDs; unterzeichnet keine E.8/E.10-Protokolle und stellt kein E.15 aus |

### VDE-AR-N 4105 / 4110 Anhang E: Formulare E.1–E.8 & Abschluss E.9–E.17

| Formular       | Offizielle Bezeichnung (VDE-AR-N 4105 / 4110 Anhang E)                                                                                                 | Zuständigkeit  | Bedeutung für ZEREZ-ID & Prüffähigkeit                                                                                                                                                                 |
| -------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------ | -------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| **E.1**        | Antragstellung (Netzanschlussbegehren / NAB)                                                                                                           | AN / AE        | Startet das Netzanschlussverfahren; Suffix der ZEREZ-ID vorab abgleichen                                                                                                                               |
| **E.2**        | Datenblatt zur Beurteilung von Netzrückwirkungen / Erzeugungsanlagen                                                                                   | AE / Planer    | Erfasst elektrische Kenndaten; muss widerspruchsfrei zum ZEREZ-Eintrag passen                                                                                                                          |
| **E.3**        | Netzanschlussplanung (oder Speicherdatenblatt B.2/E.3)                                                                                                 | AE / Planer    | Legt Verknüpfungspunkt, Übersichtsschaltplan (SLD) und Regelverhalten fest                                                                                                                             |
| **E.4**        | Errichtungsplanung (4110) / Einheitenzertifikate (4105)                                                                                                | AE / ZS        | In der VDE-AR-N 4105 werden die Einheiten- und Speichernachweise über die ZEREZ-ID referenziert                                                                                                        |
| **E.5**        | Inbetriebsetzungsauftrag                                                                                                                               | AE             | Beauftragt Zählerwechsel (Messstellenbetreiber) und Zuschaltung                                                                                                                                        |
| **E.6**        | Erdungsprotokoll (4110) / Nachweis externer NA-Schutz (4105)                                                                                           | AE             | Dokumentiert Erdung (4110) oder zentralen zNAS-Schutz ab > 30 kVA (4105)                                                                                                                               |
| **E.7**        | Inbetriebsetzungsprotokoll für Übergabestationen                                                                                                       | AE             | Pflichtprotokoll für mittelspannungsseitige Übergabestationen nach VDE-AR-N 4110                                                                                                                       |
| **E.8**        | Datenblatt MS (4110) / Inbetriebsetzungsprotokoll NS (4105)                                                                                            | AE + AN (4105) | **Zentrale Prüfschwelle:** E.8 nach 4110 verlangt einen Nachweis der Ernsthaftigkeit; E.8 nach 4105 fordert „ZEREZ-ID der Einheitenzertifikate“, EnFluRi-Test und Doppelunterschrift AE/AN             |
| **E.9 – E.17** | VNB-Abfragebogen (E.9), E.10/E.11 Inbetriebnahme, E.12 Konformität, E.13 Einheit, E.14 EZA-Regler, E.15 Anlagenzertifikat, E.16/E.17 Betriebserlaubnis | VNB / AE / ZS  | ZEREZ-ID verknüpft E.13-Einheitenzertifikate (seit 01.03.2025 strikt nach FGW-TR3/TR8) und E.14-Komponenten; E.11 ist gemäß VDE 4110/4120 binnen 2 Wochen nach letzter EZE-Inbetriebnahme einzureichen |

### Deutsche Leistungsschwellen & vereinfachtes Verfahren nach § 2 Abs. 4 NELEV

| Prüfdimension                         | Gesetzliche Grenze                              | Maßgebliche Vorschrift & technische Folge                                                                                                                                                                                                       |
| ------------------------------------- | ----------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **Einphasige Schieflast**             | \<= 4,6 kVA (20 A)                              | Schieflastgrenze der VDE-AR-N 4105; schließt einphasige 5–10-kVA-Geräte (z. B. GoodWe EHA-G20) in Deutschland aus                                                                                                                               |
| **Interner NA-Schutz**                | \<= 30 kVA summierte AC-Leistung                | Oberhalb von 30 kVA summierter Wechselrichter-Scheinleistung (ΣSAmax) ist ein externer zentraler zNAS mit doppeltem Kuppelschalter Pflicht                                                                                                      |
| **Direktmessgrenze**                  | \<= 44 A Dauerstrom (~30,5 kVA bei 400 V)       | Über 44 A Dauerstrom je Phase schreibt VDE-AR-N 4100 eine halbindirekte Wandlermessung vor                                                                                                                                                      |
| **Niederspannung vs. Mittelspannung** | < 135 kW vs. >= 135 kW Wirkleistung             | Unter 135 kW NS genügen ZEREZ-Einheitenzertifikate nach VDE-AR-N 4105 (kein E.15); ab 135 kW oder am MS-Netz gilt VDE-AR-N 4110                                                                                                                 |
| **§ 2 Abs. 4 NELEV (Vereinfachung)**  | \<= 270 kW Einspeisung & \<= 500 kW installiert | Begünstigte Projekte nach § 2 Abs. 4 NELEV / EAAV können vom externen E.15-Anlagenzertifikat befreit werden; laut VDE FNN geht die volle Dokumentations- und Nachweisverantwortung dann vollständig auf Anlagenplaner und Anlagenerrichter über |

______________________________________________________________________

## 7. Fragen aus der Projektplanung (FAQ)

### 1. Müssen Installateure noch 160-seitige SGS- oder TÜV-Anhänge manuell beim VNB einreichen?

Nein. Seit Einführung der NELEV-§-4-Pflicht genügt die Angabe der gültigen ZEREZ-ID (ZE-XXXX-XXXX-XXXX); Netzbetreiber und Zertifizierungsstellen rufen geschützte Prüfberichte direkt im ZEREZ-Portal ab.

### 2. Haben reine Batterieschränke wie GoodWe BAT-AC oder SAJ CB2 eine eigene ZEREZ-ID?

Nein. Reine DC-Batteriemodule und -schränke ohne eigene Netzumrichtung sind keine Erzeugungseinheiten nach NELEV § 4. Die ZEREZ-ID gehört stets zum gekoppelten Hybrid-Wechselrichter oder integrierten PCS.

### 3. Was bedeutet der PTCER-Status der GoodWe-ETR-G10-Serie bei Projekten ab 135 kW?

Die Prototypenbestätigung (260046RECH14-PTCER, gültig bis 10.08.2028) ist ein im ZEREZ anerkannter Übergangsnachweis bis zur Erteilung des regulären VDE-AR-N-4110-Einheitenzertifikats. Klären Sie die Fristen frühzeitig mit Ihrer Anlagenzertifizierungsstelle.

### 4. Warum führt der SAJ HS3 getrennte ZEREZ-Codes für W-PX und G-PX?

Das ZEREZ-Register verwaltet abweichende Hardware- und Kommunikationsvarianten unter eigenen Sub-Codes. Vergleichen Sie vor der VNB-Meldung exakt das Suffix auf dem Typenschild des gelieferten HS3-Geräts.

### 5. Genügt eine Normenangabe im Datenblatt für Pylontech L260-OMNI oder GoodWe EHA-G20?

Nein. Datenblatt-Hinweise, insbesondere mit dem Zusatz „Partial application in progress“, ersetzen keine aktive ZEREZ-ID. Ohne gültigen Registereintrag lehnen deutsche VNB die Inbetriebnahme ab.

______________________________________________________________________

## 8. Offizielle Rechtsquellen & 1-zu-1-Projektprüfung

### Amtliche Norm- und Registerquellen (Deutschland)

- **ZEREZ-Zentralregister:** [zerez.net](https://www.zerez.net/)
- **NELEV-Verordnungstext (Gesamttext, § 2 & § 4):** [gesetze-im-internet.de/nelev/](https://www.gesetze-im-internet.de/nelev/) · [NELEV § 2](https://www.gesetze-im-internet.de/nelev/__2.html) · [NELEV § 4](https://www.gesetze-im-internet.de/nelev/__4.html)
- **EEG § 8 Netzanschluss & 8-Wochen-Prüffrist:** [gesetze-im-internet.de/eeg_2014/\_\_8.html](https://www.gesetze-im-internet.de/eeg_2014/__8.html) · [Clearingstelle EEG|KWKG Häufige Rechtsfrage 68](https://www.clearingstelle-eeg-kwkg.de/haeufige-rechtsfrage/68)
- **VDE|FNN TAR Mittelspannung & Anhang-E-Formulare:** [vde.com TAR Mittelspannung (VDE-AR-N 4110)](https://www.vde.com/de/fnn/themen/tar/tar-mittelspannung-vde-ar-n-4110) · [VDE-AR-N 4110 Anhang E Formularübersicht (PDF)](https://www.vde.com/resource/blob/1798770/5630224a6a17c4a2ce11867ed66fd77b/vde-ar-n-4110-formulare-anhang-e-data.pdf)
- **Bundesnetzagentur (Netzanschluss):** [bundesnetzagentur.de Netzanschluss](https://www.bundesnetzagentur.de/DE/Fachthemen/ElektrizitaetundGas/ErneuerbareEnergien/Netzanschluss/start.html)

### Linker-Fachportale & B2B-Projektprüfung (30 kW – 5 MWh)

- **Live-Matrix & vertiefende Fachseiten:** [ZEREZ-ID-Prüfzentrum](https://de-linker.com/de/eu-netzkonformitaet/zerez-id-nelev/) · [EU-Netzkonformität Übersicht](https://de-linker.com/de/eu-netzkonformitaet/) · [VDE-AR-N 4105 vs. 4110](https://de-linker.com/de/eu-netzkonformitaet/vde-ar-n-4105-vs-4110/) · [§ 14a EnWG & Solarspitzengesetz](https://de-linker.com/de/eu-netzkonformitaet/enwg-14a-solarspitzengesetz/) · [DE / AT / CH / DK Abgrenzung](https://de-linker.com/de/eu-netzkonformitaet/de-at-ch-dk-abgrenzung/)
- **Systemkompatibilität & Unterlagen:** [Wechselrichter-Speicher-Kompatibilität](https://de-linker.com/de/wechselrichter-speicher-kompatibilitaet/) · [Gewerbespeicher-Lösungen (30 kW – 5 MWh)](https://de-linker.com/de/loesung/gewerbespeicher/) · [Für EPC-Partner](https://de-linker.com/de/fuer-epc/) · [Dokumente & Planungsvorlagen](https://de-linker.com/de/faq-dokumente/)
- **Direkte B2B-Zertifikatsprüfung & schriftliches Projektangebot:** [chester@de-linker.com](mailto:chester@de-linker.com) · WhatsApp Business [+86 133 1289 2178](https://wa.me/8613312892178) · [Schriftliches Projektangebot anfordern](https://de-linker.com/de/kontakt/)

*Hinweis: Technische Fachreferenz auf Basis offizieller ZEREZ-Registerdaten, geltender Rechtsvorschriften und hinterlegter Herstellerdokumente (Prüfstand: November 2026). Die verbindliche Netzanschlussfreigabe liegt ausschließlich beim zuständigen Verteilnetzbetreiber (VNB) und der akkreditierten Zertifizierungsstelle.*
