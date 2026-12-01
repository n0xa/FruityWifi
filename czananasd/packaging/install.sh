#!/bin/bash
# Install czananasd (the CZAnanas control plane, DESIGN §5.7) on the field box.
# Run as root. Pass the path to the (arm64) binary, default ./czananasd.
set -euo pipefail

BIN="${1:-./czananasd}"
HERE="$(cd "$(dirname "$0")" && pwd)"

[ -x "$BIN" ] || { echo "binary not found/executable: $BIN" >&2; exit 1; }

# czconsole = the on-device operator group (also used by the kismet polkit rule).
getent group czconsole >/dev/null || groupadd -r czconsole

# The daemon runs as the web user; make sure it can hand the socket to czconsole.
id czananas >/dev/null 2>&1 || { echo "user czananas missing (run the web installer first)" >&2; exit 1; }
usermod -aG czconsole czananas

# Shared scope/pool conf dir (also written by the PHP gate).
install -d -o czananas -g czananas -m 0755 /usr/share/czananas/conf

install -m0755 "$BIN"                    /usr/local/bin/czananasd
install -m0644 "$HERE/czananasd.service" /etc/systemd/system/czananasd.service
install -m0644 "$HERE/49-czananasd.rules" /etc/polkit-1/rules.d/49-czananasd.rules

systemctl daemon-reload
systemctl enable --now czananasd.service
sleep 1
systemctl --no-pager --lines=0 status czananasd.service | head -4
echo "socket: $(ls -l /run/czananasd/czananasd.sock 2>/dev/null || echo MISSING)"
echo "czananasd installed."
