<p align="center"><img src="branding/readme/mitcrl-hero.svg" alt="MITCRL — tvoj kod, tvoja prava, tvoja pravila" width="100%"></p>

# MITCRL — MIT + Creator Rights License

**Slobodno razvijaj. Odredi kako se tvoj rad koristi.**

MITCRL je neovisni prijedlog licence za redovni razvoj, uz precizne uvjete uporabe sadržaja u umjetnoj inteligenciji. CODEREIGN je tehnička platforma i repozitorij.

> Nacrt za savjetovanje 4 nije pravno važeća licenca. Postojeći operativni MIT grant za alate nije zamijenjen. Brendigo LTD je naziv koji je odabrao vlasnik projekta; pravni status treba potvrditi.

## 🛡️ Zabrana i konfiguracija AI aktivnosti

- **NoAI:** zabranjuje svih sedam strojno čitljivih AI svrha, uključujući asistenciju i inferenciju.
- **Configurable:** odabir dopuštenja, zabrane ili uvjeta pristanka za pojedinačnu svrhu.
- **Potpisani pristanak:** provjera Ed25519 potpisa, manifesta, subjekta, svrhe i vremena; ne poništava zabranu.
- **Prava:** SHA-256 provjera točnih bajtova rada i politike.
- **Web:** lokalni generator na engleskom i hrvatskom uz 26 lokaliziranih vodiča.

[Cjeloviti hrvatski informativni prijevod](docs/licenses/hr-full-draft.md) · [Točan engleski nacrt](LICENSE-MITCRL) · [Politika projekta](MITCRL-POLICY.json) · [Obavijest o pravima](RIGHTS-NOTICE.md) · [Web stranica](website/index.html) · [26 jezika](docs/licenses/README.md).

## ⚙️ Početak

```sh
go run ./cmd/codereign profiles
go run ./cmd/codereign check-policy LicenseRef-MITCRL-NoAI-1.0-draft-4 MITCRL-POLICY.json
go test ./...
```

Za vlastiti projekt otvorite `website/index.html`, unesite projekt i nositelja prava, odaberite svrhe i izvezite politiku. Prije primjene finalne licence obvezno provjerite autorstvo, ranije dozvole, ovisnosti i zakonske iznimke; ne brišite postojeće obavijesti. Licenca ne sprječava tehnički pristup i ne može poništiti ranije valjana prava.

<img src="branding/readme/rights-flow.svg" alt="Odabir politike, povezivanje, provjera i pravno prihvaćanje" width="100%">

## 📘 Dokumentacija

[Upute](docs/hr/upute.md) · [Prava i pristanak](docs/hr/PRAVA-0.2.0.md) · [Glavna specifikacija](docs/hr/GLAVNA-SPECIFIKACIJA.md) · [Engleski README](README.md) · [CLI](docs/en/CLI-REFERENCE.md) · [Plan razvoja](ROADMAP.md) · [30 poglavlja i 12 modula](docs/ACCEPTANCE.md).

Izdavački naziv: **Brendigo LTD** · [brendigo.com](https://brendigo.com) · info@brendigo.com. Službena domena: [mitcrl.com](https://mitcrl.com). MITCRL nije registrirani žig; vlasnik navodi da isti naziv nije registriran kod drugih. Neovisna provjera ranijih prava, DNS-a, hostinga, pravna potvrda i puna sigurnosna verifikacija ostaju obvezni.
