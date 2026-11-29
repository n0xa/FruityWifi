#!/usr/bin/env python3
"""
bettercap -> CZAnanas event-bus adapter (docs/DESIGN-czananas.md §5.3).

bettercap isn't on D-Bus -- it has `events.stream` and a REST API (the `api.rest`
module). This adapter polls bettercap's `/api/events` and republishes each event
(endpoint.new, net.sniff.*, wifi.client.new, sys.log, ...) as a normalized
`bettercap.<tag>` event. stdlib only.

Requires bettercap running with api.rest (the bettercap module's caplet can
enable it). Config (env):
  BC_URL   default http://127.0.0.1:8081  (NB: conzeil uses 8081; pick another)
  BC_USER / BC_PASS   api.rest credentials
  BC_POLL  seconds between polls (default 3)
"""

import base64
import hashlib
import json
import os
import ssl
import time
import urllib.error
import urllib.request

from czananas_events import emit

BC = os.environ.get("BC_URL", "http://127.0.0.1:8081").rstrip("/")
USER = os.environ.get("BC_USER", "")
PASS = os.environ.get("BC_PASS", "")
POLL = float(os.environ.get("BC_POLL", "3"))

_SSL = ssl._create_unverified_context() if BC.startswith("https") else None


def bc_get(path):
    req = urllib.request.Request(BC + path)
    if USER:
        tok = base64.b64encode(("%s:%s" % (USER, PASS)).encode()).decode()
        req.add_header("Authorization", "Basic " + tok)
    with urllib.request.urlopen(req, timeout=10, context=_SSL) as r:
        return json.loads(r.read().decode("utf-8", "replace"))


def _key(ev):
    raw = json.dumps([ev.get("tag"), ev.get("time"), ev.get("data")],
                     separators=(",", ":"), sort_keys=True, default=str)
    return hashlib.sha1(raw.encode()).hexdigest()


def main():
    connected = False
    seen = set()
    emit({"type": "bettercap.adapter.start", "source": "bettercap", "url": BC})

    while True:
        try:
            events = bc_get("/api/events")
            if not isinstance(events, list):
                events = []
            if not connected:
                emit({"type": "bettercap.connected", "source": "bettercap"})
                connected = True
            for ev in events:
                k = _key(ev)
                if k in seen:
                    continue
                seen.add(k)
                tag = ev.get("tag", "event")
                emit({"type": "bettercap." + tag, "source": "bettercap",
                      "tag": tag, "time": ev.get("time"), "data": ev.get("data")})
            if len(seen) > 8000:
                seen = set(list(seen)[4000:])
        except urllib.error.URLError as e:
            if connected:
                emit({"type": "bettercap.disconnected", "source": "bettercap",
                      "error": str(getattr(e, "reason", e))})
                connected = False
        except Exception as e:  # noqa: BLE001 -- adapter must survive a bad poll
            emit({"type": "bettercap.adapter.error", "source": "bettercap", "error": str(e)})
        time.sleep(POLL)


if __name__ == "__main__":
    main()
