---
name: preveri-skladnost
description: Preveri, ali so spremembe iz pull requesta (ali veje) skladne s specifikacijami v docs/specs/ in z ADR-ji v docs/adr/. Uporabi, ko uporabnik prosi za pregled skladnosti, pregled PR-ja glede na specifikacije ali ADR-je, ali po združitvi PR-ja v main.
license: Proprietary
---

# Preverjanje skladnosti s specifikacijami in ADR-ji

Cilj: najti mesta, kjer koda iz pull requesta odstopa od zapisanih zahtev (specifikacije, uporabniške zgodbe) ali od arhitekturnih odločitev (ADR). Ničesar ne popravljaj sam – samo poročaj.

## 1. Zberi spremembe

- PR podan s številko: `gh pr diff <št>` in `gh pr view <št>` (naslov, opis, veja), ali GitHub MCP.
- Že združen PR: poišči merge commit (`git log --merges --oneline main`) in uporabi `git diff <merge>^1 <merge>`.
- Veja: `git diff main...HEAD`.
- Preskoči generirano kodo in odvisnosti: `cmd/cybermedico/ogen/`, `*_templ.go`, `vendor/`, `go.sum`, `mise.lock`.

## 2. Poišči ustrezno dokumentacijo

- **Specifikacija:** mapa v `docs/specs/NNN-*/` (spec.md, plan.md, tasks.md), ki jo omenja PR (naslov, veja, opis) ali ki se nanaša na spremenjene datoteke.
- **Uporabniške zgodbe:** `docs/05-uporabniske-zgodbe.md` (US-xx in acceptance criteria), obseg v `docs/02-funkcionalnosti-in-obseg.md`.
- **Podatkovni model:** `docs/03-podatkovni-model.md`.
- **ADR-ji:** preberi naslove vseh v `docs/adr/` in podrobno tiste, ki se dotikajo spremenjenih področij. Na primer:
  - nova HTTP pot → 0003 (OpenAPI in ogen), 0006 (avtorizacija z OPA), 0002 (templ + Datastar)
  - podatki, SQL, migracije → 0004 (PostgreSQL)
  - e-pošta, opravila v ozadju → 0005 (River)
  - prijava, seje, ključi → 0007 (TOTP), 0006
  - nova storitev ali proces → 0001 (monolit v Go)
  - orodja in ukazi → 0011 (mise), shramba datotek → 0012 (S3)

## 3. Preveri

Za vsako zahtevo iz specifikacije (in acceptance criteria iz zgodbe) ugotovi: **izpolnjeno / delno / ni izpolnjeno / ni mogoče presoditi**.

Za vsak relevanten ADR preveri, ali koda sledi odločitvi. Tipična odstopanja v tem projektu:
- handler ne pokliče `authService.IsAllowed` pred dostopom do podatkov ali nima Rego pravila s testi (0006),
- pot je dodana ročno namesto prek `openapi.yml` + `mise run generate` (0003),
- HTML zgrajen ročno namesto s templ ali uporaba ločenega SPA ogrodja (0002),
- SQL z lepljenjem nizov namesto parametrov (0004),
- e-pošta ali dolgotrajno delo v zahtevku namesto River opravila v isti transakciji (0005),
- nov zunanji servis ali proces, ki ruši monolit (0001).

Preveri tudi, ali so v `tasks.md` odkljukane naloge, ki v kodi niso narejene.

## 4. Poročilo

Napiši kratek povzetek v slovenščini v tej obliki:

~~~markdown
## Pregled skladnosti – PR #<št> <naslov>

**Viri:** <seznam uporabljenih spec/ADR datotek>
**Povzetek:** <1–3 stavki: skladno / N odstopanj / M nejasnosti>

### Odstopanja
| # | Mesto v kodi | Zahteva ali ADR | Opis | Predlagani popravek |
|---|---|---|---|---|
| 1 | `pot/datoteka.go:123` | spec 002, zahteva 3 / ADR 0006 | ... | ... |

### Ni mogoče presoditi
| # | Mesto v kodi | Zakaj | Kaj manjka v dokumentaciji |
|---|---|---|---|

### Skladno
- <kratek seznam preverjenih zahtev in ADR-jev, ki so izpolnjeni>
~~~

Pravila:
- Vsako odstopanje mora imeti **točno mesto** (datoteka in vrstica), **vir** (spec/zgodba/ADR s številko) in **konkreten popravek**.
- Če dokumentacija manjka ali je nejasna, odstopanja ne izmišljuj – zapiši ga pod "Ni mogoče presoditi".
- Ne spreminjaj kode. Poročilo shrani le, če uporabnik to izrecno želi (npr. `docs/compliance/pr-<št>.md`).
- Če je uporabnik prosil za issue in so odstopanja, ga odpri v `SimeonJovanovski32/rir` (nikoli v `Gjoce/rir`) z naslovom `Neskladnost s specifikacijo: <kratko>` in poročilom v telesu.
