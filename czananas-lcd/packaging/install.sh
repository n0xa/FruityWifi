#!/bin/sh
# Install czananas-lcd into the Cardputer Zero's APPLaunch menu.
#
# APPLaunch scans /usr/share/APPLaunch/applications/*.desktop, validates each
# Exec against its DesktopExecIsSafe allowlist, then fork-execs the chosen app
# and blocks until it exits (resetting the panel afterward). So the app must be
# a resident loop that returns on Back/Esc -- which czananas-lcd is.
#
# The launcher icon is the 100x100 PNG shipped beside this script
# (packaging/czananas-lcd.png), rendered from the Hex Menu design artboard
# (packaging/icon-src.html); the Go `-icon` mode is only a code-drawn fallback.
#
# Usage: build the arm64 binary, then run this on the device (needs sudo):
#   CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" \
#       -o czananas-lcd ./cmd/czananas-lcd
#   sudo sh packaging/install.sh czananas-lcd
set -eu

HERE=$(dirname "$0")
BIN="${1:-czananas-lcd}"
ICON="${2:-$HERE/czananas-lcd.png}"
APPDIR=/usr/share/APPLaunch

install -m0755 "$BIN"  /usr/local/bin/czananas-lcd
install -m0644 "$ICON" "$APPDIR/share/images/czananas-lcd.png"
install -m0644 "$HERE/czananas-lcd.desktop" "$APPDIR/applications/czananas-lcd.desktop"

echo "installed. restart the launcher to pick it up:"
echo "  XDG_RUNTIME_DIR=/run/user/\$(id -u) systemctl --user restart APPLaunch.service"
