# Como publicar uma release do imag

Guia **versionado no repositório** (espelho do que o `AGENTS.md` local deve lembrar).

## Gatilho do GitHub Actions

Arquivo: `.github/workflows/release.yml`

| Evento | Cria release? |
|---|---|
| `git push origin main` | **Não** |
| Push de tag `v*` (ex.: `v0.2.0-beta`) | **Sim** |
| Actions → Release → Run workflow + versão | **Sim** (cria a tag se faltar) |

Tags com hífen (`-beta`, `-rc.1`) são publicadas como **prerelease**.

## Fluxo recomendado

```powershell
go test ./...
git push origin main

git tag -a v0.2.0-beta -m "imag v0.2.0-beta"
git push origin v0.2.0-beta
```

Acompanhe em **GitHub → Actions → Release**.

## Artefatos gerados

- `imag-<tag>-windows-amd64.exe`
- `imag-<tag>-linux-amd64`
- `imag-<tag>-darwin-amd64`
- `imag-<tag>-darwin-arm64`
- `SHA256SUMS.txt`

O binário embute a versão da tag (`imag -version`).

## Instalação a partir da release

1. Baixe o binário da sua plataforma na página [Releases](https://github.com/BrendownFerreira/imag/releases)
   (owner atual do repositório: **BrendownFerreira**).
2. Coloque em um diretório estável (ou rode de onde baixou).
3. `imag -install-path` (pede autorização) ou `imag -install-path -yes`.
4. Abra um novo terminal e rode `imag -version`.

---

## Notas da linha v0.2.x

### v0.2.0-beta

Principais mudanças desde `v0.1.1-beta`:

- **`-json`**: manifesto machine-readable com `items`, bytes in/out/saved e totais
- **Relatório de tamanho** no modo humano (entrada / saída / economia / %)
- **PATH**: `-check-path`, `-install-path` (com autorização / `-yes`)
- **Automação**: exit code `2` em falha parcial; non-TTY sem prompt de formato (default `auto`); `-version`, `-quiet`
- **Docs**: `docs/prd`, `docs/sdd`, `docs/backlog` (READY/DONE)

Limitações conhecidas (ainda):

- HEIC/HEIF: extensão aceita, decode frequentemente falha
- GIF animado: apenas o primeiro frame
- Imagens muito pequenas podem ficar maiores após encode
