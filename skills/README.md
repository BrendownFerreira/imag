# Agent skills for imag

This folder is the **canonical skill package** so coding agents (Claude Code, Grok CLI, Cursor, Codex, etc.) can install and use `imag` correctly.

| Path | Role |
|---|---|
| [`imag/SKILL.md`](imag/SKILL.md) | Skill body (when/how to run the CLI) |
| [`imag/references/cli-contract.md`](imag/references/cli-contract.md) | Stable flags, JSON schema, exit codes |
| [`imag/references/install.md`](imag/references/install.md) | How to install CLI + skill |
| [`imag/scripts/`](imag/scripts/) | Install / check helpers |
| [`../VERSION`](../VERSION) | Single version string for releases + skill |

## Install the skill (copy into your agent host)

### One-liner (from a clone of this repo)

**Windows (PowerShell):**

```powershell
git clone https://github.com/BrendownFerreira/imag.git
cd imag
.\skills\imag\scripts\install-skill.ps1 -Scope User
.\skills\imag\scripts\install-cli.ps1
```

**Unix (bash):**

```bash
git clone https://github.com/BrendownFerreira/imag.git
cd imag
./skills/imag/scripts/install-skill.sh --scope user
./skills/imag/scripts/install-cli.sh
```

### What “install skill” does

Copies `skills/imag/` to host skill directories (when they exist or are created):

| Host | User scope | Project scope |
|---|---|---|
| Claude Code | `~/.claude/skills/imag/` | `.claude/skills/imag/` |
| Grok CLI | `~/.grok/skills/imag/` | `.grok/skills/imag/` |
| Generic / multi | `~/.agents/skills/imag/` | `.agents/skills/imag/` |

Then the agent loads `/imag` or auto-invokes from the skill `description`.

### Install CLI only

```powershell
.\skills\imag\scripts\install-cli.ps1
# or
go install github.com/BrendownFerreira/imag/cmd/imag@latest
```

```bash
./skills/imag/scripts/install-cli.sh
# or download from GitHub Releases
```

### Verify

```bash
imag -version          # should match or exceed VERSION (min)
imag -check-path
# skill files present under your host skills dir
```

## Version sync (maintainers)

On every release:

1. Set root [`VERSION`](../VERSION) to the tag (e.g. `v0.2.1-beta`).
2. Update frontmatter in `skills/imag/SKILL.md` (`metadata.version`, `metadata.imag_cli_min`).
3. Update “Compatible CLI” line in `references/cli-contract.md` if needed.
4. Tag + push → GitHub Release (see [`docs/RELEASE.md`](../docs/RELEASE.md)).

Agents: if `imag -version` is older than `metadata.imag_cli_min`, **upgrade the CLI** before converting (do not invent flags).

## Market compatibility notes

- Skill format: YAML frontmatter + markdown body (`name` + `description`) — works with Grok and Claude-style skill loaders.
- No MCP required: agents run the `imag` binary via shell.
- CLI outputs: **WebP / AVIF** (SEO `auto`) and classic **PNG / JPEG** export (`-format png|jpeg|jpg`).
- Optional later: thin MCP server can wrap the same CLI contract without replacing this skill.
