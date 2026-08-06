# Install imag CLI + skill

Repo: https://github.com/BrendownFerreira/imag

## A) Install CLI (required)

### Option 1 — GitHub Release binary (recommended)

1. Open https://github.com/BrendownFerreira/imag/releases  
2. Download for your OS, e.g. `imag-v0.2.0-beta-windows-amd64.exe`  
3. Rename to `imag` / `imag.exe`  
4. Place on PATH **or** run:

```bash
imag -install-path          # interactive
imag -install-path -yes     # only with user approval
```

### Option 2 — Go (recommended recipe)

`go install` alone only updates `GOPATH/bin` (or `GOBIN`). If you once ran `-install-path`, PATH often still hits an **older copy** first (e.g. `~/.local/bin`).

**Always pair update + PATH sync:**

```bash
go install github.com/BrendownFerreira/imag/cmd/imag@latest
"$(go env GOPATH)/bin/imag" -install-path -yes
imag -version
imag -check-path   # same-binary: true
```

```powershell
go install github.com/BrendownFerreira/imag/cmd/imag@latest
& "$(go env GOPATH)\bin\imag.exe" -install-path -yes
imag -version
imag -check-path
```

What `-install-path` does after a mismatch:

1. Sees PATH resolves a **different** file than this process  
2. **Overwrites that PATH file** with this binary (so `imag` is the new one)  
3. Or copies into a writable user bin already on PATH / appends PATH if needed  

**Helper scripts** (`install-cli.ps1` / `install-cli.sh`) already run `go install` then `-install-path -yes`. Prefer them when possible.

Optional: set `GOBIN` to a user bin **already on PATH** (e.g. `~/.local/bin`) so `go install` updates the command in place — the scripts try this automatically.

### Option 3 — scripts from a clone

```bash
# Unix
./skills/imag/scripts/install-cli.sh

# Windows PowerShell
.\skills\imag\scripts\install-cli.ps1
```

Scripts try: `go install`, else download latest Release asset for the current OS.

### Verify CLI

```bash
imag -version
imag -check-path
```

## B) Install skill into agent hosts

From a clone of this repository:

```bash
# Unix — user-wide (Claude + Grok + generic when dirs exist)
./skills/imag/scripts/install-skill.sh --scope user

# project-only
./skills/imag/scripts/install-skill.sh --scope project
```

```powershell
.\skills\imag\scripts\install-skill.ps1 -Scope User
.\skills\imag\scripts\install-skill.ps1 -Scope Project
```

Targets (created as needed):

- `~/.claude/skills/imag/` or `.claude/skills/imag/`
- `~/.grok/skills/imag/` or `.grok/skills/imag/`
- `~/.agents/skills/imag/` or `.agents/skills/imag/`

## C) Agent checklist after install

1. `imag -version` works  
2. Skill directory contains `SKILL.md`  
3. Run a dry-run on a sample folder with `-json`  
4. If CLI version &lt; skill `imag_cli_min`, upgrade CLI first  

## D) Without cloning (manual)

1. Install CLI via Release or `go install`  
2. Copy folder `skills/imag/` from the GitHub repo into your host skills path  
3. Keep `references/` next to `SKILL.md` (relative links)
