# European 100–261 kWh Commercial Battery Cabinets: Engineering Quick Reference (2026)

Verification Scope (2026-12-05)

Datasheet- and warranty-PDF-verified reference for **8 brands and 9 outdoor commercial battery cabinets** in the 100–261 kWh class (B2B scope: 30 kW – 5 MWh), maintained by [Linker Technology GmbH](https://de-linker.com/) (Barleben, Germany). Full comparative narrative and 18 primary citations: [100–261 kWh Commercial Battery Cabinets Europe (2026)](https://de-linker.com/commercial-battery-storage-cabinet-100-261-kwh-europe/) · Printable 8-page technical deck: [Download 2026 Engineering Summary PDF](https://de-linker.com/downloads/engineering-toolkit/linker-eu-ci-battery-cabinets-100-261-kwh-2026-en.pdf).

German Grid, Metering & Acoustic Red Lines

Check cumulative site apparent power (ΣSAmax) and continuous phase current before specifying switchgear. In Germany, external central NA-Schutz (zNAS) applies above **30 kVA**, semi-indirect CT metering (Wandlermessung under VDE-AR-N 4100) applies above **44 A** continuous current, and VDE-AR-N 4110 Type B medium-voltage rules begin at **135 kW** (subject to § 2(4) NELEV checks). Always confirm active **ZEREZ-ID** unit certificates and **TA Lärm** nighttime setback distances before issuing purchase orders.

Below 1 MWh, pre-wired 100–261 kWh outdoor cabinets replace 20-foot container builds and indoor IP21 battery rooms across European factories, logistics depots, and commercial roofs. This quick reference covers six core engineering configurations (GoodWe ESA 261, GoodWe ET/ETR + BAT-C, Pylontech OPTIM US L260-OMNI, SAJ CHS2 + CB2, Sungrow PowerStack ST255CS-2H, and Huawei LUNA2000-215-2S10) alongside three European tender benchmarks (SolaX TRENE, Fox ESS G-MAX, and SolarEdge CSS-OD).

Every cabinet enters a commercial electrical distribution board through one of three electrical topologies: pure 400 V AC coupling for retrofit sites with existing PV strings, an all-in-one DC hybrid cabinet for new 30–100 kWp roofs, or a split outdoor DC hybrid architecture for 75–125 kW projects requiring wall-mounted UPS-grade transfer. All parameters below match published European datasheets and warranty schedules; undisclosed figures are marked **Not stated**.

*Figure 1: Three electrical coupling paths for European 100–261 kWh commercial outdoor storage systems. Source: [de-linker.com](https://de-linker.com/solution/commercial-storage/).*

______________________________________________________________________

## 1. Topology & Site Wiring Split

Select the electrical coupling architecture first so existing PV feed-in tariffs, rooftop string layouts, and backup transfer times align with site switchgear.

| Topology                         | Representative Cabinets                                                                                                | PV & Backup Scope                                                                                 | Hard Engineering Constraint                                                                      |
| -------------------------------- | ---------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------ |
| **AC-Coupled Outdoor Cabinet**   | GoodWe ESA 261, Pylontech L260-OMNI, Sungrow ST255CS-2H, Huawei 215-2S10, SolaX TRENE, Fox ESS G-MAX, SolarEdge CSS-OD | 0 MPPT inputs; connects to 400 V AC main board alongside existing string PV                       | Preserves legacy EEG tariffs; SolarEdge CSS-OD mandates existing AC-coupled SolarEdge PV on site |
| **All-in-One DC Hybrid Cabinet** | SAJ CHS2 (29.9K / 30K / 50K) + CB2-100.3                                                                               | 4 MPPT (up to 60 kWp) or 6 MPPT (up to 100 kWp / 200% PV); built-in 20 ms STS + 200 A genset port | Single cabinet usable capacity is 51.5–90.2 kWh; low-voltage VDE-AR-N 4105 only (no MV 4110)     |
| **Split Outdoor DC Hybrid**      | GoodWe ET 80–100 kW / ETR 80–125 kW + BAT-C (and Sungrow SH125CX + PowerKeeper)                                        | Direct HV DC solar + wall-mounted GW125K-STS-G10 (21 kg, \<10 ms / 4 ms typical, 210 A)           | **Never cross-pair ET (563.2 V / 597–751 V) and ETR (700–1,000 V)** battery voltage windows      |

*Field pitfall:* Confirm whether backup power uses an integrated transfer switch or an external microgrid switching cabinet before fixing pad space and cabling budgets. See [Commercial Solar Backup Retrofit Guide](https://de-linker.com/commercial-solar-backup-retrofit-europe/).

______________________________________________________________________

## 2. 50 kW Evening Shift (4-Hour Runtime) & Parallel Limits

Nameplate kWh figures do not equal delivered AC meter energy. The table below models a real 50 kW evening load using an 85% daily SOC window, 95% DC-to-AC conversion path, and a 2.7 kW continuous liquid-chiller auxiliary load (52.7 kW gross draw).

| Configuration           | Usable Basis | Net AC (85% × 95%) | 50 kW Gross / With 2.7 kW Aux | Max Parallel (On- / Off-Grid)                                   |
| ----------------------- | ------------ | ------------------ | ----------------------------- | --------------------------------------------------------------- |
| **GoodWe ESA 261**      | 261.25 kWh   | 211.0 kWh          | 4.22 h / **4.00 h**           | 20 via SEC3000C (8 master-slave) / 2 (250K STS) or 4 (500K STS) |
| **Sungrow ST255CS-2H**  | 257.00 kWh   | 207.5 kWh          | 4.15 h / 3.94 h               | 25 on-grid (6.42 MWh) / 20 off-grid                             |
| **Pylontech L260-OMNI** | 254.80 kWh   | 205.8 kWh          | 4.12 h / 3.90 h               | 6 on datasheet (1,560 kWh; up to 10 in Memodo 2026)             |
| **SolaX TRENE 261**     | 247.95 kWh   | 200.2 kWh          | 4.00 h / 3.80 h               | 16 on-grid (4.17 MWh) / 6 off-grid (external AC cabinet)        |
| **Huawei 215-2S10**     | 215.00 kWh   | 173.6 kWh          | 3.47 h / 3.29 h               | 50 on-grid (30 / 7.2 MWh in SOLSOL 2026)                        |
| **SAJ 50K + 1× CB2**    | 90.20 kWh    | 72.8 kWh           | 1.46 h / 1.38 h               | Up to +3 CB2 racks per unit; 2–10 CHS2 via eManager-C1 Pro      |
| **SAJ 50K + 2× CB2**    | 180.40 kWh   | 145.7 kWh          | 2.91 h / 2.76 h               | Reaches 270.6 kWh usable (4.37 h gross) with 3× CB2             |

*Figure 2: Modeled AC runtime under a 50 kW continuous shift with 2.7 kW auxiliary load. Source: [de-linker.com](https://de-linker.com/commercial-battery-storage-cabinet-100-261-kwh-europe/).*

*Field pitfall:* On-grid parallel limits frequently shrink in off-grid backup mode (GoodWe ESA drops from 20 on-grid to 2 or 4 off-grid; SolaX TRENE drops from 16 to 6). Verify off-grid parallel caps separately from grid-tied scaling.

______________________________________________________________________

## 3. Thermal Cooling, TA Lärm Night Setbacks & Coastal Limits

Every +10 dB increase in sound pressure level roughly triples the free-field distance needed to meet German TA Lärm nighttime immission limits (45 dB(A) mixed zone, 50 dB(A) commercial, 40 dB(A) residential).

| Noise Tier (at 1 m) | Representative Models                                            | Setback (Comm. / Mixed / Res.) | Rigging & Access                                                                          | Coastal ISO 12944 Rule                                                                             |
| ------------------- | ---------------------------------------------------------------- | ------------------------------ | ----------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------- |
| **≤65 dB(A)**       | Sungrow ST255CS-2H, Huawei LUNA2000-215-2S10                     | 5.6 m / **10 m** / 18 m        | 5-ton forklift or crane (≤2,800–2,900 kg); Huawei needs 1.0 m rear / 0.6 m side clearance | Sungrow includes C5 standard; Huawei caps C5 coastal warranty at 5 yr                              |
| **≤70 dB**          | GoodWe ESA 261, GoodWe BAT-LC/D, Fox ESS G-MAX, SolarEdge CSS-OD | 10 m / **18 m** / 32 m         | 2,360–2,580 kg (5-ton forklift / crane; ESA needs ≥2.5 m aisle)                           | GoodWe non-C5 \<2 km sea voids warranty (2–5 km = 2 yr; C5 \<500 m = 2 yr); SolarEdge ≥2 km inland |
| **75 dB**           | Pylontech OPTIM US L260-OMNI (EU Manual V1.0)                    | 18 m / **32 m** / 56 m         | 2,900 kg on narrowest 1.24 m² pad (950 × 1,300 mm); plinth ≥300 mm                        | Coastal C5 class Not stated in hosted datasheet                                                    |
| **dB Not stated**   | SAJ CHS2 + CB2 (HVAC, 0 glycol), SolaX TRENE (liquid + fan)      | Verify OEM acoustic report     | SAJ: 1,035–1,365 kg on **2-ton forklift**; SolaX: 2,810 kg                                | SAJ corrosion class Not stated                                                                     |

*Figure 3: Rigging weight classes paired against German TA Lärm nighttime setback distances.*

*Field pitfall:* Liquid-cooled cabinets using 50% ethylene glycol require 6–12 month coolant, valve, and filter inspections (Pylontech also mandates 6-month relay and aerosol checks), whereas HVAC cabinets (SAJ CHS2, GoodWe BAT-AC, SolarEdge CSS-OD) eliminate glycol loops but require quarterly checks and 6-month filter cleaning.

______________________________________________________________________

## 4. Round-Trip Efficiency & Cycle Life Boundaries

Datasheet efficiency figures measure incompatible points along the power conversion chain. Compare test conditions before feeding efficiency into financial spreadsheets.

| Cabinet                  | Printed Efficiency               | Measured Circuit Path                                          | Cycle Life & SOH Basis                                        |
| ------------------------ | -------------------------------- | -------------------------------------------------------------- | ------------------------------------------------------------- |
| **GoodWe ESA 261**       | 98.6% PCS / 92.0% system         | Full PCS + battery path (chiller aux not itemized)             | 6,000 cycles (20–35 °C, ≤90% DoD, 70% EOL)                    |
| **GoodWe BAT-C (Split)** | 94% (208.9-LC) / 93% (261.2-LCD) | DC battery-side RTE at 100% DoD, 0.5P, 25 ± 2 °C (no inverter) | ≥10,000 lab cycles; warranty caps at 636.19 / 844.42 MWh      |
| **Pylontech L260-OMNI**  | >95% RTE / 98% CEC               | >95% battery DC-side at 0.5C; 98% PCS CEC; 2.7 kW aux separate | >8,500 cycles on datasheet (98% DoD single string)            |
| **SAJ CHS2 + CB2**       | 98.0% max / 96.0% Bat→AC         | One-way conversion; full AC-AC RTE incl. HVAC Not stated       | 90.2 kWh usable (~90% DoD); cycle limit per regional warranty |
| **Sungrow ST255CS-2H**   | 98.5% PCS / 90% system RTE       | 98.5% PCS only; 90% published without test protocol            | 8,760 cycles to ≥65% SOH (100% DoD, warranty)                 |
| **Huawei 215-2S10**      | 91.3% max cycle efficiency       | AC-side cycle at 25 °C, 0.5 CP, 400 Vac (aux ≤5 kW separate)   | 7,300 cycles to 60% SOH (100% DoD, 0.5 CP, ≤2 cycles/day)     |
| **SolaX TRENE 261**      | 98% max efficiency               | PCS only (X3-TRENE-125K); AC-AC RTE Not stated                 | ≥8,000 cycles at **0.25C** to 70% EOL                         |
| **Fox ESS G-MAX 215**    | >89% RTE                         | System RTE (>89%); ambient and aux protocol Not stated         | ≥8,000 datasheet; warranty 70% or 1,304 MWh                   |
| **SolarEdge CSS-OD 197** | 97.5% max inverter               | PCS050 inverter only; AC-AC RTE incl. HVAC Not stated          | 7,000 cycles or 10 yr to 70% SOH                              |

*Field pitfall:* For bankable European peak-shaving and arbitrage models, apply **86% to 90% full AC-to-AC round-trip efficiency** including thermal auxiliaries and standby consumption.

______________________________________________________________________

## 5. Warranty Splits, Cloud Locks & German Grid Thresholds

Headline "10-year" warranty labels frequently exclude chillers, fans, fire suppression, gas sensors, or offline operation.

| Cabinet                  | Product & Sub-Component Term                                             | Performance Guarantee                                  | Cloud & Commissioning Clauses                                                     |
| ------------------------ | ------------------------------------------------------------------------ | ------------------------------------------------------ | --------------------------------------------------------------------------------- |
| **GoodWe ESA 261**       | Electronics 5 yr (ext. 10 yr); chiller, fire & lock 2 yr (5 yr on SEMS+) | 10 yr / 70% of 261.25 kWh or 6,000 cycles              | No post-install pack expansion; SEMS+ online required for 5 yr chiller cover      |
| **GoodWe BAT-C**         | BMS 5 yr, liquid cooling 3 yr, fire 2 yr, gas sensor 1 yr (ext. 10 yr)   | 10 yr / 70% or 636.19 / 844.42 MWh                     | GW261.2-BAT-LCD-G10 allows mixing new and aged battery packs                      |
| **Pylontech L260-OMNI**  | EU warranty split Not stated in hosted docs                              | Datasheet >8,500 cycles (lock EOL % & MWh in contract) | 50% ethylene glycol; mandatory 6-month relay & aerosol checks                     |
| **SAJ CHS2 + CB2**       | Datasheet 10 yr; Manual V0.2 table 5 / 10 yr                             | 51.5–90.2 kWh usable (confirm EU throughput cap)       | Factory pre-wired; quarterly HVAC check & 6-month filter cleaning                 |
| **Sungrow ST255CS-2H**   | 5 yr base (paid ext. 10–15 yr); fans 2 yr (no extension)                 | ≥65% SOH / 8,760 cycles (expires with product term)    | Mandatory iSolarCloud & maintenance; EU includes OEM commissioning (SOLSOL 2026)  |
| **Huawei 215-2S10**      | Europe 2 yr Basic + 8 yr Advanced (SACU/SmartLogger 1+1 yr)              | 60% SOH / 7,300 cycles (-30 to +40 °C)                 | **Offline >6 months voids +8 yr Advanced** unless buyer pays 10-yr Huawei PM      |
| **SolaX TRENE 261**      | 10 yr frame (SOLSOL 2026; verify chiller split)                          | 10 yr @ 95% DoD to 70% SOH (0.25C)                     | Mandatory paid SolaX factory commissioning (SOLSOL 2026)                          |
| **Fox ESS G-MAX 215**    | 5 yr PCS, liquid cooling & fire; 3 yr spare parts                        | 10 yr / 70% or 1,304 MWh (≤2 cycles/day)               | Register Fox Cloud within 3–6 months; permanent online & remote firmware required |
| **SolarEdge CSS-OD 197** | 10 yr unified system & performance warranty                              | 10 yr / 7,000 cycles to 70% SOH                        | Mandatory AC-coupled SolarEdge PV; mandatory paid commissioning (SOLSOL 2026)     |

### German Grid Connection Thresholds Quick Check

| Threshold              | Trigger Metric                           | Compliance Consequence                                                     | Reference Cabinet Alignment                                                |
| ---------------------- | ---------------------------------------- | -------------------------------------------------------------------------- | -------------------------------------------------------------------------- |
| **29.999 kW / 43.3 A** | Cumulative AC power & continuous current | Stays below 30 kVA external zNAS and 44 A Wandlermessung                   | SAJ CHS2-29.9K-T4-X (TÜV A3 50661614 0001 locked at 29,999 VA / 43.3 A)    |
| **125 kW (\<135 kW)**  | Cumulative plant active power            | Remains inside LV VDE-AR-N 4105 ceiling before 135 kW VDE-AR-N 4110 Type B | GoodWe ESA 261 holds LV (A3 50677141 0001) and MV (250008RECO10-CER) certs |
| **Unlisted VDE Certs** | Pylontech L260-OMNI, Fox ESS G-MAX       | VDE-AR-N 4105 / 4110 Not listed in datasheet                               | Obtain written VNB approval and active ZEREZ-ID before ordering            |

*Field pitfall:* See our companion guide [EU Grid Standards (DE/AT/CH/DK)](https://linker-technology-gmbh.github.io/eu-ci-bess-grid-reference/eu-grid-standards/index.md) for cross-border OVE R 25 (Austria), VSE NA/EEA-NE7 (Switzerland), and Energinet GPD Positivliste (Denmark) rules.

______________________________________________________________________

## 6. 2026 European Price Bands & Site Decision Matrix

Market hardware and turnkey ranges below reflect sun.store May 2026 and Photovoltaikforum European commercial project benchmarks.

| Procurement Scope                          | 2026 European Band                        | Primary Cost Drivers                                                                        |
| ------------------------------------------ | ----------------------------------------- | ------------------------------------------------------------------------------------------- |
| **Open-architecture 261 kWh hardware**     | Around €200/kWh                           | Integrated 125 kW / 261 kWh liquid cabinet (hardware only, before civil works & switchgear) |
| **Closed vendor-locked C&I hardware**      | Above €230/kWh                            | Proprietary ecosystem cabinets, mandatory OEM commissioning, and extended warranty packages |
| **Modular 100 kWh hybrid cabinets**        | Higher hardware €/kWh, lower Year-1 CAPEX | Starts at 51.5–90.2 kWh on a 2-ton forklift; saves separate PV inverter & external STS      |
| **Complete turnkey installed C&I project** | €450–600/kWh                              | Concrete foundation, AC switchgear, CTs/EMS, grid studies, VNB filings, and commissioning   |

### Seven-Constraint Site Selector

| Primary Site Constraint                             | Recommended Shortlist               | Key Technical Reason                                                           |
| --------------------------------------------------- | ----------------------------------- | ------------------------------------------------------------------------------ |
| Lowest 261 kWh hardware €/kWh + DE VDE 4105 & 4110  | **GoodWe ESA 261**                  | Dual LV/MV certs, 4.00–4.22 h at 50 kW, scales to 20 units via SEC3000C        |
| Stay under 30 kVA zNAS & 44 A Wandlermessung        | **SAJ CHS2-29.9K-T4-X**             | Certified 29,999 VA / 43.3 A, 4 MPPT, built-in 20 ms STS, 2-ton forklift       |
| New 50–100 kWp roof + 20 ms backup + genset port    | **SAJ CHS2-50K + CB2-100.3**        | 6 MPPT (200% PV), zero external STS, expands up to +3 CB2 racks                |
| New 80–125 kW roof + \<10 ms (4 ms) UPS backup      | **GoodWe ET/ETR + BAT-LC(D)**       | Wall-mounted 21 kg GW125K-STS-G10; ETR + 261.2-BAT-LCD mixes new/aged packs    |
| Ultra-narrow 1.24 m² pad in non-VDE EN 50549 market | **Pylontech L260-OMNI**             | Narrowest 950 × 1,300 mm footprint, IP55, transparent 2.7 kW aux (check 75 dB) |
| Strict ≤65 dB night noise or harsh C5 coastal air   | **Sungrow ST255CS-2H / Huawei 215** | Both ≤65 dB(A) at 1 m; Sungrow C5 standard, Huawei full output to 50 °C        |
| Existing SolarEdge PV + unified 10-yr warranty      | **SolarEdge CSS-OD 197**            | Single 10-yr warranty + VDE 4105 & 4110 (98.5 kW cap, SolarEdge PV tie-in)     |

______________________________________________________________________

## 7. Brand-by-Brand Field Profiles (Direct TOC Jump)

Use the sidebar navigation to jump straight to any of the six core systems or three European benchmarks.

### GoodWe ESA 261 (GW125/261-ESA-LCN-G10)

| Parameter                | Verified Datasheet / Warranty Value                                                                                                                                                                   |
| ------------------------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **Topology & Rating**    | AC-coupled (0 MPPT) · 125 kW (137.5 kVA max) · 261.25 / 261.25 kWh (314 Ah)                                                                                                                           |
| **Cooling, Noise & IP**  | Pack liquid + PCS fan · ≤70 dB (18 m mixed zone) · IP54 · 1,050 × 1,400 × 2,250 mm · 2,580 kg                                                                                                         |
| **Grid Certs & Scaling** | VDE-AR-N 4105 (A3 50677141 0001), VDE 4110/4120/4130 (250008RECO10-CER), EN 50549-1/-10 · 20 on-grid (SEC3000C) / 2 (250K STS) or 4 (500K STS) off-grid                                               |
| **Verified Limitations** | IP54 enclosure; zero post-install pack expansion; chiller/fire/lock warranty is 2 yr without SEMS+ (5 yr with SEMS+); non-C5 \<2 km from sea voids warranty; requires external STS cabinet for backup |

Product page: [GoodWe GW125/261-ESA-LCN-G10](https://de-linker.com/product/goodwe-esa-gw125-261-esa-lcn-g10/).

### GoodWe ET / ETR 80–125 kW + BAT-C

| Parameter                   | Verified Datasheet / Warranty Value                                                                                                                                                                                                                |
| --------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **Topology & Rating**       | Split outdoor DC hybrid · ET 80–100 kW / ETR 80–125 kW · BAT-AC 110 / BAT-LC 202.7 / BAT-LCD 250.9 kWh usable                                                                                                                                      |
| **Cooling, Noise & Weight** | HVAC (BAT-AC \<1,400 kg) or liquid (BAT-LC/D ≤2,440 kg, 1,050 × 1,565 × 2,025 mm) · ≤70 dB (ETR \<60 dB)                                                                                                                                           |
| **Grid Certs & Backup**     | ET 75–100K: VDE 4105 + 4110 · ETR: VDE 4105, EN 50549 · Wall-mounted GW125K-STS-G10 (21 kg, IP54, \<10 ms / 4 ms typical, 125 kW / 137.5 kVA / 210 A)                                                                                              |
| **Verified Limitations**    | ET (563.2 V / 597–751 V) and ETR (700–1,000 V) must never be cross-paired; sub-component base terms split into BMS 5 yr, liquid cooling 3 yr, fire 2 yr, gas sensor 1 yr (extendable to 10 yr); GW261.2-BAT-LCD supports mixing new and aged packs |

Compatibility matrix: [C&I Inverter-Battery Compatibility](https://linker-technology-gmbh.github.io/eu-ci-bess-grid-reference/inverter-battery-compatibility/index.md).

### Pylontech OPTIM US L260-OMNI

| Parameter                | Verified Datasheet / Warranty Value                                                                                                                                                                                                      |
| ------------------------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **Topology & Rating**    | AC-coupled (0 MPPT) · 125 kW (110% overload) · 260 kWh nom. (~254.8 kWh @ 98% DoD)                                                                                                                                                       |
| **Cooling, Noise & IP**  | Full liquid (50% glycol/water; 2.56 kW cooling, 2.7 kW cont. / 3.85 kW peak aux) · **75 dB** (32 m mixed zone) · IP55 · 950 × 1,300 × 2,480 mm (1.24 m²) · 2,900 kg (plinth ≥300 mm)                                                     |
| **Grid Certs & Scaling** | EN 50549-1/-2, VDE 2510-50, IEC 62619 · 6 parallel on datasheet (1,560 kWh; up to 10 in Memodo 2026)                                                                                                                                     |
| **Verified Limitations** | Loudest cabinet in test at 75 dB; VDE-AR-N 4105 / 4110 Not listed (requires written VNB + ZEREZ-ID check in Germany); EU warranty schedule Not stated in hosted docs; mandatory 6-month relay and aerosol checks; 2.9-ton rigging weight |

Product page: [Pylontech OPTIM US L260-OMNI](https://de-linker.com/product/pylontech-optim-us-l260-omni/).

### SAJ CHS2 (29.9K–50K) + CB2

| Parameter                | Verified Datasheet / Warranty Value                                                                                                                                                                                                                                           |
| ------------------------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **Topology & Rating**    | All-in-one DC hybrid · 29.999 / 30 / 50 kW · 4 MPPT (60 kWp) or 6 MPPT (100 kWp / 200% PV) · 57.3–100.3 nom. / 51.5–90.2 kWh usable (50K backup 55 kVA / 5 s 75 kVA)                                                                                                          |
| **Cooling, Noise & IP**  | HVAC air conditioner (zero glycol loop) · dB Not stated · IP55 · 988 × 1,065 × 1,980 mm · **1,035–1,365 kg (2-ton forklift)**                                                                                                                                                 |
| **Grid Certs & Scaling** | VDE-AR-N 4105 (29.9K TÜV A3 50661614 0001 locked 29,999 VA / 43.3 A), EN 50549-1, G98/G99 · Built-in 20 ms STS + 200 A genset port · +3 CB2 racks per unit; 2–10 CHS2 via eManager-C1 Pro                                                                                     |
| **Verified Limitations** | Single cabinet delivers only 90.2 kWh usable (requires 2–3× CB2 for multi-hour 50 kW loads); low-voltage only (no VDE-AR-N 4110 MV cert); datasheet prints 10 yr vs Manual V0.2 5/10 yr table; quarterly HVAC & 6-month filter checks; acoustic dB & coastal class Not stated |

Product page: [SAJ CHS2-50K-T6-X](https://de-linker.com/product/saj-chs2-50k-t6-x/).

### Sungrow PowerStack ST255CS-2H

| Parameter                    | Verified Datasheet / Warranty Value                                                                                                                                                                         |
| ---------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **Topology & Rating**        | AC-coupled (0 MPPT) · 125 kW (400 V, 3P4L) · 257 kWh nom. (314 Ah, 0–100% DoD) · (Split SH125CX + PowerKeeper ST050-250CF also exists)                                                                      |
| **Cooling, Noise & Coating** | Full liquid (cell ΔT ≤2.5 °C) · **≤65 dB** (10 m mixed zone) · **Standard C5 coastal** · IP Not stated · 1,150 × 1,610 × 2,450 mm · ≤2,900 kg                                                               |
| **Grid Certs & Scaling**     | IEC 62619, IEC 63056, IEC 62933, UN 38.3, UL 9540A (VDE not listed in Table 1) · **25 on-grid (6.42 MWh) / 20 off-grid** · standard auto on/off-grid switching & 100% unbalanced load                       |
| **Verified Limitations**     | 5 yr base warranty (paid ext. 10–15 yr); fans capped at 2 yr non-extendable; performance guarantee (≥65% SOH / 8,760 cycles) expires with product term; mandatory iSolarCloud & maintenance; 2.9-ton weight |

### Huawei LUNA2000-215-2S10

| Parameter                       | Verified Datasheet / Warranty Value                                                                                                                                                                                                                |
| ------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **Topology & Rating**           | AC-coupled (0 MPPT) · 108 kW (PCS2000-108K-MB1) · 215.0 kWh (0–100% DoD; 241 kWh SKU exists)                                                                                                                                                       |
| **Cooling, Noise & Clearances** | Hybrid liquid + natural air (full output up to 50 °C; aux ≤5 kW, standby ≤150 W) · **≤65 dB(A)** (10 m mixed zone) · IP Not stated · 1,150 × 1,800 × 2,100 mm · ≤2,800 kg · rear firewall 1.0 m / side 0.6 m                                       |
| **Grid Certs & Scaling**        | EN 50549, VDE-AR-E 2510-2/50, IEC 62619, IEC 62933-5-1/2 · 50 on-grid (SOLSOL 2026 lists 30 / 7.2 MWh) · off-grid requires external UPS + SACU + MGC5000                                                                                           |
| **Verified Limitations**        | Higher closed-ecosystem hardware cost (>€230/kWh band); 215 kWh delivers only 3.29 h with aux at 50 kW; 60% EOL SOH; Europe 2 yr Basic + 8 yr Advanced voids if offline >6 months without paid 10-yr Huawei PM; C5 coastal warranty capped at 5 yr |

### SolaX TRENE P125B261L-E (Peer Benchmark)

| Parameter                | Verified Datasheet / Warranty Value                                                                                                                                                                              |
| ------------------------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **Rating & Energy**      | AC-coupled · 125 kW (137.5 kVA max) · 261 kWh nom. (247.95 kWh usable @ 95% DoD, SOLSOL) · 4.00 h gross / 3.80 h with aux at 50 kW                                                                               |
| **Cooling & Grid Certs** | Pack liquid + PCS fan · dB Not stated · 1,350 × 1,350 × 2,355 mm · 2,810 kg · VDE-AR-N 4105, EN 50549, VDE 2510-50, IEC 62619                                                                                    |
| **Verified Limitations** | Mandatory paid SolaX factory commissioning (SOLSOL 2026); ≥8,000 cycle rating tested at half-speed 0.25C; 98% printed efficiency is PCS only; parallel drops from 16 on-grid to 6 off-grid (external AC cabinet) |

### Fox ESS G-MAX GM215kWh-100kW-2hF (Peer Benchmark)

| Parameter                | Verified Datasheet / Warranty Value                                                                                                                                                                                                        |
| ------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| **Rating & Energy**      | AC-coupled · 100 kW (110 kW peak) · 215 kWh (280 Ah, 0–100% DoD) · >89% system RTE (protocol Not stated)                                                                                                                                   |
| **Cooling & Grid Certs** | Liquid cooling (V1.6) · \<70 dB · 1,040 × 1,500 × 2,200 mm · \<2,500 kg · EN 50549-1/-2/-10, G99, TOR Type A                                                                                                                               |
| **Verified Limitations** | VDE-AR-N 4105 / 4110 Not listed; PCS/liquid cooling/fire limited to 5 yr; 10 yr 70% or 1,304 MWh throughput cap; off-grid supports discharge-only black start; mandatory Fox Cloud permanent online connection and remote firmware updates |

### SolarEdge CSS-OD 197 kWh (Peer Benchmark)

| Parameter                | Verified Datasheet / Warranty Value                                                                                                                                                                       |
| ------------------------ | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **Rating & Energy**      | AC-coupled · 50 or 98.5 kW (2× PCS050 capped at 0.5C) · 197.12 / 187.15 kWh usable (102.4 kWh SKU exists)                                                                                                 |
| **Cooling & Grid Certs** | Built-in HVAC air (separate 220 V single-phase feed; cold derating -30 to -10 °C) · \<70 dBA · 1,300 × 1,200 × 2,360 mm · 2,360 kg (+68 kg/PCS) · VDE-AR-N 4105, VDE-AR-N 4110, EN 50549-1/-10, IEC 62619 |
| **Verified Limitations** | Mandatory existing AC-coupled SolarEdge PV on site; outdoor install ≥2 km inland; mandatory paid commissioning (SOLSOL 2026); external CBI-STS capped at ≤2 units; 97.5% printed figure is inverter only  |

______________________________________________________________________

## 8. Pre-Quote Engineering Checklist & 1-on-1 B2B Contact

Attach these six site inputs to every European commercial storage quotation request to prevent five-figure commissioning surprises:

1. **12 months of 15-minute RLM load data (Lastgang CSV):** Target peak-shaving kW cap, longest continuous peak duration in hours, and recharge window.
1. **Coupling path and existing PV inverters:** Confirm existing 400 V AC string inverters vs. new rooftop strings wired to a DC hybrid cabinet or split build.
1. **Exact grid certificates and ZEREZ-ID:** Specify VDE-AR-N 4105, VDE-AR-N 4110, or EN 50549-1/-2, and verify whether site total ΣSAmax crosses 30 kVA, 44 A, or 135 kW.
1. **Acoustic distance, crane access, and coastal class:** Measure TA Lärm distance to the nearest commercial, mixed, or residential boundary, confirm 2-ton forklift vs. crane access, and state ISO 12944 C3–C5 exposure.
1. **Backup transfer scope and EMS interface:** Define grid-tied only vs. built-in 20 ms STS, wall-mounted \<10 ms STS, or external microgrid switching, plus Modbus TCP / § 14a EnWG and nA/5A split-core CT ratings.
1. **Written warranty split and commissioning fee:** Require the regional warranty PDF listing PCS, chiller, fire, cloud-uptime, and mandatory OEM commissioning charges in writing.

### Request a 1-on-1 B2B Engineering Quotation (30 kW – 5 MWh)

Linker Technology GmbH supports European solar installers, EPC contractors, and commercial project developers with verified GoodWe, SAJ, and Pylontech commercial storage systems (compatibility verification against GoodWe EMEA V029.1, matched nA/5A CTs, SEC3000C or eManager-C1 Pro, STS switchgear, and VDE-AR-N 4105 / 4110 unit certificates, returned as a written EUR net Quotation / Angebot):

- **Full 8-Brand Benchmark Article:** [de-linker.com/commercial-battery-storage-cabinet-100-261-kwh-europe/](https://de-linker.com/commercial-battery-storage-cabinet-100-261-kwh-europe/)
- **Commercial Storage Integration Hub:** [de-linker.com/solution/commercial-storage/](https://de-linker.com/solution/commercial-storage/)
- **Written Project Quotation Form:** [de-linker.com/contact/?intent=offer](https://de-linker.com/contact/?intent=offer)
- **Direct Engineering Email:** [chester@de-linker.com](mailto:chester@de-linker.com) ([Chester John](https://de-linker.com/about/chester-john/))
- **WhatsApp Business:** [+86 133 1289 2178](https://wa.me/8613312892178)

______________________________________________________________________

## 9. Primary Reference Basis

All quantitative figures on this page are compiled from the 18 primary manufacturer datasheets, regional warranty schedules, and statutory standards cited in the [de-linker.com 2026 comparison](https://de-linker.com/commercial-battery-storage-cabinet-100-261-kwh-europe/), including GoodWe EMEA ESA 261 (V1.1 / Warranty Rev 1.4) & BAT-C (V2.2), SAJ CHS2 + CB2, Pylontech OPTIM US L260-OMNI (EU Manual V1.0), Sungrow ST255CS-2H (V1 EUR / Warranty V2026-04-23), Huawei LUNA2000-215-2S10 (EU Warranty V2.0), SolaX TRENE (V1.3), Fox ESS G-MAX (V1.6 / Warranty V4.0), SolarEdge CSS-OD 197, sun.store Battery Index (May 2026), VDE-AR-N 4105 / 4110, TA Lärm Section 6.1, and FGW ZEREZ.
