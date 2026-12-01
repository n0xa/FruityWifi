# CZAnanas — Design Note

> Status: **draft / living document**. Working name **CZAnanas** (a hard fork of
> the abandoned `xtr4nge/FruityWifi`, see issue #1). This note is the design
> target the rebrand/CI repo will be built from. Dates are absolute.
> Last updated: 2026-11-28.

## 1. What this is

A single-purpose, pocket-sized Linux operations platform built on the **M5
Cardputer Zero** (~$89) running a Kali-based Raspberry-Pi-class arm64 image. It
is a daily-carry field tool spanning four jobs:

- **Amateur-radio SIGINT** (separate SDR toolchain; out of scope for this doc).
- **Network / attack-surface testing** (the author's employer-authorized audits).
- **Field forensics** (separate toolset).
- **Wireless security testing — both directions:**
  - **WIDS** — passive detection of hostile Wi-Fi activity.
  - **Offensive** — rogue-AP / capture tooling to *validate* findings during
    **authorized** engagements.

CZAnanas is specifically the **wireless** surface of that platform: the web UI,
module system, and the attack/defend wireless capabilities.

### Competitive baseline

The nearest commercial target is the **Hak5 Wi-Fi Pineapple Pager** (~$400). Its
wireless engine is **PineAP (8th generation)**. CZAnanas's **minimum baseline is
to meet PineAP 8th-gen pound-for-pound**, on an $89 board, while adding things
the Pineapple does not do (WIDS, SIGINT, field forensics) and keeping the whole
thing open and auditable.

## 2. Hardware context (and why it drives the architecture)

| Resource | Reality | Consequence |
|---|---|---|
| RAM | **~414 MB** | The real constraint. A 2 GB swapfile is mandatory; never bulk-install heavy toolkits in one apt transaction (OOM — see `install-tools.sh`). |
| Disk | 32 GB+ cards, base image ~15 GB | "All the room in the world" is **disk, not RAM**. Bundle generously. |
| Radios | onboard `wlan0`/`wlan1` **+ USB Ralink RT5572** (rt2800usb, monitor/AP/injection capable) | The CZ already has the Pineapple's multi-radio topology. This is the enabler for radio roles (§5.1). |
| I/O | onboard **screen + speaker** | Native on-device alerting (ringtone / on-screen) — the event bus (§5.3) payoff. |

The field box of record is `kali@192.168.1.129` (`m5cz-kali`); see the project
memory / `docs/DEPLOY-kali-cardputer.md`.

## 3. PineAP 8th-gen capability map vs CZAnanas

Legend: ✅ par-or-better · 🟡 capability present, needs integration/UI · 🔴 gap.

| PineAP pillar | What it does | CZAnanas coverage | Status |
|---|---|---|---|
| **Rogue AP + "Impersonate All"** | Answer probe requests for any ESSID (karma) | `karma`, `mana`, `hostapd-mana` (installed) | ✅ |
| **SSID Impersonation Pool** | Harvest probed SSIDs; beacon the pool as lures | `mana` (harvest/beacon), `mdk3` (beacon flood) — no pool-management UI | 🟡 |
| **Recon** | Real-time RF map of APs + their clients | `kismet` (engine), `hopper` (channel hop) — no single pane | 🟡 |
| **Clients** | List / track / deauth clients | `kismet`, `stalker` (presence), `devicefinder` (DF), `mdk3 -d` | 🟡 |
| **Precision Scope Filtering** | Client-MAC **and** SSID allow/deny so engagement only touches in-scope targets (collateral-damage prevention) | `mgmt` = hostapd station (client-MAC) whitelist/blacklist only; **per-module, client-side, not centrally enforced** | 🟡→🔴 (see §5.2) |
| **Handshakes** | WPA handshake + PMKID + WPA-Enterprise credential capture | **Solved at OS layer by `wifite3`** (→ `.hc22000`, offline GPU crack). No in-UI module. | ✅ (external) |
| **Evil Portal** | Captive portal, templates, capture | `captive`, `phishing`, `fruitydns`, `fruityproxy` | ✅ |
| **Deauth** | Client deauthentication | `mdk3 -d` | ✅ (UI thin) |
| **Real-Time Event Alerting** | Passive airspace watcher → match activity → fire Bash payload → notify (ringtone / on-screen) | detectors exist (`detectdeauth`, `detectrogue`, kismet alerts); no event→action→notify pipeline | 🟡 (see §5.3) |
| **Logging / Campaigns / Cabinet** | Event log, reporting, file mgmt | per-module logs only | 🟡 |

### Honest bottom line

CZAnanas is **already at or past parity** on rogue-AP/karma, evil-portal,
DNS-spoof, and deauth; it **exceeds** the Pineapple with a genuine **WIDS** side;
and the one real *capability* gap (handshake/PMKID/crack) is **already solved** on
the CZ by `wifite3`. Everything remaining is **glue over existing capability** or
**platform plumbing** — not new attack modules.

## 4. The wifite3 situation (solved, with a caveat)

`wifite3` (3rd-gen wifite) already runs well on the CZ and owns the full capture
→ crack loop: it **blacklists the kernel Wi-Fi module and takes userspace control**
of the adapter for monitoring/injection, captures handshakes/PMKID, and exports
`.hc22000` (hashcat mode 22000) for offline GPU cracking. Proven end-to-end
against a lab network.

The *interesting* part is the **blacklist-and-re-plug** dance: wifite3 demands
**exclusive, kernel-unmanaged control of a radio**. That is fundamentally
incompatible with the PineAP/mana stack wanting the same radio for an AP at the
same time. **One radio = one mode.** This is the problem §5.1 exists to solve.

Consequences:
- A **wifite3 on-screen UI** (separate effort) is the right first target: it's
  local and does not care if the attack radio drops and re-enumerates.
- A **wifite3 web plugin** is harder and is **gated on radio roles (§5.1)**:
  if capture ran on the same radio carrying the management session, launching it
  would sever the link driving it. Feasible only once management is pinned to a
  different radio than the one wifite3 grabs.

## 5. Platform primitives

Three primitives keep falling out of the parity features. Build these first;
the PineAP-style features then become *configuration on a platform* rather than
one-off modules.

### 5.1 Radio roles (adapter arbitration)

A single, enforced notion of **which adapter is doing what**:

- **Management** — the link the web UI / operator session rides on. Pin to an
  onboard radio (`wlan0`/`wlan1`) so it is never disrupted by attack activity.
- **Attack / AP** — the rogue-AP / karma / deauth surface.
- **Capture / monitor** — handed exclusively to the active capture tool
  (`wifite3`, kismet monitor, airodump), hot-swappable, may blacklist/re-plug.

Rules: one owner per radio at a time; a module must *acquire* its radio role and
is refused if the radio is held by another mode. This is how CZAnanas gets the
Pineapple's mgmt/attack/monitor separation out of the hardware it already has,
and it is the precondition for the wifite3 web plugin.

### 5.2 Engagement scope (fail-closed, enforced everywhere)

**The most important control in the whole system.** A single **engagement
scope** = client-MAC allow/deny **and** SSID allow/deny, **default-deny**, that
**every offensive module consults before it acts**:

- `karma`/`mana` will not answer a probe or beacon at an out-of-scope SSID/client.
- `mdk3` will not deauth anything outside the scope.
- the portal will not serve out-of-scope clients.

Why this is a hard requirement, not a feature:
- **Collateral-damage prevention** — a karma lure must not grab a bystander's
  phone. On a public RF medium this is the line between an authorized test and
  an offense.
- **Evidence of scope adherence** — the scope + per-action logs are the
  operator's proof that an engagement stayed in bounds.

Today only `mgmt` does client-MAC ACL, per-module. The gap is **central
enforcement** and the **SSID dimension**. CZAnanas must not ship an offensive
action path that can fire outside the scope object.

**Two axes** (`conf/engagement-scope.json`):

- **mode — *which*:** `whitelist` engages only the listed MAC/SSID; `blacklist`
  engages everything *except* the listed devices/SSIDs (protect guest wifi,
  fragile gear). Factory default is `""` — **undefined → fail-closed**; nothing
  offensive runs.
- **`allow_broadcast` — *how*:** broadcast-destination techniques (whole-AP
  deauth, loud-mana, beacon floods) are **refused unless explicitly enabled**.
  Scope still bounds *which* AP a broadcast is aimed at — an AP-scoped deauth is
  spoofed from the target AP, on its channel, to its own associated stations, so
  it cannot reach a bystander network. An **untargeted sweep** (amok, no AP
  target) has nothing for the scope to constrain: it needs `allow_broadcast`
  **and** is refused under whitelist.

`scope_can_run($s, kind)` classifies each action `passive` (always) / `targeted`
(configured) / `broadcast` (configured + `allow_broadcast`) / `untargeted`
(+ not-whitelist); the `scope_to_*` translators emit each tool's native filter
(hostapd `macaddr_acl`, mdk3 `-b`/`-w`/`-f`, bettercap `arp.spoof.targets/whitelist`).

**First-run gate (not an optional page):** the device ships with no scope, so the
operator is *forced* to define one before anything is usable — on the **web** a
`scope_setup.php` step right after the forced password change (`login_check.php`
confines the session until a mode is set), and on the **LCD** a scope screen
before the hex menu renders. Default selection is **whitelist**. This keeps the
public fork fail-closed by default while leaving the real tool fully capable once
the operator makes an explicit, logged choice.

### 5.3 Event bus (detect → match → act → notify)

Decompose "Real-Time Event Alerting" into a reusable pipeline: detectors publish
events → rules match (honouring §5.2 scope) → actions run → notifications surface
on the CZ's native **screen + speaker**, the web UI, and the log. This is where
the WIDS differentiator and the onboard hardware converge into something the
Pineapple markets but CZAnanas can do better, because it has real detectors
feeding it.

**Transport: use D-Bus natively where it is native, and bridge where it isn't.**
The honest split is what decides the design:

- **System/radio events are D-Bus-native — subscribe, get them for free.**
  NetworkManager (device state, new client/connection, AP add/remove),
  systemd-logind (suspend/resume, sessions), BlueZ (adapter + device discovery,
  for the SIGINT side), UPower (battery). No plumbing — match signals by
  interface/path.
- **RF/WIDS events are NOT on D-Bus — they need a thin adapter.** kismet has its
  own REST + websocket eventbus; bettercap has `events.stream`; `mdk3`/airodump/
  the `scan-*.py` detectors emit text; `rfkill` is `/dev/rfkill` netlink. Each
  needs a small adapter to lift its events onto our bus. That bridge exists no
  matter which transport we pick; D-Bus doesn't remove it.
- **Actions go out over D-Bus + polkit — which is the §5.4 privilege model.**
  Firing a scoped response (deauth-detected → scoped counter-action) is an
  unprivileged request → polkit rule → cap-scoped systemd unit. Same mechanism
  conzeil already uses; the §5.2 scope object is consulted first.

**Shape: a small normalizing daemon, not the web layer.**
- PHP is a weak D-Bus client, so the web UI consumes a **summarized feed**
  (SSE/websocket) from the daemon, never raw D-Bus.
- A `czananas-eventd` daemon normalizes both halves (D-Bus system signals +
  detector adapters) into one event model, applies rules + scope, drives the
  screen/speaker, and exposes the web feed.
- D-Bus is **not a firehose**: push *derived* events ("deauth storm", "target MAC
  seen", "rogue AP", "AP seen"), never raw frames; high-rate capture stays in the
  tool and the adapter emits summaries.
- **journald is the event store**: events are logged as structured journal
  entries (custom fields + a stable `MESSAGE_ID`), giving free persistence,
  `journalctl` querying, and remote forwarding; the daemon subscribes via
  sd-journal.

So the bus is: D-Bus for the system-event inputs and the action/authorization
path, a normalizing daemon in front, adapters for the RF/WIDS producers, journald
for persistence. Not raw D-Bus end-to-end — the most important producers don't
speak it and the UI is PHP.

### 5.4 Privilege model — per-tool scoped units, not web-as-root

**The direction that retires issue #2.** Today the module stack is "web = root":
every privileged action runs through `exec_fruitywifi()` →
`sudo sh -c "$exec"`, the `fruitywifi` service user is `NOPASSWD:ALL`, and to
make raw-radio tools work from the web UI the php-fpm unit itself was granted
`ReadWritePaths=/usr/share/czananas` and `RestrictAddressFamilies=AF_PACKET`.
So the **network-facing web worker effectively holds raw-packet access and a
shell path to root** — and `sudo sh -c "$exec"` with interpolated input is a
command-injection surface on top. The bettercap/mana/mdk3 modules all launch
this way right now; it works, but it is exactly the wrong posture.

The target is the model conzeil already uses for kismet (its
`conzeil-kismet@<iface>.service`, the reference implementation sitting on the
field box):

- **One single-purpose systemd unit per privileged tool**, parameterized per
  interface (`czananas-mana@wlan1`, `czananas-mdk3@wlan1`, …).
- The unit holds **only the capabilities that tool needs**
  (`CAP_NET_ADMIN`/`CAP_NET_RAW` as `AmbientCapabilities`, a tight
  `CapabilityBoundingSet`), runs as a **dedicated unprivileged user**, not root.
- The web layer **invokes it via a narrow polkit rule**
  (`systemctl start/stop czananas-<tool>@<iface>`) — it never holds the
  capabilities itself, never shells out as root, and passes the interface as a
  unit instance, not as interpolated shell.

Why it is strictly better: least privilege (caps scoped to the tool, not the
whole web server), no `NOPASSWD:ALL` shell-injection-to-root path, per-unit
auditability in the journal, and the config lives in the unit instead of being
assembled into a shell string. conzeil's comment says it plainly: the caps live
in the single-purpose unit *"so the network-facing web worker never holds
them."*

Migration: as each module moves to a scoped unit + polkit rule, drop its
`exec_fruitywifi` path; once they are all moved, remove the `AF_PACKET` drop-in
and shrink the sudoers grant. CZAnanas cannot hard-depend on conzeil's own units
(conzeil is the author's personal build), but it adopts the same **pattern**.
§5.7 names the orchestrator that invokes these units and centralizes the
scope/arbiter logic — the `czananasd` daemon — so no client ever holds the caps.

### 5.5 On-screen app (`czananas-lcd`) — a thin display client, not a rewrite

The Cardputer Zero's onboard screen is the operator surface in the field (no
attached keyboard/monitor). CZAnanas drives it with a **new, purpose-built Go
app** — `czananas-lcd` — informed by the author's `conzeil` proof-of-concept but
sharing **no code or packages** with it. The decision that frames everything
below: **the PHP web stack stays the backend; the on-screen app is a
display-only client.** A Go backend rewrite was considered and rejected — the
module suite, `engagement_scope.php`, auth and the `ws_action` API are already
debugged on the box and a port buys no capability. The one thing a rewrite would
have fixed — "web = root" — is fixed by §5.4 regardless of language.

Three seams, each a lesson from conzeil, none of it conzeil's code:

- **Render — pure-Go framebuffer, no CGo.** The st7789v is a real Linux
  framebuffer (RGB565, **320×170**); the app finds it **by driver name**
  (`st7789`, since the `/dev/fbN` index isn't stable across images), draws into
  an off-screen `image.RGBA` with `image/draw` + **embedded Go Mono** faces, and
  blits RGB565 each frame via `syscall` ioctls. Reimplemented `fb`/`lcd`/`img`
  packages — this is why Go: it cross-compiles to the Pi from any dev OS **as
  long as we avoid CGo**.
- **Control — the app holds no privilege and no logic.** It drives the existing
  FruityWiFi PHP over **localhost HTTP**: start/stop/config modules and read/set
  the §5.2 scope through the API that already exists. Every offensive action
  therefore still passes through the PHP scope gate and (post-§5.4) the polkit
  units — the screen can't bypass safety the web UI enforces. Auth is
  **localhost + the `api_token` read from local conf** (a same-device client, not
  a remote login).
- **Alerts — the app is the §5.3 notification sink.** It **tails
  `/run/czananas/events.jsonl`** directly for `notify` events and renders them to
  the screen + speaker. No D-Bus in the UI; the event daemon/rules engine already
  normalize everything to that feed. (This finally builds the "notification sink"
  left as a TODO in §5.3 and `eventbus/README.md`.)

**UI↔backend contract.** Rather than scrape `ws_action.php`/HTML, add one small
read endpoint (`www/api/screen.php`) returning a compact JSON the app polls at
~1 Hz — modules up/down, scope mode, radio roles, recon counts, last *N* alerts —
and reuse the **existing** action endpoints for mutations. The UI stays dumb; PHP
stays the single source of truth.

**Menu structure** maps to capability domains, not the Pager's diamond tiles
(colorful, but our own layout): **Status** (radios/services/scope-at-a-glance),
**Recon** (kismet clients/APs), **Attacks** (mana / mdk3 / bettercap, each
visibly scope-gated), **Scope** (view/edit the engagement scope), **Alerts** (the
`notify` feed), **System** (radio roles, service health).

**Screens as built.** The home surface is a five-tile hex honeycomb —
**Alerts**, **Scripts**, **Scan**, **Wireless**, **Settings** — navigated with
the Cardputer Zero's **F/Z/X/C** directional cluster (also the Fn+FZXC arrow
keycodes); Enter opens a tile, Esc backs out a screen or exits to AppLaunch.
Implemented so far: the honeycomb home with a live top bar (clock + bq27220
battery), **Alerts** (tails the §5.3 feed for `notify`/`kismet.alert`/failure
events, newest-first, with a toast when one lands off-screen), and **Scan**.

**Scan — a tabbed recon surface.** Four tabs switch with **Z/C**: **APs**,
**DEV**, **PKT**, **WAR** — **all Kismet-backed** over the **same §5.3 event
bus**, the LCD a pure display client. NetworkManager is deliberately **not** a
source: its scan runs on the associated management radio (wlan0) and sees almost
nothing beyond the connected network (2 APs vs Kismet's ~80 in the same room),
so with the scan off there is simply no data — all four tabs show
"requires Kismet".

- **APs** — Kismet devices filtered to `type == AP` (SSID / BSSID / channel /
  **dBm** signal, strongest first; SSID-less APs shown as `<hidden>`).
- **DEV** — all devices Kismet sees, **APs and stations/clients** (type-tagged
  AP/STA/BR/…), most-recently-seen first, with channel, signal (dBm) and packet
  count. The kismet adapter republishes `device.seen` events.
- **PKT** — a packet dashboard: aggregate pkts/sec, device count, a **rate
  sparkline**, and a **per-channel breakdown** bar chart. The adapter emits
  `packet.stats` (rate + per-channel `packets_rrd` counts) each poll; the LCD
  accumulates the rate history for the sparkline. **PKT is the default Scan view
  once Kismet is live** (the LCD flags Kismet up when a `packet.stats`/
  `device.seen` arrived in the last 20 s; otherwise it opens on APs and
  DEV/PKT/WAR show "requires Kismet").
- **WAR** — a wardriving panel (Conzeil-style counters on our background): big
  **APs logged** / **clients logged** totals (from the device table by type) and
  a GPS block (fix state, lat/lon, sats).

**Top-bar status icons.** The three status slots are live: a **radar** (cyan
while Kismet recon scans, else grey), a **satellite dish** (cyan 3D / yellow 2D /
red receiver-present-but-acquiring / grey if gpsd is down, no receiver, or the
receiver is **silent**) and a **car** (cyan while wardriving = scanning + a GPS
fix). GPS state comes from a dedicated **`gpsd-adapter`** that streams gpsd
(TCP 2947) and republishes `gps.status` to the §5.3 feed, so fix state shows
independently of Kismet. The adapter distinguishes a **silent** receiver — one
gpsd has open but that sends no TPV/SKY for >10 s (unpowered or disconnected,
e.g. the board's extport GPIO power off) — from one that's merely acquiring: the
dish greys out and the WAR tab shows **"NO DATA — check receiver power"** rather
than a misleading "acquiring" red. It also reports sats used/in-view.

**Wardrive logging → WiGLE.** Kismet logs continuously to a `.kismet` SQLite
file (`log_types=kismet`) while the service runs. For those logs to be
WiGLE-uploadable they must carry **per-observation GPS**, which requires Kismet
itself to read gpsd — a separate consumer from the status-icon adapter. So
`czananas-kismet` ships `gps=gpsd:...` in `/etc/kismet/kismet_site.conf`
(repo: `eventbus/kismet_site.conf`). With that, every observation taken while
gpsd has a fix is geotagged; coordinate-less rows (no fix) are just ignored by
WiGLE. The car icon (scanning + fix) therefore marks when the log is actually
accumulating uploadable data. Still TODO: a WiGLE export/submit path and
`.kismet` log-size management (~140 MB/hr).

**WiGLE upload (WIG tab).** The pipeline is a **folder-as-state-machine** (a
decade-proven, unix-native pattern): `kismet-logs/*.kismet` is a raw capture
(the live one stays here, open); converting it with `kismetdb_to_wiglecsv`
produces a `*.kismet.csv` in the root and **moves the `.kismet` into
`processed/`**; a successful upload **moves the CSV into `uploaded/`**. So a
file's folder *is* its status — no database, greppable by hand.
`eventbus/czananas-wigle-upload` (run as the operator on the WIG tab's **`u`**
key) advances this by one step: upload a waiting CSV if there is one, else
convert the newest **closed** `.kismet` (never the live DB — journal_mode=delete
can lock, so a `/proc/<pid>/fd` check refuses it) and upload that. A GPS-less
capture converts to a header-only CSV (WiGLE rows need a location) — judged by
output rows, not exit code — and is quarantined in **`nogps/`** instead of
`processed/`, with no upload attempted (the WIG tab shows it as **NOGPS** so it
can be `rm`'d). Log rotation is intentionally absent: all-day wardrives produce
~1 GB of logs and that's expected. Convert-only
survives offline (CSV waits in the root for the next online `u`).
`eventbus/wigle-adapter` (User=nobody, creds via `wigle.env`) polls
`/file/transactions` and republishes `wigle.transactions`/`wigle.status`. The
WIG tab reads the folders directly and merges WiGLE's per-upload status:
**LIVE** / **NEW** / **READY** (local pipeline state) then **W** queued
(`wait` = N ahead) / **P** processing (`percentDone`) / **D** done / **E** error,
headlining the sum of **`discoveredGps`** (newly geolocated APs, the WiGLE
leaderboard metric) across completed uploads. The poll is lazy (15 min default,
`WIGLE_POLL`); the tab's **`r`** key forces an immediate refresh by restarting
the adapter (polkit-scoped, which also re-reads `wigle.env`).
Credentials live only in `/etc/czananas/wigle.env` (gitignored; template
`eventbus/wigle.env.example`).

**Scan controls.** From any Scan tab, **`s`** starts/stops recon capture.
Because the LCD is unprivileged (§5.4), it can't manage a system unit directly;
a scoped polkit rule (`eventbus/49-czananas-kismet.rules`, installed to
`/etc/polkit-1/rules.d/`) lets the **`czconsole`** group start/stop **only**
`czananas-kismet.service` without a password, so the app commits the radio and
battery on an operator keypress and nothing broader. On the WAR tab, **`p`**
masks the coordinate readout ("location hidden") so the rig can be photographed
without leaking position; fix state and sat count stay visible. Both actions
confirm with a cyan control toast (distinct from the pink alert toast).

Recon capture runs as **`czananas-kismet.service`** (kismet on wlan1, capturing
unprivileged via the `kismet_cap_linux_wifi` setcap helper + the `kismet` group).
It is **on-demand, not boot-enabled**, because recon shares the attack radio
(wlan1) — `systemctl start czananas-kismet` begins a recon session. REST creds
live in `~/.kismet/kismet_httpd.conf` (shared with the adapter via
`/etc/czananas/kismet-adapter.env`).

Still open: `device.seen` is high-volume in a busy RF environment (tens/s), and
the §5.3 feed on tmpfs has **no rotation yet** — a feed size cap / rotation in
`czananas-eventd` is the next event-bus task before long recon sessions. Roadmap
for Scan itself: an APs-only ⇄ all-devices filter on DEV, and a longer-history /
per-channel time-series on PKT.

**Packaging & privilege.** Ships as an **nfpm `.deb`** with its own `.desktop`
entry, so it appears as a **sibling tile in the stock AppLaunch** (AppLaunch is
the shared launcher — we don't rebuild one). It runs as the **unprivileged
desktop user** and holds no caps; all privilege lives behind PHP today and behind
the §5.4 polkit units at the end state. The current build is installed by hand
(`czananas-lcd/packaging/install.sh`) ahead of the `.deb`.

### 5.6 FakeAP — the PineAP-parity rogue AP

**FakeAP** (the LCD tile currently labelled WIRELESS, and the web `mana` module)
is CZAnanas's PineAP equivalent, built on **`hostapd-mana`** — modern KARMA: it
answers directed probe requests / associations on our BSSID, and in **loud** mode
beacons and live-harvests the SSIDs it hears. In the HSTS era KARMA buys less
than it used to, but respond-to-all + SSID-pool cloning is the heart of PineAP
and the FakeAP's baseline parity. FakeAP is the **first operating mode** realized
on the §5.7 `czananasd` control plane; its presentation axis (Open / WPA-Ent) and
behavior axis (Gateway / Captive Portal), plus the radio handoff below, are
expanded there as a `cz-fakeap.target` unit set.

**Two lists, kept apart** (as the Pineapple keeps pool ≠ blacklist):
- **SSID pool** (`conf/pool.json`) — the SSIDs we *advertise / clone*. Pre-seeded
  with common lures (`Free_WiFi`, `attwifi`, …) and grown by harvest. Each entry
  carries a state: **active** (beaconed) or **removed** (soft-excluded — not
  beaconed, but re-activated if it's probed again).
- **Scope SSID blacklist** (§5.2) — SSIDs we *never* advertise or touch; the
  destination of the pool's "blacklist" action.

**Harvest loop** (an event-bus-style service): FakeAP runs `hostapd-mana` loud;
a harvester parses its log output and folds newly-probed SSIDs into `pool.json`,
**deduplicated**, as **active** — unless the SSID is in the scope blacklist (skip)
or already present as **removed** (flip back to active, "seen again"). `pool.json`
is the cross-session memory: on each `hostapd-mana` (re)start it loads the pool's
active SSIDs as its advertisement list — the list it helped build. Reload is
restart-based, not live; a running session harvests to `pool.json` for the next.

**Pool management UX** (web + LCD): pick a pooled SSID and either
- **Remove (temp)** → state `removed`: drops from the ad list until that SSID is
  probed again, when the harvester restores it.
- **Blacklist** → removed from `pool.json` *and* added to the scope SSID
  blacklist: never advertised/cloned again, and the harvester won't re-add it.

**Radio handoff (resolves the recon-vs-attack contention for this case):** with
one attack radio (wlan1), FakeAP and Kismet can't share it. Starting FakeAP
**takes the radio** for monitor+inject and, if Kismet holds the only available
one, **gracefully stops Kismet first** (like the Pineapple killing scanning when
you leave recon). Leaving the Scan screen does *not* by itself stop Kismet —
TODO a Scan-menu toggle "stop recon on exit / leave grinding"; but FakeAP's
start-time handoff is mandatory when no free radio exists. (A second radio —
the AWUS036ACS — lets both run at once and makes the handoff unnecessary.)

**Scope gating:** loud FakeAP answers *all* probers → an untargeted/broadcast
technique, so it requires `allow_broadcast` and is refused under a whitelist
(§5.2), like the other broadcast paths. The per-SSID blacklist is surgical
exclusion within that. (`hostapd-mana`'s `MANA_ACLMODE` could later offer a
narrower "answer only in-scope clients" mode, but the baseline is PineAP-style
respond-to-all behind `allow_broadcast`.)

### 5.7 Control plane — operating modes & the `czananasd` daemon

**The reframe: modes, not modules.** The vendored suite is a flat list of ~43
tools, each enabled by hand and each shelling out as root (§5.4). That
pick-and-choose model is the anachronism CZAnanas is migrating off. What the box
actually *does* is a small set of **operating modes** — mutually-exclusive
dispositions of the attack radio(s), each *composed* from privsep services — and
the LCD menu already is that list. Modes, not modules, are the unit of design
from here on.

**The keystone: one privileged daemon; every UI is a thin client.** §5.4 said
"per-tool scoped units invoked via polkit"; **`czananasd`** is what invokes them.
A single long-running **Go daemon**, running as a dedicated unprivileged user,
owns a **Unix-domain socket** (group- or polkit-gated) and is the *only* thing
that starts, stops, or reconfigures a mode. It is where the three things that
must not be duplicated live:
- **Policy** — it consults the §5.2 engagement scope before granting any mode,
  fail-closed, in one place (the logic moves out of PHP includes into the daemon).
- **The radio lease** — the arbiter (below).
- **State** — which mode is active, what holds which radio, what the pool/lists say.

The LCD and the future web UI are **clients of this socket**: they render state
and send intents (`start fakeap`, `blacklist SSID x`); they never exec a tool,
hold a capability, or touch sudo. This *is* issue #2's end state — the
network-facing web worker stops being root because it stops being the thing that
runs anything.

**Modes = systemd targets.** A mode is a `*.target` that pulls in the units it
needs; `czananasd` just starts/stops the target (via the scoped-polkit pattern
`czananas-kismet` already proves, §5.5). Each unit keeps §5.4's posture —
dedicated user, tight `CapabilityBoundingSet`, config in the unit not a shell
string — and systemd gives ordering, restart policy, and per-unit `MemoryMax` for
free (it matters on a 414 MB box). Example: `cz-fakeap.target` →
`hostapd-mana@wlan1` + `dnsmasq@wlan1` + `cz-portal` + `responder@wlan1`.

**The mode catalog** (the LCD icons):

| Mode | Radio | Composed of | Notes |
|---|---|---|---|
| **Scan** | 1 attack | kismet (+ WIDS detectors) | §5.5; the passive substrate |
| **FakeAP** | 1 attack | hostapd-mana × presentation × behavior | §5.6; first mode built on czananasd |
| **Stress** | 1 attack | mdk3 (beacon/deauth) · wifite3 | broadcast-gated (§5.2) |
| **Survey** | — (reads Scan) | analysis over kismetdb + gps | white-hat; whitelist-driven |
| **WIDS** | — (reads Scan) | kismet alerts → `czananas-rules` → response | candidate 6th icon; reactive |
| **Scripts** | — | event-bus triggers + manual fires | cross-cutting automation |

**Survey and WIDS are analysis layers over Scan, not new radio modes.** The
simplifying insight: they consume the same Kismet/event-bus data Scan already
produces, so they never contend for the radio.
- **Survey** (passive, whitelist-scoped): a **GPS site survey + heatmap** over
  whitelisted BSSIDs (position + signal from the `.kismet`/gps feed); an **indoor
  survey** with no GPS (logistics open — manual waypoint drop or dead-reckoning,
  TBD); **interference analysis** (channel histogram of whitelisted APs weighted
  against unlisted neighbours) and **rogue-AP detection** (a whitelisted SSID
  appearing on an *unknown BSSID*); **crypto-posture audit** (RSN/WPA version +
  cipher per whitelisted AP). All reporting over data already captured — the
  white-hat / network-engineering face of the same recon.
- **WIDS**: detection is ~80% built — Kismet's own alerts flow through
  `czananas-rules` (§5.3) today. WIDS as its own mode adds the **reactive** half:
  a rule fires a response Script on a detected attack.

**Scripts** are the automation seam: **triggered** (an association event → nmap
the new host), **manual** (operator fires DNS poison / ARP inject from a menu),
and **reactive** (WIDS detection → response). They subscribe to the §5.3 feed and
act through `czananasd`, so a script never holds privilege either.

**FakeAP's two axes** (expanding §5.6) become unit-set choices under
`cz-fakeap.target`:
- **Presentation** — *Open* (baseline) or **WPA-Enterprise** (hostapd-mana's EAP
  credential harvest — GTC/MSCHAPv2 — the Pager's enterprise-impersonation
  parity). A PSK variant is trivial once the config is templated.
- **Behavior** — *Gateway* (NAT out the mgmt/tether iface — phone hotspot or
  USB-ethernet — to monitor a client's real traffic) or *Captive Portal*
  (`dnsmasq` DHCP + wildcard DNS → the AP IP, a Go `cz-portal` serving fake
  HTTP/TLS, Responder dialed in). Same hostapd engine; the behavior switch selects
  which services the target pulls in and the routing posture.

The Responder work earlier this session informs `cz-portal` / `responder@wlan1`
(binding the rogue-AP interface, and the read-only-`/usr` write quirk a real unit
sidesteps by owning a `StateDirectory`) — but it is built as a **mode service**,
not resurrected as a PHP module.

**Assets through the daemon.** The SSID pool (`pool.json`, §5.6), the scope
white/blacklists (§5.2), and per-mode config files are files `czananasd` owns;
clients read and edit them *through* it. "Browser-based management of
pools/lists/configs" is then just the new web UI POSTing intents to the same
socket the LCD uses — no root, no `exec_fruitywifi`.

**Sequencing the pivot.** LCD-first *is* building this service layer: every LCD
mode screen defines a slice of the `czananasd` API, so the daemon grows behind the
screen the operator already uses. The legacy PHP UI goes to **frozen maintenance**
(it still works, still scope-gated); the **new web UI is built last**, from the
ground up, as another thin client of the finished socket — which is why it comes
nearly free. The ~43 hand-enabled modules are not ported one-by-one: the handful
worth keeping reappear as mode services, the rest retire.

## 6. Safety & authorized-use stance

CZAnanas is a **dual-use** tool for **authorized** work only: employer-sanctioned
attack-surface audits, lab validation, and defensive WIDS monitoring. The design
encodes that stance rather than relying on operator discipline:

- **Fail-closed engagement scope (§5.2) is mandatory** on every offensive path.
  The device ships **undefined → default-deny**, and a forced first-run gate
  (web + LCD) makes the operator define a scope before anything runs — there is
  no silent "attack everything" default. Broadcast techniques stay available but
  only behind an explicit, logged `allow_broadcast` opt-in; an untargeted sweep
  is refused under whitelist.
- **Everything offensive is logged** with enough detail to reconstruct what was
  touched and prove scope adherence.
- **WIDS/defensive capabilities carry no such restriction** — passive listening
  is always available.
- Secrets/defaults (`api_token`, admin hash, device IPs) are scrubbed before any
  public commit; the web UI ships without a guessable default (random install
  password + forced change — #3).

## 7. Roadmap / sequencing

**Platform first (the three primitives), then features as configuration.**

1. **Engagement scope object (§5.2)** — highest priority; it is the safety
   backbone and a parity feature (Precision Scope Filtering). Central, fail-closed,
   client+SSID. Retrofit `karma`/`mana`/`mdk3`/portal to consult it.
2. **Radio roles (§5.1)** — unblocks clean coexistence and the wifite3 web plugin.
3. **Event bus (§5.3)** — wraps the existing WIDS detectors; wire screen/speaker.
4. **Recon + Clients dashboard** — one pane over the kismet data already produced.
5. **SSID pool management UI** — orchestrate what `mana`/`mdk3` already do.
6. **SSID filter** — extend `mgmt` (client-MAC today) with the SSID dimension;
   folds into the scope object (#1).
7. **Logging / reporting polish.**
8. **Privilege model migration (§5.4)** — move modules from the web-as-root
   `exec_fruitywifi`/`NOPASSWD:ALL` path to per-tool, cap-scoped systemd units
   invoked via polkit; retire the `AF_PACKET` drop-in and shrink sudoers as they
   move. This is issue #2's end state; sequence it alongside radio roles (both
   are about who may touch a radio, and how).

9. **On-screen app `czananas-lcd` (§5.5)** — the field operator surface and the
   §5.3 notification sink. Depends on the event feed (done) and a small
   `www/api/screen.php` read endpoint; first increment can be alerts-only
   (tail + render) before wiring control.

**Direction update (§5.7).** Items 1–4 landed; 5/6 fold into FakeAP's pool + the
scope object. The plan has since consolidated: rather than port the ~43 modules
one-by-one, CZAnanas builds the **`czananasd` control plane** (§5.7) and expresses
features as **operating modes** (Scan / FakeAP / Stress / Survey / WIDS /
Scripts). Revised spine: **(a)** `czananasd` daemon + socket + the scope/radio
arbiter; **(b)** FakeAP as the first mode (presentation × behavior targets); then
Stress, Survey, WIDS as modes/analysis layers. **LCD-first** grows the daemon API
screen by screen; the **PHP UI freezes** at maintenance; the **new web UI is built
last** as another thin socket client. The §5.4 privilege migration is no longer a
late step — it *is* the control plane.

Explicitly **not** rebuilt: handshake/PMKID/crack (owned by `wifite3`). A CZAnanas
wifite3 web plugin is optional and comes **after** radio roles.

## 8. Related work / tracking

- **#1** — project direction / hard-fork epic.
- **#10** — modernize vendored modules for current tool versions (bettercap 2.x,
  karma/mana → `hostapd-mana` wiring, nginx-module php-fpm paths, etc.).
- **#2** — reduce the web-as-root sudo/exec surface. End state is the privilege
  model in §5.4 (per-tool cap-scoped systemd units + polkit), for which conzeil's
  `conzeil-kismet@<iface>.service` is the reference implementation.
- `docs/DEPLOY-kali-cardputer.md` — field deployment procedure.
- `install-tools.sh` — on-demand, memory-safe backend toolchain install.

## 9. Open questions

- **Resolved:** `czananas-lcd` is a new display-only Go client over the PHP
  backend, sharing no code with conzeil (§5.5). Open sub-question: the exact
  `www/api/screen.php` JSON shape, and whether mutations get their own compact
  endpoints or reuse `ws_action.php` as-is.
- Is the wifite3 on-screen UI a **separate repo**, or should CZAnanas be aware of
  it (shared radio-role arbitration, shared scope object)?
- Scope object format/scope-sharing between CZAnanas and external tools (wifite3,
  kismet) — one source of truth, or per-tool?
- Does the Pager's 8th-gen PineAP add anything beyond the Mark VII pillars above
  worth a doc-by-doc checklist?
- **`czananasd` socket protocol (§5.7):** line-delimited JSON over the Unix
  socket, or something framed? Request/response + an async event stream, or do
  clients keep tailing `/run/czananas/events.jsonl` for state and use the socket
  only for intents? Auth = socket group (`czconsole`) vs per-client token.
- **Which legacy modules survive as mode services** vs retire outright — the keep
  list (hostapd-mana, dnsmasq, responder, kismet, mdk3, bettercap?, wifite3) and
  what the `.target`/unit set is for each mode.
- **WIDS as the 6th LCD icon** vs a tab under Scan — does reactive response
  (detect → fire Script) justify its own mode, and what detectors beyond Kismet's?
- **Indoor (non-GPS) survey logistics (§5.7):** manual waypoint drops, a floor-plan
  overlay, or IMU/step dead-reckoning — needs a hardware + UX discussion.
- **Mode preemption UX:** when FakeAP preempts Scan for the radio, how is that
  surfaced/confirmed on the LCD, and does `czananasd` auto-restore Scan on FakeAP
  stop?
