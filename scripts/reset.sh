#!/usr/bin/env bash
# reset.sh — Stop Ollama, remove ~/.ollama, and wipe Katha app data on disk.
#
# Paths match internal/storage/appdata/appdata.go and app.go (settings / credentials).
#
# Does NOT remove macOS Keychain items for Katha (GitHub PATs, etc.).
# On macOS, attempts `brew uninstall` for Ollama (cask and formula); does not remove a
# standalone Ollama.app that was never installed via Homebrew.
#
# Usage:
#   ./scripts/reset.sh              # interactive: type DELETE to confirm
#   ./scripts/reset.sh --yes        # non-interactive
#   RESET_YES=1 ./scripts/reset.sh  # same as --yes

set -euo pipefail

log() {
  printf '\n==> %s\n' "$1"
}

warn() {
  printf '\nWARNING: %s\n' "$1" >&2
}

usage() {
  cat <<'EOF'
Usage: reset.sh [--yes]

  --yes       Skip confirmation (also: RESET_YES=1)
  -h, --help  Show this help

Removes Ollama data (~/.ollama), attempts brew uninstall on macOS, and wipes Katha dirs.
EOF
}

AUTO_YES=0
for arg in "$@"; do
  case "$arg" in
    --yes) AUTO_YES=1 ;;
    -h | --help)
      usage
      exit 0
      ;;
    *)
      printf 'Unknown option: %s\n' "$arg" >&2
      usage >&2
      exit 1
      ;;
  esac
done

if [[ "${RESET_YES:-}" == "1" ]]; then
  AUTO_YES=1
fi

os="$(uname -s)"
case "$os" in
  Darwin | Linux) ;;
  *)
    printf 'Unsupported OS: %s\n' "$os" >&2
    exit 1
    ;;
esac

warn_running_processes() {
  if pgrep -fl '[Kk]atha' >/dev/null 2>&1 || pgrep -fl wails >/dev/null 2>&1; then
    warn "Katha or wails-related processes appear to be running. Quit the app before reset to avoid corrupt SQLite."
  fi
  if pgrep -fl '[o]llama' >/dev/null 2>&1; then
    warn "Ollama appears to be running; attempting to stop it before deletion."
  fi
}

stop_ollama_darwin() {
  osascript -e 'quit app "Ollama"' 2>/dev/null || true
  killall Ollama 2>/dev/null || true
  pkill -f '[o]llama serve' 2>/dev/null || true
  if command -v brew >/dev/null 2>&1; then
    brew services stop ollama 2>/dev/null || true
  fi
}

stop_ollama_linux() {
  if command -v systemctl >/dev/null 2>&1; then
    systemctl --user stop ollama 2>/dev/null || true
  fi
  pkill -f '[o]llama serve' 2>/dev/null || true
}

stop_ollama() {
  log "Stopping Ollama (best effort)"
  case "$os" in
    Darwin) stop_ollama_darwin ;;
    Linux) stop_ollama_linux ;;
  esac
}

uninstall_ollama_brew_darwin() {
  if ! command -v brew >/dev/null 2>&1; then
    return 0
  fi
  log "Uninstalling Ollama via Homebrew (best effort)"
  brew uninstall --cask ollama 2>/dev/null || true
  brew uninstall ollama 2>/dev/null || true
}

katha_paths() {
  case "$os" in
    Darwin)
      printf '%s\n' "${HOME}/Library/Application Support/Katha"
      ;;
    Linux)
      if [[ -n "${XDG_DATA_HOME:-}" ]]; then
        printf '%s\n' "${XDG_DATA_HOME}/katha"
      else
        printf '%s\n' "${HOME}/.local/share/katha"
      fi
      printf '%s\n' "${HOME}/.config/Katha"
      ;;
  esac
}

rm_rf_if_exists() {
  local p="$1"
  if [[ -e "$p" ]]; then
    log "Removing: $p"
    rm -rf "$p"
  else
    log "Skipping (not found): $p"
  fi
}

warn_ollama_models_env() {
  if [[ -z "${OLLAMA_MODELS:-}" ]]; then
    return 0
  fi
  local default_root="${HOME}/.ollama"
  local custom="${OLLAMA_MODELS}"
  custom="${custom%/}"
  default_root="${default_root%/}"
  if [[ "$custom" != "$default_root" ]]; then
    warn "OLLAMA_MODELS is set to ${OLLAMA_MODELS} — model blobs may remain there after ~/.ollama is removed."
  fi
}

warn_running_processes
warn_ollama_models_env

OLLAMA_HOME="${HOME}/.ollama"

log "This will permanently delete:"
printf '  %s\n' "$OLLAMA_HOME"
while IFS= read -r line; do
  [[ -n "$line" ]] && printf '  %s\n' "$line"
done <<< "$(katha_paths)"

if [[ "$AUTO_YES" -ne 1 ]]; then
  printf '\nType DELETE to confirm: '
  read -r reply
  if [[ "$reply" != "DELETE" ]]; then
    printf 'Aborted.\n'
    exit 1
  fi
fi

stop_ollama

case "$os" in
  Darwin) uninstall_ollama_brew_darwin ;;
esac

rm_rf_if_exists "$OLLAMA_HOME"

while IFS= read -r kpath; do
  [[ -z "$kpath" ]] && continue
  rm_rf_if_exists "$kpath"
done <<< "$(katha_paths)"

log "Done. (macOS Keychain entries for Katha were not removed.)"
