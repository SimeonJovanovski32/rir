# 002 – Sprememba provizije zdravnika: tehnični načrt

**Specifikacija:** [spec.md](spec.md)
**Status:** načrt (koda še ni spremenjena)

## Povzetek pristopa

Obstoječi `DoctorsHandler` (spec 001) dobi dve novi operaciji, nov River worker pa pošlje e-pošto:

1. `GET /doctors/{id}/provision` – obrazec za spremembo provizije (stran `doctor_provision.templ`, postavitev `layouts.Dashboard`).
2. `POST /doctors/{id}/provision` – navaden HTML obrazec (`application/x-www-form-urlencoded`). Ob napaki validacije `200` z istim obrazcem, napakami in vnesenimi vrednostmi; ob uspehu v eni transakciji `UPDATE doctor_financials` + `InsertTx` opravila za e-pošto in `303` nazaj na `/doctors` (vzorec Post/Redirect/Get kot v 001).
3. `workers/doctor_provision_email.go` + `email_templates/doctor_provision_changed.templ` – e-pošta zdravniku z novo (in prejšnjo) provizijo ter obrazložitvijo.
4. `/doctors` dobi stolpec *Provision* in povezavo *Change provision*; nadzorna plošča zdravnika dobi panel *Your provision* (samo prikaz).

Odločitve:

- **`provision` je v OpenAPI `string`, ne `integer`**: če bi bila `integer`, bi ogen vrednosti `12.5`, `abc` ali prazno polje zavrnil z `400` še pred handlerjem, zahteva 3 pa pravi, da se obrazec ponovno prikaže z napako. Pretvorbo in meje (0–100) naredi čista funkcija `validateProvisionChange`, ki je enotsko testirana. Obe polji sta v shemi neobvezni, da tudi manjkajoče polje vrne obrazec z napako in ne `400`.
- **Navaden `<form method="POST">` namesto Datastar**: enako kot 001; deluje brez JS, Hurl ga lahko testira, PRG prepreči ponovno pošiljanje ob osvežitvi.
- **Ločena stran namesto modalnega okna iz wireframa**: wireframe `06-profil-zdravnika-provizija.svg` kaže modal na profilu zdravnika, profil (`doctor_page`) pa še ne obstaja. Polja, besedila in gumb *Save and submit* so po wireframu; ko bo profil narejen, se obrazec lahko preseli v modal brez spremembe POST poti.
- **Transakcija z `SELECT ... FOR UPDATE`**: zaklene vrstico `doctor_financials`, vrne prejšnjo provizijo (za e-pošto) in ime zdravnika (za ponoven izris obrazca), manjkajoča vrstica pa pomeni `404`. `UPDATE` in `InsertTx` sta v isti transakciji (zahteva 4): če commit ne uspe, ni ne spremembe ne e-pošte; e-pošta se ne pošlje za nič, kar ni shranjeno.
- **Argumenti opravila nosijo vrednosti spremembe** (`DoctorID`, `OldProvision`, `NewProvision`, `Reason`), ne samo ID: če admin provizijo spremeni dvakrat zapored, vsaka e-pošta opiše svojo spremembo in ne obakrat zadnje stanje iz baze. Obstoječi workerji hranijo samo ID zaradi podatkov pacientov in povezav za pridružitev klicu; provizija in obrazložitev nista občutljiva na ta način. E-poštni naslov in ime zdravnika worker prebere iz baze ob pošiljanju.
- **Brez nove migracije in brez novega Rego pravila**: `doctor_financials.provision` / `provision_change_reason` (00007, 00025) in pravilo `change_provision` (samo admin) že obstajajo; isto operacijo uporabita GET in POST. Prikaz na nadzorni plošči je pod obstoječim `view_dashboard`.
- **Zdravnik brez vrstice v `doctor_financials`**: v seed podatkih je nima nihče, vendar je relacija 1:0..1. Na `/doctors` se prikaže *—* brez povezave, obrazec vrne `404` (*Doctor has no financial details*), nadzorna plošča *Not set*. Ustvarjanje vrstice (potreben je `bank_account`) je izven obsega.

