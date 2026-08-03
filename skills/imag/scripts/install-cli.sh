#!/usr/bin/env bash
# Install imag CLI: prefer go install, else GitHub release binary.
set -euo pipefail

REPO="BrendownFerreira/imag"
MODULE="github.com/${REPO}/cmd/imag"

log() { printf '%s\n' "$*" >&2; }

need_cmd() {
  command -v "$1" >/dev/null 2>&1
}

install_with_go() {
  if ! need_cmd go; then
    return 1
  fi
  log "Installing via: go install ${MODULE}@latest"
  go install "${MODULE}@latest"
  return 0
}

detect_asset() {
  local os arch
  os="$(uname -s | tr '[:upper:]' '[:lower:]')"
  arch="$(uname -m)"
  case "$os" in
    linux) os=linux ;;
    darwin) os=darwin ;;
    msys*|mingw*|cygwin*) os=windows ;;
    *) log "Unsupported OS: $os"; return 1 ;;
  esac
  case "$arch" in
    x86_64|amd64) arch=amd64 ;;
    arm64|aarch64) arch=arm64 ;;
    *) log "Unsupported arch: $arch"; return 1 ;;
  esac
  if [[ "$os" == "windows" ]]; then
    echo "imag-*-windows-amd64.exe"
  elif [[ "$os" == "darwin" && "$arch" == "arm64" ]]; then
    echo "imag-*-darwin-arm64"
  elif [[ "$os" == "darwin" ]]; then
    echo "imag-*-darwin-amd64"
  else
    echo "imag-*-linux-amd64"
  fi
}

install_from_release() {
  if ! need_cmd curl; then
    log "curl not found; install Go or download a binary from https://github.com/${REPO}/releases"
    return 1
  fi
  local api asset_pattern tag name url tmp dest
  api="https://api.github.com/repos/${REPO}/releases/latest"
  # fallback: list releases and pick first (may be prerelease-only)
  if ! tag="$(curl -fsSL "$api" 2>/dev/null | sed -n 's/.*"tag_name": "\([^"]*\)".*/\1/p' | head -1)"; then
    tag="$(curl -fsSL "https://api.github.com/repos/${REPO}/releases" | sed -n 's/.*"tag_name": "\([^"]*\)".*/\1/p' | head -1)"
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
  log "Ensure ${dest} is on PATH, then: imag -version"
}

if install_with_go; then
  log "Done. Run: imag -version && imag -check-path"
  if command -v imag >/dev/null 2>&1; then
    imag -version || true
  else
    log "Note: imag not on PATH yet — add \$(go env GOPATH)/bin"
  fi
  exit 0
fi

log "go not available; trying GitHub Releases…"
install_from_release
log "Done. Open a new shell if needed, then: imag -version"
