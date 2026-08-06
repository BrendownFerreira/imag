<p align="center">
  <h1 align="center">imag</h1>
  <p align="center">
    Fast, zero-config <strong>CLI</strong> to batch-convert images to <strong>WebP</strong>, <strong>AVIF</strong>, <strong>PNG</strong>, and <strong>JPEG</strong> — built in Go.<br/>
    Built for web projects, CI, and <strong>AI coding agents</strong> (skills-ready).
  </p>
  <p align="center">
    <a href="https://github.com/BrendownFerreira/imag/releases"><img src="https://img.shields.io/github/v/release/BrendownFerreira/imag?include_prereleases&style=flat-square&color=blue" alt="Latest Release"></a>
    <a href="https://github.com/BrendownFerreira/imag/blob/main/LICENSE"><img src="https://img.shields.io/badge/license-Source--Available-orange?style=flat-square" alt="License"></a>
    <img src="https://img.shields.io/badge/go-1.22+-00ADD8?style=flat-square&logo=go" alt="Go Version">
    <img src="https://img.shields.io/badge/agents-skill--ready-purple?style=flat-square" alt="Agent skill ready">
    <a href="https://github.com/BrendownFerreira/imag/stargazers"><img src="https://img.shields.io/github/stars/BrendownFerreira/imag?style=flat-square&color=yellow" alt="Stars"></a>
  </p>
</p>

---

**imag** is a lightweight command-line image optimizer for the web: convert **PNG / JPG / GIF / … → WebP, AVIF, PNG, or JPEG**, resize safely, run presets (`seo`, `ecommerce`, `thumbnail`), and emit a **machine-readable JSON report** so scripts and AI agents can update assets without burning vision tokens.

> Keywords: image conversion CLI, WebP converter, AVIF converter, PNG export, JPEG export, batch image optimize, SEO images, e-commerce product images, AI coding agent tool, Claude Code skill, Grok skill, CI image pipeline, no cloud, Go CLI.

```
$ imag -format auto -input ./assets -preset ecommerce -json -quiet
```

```json
{
  "ok": true,
  "converted": 42,
  "bytes_in_total": 12000000,
  "bytes_out_total": 4100000,
  "bytes_saved_total": 7900000,
  "items": [ { "source": "...", "target": "...", "status": "converted" } ]
}
```

Current version line: see [`VERSION`](VERSION) (e.g. `v0.2.4`).

---

## Table of contents

