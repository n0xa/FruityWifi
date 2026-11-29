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
- **kismet** — `kismet-adapter.py`: polls kismet's REST API, republishes its
  **alerts** (WIDS: deauth floods, rogue APs) as `kismet.alert` + a `kismet.status`
  heartbeat. Creds via `KISMET_USER`/`KISMET_PASS` or `KISMET_APIKEY`.
- **bettercap** — `bettercap-adapter.py`: polls bettercap's `/api/events`
  (`api.rest` module) and republishes each `{tag,time,data}` as `bettercap.<tag>`
  (endpoint.new, net.sniff.\*, ...). Creds via `BC_USER`/`BC_PASS`, `BC_URL`
  (NB: conzeil uses :8081 — pick another port).
- TODO: the WIDS detectors (`detectdeauth`/`detectrogue`, once py3-ported), rfkill.

## Rules engine
`czananas-rules.py` tails the feed, matches rules (`CZ_RULES`, default
`/etc/czananas/rules.json`, hot-reloaded), and on a match:
- emits a **`notify`** event (for the screen/speaker + web UI), and
- optionally runs a **Bash payload** (`"run": ...`, with event fields as `CZ_EVT_*`).

A rule with `"scoped": true` consults the **§5.2 engagement scope** and only acts
when the event's target MAC/SSID is in scope (fail-closed) — so a WIDS-triggered
response can't fire outside the engagement. Default rules in `rules.default.json`.

## Roadmap (not built yet)
- **Notification sink** on the onboard screen + speaker (consumes `notify` events).
- **Privileged actions** over D-Bus + polkit (§5.4) rather than Bash-as-nobody.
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
