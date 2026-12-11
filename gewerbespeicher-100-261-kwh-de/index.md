# Gewerbespeicher 100–261 kWh (Outdoor): Technische Kurzreferenz Europa 2026

Prüfumfang & Stand (05.12.2026)

Datenblatt- und garantiegeprüfte Kurzreferenz für **8 Marken und 9 Outdoor-Gewerbespeicher** der Klasse 100 bis 261 kWh (B2B-Fokus: 30 kW bis 5 MWh), gepflegt von der [Linker Technology GmbH](https://de-linker.com/de/) (Barleben, Deutschland). Vollständige Fachanalyse mit allen 18 Originalquellen: [Gewerbespeicher-Schränke 100–261 kWh im Vergleich 2026](https://de-linker.com/de/gewerbespeicher-100-bis-261-kwh-vergleich/) · Druckfähiges 8-Seiten-Technikdeck: [Technikdeck 2026 als PDF herunterladen](https://de-linker.com/downloads/engineering-toolkit/linker-eu-gewerbespeicher-100-261-kwh-2026-de.pdf).

Deutsche Netz-, Mess- und Schallgrenzen vor Bestellung prüfen

Summieren Sie Scheinleistung (ΣSAmax) und Dauerbetriebsstrom am Netzanschlusspunkt vor der Schaltanlagenplanung. In Deutschland greifen oberhalb von **30 kVA** der externe zentrale NA-Schutz (zNAS), oberhalb von **44 A** Dauerstrom die halbindirekte Wandlermessung nach VDE-AR-N 4100 und ab **135 kW** die Mittelspannungsregeln nach VDE-AR-N 4110 (Prüfung § 2 Abs. 4 NELEV). Holen Sie vor jeder Bestellung aktive **ZEREZ-ID**-Einträge und die **TA-Lärm**-Nachtabstände ein.

Unterhalb von 1 MWh ersetzen vorverdrahtete Outdoor-Schränke von 100 bis 261 kWh in europäischen Produktionsbetrieben, Logistikhallen und Gewerbeparks sowohl 20-Fuß-Container als auch bauliche IP21-Batterieräume. Diese Kurzreferenz vergleicht sechs Kernsysteme (GoodWe ESA 261, GoodWe ET/ETR + BAT-C, Pylontech OPTIM US L260-OMNI, SAJ CHS2 + CB2, Sungrow PowerStack ST255CS-2H und Huawei LUNA2000-215-2S10) zusammen mit drei europäischen Ausschreibungsreferenzen (SolaX TRENE, Fox ESS G-MAX und SolarEdge CSS-OD).

Jedes System bindet über eine von drei elektrischen Topologien in Ihre Gewerbeverteilung ein: reine 400-V-AC-Kopplung bei Bestands-PV, ein All-in-One-DC-Hybridschrank für neue 30- bis 100-kWp-Dächer oder eine Split-Outdoor-DC-Architektur für 75 bis 125 kW mit wandmontierter USV-Umschaltung. Sämtliche Werte stammen aus aktuellen europäischen Datenblättern und Garantie-PDFs; fehlende Herstellerangaben sind transparent als **Nicht angegeben** gekennzeichnet.

*Abbildung 1: Drei elektrische Kopplungspfade für europäische Outdoor-Gewerbespeicher von 100 bis 261 kWh. Quelle: [de-linker.com/de/loesung/gewerbespeicher/](https://de-linker.com/de/loesung/gewerbespeicher/).*

______________________________________________________________________

## 1. Topologie und Einbindung in Ihre Bestandsanlage

Legen Sie zuerst den Kopplungspfad fest, damit EEG-Bestandsvergütungen, Dachstring-Belegung und Ersatzstrom-Umschaltzeiten zur vorhandenen Hauptverteilung passen.

| Topologie                          | Typische Modelle                                                                                                       | PV- & Ersatzstromumfang                                                                                | Harte Projektgrenze                                                                                                |
| ---------------------------------- | ---------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------ |
| **AC-gekoppelter Outdoor-Schrank** | GoodWe ESA 261, Pylontech L260-OMNI, Sungrow ST255CS-2H, Huawei 215-2S10, SolaX TRENE, Fox ESS G-MAX, SolarEdge CSS-OD | 0 MPPT-Eingänge; Anschluss direkt an 400-V-AC-Sammelschiene neben Bestands-PV                          | Bestehende EEG-Strings bleiben unangetastet; SolarEdge CSS-OD verlangt zwingend AC-gekoppelte SolarEdge-PV vor Ort |
| **All-in-One-DC-Hybridschrank**    | SAJ CHS2 (29.9K / 30K / 50K) + CB2-100.3                                                                               | 4 MPPT (bis 60 kWp) oder 6 MPPT (bis 100 kWp / 200 % PV); integrierter 20-ms-STS + 200-A-Generatorport | Einzelschrank liefert 51,5–90,2 kWh nutzbar; nur Niederspannung nach VDE-AR-N 4105 (keine MS 4110)                 |
| **Split-Outdoor-DC-Hybrid**        | GoodWe ET 80–100 kW / ETR 80–125 kW + BAT-C (sowie Sungrow SH125CX + PowerKeeper)                                      | Direkte HV-DC-PV + wandmontierter GW125K-STS-G10 (21 kg, \<10 ms / 4 ms typisch, 210 A)                | **ET (563,2 V / 597–751 V) und ETR (700–1.000 V) niemals mischen** (inkompatible Batteriespannungsfenster)         |

*Praxishinweis:* Prüfen Sie frühzeitig, ob die Ersatzstromumschaltung intern erfolgt oder ein separater externer STS-Schaltschrank Stellfläche und Zusatzbudget bindet. Details im Leitfaden [Gewerbe-PV mit Notstrom nachrüsten](https://de-linker.com/de/gewerbe-pv-notstrom-nachruesten/).

______________________________________________________________________

## 2. 50-kW-Abendschicht (4-Stunden-Laufzeit) und Parallelbetrieb

Die Nennkapazität auf dem Typenschild entspricht dem realen AC-Zählerausgang nur teilweise. Die Tabelle rechnet eine 50-kW-Abendlast mit 85 % täglichem SOC-Fenster, 95 % DC-AC-Wirkungsgrad und 2,7 kW dauerhafter Flüssigkühl-Hilfslast (52,7 kW Bruttobezug).

| Systemkonfiguration     | Nutzbasis  | Netto-AC (85 % × 95 %) | 50 kW brutto / mit 2,7 kW Aux | Max. Parallel (Netz / Insel)                                      |
| ----------------------- | ---------- | ---------------------- | ----------------------------- | ----------------------------------------------------------------- |
| **GoodWe ESA 261**      | 261,25 kWh | 211,0 kWh              | 4,22 h / **4,00 h**           | 20 via SEC3000C (8 Master-Slave) / 2 (250K STS) oder 4 (500K STS) |
| **Sungrow ST255CS-2H**  | 257,00 kWh | 207,5 kWh              | 4,15 h / 3,94 h               | 25 netzparallel (6,42 MWh) / 20 im Inselbetrieb                   |
| **Pylontech L260-OMNI** | 254,80 kWh | 205,8 kWh              | 4,12 h / 3,90 h               | 6 laut Datenblatt (1.560 kWh; bis 10 laut Memodo 2026)            |
| **SolaX TRENE 261**     | 247,95 kWh | 200,2 kWh              | 4,00 h / 3,80 h               | 16 netzparallel (4,17 MWh) / 6 im Inselbetrieb (ext. AC-Schrank)  |
| **Huawei 215-2S10**     | 215,00 kWh | 173,6 kWh              | 3,47 h / 3,29 h               | 50 netzparallel (30 / 7,2 MWh laut SOLSOL 2026)                   |
| **SAJ 50K + 1× CB2**    | 90,20 kWh  | 72,8 kWh               | 1,46 h / 1,38 h               | Bis +3 CB2-Racks je Einheit; 2–10 CHS2 via eManager-C1 Pro        |
| **SAJ 50K + 2× CB2**    | 180,40 kWh | 145,7 kWh              | 2,91 h / 2,76 h               | Mit 3× CB2: 270,6 kWh nutzbar (4,37 h brutto)                     |

*Abbildung 2: Berechnete AC-Laufzeit bei 50 kW Dauerlast inklusive 2,7 kW Hilfsleistung. Quelle: [de-linker.com/de/gewerbespeicher-100-bis-261-kwh-vergleich/](https://de-linker.com/de/gewerbespeicher-100-bis-261-kwh-vergleich/).*

*Praxishinweis:* Die zulässige Schrankanzahl sinkt im Ersatzstrombetrieb häufig stark (GoodWe ESA von 20 auf 2 bzw. 4 Einheiten; SolaX TRENE von 16 auf 6). Prüfen Sie die Insel-Parallelgrenze stets getrennt vom Netzparallelbetrieb.

______________________________________________________________________

## 3. Kühlung, TA-Lärm-Nachtabstände und Küstenklassen

Jede Erhöhung des Schalldruckpegels um 10 dB verdreifacht näherungsweise den Freifeldabstand zu den Nachtrichtwerten der TA Lärm (45 dB(A) im Mischgebiet, 50 dB(A) im Gewerbegebiet, 40 dB(A) im Wohngebiet).

| Schallklasse (1 m)     | Betroffene Modelle                                                | Abstand (Gewerbe / Misch / Wohn)   | Einbringung & Gewicht                                                                 | Küstenregel ISO 12944                                                                                                |
| ---------------------- | ----------------------------------------------------------------- | ---------------------------------- | ------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------- |
| **≤65 dB(A)**          | Sungrow ST255CS-2H, Huawei LUNA2000-215-2S10                      | 5,6 m / **10 m** / 18 m            | 5-t-Stapler oder Kran (≤2.800–2.900 kg); Huawei braucht 1,0 m hinten / 0,6 m seitlich | Sungrow liefert C5 serienmäßig; Huawei begrenzt C5-Küstenstandorte auf 5 Jahre                                       |
| **≤70 dB**             | GoodWe ESA 261, GoodWe BAT-LC/D, Fox ESS G-MAX, SolarEdge CSS-OD  | 10 m / **18 m** / 32 m             | 2.360–2.580 kg (5-t-Stapler / Kran; ESA benötigt ≥2,5 m Fahrgasse)                    | GoodWe ohne C5 \<2 km Meer: Garantie erlischt (2–5 km = 2 Jahre; C5 \<500 m = 2 Jahre); SolarEdge ≥2 km landeinwärts |
| **75 dB**              | Pylontech OPTIM US L260-OMNI (EU-Handbuch V1.0)                   | 18 m / **32 m** / 56 m             | 2.900 kg auf schmalster 1,24-m²-Fläche (950 × 1.300 mm); Sockel ≥300 mm               | C5-Küstenklasse im vorliegenden Datenblatt nicht angegeben                                                           |
| **dB nicht angegeben** | SAJ CHS2 + CB2 (HVAC ohne Glykol), SolaX TRENE (Flüssig + Lüfter) | Hersteller-Schallbericht anfordern | SAJ: 1.035–1.365 kg per **2-t-Stapler**; SolaX: 2.810 kg                              | SAJ Korrosionsklasse nicht angegeben                                                                                 |

*Abbildung 3: Gewichtsklassen für die Baustellenlogistik im Verhältnis zu den TA-Lärm-Nachtabständen.*

*Praxishinweis:* Flüssiggekühlte Systeme mit 50 % Ethylenglykol verlangen Kühlmittel-, Ventil- und Filterprüfungen im 6- bis 12-Monats-Takt (Pylontech schreibt zusätzlich halbjährliche Relais- und Aerosolprüfungen vor). Klimatisierte HVAC-Schränke (SAJ CHS2, GoodWe BAT-AC, SolarEdge CSS-OD) sparen den Glykolkreis, erfordern jedoch quartalsweise Sichtprüfungen und halbjährliche Filterreinigung.

______________________________________________________________________

## 4. Rundlauf-Wirkungsgrad und Zyklen-Messbedingungen

Datenblatt-Wirkungsgrade beziehen sich auf unterschiedliche Messpunkte im Strompfad. Vergleichen Sie die Messgrenze, bevor Sie Zahlen in Ihre Wirtschaftlichkeitsrechnung übernehmen.

| System                   | Datenblattangabe                   | Tatsächlich gemessener Pfad                                           | Zyklen- & SOH-Basis                                          |
| ------------------------ | ---------------------------------- | --------------------------------------------------------------------- | ------------------------------------------------------------ |
| **GoodWe ESA 261**       | 98,6 % PCS / 92,0 % System         | PCS + Batterie (Kühler-Hilfslast nicht gesondert ausgewiesen)         | 6.000 Zyklen (20–35 °C, ≤90 % DoD, 70 % EOL)                 |
| **GoodWe BAT-C (Split)** | 94 % (208.9-LC) / 93 % (261.2-LCD) | DC-Batterieseite bei 100 % DoD, 0,5P, 25 ± 2 °C (ohne Wechselrichter) | ≥10.000 Laborzyklen; Garantiegrenze 636,19 / 844,42 MWh      |
| **Pylontech L260-OMNI**  | >95 % RTE / 98 % CEC               | >95 % DC-Batterieseite bei 0,5C; 98 % PCS CEC; 2,7 kW Aux separat     | >8.500 Zyklen im Datenblatt (98 % DoD Einzelstrang)          |
| **SAJ CHS2 + CB2**       | 98,0 % max. / 96,0 % Bat→AC        | Einweg-Umwandlung; voller AC-AC-RTE inkl. HVAC nicht angegeben        | 90,2 kWh nutzbar (ca. 90 % DoD); Zyklen nach Landesgarantie  |
| **Sungrow ST255CS-2H**   | 98,5 % PCS / 90 % System-RTE       | 98,5 % nur PCS; 90 % auf Produktseite ohne Prüfprotokoll              | 8.760 Zyklen bis ≥65 % SOH (100 % DoD, Garantie)             |
| **Huawei 215-2S10**      | 91,3 % max. Zyklenwirkungsgrad     | AC-Zyklus bei 25 °C, 0,5 CP, 400 Vac (Aux ≤5 kW separat)              | 7.300 Zyklen bis 60 % SOH (100 % DoD, 0,5 CP, ≤2 Zyklen/Tag) |
| **SolaX TRENE 261**      | 98 % max. Wirkungsgrad             | Nur PCS (X3-TRENE-125K); AC-AC-RTE nicht angegeben                    | ≥8.000 Zyklen bei **0,25C** bis 70 % EOL                     |
| **Fox ESS G-MAX 215**    | >89 % RTE                          | System-RTE (>89 %); Umgebungs- und Aux-Protokoll nicht angegeben      | ≥8.000 Datenblatt; Garantie 70 % oder 1.304 MWh              |
| **SolarEdge CSS-OD 197** | 97,5 % max. Wechselrichter         | Nur PCS050-Wechselrichter; AC-AC-RTE inkl. HVAC nicht angegeben       | 7.000 Zyklen oder 10 Jahre bis 70 % SOH                      |

*Praxishinweis:* Kalkulieren Sie Lastspitzenkappung und Arbitrage in Europa konservativ mit **86 % bis 90 % vollständigem AC-AC-Systemwirkungsgrad** inklusive Kühlung und Standby-Verbrauch.

______________________________________________________________________

## 5. Garantieaufschlüsselung, Cloud-Bindung und deutsche Netzschwellen

Pauschale „10-Jahres-Garantien“ klammern häufig Flüssigkühler, Lüfter, Brandschutz, Gassensoren oder Offline-Standorte aus.

| System                   | Produkt- & Nebenkomponenten                                                                    | Leistungsgarantie                                           | Cloud- & Inbetriebnahmepflicht                                                    |
| ------------------------ | ---------------------------------------------------------------------------------------------- | ----------------------------------------------------------- | --------------------------------------------------------------------------------- |
| **GoodWe ESA 261**       | Elektronik 5 Jahre (erw. 10 Jahre); Kühler, Brandschutz & Schloss 2 Jahre (5 Jahre über SEMS+) | 10 Jahre / 70 % von 261,25 kWh oder 6.000 Zyklen            | Keine nachträgliche Pack-Erweiterung; SEMS+-Anbindung für 5 Jahre Kühler nötig    |
| **GoodWe BAT-C**         | BMS 5 Jahre, Flüssigkühlung 3 Jahre, Brandschutz 2 Jahre, Gassensor 1 Jahr (erw. 10 Jahre)     | 10 Jahre / 70 % oder 636,19 / 844,42 MWh                    | GW261.2-BAT-LCD-G10 erlaubt Mischen neuer und gealterter Packs                    |
| **Pylontech L260-OMNI**  | EU-Garantieschlüssel in vorliegenden Unterlagen nicht angegeben                                | Datenblatt >8.500 Zyklen (EOL % & MWh vertraglich fixieren) | 50 % Ethylenglykol; halbjährliche Relais- & Aerosolprüfung Pflicht                |
| **SAJ CHS2 + CB2**       | Datenblatt 10 Jahre; Handbuch V0.2 Tabelle 5 / 10 Jahre                                        | 51,5–90,2 kWh nutzbar (EU-Durchsatzgrenze bestätigen)       | Werksseitig vorverdrahtet; quartalsweise HVAC- & halbjährliche Filterwartung      |
| **Sungrow ST255CS-2H**   | 5 Jahre Basis (kostenpfl. 10–15 Jahre); Lüfter 2 Jahre (nicht verlängerbar)                    | ≥65 % SOH / 8.760 Zyklen (endet mit Produktgarantie)        | iSolarCloud & Wartung verpflichtend; EU-Vertrieb inkl. OEM-IBN (SOLSOL 2026)      |
| **Huawei 215-2S10**      | Europa 2 Jahre Basis + 8 Jahre Erweitert (SACU/SmartLogger 1+1 Jahr)                           | 60 % SOH / 7.300 Zyklen (-30 bis +40 °C)                    | **Offline >6 Monate streicht +8 Jahre Erweitert** ohne 10-Jahres-PM-Vertrag       |
| **SolaX TRENE 261**      | 10-Jahres-Rahmen (SOLSOL 2026; Kühler-Aufteilung prüfen)                                       | 10 Jahre bei 95 % DoD bis 70 % SOH (0,25C)                  | Kostenpflichtige SolaX-Werksinbetriebnahme Pflicht (SOLSOL 2026)                  |
| **Fox ESS G-MAX 215**    | 5 Jahre auf PCS, Flüssigkühlung & Brandschutz; 3 Jahre Ersatzteile                             | 10 Jahre / 70 % oder 1.304 MWh (≤2 Zyklen/Tag)              | Fox-Cloud-Registrierung binnen 3–6 Monaten; Dauer-Online & Remote-Updates Pflicht |
| **SolarEdge CSS-OD 197** | 10 Jahre einheitliche System- & Leistungsgarantie                                              | 10 Jahre / 7.000 Zyklen bis 70 % SOH                        | AC-gekoppelte SolarEdge-PV Pflicht; kostenpflichtige IBN (SOLSOL 2026)            |

### Kurzcheck deutscher Netzanschlussschwellen

| Schwelle                 | Auslösegröße                       | Genehmigungsfolge                                            | Passende Modell-Referenz                                                        |
| ------------------------ | ---------------------------------- | ------------------------------------------------------------ | ------------------------------------------------------------------------------- |
| **29,999 kW / 43,3 A**   | Summen-AC-Leistung & Dauerstrom    | Bleibt unter 30 kVA externem zNAS und 44 A Wandlermessung    | SAJ CHS2-29.9K-T4-X (TÜV A3 50661614 0001 fest auf 29.999 VA / 43,3 A)          |
| **125 kW (\<135 kW)**    | Summen-Wirkleistung am Standort    | Bleibt unterhalb der 135-kW-Grenze zur VDE-AR-N 4110 (Typ B) | GoodWe ESA 261 trägt NS- (A3 50677141 0001) & MS-Zertifikate (250008RECO10-CER) |
| **Fehlende VDE-Listung** | Pylontech L260-OMNI, Fox ESS G-MAX | VDE-AR-N 4105 / 4110 im Datenblatt nicht gelistet            | Schriftliche VNB-Freigabe und aktive ZEREZ-ID vor Bestellung einholen           |

*Praxishinweis:* Länderübergreifende Anforderungen für Österreich (OVE R 25 / TOR), die Schweiz (VSE NA/EEA-NE7) und Dänemark (Energinet GPD Positivliste) finden Sie unter [EU Grid Standards (DE/AT/CH/DK)](https://linker-technology-gmbh.github.io/eu-ci-bess-grid-reference/eu-grid-standards/index.md).

______________________________________________________________________

## 6. Europäische Preisbänder 2026 und Entscheidungsmatrix

Die Preisbänder spiegeln Marktwerte aus dem sun.store Battery Index (Mai 2026) und deutschen Gewerbeprojekten im Photovoltaikforum wider.

| Beschaffungsumfang                      | Typisches Band 2026                   | Wesentliche Kostentreiber                                                      |
| --------------------------------------- | ------------------------------------- | ------------------------------------------------------------------------------ |
| **Offene 261-kWh-Schrankhardware**      | Rund 200 €/kWh                        | Integrierter 125-kW-/261-kWh-Flüssigkühlschrank vor Tiefbau & Schaltanlage     |
| **Geschlossene Marken-C&I-Hardware**    | Über 230 €/kWh                        | Proprietäre Schränke, verpflichtende OEM-Inbetriebnahme und Garantiepakete     |
| **Modulare 100-kWh-Hybridschränke**     | Höherer €/kWh, geringerer Start-CAPEX | Start ab 51,5–90,2 kWh per 2-t-Stapler; spart PV-Wechselrichter & externen STS |
| **Schlüsselfertiges C&I-Gesamtprojekt** | 450–600 €/kWh                         | Betonfundament, AC-Schaltanlage, Wandler/EMS, Netzstudie, VNB-Anmeldung & IBN  |

### Standort-Entscheidungsmatrix (7 Hauptengpässe)

| Ihre wichtigste Standortpriorität                | Empfohlene Vorauswahl               | Technischer Hauptgrund                                                            |
| ------------------------------------------------ | ----------------------------------- | --------------------------------------------------------------------------------- |
| Günstigster 261-kWh-Preis + VDE 4105 & 4110      | **GoodWe ESA 261**                  | NS-/MS-Einheitenzertifikate, 4,00–4,22 h bei 50 kW, bis 20 Einheiten via SEC3000C |
| Unter 30 kVA zNAS & 44 A Wandlermessung          | **SAJ CHS2-29.9K-T4-X**             | Zertifiziert 29.999 VA / 43,3 A, 4 MPPT, 20-ms-STS, 2-t-Stapler                   |
| Neues 50–100-kWp-Dach + 20-ms-Backup + Generator | **SAJ CHS2-50K + CB2-100.3**        | 6 MPPT (200 % PV), kein externer STS, erweiterbar um +3 CB2-Schränke              |
| Neues 80–125-kW-Dach + \<10-ms- (4 ms) USV       | **GoodWe ET/ETR + BAT-LC(D)**       | Wandmontierter 21-kg-GW125K-STS-G10; ETR + 261.2-BAT-LCD mischt neue/alte Packs   |
| Schmale 1,24-m²-Fläche im EN-50549-Markt         | **Pylontech L260-OMNI**             | Schmalste 950 × 1.300 mm, IP55, transparente 2,7-kW-Hilfslast (75 dB prüfen)      |
| Strenger Nachtlärm ≤65 dB oder C5-Küstenluft     | **Sungrow ST255CS-2H / Huawei 215** | Beide ≤65 dB(A) in 1 m; Sungrow C5 Serie, Huawei voll bis 50 °C                   |
| Bestehende SolarEdge-PV + 10-Jahres-Garantie     | **SolarEdge CSS-OD 197**            | Einheitliche 10-Jahres-Garantie + VDE 4105 & 4110 (98,5-kW-Limit, SE-PV Pflicht)  |

______________________________________________________________________

## 7. Markenprofile für den Direktabsprung im Inhaltsverzeichnis

Über die Seitenleiste springen Sie ohne Umwege direkt zu den sechs Kernsystemen und den drei europäischen Vergleichsmodellen.

### GoodWe ESA 261 (GW125/261-ESA-LCN-G10)

| Kriterium                | Geprüfter Datenblatt- & Garantiewert                                                                                                                                                           |
| ------------------------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **Topologie & Leistung** | AC-gekoppelt (0 MPPT) · 125 kW (137,5 kVA max.) · 261,25 / 261,25 kWh (314 Ah)                                                                                                                 |
| **Kühlung, Schall & IP** | Pack-Flüssig + PCS-Lüfter · ≤70 dB (18 m Mischgebiet) · IP54 · 1.050 × 1.400 × 2.250 mm · 2.580 kg                                                                                             |
| **Normen & Skalierung**  | VDE-AR-N 4105 (A3 50677141 0001), VDE 4110/4120/4130 (250008RECO10-CER), EN 50549-1/-10 · 20 netzparallel (SEC3000C) / 2 (250K STS) oder 4 (500K STS) Insel                                    |
| **Belegte Grenzen**      | Gehäuse IP54; keine nachträgliche Pack-Erweiterung; Kühler/Brandschutz/Schloss 2 Jahre ohne SEMS+ (5 Jahre mit SEMS+); ohne C5 \<2 km Meer Garantieverlust; externer STS für Ersatzstrom nötig |

Produktseite: [GoodWe GW125/261-ESA-LCN-G10](https://de-linker.com/de/produkt/goodwe-esa-gw125-261-esa-lcn-g10/).

### GoodWe ET / ETR 80–125 kW + BAT-C

| Kriterium                     | Geprüfter Datenblatt- & Garantiewert                                                                                                                                               |
| ----------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **Topologie & Leistung**      | Split-Outdoor-DC-Hybrid · ET 80–100 kW / ETR 80–125 kW · BAT-AC 110 / BAT-LC 202,7 / BAT-LCD 250,9 kWh nutzbar                                                                     |
| **Kühlung, Schall & Gewicht** | HVAC (BAT-AC \<1.400 kg) oder Flüssig (BAT-LC/D ≤2.440 kg, 1.050 × 1.565 × 2.025 mm) · ≤70 dB (ETR \<60 dB)                                                                        |
| **Normen & Backup**           | ET 75–100K: VDE 4105 + 4110 · ETR: VDE 4105, EN 50549 · Wandmontierter GW125K-STS-G10 (21 kg, IP54, \<10 ms / 4 ms typ., 125 kW / 137,5 kVA / 210 A)                               |
| **Belegte Grenzen**           | ET (563,2 V / 597–751 V) und ETR (700–1.000 V) niemals kombinieren; Nebenkomponenten 5/3/2/1 Jahre (erw. 10 Jahre); GW261.2-BAT-LCD unterstützt Mischen neuer und gealterter Packs |

Kompatibilitätsübersicht: [C&I Inverter-Battery Compatibility](https://linker-technology-gmbh.github.io/eu-ci-bess-grid-reference/inverter-battery-compatibility/index.md).

### Pylontech OPTIM US L260-OMNI

| Kriterium                | Geprüfter Datenblatt- & Garantiewert                                                                                                                                                                                   |
| ------------------------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **Topologie & Leistung** | AC-gekoppelt (0 MPPT) · 125 kW (110 % Überlast) · 260 kWh nom. (ca. 254,8 kWh bei 98 % DoD)                                                                                                                            |
| **Kühlung, Schall & IP** | Vollflüssig (50 % Glykol/Wasser; 2,56 kW Kühlung, 2,7 kW Dauer- / 3,85 kW Spitzen-Aux) · **75 dB** (32 m Mischgebiet) · IP55 · 950 × 1.300 × 2.480 mm (1,24 m²) · 2.900 kg (Sockel ≥300 mm)                            |
| **Normen & Skalierung**  | EN 50549-1/-2, VDE 2510-50, IEC 62619 · 6 parallel laut Datenblatt (1.560 kWh; bis 10 laut Memodo 2026)                                                                                                                |
| **Belegte Grenzen**      | Höchster Schallwert im Feld (75 dB); VDE-AR-N 4105 / 4110 nicht gelistet (schriftliche VNB- & ZEREZ-ID-Klärung in DE nötig); EU-Garantieschlüssel nicht angegeben; halbjährliche Relais-/Aerosolprüfung; 2,9 t Gewicht |

Produktseite: [Pylontech OPTIM US L260-OMNI](https://de-linker.com/de/produkt/pylontech-optim-us-l260-omni/).

### SAJ CHS2 (29.9K–50K) + CB2

| Kriterium                | Geprüfter Datenblatt- & Garantiewert                                                                                                                                                                                                                           |
| ------------------------ | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **Topologie & Leistung** | All-in-One-DC-Hybrid · 29,999 / 30 / 50 kW · 4 MPPT (60 kWp) oder 6 MPPT (100 kWp / 200 % PV) · 57,3–100,3 nom. / 51,5–90,2 kWh nutzbar (50K Backup 55 kVA / 5 s 75 kVA)                                                                                       |
| **Kühlung, Schall & IP** | Klima HVAC (ohne Glykol) · dB nicht angegeben · IP55 · 988 × 1.065 × 1.980 mm · **1.035–1.365 kg (2-t-Stapler)**                                                                                                                                               |
| **Normen & Skalierung**  | VDE-AR-N 4105 (29.9K TÜV A3 50661614 0001 fest 29.999 VA / 43,3 A), EN 50549-1, G98/G99 · Integrierter 20-ms-STS + 200-A-Generatorport · +3 CB2 je Einheit; 2–10 CHS2 via eManager-C1 Pro                                                                      |
| **Belegte Grenzen**      | Einzelschrank 90,2 kWh nutzbar (2–3× CB2 für lange 50-kW-Schichten); nur Niederspannung (keine VDE 4110); Datenblatt 10 Jahre gegenüber Handbuch V0.2 5/10 Jahre; quartalsweise HVAC- & halbjährliche Filterwartung; Schallwert & Küstenklasse nicht angegeben |

Produktseite: [SAJ CHS2-50K-T6-X](https://de-linker.com/de/produkt/saj-chs2-50k-t6-x/).

### Sungrow PowerStack ST255CS-2H

| Kriterium                    | Geprüfter Datenblatt- & Garantiewert                                                                                                                                                                       |
| ---------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **Topologie & Leistung**     | AC-gekoppelt (0 MPPT) · 125 kW (400 V, 3P4L) · 257 kWh nom. (314 Ah, 0–100 % DoD) · (Split SH125CX + PowerKeeper ST050-250CF ebenfalls verfügbar)                                                          |
| **Kühlung, Schall & Schutz** | Vollflüssig (Zell-ΔT ≤2,5 °C) · **≤65 dB** (10 m Mischgebiet) · **C5-Küstenschutz Serie** · IP nicht angegeben · 1.150 × 1.610 × 2.450 mm · ≤2.900 kg                                                      |
| **Normen & Skalierung**      | IEC 62619, IEC 63056, IEC 62933, UN 38.3, UL 9540A (VDE in Tabelle 1 nicht gelistet) · **25 netzparallel (6,42 MWh) / 20 Insel** · automatische Umschaltung & 100 % Schieflast                             |
| **Belegte Grenzen**          | 5 Jahre Basisgarantie (kostenpfl. 10–15 Jahre); Lüfter 2 Jahre nicht verlängerbar; Leistungsgarantie (≥65 % SOH / 8.760 Zyklen) an Produktgarantie gekoppelt; iSolarCloud & Wartung Pflicht; 2,9 t Gewicht |

### Huawei LUNA2000-215-2S10

| Kriterium                      | Geprüfter Datenblatt- & Garantiewert                                                                                                                                                                                                         |
| ------------------------------ | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **Topologie & Leistung**       | AC-gekoppelt (0 MPPT) · 108 kW (PCS2000-108K-MB1) · 215,0 kWh (0–100 % DoD; 241-kWh-Variante existiert)                                                                                                                                      |
| **Kühlung, Schall & Abstände** | Hybrid Flüssig + Luft (volle Leistung bis 50 °C; Aux ≤5 kW, Standby ≤150 W) · **≤65 dB(A)** (10 m Mischgebiet) · IP nicht angegeben · 1.150 × 1.800 × 2.100 mm · ≤2.800 kg · 1,0 m hinterer Brandschutz / 0,6 m seitlich                     |
| **Normen & Skalierung**        | EN 50549, VDE-AR-E 2510-2/50, IEC 62619, IEC 62933-5-1/2 · 50 netzparallel (SOLSOL 2026 nennt 30 / 7,2 MWh) · Inselbetrieb benötigt externe USV + SACU + MGC5000                                                                             |
| **Belegte Grenzen**            | Höheres geschlossenes Preisniveau (>230 €/kWh); 215 kWh erreichen nur 3,29 h bei 50 kW inkl. Aux; 60 % EOL SOH; Europa 2 Jahre Basis + 8 Jahre Erweitert erlöschen bei Offline >6 Monaten ohne 10-Jahres-PM-Vertrag; C5 auf 5 Jahre begrenzt |

### SolaX TRENE P125B261L-E (Vergleichsreferenz)

| Kriterium              | Geprüfter Datenblatt- & Garantiewert                                                                                                                                                                  |
| ---------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **Leistung & Energie** | AC-gekoppelt · 125 kW (137,5 kVA max.) · 261 kWh nom. (247,95 kWh nutzbar bei 95 % DoD, SOLSOL) · 4,00 h brutto / 3,80 h inkl. Aux bei 50 kW                                                          |
| **Kühlung & Normen**   | Pack-Flüssig + PCS-Lüfter · dB nicht angegeben · 1.350 × 1.350 × 2.355 mm · 2.810 kg · VDE-AR-N 4105, EN 50549, VDE 2510-50, IEC 62619                                                                |
| **Belegte Grenzen**    | Kostenpflichtige SolaX-Werksinbetriebnahme Pflicht (SOLSOL 2026); ≥8.000 Zyklen bei halber Rate 0,25C; 98 % nur PCS-Wert; Parallelbetrieb sinkt von 16 netzparallel auf 6 Insel (externer AC-Schrank) |

### Fox ESS G-MAX GM215kWh-100kW-2hF (Vergleichsreferenz)

| Kriterium              | Geprüfter Datenblatt- & Garantiewert                                                                                                                                                                                                     |
| ---------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **Leistung & Energie** | AC-gekoppelt · 100 kW (110 kW Spitze) · 215 kWh (280 Ah, 0–100 % DoD) · >89 % System-RTE (Protokoll nicht angegeben)                                                                                                                     |
| **Kühlung & Normen**   | Flüssigkühlung (V1.6) · \<70 dB · 1.040 × 1.500 × 2.200 mm · \<2.500 kg · EN 50549-1/-2/-10, G99, TOR Typ A                                                                                                                              |
| **Belegte Grenzen**    | VDE-AR-N 4105 / 4110 nicht gelistet; PCS, Flüssigkühlung & Brandschutz auf 5 Jahre begrenzt; 10 Jahre 70 % oder 1.304 MWh Durchsatz; Insel nur Entlade-Schwarzstart; Fox-Cloud-Dauerverbindung und Remote-Firmware-Updates verpflichtend |

### SolarEdge CSS-OD 197 kWh (Vergleichsreferenz)

| Kriterium              | Geprüfter Datenblatt- & Garantiewert                                                                                                                                                                               |
| ---------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| **Leistung & Energie** | AC-gekoppelt · 50 oder 98,5 kW (2× PCS050 bei 0,5C begrenzt) · 197,12 / 187,15 kWh nutzbar (102,4-kWh-Variante existiert)                                                                                          |
| **Kühlung & Normen**   | Integrierte HVAC-Klimatisierung (separater 220-V-Anschluss; Kälte-Derating -30 bis -10 °C) · \<70 dBA · 1.300 × 1.200 × 2.360 mm · 2.360 kg (+68 kg/PCS) · VDE-AR-N 4105, VDE-AR-N 4110, EN 50549-1/-10, IEC 62619 |
| **Belegte Grenzen**    | Zwingend vorhandene AC-gekoppelte SolarEdge-PV am Standort; Außenaufstellung ≥2 km landeinwärts; kostenpflichtige IBN (SOLSOL 2026); externer CBI-STS bis ≤2 Einheiten; 97,5 % gilt nur für den Wechselrichter     |

______________________________________________________________________

## 8. Sechs Pflichtangaben vor Ihrer Angebotsanfrage & B2B-Kontakt

Legen Sie jeder europäischen Gewerbespeicher-Anfrage diese sechs Standortdaten bei, um fünfstellige Nachträge bei der Inbetriebnahme zu vermeiden:

1. **12 Monate 15-Minuten-RLM-Lastgangdaten (CSV):** Ziel-Leistungsgrenze für Lastspitzenkappung (kW), längste durchgehende Spitzendauer in Stunden und Nachladefenster.
1. **Kopplungspfad und Bestands-PV-Wechselrichter:** Klärung, ob Bestandsstrings an der 400-V-AC-Sammelschiene bleiben oder neue Dachstrings direkt in einen DC-Hybridschrank oder ein Split-System laufen.
1. **Exakte Netzzertifikate und ZEREZ-ID:** Festlegung auf VDE-AR-N 4105, VDE-AR-N 4110 oder EN 50549-1/-2 sowie Prüfung der Standortsumme ΣSAmax gegen 30 kVA, 44 A und 135 kW.
1. **Schallabstand, Kranzufahrt und Küstenklasse:** Gemessener TA-Lärm-Abstand zur nächsten Gewerbe-, Misch- oder Wohngebietsgrenze, Bestätigung 2-t-Stapler gegenüber Kranzufahrt und Angabe ISO 12944 C3–C5.
1. **Ersatzstromumfang und EMS-Schnittstelle:** Festlegung auf Netzparallelbetrieb gegenüber integriertem 20-ms-STS, wandmontiertem \<10-ms-STS oder externer Microgrid-Schaltung samt Modbus TCP / § 14a EnWG und nA/5A-Klappwandler-Übersetzung.
1. **Schriftliche Garantieaufschlüsselung und Inbetriebnahmekosten:** Verbindliches regionales Garantie-PDF mit Ausweisung von PCS, Kühler, Brandschutz, Cloud-Pflicht und etwaigen OEM-Inbetriebnahmegebühren.

### 1-zu-1 B2B-Projektangebot anfordern (30 kW – 5 MWh)

Die Linker Technology GmbH unterstützt europäische Fachbetriebe, EPCs und gewerbliche Projektentwickler bei GoodWe-, SAJ- und Pylontech-Gewerbespeichern (Prüfung der OEM-Kompatibilität nach GoodWe EMEA V029.1, passender nA/5A-Stromwandler, SEC3000C oder eManager-C1 Pro, STS-Schalttechnik sowie VDE-AR-N-4105-/4110-Einheitenzertifikate für Ihr schriftliches Projektangebot in EUR netto):

- **Vollständiger 8-Marken-Vergleich (DE):** [de-linker.com/de/gewerbespeicher-100-bis-261-kwh-vergleich/](https://de-linker.com/de/gewerbespeicher-100-bis-261-kwh-vergleich/)
- **Gewerbespeicher-Lösungen (DE):** [de-linker.com/de/loesung/gewerbespeicher/](https://de-linker.com/de/loesung/gewerbespeicher/)
- **Schriftliches Projektangebot anfordern:** [de-linker.com/de/kontakt/?intent=offer](https://de-linker.com/de/kontakt/?intent=offer)
- **Direkter Engineering-Kontakt:** [chester@de-linker.com](mailto:chester@de-linker.com) ([Chester John](https://de-linker.com/de/ueber-uns/chester-john/))
- **WhatsApp Business:** [+86 133 1289 2178](https://wa.me/8613312892178)

______________________________________________________________________

## 9. Primärquellen

Alle Kennwerte dieser Kurzreferenz stützen sich auf die 18 Originaldatenblätter, regionalen Garantiebedingungen und Normen im [de-linker.com Fachvergleich 2026](https://de-linker.com/de/gewerbespeicher-100-bis-261-kwh-vergleich/), darunter GoodWe EMEA ESA 261 (V1.1 / Garantie Rev 1.4) & BAT-C (V2.2), SAJ CHS2 + CB2, Pylontech OPTIM US L260-OMNI (EU-Handbuch V1.0), Sungrow ST255CS-2H (V1 EUR / Garantie V2026-04-23), Huawei LUNA2000-215-2S10 (EU-Garantie V2.0), SolaX TRENE (V1.3), Fox ESS G-MAX (V1.6 / Garantie V4.0), SolarEdge CSS-OD 197, sun.store Battery Index (Mai 2026), VDE-AR-N 4105 / 4110, TA Lärm Abschnitt 6.1 und FGW ZEREZ.