- [Why imag?](#why-imag)
- [Features](#features)
- [Install CLI](#install-cli)
- [Install agent skill](#install-agent-skill-claude-grok--others)
- [Quick start](#quick-start)
- [Commands & flags](#commands--flags)
- [JSON report](#json-report)
- [Presets](#presets)
- [For AI agents](#for-ai-agents)
- [Documentation](#documentation)
- [Development](#development)
- [Releases](#releases)
- [Roadmap](#roadmap)
- [License](#license)

---

## Why imag?

| Need | imag |
|---|---|
| Batch convert a folder tree | Yes, concurrent workers |
| Web formats (WebP / AVIF) + classic export (PNG / JPEG) | Yes |
| CI / scripts | Exit codes + `-json` |
| AI agents (Claude, Grok, Cursor…) | Skill package + CLI contract |
| GUI / SaaS / API key | **No** — local binary only |

---

## Features

- Convert **JPG, PNG, BMP, GIF, TIFF, JFIF, WEBP, AVIF** (HEIC/HEIF *partial*) → **WebP, AVIF, PNG, or JPEG**  
- Recursive batch + multi-core workers  
- `-format auto` (graphics → WebP, photos → AVIF; SEO default)  
- Explicit classic export: `-format png` / `-format jpeg` (or `jpg`)  
- Proportional resize (`-max-width` / `-max-height`, no upscale)  
- Presets: **seo**, **ecommerce**, **thumbnail**  
- `-dry-run`, `-verbose`, `-include` / `-exclude`, `-ignore-dirs`, `-overwrite`  
- **Byte report** (human + JSON): in / out / saved  
- **PATH helpers**: `-check-path`, `-install-path`  
- Exit codes: `0` ok · `1` fatal · `2` partial failure  
- **Agent skill** under [`skills/imag/`](skills/imag/) with install scripts  

---

## Install CLI

### A) GitHub Release (recommended)

1. Download the binary for your OS from **[Releases](https://github.com/BrendownFerreira/imag/releases)**  
   - Windows: `imag-<tag>-windows-amd64.exe`  
   - Linux: `imag-<tag>-linux-amd64`  
   - macOS Intel / Apple Silicon: `darwin-amd64` / `darwin-arm64`  
2. Rename to `imag` / `imag.exe` and put it on your PATH, **or** run:

```bash
imag -install-path          # asks [y/N]
imag -install-path -yes     # scripts / explicit approval only
```

3. Verify:

```bash
imag -version
imag -check-path
```

### B) Go install

```bash
go install github.com/BrendownFerreira/imag/cmd/imag@latest
# REQUIRED if you use -install-path / ~/.local/bin (sync PATH to the new binary):
"$(go env GOPATH)/bin/imag" -install-path -yes
imag -version
```

```powershell
go install github.com/BrendownFerreira/imag/cmd/imag@latest
& "$(go env GOPATH)\bin\imag.exe" -install-path -yes
imag -version
```

`go install` only writes under `GOPATH/bin` (or `GOBIN`). `-install-path` refreshes the **first** `imag` on PATH (overwrites the old copy). Or use `skills/imag/scripts/install-cli.*`, which does both.

### C) Helper scripts (from a clone)

```bash
git clone https://github.com/BrendownFerreira/imag.git
cd imag

# Unix
./skills/imag/scripts/install-cli.sh

# Windows PowerShell
.\skills\imag\scripts\install-cli.ps1
```

### D) Build from source

```bash
git clone https://github.com/BrendownFerreira/imag.git
cd imag
go build -ldflags "-X main.version=$(tr -d '[:space:]' < VERSION)" -o imag ./cmd/imag
# Windows: go build -ldflags "-X main.version=v0.2.4" -o imag.exe ./cmd/imag
imag -install-path   # optional
```

---

## Install agent skill (Claude, Grok, & others)

The skill teaches agents **when** and **how** to run `imag` (install CLI first).

Canonical package: **[`skills/imag/`](skills/imag/)** · overview: **[`skills/README.md`](skills/README.md)**

```bash
git clone https://github.com/BrendownFerreira/imag.git
cd imag

# Install skill into user skill dirs (Claude / Grok / generic)
./skills/imag/scripts/install-skill.sh --scope user      # Unix
.\skills\imag\scripts\install-skill.ps1 -Scope User    # Windows

# Optional: this project only
./skills/imag/scripts/install-skill.sh --scope project
```

| Host | Typical path after install |
|---|---|
| Claude Code | `~/.claude/skills/imag/` or `.claude/skills/imag/` |
| Grok CLI | `~/.grok/skills/imag/` or `.grok/skills/imag/` |
| Generic | `~/.agents/skills/imag/` or `.agents/skills/imag/` |

Then agents can use `/imag` (or auto-invoke from description keywords: *optimize images*, *webp*, *avif*, *compress assets*…).

**Version alignment:** skill frontmatter `metadata.imag_cli_min` and root [`VERSION`](VERSION) must stay in sync when you cut a release. Agents should upgrade the CLI if `-version` is older than the skill minimum.

---

## Quick start

```bash
# WebP everything here
imag -to webp

# Auto format for a folder (SEO: WebP / AVIF)
imag -format auto -input ./images

# Classic export (PNG / JPEG)
imag -format png -input ./assets -output ./export
imag -format jpeg -input ./photo.webp -output ./photo.jpeg

# E-commerce preset
imag -format auto -input ./products -preset ecommerce

# Preview only
imag -format auto -input ./assets -dry-run -verbose

# Agent / CI style
imag -format auto -input ./assets -preset seo -json -quiet \
  -ignore-dirs node_modules,.git,dist,build,.next
```

---

## Commands & flags

| Flag | Description | Default |
|---|---|---|
| `-to` | Target: `avif`, `webp`, `png`, `jpeg`, or `jpg` | interactive (TTY) / `auto` (non-TTY) |
| `-format` | `avif`, `webp`, `png`, `jpeg`, `jpg`, or `auto` | — |
| `-input` | Source file or directory | current directory |
| `-output` | Destination file or directory | beside source |
| `-quality` | `1`–`100` | format default |
| `-preset` | `seo` \| `ecommerce` \| `thumbnail` | — |
| `-max-width` / `-max-height` | Cap size (keep aspect, no upscale) | — |
| `-overwrite` | Replace existing outputs | `false` |
| `-dry-run` | Simulate | `false` |
| `-verbose` | Per-file log (stderr if `-json`) | `false` |
| `-quiet` | Hide banner | `false` |
| `-json` | JSON manifest on **stdout** | `false` |
| `-version` | Print version | — |
| `-check-path` | PATH status | — |
| `-install-path` | Register on PATH (authorization) | — |
| `-yes` | Confirm prompts | `false` |
| `-include` / `-exclude` | Extension filters | — |
| `-ignore-dirs` | Skip dir basenames | — |

Both `-flag` and `--flag` work.

### Exit codes

| Code | Meaning |
|---|---|
| `0` | Success |
| `1` | Fatal error |
| `2` | Partial failure (some files failed) |

### Format auto (SEO)

| Source | Target |
|---|---|
| `png`, `gif`, `bmp` | `webp` |
| `jpg`, `jpeg`, `jfif`, `tif`, `tiff`, `heic`, `heif` | `avif` |
| `webp`, `avif` | keep / skip |

### Explicit export formats

| `-format` / `-to` | Use when |
|---|---|
| `webp` / `avif` | Modern web / SEO delivery |
| `png` | Lossless export, UI assets, transparency kept |
| `jpeg` / `jpg` | Classic photos / clients that need JPEG (alpha flattened on white) |

`-quality` applies to **lossy** targets (WebP, AVIF, JPEG). PNG is lossless; quality is only a report marker.

HEIC/HEIF decode may still fail (`image: unknown format`). Animated GIF → first frame only.

---

## JSON report

```bash
imag -format auto -input ./assets -preset seo -json -quiet
```

Useful fields: `ok`, `converted`, `failed`, `bytes_*_total`, `items[]` with `source`, `target`, `status`, `bytes_in` / `bytes_out` / `bytes_saved`.

Optional update hint (newer stable [Release](https://github.com/BrendownFerreira/imag/releases/latest)): `update_available`, `latest_version`. **Informational only** — no auto-install, no exit-code change. With `-json`, the same tip is also printed on **stderr**. Agents should **tell the user and ask** before upgrading.

Full contract: [`skills/imag/references/cli-contract.md`](skills/imag/references/cli-contract.md).

Human mode also prints size totals when measured (`Bytes entrada` / `saida` / `economizados`).

---

## Presets

| Preset | WebP | AVIF | JPEG | PNG | Max size |
|---|---|---|---|---|---|
| `seo` | 82 | 60 | 85 | 100* | 1920px wide |
| `ecommerce` | 80 | 58 | 85 | 100* | 1600×1600 |
| `thumbnail` | 72 | 50 | 75 | 100* | 600×600 |

\*PNG is lossless; `100` is a marker in the JSON report only.

Manual flags always override presets.

---

## For AI agents

| Goal | Do this |
|---|---|
| Discover how to operate imag | Install [`skills/imag`](skills/imag/) or read this README + [cli-contract](skills/imag/references/cli-contract.md) |
| Install CLI from the repo | [`skills/imag/references/install.md`](skills/imag/references/install.md) or install scripts |
| Save tokens | Use `-json`; do not load image binaries into vision for size checks |
| Safe on monorepos | Always `-ignore-dirs node_modules,.git,dist,build,.next` |
| Failures | Exit `2` / `"ok": false` = partial failure |

**Canonical agent command:**

```bash
imag -format auto -input <path> -preset seo \
  -ignore-dirs node_modules,.git,dist,build,.next \
  -json -quiet
```

GitHub-facing git text (commits, tags, release notes) is **English by default**.

MCP is optional later; the supported path today is **CLI + skill**.

---

## Documentation

| Doc | Purpose |
|---|---|
| [docs/README.md](docs/README.md) | Doc map |
| [docs/prd/PRODUCT.md](docs/prd/PRODUCT.md) | PRD |
| [docs/sdd/ARCHITECTURE.md](docs/sdd/ARCHITECTURE.md) | SDD |
| [docs/backlog/READY.md](docs/backlog/READY.md) | Backlog ready |
| [docs/backlog/DONE.md](docs/backlog/DONE.md) | Backlog done |
| [docs/RELEASE.md](docs/RELEASE.md) | How to publish releases |
| [skills/README.md](skills/README.md) | Skill install & version sync |
| [VERSION](VERSION) | Current version string |

---

## Development

```bash
go get -u ./...
go mod tidy
go test ./...
go build -ldflags "-X main.version=v0.2.0-beta" -o imag.exe ./cmd/imag
```

---

## Releases

- Pushing `main` alone does **not** publish a Release.  
- Push a tag `v*` (e.g. `v0.2.0-beta`) or use Actions → **Release** workflow.  
- Tags with `-beta` are **prereleases** (no green **Latest** badge until a non-prerelease tag).  
- Details: [docs/RELEASE.md](docs/RELEASE.md).

When releasing: bump `VERSION` + skill `metadata` in `skills/imag/SKILL.md` together.

---

## Roadmap

- [docs/backlog/READY.md](docs/backlog/READY.md) · [DONE.md](docs/backlog/DONE.md)  
- Next ideas: `info`/`list`, only-if-smaller, honest HEIC, package managers  

---

## Contributing

Issues and PRs welcome. Open an issue before large changes. Prefer English for commit messages and PR titles.

---

## License

Source-available. Free for personal and non-commercial use.  
Commercial use requires permission from the author.

See [LICENSE](LICENSE).
