#!/usr/bin/env bash

# install-macos.sh - build AgentDiff from this checkout and install it
#
# Usage: scripts/install-macos.sh [folder]
#
# The folder is /Applications by default. macOS opens the app without the
# Privacy & Security step, because an app built on this Mac is not marked as
# downloaded from the internet.

set -euo pipefail

fail() {
  echo "install-macos.sh: $1" >&2
  exit 1
}

FOLDER="${1:-/Applications}"

[[ "$(uname -s)" == "Darwin" ]] || fail "this script only installs on macOS"
command -v go >/dev/null || fail "go is not on PATH"
[[ -d "$FOLDER" ]] || fail "$FOLDER is not a folder"
[[ -w "$FOLDER" ]] || fail "no permission to write in $FOLDER"

FOLDER=$(cd "$FOLDER" && pwd)
APP="$FOLDER/AgentDiff.app"
cd "$(dirname "$0")/.."

# The work folder is next to the app, so each mv below is a rename on one disk.
WORK=$(mktemp -d "$FOLDER/.agentdiff-install.XXXXXX")

# A run that stops between the two renames puts the installed app back.
cleanup() {
  if [[ -d "$WORK/old.app" && ! -e "$APP" ]]; then
    mv "$WORK/old.app" "$APP"
  fi
  rm -rf "$WORK"
}
trap cleanup EXIT

GOFLAGS=-tags=mygo_nowebview go tool mygo build -skip-dmg -o "$WORK/build"

BUILT=("$WORK"/build/darwin-*/AgentDiff.app)
codesign --verify --deep --strict "${BUILT[0]}" || fail "the build has no valid signature"

if [[ -e "$APP" ]]; then
  mv "$APP" "$WORK/old.app"
fi
mv "${BUILT[0]}" "$APP"

echo "Installed $APP from $(git describe --tags --always --dirty)"
if pgrep -qf "^$APP/Contents/MacOS/AgentDiff"; then
  echo "AgentDiff is running. Quit it and open it again to use the new build."
fi
