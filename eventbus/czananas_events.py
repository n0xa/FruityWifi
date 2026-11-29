"""
Shared event emit for the CZAnanas event bus (docs/DESIGN-czananas.md §5.3).

Every producer -- the D-Bus daemon and each detector adapter -- normalizes to the
same small JSON event and publishes it two ways: stdout (captured by journald when
run as a systemd service) and a tailable JSONL feed the PHP UI can stream without
speaking D-Bus.
"""

import json
import os
import time

FEED_DIR = os.environ.get("CZ_EVENT_DIR", "/run/czananas")
FEED = os.path.join(FEED_DIR, "events.jsonl")


def emit(evt):
    """Publish one event: fill ts/v, print to stdout, append to the JSONL feed."""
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
