#!/usr/bin/env python3
"""
kismet -> CZAnanas event-bus adapter (docs/DESIGN-czananas.md §5.3).

kismet isn't on D-Bus -- it has its own REST API + websocket eventbus. This
adapter lifts kismet's events onto our bus: it polls kismet's REST API and
republishes its **alerts** (the WIDS signal -- deauth floods, rogue APs, ...) and
a periodic **status** heartbeat as normalized CZAnanas events. stdlib only.

Config (env):
  KISMET_URL     default http://127.0.0.1:2501
  KISMET_USER / KISMET_PASS   HTTP basic creds, or
  KISMET_APIKEY  a kismet API key (sent as the KISMET cookie)
  KISMET_POLL    seconds between polls (default 5)
"""

import base64
import os
import json
import ssl
import time
import urllib.error
import urllib.request

from czananas_events import emit

KISMET = os.environ.get("KISMET_URL", "http://127.0.0.1:2501").rstrip("/")
USER = os.environ.get("KISMET_USER", "")
PASS = os.environ.get("KISMET_PASS", "")
APIKEY = os.environ.get("KISMET_APIKEY", "")
POLL = float(os.environ.get("KISMET_POLL", "5"))

_SSL = ssl._create_unverified_context() if KISMET.startswith("https") else None


def kismet_get(path):
    req = urllib.request.Request(KISMET + path)
    if APIKEY:
        req.add_header("Cookie", "KISMET=" + APIKEY)
    elif USER:
        tok = base64.b64encode(("%s:%s" % (USER, PASS)).encode()).decode()
        req.add_header("Authorization", "Basic " + tok)
    with urllib.request.urlopen(req, timeout=10, context=_SSL) as r:
        return json.loads(r.read().decode("utf-8", "replace"))


def main():
    connected = False
    last_ts = 0.0
    seen = set()  # alert hashes already emitted (dedupe across the last-time window)
    emit({"type": "kismet.adapter.start", "source": "kismet", "url": KISMET})

    while True:
        try:
            st = kismet_get("/system/status.json")
            if not connected:
                emit({"type": "kismet.connected", "source": "kismet",
                      "version": st.get("kismet.system.version", "")})
                connected = True
            emit({"type": "kismet.status", "source": "kismet",
                  "devices": st.get("kismet.system.devices.count"),
                  "memory_rss": st.get("kismet.system.memory.rss")})

            alerts = kismet_get("/alerts/last-time/%d/alerts.json" % int(last_ts))
            if isinstance(alerts, dict):
                alerts = alerts.get("kismet.alert.list", [])
            for a in alerts:
                h = a.get("kismet.alert.hash")
                if h in seen:
                    continue
                seen.add(h)
                try:
                    ts = float(a.get("kismet.alert.timestamp", 0))
                except (TypeError, ValueError):
                    ts = 0.0
                if ts > last_ts:
                    last_ts = ts
                emit({"type": "kismet.alert", "source": "kismet",
                      "alert": a.get("kismet.alert.header", ""),
                      "class": a.get("kismet.alert.class", ""),
                      "severity": a.get("kismet.alert.severity"),
                      "text": a.get("kismet.alert.text", ""),
                      "src": a.get("kismet.alert.source_mac", ""),
                      "dst": a.get("kismet.alert.dest_mac", ""),
                      "bssid": a.get("kismet.alert.transmitter_mac", ""),
                      "channel": a.get("kismet.alert.channel", "")})

            if len(seen) > 5000:
                seen = set(list(seen)[2500:])

        except urllib.error.URLError as e:
            if connected:
                emit({"type": "kismet.disconnected", "source": "kismet",
                      "error": str(getattr(e, "reason", e))})
                connected = False
            # kismet not up yet / transient -- stay quiet and retry
        except Exception as e:  # noqa: BLE001 -- adapter must not die on a bad poll
            emit({"type": "kismet.adapter.error", "source": "kismet", "error": str(e)})

        time.sleep(POLL)


if __name__ == "__main__":
    main()
