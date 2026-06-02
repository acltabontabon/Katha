#!/usr/bin/env bash
# Build the Katha macOS desktop app (.dmg):
#   1. Compile the GraalVM native backend (includes the React build).
#   2. Copy the native binary into desktop/resources/ for electron-builder to bundle.
#   3. Run electron-builder (unsigned, arm64) to produce desktop/dist/Katha-<version>-arm64.dmg.
#
# Prereqs: GraalVM JDK 25 (JAVA_HOME), Node, and `npm ci` already run in desktop/.
set -euo pipefail

DESKTOP_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
ROOT_DIR="$(cd "$DESKTOP_DIR/.." && pwd)"
SERVER_DIR="$ROOT_DIR/katha-server"

: "${JAVA_HOME:=$HOME/.sdkman/candidates/java/current}"
export JAVA_HOME

echo "==> Building native backend (GraalVM)…"
( cd "$SERVER_DIR" && ./mvnw -B -Pnative native:compile -DskipTests )

echo "==> Copying native binary into desktop/resources/…"
mkdir -p "$DESKTOP_DIR/resources"
cp "$SERVER_DIR/target/katha-server" "$DESKTOP_DIR/resources/katha-server"

echo "==> Packaging .dmg with electron-builder (unsigned, arm64)…"
( cd "$DESKTOP_DIR" && CSC_IDENTITY_AUTO_DISCOVERY=false npm run dist )

echo "==> Done. Artifact(s):"
ls -1 "$DESKTOP_DIR"/dist/*.dmg
