# CyberMedico MCP strežnik

MCP strežnik, prek katerega kodirni agent (npr. Claude Code) bere in spreminja podatke o zdravnikih v CyberMedico. Strežnik ne dostopa do baze: kliče JSON vmesnik backenda pod `/api/agent/`, kjer veljajo ista pravila kot za administratorja (avtorizacija OPA/Rego za vlogo `agent`, validacija provizije in e-pošta zdravniku iz spec 002).

Specifikacija in načrt: [`docs/specs/003-mcp-streznik/`](../docs/specs/003-mcp-streznik/).

- Python 3.14, uradni SDK [`mcp`](https://pypi.org/project/mcp/) 2.x (`MCPServer`, v 1.x imenovan FastMCP), `httpx`, `pydantic`
- prenos: stdio (Claude Code ga zažene sam iz `.mcp.json`)

## Predpogoji

- Python 3.14 (`python3.14 --version`)
- zagnan backend z nastavljenim agentnim ključem (spodaj)

## Agentni ključ

Backend sprejme agenta samo z ključem v glavi `X-API-Key`. Ključ se prebere iz okoljske spremenljivke `CYBERMEDICO_AGENT_API_KEY`; če ni nastavljena ali je krajša od 32 znakov, vse agentne poti vrnejo `401`.

**Ključ ni v nobeni datoteki repozitorija** – ne v `resources/config/`, ne v `.env`, ne v `.mcp.json`. Vpiši ga samo v okolje.

Generiranje (256 bitov, 64 hex znakov):

```sh
openssl rand -hex 32
```

### Lokalno

V lupini, iz katere zaženeš aplikacijo:

```sh
export CYBERMEDICO_AGENT_API_KEY="$(openssl rand -hex 32)"
mise run develop
```

Ob zagonu brez ključa aplikacija izpiše opozorilo `agent API disabled: ...` (vrednost ključa se nikoli ne izpiše).

### Render

V storitvi *Environment → Environment Variables* dodaj `CYBERMEDICO_AGENT_API_KEY` z novo vrednostjo iz `openssl rand -hex 32` (drugačno od lokalne) in ponovno zaženi storitev. Rotacija ključa: nova vrednost + ponoven zagon; stari ključ takoj preneha delovati.

## Namestitev

Iz korena repozitorija:

```sh
python3.14 -m venv mcp-server/.venv
mcp-server/.venv/bin/pip install -r mcp-server/requirements.txt
```

`mcp-server/.venv/` je v `.gitignore`.

## Okoljske spremenljivke MCP strežnika

| Spremenljivka | Pomen | Primer |
|---|---|---|
| `CYBERMEDICO_API_URL` | naslov backenda | `http://localhost:8080` |
| `CYBERMEDICO_API_KEY` | isti ključ kot `CYBERMEDICO_AGENT_API_KEY` na backendu | – |

Strežnik se zažene tudi brez njiju, vsak klic orodja pa vrne napako, ki pove, katera spremenljivka manjka.

## Registracija v Claude Code

Strežnik je že vpisan v `.mcp.json` v korenu repozitorija:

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

Claude Code vrednosti `${...}` vzame iz **svojega** okolja, zato ga zaženi v lupini, kjer sta spremenljivki nastavljeni:

```sh
export CYBERMEDICO_API_URL=http://localhost:8080
export CYBERMEDICO_API_KEY="$CYBERMEDICO_AGENT_API_KEY"   # ali vrednost, ki jo uporablja backend
claude
```

V Claude Code ukaz `/mcp` prikaže strežnik `cybermedico` s tremi orodji. Ob prvi uporabi Claude Code vpraša za odobritev strežnika iz projektnega `.mcp.json`.

## Orodja

| Orodje | Argumenti | Kaj naredi |
|---|---|---|
| `list_doctors` | `available` (neobvezno, `true`/`false`) | seznam zdravnikov: `id`, `name`, `specialization`, `workplace`, `available`, `provision` (`null`, če zdravnik nima finančnih podatkov); samo branje |
| `set_doctor_availability` | `doctor_id` (UUID), `available` (bool) | ali zdravnik sprejema nove konzultacije; nerazpoložljiv zdravnik izgine z javnega seznama in obrazcev za naročilo, obstoječe konzultacije ostanejo; vrne posodobljenega zdravnika |
| `change_doctor_provision` | `doctor_id` (UUID), `provision` (celo število 0–100), `reason` (1–1000 znakov) | spremeni provizijo in **pošlje e-pošto zdravniku** z novo in prejšnjo vrednostjo ter razlogom; vrne posodobljenega zdravnika |

Validacija argumentov (pydantic) je enaka kot v backendu: `101`, `12.5`, `"25"`, prazen razlog ali neveljaven UUID zavrne že MCP strežnik, **preden** pošlje zahtevek. Backend vrednosti preveri še enkrat. Napake backenda dobi agent kot napako orodja, npr. `CyberMedico returned 404: doctor not found`.

## Vir

| URI | Vsebina |
|---|---|
| `cybermedico://data-model` | podatkovni model (tabele, polja, relacije) iz [`docs/03-podatkovni-model.md`](../docs/03-podatkovni-model.md), `text/markdown` |

## Testi

Brez pravega backenda (zahtevki gredo na `httpx.MockTransport`):

```sh
mcp-server/.venv/bin/python -m pytest mcp-server/tests -v
```

Testi preverijo zavrnitev neveljavnih argumentov brez zahtevka, obliko zahtevkov (pot, glava `X-API-Key`, telo), filter `available`, preslikavo napak backenda, manjkajoče spremenljivke, opise in sheme orodij ter vir.

## Demo

Opravljeno v Claude Code (model Claude Opus 5.5) proti lokalno zagnani aplikaciji (`mise run develop`, Mailpit). Claude Code je bil zagnan v lupini z nastavljenima `CYBERMEDICO_API_URL` in `CYBERMEDICO_API_KEY`; `/mcp` je prikazal `cybermedico` kot povezan.

Poziv:

> Z MCP strežnikom cybermedico naredi tole: preberi vir cybermedico://data-model, nato z list_doctors poišči vse razpoložljive zdravnike. Dr. Carterja označi kot nerazpoložljivega in mu spremeni provizijo na 22 z razlogom "Demo MCP: nova pogodba". Na koncu z list_doctors preveri, da sta spremembi vidni, in mi pokaži povzetek klicev orodij.

Klici orodij:

| # | Orodje | Argumenti | Rezultat |
|---|---|---|---|
| 1 | vir `cybermedico://data-model` | – | Prebran podatkovni model. Razpoložljivost je v `doctor_profile.available`, provizija v `doctor_financials.provision`, razlog v `provision_change_reason`. |
| 2 | `list_doctors` | `available: true` | 4 razpoložljivi zdravniki (Carter, Wilson, Bennett, Mitchell), vsi s provizijo 20 %. |
| 3 | `set_doctor_availability` | `doctor_id: 22222222-…-2221`, `available: false` | Dr. Emily Carter: `available` `true` → `false`. |
| 4 | `change_doctor_provision` | `doctor_id: 22222222-…-2221`, `provision: 22`, `reason: "Demo MCP: nova pogodba"` | Dr. Emily Carter: provizija 20 → 22 %, e-pošta zdravniku. |
| 5 | `list_doctors` | (vsi) | Preverjeno: Carter `available: false`, `provision: 22`; ostali trije nespremenjeni (razpoložljivi, 20 %). |

Rezultat: agent je nalogo opravil s 5 klici (vir + 4 orodja), obe spremembi sta vidni v `list_doctors`, e-pošta o spremembi provizije je v Mailpitu. Po demu je bilo stanje z istima orodjema vrnjeno na seed (Carter razpoložljiv, 20 %); v bazi ostane drugačen `provision_change_reason`, v Mailpitu pa dve e-pošti o spremembi provizije.

## Odpravljanje težav

| Težava | Vzrok in rešitev |
|---|---|
| `CyberMedico returned 401: missing or invalid API key` | `CYBERMEDICO_API_KEY` se ne ujema s `CYBERMEDICO_AGENT_API_KEY` backenda, ali backend teče brez ključa (opozorilo *agent API disabled* v logu). |
| `Set CYBERMEDICO_API_KEY ... in the environment` | Claude Code je bil zagnan v lupini brez spremenljivke; nastavi jo in znova zaženi `claude`. |
| `CyberMedico request failed: could not reach ...` | backend ne teče ali je `CYBERMEDICO_API_URL` napačen (`curl -s -o /dev/null -w "%{http_code}" http://localhost:8080/`). |
| `/mcp` kaže, da se strežnik ne zažene | Claude Code ni zagnan v korenu repozitorija ali `.venv` ne obstaja. Namesti venv (zgoraj) ali v lokalni kopiji nastavitev uporabi absolutni poti do `mcp-server/.venv/bin/python` in `mcp-server/server.py`. |

Opozorilo: `change_doctor_provision` pošlje pravo e-pošto. Lokalno jo ujame Mailpit (`http://localhost:8025`); proti produkciji agenta uporabljaj previdno.
