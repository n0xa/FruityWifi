#!/usr/bin/env python3
"""
czananas-rules -- the CZAnanas event-bus rules engine (docs/DESIGN-czananas.md
§5.3). Tails the normalized event feed, matches rules, honours the §5.2
engagement scope for *scoped* actions, and fires:

  - notifications (emitted as `notify` events for the screen/speaker + web UI), and
  - optional Bash payloads (the PineAP "trigger Bash payloads", with the event
    fields exported as CZ_EVT_* env vars).

Rules live in CZ_RULES (default /etc/czananas/rules.json) and hot-reload. The
engagement scope is read from the same file the web modules enforce. stdlib only.
"""

import json
import os
import subprocess
import time

from czananas_events import emit, FEED

RULES_FILE = os.environ.get("CZ_RULES", "/etc/czananas/rules.json")
SCOPE_FILE = os.environ.get("CZ_SCOPE", "/usr/share/fruitywifi/conf/engagement-scope.json")


def load_rules():
    try:
        with open(RULES_FILE, encoding="utf-8") as fh:
            r = json.load(fh)
        return r if isinstance(r, list) else r.get("rules", [])
    except (OSError, ValueError):
        return []


def load_scope():
    try:
        with open(SCOPE_FILE, encoding="utf-8") as fh:
            s = json.load(fh)
        return {"mode": s.get("mode", ""),
                "clients": [str(c).lower() for c in s.get("clients", [])],
                "ssids": [str(x) for x in s.get("ssids", [])]}
    except (OSError, ValueError):
        return {"mode": "", "clients": [], "ssids": []}


def _targets(ev):
    macs = [str(ev[k]).lower() for k in ("bssid", "src", "dst", "mac", "transmitter_mac")
            if isinstance(ev.get(k), str) and ev.get(k)]
    ssids = [ev[k] for k in ("ssid",) if isinstance(ev.get(k), str) and ev.get(k)]
    return macs, ssids


def in_scope(ev, scope):
    """Mirror scope_can_run() for an action target. Fail-closed when unset."""
    if scope["mode"] == "":
        return False
    macs, ssids = _targets(ev)
    hit = any(m in scope["clients"] for m in macs) or any(s in scope["ssids"] for s in ssids)
    return hit if scope["mode"] == "whitelist" else not hit


def matches(ev, rule):
    for k, v in rule.get("match", {}).items():
        got = ev.get(k)
        if str(got) == str(v):
            continue
        if isinstance(v, str) and isinstance(got, str) and v in got:
            continue
        return False
    sg = rule.get("severity_gte")
    if sg is not None:
        try:
            if float(ev.get("severity", 0)) < float(sg):
                return False
        except (TypeError, ValueError):
            return False
    return True


def _expand(tmpl, ev):
    for k, v in ev.items():
        tmpl = tmpl.replace("{" + k + "}", str(v))
    return tmpl


def fire(rule, ev, scope):
    if rule.get("scoped") and not in_scope(ev, scope):
        emit({"type": "rule.skipped", "source": "rules", "rule": rule.get("name"),
              "reason": "target not in engagement scope"})
        return
    emit({"type": "rule.matched", "source": "rules", "rule": rule.get("name"),
          "event": ev.get("type")})
    if rule.get("notify"):
        emit({"type": "notify", "source": "rules", "rule": rule.get("name"),
              "msg": _expand(rule["notify"], ev), "severity": ev.get("severity")})
    cmd = rule.get("run")
    if cmd:
        env = dict(os.environ)
        for k, v in ev.items():
            env["CZ_EVT_" + k.upper().replace(".", "_")] = str(v)
        try:
            subprocess.Popen(["/bin/bash", "-c", cmd], env=env,
                             stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
        except OSError as e:
            emit({"type": "rule.error", "source": "rules", "rule": rule.get("name"),
                  "error": str(e)})


def tail(path):
    """Yield JSON events appended to the feed (follow; reopen on truncate/rotate)."""
    while not os.path.exists(path):
        time.sleep(1)
    fh = open(path, encoding="utf-8")
    fh.seek(0, os.SEEK_END)
    inode = os.fstat(fh.fileno()).st_ino
    while True:
        line = fh.readline()
        if line:
            line = line.strip()
            if line:
                try:
                    yield json.loads(line)
                except ValueError:
                    pass
            continue
        time.sleep(0.4)
        try:
            if os.stat(path).st_ino != inode or os.stat(path).st_size < fh.tell():
                fh.close()
                fh = open(path, encoding="utf-8")
                inode = os.fstat(fh.fileno()).st_ino
        except OSError:
            pass


def main():
    rules = load_rules()
    rules_mtime = 0.0
    emit({"type": "rules.start", "source": "rules", "rules": len(rules), "feed": FEED})
    for ev in tail(FEED):
        if ev.get("source") == "rules":
            continue  # never act on our own output (no loops)
        try:
            m = os.stat(RULES_FILE).st_mtime
            if m != rules_mtime:
                rules = load_rules()
                rules_mtime = m
        except OSError:
            pass
        scope = load_scope()
        for rule in rules:
            if matches(ev, rule):
                fire(rule, ev, scope)


if __name__ == "__main__":
    main()
