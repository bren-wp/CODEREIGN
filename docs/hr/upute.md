# Upute za projekt MITCRL

## 1. Odabir politike
Otvorite `website/index.html` lokalno. Generator radi bez računa i vanjskog AI servisa. Unesite projekt i nositelja prava. Zadano je svih sedam AI svrha zabranjeno. Gumb „Zabrani sve AI aktivnosti” ponovno postavlja sve AI svrhe na zabranu. Po želji pojedinačno odaberite dopušteno, zabranjeno, potreban pristanak ili neodređeno. Izvezite `MITCRL-POLICY.json`.

## 2. Lokalna provjera
```sh
go run ./cmd/codereign profiles
go run ./cmd/codereign check-policy LicenseRef-MITCRL-NoAI-1.0-draft-4 MITCRL-POLICY.json
go run ./cmd/codereign verify-manifest examples/noai-manifest-0.2.0.json examples/noai-0.2.0.json examples/example-work.txt
go test ./...
```
Za pojedinačno konfigurirane AI svrhe upotrijebite `LicenseRef-MITCRL-Configurable-1.0-draft-4`. Sve detalje naredbi opisuje [CLI referenca](../en/CLI-REFERENCE.md).

## 3. Licenca i projekt
Pročitajte [točan engleski nacrt 4](../../LICENSE-MITCRL), [obavijest o pravima](../../RIGHTS-NOTICE.md) i [licenciranje](../../LICENSING.md). Nacrt nije pravno važeći tekst. Ne zamjenjujte postojeću licencu dok se ne potvrde autorstvo, pravna verzija, prethodna prava, obvezne iznimke i ovisnosti. Nakon zakonitog prihvaćanja konačne verzije potrebno je sačuvati točnu politiku, verziju, opseg i SHA-256 sažetak.

## 4. Jezici
Dostupno je [26 lokaliziranih vodiča](../licenses/README.md). Vodiči su informativni sažeci, ne ovjereni cjeloviti pravni prijevodi. Generator je na engleskom i hrvatskom. Službeni engleski nacrt ima točne kanonske bajtove.

## 5. Granice
Niti JSON niti licenca tehnički ne sprječavaju preuzimanje. Provjera potpisa ne dokazuje autoritet nositelja prava. Potpis ne može poništiti izričitu zabranu unutar NoAI profila. Prijašnje valjane dozvole ostaju nepromijenjene.
