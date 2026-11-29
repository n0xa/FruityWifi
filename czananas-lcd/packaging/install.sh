#!/bin/sh
# Install czananas-lcd into the Cardputer Zero's APPLaunch menu.
#
# APPLaunch scans /usr/share/APPLaunch/applications/*.desktop, validates each
# Exec against its DesktopExecIsSafe allowlist, then fork-execs the chosen app
# and blocks until it exits (resetting the panel afterward). So the app must be
# a resident loop that returns on Back/Esc -- which czananas-lcd is.
#
# Usage: build the arm64 binary, then run this on the device (needs sudo):
#   CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" \
#       -o czananas-lcd ./cmd/czananas-lcd
#   ./czananas-lcd -icon czananas-lcd.png          # regenerate the icon
#   sudo sh packaging/install.sh czananas-lcd czananas-lcd.png
set -eu

BIN="${1:-czananas-lcd}"
ICON="${2:-czananas-lcd.png}"
APPDIR=/usr/share/APPLaunch
HERE=$(dirname "$0")

install -m0755 "$BIN"  /usr/local/bin/czananas-lcd
install -m0644 "$ICON" "$APPDIR/share/images/czananas-lcd.png"
install -m0644 "$HERE/czananas-lcd.desktop" "$APPDIR/applications/czananas-lcd.desktop"

echo "installed. restart the launcher to pick it up:"
echo "  XDG_RUNTIME_DIR=/run/user/\$(id -u) systemctl --user restart APPLaunch.service"
