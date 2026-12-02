# 003 – MCP strežnik za CyberMedico: naloge

**Specifikacija:** [spec.md](spec.md) · **Načrt:** [plan.md](plan.md)
**Veja:** `feature/003-mcp-server`

Vsaka naloga ima svoje preverjanje. Commit sledi šele, ko so opravljene vse naloge v skupini in je zelena končna kontrola skupine:

```
mise exec -- golangci-lint run ./...
mise exec -- go test ./...
mise run test:policies
```

Pri skupinah z Pythonom še `mcp-server/.venv/bin/python -m pytest mcp-server/tests`.

Migracije, `resources/config/`, `.env*`, `.github/workflows/`, `mise.toml`/`mise.lock`, `go.mod`/`go.sum`/`vendor/` in obstoječa Rego pravila se ne spreminjajo. Ključ `CYBERMEDICO_AGENT_API_KEY` se nikoli ne zapiše v datoteko v repozitoriju.

**Priprava (enkrat, ni v commitu):** v lupini, iz katere teče `mise run develop`:

```sh
export CYBERMEDICO_AGENT_API_KEY="$(openssl rand -hex 32)"
```

---

## Commit 1 – `feat: add agent role policy`

- [x] **T1** Ustvari `authorization/policies_test/agent_test.rego`: lokalni `agent := {"UserID": "", "Role": "agent"}`, seznam treh agentnih operacij, `test_agent_uses_agent_operations` (`every` → dovoljeno).
  *Preveri:* `mise run test:policies` – test pade (pravila še ni).
- [x] **T2** Ustvari `authorization/policies/agent.rego` z `agent_operations` (`agent_list_doctors`, `agent_set_doctor_availability`, `agent_change_doctor_provision`) in `allow`, ko je `input.caller.Role == "agent"`.
  *Preveri:* `mise run test:policies` – T1 zelen.
- [x] **T3** Dodaj `test_admin_cannot_use_agent_operations`, `test_doctor_cannot_use_agent_operations`, `test_anonymous_cannot_use_agent_operations`.
  *Preveri:* `mise run test:policies` zelen.
- [x] **T4** Dodaj `test_agent_cannot_use_admin_pages`: `doctors_form`, `change_provision`, `change_doctor_availability`, `view_dashboard`, `access_riverui` zavrnjeni za `agent`.
  *Preveri:* `mise run test:policies` zelen; `mise exec -- opa check authorization/policies authorization/policies_test` brez napak.
- [x] **T5** Končna kontrola (lint, Go testi, Rego testi), nato commit (`agent.rego`, `agent_test.rego`).

## Commit 2 – `refactor: extract doctor list, availability and provision helpers`

Obnašanje HTML poti iz 001/002 se ne spremeni; obstoječi testi v `doctors_test.go` se ne urejajo.

- [x] **T6** V `doctors_test.go` dodaj tabelarični `TestCheckProvisionChange`: `0`, `100`, `25` veljavni; `-1`, `101` napaka pri `Provision`; razlog `""`, `"   "` → *A reason is required*; 1000 znakov OK, 1001 napaka; razlog se vrne obrezan; obe neveljavni → obe napaki.
  *Preveri:* test se ne prevede (funkcija še ne obstaja).
- [x] **T7** V `doctors.go` dodaj `checkProvisionChange(int, string) (string, provisionErrors)` in ga uporabi v `validateProvisionChange` (ta samo `TrimSpace` + `Atoi`; ob napaki pretvorbe nastavi sporočilo pri `Provision` in vseeno preveri razlog).
  *Preveri:* `go test ./cmd/cybermedico/api/html/ -run 'TestCheckProvisionChange|TestValidateProvisionChange'` zelen.
- [x] **T8** Dodaj `errDoctorNotFound` in `listDoctors` (poizvedba iz `DoctorsForm`); `DoctorsForm` kliče `listDoctors`. `getDoctor` je premaknjen v T22: tu ga še nihče ne kliče in `golangci-lint` (`unused`) bi padel.
  *Preveri:* `go test ./cmd/cybermedico/api/html/` zelen; SQL parametriziran.
