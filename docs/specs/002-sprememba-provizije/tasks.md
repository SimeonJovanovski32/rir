# 002 – Sprememba provizije zdravnika: naloge

**Specifikacija:** [spec.md](spec.md) · **Načrt:** [plan.md](plan.md)
**Veja:** `feature/002-doctor-provision`

Vsaka naloga ima svoje preverjanje. Commit sledi šele, ko so opravljene vse naloge v skupini in je zelena končna kontrola skupine:

```
mise exec -- golangci-lint run ./...
mise exec -- go test ./...
mise run test:policies
```

Migracije, `resources/config/`, `.github/workflows/`, `go.mod`/`mise.toml` in Rego pravila se ne spreminjajo.

---

## Commit 1 – `test: cover change_provision policy`

- [x] **T1** V `authorization/policies_test/doctors_test.rego` dodaj `test_admin_changes_provision` (dovoljeno) in `test_doctor_cannot_change_provision` (zavrnjeno).
  *Preveri:* `mise run test:policies` – oba zelena (pravilo `change_provision` že obstaja v `doctors.rego`).
- [x] **T2** Dodaj `test_anonymous_cannot_change_provision` in `test_unknown_role_cannot_change_provision` (`Role: "nurse"`).
  *Preveri:* `mise run test:policies` zelen; `mise exec -- opa check authorization/policies authorization/policies_test` brez napak.
- [x] **T3** Kontrola: začasno odstrani pravilo `change_provision` iz `doctors.rego` in preveri, da T1 pade; pravilo vrni (ni v commitu).
  *Preveri:* `git diff authorization/policies/` je prazen.
- [x] **T4** Končna kontrola (lint, Go testi, Rego testi), nato commit.

## Commit 2 – `feat: add provision change email worker`

- [x] **T5** Napiši `email_templates/doctor_provision_changed_test.go` s `TestDoctorProvisionChangedEmail`: izris `DoctorProvisionChanged(ProvisionChange{...})` v buffer vsebuje ime zdravnika, *20 %*, *25 %*, razlog in `href` povezave; drugi primer: razlog `<script>alert(1)</script>` se pojavi escapiran (`&lt;script&gt;`).
  *Preveri:* test se ne prevede, ker predloga še ne obstaja.
- [x] **T6** Ustvari `email_templates/doctor_provision_changed.templ`: tip `ProvisionChange` (DoctorName, OldProvision, NewProvision, Reason, Link) in `DoctorProvisionChanged` po vzoru `doctor_deadline_reminder.templ` (`EmailHead` *Your provision has been changed*, `content`, `info-box` s prejšnjo in novo provizijo, blok z razlogom brez `templ.Raw`, gumb *Open your dashboard*, `EmailHelper`, `EmailFooter`).
  *Preveri:* `mise exec -- templ generate` ustvari `doctor_provision_changed_templ.go`; `go test ./email_templates/` zelen.
- [x] **T7** Ustvari `workers/doctor_provision_email.go`: `DoctorProvisionEmailArgs` (`doctor_id`, `old_provision`, `new_provision`, `reason`), `Kind() == "doctor_provision_email"`, `DoctorProvisionEmailWorker` in `NewDoctorProvisionEmailWorker(db, emailService, baseURL, logger)`.
  *Preveri:* `go vet ./workers/` brez napak.
- [x] **T8** Implementiraj `Work`: parametriziran `SELECT p.display_name, u.email FROM doctor_profile p JOIN users u ON u.id = p.id WHERE p.id = @id`; `ErrNoRows` → `river.JobCancel`; `Send` z zadevo *Your provision has been changed* in `Link: baseURL + "/dashboard"`; napake ovite, log brez razloga.
  *Preveri:* pregled kode: brez lepljenja nizov v SQL, ob napaki pošiljanja se vrne napaka (River ponovi).
- [x] **T9** V `initializeRiver` (`cmd/cybermedico/main.go`) dodaj `river.AddWorker(riverWorkers, workers.NewDoctorProvisionEmailWorker(dbPool, mailer, videoURLBuilder.BaseURL, log.Logger))`.
  *Preveri:* `mise exec -- go build ./...` uspe; ob zagonu aplikacije ni napake River.
- [x] **T10** Končna kontrola (lint, Go testi, Rego testi), nato commit (`.templ`, `_templ.go`, test, worker, `main.go`).

## Commit 3 – `feat: let admins change a doctor's provision`

