# 003 – MCP strežnik za CyberMedico: tehnični načrt

**Specifikacija:** [spec.md](spec.md)
**Status:** načrt (koda še ni spremenjena)

## Povzetek pristopa

Dva dela:

1. **Backend (Go)** dobi majhen JSON vmesnik pod `/api/agent/` za kodirnega agenta. Avtentikacija je nova varnostna shema `agentApiKey` (glava `X-API-Key`), ki jo obdela **obstoječi** ogen security handler (`AuthHandler`). Veljaven ključ v kontekst zapiše klicatelja z vlogo `agent`; `AuthService.IsAllowed` ga preda OPA kot vsako drugo vlogo, Rego pa agentne operacije dovoli samo vlogi `agent`. Branje seznama, sprememba razpoložljivosti in sprememba provizije uporabljajo **isto kodo** kot HTML poti iz 001 in 002 (izločene pomožne funkcije v `doctors.go`), zato ostaneta validacija in e-pošta ob spremembi provizije enaki.
2. **MCP strežnik (Python)** v `mcp-server/`: `MCPServer` iz uradnega SDK `mcp` 2.x (v 2.x preimenovan FastMCP; `mcp.server.fastmcp` ne obstaja več, odločitev uporabnika ob implementaciji) s tremi orodji in enim virom, HTTP klici z `httpx`, validacija argumentov s pydantic (`Annotated[..., Field(...)]`), tako da neveljaven vhod zavrne že SDK, preden gre zahtevek na backend. Poverilnice samo iz okoljskih spremenljivk.

Odločitve:

- **Agentne poti so metode na obstoječem `DoctorsHandler`** (nova datoteka `agent_doctors.go`), ne nov handler: potrebujejo iste odvisnosti (`authService`, `db`, `riverClient`), v `main.go` ni treba dodajati novega handlerja v `ogen.NewServer`.
- **Ločene operacije za agenta** (`agent_list_doctors`, `agent_set_doctor_availability`, `agent_change_doctor_provision`), ne razširitev obstoječih `change_provision` / `change_doctor_availability` na vlogo `agent`. Tako agent ne dobi dostopa do HTML strani za admina, admin pa ne do agentnih poti; pravice se vidijo v enem Rego pravilu.
- **Agentne poti imajo samo shemo `agentApiKey`**, ne tudi `sessionCookie`. Piškotek seje jih ne odpre (tudi Rego bi zavrnil vlogo `admin`).
- **Ključ v `AuthService`, preverjanje v `AuthHandler.HandleAgentApiKey`**: ogen ob drugi varnostni shemi v vmesnik `SecurityHandler` doda metodo `HandleAgentApiKey`; `AuthHandler` je že security handler (`HandleSessionCookie`), zato ga samo razširimo. Ključ se prebere iz `CYBERMEDICO_AGENT_API_KEY` v `main.go` in se preda v `NewAuthService`.
- **Primerjava v konstantnem času** prek `crypto/subtle.ConstantTimeCompare` na SHA-256 povzetkih obeh vrednosti (enaka dolžina, zato dolžina ključa ne pušča prek časa). Prazen ali prekratek (< 32 znakov) nastavljen ključ pomeni, da so agentne poti **onemogočene** (vsak klic `401`), ob zagonu pa se izpiše opozorilo (brez vrednosti ključa).
- **JSON napake na dveh mestih**:
  - pričakovane napake handlerja (`400` validacija, `403` Rego, `404` ni zdravnika) so tipizirani odgovori v `openapi.yml` z obstoječo shemo `ErrorResponse` (enako kot `/api/video/{id}/ice`);
  - napake, ki nastanejo **pred** handlerjem (manjkajoč/napačen ključ → `401`, neberljivo telo ali UUID → `400`) in `500`, obdela `errors.ErrorHandler`: za poti s predpono `/api/agent/` vrne `{"error": "..."}` z `Content-Type: application/json` namesto preusmeritve na `/auth/login` oz. HTML strani napake.