- [x] **T9** Dodaj `setDoctorAvailability` (`UPDATE` iz `DoctorAvailabilitySubmit`, `RowsAffected() == 0` → `errDoctorNotFound`); handler preslika `errDoctorNotFound` v obstoječi `404` `HtmlError`.
  *Preveri:* `go vet ./cmd/cybermedico/api/html/` brez napak.
- [x] **T10** Dodaj `loadProvision` (poizvedba iz `DoctorProvisionForm`) in `saveProvisionChange` (transakcija iz `DoctorProvisionSubmit`: `FOR UPDATE OF f`, `UPDATE`, `InsertTx(DoctorProvisionEmailArgs, MaxAttempts: 5)`, `Commit`, `defer` rollback). `DoctorProvisionForm` kliče `loadProvision`; `DoctorProvisionSubmit`: `IsAllowed` → `validateProvisionChange` → ob napakah `loadProvision` + obrazec → sicer `saveProvisionChange` → `303`.
  *Preveri:* `mise exec -- go build ./...` uspe; pregled kode: `UPDATE` in `InsertTx` samo v `saveProvisionChange`, v isti transakciji; vse napake ovite.
- [x] **T11** Ročni dim test (`mise run develop`, admin + TOTP): `/doctors` prikaže zdravnike; *Mark unavailable/available* deluje; obrazec provizije z `101` vrne napako; `25` + razlog → `/doctors` s *25 %*, e-pošta v Mailpitu. Stanje vrni (*20 %*, razpoložljivost kot v seedu).
- [x] **T12** Končna kontrola (lint, Go testi, Rego testi, `mise run test:hurl`), nato commit (`doctors.go`, `doctors_test.go`).

## Commit 3 – `feat: authenticate agents with an API key`

- [x] **T13** V `openapi.yml` dodaj `securitySchemes.agentApiKey` (`apiKey`, `header`, `X-API-Key`) in sheme `AgentDoctor` (`provision` `nullable`), `AgentAvailabilityRequest`, `AgentProvisionRequest` (`provision: integer` brez meja, `reason: string`, obe obvezni).
  *Preveri:* `mise run generate` uspe; v `ogen/oas_security_gen.go` je `HandleAgentApiKey`.
- [x] **T14** Dodaj poti `GET /api/agent/doctors` (`agent_list_doctors`), `POST /api/agent/doctors/{id}/availability` (`agent_set_doctor_availability`), `POST /api/agent/doctors/{id}/provision` (`agent_change_doctor_provision`): samo `security: - agentApiKey: []`, telo `application/json`, odgovori `200`, `400`, `401`, `403`, `404`, `500` (vsi napačni z `ErrorResponse`, brez HTML `default`).
  *Preveri:* `mise run generate` uspe; `go build ./...` pade zaradi manjkajočih metod – pričakovano.
- [x] **T15** V `auth_test.go` napiši tabelarični `TestCheckAgentAPIKey` (pravi ključ ✓; napačen, prazen, predpona, daljši, druge velike črke ✗; nastavljen `""` ali 31 znakov ✗ tudi ob enakem vnosu).
  *Preveri:* test se ne prevede.
- [x] **T16** V `auth.go` implementiraj `MinAgentAPIKeyLength` (izvožena, uporabi jo tudi `main.go`), `checkAgentAPIKey` (SHA-256 + `subtle.ConstantTimeCompare`), polje `agentAPIKey` v `AuthService`, `NewAuthService(db, authorizer, agentAPIKey)`.
  *Preveri:* `go test ./cmd/cybermedico/api/html/ -run TestCheckAgentAPIKey` zelen.
- [x] **T17** Dodaj `withAgentCaller`/`isAgentCaller`, `callerFromContext` in ga uporabi v `IsAllowed`; `HandleAgentApiKey` na `AuthHandler` (napaka → `errAgentKeyInvalid`, uspeh → kontekst z agentom; ključ nikoli v logu). Test `TestCallerFromContext`: agentni kontekst → `Role: "agent"`, `UserID: ""` brez dostopa do seje.
  *Preveri:* `go test ./cmd/cybermedico/api/html/ -run TestCallerFromContext` zelen.
