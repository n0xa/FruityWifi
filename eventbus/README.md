# CZAnanas event bus

The normalizing event daemon from `docs/DESIGN-czananas.md` §5.3.

`czananas-eventd.py` subscribes to **D-Bus-native** system/radio events
(NetworkManager to start) and republishes them in one normalized JSON event
model, to:

- **stdout** → journald (when run as the `czananas-eventd.service` unit); query
  with `journalctl -u czananas-eventd -f`, and
- a **tailable JSONL feed** at `/run/czananas/events.jsonl` that the web UI can
  stream (SSE) without speaking D-Bus itself.

## Event shape
```json
{"v":1,"ts":1764300000.12,"type":"ap.seen","source":"networkmanager",
 "device":"/org/.../Devices/2","ap":"/org/.../AccessPoint/7",
 "ssid":"CorpNet","bssid":"aa:bb:cc:dd:ee:ff","strength":62,"freq":2437}
```
Types so far: `eventd.start`, `device.added`, `device.removed`, `device.state`,
`ap.seen`.

## Adapters (lift non-D-Bus producers onto the bus)
- **kismet** — `kismet-adapter.py` (built): polls kismet's REST API, republishes
  its **alerts** (WIDS: deauth floods, rogue APs, ...) as `kismet.alert` and a
  `kismet.status` heartbeat. Creds via `KISMET_USER`/`KISMET_PASS` or
  `KISMET_APIKEY` (see `kismet-adapter.service` / `/etc/czananas/kismet-adapter.env`).
- TODO: bettercap (`events.stream`), the WIDS detectors (`detectdeauth`/
  `detectrogue`), rfkill (netlink).

## Roadmap (not built yet)
- **Rules** that match events and honour the §5.2 engagement scope.
- **Actions** over D-Bus + polkit (§5.4) — e.g. deauth-detected → scoped response.
- **Notifications** on the onboard screen + speaker, and the web SSE feed.
- Structured journald fields (via `python3-systemd`) for `journalctl` field queries.

## Run
```sh
# manual
python3 eventbus/czananas-eventd.py

# as a service
sudo cp eventbus/czananas-eventd.py /usr/share/czananas/eventbus/
sudo cp eventbus/czananas-eventd.service /etc/systemd/system/
sudo systemctl daemon-reload && sudo systemctl enable --now czananas-eventd
journalctl -u czananas-eventd -f
```

Requires only `python3-gi` (PyGObject); no third-party deps.