- **`provision` je v JSON shemi `integer`** brez `minimum`/`maximum`: tip preveri ogen (`12.5`, `"abc"` → `400`), meje 0–100 in razlog pa ista koda kot v 002 (`400` z istim sporočilom, kot ga vidi admin v obrazcu). Tako je pravilo validacije na enem mestu.
- **Filter `available` v orodju `list_doctors` je na strani MCP strežnika**: seznam ima 4 zdravnike, backend ostane brez dodatnega parametra.
- **Vir `cybermedico://data-model`** ob klicu prebere `docs/03-podatkovni-model.md` (pot relativno na `mcp-server/`), da opis ne obstaja v dveh kopijah.
- **Okoljske spremenljivke**: `godotenv.Load` ne prepiše že nastavljenih spremenljivk, zato ključ, izvožen v lupini pred `mise run develop`, pride do aplikacije brez spremembe `compose.env` ali `mise.toml`.

## Datoteke, ki se spremenijo

| Datoteka | Sprememba |
|---|---|
| `authorization/policies/agent.rego` | **novo** pravilo za tri agentne operacije (samo `agent`) |
| `authorization/policies_test/agent_test.rego` | **novi** testi |
| `cmd/cybermedico/openapi.yml` | shema `agentApiKey`, sheme `AgentDoctor`, `AgentAvailabilityRequest`, `AgentProvisionRequest`, tri poti pod `/api/agent/` |
| `cmd/cybermedico/ogen/*` | **samo** z `mise run generate` |
| `cmd/cybermedico/api/html/auth.go` | `NewAuthService(db, authorizer, agentAPIKey)`, `checkAgentAPIKey`, `HandleAgentApiKey`, kontekst klicatelja `agent`, `IsAllowed` prek `callerFromContext` |
| `cmd/cybermedico/api/html/auth_test.go` | **nov**: tabelarični test ključa in klicatelja iz konteksta |
| `cmd/cybermedico/api/html/doctors.go` | izločene `listDoctors`, `getDoctor` (v commitu 3), `setDoctorAvailability`, `loadProvision`, `saveProvisionChange`, `checkProvisionChange`; HTML handlerji jih kličejo (obnašanje nespremenjeno) |
| `cmd/cybermedico/api/html/agent_doctors.go` | **nov**: `AgentListDoctors`, `AgentSetDoctorAvailability`, `AgentChangeDoctorProvision`, `toAgentDoctor` |
| `cmd/cybermedico/api/html/doctors_test.go` | testi za `checkProvisionChange`; obstoječi testi ostanejo nespremenjeni in zeleni |
| `cmd/cybermedico/api/html/agent_doctors_test.go` | **nov**: pretvorba v JSON obliko, sporočilo validacije |
| `cmd/cybermedico/api/errors/errors.go` | veja za `/api/agent/` → JSON |
| `cmd/cybermedico/api/errors/errors_test.go` | **nov**: JSON 401/400/500 za agentne poti, preusmeritev za ostale ostane |
| `cmd/cybermedico/main.go` | `os.Getenv("CYBERMEDICO_AGENT_API_KEY")` → `NewAuthService`, opozorilo, če ni nastavljen |
| `tests/hurl/agent.hurl` | **nov**: brez ključa / z napačnim ključem `401` JSON |
| `mcp-server/server.py` | **nov**: FastMCP strežnik, orodja, vir |
| `mcp-server/client.py` | **nov**: `httpx` odjemalec, branje okolja, preslikava napak |
| `mcp-server/requirements.txt` | **nov**: `mcp`, `httpx`, `pydantic`, `pytest` (točne različice) |
| `mcp-server/tests/test_tools.py` | **nov**: pytest testi validacije brez pravega backenda |
| `mcp-server/README.md` | **nov**: namestitev, zagon, orodja, vir, ključ, demo |
| `.mcp.json` | strežnik `cybermedico` (dovoljeno v nalogi) |
| `.gitignore` | `mcp-server/.venv/`, `__pycache__/`, `.pytest_cache/` |

**Ne spreminjam:** migracij, `resources/config/` (tudi ne `compose.env`), `.env*`, `.github/workflows/`, `mise.toml`/`mise.lock`, `go.mod`/`go.sum`/`vendor/` (`crypto/subtle`, `crypto/sha256`, `encoding/json` so v standardni knjižnici), obstoječih Rego pravil. Nova migracija ni potrebna (`doctor_profile.available`, `doctor_financials.provision` že obstajata).

## Ključ `CYBERMEDICO_AGENT_API_KEY`

Ključ **ni v nobeni datoteki repozitorija** (ne v `resources/config`, ne v `.env`, ne v `.mcp.json`, ne v README – tam so samo ukazi).

Generiranje (64 hex znakov = 256 bitov):

```sh
openssl rand -hex 32
```