- [x] **T18** V `main.go` preberi `CYBERMEDICO_AGENT_API_KEY`; prekratek/prazen → `Warn` (brez vrednosti) in `""`; podaj v `NewAuthService`.
  *Preveri:* `go vet ./cmd/cybermedico/` brez napak razen manjkajočih handlerjev.
- [x] **T19** V `errors/errors_test.go` napiši `TestAgentErrorHandler` (`httptest`): security napaka na `/api/agent/doctors` → `401`, `Content-Type: application/json`, `{"error": ...}`; ista napaka na `/dashboard` → `303` `/auth/login`; `DecodeRequestError` na agentni poti → `400` JSON; `errors.New("db down")` → `500` brez besedila *db down* v telesu.
  *Preveri:* test se ne prevede ali pade.
- [x] **T20** V `errors.go` dodaj `agentAPIPrefix`, `agentError(err) (int, string)`, `writeJSONError` in vejo v `ErrorHandler` pred obstoječo logiko.
  *Preveri:* `go test ./cmd/cybermedico/api/errors/` zelen.
- [x] **T21** V `agent_doctors_test.go` napiši `TestToAgentDoctor` (vsa polja; `Provision nil` → `null` v JSON) in `TestProvisionErrorMessage` (ena napaka, obe napaki ločeni z `; `).
  *Preveri:* test se ne prevede.
- [x] **T22** V `doctors.go` dodaj `getDoctor` (poizvedba iz `listDoctors` z `WHERE p.id = @id`, `ErrNoRows` → `errDoctorNotFound`). Ustvari `agent_doctors.go`: `toAgentDoctor`, `provisionErrorMessage`, `AgentListDoctors`, `AgentSetDoctorAvailability`, `AgentChangeDoctorProvision` po načrtu (najprej `IsAllowed` → `403`; validacija `checkProvisionChange` → `400`; `errDoctorNotFound` → `404`; uspeh → `getDoctor` → `200`; `Cache-Control: no-store`).
  *Preveri:* `mise exec -- go build ./...` uspe; `go test ./cmd/cybermedico/api/html/` zelen.
- [x] **T23** Ročni test s `curl` (app teče z izvoženim ključem):
  - brez glave in z `X-API-Key: wrong` → `401` JSON;
  - `GET /api/agent/doctors` s pravim ključem → `200`, JSON seznam 4 zdravnikov s provizijo;
  - `POST .../provision` z `{"provision":101,"reason":"x"}` → `400` JSON; z `{"provision":"x"}` → `400`;
  - naključen UUID → `404`; `POST .../availability` `{"available":false}` → `200` z `available:false`, nato nazaj `true`;
  - piškotek seje admina brez ključa na `/api/agent/doctors` → `401`; s ključem na `/doctors` → `303` (agent ne dobi HTML strani).
  Stanje vrni na seed.
- [x] **T24** Končna kontrola (lint, Go testi, Rego testi, `mise run test:hurl`), nato commit (`openapi.yml`, `ogen/`, `auth.go`, `auth_test.go`, `errors.go`, `errors_test.go`, `main.go`, `agent_doctors.go`, `agent_doctors_test.go`).

## Commit 4 – `test: cover agent API key in hurl`

- [x] **T25** Ustvari `tests/hurl/agent.hurl` s komentarji: `GET {{host}}/api/agent/doctors` brez glave → `HTTP 401`, `header "Content-Type" contains "application/json"`, `jsonpath "$.error" exists`.
  *Preveri:* `mise run test:hurl` zelen.
- [x] **T26** Dodaj primera: isti `GET` z `X-API-Key: wrong-key` → `401`; `POST {{host}}/api/agent/doctors/22222222-2222-2222-2222-222222222221/availability` z JSON `{"available": false}` brez ključa → `401`.
  *Preveri:* `mise run test:hurl` zelen tako z nastavljenim kot nenastavljenim `CYBERMEDICO_AGENT_API_KEY`; zdravnik ostane razpoložljiv.
