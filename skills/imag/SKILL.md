---
name: imag
description: >
  Optimize and batch-convert images to WebP/AVIF (SEO) and export PNG/JPEG using the imag CLI.
  Use when the user asks to compress images, convert PNG/JPG to WebP or AVIF, export to PNG or
  JPEG, optimize assets/public folders, prepare SEO/e-commerce images, dry-run image optimization,
  or save tokens by avoiding vision on binary images. Triggers: /imag, "convert to webp",
  "convert to avif", "export png", "export jpeg", "optimize images", "compress assets",
  "image CLI", "batch images".
metadata:
  version: "0.2.4"
  imag_cli_min: "v0.2.4"
  homepage: "https://github.com/BrendownFerreira/imag"
  repository: "https://github.com/BrendownFerreira/imag"
  license: "source-available"
---

# imag — agent skill

Local CLI for batch image conversion (**WebP / AVIF** for SEO, plus **PNG / JPEG** export). Prefer this over inventing ImageMagick pipelines or loading image bytes into the model.

**Source of truth:** https://github.com/BrendownFerreira/imag  
**Deep contract:** [references/cli-contract.md](references/cli-contract.md)  
**Install help:** [references/install.md](references/install.md)

## 0) Ensure CLI is available

```bash
imag -version
imag -check-path
```

| Result | Action |
|---|---|
| Command missing / not on PATH | Install CLI — see [references/install.md](references/install.md). Prefer GitHub Release binary or `go install github.com/BrendownFerreira/imag/cmd/imag@latest` |
| Version older than `metadata.imag_cli_min` | Tell the user the skill expects a newer CLI; **ask** if they want you to upgrade it (or they prefer to do it). Do **not** upgrade without a clear yes. |
| `on-path: true` | Proceed |
| JSON `update_available: true` or stderr `update available:` | **Notify the user** (installed → `latest_version` + Releases URL). **Ask** whether they want to update themselves **or** want you to update for them. Continue the current task with the installed binary. **Never** upgrade alone. |

### Update policy (non-negotiable)

When an update is available (JSON fields, stderr line, or skill `imag_cli_min` ahead of `imag -version`):

1. **Tell** the user clearly (versions + https://github.com/BrendownFerreira/imag/releases/latest).  
2. **Offer a choice**, e.g. stay as-is / they update later / you run the upgrade for them.  
3. **Wait for an explicit decision.** No silent `go install`, no silent download, no `-install-path -yes` “por precaução”.  
4. Only after **yes, you may update for me** (or equivalent), run **both** steps (Go alone is not enough if PATH has an older copy):

```bash
go install github.com/BrendownFerreira/imag/cmd/imag@latest
"$(go env GOPATH)/bin/imag" -install-path -yes
```

```powershell
go install github.com/BrendownFerreira/imag/cmd/imag@latest
& "$(go env GOPATH)\bin\imag.exe" -install-path -yes
```

`-install-path` overwrites the first `imag` on PATH with this binary (typical after `go install` into `GOPATH/bin`).  
5. Do **not** block conversion just because an update exists.

Never run `imag -install-path -yes` without **explicit user approval**.

## 1) Canonical commands

### Plan (no writes)

```bash
imag -format auto -input <path> -preset seo -dry-run -json \
  -ignore-dirs node_modules,.git,dist,build,.next
```

### Convert SEO (automation)

```bash
imag -format auto -input <path> -preset seo \
  -ignore-dirs node_modules,.git,dist,build,.next \
  -json -quiet
```

### Convert without touching sources

```bash
imag -format auto -input <src> -output <out-dir> -preset seo \
  -ignore-dirs node_modules,.git,dist,build,.next \
  -json -quiet
```

### Export classic formats (PNG / JPEG)

```bash
# Lossless PNG (keeps alpha)
imag -format png -input <src> -output <out-dir> -json -quiet

# JPEG (or -format jpg for .jpg extension). Alpha is flattened on white.
imag -format jpeg -input <src> -output <out-dir> -quality 85 -json -quiet
```

### Presets

| Preset | Use when |
|---|---|
| `seo` | general web / hero / content images |
| `ecommerce` | product photos, square-ish bounds |
| `thumbnail` | thumbs / small cards |

## 2) Rules (non-negotiable)

1. **Always** pass `-format` or `-to` when possible (non-TTY defaults to `auto`).
2. **Always** use `-json` for agent parsing; put human chatter on stderr only via CLI.
3. **Always** set `-ignore-dirs node_modules,.git,dist,build,.next` on app/repo roots.
4. Prefer **`-output`** when sources must stay clean.
5. Treat exit **`2`** or JSON `"ok": false` as task failure unless the user accepts partial results.
6. Map HTML/`src`/`srcset` from `items[].source` → `items[].target` after success.
7. Do **not** claim HEIC works if items show `failed`.
8. Do **not** open image binaries in vision just to “check compression” — read `bytes_*`.
9. Default delivery for web/SEO is **`auto` / webp / avif**. Use **`png` / `jpeg` / `jpg` only when the user asks for classic export**.
10. On `update_available` / newer skill min: **notify + ask** (user updates vs agent updates). Never upgrade without a decision.

## 3) Exit codes

| Code | Meaning |
|---|---|
| `0` | success |
| `1` | fatal (bad flags, missing path, single-file hard fail, install error) |
| `2` | partial failure in batch (`ok: false` in JSON) |

## 4) Formats

### Auto (SEO)

| Source | Target |
|---|---|
| png, gif, bmp | webp |
| jpg/jpeg/…, tiff, heic/heif | avif |
| webp, avif | skip re-encode |

### Explicit targets

| `-format` / `-to` | File ext | Notes |
|---|---|---|
| `webp` / `avif` | `.webp` / `.avif` | modern web |
| `png` | `.png` | lossless |
| `jpeg` | `.jpeg` | lossy; white matte if alpha |
| `jpg` | `.jpg` | same as jpeg encoder |

`-quality` affects WebP, AVIF, JPEG. PNG is lossless (quality is a report marker only).

## 5) After CLI or skill changes

If this skill’s `metadata.version` / `imag_cli_min` is newer than the installed binary, reinstall CLI from Releases or `go install …@latest`, then re-copy this skill from the repo (`scripts/install-skill.*`).

When **maintaining** the imag repository and cutting a release: bump root `VERSION`, this frontmatter, then tag (see repo `docs/RELEASE.md`). Git messages and release notes stay **English**.
