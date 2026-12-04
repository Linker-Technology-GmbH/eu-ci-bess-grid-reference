# Commercial C&I Inverter & HV Battery Compatibility Reference (`30 kW – 5 MWh`)

This technical manual summarizes publicly released two-way commercial & industrial inverter-battery pairings, all-in-one C&I storage cabinets, and mandatory meter, CT, parallel controller, and backup transfer-switch (`STS`) dependencies documented in hosted OEM manuals and compatibility statements.

> **Live Authoritative Documentation on `de-linker.com`:**
> - [Inverter & HV Battery Compatibility Matrix (EN)](https://de-linker.com/inverter-battery-compatibility/) · [Kompatibilitätsmatrix (DE)](https://de-linker.com/de/wechselrichter-speicher-kompatibilitaet/)
> - [Commercial & Industrial Storage (`30 kW – 5 MWh`)](https://de-linker.com/solution/commercial-storage/) · [Hosted OEM Datasheets & Certificates](https://de-linker.com/faq-download/)

---

## 1. Released GoodWe C&I Inverter & HV Battery Pairings

The table below reflects released commercial inverter-battery combinations documented in `GoodWe` EMEA compatibility matrices and signed compatibility statements (hosted PDFs verified in `de-linker.com/wp-json/linker/v1/engineering-feed`).

| Inverter Model(s) | Nominal AC Power | Released HV Battery Model(s) | Key OEM Release Conditions & Boundaries | Primary Hosted OEM Citation |
| :--- | :--- | :--- | :--- | :--- |
| **`GW50K-ET-10`** | `50 kW` | `LX C101-10` (`11` modules, `101.38 kWh` usable)<br>`LX C138-10` (`15` modules, `138.24 kWh` usable)<br>`LX C156-10` (`17` modules, `156.67 kWh` usable) | • Requires `Lynx C` **BMS version `25600` or later** (serial date `2024-06-01+`).<br>• Single `LX C101-10` (`422.4 V` nominal, `42.24 kW` @ `100 A`) **cannot reach full `50 kW`** inverter output.<br>• Single `LX C138-10` (`57.60 kW`) or `LX C156-10` (`65.28 kW`) supports full `50 kW`.<br>• Up to `3` identical `Lynx C` cabinets can parallel on one `ET 40–50 kW` battery input. | [GoodWe Compatibility Overview (p. 6)](https://de-linker.com/wp-content/uploads/2026/09/GW_Battery-Compatibility-Overview_EMEA-EN_20260910.pdf) · [Lynx C Manual (p. 23)](https://de-linker.com/wp-content/uploads/2026/09/GW_Lynx-C_101-156kWh_User-Manual-EN_V1.3.pdf) |
| **`GW50K-ET-10`** | `50 kW` | `GW61.4-BAT-AC-G10` (`60 kWh` usable / `61.4 kWh` nom.)<br>`GW112.6-BAT-AC-G10` (`110 kWh` usable / `112.6 kWh` nom.) | • Requires inverter firmware **`ARM 10` or later**.<br>• Battery DC power = `working voltage × min(battery current, 100 A)`. | [GoodWe Compatibility Overview (p. 6)](https://de-linker.com/wp-content/uploads/2026/09/GW_Battery-Compatibility-Overview_EMEA-EN_20260910.pdf) |
| **`GW80K-ET-G10`**<br>**`GW99.99K-ET-G10`**<br>**`GW100K-ET-G10`** | `80 kW` / `99.99 kW` / `100 kW` | `GW61.4-BAT-AC-G10`<br>`GW112.6-BAT-AC-G10`<br>`GW208.9-BAT-LC-G10` (`202.7 kWh` usable / `208.9 kWh` nom.) | • Listed in `ET (80–100 kW)` compatibility matrix and signed `2025-04-07` statement.<br>• **Important derating boundary:** `GW61.4-BAT-AC-G10` (`275.52–346.56 V`, `307.2 V` nom.) paired with `ET 80–100 kW` (`300–800 V` range, `300 V` start-up) **cannot reach full inverter power**. | [GoodWe Compatibility Overview (p. 6)](https://de-linker.com/wp-content/uploads/2026/09/GW_Battery-Compatibility-Overview_EMEA-EN_20260910.pdf) · [Signed Compatibility Statement](https://de-linker.com/wp-content/uploads/2026/09/BAT100KWHInverterCompatibilitystatement.pdf) |
| **`GW80K-ETR-G10`**<br>**`GW99.99K-ETR-G10`**<br>**`GW100K-ETR-G10`**<br>**`GW110K-ETR-G10`**<br>**`GW124.99K-ETR-G10`**<br>**`GW125K-ETR-G10`** | `80 kW` – `125 kW` | `GW261.2-BAT-LCD-G10` (`250.9 kWh` usable / `261.2 kWh` nom.) | • Listed in `ETR 80–125 kW` column of Compatibility Overview (`p. 6`) and ETR datasheet (`p. 2`).<br>• `GW125K-ETR-G10` requires PV-string open-circuit input voltage **above `813 V`** when `GW261.2-BAT-LCD-G10` is connected (`datasheet p. 3, fn. 4`).<br>• *Warranty verification note:* `GW_ETR-50-125kW_User-Manual-DE` (`pp. 24–27`) also lists `GW208.9-BAT-LCD-G10` for `GW125K-ETR-G10`, whereas `GW_Battery-Compatibility-Overview` (`p. 6`) omits `GW208.9-BAT-LCD-G10`; verify written OEM warranty sign-off before specifying that pair. | [GoodWe Compatibility Overview (p. 6)](https://de-linker.com/wp-content/uploads/2026/09/GW_Battery-Compatibility-Overview_EMEA-EN_20260910.pdf) · [ETR Datasheet](https://de-linker.com/wp-content/uploads/2026/09/GW_ETR_Datasheet_EMEA-EN_V1.1.pdf) · [ETR User Manual (DE)](https://de-linker.com/wp-content/uploads/2026/09/GW_ETR-50-125kW_User-Manual-DE.pdf) |

---

## 2. All-in-One Commercial BESS Systems (`30 kW – 5 MWh` Integration)

| Brand & Model | Device Class | Nominal AC Power | Energy Rating (Usable / Nominal) | Hosted OEM Reference |
| :--- | :--- | :--- | :--- | :--- |
| **`SAJ CHS2-29.9K-T4-X`** | All-in-One Hybrid BESS | `29.999 kW` | Modular `CB2` battery racks (`57.3 – 100.3 kWh` nominal per tower; `51.5 – 90.2 kWh` usable) | [SAJ CHS2 30–50K Datasheet (DE)](https://de-linker.com/wp-content/uploads/2026/10/SAJ_CHS2_30-50K_Datasheet_DE.pdf) |
| **`SAJ CHS2-30K-T4-X`** | All-in-One Hybrid BESS | `30 kW` | Modular `CB2` battery racks (`57.3 – 100.3 kWh` nominal per tower) | [SAJ CHS2 30–50K Datasheet (DE)](https://de-linker.com/wp-content/uploads/2026/10/SAJ_CHS2_30-50K_Datasheet_DE.pdf) |
| **`SAJ CHS2-50K-T6-X`** | All-in-One Hybrid BESS | `50 kW` | Modular `CB2` battery racks (`57.3 – 100.3 kWh` nominal per tower) | [SAJ CHS2 30–50K Datasheet (DE)](https://de-linker.com/wp-content/uploads/2026/10/SAJ_CHS2_30-50K_Datasheet_DE.pdf) |
| **`GoodWe GW125/261-ESA-LCN-G10`** | All-in-One Liquid-Cooled Cabinet | `125 kW` | `261.25 kWh` / `261.25 kWh` | [GoodWe ESA 261 kWh DoC](https://de-linker.com/wp-content/uploads/2026/10/GW_ESA-261kWh_EU-Declaration-of-Conformity.pdf) |
| **`Pylontech L260-OMNI`** (`OPTIM US`) | All-in-One Liquid-Cooled Cabinet | `125 kW` | `unknown` usable / `260 kWh` nominal *(per hosted feed; check Germany `ZEREZ` status per project)* | [Pylontech L260-OMNI Datasheet](https://de-linker.com/wp-content/uploads/2026/10/pylontech-l260-omni-125kw-260kwh-datasheet-270d7e015db5.pdf) |

---

## 3. Mandatory Smart Meters, CTs, Parallel Controllers (`SEC3000C`), and Backup Transfer (`STS`)

- **Single-Unit Smart Metering (`GW50K-ET-10` & `GW80K–100K-ET-G10`)**:
  - `GW50K-ET-10` ships with a `GoodWe` smart meter (`GM330` or `GM3000`); `GW80K–100K-ET-G10` ships with `GM330`.
  - When deploying `GM330`, external **`nA/5A` current transformers (`200 A` to `5000 A` primary)** are sourced separately ([ET 40–50 kW Manual, pp. 11, 31](https://de-linker.com/wp-content/uploads/2026/11/GW_ET40-50kW_User-Manual-EN.pdf); [ET 50–100 kW Manual, pp. 12, 19](https://de-linker.com/wp-content/uploads/2026/09/GW_ET-50-100kW_User-Manual-EN_V1.3.pdf)).
  - Commercial metering catalog also includes `GoodWe GMK330` and `Chint DTSU666` ([Chint DTSU666 Catalog](https://de-linker.com/wp-content/uploads/2026/07/chint_dtsu666_catalog_en.pdf)).
- **Parallel System Coordination (`SEC3000C`)**:
  - Up to `10` `GW40K/50K-ET-10` units can parallel via one **`SEC3000C`** (`ARM >= 11.475`, `DSP >= 4.400`, `WiFi/LAN Kit-20`), and **cannot** parallel with `ET 100 kW` or `ESA 261 kWh` units ([IoT Compatibility List V18, p. 9](https://de-linker.com/wp-content/uploads/2026/10/GW_Compatibility-list-of-GoodWe-inverters-and-IoT-products-EN_V18.pdf)).
  - `ET 80–100 kW` parallel / LAN setups require `SEC3000C` main program **`V7.5.32+`** and `WiFi/LAN Kit-20` **`V2.5.49+`**.
  - `ETR 50–125 kW` parallel systems require **`SEC3000C` main program `V7.8.19+`** ([ETR 50–125 kW Manual, pp. 26–27](https://de-linker.com/wp-content/uploads/2026/09/GW_ETR-50-125kW_User-Manual-DE.pdf)).
- **Backup Transfer Switch (`STS`)**:
  - Single-inverter backup on `GW50K-ET-10` requires a separately supplied **`GoodWe STS200-80-10`** (`software >= 4.400`; transfer `< 10 ms` below `50 kW` load; `50 kVA` nominal backup apparent power; [ET 25–50 kW Solutions Manual, pp. 3, 31, 112](https://de-linker.com/wp-content/uploads/2026/11/GW_Commercial-Smart-Inverter-Solutions_User-Manual-ET25-50kW-EN.pdf)). Commercial portfolio also includes `GW125K-STS-G10` for `125 kW` systems.

---

## 4. Machine-Readable Verification & B2B Support

Use the public read-only MCP tool `check_inverter_battery_pairing` or REST endpoint `/v1/compatibility` in [`Linker-Technology-GmbH/eu-bess-grid-mcp`](https://github.com/Linker-Technology-GmbH/eu-bess-grid-mcp) for automated BOM screening, or contact `chester@de-linker.com` ([de-linker.com/contact/](https://de-linker.com/contact/)) for a 1-on-1 B2B commercial project quotation.