- [x] **T27** Končna kontrola (lint, Go testi, Rego testi, `mise run test:hurl`), nato commit.

## Commit 5 – `feat: add CyberMedico MCP server`

- [x] **T28** `.gitignore`: dodaj `mcp-server/.venv/`, `__pycache__/`, `.pytest_cache/`. Ustvari venv: `python3.14 -m venv mcp-server/.venv`.
  *Preveri:* `git status` ne prikaže `.venv`.
- [x] **T29** Ustvari `mcp-server/requirements.txt` (`mcp`, `httpx`, `pydantic`, `pytest`), namesti `mcp-server/.venv/bin/pip install -r mcp-server/requirements.txt` in zapiši točne nameščene različice (`==`).
  *Preveri:* `mcp-server/.venv/bin/python -c "import mcp, httpx, pydantic"` uspe.
- [x] **T30** Ustvari `mcp-server/client.py`: `ConfigError`, `BackendError`, `load_config()`, `CyberMedicoClient` (`httpx.AsyncClient`, glava `X-API-Key`, timeout 10 s, neobvezen `transport`), metode za tri poti, preslikava `{"error"}` v `BackendError`.
  *Preveri:* `python -c "import client"` iz `mcp-server/` uspe.
- [x] **T31** Ustvari `mcp-server/server.py`: `MCPServer("cybermedico")` (FastMCP v `mcp` 2.x), `get_client()`, orodja `list_doctors`, `set_doctor_availability`, `change_doctor_provision` z `Annotated` + `Field`/`StringConstraints` in docstringi; napake → `ToolError`; vir `cybermedico://data-model` iz `docs/03-podatkovni-model.md`; `mcp.run()` (stdio).
  *Preveri:* `mcp-server/.venv/bin/python mcp-server/server.py` se zažene in čaka na stdio (prekini s Ctrl+C).
- [x] **T32** Napiši `mcp-server/tests/test_tools.py` (`pytest.mark.anyio`, `httpx.MockTransport`, `monkeypatch` za `get_client` in okolje) s primeri iz tabele v načrtu: neveljavne vrednosti (`101`, `-1`, `12.5`, `"25"`, prazen/presledki/1001 znakov razlog, `doctor_id="abc"`) → `ToolError` in 0 zahtevkov; veljaven vhod → en pravilen zahtevek z glavo in telesom; filter `available`; backend `400` → `ToolError` s sporočilom; manjkajoč ključ; `list_tools()` vsebuje opise in `minimum`/`maximum`.
  *Preveri:* `mcp-server/.venv/bin/python -m pytest mcp-server/tests -v` zelen.
- [ ] **T33** Ročni test z MCP Inspector ali kratkim skriptom prek stdio proti zagnani aplikaciji: `list_doctors` vrne 4 zdravnike, `change_doctor_provision` s `101` zavrnjen brez zahtevka v logu aplikacije.
  *Stanje:* stdio seja z lažnim ključem opravljena (strežnik `cybermedico`, 3 orodja, vir, `101` → napaka validacije, `list_doctors` → `401` iz backenda). Klic s pravim ključem (4 zdravniki) se preveri v T36, ko Claude Code teče z nastavljenima spremenljivkama.
- [x] **T34** Končna kontrola (lint, Go testi, Rego testi, pytest), `git grep -F "$CYBERMEDICO_AGENT_API_KEY"` prazen, nato commit (`mcp-server/` brez `.venv`, `.gitignore`).

## Commit 6 – `chore: register CyberMedico MCP server`

- [x] **T35** V `.mcp.json` dodaj strežnik `cybermedico` (`stdio`, `mcp-server/.venv/bin/python`, `mcp-server/server.py`, `env` s `${CYBERMEDICO_API_URL}` in `${CYBERMEDICO_API_KEY}`); `github` ostane nespremenjen.
  *Preveri:* `python3 -m json.tool .mcp.json` uspe; v datoteki ni dejanske vrednosti ključa.
