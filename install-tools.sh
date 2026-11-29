#!/bin/bash
#
# install-tools.sh -- install the heavy module backends, safely.
#
# The main installer only pulls the small, low-memory backends. The offensive
# toolkit below is large (metasploit-framework + beef-xss alone are ~2 GB and
# build ruby gems), and installing it all in one apt transaction OOM-kills a
# RAM-constrained board such as the Cardputer Zero / Pi Zero 2 W (~512 MB).
#
# So this script installs ONE package per apt transaction, runs `apt-get clean`
# between each, skips anything already installed, and uses --no-install-
# recommends. It is still memory-hungry per package: make sure you have swap
# (see the warning below) before running it, and run it while nothing else
# heavy is going.
#
# Usage:  sudo ./install-tools.sh            # install all missing backends
#         sudo ./install-tools.sh --heavy-only
#         sudo ./install-tools.sh --light-only
#
# Most of these packages live in the Kali repositories; on a plain Debian host
# the missing ones are skipped (non-fatal) and those modules run without a
# backend.

set -u

if [ "$(id -u)" != "0" ]; then
    echo "Run as root (sudo ./install-tools.sh)." >&2
    exit 1
fi

# --- RAM/swap sanity check -------------------------------------------------
mem_kb=$(awk '/^MemTotal:/{print $2}' /proc/meminfo)
swap_kb=$(awk '/^SwapTotal:/{print $2}' /proc/meminfo)
total_mb=$(( (mem_kb + swap_kb) / 1024 ))
echo "RAM+swap available: ${total_mb} MB"
if [ "$total_mb" -lt 2048 ]; then
    echo
    echo "WARNING: under 2 GB of RAM+swap. Installing metasploit-framework or"
    echo "beef-xss here can still exhaust memory and wedge the device."
    echo "Add swap first, e.g.:"
    echo "    sudo fallocate -l 2G /swapfile && sudo chmod 600 /swapfile"
    echo "    sudo mkswap /swapfile && sudo swapon /swapfile"
    echo
    printf "Continue anyway? [y/N] "
    read -r ans
    case "$ans" in
        y|Y) ;;
        *) echo "Aborted."; exit 1 ;;
    esac
fi

# Package sets.
# conntrack: captive/phishing/recon/sshuttle. isc-dhcp-client: dhclient for the
# supplicant module. (giskismet, used by the kismet module, is not packaged on
# current Kali, so it is intentionally absent.)
LIGHT="nmap ngrep tcpdump dsniff tor openvpn autossh sshuttle macchanger net-tools wireless-tools iw wpasupplicant squid conntrack isc-dhcp-client"
# hostapd-mana: the karma/mana AP backend (coexists with base hostapd).
MEDIUM="bettercap mdk3 kismet responder ettercap-text-only sslstrip mitmproxy hostapd-mana"
HEAVY="metasploit-framework beef-xss"

case "${1:-all}" in
    --light-only) SETS="$LIGHT" ;;
    --heavy-only) SETS="$HEAVY" ;;
    all|"")       SETS="$LIGHT $MEDIUM $HEAVY" ;;
    *) echo "Unknown option: $1" >&2; exit 1 ;;
esac

apt-get update

installed=0
skipped=0
failed=""
for pkg in $SETS; do
    if dpkg -s "$pkg" >/dev/null 2>&1; then
        echo "  already installed: $pkg"
        skipped=$((skipped + 1))
        continue
    fi
    echo "--------------------------------"
    echo "Installing: $pkg"
    echo "--------------------------------"
    if apt-get -y --no-install-recommends install "$pkg"; then
        installed=$((installed + 1))
    else
        echo "  FAILED (skipped): $pkg"
        failed="$failed $pkg"
    fi
    apt-get clean
done

echo
echo "=============================================="
echo "Done. installed=$installed  already-present=$skipped"
[ -n "$failed" ] && echo "failed/unavailable:$failed"
echo "=============================================="