- [x] **T11** V `cmd/cybermedico/openapi.yml` dodaj `GET /doctors/{id}/provision` (`operationId: doctor_provision_form`, `sessionCookie`, `UUID`, odgovora `200` in `default`).
  *Preveri:* `mise run generate` uspe; v `ogen/oas_server_gen.go` obstaja `DoctorProvisionForm`.
- [x] **T12** Dodaj `POST /doctors/{id}/provision` (`operationId: doctor_provision_submit`, `UUID`, telo `application/x-www-form-urlencoded` z neobveznima **string** poljema `provision` in `reason`, odgovori `200`, `303`, `default`).
  *Preveri:* `mise run generate` uspe; obstaja `DoctorProvisionSubmitReq` s poljema `Provision`, `Reason` tipa `OptString`. `go build ./...` pade, ker manjkata handlerja – pričakovano.
- [x] **T13** V `doctors_test.go` napiši tabelarični `TestValidateProvisionChange`: veljavni `"0"`, `"100"`, `"25"`, `" 25 "` (→ 25); zavrnjeni `"-1"`, `"101"`, `"12.5"`, `""`, `"abc"`, `"1e2"` (napaka pri `Provision`); razlog `""`, `"   "` (napaka *A reason is required*), 1000 znakov OK, 1001 znakov napaka; oba neveljavna → obe napaki; razlog se vrne obrezan.
  *Preveri:* test se ne prevede (funkcija še ne obstaja).
- [x] **T14** V `doctors.go` implementiraj `maxProvisionReasonLength`, `provisionErrors` z `any()` in `validateProvisionChange` (`TrimSpace`, `strconv.Atoi`, meje 0–100, `utf8.RuneCountInString`).
  *Preveri:* `go test ./cmd/cybermedico/api/html/ -run TestValidateProvisionChange` zelen.
- [x] **T15** Napiši tabelarični `TestFormatProvision` (`20` → *20 %*, `0` → *0 %*, `nil` → *Not set*) in implementiraj `formatProvision(*int) string`.
  *Preveri:* `go test ./cmd/cybermedico/api/html/ -run TestFormatProvision` zelen.
- [x] **T16** `DoctorsHandler` dobi polje `riverClient *river.Client[pgx.Tx]`; `NewDoctorsHandler(authService, db, riverClient)`; v `initializeHTMLServer` posodobi klic. `DoctorRow` dobi `Provision *int`; `DoctorsForm` uporabi `LEFT JOIN doctor_financials` (SQL iz načrta).
  *Preveri:* `go vet ./cmd/cybermedico/...` brez napak v `doctors.go` in `main.go` (manjkajoča handlerja iz T12 sta še pričakovana napaka builda).
- [x] **T17** V `doctors.templ` dodaj stolpec *Provision* (`formatProvision`) in v *Action* povezavo *Change provision* na `/doctors/{id}/provision`, samo če `Provision != nil`. Razširi `TestDoctorsPageRendersAllDoctors`: *20 %*, `href="/doctors/{id}/provision"`; zdravnik s `Provision: nil` nima povezave.
  *Preveri:* `templ generate` uspe; `go test ./cmd/cybermedico/api/html/ -run TestDoctorsPage` zelen.
- [x] **T18** Ustvari `doctor_provision.templ`: tip `ProvisionForm` (v `doctors.go`) in `DoctorProvisionPage(f ProvisionForm)` po načrtu (drobtinice, trenutna provizija, `textarea reason`, `input type="number" name="provision" min="0" max="100" step="1"`, `aria-invalid` + `<small>` pri napaki, *Save and submit*, *Cancel*, opomba o e-pošti).
  *Preveri:* `mise exec -- templ generate` ustvari `doctor_provision_templ.go`.
- [x] **T19** Dodaj `TestDoctorProvisionPageShowsErrors` (izris z `Provision: "12.5"`, `Reason: ""` in obema napakama: vrednost `12.5` ostane v polju, obe sporočili in `aria-invalid="true"` sta v HTML, `action="/doctors/{id}/provision"`) in primer brez napak (ni `aria-invalid`, prikazana trenutna provizija).
  *Preveri:* `go test ./cmd/cybermedico/api/html/ -run TestDoctorProvisionPage` zelen.
- [x] **T20** Implementiraj `DoctorProvisionForm`: najprej `IsAllowed("change_provision")` (403, `ButtonLink: "/dashboard"`), nato `SELECT` imena in provizije; `ErrNoRows` → 404 *Doctor not found*; izris v `R200`.
  *Preveri:* pregled kode: dovoljenje pred poizvedbo, SQL parametriziran.