Lokalno, v isti lupini pred zagonom:

```sh
export CYBERMEDICO_AGENT_API_KEY="$(openssl rand -hex 32)"
mise run develop
```

Za MCP strežnik (lupina, iz katere se zažene `claude`):

```sh
export CYBERMEDICO_API_URL=http://localhost:8080
export CYBERMEDICO_API_KEY="<ista vrednost kot CYBERMEDICO_AGENT_API_KEY>"
claude
```

Render: *Environment → Environment Variables* storitve → `CYBERMEDICO_AGENT_API_KEY` (nova vrednost, drugačna od lokalne). Če spremenljivka ni nastavljena, so agentne poti v produkciji izklopljene (`401`).

## OpenAPI

```yaml
components:
  securitySchemes:
    agentApiKey:
      type: apiKey
      in: header
      name: X-API-Key
  schemas:
    AgentDoctor:
      type: object
      required: [id, name, specialization, workplace, available, provision]
      properties:
        id:             { type: string, format: uuid }
        name:           { type: string }
        specialization: { type: string }
        workplace:      { type: string }
        available:      { type: boolean }
        provision:
          type: integer
          nullable: true          # zdravnik brez doctor_financials
    AgentAvailabilityRequest:
      type: object
      required: [available]
      properties:
        available: { type: boolean }
    AgentProvisionRequest:
      type: object
      required: [provision, reason]
      properties:
        provision: { type: integer }   # meje preveri handler (koda iz 002)
        reason:    { type: string }
```

Poti (vse `security: - agentApiKey: []`):

| Pot | `operationId` → metoda | Odgovori |
|---|---|---|
| `GET /api/agent/doctors` | `agent_list_doctors` → `AgentListDoctors` | `200` `array` `AgentDoctor`, `401`, `403`, `500` |
| `POST /api/agent/doctors/{id}/availability` | `agent_set_doctor_availability` → `AgentSetDoctorAvailability` | `200` `AgentDoctor`, `400`, `401`, `403`, `404`, `500` |
| `POST /api/agent/doctors/{id}/provision` | `agent_change_doctor_provision` → `AgentChangeDoctorProvision` | `200` `AgentDoctor`, `400`, `401`, `403`, `404`, `500` |

- Telo `application/json`; `{id}` je `$ref: "#/components/parameters/UUID"`.
- Vsi `4xx` in `500` z `ErrorResponse` (`{"error": string}`) prek skupnih odgovorov `AgentBadRequest`, `AgentUnauthorized`, `AgentForbidden`, `AgentNotFound`, `AgentInternalError`; brez HTML `default` (ogen kljub skupnim odgovorom ustvari tipe po operacijah, npr. `AgentChangeDoctorProvisionBadRequest`). `401` je dokumentiran, vrne pa ga `ErrorHandler` (security napaka ogen).
- Uspešen POST vrne posodobljenega zdravnika, da agent vidi rezultat brez dodatnega klica.

## Avtentikacija – `auth.go`

```go
// MinAgentAPIKeyLength: a shorter configured key leaves the agent API disabled.
// Exported, because main.go uses it for the startup warning.
const MinAgentAPIKeyLength = 32

type AuthService struct {
	SessionManager *scs.SessionManager
	authorizer     authorization.Authorizer
	agentAPIKey    string // empty: agent API disabled
}

func NewAuthService(db *pgxpool.Pool, authorizer authorization.Authorizer, agentAPIKey string) (*AuthService, error)

// checkAgentAPIKey reports whether provided matches the configured key. It
// compares SHA-256 digests in constant time and refuses everything when no
// usable key is configured.
func checkAgentAPIKey(configured, provided string) bool

type agentCallerKey struct{}

func withAgentCaller(ctx context.Context) context.Context
func isAgentCaller(ctx context.Context) bool

// HandleAgentApiKey lets a caller with the agent key in X-API-Key through as
// the "agent" role. Anything else is a security error: 401 JSON.
func (h AuthHandler) HandleAgentApiKey(ctx context.Context, operationName api.OperationName, t api.AgentApiKey) (context.Context, error)

// callerFromContext: the agent role when the security handler set it,
// otherwise the user from the session.
func (as *AuthService) callerFromContext(ctx context.Context) authorization.Caller
```

