<p align="center">
  <h1 align="center">imag</h1>
  <p align="center">A fast, zero-config CLI to batch convert images to WebP and AVIF — built in Go.</p>
  <p align="center">
    <a href="https://github.com/BrendownFerreira/imag/releases"><img src="https://img.shields.io/github/v/release/BrendownFerreira/imag?style=flat-square&color=blue" alt="Latest Release"></a>
    <a href="https://github.com/BrendownFerreira/imag/blob/main/LICENSE"><img src="https://img.shields.io/badge/license-Source--Available-orange?style=flat-square" alt="License"></a>
    <img src="https://img.shields.io/badge/go-1.22+-00ADD8?style=flat-square&logo=go" alt="Go Version">
    <a href="https://github.com/BrendownFerreira/imag/stargazers"><img src="https://img.shields.io/github/stars/BrendownFerreira/imag?style=flat-square&color=yellow" alt="Stars"></a>
  </p>
</p>

---

`imag` is a lightweight command-line tool that converts images to modern formats like **WebP** and **AVIF** in seconds. Drop into any folder, run one command, and get optimized images ready for the web.

No GUI. No cloud. No nonsense.

```
$ imag -format auto -input ./assets -preset ecommerce

Diretorio de entrada: /project/assets
Extensao alvo: auto
Qualidade: auto por formato
Preset: ecommerce
Max-width: 1600
Max-height: 1600
Convertidas: 42
Sobrescritas: 0
Ignoradas: 6
Falhas: 0
Bytes entrada: …
Bytes saida: …
Bytes economizados: …
```

---

## Why imag?

Most image optimization tools are either too heavy, require a GUI, or lock features behind a subscription. `imag` is different:

- **One command** to convert an entire directory tree
- **Concurrent processing** — uses all CPU cores, not just one
- **Smart defaults** — sensible quality presets out of the box
- **Composable** — scripts, CI, and machine-readable `-json`
- **No dependencies to install** — single static binary

---

## Features

- Convert **JPG, PNG, BMP, GIF, TIFF, JFIF, WEBP, AVIF** (and HEIC/HEIF *extensions* — decode support is still partial) to WebP or AVIF
- **Batch conversion** with recursive directory traversal
- **Concurrent workers** — one goroutine per CPU core
- **Auto format** selection per file type (`-format auto`)
- **Proportional resize** — max width/height without stretching
- **Presets** — `seo`, `ecommerce`, `thumbnail`
- **Dry-run**, **verbose**, **include/exclude**, **ignore-dirs**, **overwrite**
- **Size report** — bytes in / out / saved (human summary and JSON)
- **JSON manifest** (`-json`) for CI and automation
- **PATH helpers** — `-check-path`, `-install-path` (with authorization)
- **Stable exit codes** — `0` ok, `1` fatal, `2` partial failure

---

## Documentation

Internal docs (product + design + backlog): **[docs/README.md](docs/README.md)** — start there for “which file do I open?”.

How to cut a GitHub Release (tags `v*`, Actions): **[docs/RELEASE.md](docs/RELEASE.md)**.

| Doc | What it is |
|---|---|
| [docs/prd/PRODUCT.md](docs/prd/PRODUCT.md) | **PRD** — what the product is / isn’t |
| [docs/sdd/ARCHITECTURE.md](docs/sdd/ARCHITECTURE.md) | **SDD** — how the code works today |
| [docs/backlog/READY.md](docs/backlog/READY.md) | What to build next |
| [docs/backlog/DONE.md](docs/backlog/DONE.md) | What already shipped |

Local AI agent contract (how to *operate* the CLI in automated sessions): `AGENTS.md` at repo root. With the current gitignore it may stay local and not appear on a fresh clone — public usage stays in this README.

---

## Installation

### Download binary (recommended)

