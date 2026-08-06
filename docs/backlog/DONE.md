# Backlog — DONE

Histórico **enxuto**. Detalhe de uso → README. Detalhe de design → SDD.

---

## Conversão (baseline)

- [x] Batch recursivo + workers `NumCPU`
- [x] Encode WebP / AVIF
- [x] Encode PNG / JPEG (export clássico; `jpg` alias de extensão)
- [x] Presets `seo` / `ecommerce` / `thumbnail` (incl. qualidade JPEG)
- [x] Resize max-width/height sem upscale
- [x] `-format auto`, dry-run, verbose, include/exclude, ignore-dirs, overwrite

## Automação / agentes

- [x] `-json` (items + bytes_in/out/saved + totais; items ordenados)
- [x] Resumo humano de bytes / % 
- [x] Exit `2` em falha parcial de batch
- [x] `-version`, `-quiet`
- [x] Non-TTY: default format `auto` (sem prompt)
- [x] PATH: `-check-path`, `-install-path` (+ `-yes`)

## Docs

- [x] Estrutura `docs/prd` + `docs/sdd` + `docs/backlog`
- [x] Remove `Features_Ideas.md` e `docs/AI.md`
- [x] Contrato local `AGENTS.md` (não forçar publish)
- [x] Skill package `skills/imag` + install scripts (CLI + skill hosts)
- [x] Root `VERSION` + README agent/SEO + release version sync

---

## Update awareness

- [x] JSON `update_available` / `latest_version` + stderr tip with `-json`
- [x] Skill policy: notify + ask before upgrade
- [x] Release docs: local build primary, Actions fallback

## go install / PATH

- [x] Embed `cmd/imag/VERSION` so `go install @latest` is not stuck on `dev`
- [x] Document PATH shadowing (`~/.local/bin` vs `GOPATH/bin`)

## PATH sync after go install

- [x] `-install-path` overwrites first PATH hit when binaries differ
- [x] path-mismatch diagnostics on `-version` / `-check-path`
- [x] install-cli scripts: GOBIN + `-install-path -yes`

Última consolidação: PATH sync pós-go install na linha **v0.2.4** (stable).
