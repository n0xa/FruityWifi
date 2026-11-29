#!/usr/bin/env python3
"""
kismet -> CZAnanas event-bus adapter (docs/DESIGN-czananas.md §5.3).

kismet isn't on D-Bus -- it has its own REST API + websocket eventbus. This
adapter lifts kismet's events onto our bus: it polls kismet's REST API and
republishes, as normalized CZAnanas events:
  - **alerts** (the WIDS signal -- deauth floods, rogue APs, ...),
  - a periodic **status** heartbeat,
  - **device.seen** for recently-active devices (APs + stations/clients), and
  - **packet.stats** -- aggregate packet rate + per-channel breakdown.
The last two feed the on-screen Scan screen's DEV and PKT views (§5.5). stdlib
only.

Config (env):
  KISMET_URL     default http://127.0.0.1:2501
  KISMET_USER / KISMET_PASS   HTTP basic creds, or
  KISMET_APIKEY  a kismet API key (sent as the KISMET cookie)
  KISMET_POLL    seconds between polls (default 5)
  KISMET_DEV_POLL  seconds between device polls (default 10)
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
DEV_POLL = float(os.environ.get("KISMET_DEV_POLL", "10"))

_SSL = ssl._create_unverified_context() if KISMET.startswith("https") else None

# Device fields pulled per device, aliased to short keys (Kismet field simplification).
DEV_FIELDS = [
    ["kismet.device.base.macaddr", "mac"],
    ["kismet.device.base.type", "type"],
    ["kismet.device.base.commonname", "name"],
    ["kismet.device.base.channel", "chan"],
    ["kismet.device.base.frequency", "freq"],
    ["kismet.device.base.signal/kismet.common.signal.last_signal", "sig"],
    ["kismet.device.base.packets.total", "pkts"],
    ["kismet.device.base.last_time", "last"],
]
TYPE_MAP = {
    "Wi-Fi AP": "AP", "Wi-Fi Client": "STA", "Wi-Fi Bridged": "BR",
    "Wi-Fi Device": "DEV", "Wi-Fi Ad-Hoc": "ADH", "Wi-Fi WDS": "WDS",
}


def _auth(req):
    if APIKEY:
        req.add_header("Cookie", "KISMET=" + APIKEY)
    elif USER:
        tok = base64.b64encode(("%s:%s" % (USER, PASS)).encode()).decode()
        req.add_header("Authorization", "Basic " + tok)


def kismet_get(path):
    req = urllib.request.Request(KISMET + path)
    _auth(req)
    with urllib.request.urlopen(req, timeout=10, context=_SSL) as r:
        return json.loads(r.read().decode("utf-8", "replace"))


def kismet_post(path, payload):
    data = ("json=" + json.dumps(payload)).encode()
    req = urllib.request.Request(KISMET + path, data=data)
    req.add_header("Content-Type", "application/x-www-form-urlencoded")
    _auth(req)
    with urllib.request.urlopen(req, timeout=15, context=_SSL) as r:
        return json.loads(r.read().decode("utf-8", "replace"))


def freq_to_chan(mhz):
    if mhz == 2484:
        return 14
    if 2412 <= mhz <= 2472:
        return (mhz - 2407) // 5
    if 5000 <= mhz < 5900:
        return (mhz - 5000) // 5
    if 5955 <= mhz <= 7115:
        return (mhz - 5950) // 5
    return 0


def chan_of(chan, freq):
    if chan:
        try:
            return int(chan)
        except (TypeError, ValueError):
            pass
    return freq_to_chan((freq or 0) // 1000)


def poll_devices():
    win = int(DEV_POLL) + 3
    devs = kismet_post("/devices/views/all/last-time/-%d/devices.json" % win,
                       {"fields": DEV_FIELDS})
    if not isinstance(devs, list):
        return
    for d in devs:
        mac = d.get("mac", "")
        if not mac:
            continue
        emit({"type": "device.seen", "source": "kismet",
              "mac": mac,
              "dtype": TYPE_MAP.get(d.get("type", ""), "?"),
              "name": d.get("name", ""),
              "chan": chan_of(d.get("chan", ""), d.get("freq", 0)),
              "sig": d.get("sig", 0) or 0,
              "pkts": d.get("pkts", 0) or 0,
              "last": d.get("last", 0)})


def poll_packets(dev_count):
    ch = kismet_get("/channels/channels.json")
    fm = ch.get("kismet.channeltracker.frequency_map", {}) or {}
    chans = []
    total60 = 0
    for _, rec in fm.items():
        prr = rec.get("kismet.channelrec.packets_rrd", {}) or {}
        minute = prr.get("kismet.common.rrd.minute_vec", []) or []
        last60 = sum(minute)
        now1 = prr.get("kismet.common.rrd.last_value_n1", 0) or 0
        if last60 <= 0 and now1 <= 0:
            continue
        cn = chan_of(rec.get("kismet.channelrec.channel", ""),
                     rec.get("kismet.channelrec.frequency", 0))
        chans.append({"ch": cn, "pkts": last60, "rate": now1})
        total60 += last60
    chans.sort(key=lambda c: c["pkts"], reverse=True)
    emit({"type": "packet.stats", "source": "kismet",
          "rate": round(total60 / 60.0),
          "total60": total60,
          "devices": dev_count,
          "channels": chans[:16]})


def main():
    connected = False
    last_ts = 0.0
    next_dev = 0.0
    seen = set()  # alert hashes already emitted (dedupe across the last-time window)
    emit({"type": "kismet.adapter.start", "source": "kismet", "url": KISMET})

    while True:
        try:
            st = kismet_get("/system/status.json")
            if not connected:
                emit({"type": "kismet.connected", "source": "kismet",
                      "version": st.get("kismet.system.version", "")})
                connected = True
            dev_count = st.get("kismet.system.devices.count")
            emit({"type": "kismet.status", "source": "kismet",
                  "devices": dev_count,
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

            # recon telemetry for the Scan screen (best-effort, never fatal)
            try:
                poll_packets(dev_count)
                now = time.time()
                if now >= next_dev:
                    poll_devices()
                    next_dev = now + DEV_POLL
            except Exception as e:  # noqa: BLE001
                emit({"type": "kismet.adapter.error", "source": "kismet",
                      "where": "recon", "error": str(e)})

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
