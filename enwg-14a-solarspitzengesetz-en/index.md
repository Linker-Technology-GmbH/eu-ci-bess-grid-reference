# EnWG § 14a Controllable Loads & Solarspitzengesetz: German Storage Engineering Guide (2026)

**Scope:** Germany LV / MV Grid Connection (EnWG § 14a, BK6-22-300, BK8-22/010-A, EEG § 9 & §§ 51/51a, StromNEV § 17) | **Checked:** December 2026 | **Authoritative Hub:** [de-linker.com/eu-grid-compliance/enwg-14a-solarspitzengesetz/](https://de-linker.com/eu-grid-compliance/enwg-14a-solarspitzengesetz/) | **Printable Engineering PDF (Suite 7):** [Download 2026 EN Guide](https://de-linker.com/downloads/engineering-toolkit/linker-eu-enwg-14a-solarspitzengesetz-guide-2026-en.pdf)

Control Scope: Grid Import (§ 14a EnWG) vs. Solar Export (§ 9 EEG)

External grid control in Germany separates into two independent paths. **EnWG § 14a** (`BK6-22-300`, mandatory for qualifying new low-voltage connections from 1 January 2024) limits active power drawn from the public grid during local grid congestion while leaving rooftop PV self-consumption and direct DC battery charging unrestricted. **EEG § 9** (*Solarspitzengesetz*, BGBl. 2025 I Nr. 51, effective 25 February 2025) limits active PV feed-in into the public grid at 60% until smart metering (`iMSys`) and a tested `FNN Steuerbox` are operational. Maintained by [Linker Technology GmbH](https://de-linker.com/) (Barleben, Germany; B2B scope: 30 kW to 5 MWh).

Hardware Capability Trigger (> 4.2 kW) & 40 mA CT Wiring Red Line

Under `BK6-22-300 Section 2.4.4`, any storage inverter or hybrid system technically capable of drawing more than **4.2 kW** from the public grid falls under § 14a EnWG even when set to "Zero Grid Charge" in mobile apps, because software parameters remain reversible. Separately, verify meter current transformer (CT) ratios during commissioning: GoodWe standardized its split-core retrofit kit ([GoodWe GMK330](https://de-linker.com/product/goodwe-gmk330/)) to `120 A : 40 mA` clamps after June 2026. Never connect `40 mA` secondary clamps to a [GoodWe GM330](https://de-linker.com/product/goodwe-gm330/) built for `5 A` industrial CTs.

Single-Phase Unbalance Block: GoodWe EHA-G20 Excluded in Germany

Do not specify the single-phase GoodWe EHA-G20 (`3 to 10 kW`) for German grid connections. Its grid-charging draw (`4.5 to 13.5 kW`) triggers § 14a even on 3 kW units, models rated 5 kVA and above exceed Germany's **4.6 kVA** (`20 A`) single-phase unbalance cap (`VDE-AR-N 4105`), and the series holds no active ZEREZ entry. Use three-phase [GoodWe ETA-G20](https://de-linker.com/product/goodwe-esa-gw29-999k-eta-g20-29-999-kw-three-phase-power-module/) or [GoodWe compatibility matrix](https://de-linker.com/inverter-battery-compatibility/goodwe/) alternatives instead.

______________________________________________________________________

## 1. Statutory Background: § 14a EnWG & Solarspitzengesetz (§ 9 / § 51 EEG)

Two separate German frameworks govern how storage inverters charge from the grid and how solar-plus-storage plants export midday power.

### Controllable Consumption Devices (§ 14a EnWG / BK6-22-300)

- **Technical threshold derivation (`Ziffer 4.2.3`):** BNetzA raised the threshold from the initial 3.7 kW draft to **> 4.2 kW** to accommodate three-phase charging minimums (`3 x 6 A ≈ 4.1 kW`). Parallel small units of the same category (such as two battery inverters behind one grid point) are summed against 4.2 kW.
- **Commercial battery floor (`Ziffer 4.5.2`):** BNetzA rejected industry requests (referencing commercial storage up to **370 kW**) to apply the **0.4 (40%)** proportional minimum-power formula reserved for large heat pumps. Throttling grid import slows charging speed without damaging battery cells, so commercial batteries retain only the **4.2 kW** base floor (or EMS simultaneity scaling).
- **Exemptions & legacy grandfathering (`Ziffer 2.4.1 / 10.6`):** Industrial process-critical assets (*gewerbliche betriebsnotwendige Zwecke*) may qualify for DSO-recognized exclusion. Pre-2024 *Bestandsschutz* runs through **31 December 2028**, and voluntary early migration into the 2024 rules is legally irreversible.

### Solarspitzengesetz (§ 9 & §§ 51/51a EEG 2025)

- **Temporary 60% export cap (`§ 9 Abs. 2 EEG`):** Qualifying new PV installations from **2 kWp** upward (commissioned from 25 February 2025, below 100 kW scope) are capped at **60%** active export at the grid connection point until the metering operator (`MSB`) installs `iMSys + Steuerbox` and completes the remote-control test.
- **573 negative-price hours & yield protection:** SMARD recorded **573 hours** of negative wholesale spot prices across **110 days** in Germany in 2025 (a 25% rise over 2024). Under `§§ 51 and 51a EEG`, fixed EEG remuneration pauses during negative 15-minute intervals once `iMSys` is active (starting the next calendar year), with deferred compensation appended after the 20-year term. HTW Berlin and BSW-Solar modeling shows pure feed-in systems without storage lose up to **8% to 9%** annually under the 60% cap; pairing **150% to 200% PV DC oversizing** with high-voltage LFP storage absorbs midday peaks directly before the AC limiter.
- **Legacy PV battery retrofit exemption (`§ 100 Abs. 3b EEG` / `MiSpeL`):** Adding storage alone to an existing PV plant without adding solar modules preserves existing EEG feed-in tariffs and avoids the 60% rule (`Clearingstelle FAQ 222/185`). Multi-use direct-marketed storage above 100 kWp can apply `MiSpeL` (`Az. 618-25-02`, active from **1 October 2026**, requiring prior VNB/MSB consent until 30 September 2027).

*Companion regulatory hubs:* [EU Grid Compliance Overview](https://de-linker.com/eu-grid-compliance/) · [ZEREZ-ID & NELEV § 4 Hub](https://de-linker.com/eu-grid-compliance/zerez-id-nelev/) · [VDE-AR-N 4105 vs. 4110 Thresholds](https://de-linker.com/eu-grid-compliance/vde-ar-n-4105-vs-4110/) · [DE / AT / CH / DK Boundaries](https://de-linker.com/eu-grid-compliance/de-at-ch-dk-boundaries/).

______________________________________________________________________

## 2. Tariff & Grid-Fee Reduction Models (Modul 1–3 vs. Commercial RLM)

Following the four-tier model layout, select the grid-fee structure according to metering architecture, local DSO tariff spread, and annual consumption (`100,000 kWh/yr` boundary under `§ 17 StromNEV`).

| Tariff / Legal Regime                                 | Metering Prerequisite                                                 | Financial Mechanism (Verified Examples)                                                                                                                                                                                                                                   | Project Fit & Constraints                                                                                                                                                                                      |
| ----------------------------------------------------- | --------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **Modul 1** (Flat Annual Credit · Default)            | Shared main meter; `iMSys + Steuerbox` control readiness              | Formula: `50 EUR + 30 EUR + (3,750 kWh x DSO Arbeitspreis x 0.2)`, floored at `0 EUR` (e.g. **-91.23 EUR/yr** at EWE NETZ 2026; typical **110 to 190 EUR/yr**; check supplier pass-through and `§ 30 MsbG` 100 EUR/yr cap)                                                | Default route for sites with [residential storage](https://de-linker.com/solution/residential-storage/) + EV wallbox and no spare meter bay                                                                    |
| **Modul 2** (60% Energy Rate Cut)                     | Dedicated separate metering point (*Separater Zählpunkt*)             | **60%** cut on local DSO *Arbeitspreis* with zero extra DSO base fee on that circuit (e.g. EWE NETZ 2026: `3.20 -> 1.28 ct/kWh`, saving ~`72 EUR/yr` at 3,750 kWh)                                                                                                        | High-consumption heat pumps or dedicated grid-charge feeders offsetting ~`100 EUR/yr` second-contract cost; excludes Modul 3                                                                                   |
| **Modul 3** (Time-Variable Grid Fees · from Apr 2025) | Combines strictly with Modul 1; active `iMSys + Steuerbox` mandatory  | DSO sets `>= 3` windows (`HT` peak / `ST` standard / `NT` low), cutting `NT` fee to **10% to 40%** (FfE mean across 866 DSOs: `NT 2.6 / ST 8.7 / HT 12.5 ct/kWh`; EWE 2026: `5.62 / 3.20 / 0.32 ct/kWh`; 14/169 DSOs billing-ready in spring 2026)                        | Summer: keep morning battery SOC low for 60% midday PV; Winter: grid arbitrage needs spread above **12% to 18%** AC-AC RTE + wear (`>= 7 to 9 ct/kWh`)                                                         |
| **C&I RLM & § 118(6) EnWG** (`> 100,000 kWh/yr`)      | 15-min four-quadrant RLM meter; `> 44 A` CT cabinet (`VDE-AR-N 4100`) | Peak shaving cuts `2,500 h/yr` demand step (ÜNB 2026: `11.39 -> 53.06 EUR/kW*yr`; EWE 20 kV: `11.49 -> 67.24`; Bayernwerk: `99.17`); RLM accesses Modul 1 (+20% BKZ relief `> 30 kW`), never Modul 2/3; `§ 118(6)` covers standalone grid-only storage (FID `2026-12-31`) | [Commercial storage (30 kW – 5 MWh)](https://de-linker.com/solution/commercial-storage/) factories and logistics hubs managing 15-min peaks (`§ 9b StromStG`: `2.05` vs `0.05 ct/kWh` manufacturing tax delta) |

Regulatory Planning Context (As of December 2026) & Tax Boundary

**BNetzA AgNes 2029 Consultation Draft:** Current consultation proposals (`as of December 2026`, not yet enacted law) discuss grid feed-in charges above **30 kW** and annual capacity charges (`4 to 7 EUR/kW/yr`) on grid-only storage from 2029, making sub-30 kW sizing (`29.999 kVA`) and behind-the-meter self-consumption relevant planning thresholds alongside Germany's 2025 `574 GW` grid-connection queue. **VAT Boundary (`§ 12 Abs. 3 UStG`):** The German 0% VAT rule depends strictly on the system operator and qualifying building type; commercial B2B equipment for resale requires separate standard VAT assessment.

______________________________________________________________________

## 3. Two-Zone Control Topology: iMSys, FNN Steuerbox & Local RS485 EMS

Following the German meter-cabinet split detailed in [Solar Smart Meter, EMS Gateway, and Cloud Monitoring](https://de-linker.com/gateway-meter-cloud-monitoring-data-layer/), utility telemetry sits inside the sealed `MSB` metering zone while sub-second battery dispatch and 60% export capping run locally on customer `DIN`-rail hardware.

```
+-----------------------------------------------------------------------------+
|  ZONE 1: SEALED UTILITY / MSB METERING BAY (15-min WAN / Encrypted CLS)     |
|                                                                             |
|  [Bidirectional mME] <--(LMN optical/wired)-- [BSI SMGW (iMSys)] <--(WAN)-- |
|                                                       |                     |
|                                                   (HAN-CLS)                 |
|                                                       v                     |
|  [APZ Bay (300 mm, VDE-AR-N 4100)] ------> [FNN Steuerbox]                  |
|     |-- Path A: 4x Potential-Free Relays (FNN-2bit: S1/W4=§14a, S2/W3=§9)   |
|     '-- Path B: Local IP EEBUS LPC / LPP (VDE-AR-E 2829-6)                  |
+-----------------------------------------------------------------------------+
                                  |
             (Hardwired DI / EEBUS Limit into Customer EMS)
                                  v
+-----------------------------------------------------------------------------+
|  ZONE 2: CUSTOMER DISTRIBUTION & INVERTER BUS (50 ms - 1 s Closed Loop)     |
|                                                                             |
|  [Local EMS Master: EzManager3000 / SEC3000C / SAJ eManager(-C1 Pro)]       |
|     |-- RS485 Modbus RTU (Single Master, 120 Ohm ends, <= 1,000 m)          |
|     |     '--> [DIN Solar Meter: DTSU666 (80A) / GMK330 (40mA) / GM330 (5A)]|
|     |-- CAN / RS485 Daisy Chain --> [Hybrid Inverter / PCS + HV LFP Battery]|
|     |-- SG Ready DO / Wallbox   --> [HCA G2 EV Charger / Heat Pump]         |
|     '-- LAN Modbus TCP (Port 502) -> [Local SCADA / BMS (5-min Cloud Dongle)]|
+-----------------------------------------------------------------------------+
```

### External Limit Control Interface (`evcc` / `FNN-2bit` & `OpenEMS` Mapping)

Modeled after European open-source EMS architectures (`evcc` external limit and `OpenEMS` asymmetric peak-shaving / TOU APIs), installers connect the `FNN Steuerbox` to the local EMS using one of three input definitions:

```
# Conceptual EMS External Limit Interface (FNN Relay vs. FNN-2bit vs. EEBUS)
hems_external_control:
  type_relay_fnn_2bit:
    inputs_section_14a: "S1 & W4 -> 00: unrestricted | 01: dim to min floor | 11: emergency block"
    inputs_section_9_eeg: "S2 & W3 -> 100% / 60% / 30% / 0% export step + 300s post-outage hold"
  type_eebus_lpc:
    protocol: "VDE-AR-E 2829-6 over local Ethernet"
    advantage: "Watt-granular consumption & export limits without exhausting 4 physical relays"
  local_closed_loop:
    bus: "Private RS485 Modbus RTU (50 ms to 1 s cycle; continues if WAN/Wi-Fi drops)"
    scada_telemetry: "Separate Ethernet Modbus TCP port 502 (never splice second RS485 master)"
```

### Certified EMS Gateways & DIN-Rail Meter Interfaces

| Device                                                                                                  | Ownership & Rating                                    | Interface & Security Cert                                                                                                                                              | Critical Wiring & Engineering Rule                                                                                                                                                                                                                                                    |
| ------------------------------------------------------------------------------------------------------- | ----------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **[GoodWe EzManager3000](https://de-linker.com/product/goodwe-ezmanager3000-hems-gateway/)**            | Residential / light C&I EMS (`<= 7 W`, `IP20`)        | `4x DI` (`RCR`), `2x DO` (`SG Ready`), `Modbus TCP 502`, [EN 18031 PDF (document on reference page)](https://de-linker.com/product/goodwe-ezmanager3000-hems-gateway/) | Coordinates 1 hybrid + 1 PV + 2 wallboxes ([GoodWe HCA G2](https://de-linker.com/product/goodwe-hca-gw22k-hca-22-kw-three-phase-ev-charger/), [RED PDF (document on reference page)](https://de-linker.com/product/goodwe-hca-gw22k-hca-22-kw-three-phase-ev-charger/)) via wired LAN |
| **[GoodWe SEC3000C](https://de-linker.com/product/goodwe-sec3000c-smart-energy-controller/)**           | C&I plant controller (`IP66 / C5L`, built-in `GM330`) | Up to `60` `RS485` / `10` `LAN` inverters, [EN 303 645 PDF (document on reference page)](https://de-linker.com/product/goodwe-sec3000c-smart-energy-controller/)       | Mixed storage + string fleets require `SEC3000C` hardware/FW `v03` or `v04+` (`IoT List V18`)                                                                                                                                                                                         |
| **[SAJ eManager-C1 Pro](https://de-linker.com/product/saj-emanager-c1-pro/)**                           | C&I EMS enclosure (`IP65`, `4G / LAN / RS485`)        | Multi-unit `2 to 10` `CHS2` parallel control, [EU DoC PDF (document on reference page)](https://de-linker.com/product/saj-emanager-c1-pro/)                            | Coordinates peak shaving, 60% export cap, and zero-export response locally                                                                                                                                                                                                            |
| **[SAJ eManager](https://de-linker.com/product/saj-emanager-emanager-5-0-residential-energy-manager/)** | Compact DIN-rail EMS + meter (`108 mm`)               | `63 A` direct (`50 ms`), `> 63 A` external CT, `6` BESS / `9` PV                                                                                                       | Dual meter + EMS module for space-limited German cabinets                                                                                                                                                                                                                             |
| **[Chint DTSU666](https://de-linker.com/product/chint-dtsu666/)**                                       | Direct-wire 3P4W meter (`0.25 to 5(80) A`)            | `Class B / 1.0` (`MID B+D`), `4` DIN modules, `RS485`                                                                                                                  | Standard for `SAJ HS3` (included) and `HS2` (`<= 80 A` direct tails)                                                                                                                                                                                                                  |
| **[GoodWe GMK330](https://de-linker.com/product/goodwe-gmk330/)**                                       | Split-core retrofit meter (`120 A : 40 mA`)           | `3x` CTs included, `Class 0.5`, `1,000 m` `RS485`                                                                                                                      | Never plug `40 mA` clamps into `GM330`; use `<= 120 A` retrofits                                                                                                                                                                                                                      |
| **[GoodWe GM330](https://de-linker.com/product/goodwe-gm330/)**                                         | Commercial CT meter (`nA : 5 A`, `200 to 5,000 A`)    | `Class 0.5`, `100 to 472 Vac L-N`, `RS485`                                                                                                                             | Keep `5 A` CT leads `<= 3 to 5 m` (`20 m` over `1.5 mm2` adds `~11.9 VA` saturation error); extend `RS485` instead                                                                                                                                                                    |

______________________________________________________________________

## 4. Active Hardware Mapping, Sub-30 kVA Sweet Spot & Filing Checklist

Under `VDE-AR-N 4100` (`<= 44 A` continuous direct metering) and `VDE-AR-N 4105` (`<= 30 kVA` internal NA-Schutz), three-phase units pinned at **29.999 kVA (`43.3 to 43.5 A`)** eliminate external `zNAS` and semi-indirect CT cabinets (*Wandlermessung*) while supporting `150% to 200%` PV DC oversizing.

### Canonical Hardware & Series Mapping (PR #1311 `self=True` Verified Links)

| Series / Hardware Line                        | § 14a Grid-Charge & Thresholds                                       | Solarspitzengesetz (60% & Neg. Prices)                                                                                                                                                                                                                                      | Control, Metering & Canonical Lead Link                                                                                                                                                                                  |
| --------------------------------------------- | -------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| **GoodWe ETA-G20** (`5 to 30 kW`)             | `5.0 to 30.0 kW` (all > 4.2 kW); `29.999K` holds `43.5 A`            | Up to `200%` PV DC oversizing into `Lynx D G2`; [4105 VDE PDF (document on reference page)](https://de-linker.com/product/goodwe-esa-gw29-999k-eta-g20-29-999-kw-three-phase-power-module/)                                                                                 | [GW29.999K-ETA-G20](https://de-linker.com/product/goodwe-esa-gw29-999k-eta-g20-29-999-kw-three-phase-power-module/) + `EzManager3000` + `GMK330`                                                                         |
| **SAJ HS2 (`5–10K`) & HS3 (`5–12K`)**         | `30 A DC / ~10 to 20 kVA AC` (HS3 + 11 kW EV = dual load)            | DC-coupled midday capture; ZEREZ 4105 active (`W-PX` vs `G-PX` suffix lock)                                                                                                                                                                                                 | [SAJ HS2-10K-T2-X](https://de-linker.com/product/saj-hs2-10k-t2-x/) · [SAJ HS3-8K-T2-W/G-PX](https://de-linker.com/product/saj-hs3-8k-t2-w-p/) · [SAJ Matrix](https://de-linker.com/inverter-battery-compatibility/saj/) |
| **SAJ H2-T3** (`10 to 30K-DE`)                | `50 A DC / ~19.5 to 39 kVA AC`; `30K-DE` holds `29.999 kVA / 43.4 A` | `150 to 200%` PV oversizing across 3 MPPTs; ZEREZ 4105 active                                                                                                                                                                                                               | [SAJ H2-25K-T3](https://de-linker.com/product/saj-h2-25k-t3/) + `eManager-C1 Pro` + factory meter/3x CT                                                                                                                  |
| **GoodWe ET-10 / ET-G10 / ETR-G10 & ESA 261** | `50 to 125 kW / 137.5 kVA`; commercial `§ 4.5.2` (no 0.4 floor)      | `200%` PV DC input (`ET/ETR`) + `261.25 kWh` LFP buffer; [ESA 4110 PDF (document on reference page)](https://de-linker.com/product/goodwe-esa-gw125-261-esa-lcn-g10/) · [ET-G10 4110 PDF (document on reference page)](https://de-linker.com/product/goodwe-gw100k-et-g10/) | [GW100K-ET-G10](https://de-linker.com/product/goodwe-gw100k-et-g10/) · [GW125/261-ESA-LCN-G10](https://de-linker.com/product/goodwe-esa-gw125-261-esa-lcn-g10/) + `SEC3000C` + `GM330`                                   |
| **SAJ CHS2** (`29.9K / 30K / 50K`)            | `29.9K-T4-X` locked `29.999 kVA / 43.3 A`; `50K` LV/MV               | `200%` PV input (6 MPPT on 50K) + `57 to 100.3 kWh` `CB2` racks; [4105 VDE PDF (document on reference page)](https://de-linker.com/product/saj-chs2-50k-t6-x/)                                                                                                              | [SAJ CHS2-50K-T6-X](https://de-linker.com/product/saj-chs2-50k-t6-x/) + `SAJ eManager-C1 Pro`                                                                                                                            |

### Four-Step Filing & Pre-Commissioning Checklist

1. **Identify all > 4.2 kW controllable loads:** Log every grid-charging battery inverter, wallbox (`HCA G2 7/11/22 kW`), and heat pump at the metering point (`Ziffer 2.4.4`).
1. **Select grid-fee module:** Default to **Modul 1**, add **Modul 3** only where `iMSys + Steuerbox` and profitable winter spreads exist, or isolate high-draw feeders under **Modul 2**.
1. **Absorb 60% midday peaks on DC side:** Pair `150% to 200%` PV oversizing with HV LFP storage (`ETA-G20`, `H2-T3`, `CHS2`, `ET/ETR-G10`), reserving morning battery SOC in summer.
1. **Verify closed-loop Steuerbox & RS485 wiring:** Confirm single-master `RS485` (`120 Ohm` termination), matching `CT` secondary ratings (`40 mA` vs `5 A`), and verify that § 14a dimming limits only grid import while on-site PV continues serving local loads.

*Related technical workflows:* [Commercial Peak Shaving & Scalability](https://de-linker.com/ci-storage-peak-shaving-backup-scalability/) · [Commercial Solar Backup Retrofit](https://de-linker.com/commercial-solar-backup-retrofit-europe/) · [Residential Backup & Self-Consumption](https://de-linker.com/residential-storage-backup-self-consumption/) · [Pylontech Compatibility Notes](https://de-linker.com/inverter-battery-compatibility/pylontech/) · [Compare Products](https://de-linker.com/compare-products/).

______________________________________________________________________

## 5. Project Questions (FAQ)

### 1. If I configure a hybrid inverter for 'Zero Grid Charge' in the app, is it exempt from EnWG § 14a?

No. BNetzA determination `BK6-22-300` (Section `2.4.4`) explicitly rules that software settings do not exempt storage inverters whose hardware can draw more than 4.2 kW from the grid, because software parameters can be altered later.

### 2. Does a § 14a DSO dimming event stop a site from using its own rooftop solar or battery energy?

No. § 14a dimming strictly caps active power imported from the public grid (to the 4.2 kW minimum floor or EMS-coordinated simultaneous limit). Rooftop PV self-consumption and direct DC battery charging remain unrestricted.

### 3. Does commercial storage above 100 kW receive the 0.4 proportional minimum-power floor under § 14a?

No. In `BK6-22-300` Section `4.5.2`, BNetzA explicitly rejected proportional 0.4 scaling for commercial battery storage (referencing 370 kW storage examples), noting that throttling grid import delays charging without damaging battery function.

### 4. How can PV oversizing change the use of midday generation under the 60% rule?

A compatible DC-coupled battery absorbs surplus directly on the DC bus within its charge limits and available SOC, reducing AC export clipping at the 60% limit and during negative spot-price intervals under their respective statutory rules.

### 5. Does the German zero VAT rate apply automatically to equipment for B2B resale?

No. `§ 12 Abs. 3 UStG` sets conditions for qualifying PV installations, components, and storage, including the system operator and building type. Commercial equipment intended for resale requires separate standard VAT assessment.

______________________________________________________________________

## 6. Authoritative Statutory Sources & 1-on-1 Project Quote Desk (30 kW – 5 MWh)

- **German Statutory & Regulatory Texts:** [EnWG § 14a](https://www.gesetze-im-internet.de/enwg_2005/__14a.html) · [EnWG § 118](https://www.gesetze-im-internet.de/enwg_2005/__118.html) · [EEG § 9](https://www.gesetze-im-internet.de/eeg_2014/__9.html) · [EEG § 51](https://www.gesetze-im-internet.de/eeg_2014/__51.html) · [StromNEV § 17](https://www.gesetze-im-internet.de/stromnev/__17.html) · [UStG § 12](https://www.gesetze-im-internet.de/ustg_1980/__12.html) · [BNetzA BK6-22-300](https://www.bundesnetzagentur.de/DE/Beschlusskammern/1_GZ/BK6-GZ/2022/BK6-22-300/BK6-22-300_Beschluss.html) · [SMARD Market Data](https://www.smard.de/home)
- **Linker Authoritative Hubs & Toolkit Downloads:** [§ 14a & Solarspitzengesetz Hub](https://de-linker.com/eu-grid-compliance/enwg-14a-solarspitzengesetz/) · [All Engineering Toolkits & PDFs](https://de-linker.com/faq-download/) · [Inverter-Battery Compatibility](https://de-linker.com/inverter-battery-compatibility/) · [For EPC Contractors](https://de-linker.com/for-epc/) · [Suite 7 Engineering PDF (EN)](https://de-linker.com/downloads/engineering-toolkit/linker-eu-enwg-14a-solarspitzengesetz-guide-2026-en.pdf)
- **Direct B2B Engineering & Written Project Quotations (`30 kW – 5 MWh`):** [Request Written Quote](https://de-linker.com/contact/) · [chester@de-linker.com](mailto:chester@de-linker.com) · WhatsApp Business [+86 133 1289 2178](https://wa.me/8613312892178)

*Disclaimer: Engineering reference compiled from official German statutes, BNetzA rulings, ZEREZ records, and hosted OEM documentation as of December 2026. Final grid-connection approval and § 14a / § 9 EEG tariff filings remain exclusively with the local distribution system operator (DSO / VNB), accredited certifier, and qualified electrical contractor.*