- `IsAllowed` kliče `callerFromContext` → `authorizer.IsAllowed`; za seje se nič ne spremeni.
- `HandleAgentApiKey`: `checkAgentAPIKey(h.AuthService.agentAPIKey, t.APIKey)`; `false` → `errAgentKeyInvalid` (ogen ga ovije v `SecurityError`); `true` → `withAgentCaller(ctx)`. Ključ se nikoli ne logira.
- Klicatelj `agent` ima `UserID: ""`; Rego zanj ne preverja lastništva.
- `main.go`: `agentKey := os.Getenv("CYBERMEDICO_AGENT_API_KEY")`; če je krajši od `html.MinAgentAPIKeyLength`, `log.Logger.Warn("agent API disabled: CYBERMEDICO_AGENT_API_KEY is not set or too short")` in v `NewAuthService` gre `""`.

## Avtorizacija (Rego) – `authorization/policies/agent.rego`

```rego
package policies

agent_operations := [
	"agent_list_doctors",
	"agent_set_doctor_availability",
	"agent_change_doctor_provision",
]

allow if {
	input.operation_id in agent_operations
	input.caller.Role == "agent"
}
```

Testi v `agent_test.rego` (pomožna vrednost `agent := {"UserID": "", "Role": "agent"}` lokalno v datoteki):

- `test_agent_uses_agent_operations` – `every` operacija dovoljena za `agent`;
- `test_admin_cannot_use_agent_operations`, `test_doctor_cannot_use_agent_operations`, `test_anonymous_cannot_use_agent_operations`;
- `test_agent_cannot_use_admin_pages` – `doctors_form`, `change_provision`, `change_doctor_availability`, `view_dashboard`, `access_riverui` zavrnjeni za `agent`.

Obstoječa pravila vse preverjajo s `Role == "admin"`/`"doctor"`, zato vloga `agent` nikjer drugje ne dobi dostopa (preveri zadnji test).

## Ponovna uporaba kode iz 001 in 002 – `doctors.go`

Refaktor brez spremembe obnašanja HTML poti; obstoječi testi (`TestValidateProvisionChange`, `TestFormatProvision`, testi izrisa) morajo ostati zeleni **brez sprememb**.

```go
// errDoctorNotFound: unknown doctor, or (for provision) one without financial details.
var errDoctorNotFound = errors.New("doctor not found")

// listDoctors: the query from DoctorsForm (LEFT JOIN doctor_financials).
func (h DoctorsHandler) listDoctors(ctx context.Context) ([]DoctorRow, error)

// getDoctor: one row of the same query, errDoctorNotFound when missing.
func (h DoctorsHandler) getDoctor(ctx context.Context, id string) (DoctorRow, error)

// setDoctorAvailability: the UPDATE from DoctorAvailabilitySubmit.
func (h DoctorsHandler) setDoctorAvailability(ctx context.Context, id string, available bool) error

// checkProvisionChange validates already parsed values: 0–100, reason trimmed,
// required, at most maxProvisionReasonLength characters.
func checkProvisionChange(provision int, reason string) (string, provisionErrors)

// loadProvision: doctor's name and current provision (DoctorProvisionForm).
func (h DoctorsHandler) loadProvision(ctx context.Context, id string) (name string, provision int, err error)

// saveProvisionChange: transaction from DoctorProvisionSubmit — SELECT … FOR
// UPDATE OF f, UPDATE doctor_financials, InsertTx(DoctorProvisionEmailArgs),
// Commit. errDoctorNotFound when there is no doctor_financials row.
func (h DoctorsHandler) saveProvisionChange(ctx context.Context, id string, provision int, reason string) error
```

- `validateProvisionChange(string, string)` naredi samo `TrimSpace` + `Atoi` in nato pokliče `checkProvisionChange`; ob napaki pretvorbe ostane sporočilo *Provision must be a whole number between 0 and 100*, razlog se še vedno preveri (obe napaki hkrati).
- `DoctorProvisionSubmit`: `IsAllowed` → `validateProvisionChange` → ob napakah `loadProvision` (404 ob `errDoctorNotFound`) in izris obrazca → sicer `saveProvisionChange` → `303`. Edina razlika: neveljaven vnos ne odpre transakcije z zaklepanjem (ni potrebna, nič se ne piše).
- `DoctorsForm`, `DoctorAvailabilitySubmit`, `DoctorProvisionForm` kličejo pomožne funkcije in `errDoctorNotFound` preslikajo v obstoječe `HtmlError` (`errProvisionDoctorNotFound` ipd.).