- [ ] **T36** V lupini izvozi `CYBERMEDICO_API_URL=http://localhost:8080` in `CYBERMEDICO_API_KEY` (= agentni ključ), zaženi `claude` v korenu repozitorija.
  *Preveri:* `/mcp` prikaže `cybermedico` kot povezan s tremi orodji in virom.
  *Stanje:* ostane za konec – Claude Code je treba znova zagnati v lupini z nastavljenima spremenljivkama. Zagon strežnika z relativnima potema iz `.mcp.json` je preverjen prek stdio (3 orodja, vir).
- [x] **T37** Končna kontrola (lint, Go testi, Rego testi, pytest), nato commit (`.mcp.json`).

## Commit 7 – `docs: describe MCP server` in `docs: add agent demo to MCP server README`

README brez demo razdelka je commitan prej (T38); T39–T41 zahtevajo Claude Code z nastavljenima `CYBERMEDICO_API_URL` in `CYBERMEDICO_API_KEY`, zato gredo v ločen commit `docs: add agent demo to MCP server README`.

- [x] **T38** Napiši `mcp-server/README.md`: namen, predpogoji (Python 3.14, zagnan backend), namestitev venv + `requirements.txt`, generiranje ključa (`openssl rand -hex 32`) in nastavitev lokalno (`export` pred `mise run develop`) ter na Renderju (*Environment Variables*), okoljske spremenljivke MCP strežnika, registracija v `.mcp.json`, opis orodij (argumenti, meje, stranski učinki – e-pošta), vir `cybermedico://data-model`, zagon testov, odpravljanje težav (`401`, strežnik se ne zažene → absolutna pot).
  *Preveri:* README ne vsebuje vrednosti ključa; ukazi iz README delujejo na čistem venv.
- [ ] **T39** Demo (aplikacija lokalno, Mailpit): v Claude Code agentu daj nalogo, npr. *»Find the cardiologist in CyberMedico, mark them unavailable, then set their provision to 25 % with the reason ›new contract terms‹ and show me the updated doctor.«* Agent mora uporabiti vsaj dve orodji (`list_doctors` → `set_doctor_availability` → `change_doctor_provision`).
  *Preveri:* v prepisu so vsaj 2 klica orodij; `/doctors` prikaže spremembe; v Mailpitu je e-pošta o spremembi provizije.
- [ ] **T40** V README dodaj razdelek *Demo* z nalogo, zaporedjem klicev orodij in skrajšanim prepisom/posnetkom zaslona (brez ključa in brez vsebine piškotkov/glav). Stanje vrni na seed (razpoložljiv, *20 %*); v povzetku za uporabnika navedi, kaj je ostalo drugače (e-pošta v Mailpitu, `provision_change_reason`).
- [ ] **T41** Končna kontrola (lint, Go testi, Rego testi, pytest, `mise run test:hurl`), `git grep -F "$CYBERMEDICO_AGENT_API_KEY"` prazen, nato commit (`mcp-server/README.md`).

## Končno preverjanje (po vseh commitih)

- [ ] **T42** Brez ključa in z napačnim ključem vse tri agentne poti vrnejo `401` JSON.
- [ ] **T43** Z veljavnim ključem `GET /api/agent/doctors` vrne JSON seznam.
- [ ] **T44** `provision: 101` → backend `400` JSON; MCP orodje zavrne že pred klicem (pytest + ročno).
- [ ] **T45** Agent v Claude Code je opravil nalogo z ≥ 2 klicema orodij (T39).
- [ ] **T46** `git grep -F "$CYBERMEDICO_AGENT_API_KEY"` in `git log -p | grep -F "$CYBERMEDICO_AGENT_API_KEY"` sta prazna; `.venv` ni v gitu.
- [ ] **T47** HTML poti iz 001/002 delujejo nespremenjeno (`mise run test:hurl`, ročno `/doctors` kot admin); stanje vrnjeno na seed.
