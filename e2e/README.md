# E2E testi (Playwright)

Testi v brskalniku za glavne uporabniške tokove CyberMedica. Tečejo proti zagnani aplikaciji in Mailpitu.

| Test | Tok | Funkcionalnost |
|---|---|---|
| `patient-written-order` | pacient filtrira specialiste, odda pisno konzultacijo s prilogo, prejme potrditev; zdravnik jo vidi | F1 (US-01, US-02) |
| `doctor-written-answer` | zdravnik odgovori, napačna TOTP koda ne odda, pravilna odda; podpis velja, pacient prejme mnenje | F3, F6, F11 (US-04, US-09) |
| `video-consultation-schedule` | nujna video konzultacija, termin v preteklosti zavrnjen, termin določen, e-pošta s povezavo, povezava še ni odprta | F2, F4, F5 (US-03, US-05–07) |
| `admin-doctor-availability` | admin označi zdravnika kot nerazpoložljivega in nazaj, javni seznam in 404 | spec 001 |
| `admin-doctor-provision` | neveljavna provizija zavrnjena, veljavna shranjena, e-pošta zdravniku, prikaz na nadzorni plošči | spec 002 |

## Zagon lokalno

```
mise run develop            # v drugem terminalu (ali docker:up + api:run)
cd e2e
npm ci
npx playwright install chromium
npx playwright test         # poročilo: npx playwright show-report
```

Spremenljivki `E2E_BASE_URL` (privzeto `http://localhost:8080`) in `MAILPIT_URL` (privzeto `http://localhost:8025`).

## Opombe

- TOTP kodo test izračuna iz razvojne skrivnosti v `resources/config/cybermedico/compose.sql` – samo lokalno in v CI.
- Strežnik ne sprejme iste kode dvakrat za istega uporabnika, zato testi tečejo zaporedno; pomožna funkcija po potrebi počaka na naslednje 30-sekundno okno.
- Vsak test uporablja svoje paciente (unikatna e-pošta) in svojega zdravnika; admin testa vrneta razpoložljivost in provizijo na prvotno vrednost. Ostanejo nove konzultacije in e-pošta v Mailpitu (seed ob zagonu aplikacije tabele počisti).
- V CI teče `.github/workflows/e2e.yml` (job `e2e`).
