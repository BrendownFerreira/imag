# SDD — imag

| | |
|---|---|
| Tipo | Software Design Document |
| Status | Ativo — descreve o código **como está** |
| Módulo | `github.com/BrendownFerreira/imag` |
| Não é | Wishlist (isso é READY) nem manual de flags (README) |

---

## 1. Forma atual

Monólito CLI em Go sob `cmd/imag/`. Não há camadas `internal/` em uso ainda (pasta vazia / placeholder).

```
cmd/imag/
├── main.go           # flags, walk, workers, decode/resize/encode, main()
├── report.go         # runReport, fileResult, JSON, resumo humano, probe
├── path.go           # status PATH, plano install, copy
├── path_windows.go   # user PATH via PowerShell
├── path_unix.go      # fallback shell rc
├── terminal.go       # TTY / CI / sessão interativa
└── *_test.go         # unitários de regras + report (poucas fixtures reais)
```

Dependências de encode: `gen2brain/webp`, `gen2brain/avif`, `golang.org/x/image` + **stdlib** `image/jpeg` e `image/png` (export clássico).

---

## 2. Fluxo de execução

```
parseConfig (flags)
  ├─ -version | -check-path | -install-path  → sai cedo
  └─ conversão:
       webp.Init / avif.Init*
       maybeOfferPathInstall (só TTY, aviso)
       convertImages
         ├─ arquivo único → convertSingleFile
         └─ diretório → WalkDir + worker pool
       printHumanReport | writeJSONReport
       exit 0 ou 2 (se Failed > 0)
```

### Pipeline por arquivo (conversão real)

1. `Stat` → `bytes_in`  
2. `image.Decode`  
3. Resize opcional (`CatmullRom`, sem upscale)  
4. Encode por extensão alvo:  
   - `.webp` (method 6)  
   - `.avif`  
   - `.png` (stdlib, lossless)  
   - `.jpeg` / `.jpg` (stdlib JPEG; alpha achatado em branco)  
5. `Stat` destino → `bytes_out`  
6. Item `converted` ou `failed` no report  

Dry-run: não grava; `probeImage` (Stat + `DecodeConfig`) → item `simulated`.

---

## 3. Regras de negócio no código

| Tema | Comportamento |
|---|---|
| Qualidade | manual (`-quality` > 0) > preset > default (WebP 82 / AVIF 60 / JPEG 85 / PNG marker 100) |
| Auto format | png/gif/bmp → webp; webp/avif → skip; resto → avif (SEO; não escolhe png/jpeg) |
| Export forçado | `-format`/`-to` ∈ webp, avif, png, jpeg, jpg |
| Workers | `runtime.NumCPU()` |
| Overwrite | contado quando destino existe e `-overwrite`; conversão ainda pode falhar depois |
| JSON | stdout só o documento; verbose → stderr |
| Update check | background `releases/latest`; JSON `update_available`/`latest_version`; stderr com `-json`; nunca muda exit code nem instala |
| Items | ordenados por `source` em `finalize()` |
| Non-TTY sem `-format`/`-to` | assume `auto` + aviso stderr |

### Exit codes (implementação)

| Código | Quando |
|---|---|
| `0` | run ok e `Failed == 0` |
| `1` | erro fatal de config/IO **ou** falha em **arquivo único** que retorna `error` de `convertSingleFile` |
| `2` | batch com um ou mais itens `failed` (manifesto ainda pode ser impresso com `-json`) |

---

## 4. PATH install (resumo)

1. Resolve executável atual.  
2. Procura `imag` só em entradas **absolutas** do `PATH` (evita `exec.ErrDot` no Windows com `./imag.exe` no cwd).  
3. Plano preferido: **copiar** para dir de usuário já no PATH (ex. `~\.local\bin`, `D:\bin`).  
4. Fallback: append do diretório do exe no PATH do usuário.  
5. Sempre autorização: prompt ou `-yes`.

---

## 5. Decisões técnicas conscientes

| Decisão | Motivo |
|---|---|
| Sem subcomandos ainda | Menos superfície; meta-flags no mesmo binário |
| Status JSON em inglês | Contrato estável para agentes |
| Mensagens humanas em PT | Preferência do autor |
| Economia pode ser negativa | Não mentir em thumbnails minúsculos |
| Não usar `LookPath` “cru” no Windows | Cwd com `imag.exe` quebrava detecção |

---

## 6. Limitações técnicas conhecidas

- HEIC/HEIF sem decoder → `image: unknown format`  
- GIF animado → frame único  
- JPEG export: transparência vira matte branco (sem opção de cor de fundo)  
- `internal/` ainda não fatiado  
- Testes cobrem regras puras; poucos round-trips com fixtures grandes  
- Binário ~15MB (WASM/purego dos encoders WebP/AVIF)

---

## 7. Dev loop (Windows-first)

```bash
go get -u ./...
go mod tidy
go test ./...
go build -o imag.exe ./cmd/imag
.\imag.exe -version
# opcional: atualizar comando global
.\imag.exe -install-path -yes
```

Release (CI): `go build -ldflags "-X main.version=vX.Y.Z" …` (ver `.github/workflows/release.yml`).

---

## 8. Para onde olhar ao mudar X

| Mudança | Arquivos principais |
|---|---|
| Nova flag | `main.go` (`parseConfig`, `config`) + README + AGENTS |
| JSON / totais de bytes | `report.go` |
| PATH | `path.go`, `path_windows.go` / `path_unix.go` |
| Encode / resize | `main.go` (`convertFile`, `encodeImage`, `resizeImageIfNeeded`) |
| Filtros / walk | `main.go` (`convertImages`) |

---

## 9. Próximos refactors (não feitos)

Ver READY: extrair `internal/convert|scan|cli`, fixtures reais, política only-if-smaller, HEIC honesto ou real.

---

## 10. Links

- Produto: [`prd/PRODUCT.md`](../prd/PRODUCT.md)  
- Uso: [`README.md`](../../README.md)  
- Agentes: `AGENTS.md` (raiz)  
