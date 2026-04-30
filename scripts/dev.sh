#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

log() {
  printf "\n==> %s\n" "$1"
}

clean() {
  log "Cleaning build artifacts"
  rm -rf "frontend/dist"
  rm -rf "build/bin"
}

build() {
  log "Building frontend dependencies"
  cd "frontend"
  npm install
  npm run build
  cd "$ROOT_DIR"

  log "Building Wails app"
  wails build -clean
}

run() {
  log "Running Wails app"
  wails dev
}

cmd="${1:-all}"
case "$cmd" in
  clean) clean ;;
  build) build ;;
  run) run ;;
  all)
    clean
    build
    run
    ;;
  *)
    echo "Usage: $0 [clean|build|run|all]"
    exit 1
    ;;
esac
