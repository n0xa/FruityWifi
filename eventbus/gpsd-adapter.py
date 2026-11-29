#!/usr/bin/env python3
"""
gpsd -> CZAnanas event-bus adapter (docs/DESIGN-czananas.md §5.3).

Streams gpsd's JSON (TCP 2947) and republishes a compact `gps.status` event so
the on-screen app (§5.5) can show GPS fix state independently of kismet -- the
sat-dish status icon and the wardrive screen. stdlib only.

Emits `gps.status` every GPS_EMIT seconds:
  gpsd    -- connected to the gpsd daemon
  device  -- a GPS device is attached/known to gpsd
  mode    -- 0/1 no fix, 2 = 2D, 3 = 3D
  lat/lon -- last position (or null)
  sats    -- satellites used in the current solution

Config (env): GPSD_HOST (127.0.0.1), GPSD_PORT (2947), GPS_EMIT (3).
"""

import json
import os
import socket
import time

from czananas_events import emit

HOST = os.environ.get("GPSD_HOST", "127.0.0.1")
PORT = int(os.environ.get("GPSD_PORT", "2947"))
EMIT = float(os.environ.get("GPS_EMIT", "3"))

WATCH = b'?WATCH={"enable":true,"json":true}\n'

GPS_KEYS = ("gpsd", "device", "mode", "lat", "lon", "sats")


def publish(st):
    emit({"type": "gps.status", "source": "gpsd", **{k: st[k] for k in GPS_KEYS}})


def blank():
    return {"gpsd": False, "device": False, "mode": 0, "lat": None, "lon": None, "sats": 0}


def main():
    st = blank()
    last = 0.0
    buf = ""
    sock = None
    while True:
        if sock is None:
            try:
                sock = socket.create_connection((HOST, PORT), timeout=5)
                sock.sendall(WATCH)
                sock.settimeout(1.0)
                st = blank()
                st["gpsd"] = True
            except OSError:
                st = blank()
                publish(st)
                time.sleep(EMIT)
                continue

        try:
            data = sock.recv(4096)
            if not data:
                raise OSError("gpsd closed the connection")
            buf += data.decode("utf-8", "replace")
            while "\n" in buf:
                line, buf = buf.split("\n", 1)
                line = line.strip()
                if not line:
                    continue
                try:
                    o = json.loads(line)
                except ValueError:
                    continue
                cls = o.get("class")
                if cls == "DEVICES":
                    st["device"] = len(o.get("devices", [])) > 0
                elif cls == "TPV":
                    st["device"] = True
                    st["mode"] = o.get("mode", 0) or 0
                    if o.get("lat") is not None:
                        st["lat"] = round(o["lat"], 6)
                        st["lon"] = round(o.get("lon", 0.0), 6)
                elif cls == "SKY":
                    st["sats"] = sum(1 for s in o.get("satellites", []) if s.get("used"))
        except socket.timeout:
            pass
        except OSError:
            try:
                sock.close()
            except OSError:
                pass
            sock = None
            st["gpsd"] = False

        now = time.time()
        if now - last >= EMIT:
            publish(st)
            last = now


if __name__ == "__main__":
    main()
