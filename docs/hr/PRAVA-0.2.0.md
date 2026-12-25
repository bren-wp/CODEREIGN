# MITCRL — razvojni sustav prava

Pet radnih profila: Community, Protected, Commercial, NoAI i Configurable. Prva tri čuvaju ranije tehničke identifikatore. NoAI zahtijeva potpunu 0.2.0 politiku i izričitu zabranu svih sedam AI svrha. Configurable omogućuje zaseban odabir za svaku svrhu; ne dopušta prijenos dozvole između svrha.

| Stanje | Značenje nacrta |
|---|---|
| allowed | Izričito označena dozvola samo za navedenu svrhu |
| restricted | Izričita zabrana; rutinski zapis pristanka ne može je poništiti |
| consent-required | Potreban zaseban konkretan pristanak |
| unspecified | Nema afirmativne AI dozvole |

Manifest povezuje točne bajtove politike i jednog rada SHA-256 sažecima. Pristanak može biti potpisan Ed25519 ključem; provjeravaju se točan manifest, subjekt, svrha i vremenski interval. Potpis ne potvrđuje pravni autoritet niti valjanost konačnog ugovora. Neispravan ili nepoznat ulaz nije dopuštenje. Pravne iznimke i prethodne dozvole ostaju izvan automatske odluke.

Provjera kompatibilnosti daje mogući konflikt, istu oznaku, nepoznato ili obvezan ručni pregled; ne donosi pravne presude. [Naredbe](../en/CLI-REFERENCE.md) · [Nacrt](../../LICENSE-MITCRL) · [26 jezičnih vodiča](../licenses/README.md).

Manifest 0.3.0 potpisom Ed25519 povezuje točnu licencu, rad, politiku i otisak neovisno pribavljenog javnog ključa izdavatelja. Pristanak mora koristiti isti ključ; pravni identitet, opoziv i autoritet nisu dokazani. [Tehnički protokol](../en/AUTHENTICATED-MANIFEST.md).
