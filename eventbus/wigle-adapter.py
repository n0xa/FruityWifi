#!/usr/bin/env python3
"""
WiGLE -> CZAnanas event-bus adapter (docs/DESIGN-czananas.md §5.3/§5.5).

Polls WiGLE's /file/transactions REST endpoint and republishes the upload
history as `wigle.transactions` (+ a `wigle.status` heartbeat) so the on-screen
WIG tab can show what's queued/processing/done without talking to WiGLE itself.
Uploading is a separate, operator-triggered action (czananas-wigle-upload).
stdlib only.

Config (env, from /etc/czananas/wigle.env):
  WIGLE_NAME / WIGLE_TOKEN   WiGLE API name + token
  WIGLE_POLL                 seconds between polls (default 300)

The key metric per transaction is `discoveredGps` -- newly logged APs with a
location fix (WiGLE leaderboard points). genDiscoveredGps = cell towers,
btDiscoveredGps = bluetooth; status W = queued (wait = N ahead), P = processing
(percentDone), D = done, E = error.
"""

import base64
import json
import os
import time
import urllib.error
import urllib.request

from czananas_events import emit

NAME = os.environ.get("WIGLE_NAME", "")
TOKEN = os.environ.get("WIGLE_TOKEN", "")
POLL = float(os.environ.get("WIGLE_POLL", "900"))  # 15 min; WIG tab has an R refresh
API = "https://api.wigle.net/api/v2"
MAX_ITEMS = 20


def get(path):
    req = urllib.request.Request(API + path, headers={"Accept": "application/json"})
    tok = base64.b64encode(("%s:%s" % (NAME, TOKEN)).encode()).decode()
    req.add_header("Authorization", "Basic " + tok)
    with urllib.request.urlopen(req, timeout=20) as r:
        return json.loads(r.read().decode("utf-8", "replace"))


def trim(t):
    """Keep only the fields the WIG tab shows."""
    return {
        "transid": t.get("transid"),
        "file": t.get("fileName", ""),
        "status": t.get("status", ""),
        "pct": t.get("percentDone", 0),
        "wait": t.get("wait"),
        "gps": t.get("discoveredGps", 0),       # new geolocated APs (leaderboard)
        "totalGps": t.get("totalGps", 0),
        "gen": t.get("genDiscoveredGps", 0),     # new cell towers
        "bt": t.get("btDiscoveredGps", 0),       # new bluetooth
        "lastupdt": t.get("lastupdt", ""),
    }


def main():
    if not (NAME and TOKEN):
        # Not configured -- say so periodically so the UI can prompt, then idle.
        while True:
            emit({"type": "wigle.status", "source": "wigle", "configured": False})
            time.sleep(max(POLL, 60))

    emit({"type": "wigle.adapter.start", "source": "wigle"})
    while True:
        try:
            d = get("/file/transactions")
            res = d.get("results", []) if isinstance(d, dict) else []
            items = [trim(t) for t in res[:MAX_ITEMS]]
            user = res[0].get("username", "") if res else ""
            emit({"type": "wigle.status", "source": "wigle",
                  "configured": True, "online": True, "user": user})
            emit({"type": "wigle.transactions", "source": "wigle", "items": items})
        except urllib.error.HTTPError as e:
            emit({"type": "wigle.status", "source": "wigle", "configured": True,
                  "online": False, "error": "HTTP %d" % e.code})
        except urllib.error.URLError as e:
            emit({"type": "wigle.status", "source": "wigle", "configured": True,
                  "online": False, "error": str(getattr(e, "reason", e))[:80]})
        except Exception as e:  # noqa: BLE001 -- never die on a bad poll
            emit({"type": "wigle.status", "source": "wigle", "configured": True,
                  "online": False, "error": str(e)[:80]})
        time.sleep(POLL)


if __name__ == "__main__":
    main()
