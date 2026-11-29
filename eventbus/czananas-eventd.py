#!/usr/bin/env python3
"""
czananas-eventd -- the CZAnanas event-bus daemon (MVP).

docs/DESIGN-czananas.md §5.3. Bridges D-Bus-native system/radio events into the
CZAnanas normalized event model. This first increment ingests NetworkManager
(the biggest native win: device state, new clients, APs seen), normalizes each
into a small JSON event, and:

  - prints it to stdout (captured by journald when run as a systemd service), and
  - appends it to a tailable JSONL feed the web UI can read for an SSE stream.

What comes next (not here yet): detector adapters that lift kismet/bettercap/WIDS
onto the bus, a rules engine that honours the §5.2 engagement scope, actions over
D-Bus+polkit (§5.4), and screen/speaker notifications.

Only the gi (PyGObject / Gio) binding is required -- no third-party deps.
"""

import json
import os
import time

import gi
gi.require_version("Gio", "2.0")
gi.require_version("GLib", "2.0")
from gi.repository import Gio, GLib  # noqa: E402

NM = "org.freedesktop.NetworkManager"
NM_PATH = "/org/freedesktop/NetworkManager"

FEED_DIR = os.environ.get("CZ_EVENT_DIR", "/run/czananas")
FEED = os.path.join(FEED_DIR, "events.jsonl")

# org.freedesktop.NetworkManager.Device NMDeviceState
NM_DEVICE_STATES = {
    0: "unknown", 10: "unmanaged", 20: "unavailable", 30: "disconnected",
    40: "prepare", 50: "config", 60: "need-auth", 70: "ip-config",
    80: "ip-check", 90: "secondaries", 100: "activated",
    110: "deactivating", 120: "failed",
}


def emit(evt):
    """Normalize + publish one event (stdout -> journald, and the JSONL feed)."""
    evt.setdefault("ts", round(time.time(), 3))
    evt.setdefault("v", 1)
    line = json.dumps(evt, separators=(",", ":"), ensure_ascii=False)
    print(line, flush=True)
    try:
        os.makedirs(FEED_DIR, exist_ok=True)
        with open(FEED, "a", encoding="utf-8") as fh:
            fh.write(line + "\n")
    except OSError:
        pass  # the feed is best-effort; stdout/journald is the source of truth


def _ssid_to_str(ay):
    try:
        return bytes(ay).decode("utf-8", "replace")
    except Exception:
        return ""


class EventD:
    def __init__(self):
        self.bus = Gio.bus_get_sync(Gio.BusType.SYSTEM, None)

    def _read_ap(self, ap_path):
        """Read the interesting properties of an NM AccessPoint object."""
        info = {"ssid": "", "bssid": "", "strength": None, "freq": None}
        try:
            res = self.bus.call_sync(
                NM, ap_path, "org.freedesktop.DBus.Properties", "GetAll",
                GLib.Variant("(s)", ("org.freedesktop.NetworkManager.AccessPoint",)),
                None, Gio.DBusCallFlags.NONE, 2000, None)
            props = res.unpack()[0]
            info["ssid"] = _ssid_to_str(props.get("Ssid", b""))
            info["bssid"] = props.get("HwAddress", "")
            info["strength"] = props.get("Strength")
            info["freq"] = props.get("Frequency")
        except GLib.Error:
            pass
        return info

    # --- D-Bus signal callbacks (Gio passes
    #     conn, sender, object_path, interface, signal, params, *user) ---

    def on_device_added(self, conn, sender, path, iface, signal, params, *user):
        emit({"type": "device.added", "source": "networkmanager",
              "device": params.unpack()[0]})

    def on_device_removed(self, conn, sender, path, iface, signal, params, *user):
        emit({"type": "device.removed", "source": "networkmanager",
              "device": params.unpack()[0]})

    def on_device_state(self, conn, sender, path, iface, signal, params, *user):
        new, old, reason = params.unpack()
        emit({"type": "device.state", "source": "networkmanager", "device": path,
              "state": NM_DEVICE_STATES.get(new, str(new)),
              "prev": NM_DEVICE_STATES.get(old, str(old)), "reason": reason})

    def on_ap_added(self, conn, sender, path, iface, signal, params, *user):
        ap = params.unpack()[0]
        emit({"type": "ap.seen", "source": "networkmanager", "device": path,
              "ap": ap, **self._read_ap(ap)})

    def run(self):
        sub = self.bus.signal_subscribe
        f = Gio.DBusSignalFlags.NONE
        sub(NM, NM, "DeviceAdded", NM_PATH, None, f, self.on_device_added)
        sub(NM, NM, "DeviceRemoved", NM_PATH, None, f, self.on_device_removed)
        sub(NM, NM + ".Device", "StateChanged", None, None, f, self.on_device_state)
        sub(NM, NM + ".Device.Wireless", "AccessPointAdded", None, None, f, self.on_ap_added)
        emit({"type": "eventd.start", "source": "czananas-eventd",
              "subscribed": ["device.added", "device.removed", "device.state", "ap.seen"]})
        GLib.MainLoop().run()


if __name__ == "__main__":
    EventD().run()
