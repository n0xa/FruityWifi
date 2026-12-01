#!/bin/bash
# Install czananasd (the CZAnanas control plane, DESIGN §5.7) on the field box.
# Run as root. Pass the path to the (arm64) binary, default ./czananasd.
set -euo pipefail

BIN="${1:-./czananasd}"
HARVEST="${2:-$(dirname "$BIN")/cz-fakeap-harvest}"
BEACON="${3:-$(dirname "$BIN")/cz-fakeap-beacon}"
PORTAL="${4:-$(dirname "$BIN")/cz-portal}"
HERE="$(cd "$(dirname "$0")" && pwd)"

[ -x "$BIN" ] || { echo "binary not found/executable: $BIN" >&2; exit 1; }
[ -x "$HARVEST" ] || { echo "harvester not found/executable: $HARVEST" >&2; exit 1; }
[ -x "$BEACON" ] || { echo "beacon not found/executable: $BEACON" >&2; exit 1; }
[ -x "$PORTAL" ] || { echo "portal not found/executable: $PORTAL" >&2; exit 1; }

# dnsmasq is the FakeAP DHCP/DNS server (portal + gateway behaviors).
command -v dnsmasq >/dev/null || { echo "dnsmasq not installed (apt-get install dnsmasq)" >&2; exit 1; }
# Don't let a distro-managed dnsmasq instance fight ours for the iface.
systemctl is-enabled dnsmasq >/dev/null 2>&1 && { systemctl disable --now dnsmasq || true; }

# czconsole = the on-device operator group (also used by the kismet polkit rule).
getent group czconsole >/dev/null || groupadd -r czconsole

# The daemon runs as the web user; make sure it can hand the socket to czconsole.
id czananas >/dev/null 2>&1 || { echo "user czananas missing (run the web installer first)" >&2; exit 1; }
usermod -aG czconsole czananas

# Shared scope/pool conf dir (also written by the PHP gate) + fakeap conf + logs.
install -d -o czananas -g czananas -m 0755 /usr/share/czananas/conf
install -d -o czananas -g czananas -m 0755 /usr/share/czananas/conf/fakeap
install -d -o czananas -g czananas -m 0755 /usr/share/czananas/conf/stress
install -d -o czananas -g czananas -m 0755 /usr/share/czananas/logs

install -m0755 "$BIN"                     /usr/local/bin/czananasd
install -m0755 "$HARVEST"                 /usr/local/bin/cz-fakeap-harvest
install -m0755 "$BEACON"                  /usr/local/bin/cz-fakeap-beacon
install -m0755 "$PORTAL"                  /usr/local/bin/cz-portal
install -m0755 "$HERE/cz-fakeap-net"      /usr/local/sbin/cz-fakeap-net
install -m0755 "$HERE/cz-stress-run"      /usr/local/sbin/cz-stress-run
install -m0644 "$HERE/czananasd.service"  /etc/systemd/system/czananasd.service
install -m0644 "$HERE/49-czananasd.rules" /etc/polkit-1/rules.d/49-czananasd.rules
# FakeAP mode units (started on demand by czananasd via polkit).
install -m0644 "$HERE/cz-fakeap.target"          /etc/systemd/system/cz-fakeap.target
install -m0644 "$HERE/cz-fakeap-ap.service"      /etc/systemd/system/cz-fakeap-ap.service
install -m0644 "$HERE/cz-fakeap-harvest.service" /etc/systemd/system/cz-fakeap-harvest.service
install -m0644 "$HERE/cz-fakeap-beacon.service"  /etc/systemd/system/cz-fakeap-beacon.service
install -m0644 "$HERE/cz-fakeap-dhcp.service"    /etc/systemd/system/cz-fakeap-dhcp.service
install -m0644 "$HERE/cz-portal.service"         /etc/systemd/system/cz-portal.service
# Stress mode units (mdk3).
install -m0644 "$HERE/cz-stress.target"          /etc/systemd/system/cz-stress.target
install -m0644 "$HERE/cz-stress-run.service"     /etc/systemd/system/cz-stress-run.service

systemctl daemon-reload
systemctl enable czananasd.service
systemctl restart czananasd.service   # pick up a new binary on reinstall
sleep 1
systemctl --no-pager --lines=0 status czananasd.service | head -4
echo "socket: $(ls -l /run/czananasd/czananasd.sock 2>/dev/null || echo MISSING)"
echo "czananasd installed."
