#!/usr/bin/env bash
# Install imag CLI: go install (+ PATH sync) or GitHub release binary.
set -euo pipefail

REPO="BrendownFerreira/imag"
MODULE="github.com/${REPO}/cmd/imag"

log() { printf '%s\n' "$*" >&2; }

need_cmd() {
  command -v "$1" >/dev/null 2>&1
}

go_bin_imag() {
  local gopath bin
  gopath="$(go env GOPATH 2>/dev/null | awk -F: '{print $1}')"
  [[ -n "$gopath" ]] || return 1
  bin="${gopath}/bin/imag"
  [[ -x "$bin" ]] || return 1
  printf '%s\n' "$bin"
}

preferred_gobin() {
  local dir
  for dir in "${HOME}/.local/bin" "${HOME}/bin" "${HOME}/go/bin"; do
    case ":${PATH}:" in
      *":${dir}:"*) ;;
      *) continue ;;
    esac
    mkdir -p "$dir" 2>/dev/null || continue
    if touch "${dir}/.imag-write-test" 2>/dev/null; then
      rm -f "${dir}/.imag-write-test"
      printf '%s\n' "$dir"
      return 0
    fi
  done
  return 1
}

install_with_go() {
  if ! need_cmd go; then
    return 1
  fi

  local gobin fresh
  if gobin="$(preferred_gobin)"; then
    log "GOBIN=${gobin} (user bin already on PATH — go install updates command in place)"
    export GOBIN="$gobin"
  else
    log "GOBIN not forced; go install → \$(go env GOPATH)/bin"
    unset GOBIN || true
  fi

  log "Installing via: go install ${MODULE}@latest"
  go install "${MODULE}@latest"

  if [[ -n "${GOBIN:-}" && -x "${GOBIN}/imag" ]]; then
    fresh="${GOBIN}/imag"
  else
    fresh="$(go_bin_imag || true)"
  fi

  if [[ -n "${fresh:-}" ]]; then
    log "Syncing global PATH entry from: ${fresh}"
    "${fresh}" -install-path -yes || log "Warning: -install-path failed; run: ${fresh} -install-path -yes"
  else
    log "Warning: could not find imag after go install"
  fi
  return 0
}

install_from_release() {
  if ! need_cmd curl; then
    log "curl not found; install Go or download a binary from https://github.com/${REPO}/releases"
    return 1
  fi
  local tag name url tmp dest os arch
  tag="$(curl -fsSL "https://api.github.com/repos/${REPO}/releases/latest" 2>/dev/null | sed -n 's/.*"tag_name": "\([^"]*\)".*/\1/p' | head -1 || true)"
  if [[ -z "${tag:-}" ]]; then
    tag="$(curl -fsSL "https://api.github.com/repos/${REPO}/releases" | sed -n 's/.*"tag_name": "\([^"]*\)".*/\1/p' | head -1 || true)"
  fi
  if [[ -z "${tag:-}" ]]; then
    log "Could not resolve latest release tag"
    return 1
  fi
  log "Latest release tag: $tag"
  os="$(uname -s | tr '[:upper:]' '[:lower:]')"
  arch="$(uname -m)"
  case "$os" in
    linux) os=linux ;;
    darwin) os=darwin ;;
    *) os=linux ;;
  esac
  case "$arch" in
    x86_64|amd64) arch=amd64 ;;
    arm64|aarch64) arch=arm64 ;;
    *) arch=amd64 ;;
  esac
  if [[ "$os" == "darwin" && "$arch" == "arm64" ]]; then
    name="imag-${tag}-darwin-arm64"
  elif [[ "$os" == "darwin" ]]; then
    name="imag-${tag}-darwin-amd64"
  else
    name="imag-${tag}-linux-amd64"
  fi
  url="https://github.com/${REPO}/releases/download/${tag}/${name}"
  tmp="$(mktemp)"
  log "Downloading $url"
  curl -fsSL -o "$tmp" "$url"
  dest="${HOME}/.local/bin"
  mkdir -p "$dest"
  install -m 0755 "$tmp" "${dest}/imag"
  rm -f "$tmp"
  log "Installed: ${dest}/imag"
  "${dest}/imag" -install-path -yes || true
}

if install_with_go; then
  log "go install + PATH sync finished."
  if command -v imag >/dev/null 2>&1; then
    imag -version || true
    imag -check-path || true
  elif fresh="$(go_bin_imag)"; then
    log "Note: open a new shell if PATH is stale. Binary: ${fresh}"
    "${fresh}" -version || true
  fi
  exit 0
fi

log "go not available; trying GitHub Releases…"
install_from_release
log "Done. Open a new shell if needed, then: imag -version"
