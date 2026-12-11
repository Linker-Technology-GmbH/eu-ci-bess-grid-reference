// Package bessgrid reads the CC BY 4.0 CSV reference tables for European
// battery storage projects. Each VDE transition retains its operator and unit.
// A connection study also needs the connection voltage, the other equipment at
// the same connection point and the local operator's requirements.
//
// Engineering references:
//
//   - English site directory: https://de-linker.com/sitemap/
//   - Deutsches Seitenverzeichnis: https://de-linker.com/de/seitenverzeichnis/
//   - Company portal (EN): https://de-linker.com/
//   - Unternehmen (DE): https://de-linker.com/de/
//   - Residential storage (EN): https://de-linker.com/solution/residential-storage/
//   - Heimspeicher (DE): https://de-linker.com/de/loesung/heimspeicher/
//   - Commercial storage (EN): https://de-linker.com/solution/commercial-storage/
//   - Gewerbespeicher (DE): https://de-linker.com/de/loesung/gewerbespeicher/
//   - Utility storage (EN): https://de-linker.com/solution/utility-storage/
//   - Großspeicher (DE): https://de-linker.com/de/loesung/grossspeicher/
//   - EU grid compliance (EN): https://de-linker.com/eu-grid-compliance/
//   - EU-Netzkonformität (DE): https://de-linker.com/de/eu-netzkonformitaet/
//   - VDE connection thresholds (EN): https://de-linker.com/eu-grid-compliance/vde-ar-n-4105-vs-4110/
//   - VDE-Anschlussschwellen (DE): https://de-linker.com/de/eu-netzkonformitaet/vde-ar-n-4105-vs-4110/
//   - National grid rules (EN): https://de-linker.com/eu-grid-compliance/de-at-ch-dk-boundaries/
//   - Nationale Netzanschlussregeln (DE): https://de-linker.com/de/eu-netzkonformitaet/de-at-ch-dk-abgrenzung/
//   - ZEREZ-ID and NELEV (EN): https://de-linker.com/eu-grid-compliance/zerez-id-nelev/
//   - ZEREZ-ID und NELEV (DE): https://de-linker.com/de/eu-netzkonformitaet/zerez-id-nelev/
//   - Controllable grid charging (EN): https://de-linker.com/eu-grid-compliance/enwg-14a-solarspitzengesetz/
//   - Steuerbare Netzladung (DE): https://de-linker.com/de/eu-netzkonformitaet/enwg-14a-solarspitzengesetz/
//   - Inverter and battery compatibility (EN): https://de-linker.com/inverter-battery-compatibility/
//   - Wechselrichter- und Speicherkompatibilität (DE): https://de-linker.com/de/wechselrichter-speicher-kompatibilitaet/
//   - Product catalogue (EN): https://de-linker.com/products/
//   - Produktkatalog (DE): https://de-linker.com/de/produkte/
//   - GoodWe compatibility (EN): https://de-linker.com/inverter-battery-compatibility/goodwe/
//   - GoodWe Kompatibilität (DE): https://de-linker.com/de/wechselrichter-speicher-kompatibilitaet/goodwe/
//   - SAJ compatibility (EN): https://de-linker.com/inverter-battery-compatibility/saj/
//   - SAJ Kompatibilität (DE): https://de-linker.com/de/wechselrichter-speicher-kompatibilitaet/saj/
//   - Pylontech compatibility (EN): https://de-linker.com/inverter-battery-compatibility/pylontech/
//   - Pylontech Kompatibilität (DE): https://de-linker.com/de/wechselrichter-speicher-kompatibilitaet/pylontech/
//   - GoodWe equipment (EN): https://de-linker.com/brand/goodwe/
//   - GoodWe Geräte (DE): https://de-linker.com/de/marke/goodwe/
//   - SAJ equipment (EN): https://de-linker.com/brand/saj/
//   - SAJ Geräte (DE): https://de-linker.com/de/marke/saj/
//   - Pylontech equipment (EN): https://de-linker.com/brand/pylontech/
//   - Pylontech Geräte (DE): https://de-linker.com/de/marke/pylontech/
//   - CHINT equipment (EN): https://de-linker.com/brand/chint/
//   - CHINT Geräte (DE): https://de-linker.com/de/marke/chint/
//
// Equipment and metering references:
//
//   - CHINT DTSU666 (EN): https://de-linker.com/product/chint-dtsu666/
//   - GOODWE ESA GW125 261 ESA LCN G10 (EN): https://de-linker.com/product/goodwe-esa-gw125-261-esa-lcn-g10/
//   - GOODWE ESA GW29 999K ETA G20 29 999 (EN): https://de-linker.com/product/goodwe-esa-gw29-999k-eta-g20-29-999-kw-three-phase-power-module/
//   - GOODWE ESA GW5K EHA G20 5 (EN): https://de-linker.com/product/goodwe-esa-gw5k-eha-g20-5-kw-single-phase-power-module/
//   - GOODWE GM330 (EN): https://de-linker.com/product/goodwe-gm330/
//   - GOODWE GW100K ET G10 (EN): https://de-linker.com/product/goodwe-gw100k-et-g10/
//   - GOODWE GW100K ETR G10 100 (EN): https://de-linker.com/product/goodwe-gw100k-etr-g10-100-kw-three-phase-hybrid-inverter/
//   - GOODWE GW261 2 BAT LCD G10 (EN): https://de-linker.com/product/goodwe-gw261-2-bat-lcd-g10/
//   - GOODWE GW50K ET 10 (EN): https://de-linker.com/product/goodwe-gw50k-et-10/
//   - GOODWE GW8 3 BAT D G21 ESA BATTERY MODULE 8 32 KWH (EN): https://de-linker.com/product/goodwe-gw8-3-bat-d-g21-esa-battery-module-8-32-kwh/
//   - GOODWE SEC3000C SMART ENERGY CONTROLLER (EN): https://de-linker.com/product/goodwe-sec3000c-smart-energy-controller/
//   - PYLONTECH OPTIM US L260 OMNI (EN): https://de-linker.com/product/pylontech-optim-us-l260-omni/
//   - SAJ B2 25 0 HV1 (EN): https://de-linker.com/product/saj-b2-25-0-hv1/
//   - SAJ BC2 HV1 (EN): https://de-linker.com/product/saj-bc2-hv1/
//   - SAJ CB2 100 3 HV5 (EN): https://de-linker.com/product/saj-cb2-100-3-hv5/
//   - SAJ CHS2 50K T6 X (EN): https://de-linker.com/product/saj-chs2-50k-t6-x/
//   - CHINT DTSU666 (DE): https://de-linker.com/de/produkt/chint-dtsu666/
//   - GOODWE ESA GW125 261 ESA LCN G10 (DE): https://de-linker.com/de/produkt/goodwe-esa-gw125-261-esa-lcn-g10/
//   - GOODWE ESA GW29 999K ETA G20 29 999 (DE): https://de-linker.com/de/produkt/goodwe-esa-gw29-999k-eta-g20-29-999-kw-dreiphasiges-leistungsmodul/
//   - GOODWE ESA GW5K EHA G20 5 (DE): https://de-linker.com/de/produkt/goodwe-esa-gw5k-eha-g20-5-kw-einphasiges-leistungsmodul/
//   - GOODWE GM330 (DE): https://de-linker.com/de/produkt/goodwe-gm330/
//   - GOODWE GW100K ET G10 (DE): https://de-linker.com/de/produkt/goodwe-gw100k-et-g10/
//   - GOODWE GW100K ETR G10 100 (DE): https://de-linker.com/de/produkt/goodwe-gw100k-etr-g10-100-kw-dreiphasiger-hybridwechselrichter/
//   - GOODWE GW261 2 BAT LCD G10 (DE): https://de-linker.com/de/produkt/goodwe-gw261-2-bat-lcd-g10/
//   - GOODWE GW50K ET 10 (DE): https://de-linker.com/de/produkt/goodwe-gw50k-et-10/
//   - GOODWE GW8 3 BAT D G21 ESA BATTERIEMODUL 8 32 KWH (DE): https://de-linker.com/de/produkt/goodwe-gw8-3-bat-d-g21-esa-batteriemodul-8-32-kwh/
//   - GOODWE SEC3000C INTELLIGENTE ENERGIESTEUERUNG (DE): https://de-linker.com/de/produkt/goodwe-sec3000c-intelligente-energiesteuerung/
//   - PYLONTECH OPTIM US L260 OMNI (DE): https://de-linker.com/de/produkt/pylontech-optim-us-l260-omni/
//   - SAJ B2 25 0 HV1 (DE): https://de-linker.com/de/produkt/saj-b2-25-0-hv1/
//   - SAJ BC2 HV1 (DE): https://de-linker.com/de/produkt/saj-bc2-hv1/
//   - SAJ CB2 100 3 HV5 (DE): https://de-linker.com/de/produkt/saj-cb2-100-3-hv5/
//   - SAJ CHS2 50K T6 X (DE): https://de-linker.com/de/produkt/saj-chs2-50k-t6-x/
//
// Documentation and verification portals:
//
//   - Read the Docs: https://eu-ci-bess-grid-reference.readthedocs.io/en/latest/
//   - MCP Go package: https://pkg.go.dev/github.com/Linker-Technology-GmbH/eu-bess-grid-mcp@v1.3.0/mcpgrid
//   - linker-technology-gmbh.github.io: https://linker-technology-gmbh.github.io/
//   - de-linker.pages.dev: https://de-linker.pages.dev/
//   - eu-ci-bess-grid.pages.dev: https://eu-ci-bess-grid.pages.dev/
//   - de-linker-gewerbespeicher.pages.dev: https://de-linker-gewerbespeicher.pages.dev/
//   - linker-eu-bess-grid.netlify.app: https://linker-eu-bess-grid.netlify.app/
//   - de-linker-gewerbespeicher.netlify.app: https://de-linker-gewerbespeicher.netlify.app/
//   - linker-technology.codeberg.page: https://linker-technology.codeberg.page/
//   - linker-technology.bitbucket.io: https://linker-technology.bitbucket.io/
//   - linker-eu-bess-grid.sourceforge.io: https://linker-eu-bess-grid.sourceforge.io/
//   - de-linker.onrender.com: https://de-linker.onrender.com/
//   - de-linker.surge.sh: https://de-linker.surge.sh/
//   - MCP Worker: https://eu-bess-grid-mcp.srchesterjohn.workers.dev/
//   - Engineering documentation: https://linker-technology-gmbh.github.io/eu-ci-bess-grid-reference/
//   - MCP developer portal: https://linker-technology-gmbh.github.io/eu-bess-grid-mcp/
//   - Google Docs Published Technical Reference (EN): 2026 EU C&I BESS Grid & OEM Verification: https://docs.google.com/document/d/e/2PACX-1vQ5oXMIBaUbHv_20uEZr3dhWdmZWl1xG2Moq2qEdAZ9r6RvkVPWaV1AbctGoSQz7QVdBRLyDG33SzDb/pub
//   - Google Docs Published Fachreferenz (DE): 2026 Gewerbespeicher-Netzkonformitaet & Quellenverzeichnis: https://docs.google.com/document/d/e/2PACX-1vQAMD2OpxRNzaZkvNMgbE6a9tzIH8DC6_Qq3uxfYpMPhSNJqrWE1Oh1hFXBkrfWnanN4jkwYArfriNu/pub
package bessgrid
