# Upute i uvjeti razvoja

1. Instalirati Go i otvoriti korijen projekta.
2. Pokrenuti `go test ./...`.
3. Otvoriti website/index.html. Unijeti projekt i nositelja prava, odabrati namjeravane dozvole i izvesti JSON.
4. Pokrenuti `go run ./cmd/codereign validate PUTANJA.json`.
5. Za pregled koristiti inspect, a za SHA-256 digest.
6. Licenca softverskih alata je predloženi MIT; licence CRL su nacrti, a ne gotovi ugovorni uvjeti.
7. Ne primjenjivati CRL na postojeće projekte bez provjere autorstva, prethodnih dozvola i ovisnosti.
8. Prije v1.0.0 provjeriti naziv, žigove, domene, pravne odredbe, sigurnost, dokumentaciju i platforme.
9. Nakon izrade GitHub repozitorija, uvesti početni paket te sve daljnje nadogradnje voditi jednim pull requestom, bez automatskog mergea.

## Granice
JSON i validator ne brane pristup izvornom kodu, ne utvrđuju kršenje prava i nisu zamjena za licencni tekst. Sve buduće javne statistike moraju biti stvarne. Nema obveznog vanjskog AI servisa.