## Handlerji – `agent_doctors.go`

```go
func toAgentDoctor(d DoctorRow) api.AgentDoctor // Provision nil → NilInt null
func provisionErrorMessage(errs provisionErrors) string // "msg1; msg2"

func (h DoctorsHandler) AgentListDoctors(ctx) (api.AgentListDoctorsRes, error)
func (h DoctorsHandler) AgentSetDoctorAvailability(ctx, req *api.AgentAvailabilityRequest, params) (api.AgentSetDoctorAvailabilityRes, error)
func (h DoctorsHandler) AgentChangeDoctorProvision(ctx, req *api.AgentProvisionRequest, params) (api.AgentChangeDoctorProvisionRes, error)
```

Vsak handler:

1. `IsAllowed(ctx, "<agent_operacija>", authorization.Target{})` **najprej**; `false` → tipiziran `403` `{"error": "forbidden"}`.
2. Provizija: `checkProvisionChange(req.Provision, req.Reason)`; napake → `400` z `provisionErrorMessage` (ista besedila kot v obrazcu).
3. Klic skupne funkcije; `errDoctorNotFound` → `404` `{"error": "doctor not found"}`; druge napake ovite → `ErrorHandler` → `500` JSON.
4. Uspeh: `getDoctor` → `200` `AgentDoctor` (seznam: `[]AgentDoctor`).
5. `Cache-Control: no-store` (kot pri ICE).

E-pošta zdravniku ob spremembi provizije gre prek istega `saveProvisionChange` → isti `DoctorProvisionEmailWorker`. `provision_change_reason` hrani razlog, ki ga je podal agent.

## Napake – `errors.go`

```go
const agentAPIPrefix = "/api/agent/"

// agentError picks the status and message for an error on the agent API.
func agentError(err error) (int, string)
```

- `ErrSecurityRequirementIsNotSatisfied` ali `*ogenerrors.SecurityError` → `401`, *missing or invalid API key*;
- `DecodeParamsError` / `DecodeRequestError` → `400`, *invalid request*;
- `HtmlError` s kodo → ta koda in `Msg`;
- ostalo → `500`, *internal error* (podrobnosti samo v logu).

`ErrorHandler`: če `strings.HasPrefix(r.URL.Path, agentAPIPrefix)` → log + `writeJSONError(w, code, msg)` (`Content-Type: application/json`, `json.NewEncoder`) in `return`; sicer obstoječa pot (preusmeritev / HTML) brez spremembe.

## MCP strežnik – `mcp-server/`

```
mcp-server/
  server.py          MCPServer("cybermedico"), orodja, vir, mcp.run() (stdio)
  client.py          CyberMedicoClient (httpx), BackendError, config iz okolja
  requirements.txt   mcp==2.3.0, httpx==0.29.0, pydantic==2.14.4, pytest==9.2.0
  pytest.ini         pythonpath = . (server.py, client.py niso paket)
  tests/
    test_tools.py
  README.md
  .venv/             ni v gitu
```

### `client.py`

- `load_config()` prebere `CYBERMEDICO_API_URL` in `CYBERMEDICO_API_KEY`; manjkajoča → `ConfigError` s sporočilom, katera spremenljivka manjka (brez izpisa vrednosti).
- `CyberMedicoClient(base_url, api_key, transport=None)`: `httpx.AsyncClient(base_url=..., headers={"X-API-Key": ...}, timeout=10)`; `transport` omogoča `httpx.MockTransport` v testih.
- Metode `list_doctors()`, `set_availability(doctor_id, available)`, `change_provision(doctor_id, provision, reason)`.
- Odgovor `4xx/5xx` → `BackendError(status, error)` iz JSON `{"error"}`; omrežna napaka → `BackendError` z razumljivim besedilom.

### `server.py` – orodja

```python
DoctorId = Annotated[UUID, Field(description="Doctor ID from list_doctors")]

@mcp.tool()
async def list_doctors(
    available: Annotated[bool | None, Field(description="Only available (true) or unavailable (false) doctors; omit for all")] = None,
) -> list[dict]

@mcp.tool()
async def set_doctor_availability(
    doctor_id: DoctorId,
    available: Annotated[bool, Field(description="Whether the doctor takes new consultations")],
) -> dict

@mcp.tool()
async def change_doctor_provision(
    doctor_id: DoctorId,
    provision: Annotated[int, Field(ge=0, le=100, strict=True, description="New provision in percent, whole number 0–100")],
    reason: Annotated[str, StringConstraints(strip_whitespace=True, min_length=1, max_length=1000), Field(description="Why the provision changes; emailed to the doctor")],
) -> dict
```

