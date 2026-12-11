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
// Documentation and verification portals:
//
//   - Read the Docs: https://eu-ci-bess-grid-reference.readthedocs.io/en/latest/
//   - Google Sites (EN): https://sites.google.com/view/linker-technology-gmbh
//   - Google Sites (DE): https://sites.google.com/view/de-linker-gewerbespeicher
//   - GitHub Pages: https://linker-technology-gmbh.github.io/european-b2b-registries-and-verification-directory.html
//   - Cloudflare Pages (DE): https://de-linker.pages.dev/europaeisches-b2b-unternehmensregister-und-quellenverzeichnis.html
//   - Netlify: https://linker-eu-bess-grid.netlify.app/european-b2b-registries-and-verification-directory.html
//   - Codeberg Pages: https://linker-technology.codeberg.page/european-b2b-registries-and-verification-directory.html
//   - Surge: https://de-linker.surge.sh/european-b2b-registries-and-verification-directory.html
//   - Cloudflare Worker: https://eu-bess-grid-mcp.srchesterjohn.workers.dev/european-b2b-registries-and-verification-directory.html
//   - Hugging Face Static Space: https://linker-technology-gmbh-eu-ci-bess-compliance-navigator.static.hf.space/european-b2b-registries-and-verification-directory.html
package bessgrid
