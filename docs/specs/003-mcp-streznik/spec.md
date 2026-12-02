# 003 – MCP strežnik za CyberMedico

## Cilj

Kodirni agent naj lahko prek MCP strežnika uporablja aplikacijo CyberMedico (bere in spreminja podatke o zdravnikih) z uporabo obstoječega backenda.

## Kontekst

- Backend vrača samo HTML (templ + Datastar), JSON API ne obstaja.
- Avtorizacija gre skozi OPA/Rego (`authService.IsAllowed`).
- Funkcionalnosti iz spec 001 (razpoložljivost) in 002 (provizija) že obstajata.

## Zahteve – backend

1. Nova varnostna shema `agentApiKey` v `openapi.yml` (`type: apiKey`, `in: header`, `name: X-API-Key`).
2. Ključ se prebere iz okoljske spremenljivke `CYBERMEDICO_AGENT_API_KEY`. Če ni nastavljena, so agentne poti onemogočene (401). Primerjava ključa v konstantnem času.
3. Klicatelj z veljavnim ključem dobi vlogo `agent`; Rego pravila za agentne operacije dovolijo samo vlogo `agent`.
4. JSON poti pod `/api/agent/`:
   - `GET /api/agent/doctors` – seznam zdravnikov (id, ime, specializacija, delovno mesto, razpoložljivost, provizija).
   - `POST /api/agent/doctors/{id}/availability` – telo `{"available": bool}`.
   - `POST /api/agent/doctors/{id}/provision` – telo `{"provision": int, "reason": string}`; ista validacija in e-pošta kot v spec 002 (ponovna uporaba kode).
5. Napake vračajo JSON `{"error": "..."}` s pravo HTTP kodo (400, 401, 403, 404).

## Zahteve – MCP strežnik (`mcp-server/`)

1. Python, uradni SDK `mcp` (FastMCP), HTTP klici z `httpx`.
2. Poverilnice iz okoljskih spremenljivk `CYBERMEDICO_API_URL` in `CYBERMEDICO_API_KEY`; nič v repozitoriju.
3. Orodja (vsako z jasnim opisom, shemo argumentov in validacijo vhoda):
   - `list_doctors` (branje, neobvezen filter `available`),
   - `set_doctor_availability` (pisanje),
   - `change_doctor_provision` (pisanje, 0–100, obvezen razlog).
4. Vir `cybermedico://data-model` z opisom podatkovnega modela (iz `docs/03-podatkovni-model.md`).
5. Vnos v `.mcp.json`, `mcp-server/README.md` (zagon, orodja, viri, primer uporabe z agentom).

## Kriteriji sprejemljivosti

- [ ] Brez ključa ali z napačnim ključem vrnejo agentne poti 401.
- [ ] Z veljavnim ključem `GET /api/agent/doctors` vrne JSON seznam.
- [ ] Neveljavna provizija (npr. 101) vrne 400 z JSON napako; MCP orodje jo zavrne že pred klicem.
- [ ] Agent v Claude Code opravi nalogo z vsaj dvema klicema orodij (npr. poišče zdravnika in mu spremeni razpoložljivost).
- [ ] Ključ ni v nobeni datoteki v repozitoriju.

## Testi

- Go: preverjanje ključa (tabelarično), JSON odgovori.
- Rego: vloga `agent` dovoljena za agentne operacije, admin/doctor/anonimni ne.
- Hurl: brez ključa 401.