## Datoteke, ki se spremenijo

| Datoteka | Sprememba |
|---|---|
| `authorization/policies_test/doctors_test.rego` | eksplicitni testi za `change_provision` |
| `email_templates/doctor_provision_changed.templ` + `_templ.go` | **nova** predloga; `_templ.go` samo z `templ generate` |
| `email_templates/doctor_provision_changed_test.go` | **nov**: izris predloge |
| `workers/doctor_provision_email.go` | **nov**: `DoctorProvisionEmailArgs`, `DoctorProvisionEmailWorker` |
| `cmd/cybermedico/main.go` | registracija workerja v `initializeRiver`; `NewDoctorsHandler(authService, dbPool, riverClient)` v `initializeHTMLServer` |
| `cmd/cybermedico/openapi.yml` | nova pot `/doctors/{id}/provision` (GET, POST) |
| `cmd/cybermedico/ogen/*` | **samo** z `mise run generate` |
| `cmd/cybermedico/api/html/doctors.go` | polje `riverClient`, `DoctorRow.Provision`, `DoctorProvisionForm`, `DoctorProvisionSubmit`, `validateProvisionChange`, `formatProvision` |
| `cmd/cybermedico/api/html/doctors.templ` + `doctors_templ.go` | stolpec *Provision* in povezava *Change provision* |
| `cmd/cybermedico/api/html/doctor_provision.templ` + `_templ.go` | **nova** stran z obrazcem |
| `cmd/cybermedico/api/html/doctors_test.go` | testi validacije, oblikovanja in izrisa |
| `cmd/cybermedico/api/html/dashboard.go`, `dashboard.templ` + `_templ.go` | panel *Your provision* za zdravnika |
| `cmd/cybermedico/api/html/dashboard_test.go` | **nov**: izris panela (brez povezave na urejanje) |
| `tests/hurl/doctors.hurl` | primeri za neprijavljenega uporabnika |

**Ne spreminjam:** migracij, `resources/config/` (seed), `.github/workflows/`, `go.mod`/`mise.toml`, Rego pravil (samo testi). Nove odvisnosti niso potrebne.

## OpenAPI

```yaml
  /doctors/{id}/provision:
    get:
      security:
        - sessionCookie: []
      operationId: doctor_provision_form          # → DoctorProvisionForm
      parameters:
        - $ref: "#/components/parameters/UUID"
      responses:
        "200":
          $ref: "#/components/responses/200"
        "default":
          $ref: "#/components/responses/default"
    post:
      security:
        - sessionCookie: []
      operationId: doctor_provision_submit        # → DoctorProvisionSubmit
      parameters:
        - $ref: "#/components/parameters/UUID"
      requestBody:
        required: true
        content:
          application/x-www-form-urlencoded:
            schema:
              type: object
              properties:
                provision:
                  type: string                    # namerno string, glej odločitve
                reason:
                  type: string
      responses:
        "200":
          $ref: "#/components/responses/200"      # obrazec z napakami
        "303":
          $ref: "#/components/responses/303"      # uspeh → /doctors
        "default":
          $ref: "#/components/responses/default"
```

- Neveljaven UUID zavrne ogen (`400`).
- Neprijavljen uporabnik: `HandleSessionCookie` → `303 /auth/login` (zahteva 6) – brez nove kode.

## Avtorizacija (Rego)

| Operacija (`IsAllowed`) | Kje | Stanje |
|---|---|---|
| `change_provision` | `DoctorProvisionForm`, `DoctorProvisionSubmit` | **že obstaja** v `doctors.rego` (samo `admin`) in je v seznamu `doctor_management_operations` |
| `view_dashboard` | panel na nadzorni plošči | **že obstaja** (`admin`, `doctor`) |

