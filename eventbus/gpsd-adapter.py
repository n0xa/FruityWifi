#!/usr/bin/env python3
"""
gpsd -> CZAnanas event-bus adapter (docs/DESIGN-czananas.md §5.3).

Streams gpsd's JSON (TCP 2947) and republishes a compact `gps.status` event so
the on-screen app (§5.5) can show GPS fix state independently of kismet -- the
sat-dish status icon and the wardrive screen. stdlib only.

Emits `gps.status` every GPS_EMIT seconds:
  gpsd     -- connected to the gpsd daemon
  device   -- a GPS device is attached/known to gpsd
  silent   -- device is known but sending NO data (no TPV/SKY) -- a powered-off
              or disconnected receiver, as opposed to one that's still acquiring
  mode     -- 0/1 no fix, 2 = 2D, 3 = 3D
  lat/lon  -- last position (or null)
  sats     -- satellites used in the current solution
  sats_vis -- satellites in view

Config (env): GPSD_HOST (127.0.0.1), GPSD_PORT (2947), GPS_EMIT (3),
GPS_SILENT (seconds with no NMEA before a present device is flagged silent, 10).
"""

import json
import os
import socket
import time

from czananas_events import emit

HOST = os.environ.get("GPSD_HOST", "127.0.0.1")
PORT = int(os.environ.get("GPSD_PORT", "2947"))
EMIT = float(os.environ.get("GPS_EMIT", "3"))
SILENT_S = float(os.environ.get("GPS_SILENT", "10"))

WATCH = b'?WATCH={"enable":true,"json":true}\n'

GPS_KEYS = ("gpsd", "device", "mode", "lat", "lon", "sats", "sats_vis")


def publish(st, silent):
    emit({"type": "gps.status", "source": "gpsd", "silent": silent,
          **{k: st[k] for k in GPS_KEYS}})


def blank():
    return {"gpsd": False, "device": False, "mode": 0, "lat": None, "lon": None,
            "sats": 0, "sats_vis": 0}


def main():
    st = blank()
    last = 0.0
    last_report = 0.0  # last time a TPV/SKY arrived (receiver talking)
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
                last_report = time.time()  # grace period before "silent"
            except OSError:
                st = blank()
                publish(st, False)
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
                    last_report = time.time()
                    st["mode"] = o.get("mode", 0) or 0
                    if o.get("lat") is not None:
                        st["lat"] = round(o["lat"], 6)
                        st["lon"] = round(o.get("lon", 0.0), 6)
                elif cls == "SKY":
                    last_report = time.time()
                    sats = o.get("satellites", [])
                    if sats:  # some SKY reports carry only DOP, no satellite list
                        st["sats_vis"] = len(sats)
                        st["sats"] = sum(1 for s in sats if s.get("used"))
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
            silent = st["gpsd"] and st["device"] and (now - last_report > SILENT_S)
            publish(st, silent)
            last = now


if __name__ == "__main__":
    main()
