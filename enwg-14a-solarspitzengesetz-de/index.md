# EnWG § 14a & Solarspitzengesetz: Deutscher Praxisleitfaden für Speicherprojekte (2026)

**Geltungsbereich:** Deutschland NS / MS Netzanschluss (EnWG § 14a, BK6-22-300, BK8-22/010-A, EEG § 9 & §§ 51/51a, StromNEV § 17) | **Prüfstand:** Dezember 2026 | **Referenzseite:** [de-linker.com/de/eu-netzkonformitaet/enwg-14a-solarspitzengesetz/](https://de-linker.com/de/eu-netzkonformitaet/enwg-14a-solarspitzengesetz/) | **Druckbares Engineering-PDF (Paket 7):** [DE-Leitfaden 2026 herunterladen](https://de-linker.com/downloads/engineering-toolkit/linker-eu-enwg-14a-solarspitzengesetz-leitfaden-2026-de.pdf)

Regelungsgrenze: Netzbezug (§ 14a EnWG) gegenüber Einspeisung (§ 9 EEG)

Die externe Netzsteuerung trennt in Deutschland zwei unabhängige Wirkpfade. **EnWG § 14a** (`BK6-22-300`, verbindlich für erfasste neue Niederspannungsanschlüsse ab dem 01.01.2024) begrenzt bei lokalen Netzengpässen ausschließlich den Wirkleistungsbezug aus dem öffentlichen Netz, während PV-Eigenverbrauch und direkte DC-Batterieladung unberührt bleiben. **EEG § 9** (*Solarspitzengesetz*, BGBl. 2025 I Nr. 51, in Kraft seit 25.02.2025) deckelt die Wirkleistungseinspeisung erfasster Neuanlagen bei 60 %, bis ein intelligentes Messsystem (`iMSys`) und eine geprüfte `FNN-Steuerbox` aktiv arbeiten. Gepflegt von der [Linker Technology GmbH](https://de-linker.com/de/) (Barleben, Deutschland; B2B-Fokus: 30 kW bis 5 MWh).

Hardware-Auslöser (> 4,2 kW) & 40-mA-Wandler-Sperrlinie beachten

Nach `BK6-22-300 Ziffer 2.4.4` fällt jeder Speicherwechselrichter oberhalb von **4,2 kW** technischer Netzladeleistung unter § 14a EnWG, selbst bei softwareseitig eingestelltem „Zero Grid Charge“ in der App, da sich Softwareparameter nachträglich ändern lassen. Prüfen Sie bei Inbetriebnahme zudem zwingend die Stromwandler-Übersetzung: GoodWe vereinheitlicht das Nachrüstkit ([GoodWe GMK330](https://de-linker.com/de/produkt/goodwe-gmk330/)) nach Juni 2026 auf Klappwandler mit `120 A : 40 mA`. Schließen Sie `40-mA`-Klappwandler niemals an ein auf industrielle `5-A`-Wandler ausgelegtes [GoodWe GM330](https://de-linker.com/de/produkt/goodwe-gm330/) an.

Einphasige Schieflast-Sperre: GoodWe EHA-G20 in Deutschland ausgeschlossen

Planen Sie die einphasige Serie GoodWe EHA-G20 (`3 bis 10 kW`) niemals für deutsche Netzanschlüsse ein. Bereits ab 3 kW überschreitet die Netzladeleistung (`4,5 bis 13,5 kW`) die §-14a-Schwelle, alle Modelle ab 5 kVA verletzen die deutsche Schieflastgrenze von **4,6 kVA** (`20 A`) gemäß `VDE-AR-N 4105`, und die Baureihe besitzt keinen ZEREZ-Eintrag. Nutzen Sie für Deutschland stattdessen dreiphasige Systeme wie [GoodWe ETA-G20](https://de-linker.com/de/produkt/goodwe-esa-gw29-999k-eta-g20-29-999-kw-dreiphasiges-leistungsmodul/) oder die [GoodWe-Kompatibilitätsmatrix](https://de-linker.com/de/wechselrichter-speicher-kompatibilitaet/goodwe/).

______________________________________________________________________

## 1. Rechtsrahmen: § 14a EnWG & Solarspitzengesetz (§ 9 / § 51 EEG)

Zwei eigenständige Regelwerke bestimmen, wie Gewerbe- und Hybridspeicher in Deutschland Strom aus dem Netz laden und Mittagsspitzen einspeisen.

### Steuerbare Verbrauchseinrichtungen (§ 14a EnWG / BK6-22-300)

- **Herleitung der 4,2-kW-Schwelle (`Ziffer 4.2.3`):** Die Bundesnetzagentur hob den ursprünglichen Konsultationswert von 3,7 kW auf **> 4,2 kW** an, weil dreiphasiges Laden technisch mindestens `3 x 6 A` (rund `4,1 kW`) erfordert. Mehrere kleinere Einzelspeicher derselben Kategorie an einem Netzanschlusspunkt werden rechnerisch aufsummiert.
- **Keine 0,4-Skalierung für Gewerbespeicher (`Ziffer 4.5.2`):** Anträge aus der Branche (mit Verweis auf Gewerbespeicher bis **370 kW** Netzanschlussleistung), die für große Wärmepumpen geltende **0,4-Faktor-Regelung** (40 %) auf Batterien zu übertragen, lehnte die BNetzA ausdrücklich ab. Eine temporäre Drosselung verlangsamt lediglich die Ladegeschwindigkeit ohne Funktionsschaden, sodass Speicher nur die Basisschwelle von **4,2 kW** (bzw. EMS-Gleichzeitigkeitsfaktor) behalten.
- **Ausnahmen & Bestandsschutz (`Ziffer 2.4.1 / 10.6`):** Anlagen für *gewerbliche betriebsnotwendige Zwecke* können nach VNB-Prüfung ausgenommen werden. Für Bestandsanlagen vor 2024 läuft der Bestandsschutz bis zum **31.12.2028**; ein freiwilliger vorzeitiger Wechsel in das neue Regime ist rechtlich unwiderruflich.

### Solarspitzengesetz (§ 9 & §§ 51/51a EEG 2025)

- **Vorläufiger 60-%-Einspeisedeckel (`§ 9 Abs. 2 EEG`):** Erfasste PV-Neuanlagen ab **2 kWp** (Inbetriebnahme seit 25.02.2025, Segment unter 100 kW) bleiben am Netzverknüpfungspunkt auf **60 %** Wirkleistungseinspeisung begrenzt, bis der Messstellenbetreiber (`MSB`) `iMSys + Steuerbox` montiert und erfolgreich getestet hat.
- **573 Negativpreis-Stunden & Ertragssicherung:** SMARD erfasste 2025 in Deutschland **573 Stunden** mit negativen Großhandelspreisen verteilt auf **110 Tage** (plus 25 % gegenüber 2024). Nach `§§ 51 und 51a EEG` entfällt ab dem Folgejahr nach `iMSys`-Einbau die feste EEG-Vergütung in negativen 15-Minuten-Intervallen und wird nach Ablauf der 20 Jahre rechnerisch angehängt. Analysen von HTW Berlin und BSW-Solar beziffern den Jahresverlust reiner Einspeiseanlagen ohne Speicher auf bis zu **8 bis 9 %**; durch **150 bis 200 % PV-DC-Überbelegung** fließt Mittagsenergie direkt in den HV-LFP-Speicher statt in die AC-Abregelung.
- **Bestands-PV-Nachrüstung (`§ 100 Abs. 3b EEG` / `MiSpeL`):** Wird ein Speicher ohne Zubau neuer PV-Module an eine Bestandsanlage nachgerüstet, bleiben bestehende Vergütungssätze und die Befreiung von der 60-%-Grenze erhalten (`Clearingstelle FAQ 222/185`). Direktvermarktete Multi-Use-Speicher über 100 kWp nutzen seit **01.10.2026** das `MiSpeL`-Abgrenzungsverfahren (`Az. 618-25-02`, bis 30.09.2027 mit vorheriger VNB-/MSB-Zustimmung).

*Vertiefende Fachportale:* [EU-Netzkonformität Übersicht](https://de-linker.com/de/eu-netzkonformitaet/) · [ZEREZ-ID & NELEV § 4](https://de-linker.com/de/eu-netzkonformitaet/zerez-id-nelev/) · [VDE-AR-N 4105 vs. 4110](https://de-linker.com/de/eu-netzkonformitaet/vde-ar-n-4105-vs-4110/) · [DE / AT / CH / DK Abgrenzung](https://de-linker.com/de/eu-netzkonformitaet/de-at-ch-dk-abgrenzung/).

______________________________________________________________________

## 2. Tarif- & Netzentgelt-Modelle (Module 1–3 gegenüber Gewerbe-RLM)

Wählen Sie das Tarifmodell anhand des vorhandenen Zählerschranks, der Preisspreizung des örtlichen Verteilnetzbetreibers (`VNB`) und der Jahresarbeit (`100.000-kWh/a`-Schwelle nach `§ 17 StromNEV`).

| Tarif- / Rechtsmodell                                   | Messvoraussetzung                                                         | Wirtschaftlicher Mechanismus (Geprüfte Praxiswerte)                                                                                                                                                                                                                               | Projektpassung & Grenzen                                                                                                                                                                  |
| ------------------------------------------------------- | ------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **Modul 1** (Pauschale · Standard)                      | Gemeinsamer Hauptzähler; Steuerbarkeit über `iMSys + Steuerbox`           | Formel: `50 € + 30 € + (3.750 kWh x VNB-Arbeitspreis x 0,2)`, Untergrenze `0 €` (z. B. **-91,23 €/a** bei EWE NETZ 2026; üblich **110 bis 190 €/a**; Weiterleitung durch Stromlieferant und `§ 30 MsbG` 100-€/a-Deckel prüfen)                                                    | Regelfall für Anlagen mit [Heimspeicher-Systemen](https://de-linker.com/de/loesung/heimspeicher/) plus Wallbox ohne freien Zählerplatz                                                    |
| **Modul 2** (60 % Arbeitspreis-Rabatt)                  | Separater Zählpunkt zwingend erforderlich                                 | **60 %** Rabatt auf den VNB-Arbeitspreis ohne zusätzlichen Grundpreis auf diesem Kreis (EWE NETZ 2026: `3,20 -> 1,28 ct/kWh`, ca. `72 €/a` Ersparnis bei 3.750 kWh)                                                                                                               | Nur sinnvoll bei sehr hohem Netzbezug (z. B. große Wärmepumpe), um ca. `100 €/a` Zusatz-Messkosten zu tragen; schließt Modul 3 aus                                                        |
| **Modul 3** (Zeitvariable Netzentgelte · ab 04/2025)    | Nur in Kombination mit Modul 1; installiertes `iMSys + Steuerbox` Pflicht | VNB definiert `>= 3` Zeitfenster (`HT` Hoch / `ST` Standard / `NT` Niedrig), `NT` sinkt auf **10 bis 40 %** (FfE-Mittel über 866 VNB: `NT 2,6 / ST 8,7 / HT 12,5 ct/kWh`; EWE 2026: `5,62 / 3,20 / 0,32 ct/kWh`; `14/169` VNB im Frühjahr 2026 abrechnungsbereit)                 | Sommer: Morgens-SOC für 60-%-Mittagssonne freihalten; Winter: Netzlade-Arbitrage trägt erst oberhalb von **12 bis 18 %** AC-AC-Verlust plus Zyklusverschleiß (`>= 7 bis 9 ct/kWh`)        |
| **Gewerbe-RLM & § 118 Abs. 6 EnWG** (`> 100.000 kWh/a`) | 15-Min.-RLM-Zähler; `> 44 A` Wandlermessung (`VDE-AR-N 4100`)             | Lastspitzenkappung senkt `2.500-h/a`-Sprung (ÜNB 2026: `11,39 -> 53,06 €/kW·a`; EWE 20 kV: `11,49 -> 67,24`; Bayernwerk: `99,17`); RLM nutzt Modul 1 (+20 % BKZ-Entlastung `> 30 kW`), kein Modul 2/3; `§ 118 Abs. 6` gilt nur für reine Volleinspeisespeicher (FID `31.12.2026`) | [Gewerbespeicher (30 kW – 5 MWh)](https://de-linker.com/de/loesung/gewerbespeicher/) für Industrie & Logistik (`§ 9b StromStG`: `2,05` gegenüber `0,05 ct/kWh` im produzierenden Gewerbe) |

Dynamischer Planungsstand (Dezember 2026) & Umsatzsteuergrenze

**BNetzA-Konsultationsentwurf AgNes 2029:** Aktuelle Entwürfe (Stand Dezember 2026, noch kein verabschiedetes Gesetz) diskutieren ab 2029 Netzeinspeiseentgelte oberhalb von **30 kW** sowie jährliche Kapazitätsentgelte (`4 bis 7 €/kW/a`) für netzgekoppelte Speicher; vor dem Hintergrund von `574 GW` Netzanschlussanträgen in Deutschland (2025) gewinnen Anlagen unter 30 kVA (`29,999 kVA`) und gewerblicher Eigenverbrauch am Bestandsanschluss an Gewicht. **Umsatzsteuer (`§ 12 Abs. 3 UStG`):** Der Nullsteuersatz hängt strikt von Betreiber- und Gebäudekriterien ab und gilt im B2B-Weiterverkauf nicht pauschal.

______________________________________________________________________

## 3. Zweizonen-Steuerungstopologie: iMSys, FNN-Steuerbox & lokales RS485-EMS

Wie im Leitfaden [Photovoltaik-Smart-Meter, EMS-Gateway und Cloud-Monitoring](https://de-linker.com/de/kommunikationsschnittstelle-zaehler-fernueberwachung-datenebene/) dargestellt, trennt der deutsche Zählerschrank das plombierte Messstellenfeld (`MSB`) strikt vom lokalen Regelbus der Kundenanlage.

```
+-----------------------------------------------------------------------------+
|  ZONE 1: PLOMBIERTES MESSSTELLENFELD / MSB (15-Min.-WAN / CLS-Schnittstelle)|
|                                                                             |
|  [Zweirichtungs-mME] <--(LMN optisch/Kabel)-- [BSI-SMGW (iMSys)] <--(WAN)-- |
|                                                       |                     |
|                                                   (HAN-CLS)                 |
|                                                       v                     |
|  [APZ-Feld (300 mm, VDE-AR-N 4100)] -----> [FNN-Steuerbox]                  |
|     |-- Pfad A: 4x potenzialfreie Relais (FNN-2bit: S1/W4=§14a, S2/W3=§9)  |
|     '-- Pfad B: Lokales IP-EEBUS LPC / LPP (VDE-AR-E 2829-6)                |
+-----------------------------------------------------------------------------+
                                  |
             (Hartverdrahteter DI / EEBUS-Sollwert ans Kunden-EMS)
                                  v
+-----------------------------------------------------------------------------+
|  ZONE 2: KUNDENVERTEILUNG & WECHSELRICHTERBUS (50 ms - 1 s Echtzeitkreis)   |
|                                                                             |
|  [Lokaler EMS-Master: EzManager3000 / SEC3000C / SAJ eManager(-C1 Pro)]     |
|     |-- RS485 Modbus RTU (Einzel-Master, 120-Ohm-Abschluss, <= 1.000 m)     |
|     |     '--> [Hutschienenzähler: DTSU666 (80A) / GMK330 (40mA) / GM330(5A)]|
|     |-- CAN / RS485-Linie --> [Hybridwechselrichter / PCS + HV-LFP-Speicher]|
|     |-- SG-Ready-DO / EV  --> [HCA G2 Wallbox / Wärmepumpe]                 |
|     '-- LAN Modbus TCP (Port 502) -> [Lokales BMS / SCADA (5-Min.-Cloud)]   |
+-----------------------------------------------------------------------------+
```

### Schnittstellenlogik zur externen Leistungsbegrenzung (`evcc` / `FNN-2bit` & `OpenEMS`)

Orientiert an erprobten europäischen EMS-Architekturen binden Sie die `FNN-Steuerbox` über genau einen von drei Signalwegen an das lokale Energiemanagement an:

```
# Konzeptionelle EMS-Schnittstelle (FNN-Relais vs. FNN-2bit vs. EEBUS)
hems_externe_steuerung:
  typ_relais_fnn_2bit:
    eingaenge_paragraph_14a: "S1 & W4 -> 00: unbegrenzt | 01: Mindestleistung | 11: Notsperre"
    eingaenge_paragraph_9_eeg: "S2 & W3 -> 100 % / 60 % / 30 % / 0 % Einspeisung + 300 s Haltezeit"
  typ_eebus_lpc:
    protokoll: "VDE-AR-E 2829-6 über lokales Ethernet"
    vorteil: "Wattgenaue Bezugs- und Einspeisevorgaben ohne Ausschöpfung aller 4 Relais"
  lokaler_regelkreis:
    bus: "Privates RS485 Modbus RTU (50 ms bis 1 s Takt; läuft auch ohne Internet weiter)"
    scada_abfrage: "Separates LAN Modbus TCP Port 502 (niemals zweiten RS485-Master auflegen)"
```

### Zertifizierte EMS-Gateways & Hutschienen-Smart-Meter

| Komponente                                                                                                          | Einsatzbereich & Leistung                               | Schnittstellen & Zertifikat                                                                                                                                                                       | Verbindliche Verdrahtungs- & Prüfregel                                                                                                                                                                                                                                                      |
| ------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **[GoodWe EzManager3000](https://de-linker.com/de/produkt/goodwe-ezmanager3000-hems-kommunikationsschnittstelle/)** | Heim- & Kleingewerbe-HEMS (`<= 7 W`, `IP20`)            | `4x DI` (`RCR`), `2x DO` (`SG Ready`), `Modbus TCP 502`, [EN-18031-PDF (Dokument auf der Referenzseite)](https://de-linker.com/de/produkt/goodwe-ezmanager3000-hems-kommunikationsschnittstelle/) | Koordiniert 1 Hybrid + 1 PV + 2 Wallboxen ([GoodWe HCA G2](https://de-linker.com/de/produkt/goodwe-hca-gw22k-hca-22-kw-dreiphasige-ladestation/), [RED-PDF (Dokument auf der Referenzseite)](https://de-linker.com/de/produkt/goodwe-hca-gw22k-hca-22-kw-dreiphasige-ladestation/)) per LAN |
| **[GoodWe SEC3000C](https://de-linker.com/de/produkt/goodwe-sec3000c-intelligente-energiesteuerung/)**              | Gewerbe-Anlagenregler (`IP66 / C5L`, inkl. `GM330`)     | Bis `60` `RS485`- / `10` `LAN`-Wechselrichter, [EN-303-645-PDF (Dokument auf der Referenzseite)](https://de-linker.com/de/produkt/goodwe-sec3000c-intelligente-energiesteuerung/)                 | Mischparks aus Speicher und String-WR verlangen `SEC3000C` ab Version `03/04` (`IoT List V18`)                                                                                                                                                                                              |
| **[SAJ eManager-C1 Pro](https://de-linker.com/de/produkt/saj-emanager-c1-pro/)**                                    | Gewerbe-EMS im Wandgehäuse (`IP65`, `4G / LAN / RS485`) | Steuert `2 bis 10` parallele `CHS2`-Schränke, [EU-DoC-PDF (Dokument auf der Referenzseite)](https://de-linker.com/de/produkt/saj-emanager-c1-pro/)                                                | Führt Lastspitzenkappung, 60-%-Deckel und Nulleinspeisung lokal aus                                                                                                                                                                                                                         |
| **[SAJ eManager](https://de-linker.com/de/produkt/saj-emanager-emanager-5-0-heim-energiemanager/)**                 | Kompaktes DIN-EMS + Zähler (`108 mm` Breite)            | `63 A` direkt (`50 ms`), `> 63 A` externe Wandler, `6` BESS / `9` PV                                                                                                                              | Spart Hutschienenplatz in beengten deutschen Zählerschränken                                                                                                                                                                                                                                |
| **[Chint DTSU666](https://de-linker.com/de/produkt/chint-dtsu666/)**                                                | Direktmessung 3P4W (`0,25 bis 5(80) A`)                 | `Klasse B / 1.0` (`MID B+D`), `4` TE, `RS485`                                                                                                                                                     | Standard bei `SAJ HS3` (ab Werk) und `HS2` (`<= 80 A` Direktanschluss)                                                                                                                                                                                                                      |
| **[GoodWe GMK330](https://de-linker.com/de/produkt/goodwe-gmk330/)**                                                | Nachrüst-Wandlerkit (`120 A : 40 mA`)                   | `3x` Klappwandler inkl., `Klasse 0,5`, `1.000 m` `RS485`                                                                                                                                          | Niemals `40-mA`-Wandler auf einen `5-A`-Zähler auflegen; ideal bis `120 A`                                                                                                                                                                                                                  |
| **[GoodWe GM330](https://de-linker.com/de/produkt/goodwe-gm330/)**                                                  | Gewerbe-Wandlerzähler (`nA : 5 A`, `200 bis 5.000 A`)   | `Klasse 0,5`, `100 bis 472 Vac L-N`, `RS485`                                                                                                                                                      | `5-A`-Sekundärleitungen kurz halten (`<= 3 bis 5 m`, sonst `~11,9 VA` Sättigungsverlust bei `20 m`); stattdessen `RS485` verlängern                                                                                                                                                         |

______________________________________________________________________

## 4. Aktive Systemzuordnung, 29,999-kVA-Grenze & Prüfliste

Gemäß `VDE-AR-N 4100` (`<= 44 A` Dauerstrom für Direktmessung) und `VDE-AR-N 4105` (`<= 30 kVA` interner NA-Schutz) umgehen dreiphasige Systeme mit **29,999 kVA (`43,3 bis 43,5 A`)** sowohl externen `zNAS` als auch eine Wandlermessung bei bis zu `200 %` PV-DC-Überbelegung.

### Serien-Zuordnung & verifizierte Produktlinks (`PR #1311` `self=True`)

| Geräteserie                                   | §-14a-Ladeleistung & Schwellenwerte                                             | Solarspitzengesetz (60 % & Negativpreise)                                                                                                                                                                                                                                                 | EMS, Zähler & kanonischer Produktlink                                                                                                                                                                                                      |
| --------------------------------------------- | ------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| **GoodWe ETA-G20** (`5 bis 30 kW`)            | `5,0 bis 30,0 kW` (alle > 4,2 kW); `29.999K` hält `43,5 A`                      | Bis `200 %` PV-Überbelegung in `Lynx D G2`; [4105-VDE-PDF (Dokument auf der Referenzseite)](https://de-linker.com/de/produkt/goodwe-esa-gw29-999k-eta-g20-29-999-kw-dreiphasiges-leistungsmodul/)                                                                                         | [GW29.999K-ETA-G20](https://de-linker.com/de/produkt/goodwe-esa-gw29-999k-eta-g20-29-999-kw-dreiphasiges-leistungsmodul/) + `EzManager3000` + `GMK330`                                                                                     |
| **SAJ HS2 (`5–10K`) & HS3 (`5–12K`)**         | `30 A DC / ca. 10 bis 20 kVA AC` (HS3 + 11-kW-Wallbox = Doppellast)             | DC-gekoppelte Mittagsspeicherung; ZEREZ 4105 aktiv (`W-PX` vs. `G-PX` prüfen)                                                                                                                                                                                                             | [SAJ HS2-10K-T2-X](https://de-linker.com/de/produkt/saj-hs2-10k-t2-x/) · [SAJ HS3-8K-T2-W/G-PX](https://de-linker.com/de/produkt/saj-hs3-8k-t2-w-p/) · [SAJ-Matrix](https://de-linker.com/de/wechselrichter-speicher-kompatibilitaet/saj/) |
| **SAJ H2-T3** (`10 bis 30K-DE`)               | `50 A DC / ca. 19,5 bis 39 kVA AC`; `30K-DE` begrenzt auf `29,999 kVA / 43,4 A` | `150 bis 200 %` PV-Überbelegung auf 3 MPPT; ZEREZ 4105 aktiv                                                                                                                                                                                                                              | [SAJ H2-25K-T3](https://de-linker.com/de/produkt/saj-h2-25k-t3/) + `eManager-C1 Pro` + Zähler/3x CT                                                                                                                                        |
| **GoodWe ET-10 / ET-G10 / ETR-G10 & ESA 261** | `50 bis 125 kW / 137,5 kVA`; Gewerbe `§ 4.5.2` (kein 0,4-Faktor)                | `200 %` DC-Eingang (`ET/ETR`) + `261,25 kWh` LFP-Puffer; [ESA-4110-PDF (Dokument auf der Referenzseite)](https://de-linker.com/de/produkt/goodwe-esa-gw125-261-esa-lcn-g10/) · [ET-G10-4110-PDF (Dokument auf der Referenzseite)](https://de-linker.com/de/produkt/goodwe-gw100k-et-g10/) | [GW100K-ET-G10](https://de-linker.com/de/produkt/goodwe-gw100k-et-g10/) · [GW125/261-ESA-LCN-G10](https://de-linker.com/de/produkt/goodwe-esa-gw125-261-esa-lcn-g10/) + `SEC3000C` + `GM330`                                               |
| **SAJ CHS2** (`29.9K / 30K / 50K`)            | `29.9K-T4-X` fest `29,999 kVA / 43,3 A`; `50K` NS/MS                            | `200 %` PV-Eingang (6 MPPT bei 50K) + `57 bis 100,3 kWh` `CB2`-Racks; [4105-VDE-PDF (Dokument auf der Referenzseite)](https://de-linker.com/de/produkt/saj-chs2-50k-t6-x/)                                                                                                                | [SAJ CHS2-50K-T6-X](https://de-linker.com/de/produkt/saj-chs2-50k-t6-x/) + `SAJ eManager-C1 Pro`                                                                                                                                           |

### Vier Schritte & Prüfliste vor der Inbetriebnahme

1. **Steuerbare Lasten > 4,2 kW vollständig erfassen:** Dokumentieren Sie am Zählpunkt alle Speicherwechselrichter, Wallboxen (`HCA G2 7/11/22 kW`) und Wärmepumpen samt Inbetriebnahmedatum (`Ziffer 2.4.4`).
1. **Messkonzept & Tarifmodul festlegen:** Wählen Sie standardmäßig **Modul 1**, ergänzen Sie **Modul 3** nur bei aktivem `iMSys + Steuerbox` und tragfähiger Winter-Preisspreizung, oder trennen Sie Großverbraucher über **Modul 2**.
1. **60-%-Mittagsspitzen DC-seitig aufnehmen:** Kombinieren Sie `150 bis 200 %` PV-Überbelegung mit HV-LFP-Speichern (`ETA-G20`, `H2-T3`, `CHS2`, `ET/ETR-G10`) und halten Sie im Sommer morgendliche Speicherkapazität frei.
1. **Steuerbox-Pfad bei Eigenverbrauch testen:** Prüfen Sie die `RS485`-Linie als Einzel-Master (`120 Ohm`), die exakte Wandlerübersetzung (`40 mA` gegenüber `5 A`) und dass eine §-14a-Dimmung ausschließlich den Netzbezug begrenzt.

*Weiterführende Praxisleitfäden:* [Gewerbespeicher: Lastspitzenkappung & Skalierung](https://de-linker.com/de/gewerbespeicher-lastspitzenkappung-notstrom-skalierbarkeit/) · [Gewerbe-PV mit Notstrom nachrüsten](https://de-linker.com/de/gewerbe-pv-notstrom-nachruesten/) · [Heimspeicher: Notstrom & Eigenverbrauch](https://de-linker.com/de/heimspeicher-notstrom-eigenverbrauch/) · [Pylontech-Kompatibilitätshinweise](https://de-linker.com/de/wechselrichter-speicher-kompatibilitaet/pylontech/) · [Produkte vergleichen](https://de-linker.com/de/produkte-vergleichen/).

______________________________________________________________________

## 5. Fragen aus der Projektplanung (FAQ)

### 1. Entfällt die §-14a-Pflicht, wenn der Batteriespeicher per App auf „reines PV-Laden“ gestellt wird?

Nein. Die BNetzA-Festlegung `BK6-22-300` (`Ziffer 2.4.4`) stellt klar, dass eine softwareseitige Sperre des Netzladens nicht von § 14a EnWG befreit, sofern das Gerät technisch über 4,2 kW aus dem Netz beziehen kann.

### 2. Unterbricht ein §-14a-Dimmsignal des Netzbetreibers den solaren Eigenverbrauch im Gebäude?

Nein. Ein Steuersignal nach § 14a begrenzt ausschließlich den Wirkleistungsbezug aus dem öffentlichen Netz (auf mindestens 4,2 kW je Anlage bzw. den Gleichzeitigkeitsfaktor über das EMS). Eigene PV-Erzeugung und direkte Batterieladung bleiben unberührt.

### 3. Erhalten große Gewerbespeicher den 0,4-Skalierungsfaktor für die Mindestbezugsleistung?

Nein. In `BK6-22-300` `Ziffer 4.5.2` lehnt die BNetzA den 40-%-Skalierungsfaktor für Gewerbespeicher ausdrücklich ab (auch bei Anlagen bis 370 kW), da ein langsameres Laden aus dem Netz keine Funktionsschäden verursacht.

### 4. Wie verändert eine größere PV-Auslegung die Nutzung der Mittagserzeugung bei 60-%-Deckel?

Ein kompatibler DC-gekoppelter Speicher nimmt Überschüsse direkt auf der Gleichstromseite innerhalb der jeweiligen Lade- und Kapazitätsgrenzen auf. Dadurch sinken Abregelungsverluste durch die 60-%-Einspeisegrenze sowie in negativen Spotstunden gemäß den jeweiligen gesetzlichen Voraussetzungen.

### 5. Gilt der deutsche Umsatzsteuer-Nullsatz automatisch für Geräte zum B2B-Weiterverkauf?

Nein. `§ 12 Abs. 3 UStG` knüpft den Nullsteuersatz an den begünstigten Anlagenbetreiber und definierte Gebäudearten. Für den gewerblichen Weiterverkauf bestimmte Geräte unterliegen einer eigenständigen umsatzsteuerlichen Prüfung.

______________________________________________________________________

## 6. Amtliche Rechtsquellen & 1-zu-1-Projektangebot (30 kW – 5 MWh)

- **Gesetzestexte & Behördenquellen:** [EnWG § 14a](https://www.gesetze-im-internet.de/enwg_2005/__14a.html) · [EnWG § 118](https://www.gesetze-im-internet.de/enwg_2005/__118.html) · [EEG § 9](https://www.gesetze-im-internet.de/eeg_2014/__9.html) · [EEG § 51](https://www.gesetze-im-internet.de/eeg_2014/__51.html) · [StromNEV § 17](https://www.gesetze-im-internet.de/stromnev/__17.html) · [UStG § 12](https://www.gesetze-im-internet.de/ustg_1980/__12.html) · [BNetzA BK6-22-300](https://www.bundesnetzagentur.de/DE/Beschlusskammern/1_GZ/BK6-GZ/2022/BK6-22-300/BK6-22-300_Beschluss.html) · [SMARD Marktdaten](https://www.smard.de/home)
- **Linker-Fachportale & Engineering-Dokumente:** [§ 14a & Solarspitzengesetz Hub](https://de-linker.com/de/eu-netzkonformitaet/enwg-14a-solarspitzengesetz/) · [Alle Dokumente & Planungsvorlagen](https://de-linker.com/de/faq-dokumente/) · [Wechselrichter-Speicher-Kompatibilität](https://de-linker.com/de/wechselrichter-speicher-kompatibilitaet/) · [Für EPC-Partner](https://de-linker.com/de/fuer-epc/) · [Paket 7 Engineering-PDF (DE)](https://de-linker.com/downloads/engineering-toolkit/linker-eu-enwg-14a-solarspitzengesetz-leitfaden-2026-de.pdf)
- **Direkte B2B-Projektprüfung & schriftliches Projektangebot (`30 kW – 5 MWh`):** [Schriftliches Angebot anfragen](https://de-linker.com/de/kontakt/) · [chester@de-linker.com](mailto:chester@de-linker.com) · WhatsApp Business [+86 133 1289 2178](https://wa.me/8613312892178)

*Hinweis: Technische Fachreferenz auf Basis amtlicher Gesetzestexte, BNetzA-Festlegungen, ZEREZ-Registerdaten und hinterlegter Herstellerunterlagen (Stand Dezember 2026). Die verbindliche Netzanschlussfreigabe sowie die Tarifmeldung nach § 14a EnWG / § 9 EEG liegen ausschließlich beim zuständigen Verteilnetzbetreiber (VNB), der Zertifizierungsstelle und dem eingetragenen Elektrofachbetrieb.*