Pravila ne spreminjam. Spec zahteva teste za admin / zdravnik / anonimni, zato v `doctors_test.rego` dodam eksplicitne teste (enako kot za `change_doctor_availability` v 001), da je pokritje razvidno tudi, če se seznam kdaj spremeni:

```rego
test_admin_changes_provision if {
	policies.allow with input as request("change_provision", admin, no_target)
}

test_doctor_cannot_change_provision if {
	not policies.allow with input as request("change_provision", doctor, no_target)
}
```

+ `test_anonymous_cannot_change_provision`, `test_unknown_role_cannot_change_provision` (`Role: "nurse"`).

Target je prazen (`authorization.Target{}`): admin sme spremeniti vsakega zdravnika.

## Validacija – čista funkcija v `doctors.go`

```go
const maxProvisionReasonLength = 1000

// provisionErrors holds one message per form field; empty means valid.
type provisionErrors struct {
	Provision string
	Reason    string
}

func (e provisionErrors) any() bool

// validateProvisionChange trims both fields and parses the provision as a
// whole number between 0 and 100. It returns the values to save and the
// messages to show next to the fields.
func validateProvisionChange(provision, reason string) (int, string, provisionErrors)
```

- `provision`: `strings.TrimSpace` → `strconv.Atoi`; napaka ali izven `[0, 100]` → *Provision must be a whole number between 0 and 100*.
- `reason`: `strings.TrimSpace`; prazno → *A reason is required*; več kot `maxProvisionReasonLength` znakov (`utf8.RuneCountInString`) → *Reason can have at most 1000 characters*.
- Obe napaki se vrneta hkrati, da uporabnik vidi vse naenkrat.

```go
// formatProvision shows a provision as "20 %", or "Not set" when the doctor has no financial details.
func formatProvision(provision *int) string
```

## Handler – `cmd/cybermedico/api/html/doctors.go`

```go
type DoctorsHandler struct {
	authService *AuthService
	db          *pgxpool.Pool
	riverClient *river.Client[pgx.Tx]
}

func NewDoctorsHandler(authService *AuthService, db *pgxpool.Pool, riverClient *river.Client[pgx.Tx]) DoctorsHandler

type DoctorRow struct { ...; Provision *int }   // nil: brez vrstice v doctor_financials

// ProvisionForm backs the change provision page.
type ProvisionForm struct {
	DoctorID         string
	DoctorName       string
	CurrentProvision int
	Provision        string // as typed, so the form keeps it after an error
	Reason           string
	Errors           provisionErrors
}
```

### `DoctorsForm` (sprememba)

SQL dobi `LEFT JOIN doctor_financials` (spodaj); stran prikaže provizijo in povezavo.

### `DoctorProvisionForm(ctx, params)`

1. `IsAllowed(ctx, "change_provision", Target{})` **pred branjem podatkov**; `false` → `HtmlError{403, "You are not allowed to change a doctor's provision", "/dashboard"}`.
2. `SELECT p.display_name, f.provision FROM doctor_profile p JOIN doctor_financials f ON f.doctor_id = p.id WHERE p.id = @id`; `pgx.ErrNoRows` → `HtmlError{404, "Doctor not found", "/doctors"}`.
3. Izris `DoctorProvisionPage(ProvisionForm{...})` → `&api.R200{Data: &buff}`.

### `DoctorProvisionSubmit(ctx, req, params)`

1. `IsAllowed(ctx, "change_provision", Target{})` **najprej** → 403 (zahteva 6).
2. `validateProvisionChange(req.Provision.Or(""), req.Reason.Or(""))`.
3. `tx := h.db.Begin(ctx)`, `defer` rollback (vzorec `DoctorAnswerEmailWorker`, ignorira `pgx.ErrTxClosed`).
4. Zaklepanje (spodaj); `ErrNoRows` → 404.
5. Če `errs.any()`: izris `DoctorProvisionPage` z napakami in vnesenimi vrednostmi → `R200`; transakcija se zavrže, **nič se ne shrani** (zahteva 3).
6. `UPDATE doctor_financials` (spodaj).
7. `h.riverClient.InsertTx(ctx, tx, workers.DoctorProvisionEmailArgs{...}, &river.InsertOpts{MaxAttempts: 5})`.
8. `tx.Commit(ctx)`; vse napake ovite s `fmt.Errorf("...: %w", err)`.
9. `&api.R303{Location: api.NewOptString("/doctors")}`.

