# Backlog — READY

Só o que **ainda não está no código**.  
Ao entregar: mover a linha para [`DONE.md`](DONE.md) e atualizar README se o usuário final notar.

Prioridade = valor para o uso real de hoje (web + agentes + honestidade), não “tamanho da ideia”.

---

## P0 — alto valor agora

| Item | RF | Notas |
|---|---|---|
| [ ] `info` / `list` (dims, bytes, formato) sem converter | RF-11 | Maior ganho de tokens para agentes; evita vision |
| [ ] `-only-if-smaller` (não gravar se saída ≥ entrada) | RF-15 | Corrige “otimização” pior em ícones |
| [ ] HEIC/HEIF: decoder real **ou** remover da lista de suportados | RF-16 | README/marketing alinhados à realidade |
| [ ] Testes com fixtures reais (png/jpeg ↔ webp/avif + export png/jpeg) | — | Trava regressão do encode |

## P1 — qualidade de produto

| Item | RF | Notas |
|---|---|---|
| [ ] Expandir unit tests (filtros, auto, quality chain, exit paths) | — | Complementa fixtures |
| [ ] Strip EXIF / opção preserve metadata | RF-13 | Peso + privacidade |
| [ ] `imag.json` (config por projeto) | RF-12 | CI e presets de time |
| [ ] Defaults de `-ignore-dirs` (node_modules, .git, dist…) | — | Menos armadilha em repo root |

## P2 — distribuição e DX

| Item | RF | Notas |
|---|---|---|
| [ ] Scoop / winget / Homebrew / Chocolatey | RF-14 | Depois do fluxo release estável |
| [ ] Progresso opcional em lotes grandes | — | UX humana; agentes usam JSON |
| [ ] Refinar `-format auto` (heurísticas extras) | — | Só se P0 estiver ok |
| [ ] Sufixo no nome (`*.optimized.webp`) | — | Baixo |
| [ ] Benchmark qualidade × tamanho | — | Baixo |
| [ ] Exemplos CI no README/docs | — | JSON+exit já bastam para começar |

## P3 — dívida técnica

| Item | Notas |
|---|---|
| [ ] Extrair `internal/convert`, `scan`, `cli`, `report` | monólito `cmd/imag` funciona; fatiar quando doer |
| [ ] Interfaces de encoder | só se for trocar libs |
| [ ] Medir memória/CPU em lotes grandes | profiling pontual |

---

## Fora desta lista de propósito

- GUI, cloud, vision/caption  
- Reescrever em outra linguagem  
- Publicar `AGENTS.md` (decisão de ignore; fazer só quando quiser expor)

---

## Como escrever item novo

```md
| [ ] Frase acionável em uma linha | RF-xx opcional | por quê em 5 palavras |
```
