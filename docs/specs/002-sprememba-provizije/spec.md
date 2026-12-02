# 002 – Sprememba provizije zdravnika

## Uporabniška zgodba

US-13: Kot **administrator** želim **spremeniti provizijo zdravnika z obrazložitvijo**, da **je zdravnik obveščen o spremembi in razlogu zanjo**.

## Kontekst

- Funkcionalnost F9 Upravljanje provizij (`docs/02-funkcionalnosti-in-obseg.md`).
- Podatki so že v bazi: `doctor_financials.provision` (INTEGER) in `doctor_financials.provision_change_reason` (TEXT, migracija 00025). Nova migracija ni potrebna.
- V `authorization/policies/doctors.rego` že obstaja pravilo `change_provision` (samo admin).
- Osnutek zaslona: `docs/wireframes/06-profil-zdravnika-provizija.svg`.
- Seznam zdravnikov za admina obstaja na `/doctors` (spec 001).

## Zahteve

1. Admin na strani `/doctors` pri vsakem zdravniku vidi trenutno provizijo in povezavo "Spremeni provizijo".
2. Obrazec za spremembo provizije ima polji: provizija (celo število) in obrazložitev (besedilo).
3. Strežnik zavrne provizijo, ki ni celo število med 0 in 100, in prazno obrazložitev (obrazec se ponovno prikaže z napako, nič se ne shrani).
4. Ob uspešni spremembi se v isti transakciji posodobita `provision` in `provision_change_reason` ter v River vrsto doda opravilo za e-pošto.
5. Worker zdravniku pošlje e-pošto z novo provizijo in obrazložitvijo (nova predloga v `email_templates/`, po vzoru obstoječih).
6. Do obrazca in shranjevanja ima dostop samo admin; ostali dobijo 403 oz. preusmeritev na prijavo.
7. Zdravnik na svoji nadzorni plošči vidi svojo trenutno provizijo (samo prikaz, brez urejanja).

## Kriteriji sprejemljivosti

- [ ] Provizija 0–100 se shrani; npr. -1, 101, 12.5 ali prazno polje se zavrne.
- [ ] Brez obrazložitve se sprememba ne shrani.
- [ ] Po shranjevanju zdravnik prejme e-pošto (vidno v Mailpitu) z novo provizijo in razlogom.
- [ ] Zdravnik ali anonimni uporabnik ne more odpreti obrazca ali poslati spremembe.
- [ ] Zdravnik provizijo vidi na nadzorni plošči, urejati je ne more.

## Izven obsega

- Zgodovina sprememb provizij.
- Sprememba bančnega računa in drugih finančnih podatkov.

## Testi

- Go unit testi za validacijo (tabelarični).
- Rego testi za pravila (admin dovoljeno, zdravnik in anonimni zavrnjeni).
- Hurl test: neprijavljen uporabnik dobi 303 na `/auth/login`.