## SQL

Seznam (sprememba, `LEFT JOIN`, da ostanejo tudi zdravniki brez finančnih podatkov):

```sql
SELECT p.id, p.display_name, p.specialization, p.workplace, p.available, f.provision
FROM doctor_profile p
LEFT JOIN doctor_financials f ON f.doctor_id = p.id
ORDER BY p.display_name, p.id
```

Zaklepanje v transakciji:

```sql
SELECT p.display_name, f.provision
FROM doctor_financials f
JOIN doctor_profile p ON p.id = f.doctor_id
WHERE f.doctor_id = @id
FOR UPDATE OF f
```

Sprememba (`updated_at` posodobi obstoječi sprožilec):

```sql
UPDATE doctor_financials
SET provision = @provision, provision_change_reason = @reason
WHERE doctor_id = @id
```

Nadzorna plošča zdravnika:

```sql
SELECT provision FROM doctor_financials WHERE doctor_id = @user_id
```

(`ErrNoRows` → `nil` → *Not set*.) Vse z `pgx.NamedArgs`, brez lepljenja nizov.

## E-pošta

Po vzoru `doctor_deadline_reminder` (zdravnik kot prejemnik, povezava v aplikacijo) in `scheduled_video_email` (preprost worker brez zastavice *sent*).

### Predloga – `email_templates/doctor_provision_changed.templ`

```go
// ProvisionChange tells a doctor their provision was changed and why.
type ProvisionChange struct {
	DoctorName   string
	OldProvision int
	NewProvision int
	Reason       string
	Link         string // the doctor's dashboard
}

templ DoctorProvisionChanged(c ProvisionChange)
```

Zgradba kot ostale predloge: `@EmailHead("Your provision has been changed", "en")`, `title`, `content` (*Dear …, the administrator changed your provision on the CyberMedico platform.*), `info-box` (*Previous provision: 20 %*, *New provision: 25 %*), blok z obrazložitvijo (`{ c.Reason }` – templ besedilo escapira, **brez** `templ.Raw`), gumb *Open your dashboard*, `@EmailHelper()`, `@EmailFooter()`.

### Worker – `workers/doctor_provision_email.go`

```go
type DoctorProvisionEmailArgs struct {
	DoctorID     string `json:"doctor_id"`
	OldProvision int    `json:"old_provision"`
	NewProvision int    `json:"new_provision"`
	Reason       string `json:"reason"`
}

func (DoctorProvisionEmailArgs) Kind() string { return "doctor_provision_email" }

func NewDoctorProvisionEmailWorker(db *pgxpool.Pool, emailService email.Service, baseURL string, logger *log.LoggerType) *DoctorProvisionEmailWorker
```

`Work`:

1. `SELECT p.display_name, u.email FROM doctor_profile p JOIN users u ON u.id = p.id WHERE p.id = @id`; `ErrNoRows` → `river.JobCancel(...)` (zdravnik izbrisan – ponovni poskus ne pomaga).
2. `emailService.Send(ctx, []email.EmailAddress{{Name, Email}}, "Your provision has been changed", email_templates.DoctorProvisionChanged(...))` z `Link: baseURL + "/dashboard"`; napaka → log + ovita napaka (River ponovi, največ 5-krat).
3. `logger.Info("provision change email sent", "doctor_id", ...)` – brez obrazložitve v logu.

Registracija v `initializeRiver`: `river.AddWorker(riverWorkers, workers.NewDoctorProvisionEmailWorker(dbPool, mailer, videoURLBuilder.BaseURL, log.Logger))` (isti `baseURL` kot `DoctorDeadlineReminderWorker`).

