#!/usr/bin/env bash
# Copy skills/imag into Claude / Grok / generic agent skill directories.
set -euo pipefail

SCOPE="user" # user | project
while [[ $# -gt 0 ]]; do
  case "$1" in
    --scope) SCOPE="$2"; shift 2 ;;
    --scope=*) SCOPE="${1#*=}"; shift ;;
    -h|--help)
      echo "Usage: $0 [--scope user|project]"
      exit 0
      ;;
    *) echo "Unknown arg: $1" >&2; exit 1 ;;
  esac
done

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
SKILL_SRC="$(cd "${SCRIPT_DIR}/.." && pwd)"
NAME="$(basename "$SKILL_SRC")"

if [[ ! -f "${SKILL_SRC}/SKILL.md" ]]; then
  echo "SKILL.md not found in ${SKILL_SRC}" >&2
  exit 1
fi

targets=()
if [[ "$SCOPE" == "project" ]]; then
  root="$(pwd)"
  targets+=(
    "${root}/.claude/skills/${NAME}"
    "${root}/.grok/skills/${NAME}"
    "${root}/.agents/skills/${NAME}"
  )
else
  home="${HOME}"
  targets+=(
    "${home}/.claude/skills/${NAME}"
    "${home}/.grok/skills/${NAME}"
    "${home}/.agents/skills/${NAME}"
  )
fi

copy_skill() {
  local dest="$1"
  mkdir -p "$(dirname "$dest")"
  rm -rf "$dest"
  mkdir -p "$dest"
  # portable copy without rsync dependency
  tar -C "$SKILL_SRC" -cf - . | tar -C "$dest" -xf -
  # drop scripts from optional hosts if you want lean install — keep them for reinstall
  echo "Installed skill → $dest"
}

for t in "${targets[@]}"; do
  copy_skill "$t"
done

echo "Scope: $SCOPE"
echo "Source: $SKILL_SRC"
if [[ -f "${SKILL_SRC}/../../VERSION" ]]; then
  echo "Repo VERSION: $(tr -d '[:space:]' < "${SKILL_SRC}/../../VERSION")"
elif [[ -f "${SKILL_SRC}/../VERSION" ]]; then
  echo "Repo VERSION: $(tr -d '[:space:]' < "${SKILL_SRC}/../VERSION")"
fi
echo "Done. Restart agent session or reload skills if needed."
