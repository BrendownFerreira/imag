# How to publish an imag release

Versioned guide for humans and agents. Local mirror also lives in `AGENTS.md` §9–10.

## Language

**GitHub-facing text is English by default:** commit messages, tag messages, release titles/bodies, PR titles.

Portuguese is fine for internal docs (`docs/prd`, `docs/sdd`, `docs/backlog`) and local `AGENTS.md` notes.

## Preferred path: **local build + API upload**

GitHub Actions hosted runners have been unreliable for this repo (jobs stuck in queue / “not acquired by runner”).  
**Default:** build multi-platform binaries on a developer machine and publish the Release via GitHub API (or `gh release create`).

Use **Actions only as fallback** if local cross-compile or upload fails.

### A) Primary — local release (recommended)

```powershell
# 1) Sync versions, commit in English, push main
# VERSION, skills/imag/SKILL.md, cli-contract, release notes

go test ./...
git push origin main

$tag = "v0.2.2"   # example
git tag -a $tag -m "imag $tag"
git push origin $tag

# 2) Cross-compile (CGO off; pure Go + purego encoders)
$dist = "dist-release"
Remove-Item -Recurse -Force $dist -ErrorAction SilentlyContinue
New-Item -ItemType Directory $dist | Out-Null

foreach ($t in @(
  @{ goos="windows"; goarch="amd64"; ext=".exe" },
  @{ goos="linux";   goarch="amd64"; ext="" },
  @{ goos="darwin";  goarch="amd64"; ext="" },
  @{ goos="darwin";  goarch="arm64"; ext="" }
)) {
  $out = Join-Path $dist ("imag-{0}-{1}-{2}{3}" -f $tag, $t.goos, $t.goarch, $t.ext)
  $env:GOOS = $t.goos; $env:GOARCH = $t.goarch; $env:CGO_ENABLED = "0"
  go build -trimpath -ldflags "-s -w -X main.version=$tag" -o $out ./cmd/imag
}
Remove-Item Env:GOOS, Env:GOARCH, Env:CGO_ENABLED -ErrorAction SilentlyContinue

# SHA256SUMS.txt (same layout as Linux sha256sum)
Get-ChildItem $dist -File | Sort-Object Name | ForEach-Object {
  "{0}  {1}" -f (Get-FileHash $_.FullName -Algorithm SHA256).Hash.ToLower(), $_.Name
} | Set-Content (Join-Path $dist "SHA256SUMS.txt") -Encoding ascii

# 3) Create GitHub Release (stable = no hyphen in tag → not prerelease)
# With GitHub CLI:
#   gh release create $tag ./dist-release/* --title "imag $tag" --notes-file notes.md
# Or REST: POST /repos/{owner}/{repo}/releases then upload assets to upload_url
```

Release body should be **English**, focused on user-facing changes. Mark `prerelease: false` for tags without `-` (e.g. `v0.2.2`).

Do **not** commit `dist-release/`; keep it local (or add to `.gitignore` if it keeps showing up).

### B) Fallback — GitHub Actions

File: `.github/workflows/release.yml`

| Event | Creates a Release? |
|---|---|
| `git push origin main` | **No** |
| Push tag `v*` | **Yes** (if runners pick up the job) |
| Actions → Release → Run workflow + version | **Yes** (creates tag if missing) |

If Actions fails (queue timeout, runner not acquired, 5xx):

1. Cancel the run  
2. Use **path A** (local build + API)  
3. Do **not** delete a good tag just to re-trigger CI unless necessary  

### Prerelease vs green **Latest**

| Tag | Marked as | Repo UI |
|---|---|---|
| `v0.2.0-beta` (contains `-`) | Pre-release | Visible under Releases; **no** green Latest |
| `v0.2.2` (no pre suffix) | Full release | Can show as **Latest** |

## Version sync (CLI + skill)

Before tagging, keep these aligned:

1. Root [`VERSION`](../VERSION) → exact tag string (e.g. `v0.2.4`)
2. [`cmd/imag/VERSION`](../cmd/imag/VERSION) → **same string** (embedded for `go install`)
3. [`skills/imag/SKILL.md`](../skills/imag/SKILL.md) frontmatter:
   - `metadata.version`
   - `metadata.imag_cli_min` (usually same as VERSION)
4. Optional: note in [`skills/imag/references/cli-contract.md`](../skills/imag/references/cli-contract.md)
5. English commit + English tag message + English release body

Agents compare `imag -version` to `imag_cli_min` and may **notify** about updates (see skill update policy). They must not silent-upgrade.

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

### v0.2.4 (stable)

- **PATH sync after `go install`:** `-install-path` overwrites the first PATH `imag` when it differs from this binary
- `imag -version` / `-check-path` report `path-mismatch` + refresh hint
- Update tips include: `go install` **then** `"$(go env GOPATH)/bin/imag" -install-path -yes`
- `install-cli.ps1` / `install-cli.sh`: prefer `GOBIN` on an existing user PATH bin, then always run `-install-path -yes`
- E2E-tested locally before release

### v0.2.3 (stable)

- **`go install` reports a real version** via embedded `cmd/imag/VERSION` (no longer stuck on `dev` without ldflags)
- Docs: PATH shadowing when `~/.local/bin` (from `-install-path`) masks `GOPATH/bin` after `go install`
- Keep root `VERSION` and `cmd/imag/VERSION` in sync on every release

### v0.2.2 (stable)

- **Update awareness (agents + humans):** after conversion, optional JSON `update_available` + `latest_version` when a newer stable GitHub Latest exists
- With `-json`, the same tip is also printed on **stderr** (stdout stays pure JSON)
- Skill policy: **notify the user and ask** (self-update vs agent updates) — never auto-upgrade without an explicit decision
- Does **not** change exit codes; does **not** install anything by itself
- Release process docs: **local build primary**, Actions fallback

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