## Strani

### `doctors.templ` (sprememba)

- Nov stolpec *Provision* med *Workplace* in *Status*: `formatProvision(doctor.Provision)`.
- V stolpcu *Action* poleg obstoječega gumba povezava `<a href="/doctors/{id}/provision">Change provision</a>`, samo če `doctor.Provision != nil`; sicer *—*.

### `doctor_provision.templ` (nova)

`templ DoctorProvisionPage(f ProvisionForm)` v `@layouts.Dashboard(nil)`, po wireframu:

- `HeadingGroup` z drobtinicami *Doctors* (`/doctors`) › *{ DoctorName }* › *Change provision*;
- *Current provision: 20 %*;
- `<form method="POST" action="/doctors/{id}/provision">`:
  - `<textarea name="reason" placeholder="e.g. new contract terms" required>` z oznako *Provide a reason for changing the provision*;
  - `<input type="number" name="provision" min="0" max="100" step="1" required>` z oznako *New provision value (%)*;
  - pri napaki `aria-invalid="true"` in `<small>` s sporočilom (Pico CSS vzorec);
  - gumb *Save and submit*, povezava *Cancel* nazaj na `/doctors`;
  - opomba *The doctor will be notified by email.*

Atributi `min`/`max`/`required` so samo pomoč v brskalniku; odločilna je strežniška validacija.

### `dashboard.templ` (sprememba)

`DashboardData` dobi `Provision string` (`formatProvision`) in `ShowProvision bool` (samo vloga `doctor`). Panel *Your provision* z vrednostjo in opombo *Set by the administrator*; brez obrazca ali povezave (zahteva 7). Napaka poizvedbe se zabeleži in panel prikaže *—*, kot pri ostalih panelih.

## Testi po sprejemnih kriterijih

Omejitev ista kot v 001: Hurl se ne more prijaviti (TOTP), Go testi ne smejo uporabljati baze. Prijavljeni tokovi so pokriti z Rego testi, čistimi Go testi, izrisom predlog in ročnim preverjanjem.

| Kriterij | Test | Kje |
|---|---|---|
| **0–100 se shrani; -1, 101, 12.5, prazno se zavrne** | `TestValidateProvisionChange` (tabelarični): `"0"`, `"100"`, `"25"`, `" 25 "` veljavni; `"-1"`, `"101"`, `"12.5"`, `""`, `"abc"`, `"1e2"` zavrnjeni s sporočilom pri `Provision` | `doctors_test.go` |
| **brez obrazložitve se ne shrani** | isti test: `""`, `"   "` → napaka pri `Reason`; 1000 znakov OK, 1001 → napaka; neveljavni obe polji → obe napaki. Da se ob napaki nič ne shrani: `UPDATE`/`InsertTx` sta za vrnitvijo obrazca – pregled kode + ročno | `doctors_test.go`, ročno |
| | `TestDoctorProvisionPageShowsErrors`: izris z napakami ohrani vneseni vrednosti, prikaže obe sporočili in `aria-invalid` | `doctors_test.go` |
| **zdravnik prejme e-pošto z novo provizijo in razlogom** | `TestDoctorProvisionChangedEmail`: izris predloge vsebuje ime, *20 %*, *25 %*, razlog in povezavo; razlog z `<script>` je escapiran | `email_templates/doctor_provision_changed_test.go` |
| | Mailpit (`http://localhost:8025`) po spremembi | ročno |
| **zdravnik / anonimni ne more do obrazca ali spremembe** | Rego: `test_admin_changes_provision`, `test_doctor_cannot_change_provision`, `test_anonymous_cannot_change_provision`, `test_unknown_role_cannot_change_provision` (+ obstoječi testi s seznamom) | `doctors_test.rego` |
| | Hurl: `GET` in `POST /doctors/{id}/provision` brez prijave → `303`, `Location == "/auth/login"` | `tests/hurl/doctors.hurl` |
| **zdravnik vidi provizijo, urejati je ne more** | `TestFormatProvision` (`20` → *20 %*, `0` → *0 %*, `nil` → *Not set*); `TestDashboardShowsProvisionReadOnly`: izris `Dashboard` za zdravnika vsebuje *Your provision* in *20 %*, ne vsebuje `/provision` ali `<form` v panelu | `doctors_test.go`, `dashboard_test.go` |
| seznam `/doctors` | `TestDoctorsPageRendersAllDoctors` razširjen: *20 %* in `href="/doctors/{id}/provision"`; zdravnik s `Provision: nil` → *—* brez povezave | `doctors_test.go` |

