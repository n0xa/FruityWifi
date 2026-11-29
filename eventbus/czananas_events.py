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


def trim_feed(retention_s):
    """Drop feed lines older than retention_s. Keeps the tmpfs feed bounded (the
    device.seen/packet.stats recon streams are high-volume and RAM is scarce).
    Best-effort and time-based: a handful of appends racing the rewrite may be
    lost, which is fine for telemetry. Default retention lives with the caller
    (eventd: CZ_FEED_RETENTION, 15 min)."""
    cutoff = time.time() - retention_s
    try:
        with open(FEED, "r", encoding="utf-8", errors="replace") as fh:
            lines = fh.readlines()
    except OSError:
        return
    kept = []
    for ln in lines:
        try:
            if json.loads(ln).get("ts", 0) >= cutoff:
                kept.append(ln)
        except (ValueError, TypeError):
            continue  # drop unparseable / partial lines
    if len(kept) == len(lines):
        return  # nothing aged out
    tmp = FEED + ".tmp"
    try:
        with open(tmp, "w", encoding="utf-8") as fh:
            fh.writelines(kept)
        os.replace(tmp, FEED)
    except OSError:
        try:
            os.unlink(tmp)
        except OSError:
            pass