- [x] **T21** Implementiraj `DoctorProvisionSubmit`: `IsAllowed` (403) → `validateProvisionChange` → `Begin` + `defer` rollback → `SELECT ... FOR UPDATE OF f` (404) → ob napakah `R200` z obrazcem → `UPDATE doctor_financials SET provision, provision_change_reason` → `InsertTx(DoctorProvisionEmailArgs{...}, &river.InsertOpts{MaxAttempts: 5})` → `Commit` → `R303` na `/doctors`.
  *Preveri:* `mise exec -- go build ./...` uspe; pregled kode: `UPDATE` in `InsertTx` sta za vrnitvijo obrazca z napakami in v isti transakciji; vse napake ovite.
- [x] **T22** Ročni dim test (`mise run develop`, admin): `/doctors` prikaže *20 %* in *Change provision*; `12.5` vrne obrazec z napako; `25` + razlog preusmeri na `/doctors` s *25 %*; e-pošta v Mailpitu (`http://localhost:8025`). Stanje vrni na *20 %*.
- [x] **T23** Končna kontrola (lint, Go testi, Rego testi), nato commit (`openapi.yml`, `ogen/`, `doctors.go`, `doctors.templ`, `doctors_templ.go`, `doctor_provision.templ`, `doctor_provision_templ.go`, `doctors_test.go`, `main.go`).

## Commit 4 – `feat: show provision on doctor dashboard`

- [x] **T24** Napiši `cmd/cybermedico/api/html/dashboard_test.go` s `TestDashboardShowsProvisionReadOnly`: izris `Dashboard` z `ShowProvision: true`, `Provision: "20 %"` vsebuje *Your provision* in *20 %*, ne vsebuje `/provision`; z `ShowProvision: false` panela ni.
  *Preveri:* test se ne prevede (polji še ne obstajata).
- [x] **T25** V `DashboardData` dodaj `Provision string` in `ShowProvision bool`; v `Dashboard` za vlogo `doctor` preberi `SELECT provision FROM doctor_financials WHERE doctor_id = @user_id` (`ErrNoRows` → *Not set*, druga napaka → log in *—*), za `admin` `ShowProvision = false`.
  *Preveri:* `go vet ./cmd/cybermedico/api/html/` brez napak.
- [x] **T26** V `dashboard.templ` dodaj panel *Your provision* (vrednost + *Set by the administrator*) v obstoječo vrsto povzetkov, samo kadar je `ShowProvision`; brez obrazca in povezave.
  *Preveri:* `templ generate` uspe; `go test ./cmd/cybermedico/api/html/ -run TestDashboard` zelen.
- [x] **T27** Ročno: dr. Carter vidi *20 %* na nadzorni plošči, admin panela ne vidi.
- [x] **T28** Končna kontrola (lint, Go testi, Rego testi), nato commit.

## Commit 5 – `test: cover provision routes login redirect in hurl`

- [x] **T29** V `tests/hurl/doctors.hurl` dodaj primer s komentarjem: `GET {{host}}/doctors/22222222-2222-2222-2222-222222222221/provision` brez prijave → `HTTP 303`, `Location == "/auth/login"`.
  *Preveri:* `mise run test:hurl` (aplikacija teče) – primer zelen.
- [x] **T30** Dodaj primer: `POST` na isto pot z `[Form] provision: 50`, `reason: test` brez prijave → `303` na `/auth/login`.
  *Preveri:* `mise run test:hurl` zelen; v Mailpitu ni nove e-pošte (zahtevek ni ničesar spremenil).
- [x] **T31** Končna kontrola (lint, Go testi, Rego testi, `mise run test:hurl`), nato commit.

## Končno ročno preverjanje (po vseh commitih)

Prijava `admin@cybermedico.com` + TOTP, `mise run develop`:

- [x] **T32** Obrazec za dr. Carter: `-1`, `101`, `12.5` in prazno polje vrnejo obrazec z napako; provizija ostane *20 %*, v Mailpitu ni nove e-pošte.
- [x] **T33** `25` brez obrazložitve (ali samo presledki) → napaka, nič shranjeno.
- [x] **T34** `25` + *New contract terms* → `/doctors` prikaže *25 %*; v Mailpitu e-pošta za `dr.carter@cybermedico.com` s *20 %* → *25 %* in razlogom.
- [x] **T35** `GET` in `POST /doctors/<naključen UUID>/provision` kot admin → 404.
- [x] **T36** Prijava `dr.carter@cybermedico.com`: nadzorna plošča prikaže *25 %* brez možnosti urejanja; `/doctors/<id>/provision` in `POST` → 403.
- [x] **T37** Stanje vrnjeno: vsi zdravniki *20 %*.
