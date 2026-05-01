<p align="center">
  <h1 align="center">imag</h1>
  <p align="center">A fast, zero-config CLI to batch convert images to WebP and AVIF — built in Go.</p>
  <p align="center">
    <a href="https://github.com/Br3n0k/imag/releases"><img src="https://img.shields.io/github/v/release/Br3n0k/imag?style=flat-square&color=blue" alt="Latest Release"></a>
    <a href="https://github.com/Br3n0k/imag/blob/main/LICENSE"><img src="https://img.shields.io/badge/license-Source--Available-orange?style=flat-square" alt="License"></a>
    <img src="https://img.shields.io/badge/go-1.22+-00ADD8?style=flat-square&logo=go" alt="Go Version">
    <a href="https://github.com/Br3n0k/imag/stargazers"><img src="https://img.shields.io/github/stars/Br3n0k/imag?style=flat-square&color=yellow" alt="Stars"></a>
  </p>
</p>

---

`imag` is a lightweight command-line tool that converts images to modern formats like **WebP** and **AVIF** in seconds. Drop into any folder, run one command, and get optimized images ready for the web.

No GUI. No cloud. No nonsense.

```
$ imag --format auto --input ./assets --preset ecommerce

Input directory: /project/assets
Target format:   auto
Quality:         auto by format
Preset:          ecommerce
Max-width:       1600
Max-height:      1600

Converted:   42
Overwritten:  0
Skipped:      6
Failed:       0
```

---

## Why imag?

Most image optimization tools are either too heavy, require a GUI, or lock features behind a subscription. `imag` is different:

- **One command** to convert an entire directory tree
- **Concurrent processing** — uses all CPU cores, not just one
- **Smart defaults** — sensible quality presets out of the box
- **Composable** — pipe it into your build scripts and CI pipelines
- **No dependencies to install** — single static binary

---

## Features

- Convert **JPG, PNG, BMP, GIF, TIFF, JFIF, WEBP, AVIF, HEIC, HEIF** to WebP or AVIF
- **Batch conversion** with recursive directory traversal
- **Concurrent workers** — one goroutine per CPU core
- **Auto format** selection per file type (`--format auto`)
- **Proportional resize** — max width/height without stretching
- **Presets** — `seo`, `ecommerce`, `thumbnail` for instant configuration
- **Dry-run** mode — preview what would happen without writing files
- **Verbose** output — per-file decision log
- **Include/Exclude** filters by extension
- **Ignore directories** — skip `node_modules`, `.git`, `dist`, etc.
- **Overwrite** control — skip or replace existing files

---

## Installation

### Download binary (recommended)

Grab the latest binary for your OS from the [Releases](https://github.com/Br3n0k/imag/releases) page.
Binaries are available for **Windows**, **Linux**, and **macOS**, with SHA256 checksums.

### Build from source

Requires **Go 1.22+**.

```bash
go install github.com/Br3n0k/imag/cmd/imag@latest
```

Or clone and build:

```bash
git clone https://github.com/Br3n0k/imag.git
cd imag
go build -o imag ./cmd/imag
```

---

## Quick Start

```bash
# Convert everything in the current folder to WebP
imag --to webp

# Convert a specific folder to AVIF
imag --to avif --input ./assets

# Let imag pick the best format per file
imag --format auto --input ./images

# Use a ready-made preset for e-commerce
imag --format auto --input ./products --preset ecommerce

# Preview what would happen (no files written)
imag --to webp --input ./images --dry-run --verbose
```

---

## Flags

| Flag | Description | Default |
|---|---|---|
| `--to` | Target format: `avif` or `webp` | interactive |
| `--format` | Target format or `auto` | — |
| `--input` | Source file or directory | current directory |
| `--output` | Destination file or directory | beside source |
| `--quality` | Output quality `1`–`100` | format default |
| `--preset` | Quality + resize profile | — |
| `--max-width` | Max output width (preserves ratio) | — |
| `--max-height` | Max output height (preserves ratio) | — |
| `--overwrite` | Replace existing output files | `false` |
| `--dry-run` | Simulate without writing | `false` |
| `--verbose` | Per-file decision log | `false` |
| `--include` | Only process these extensions | all supported |
| `--exclude` | Skip these extensions | none |
| `--ignore-dirs` | Skip directories by name | none |

---

## Presets

Presets apply a quality and resize profile in one flag. Manual flags always win over presets.

| Preset | WebP quality | AVIF quality | Max size |
|---|---|---|---|
| `seo` | 82 | 60 | 1920px wide |
| `ecommerce` | 80 | 58 | 1600×1600 |
| `thumbnail` | 72 | 50 | 600×600 |

```bash
# Preset applies defaults; manual flag overrides any of them
imag --to avif --input ./images --preset thumbnail --quality 65
```

---

## Format Auto Mode

With `--format auto`, imag picks the best target format based on the source:

| Source | Target |
|---|---|
| `png`, `gif`, `bmp` | `webp` — better for graphics and transparency |
| `jpg`, `jpeg`, `jfif`, `tif`, `tiff`, `heic`, `heif` | `avif` — better for photos |
| `webp`, `avif` | kept as-is — no pointless re-encoding |

---

## Quality Defaults

When `--quality` is not set, imag uses web-optimized defaults:

| Format | Default quality |
|---|---|
| WebP | 82 |
| AVIF | 60 |

---

## Examples

```bash
# Batch convert to AVIF with explicit quality
imag --to avif --input ./photos --quality 55

# Resize images to fit inside 1200×1200
imag --to webp --input ./products --max-width 1200 --max-height 1200

# Convert to a separate output folder, preserving directory structure
imag --to webp --input ./images --output ./optimized

# Convert a single file
imag --to avif --input ./banner.png --output ./dist/banner.avif

# Skip gif and bmp, process only jpg and png
imag --to webp --input ./assets --include png,jpg

# Ignore build artifacts during recursive walk
imag --to webp --input ./project --ignore-dirs node_modules,.git,dist,build

# Overwrite existing output files
imag --to webp --input ./images --overwrite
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

- [ ] Size comparison report (before / after)
- [ ] Configuration file (`imag.json`)
- [ ] Metadata strip / preserve
- [ ] Progress bar for large batches
- [ ] Distribution via Scoop, Homebrew, winget, Chocolatey
- [ ] Internal package refactor (`converter`, `cli`, `report`)

---

## Contributing

Contributions are welcome.

Good ways to help:

- Report bugs and edge cases
- Improve format support (especially HEIC/HEIF decode)
- Add tests with real image fixtures
- Suggest new presets or use-case flows
- Improve documentation

Please open an issue before submitting a large pull request.

---

## License

Source-available. Free for personal and non-commercial use.
Commercial use requires explicit permission from the author.

See [LICENSE](LICENSE) for full terms.
