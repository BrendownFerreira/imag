# How to publish an imag release

Versioned guide for humans and agents. Local mirror also lives in `AGENTS.md` §9–10.

## Language

**GitHub-facing text is English by default:** commit messages, tag messages, release titles/bodies, PR titles.

Portuguese is fine for internal docs (`docs/prd`, `docs/sdd`, `docs/backlog`) and local `AGENTS.md` notes.

## What triggers the workflow

File: `.github/workflows/release.yml`

| Event | Creates a Release? |
|---|---|
| `git push origin main` | **No** |
| Push tag `v*` (e.g. `v0.2.0-beta`) | **Yes** |
| Actions → Release → Run workflow + version | **Yes** (creates tag if missing) |

### Prerelease vs green **Latest**

| Tag | Marked as | Repo UI |
|---|---|---|
| `v0.2.0-beta` (contains `-`) | Pre-release | Visible under Releases; **no** green Latest |
| `v0.2.0` (no pre suffix) | Full release | Can show as **Latest** |

If every release is `-beta`, the sidebar often shows tags + “Create a new release” without a Latest shortcut. That does **not** mean the Release failed — open https://github.com/BrendownFerreira/imag/releases

## Version sync (CLI + skill)

Before tagging, keep these aligned:

1. Root [`VERSION`](../VERSION) → exact tag string (e.g. `v0.2.1-beta`)
2. [`skills/imag/SKILL.md`](../skills/imag/SKILL.md) frontmatter:
   - `metadata.version`
   - `metadata.imag_cli_min` (usually same as VERSION)
3. Optional: note in [`skills/imag/references/cli-contract.md`](../skills/imag/references/cli-contract.md)
4. English commit + English tag message + English release body (workflow)

Agents compare `imag -version` to `imag_cli_min` and upgrade CLI if older.

## Recommended flow

```powershell
# bump VERSION + skill metadata, commit in English
go test ./...
git push origin main

# English tag message
git tag -a v0.2.1-beta -m "imag v0.2.1-beta"
git push origin v0.2.1-beta
```

Watch **GitHub → Actions → Release**.

## Artifacts

- `imag-<tag>-windows-amd64.exe`
- `imag-<tag>-linux-amd64`
- `imag-<tag>-darwin-amd64`
- `imag-<tag>-darwin-arm64`
- `SHA256SUMS.txt`

Binary embeds the tag (`imag -version`).

## Install from a release

1. Download the binary from [Releases](https://github.com/BrendownFerreira/imag/releases) (owner: **BrendownFerreira**).
2. Run `imag -install-path` or `imag -install-path -yes`.
3. New terminal → `imag -version`.

---

## Release line notes

### v0.2.1 (stable)

- First **non-prerelease** line eligible for GitHub **Latest**
- Export targets: **PNG** and **JPEG** (`-format png|jpeg|jpg` / `-to`)
- Preset JPEG quality (seo/ecommerce 85, thumbnail 75); PNG lossless
- JPEG alpha flattened on white; docs + agent skill updated

### v0.2.0-beta

Shipped since `v0.1.1-beta`:

- `-json` manifest with items + byte totals
- Human size report
- PATH: `-check-path`, `-install-path`
- Exit `2` on partial failure; non-TTY format default `auto`
- Docs layout: PRD / SDD / backlog

Known limitations: HEIC/HEIF decode partial; animated GIF → first frame; tiny files may grow.

> Pre-release tag: no green **Latest** badge until a non-`-beta` version is published.