### Ročno preverjanje (`mise run develop`, prijava `admin@cybermedico.com` + TOTP)

1. `/doctors`: vsi 4 zdravniki imajo *20 %* in *Change provision*.
2. Obrazec za dr. Carter: `-1`, `101`, `12.5`, prazno → isti obrazec z napako, provizija ostane *20 %*, v Mailpitu ni nove e-pošte.
3. `25` brez obrazložitve → napaka, nič shranjeno.
4. `25` + *New contract terms* → `303` na `/doctors`, *25 %*; v Mailpitu e-pošta za `dr.carter@cybermedico.com` s *20 %* → *25 %* in razlogom.
5. `GET`/`POST /doctors/<naključen UUID>/provision` kot admin → 404.
6. Prijava `dr.carter@cybermedico.com`: nadzorna plošča prikaže *25 %* brez urejanja; `/doctors/<id>/provision` → 403, `POST` → 403.
7. Stanje vrnjeno na *20 %*.

## Vrstni red dela in commiti

Delo na veji `feature/002-doctor-provision`, en logičen korak na commit:

1. `test: cover change_provision policy` – samo Rego testi (pravilo že obstaja).
2. `feat: add provision change email worker` – predloga + `_templ.go` + test, worker, registracija v `main.go`. Worker je registriran, a ga še nihče ne kliče – samostojen, preverljiv korak.
3. `feat: let admins change a doctor's provision` – `openapi.yml` + `ogen/`, `doctors.go`, `doctors.templ`, `doctor_provision.templ`, `_templ.go`, `main.go` (`riverClient`), Go testi. (OpenAPI in handler skupaj, ker build brez handlerja pade.)
4. `feat: show provision on doctor dashboard` – `dashboard.go`, `dashboard.templ`, `_templ.go`, test.
5. `test: cover provision routes login redirect in hurl` – `tests/hurl/doctors.hurl`.

Pred vsakim commitom:

```
mise exec -- templ generate        # če se je spremenil *.templ
mise run generate                  # če se je spremenil openapi.yml
mise exec -- golangci-lint run ./...
mise exec -- go test ./...
mise run test:policies
```

in ob zagnani aplikaciji `mise run test:hurl`.

## Tveganja

- **CSRF**: obrazec je navaden `POST` brez žetona, kot obrazci v 001; zaščita je odvisna od `SameSite` piškotka seje. Brez spremembe v tem obsegu.
- **Obrazložitev v tabeli `river_job`**: ostane v argumentih opravila do čiščenja River. Gre za poslovni podatek, ki je tako ali tako v `doctor_financials`; ni podatkov pacientov.
- **E-pošta se lahko pošlje dvakrat**, če Mailpit/SMTP sprejme sporočilo, worker pa pade pred koncem (River ponovi). Enako kot pri `ScheduledVideoEmailWorker`; zastavica *sent* bi zahtevala migracijo, zato je izven obsega.
- **Hkratni spremembi**: `FOR UPDATE` ju serializira; vsaka e-pošta opiše svojo spremembo (prejšnja → nova).
- **Sprememba podpisa `NewDoctorsHandler`**: edini klic je v `main.go`; obstoječi testi ne gradijo handlerja.
- **Zgodovina sprememb** se ne hrani (izven obsega): `provision_change_reason` vsebuje samo zadnji razlog.