Grab the latest binary for your OS from the [Releases](https://github.com/BrendownFerreira/imag/releases) page.
Binaries are available for **Windows**, **Linux**, and **macOS**, with SHA256 checksums.

### Put `imag` on your PATH (recommended)

```bash
imag -check-path
imag -install-path          # asks [y/N]
imag -install-path -yes     # scripts only, still explicit
```

1. Prefer **copying** the binary into a writable user bin dir already on PATH  
   (e.g. `~/.local/bin`, `~/go/bin`, `D:\bin` on Windows).
2. Fallback: **append** the binary’s directory to your **user** PATH.
3. Open a **new terminal** and run `imag -version`.

### Build from source

Requires **Go 1.22+** (see `go.mod` for the module Go version).

```bash
git clone https://github.com/BrendownFerreira/imag.git
cd imag
go build -o imag ./cmd/imag          # Unix
go build -o imag.exe ./cmd/imag      # Windows
# optional: imag -install-path
```

Or:

```bash
go install github.com/BrendownFerreira/imag/cmd/imag@latest
```

### Develop / update deps / test

```bash
# update module dependencies (closest thing to "npm update")
go get -u ./...
go mod tidy

# tests
go test ./...

# build
go build -o imag.exe ./cmd/imag

# release-style version stamp
go build -ldflags "-X main.version=vX.Y.Z" -o imag.exe ./cmd/imag
```

---

## Quick Start

```bash
imag -to webp
imag -to avif -input ./assets
imag -format auto -input ./images
imag -format auto -input ./products -preset ecommerce
imag -to webp -input ./images -dry-run -verbose
imag -format auto -input ./assets -json -quiet
```

---

## Flags

| Flag | Description | Default |
|---|---|---|
| `-to` | Target format: `avif` or `webp` | interactive (TTY) / `auto` (non-TTY) |
| `-format` | Target format or `auto` | — |
| `-input` | Source file or directory | current directory |
| `-output` | Destination file or directory | beside source |
| `-quality` | Output quality `1`–`100` | format default |
| `-preset` | Quality + resize profile | — |
| `-max-width` | Max output width (preserves ratio) | — |
| `-max-height` | Max output height (preserves ratio) | — |
| `-overwrite` | Replace existing output files | `false` |
| `-dry-run` | Simulate without writing | `false` |
| `-verbose` | Per-file decision log (stderr when `-json`) | `false` |
| `-quiet` | Hide banner; still print final counts | `false` |
| `-json` | Emit machine-readable JSON manifest on stdout | `false` |
| `-version` | Print version and exit | — |
| `-check-path` | Report whether `imag` is on PATH | — |
| `-install-path` | Register binary on PATH (asks authorization) | — |
| `-yes` | Auto-confirm authorization prompts | `false` |
| `-include` | Only process these extensions | all supported |
| `-exclude` | Skip these extensions | none |
| `-ignore-dirs` | Skip directories by name | none |

> Go’s `flag` package accepts both `-flag` and `--flag` forms.

### Exit codes

| Code | Meaning |
|---|---|
| `0` | Success |
| `1` | Fatal error (invalid flags, missing input, install failure, …) |
| `2` | Partial failure — at least one file failed to convert |

### JSON report

```bash
imag -format auto -input ./assets -preset seo -json -quiet
```

Stdout is a single JSON object with totals and per-file `items` (paths, status,
`bytes_in` / `bytes_out` / `bytes_saved`, dimensions). Schema and agent rules:
local `AGENTS.md` (and the JSON fields are stable for scripts even without it).

Without `-json`, the human summary also prints size totals when measured:

```text
Bytes entrada: …
Bytes saida: …
Bytes economizados: …
Reducao: …%
```

---

## Presets

Presets apply a quality and resize profile in one flag. Manual flags always win over presets.

| Preset | WebP quality | AVIF quality | Max size |
|---|---|---|---|
| `seo` | 82 | 60 | 1920px wide |
| `ecommerce` | 80 | 58 | 1600×1600 |
| `thumbnail` | 72 | 50 | 600×600 |

```bash
imag -to avif -input ./images -preset thumbnail -quality 65
```

---

## Format Auto Mode

With `-format auto`, imag picks the best target format based on the source:

| Source | Target |
|---|---|
| `png`, `gif`, `bmp` | `webp` — better for graphics and transparency |
| `jpg`, `jpeg`, `jfif`, `tif`, `tiff`, `heic`, `heif` | `avif` — better for photos |
| `webp`, `avif` | kept as-is — no pointless re-encoding |

> **Note:** HEIC/HEIF may still fail at decode (`image: unknown format`) until a dedicated decoder is wired. Treat that as a known limitation.

---

## Quality Defaults

When `-quality` is not set, imag uses web-optimized defaults:

| Format | Default quality |
|---|---|
| WebP | 82 |
| AVIF | 60 |

---

## Examples

```bash
# Batch convert to AVIF with explicit quality
imag -to avif -input ./photos -quality 55

# Resize images to fit inside 1200×1200
imag -to webp -input ./products -max-width 1200 -max-height 1200

# Convert to a separate output folder, preserving directory structure
imag -to webp -input ./images -output ./optimized

# Convert a single file
imag -to avif -input ./banner.png -output ./dist/banner.avif

# Skip gif and bmp, process only jpg and png
imag -to webp -input ./assets -include png,jpg

# Ignore build artifacts during recursive walk
imag -to webp -input ./project -ignore-dirs node_modules,.git,dist,build

# Overwrite existing output files
imag -to webp -input ./images -overwrite

# Automation / agents
imag -format auto -input ./assets -preset seo -json -quiet \
  -ignore-dirs node_modules,.git,dist,build,.next
```

---

## Verbose Output

```
[AUTO]      /assets/hero.jpg         → .avif
[RESIZE]    /assets/hero.jpg         → 2400×1600 to 1600×800
[CONVERT]   /assets/hero.jpg         → /assets/hero.avif
[AUTO]      /assets/logo.png         → .webp
[CONVERT]   /assets/logo.png         → /assets/logo.webp
[SKIP]      /assets/icon.webp        → already in target format .webp
[FILTER]    /assets/anim.gif         → extension .gif filtered
[SKIP-DIR]  /assets/node_modules
```

---

## Roadmap

Tracked in the backlog (not duplicated here in full):

- **Ready:** [docs/backlog/READY.md](docs/backlog/READY.md)
- **Done:** [docs/backlog/DONE.md](docs/backlog/DONE.md)

Highlights still open: `info`/`list`, `imag.json`, metadata strip, package managers, HEIC decoder, internal package split.

---

## Contributing

Contributions are welcome.

Good ways to help:

- Report bugs and edge cases
- Improve format support (especially HEIC/HEIF decode)
- Add tests with real image fixtures
- Suggest new presets or use-case flows
- Improve documentation under `docs/`

Please open an issue before submitting a large pull request.

---

## License

Source-available. Free for personal and non-commercial use.
Commercial use requires explicit permission from the author.

See [LICENSE](LICENSE) for full terms.