- Vsako orodje ima docstring (namen, kdaj ga uporabiti, stranski učinki: *changes data*, *emails the doctor*), ki ga SDK pokaže agentu.
- Meje so enake kot v backendu (0–100, 1–1000 znakov), zato `101` ali prazen razlog zavrne že SDK (`ToolError`), backend pa še enkrat (obramba v globino).
- `BackendError` / `ConfigError` → `ToolError` z jasnim sporočilom (npr. *CyberMedico returned 404: doctor not found*), da agent ve, kaj popraviti.
- Odjemalec se ustvari prek `get_client()`, ki ga testi zamenjajo (`monkeypatch`).

### Vir

```python
@mcp.resource("cybermedico://data-model", mime_type="text/markdown", description="CyberMedico data model (tables, fields, relations)")
def data_model() -> str  # vsebina docs/03-podatkovni-model.md
```

### `requirements.txt`

`mcp`, `httpx`, `pydantic`, `pytest` – točne različice (`==`) se določijo ob namestitvi v venv s Python 3.14 (zadnje stabilne, ki podpirajo 3.14). `anyio` (odvisnost `mcp`) prinese pytest vtičnik za `async` teste.

### Testi – `tests/test_tools.py` (brez pravega backenda)

Klici gredo prek `await mcp.call_tool(name, args)`, da se preveri **validacija SDK**; `get_client` vrne `CyberMedicoClient` z `httpx.MockTransport`, ki beleži zahtevke in vrne pripravljen JSON.

| Primer | Pričakovano |
|---|---|
| `change_doctor_provision` s `provision=101`, `-1`, `12.5`, `"25"` | `ToolError`, **0 zahtevkov** na transport |
| prazen ali samo-presledkovni `reason`, 1001 znakov | `ToolError`, 0 zahtevkov |
| neveljaven `doctor_id` (`"abc"`) | `ToolError`, 0 zahtevkov |
| veljaven vhod | en `POST /api/agent/doctors/{id}/provision` z glavo `X-API-Key` in telesom `{"provision": 25, "reason": "..."}` |
| `list_doctors(available=True)` | vrne samo razpoložljive iz lažnega odgovora |
| backend vrne `400 {"error": "..."}` | `ToolError` s tem sporočilom |
| manjkajoč `CYBERMEDICO_API_KEY` | `ToolError` z imenom spremenljivke, brez zahtevka |
| `list_tools()` | vsa tri orodja imajo opis in shemo z `minimum`/`maximum` za `provision` |

Zagon: `mcp-server/.venv/bin/python -m pytest mcp-server/tests`.

### `.mcp.json`

```json
"cybermedico": {
  "type": "stdio",
  "command": "mcp-server/.venv/bin/python",
  "args": ["mcp-server/server.py"],
  "env": {
    "CYBERMEDICO_API_URL": "${CYBERMEDICO_API_URL}",
    "CYBERMEDICO_API_KEY": "${CYBERMEDICO_API_KEY}"
  }
}
```

Poti so relativne na koren projekta (od tam se zažene Claude Code); v README je opisano, kaj storiti, če se strežnik ne zažene (absolutna pot).

## Testi po sprejemnih kriterijih

| Kriterij | Test | Kje |
|---|---|---|
| **brez / z napačnim ključem → 401** | `TestCheckAgentAPIKey` (tabelarični): pravi ključ ✓; napačen, prazen, predpona pravega, daljši, napačne velike črke ✗; nenastavljen ali prekratek nastavljen ključ ✗ tudi ob enakem vnosu | `auth_test.go` |
| | `TestAgentErrorHandler`: security napaka na `/api/agent/doctors` → `401`, `application/json`, `{"error": ...}`; na `/dashboard` → `303 /auth/login` (nespremenjeno); decode napaka → `400` JSON; neznana → `500` brez podrobnosti | `errors_test.go` |
| | Hurl: `GET /api/agent/doctors` brez glave, z napačnim ključem; `POST .../availability` brez ključa → `401`, `jsonpath "$.error" exists` | `tests/hurl/agent.hurl` |
| **veljaven ključ → JSON seznam** | `TestCallerFromContext`: kontekst agenta → `Role: "agent"` (brez seje) | `auth_test.go` |
| | `TestToAgentDoctor`: polja, `Provision nil` → `null` | `agent_doctors_test.go` |
| | `curl -H "X-API-Key: $CYBERMEDICO_AGENT_API_KEY"` | ročno |
| **provizija 101 → 400 JSON; MCP zavrne prej** | `TestCheckProvisionChange` (meje 0/100/-1/101, razlog), `TestProvisionErrorMessage`; obstoječi `TestValidateProvisionChange` nespremenjen zelen | `doctors_test.go`, `agent_doctors_test.go` |
| | pytest: `provision=101` → `ToolError`, 0 zahtevkov | `test_tools.py` |
| | `curl` s `{"provision":101,...}` → `400` | ročno |
| **Rego: samo `agent`** | `agent_test.rego` (zgoraj) | `policies_test/` |
| **agent opravi nalogo z ≥ 2 klicema** | demo v Claude Code | ročno, zapis v README |
| **ključ ni v repozitoriju** | `git grep -F "$CYBERMEDICO_AGENT_API_KEY"` prazen; `git grep -n "X-API-Key:"` brez dejanske vrednosti | ročno pred PR |

## Vrstni red dela in commiti

Delo na veji `feature/003-mcp-server`:

1. `feat: add agent role policy` – `agent.rego` + `agent_test.rego`.
2. `refactor: extract doctor list, availability and provision helpers` – samo `doctors.go` (+ test za `checkProvisionChange`); HTML obnašanje enako.
3. `feat: authenticate agents with an API key` – `openapi.yml` (shema + poti) + `ogen/`, `auth.go`, `auth_test.go`, `errors.go`, `errors_test.go`, `main.go`, `agent_doctors.go`, `agent_doctors_test.go`. (OpenAPI in handlerji skupaj, ker build brez handlerjev in `HandleAgentApiKey` pade.)
4. `test: cover agent API key in hurl` – `tests/hurl/agent.hurl`.
5. `feat: add CyberMedico MCP server` – `mcp-server/` (`server.py`, `client.py`, `requirements.txt`, `tests/`), `.gitignore`.
6. `chore: register CyberMedico MCP server` – `.mcp.json`.
7. `docs: describe MCP server and agent demo` – `mcp-server/README.md` z demom.

Pred vsakim commitom (AGENTS.md):

```
mise run generate                  # če se je spremenil openapi.yml
mise exec -- golangci-lint run ./...
mise exec -- go test ./...
mise run test:policies
```

ob zagnani aplikaciji `mise run test:hurl`, pri commitih 5–7 še `mcp-server/.venv/bin/python -m pytest mcp-server/tests`.

## Tveganja

- **En deljen ključ brez identitete**: vsi agenti so isti klicatelj `agent`, `UserID` je prazen; sprememba v bazi ne pove, kateri agent jo je naredil (razlog provizije je edina sled). Rotacija: nov ključ v okolju + ponovni zagon.
- **Brez omejevanja števila zahtevkov**: ugibanje 256-bitnega ključa ni praktično, a dnevnik `401` je edina zaščita pred zlorabo. Izven obsega.
- **Agent piše produkcijske podatke**: orodja so omejena na razpoložljivost in provizijo; ni brisanja, ni podatkov pacientov. Sprememba provizije vedno pošlje e-pošto zdravniku – v README opozorilo, da demo teče lokalno (Mailpit).
- **Ključ v okolju lupine**: viden v zgodovini, če se vpiše dobesedno; zato `export ...="$(openssl rand -hex 32)"` in ne kopiranje vrednosti v ukaz. `.mcp.json` ima samo `${...}`.
- **Sprememba podpisa `NewAuthService`**: edini klic je v `main.go`.
- **`ErrorHandler` po predponi poti**: nova pot pod `/api/agent/` samodejno dobi JSON napake; HTML poti niso prizadete (test).
- **Python 3.14**: novejši od večine CI slik; različice paketov se preverijo ob namestitvi. MCP testi niso v CI (sprememba `.github/workflows/` potrebuje posebno potrditev) – predlog za kasneje.
- **Relativne poti v `.mcp.json`**: delujejo, ko se Claude Code zažene v korenu repozitorija (pot vsebuje presledek `1 godina`, zato ukaz in argumenti ostanejo ločeni elementi).
