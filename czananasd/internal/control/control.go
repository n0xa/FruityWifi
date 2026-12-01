// Package control is czananasd's core: the one place that enforces the
// engagement scope (fail-closed), owns the attack-radio lease, and starts/stops
// operating modes as systemd units (docs/DESIGN-czananas.md §5.7). Clients never
// exec anything; they send intents and this decides.
package control

import (
	"errors"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"sync"

	"czananasd/internal/portal"
	"czananasd/internal/proto"
)

// Config is the daemon's runtime wiring (paths + the attack radio it arbitrates).
type Config struct {
	ScopePath   string
	PoolPath    string
	FakeAPDir   string // conf/fakeap: generated hostapd-mana.conf, settings.json, scope-mac.list
	AttackIface string
}

// mode is one operating mode: the systemd units it composes, whether it needs
// the attack radio, and its scope attack-kind. available=false until its units
// are installed (fakeap's target lands in a later increment).
type mode struct {
	units      []string
	needsRadio bool
	attackKind string // passive | broadcast
	available  bool
}

var modes = map[string]mode{
	"scan":   {units: []string{"czananas-kismet.service"}, needsRadio: true, attackKind: "passive", available: true},
	"fakeap": {units: []string{"cz-fakeap.target"}, needsRadio: true, attackKind: "broadcast", available: true},
	// Stress's attack kind is per-test; buildStressArgv does the real scope
	// enforcement, so the generic gate uses "" (configured + not-inert-whitelist).
	"stress": {units: []string{"cz-stress.target"}, needsRadio: true, attackKind: "", available: true},
}

// Controller serialises every intent behind one mutex -- mode changes and the
// radio lease must not race.
type Controller struct {
	mu  sync.Mutex
	cfg Config
}

func New(cfg Config) *Controller { return &Controller{cfg: cfg} }

func ok(data interface{}) proto.Response { return proto.Response{OK: true, Data: data} }
func fail(err string) proto.Response     { return proto.Response{OK: false, Err: err} }

// Handle dispatches one request. Everything runs under the lock.
func (c *Controller) Handle(req proto.Request) proto.Response {
	c.mu.Lock()
	defer c.mu.Unlock()

	switch req.Intent {
	case "status":
		return ok(c.status())

	case "scope.get":
		return ok(loadScope(c.cfg.ScopePath))

	case "scope.set":
		if req.Scope == nil {
			return fail("scope.set requires a scope object")
		}
		if err := saveScope(c.cfg.ScopePath, *req.Scope); err != nil {
			return fail("saving scope: " + err.Error())
		}
		return ok(loadScope(c.cfg.ScopePath))

	case "mode.start":
		if err := c.startMode(req.Mode); err != nil {
			return fail(err.Error())
		}
		return ok(c.status())

	case "mode.stop":
		if err := c.stopMode(req.Mode); err != nil {
			return fail(err.Error())
		}
		return ok(c.status())

	case "pool.list":
		return ok(poolFile{SSIDs: loadPool(c.cfg.PoolPath)})

	case "pool.add":
		if req.SSID == "" {
			return fail("pool.add requires ssid")
		}
		p := loadPool(c.cfg.PoolPath)
		if !poolHas(p, req.SSID) {
			p = append(p, proto.PoolEntry{SSID: req.SSID, State: "active"})
		}
		if err := savePool(c.cfg.PoolPath, p); err != nil {
			return fail(err.Error())
		}
		return ok(poolFile{SSIDs: p})

	case "pool.setstate":
		if req.SSID == "" || (req.State != "active" && req.State != "removed") {
			return fail("pool.setstate requires ssid + state (active|removed)")
		}
		p := setPoolState(loadPool(c.cfg.PoolPath), req.SSID, req.State)
		if err := savePool(c.cfg.PoolPath, p); err != nil {
			return fail(err.Error())
		}
		return ok(poolFile{SSIDs: p})

	case "pool.blacklist":
		if req.SSID == "" {
			return fail("pool.blacklist requires ssid")
		}
		// Drop from the pool AND add to the scope SSID blacklist, so the
		// harvester won't re-add it (§5.6).
		p := removePoolEntry(loadPool(c.cfg.PoolPath), req.SSID)
		if err := savePool(c.cfg.PoolPath, p); err != nil {
			return fail(err.Error())
		}
		s := loadScope(c.cfg.ScopePath)
		if !containsStr(s.SSIDs, req.SSID) {
			s.SSIDs = append(s.SSIDs, req.SSID)
			if err := saveScope(c.cfg.ScopePath, s); err != nil {
				return fail(err.Error())
			}
		}
		return ok(poolFile{SSIDs: p})

	case "pool.harvest":
		// The §5.6 harvest rule: a probed SSID folds into the pool as active --
		// UNLESS it's scope-blacklisted (skip), and a "removed" entry flips back
		// to active ("seen again"). Called by cz-fakeap-harvest per observed SSID.
		if req.SSID == "" {
			return fail("pool.harvest requires ssid")
		}
		if containsStr(loadScope(c.cfg.ScopePath).SSIDs, req.SSID) {
			return ok(map[string]interface{}{"result": "skipped-blacklist", "changed": false})
		}
		p := loadPool(c.cfg.PoolPath)
		found, changed := false, false
		for i := range p {
			if p[i].SSID == req.SSID {
				found = true
				if p[i].State == "removed" {
					p[i].State = "active"
					changed = true
				}
			}
		}
		if !found {
			p = append(p, proto.PoolEntry{SSID: req.SSID, State: "active"})
			changed = true
		}
		if changed {
			if err := savePool(c.cfg.PoolPath, p); err != nil {
				return fail(err.Error())
			}
		}
		return ok(map[string]interface{}{"result": "ok", "changed": changed})

	case "portal.get":
		return ok(portal.Load(c.portalPath()))

	case "portal.set":
		cfg := portal.Load(c.portalPath())
		for k, v := range req.Opts {
			switch k {
			case "title":
				cfg.Title = v
			case "heading":
				cfg.Heading = v
			case "message":
				cfg.Message = v
			case "bg":
				cfg.Theme.BG = v
			case "fg":
				cfg.Theme.FG = v
			case "accent":
				cfg.Theme.Accent = v
			}
		}
		// Save normalizes: blank/invalid fields fall back to the shipped default,
		// so a bad color or empty title never persists or breaks the page.
		if err := portal.Save(c.portalPath(), cfg); err != nil {
			return fail(err.Error())
		}
		return ok(portal.Load(c.portalPath()))

	case "stress.get":
		return ok(c.stressInfo())

	case "stress.set":
		s := loadStress(c.stressSettingsPath())
		if v, present := req.Opts["test"]; present && stressNames[v] != "" {
			s.Test = v
		}
		if v, present := req.Opts["pps"]; present {
			if n, e := strconv.Atoi(v); e == nil && n >= 0 {
				s.PPS = n
			}
		}
		if err := saveStress(c.stressSettingsPath(), s); err != nil {
			return fail(err.Error())
		}
		return ok(c.stressInfo())

	case "stress.argv":
		// Build (and persist) the mdk3 argv for the configured test under the live
		// scope WITHOUT starting -- validates enforcement + command, no RF.
		argv, err := c.buildStressArgv(loadStress(c.stressSettingsPath()).Test)
		if err != nil {
			return fail(err.Error())
		}
		if err := c.writeStressArgv(argv); err != nil {
			return fail(err.Error())
		}
		return ok(map[string]interface{}{"argv": argv})

	case "fakeap.get":
		s := loadFakeAP(c.fakeapSettingsPath())
		// Embed the resolved primary SSID (top-of-pool, else stored, else default)
		// so clients render what the AP will actually beacon, not the raw setting.
		return ok(struct {
			FakeAPSettings
			PrimarySSID string `json:"primary_ssid"`
		}{s, c.primarySSID(s)})

	case "fakeap.genconf":
		// Regenerate the hostapd-mana config without starting the radio -- for
		// previewing/validating the generated conf (no RF).
		if err := c.writeFakeAPConf(); err != nil {
			return fail(err.Error())
		}
		if err := c.writeFakeAPNet(); err != nil {
			return fail(err.Error())
		}
		return ok(map[string]string{"dir": c.cfg.FakeAPDir})

	case "fakeap.set":
		s := loadFakeAP(c.fakeapSettingsPath())
		if v, present := req.Opts["ssid"]; present && strings.TrimSpace(v) != "" {
			s.SSID = v
		}
		if v, present := req.Opts["channel"]; present {
			if n, e := strconv.Atoi(v); e == nil && n > 0 && n <= 196 {
				s.Channel = n
			}
		}
		if v, present := req.Opts["loud"]; present {
			s.Loud = v == "1" || v == "true"
		}
		if v, present := req.Opts["presentation"]; present {
			s.Presentation = v
		}
		if v, present := req.Opts["behavior"]; present && (v == "portal" || v == "gateway") {
			s.Behavior = v
		}
		if v, present := req.Opts["gateway_ip"]; present && strings.TrimSpace(v) != "" {
			s.GatewayIP = v
		}
		if v, present := req.Opts["uplink"]; present && strings.TrimSpace(v) != "" {
			s.Uplink = v
		}
		if v, present := req.Opts["rotate_pool"]; present {
			s.RotatePool = v == "1" || v == "true"
		}
		if err := saveFakeAP(c.fakeapSettingsPath(), s); err != nil {
			return fail(err.Error())
		}
		return ok(s)

	default:
		return fail("unknown intent: " + req.Intent)
	}
}

// --- systemd helpers (invoked via polkit; the daemon holds no caps itself) ---

func systemctl(action string, units ...string) error {
	args := append([]string{action}, units...)
	out, err := exec.Command("systemctl", args...).CombinedOutput()
	if err != nil {
		msg := strings.TrimSpace(string(out))
		if msg == "" {
			msg = err.Error()
		}
		return fmt.Errorf("systemctl %s: %s", action, msg)
	}
	return nil
}

func unitActive(unit string) bool {
	out, _ := exec.Command("systemctl", "is-active", unit).Output()
	return strings.TrimSpace(string(out)) == "active"
}

// activeRadioMode returns the name of the radio-holding mode whose primary unit
// is active, or "" if the attack radio is free. systemd is the source of truth.
func (c *Controller) activeRadioMode() string {
	for name, m := range modes {
		if m.needsRadio && unitActive(m.units[0]) {
			return name
		}
	}
	return ""
}

// startMode enforces scope, then the radio lease (preempting whoever holds it),
// then starts the mode's units.
func (c *Controller) startMode(name string) error {
	m, found := modes[name]
	if !found {
		return fmt.Errorf("unknown mode: %q", name)
	}
	if !m.available {
		return fmt.Errorf("mode %q is not installed yet", name)
	}
	if m.needsRadio && m.attackKind != "passive" {
		s := loadScope(c.cfg.ScopePath)
		if allowed, why := scopeCanRun(s, m.attackKind); !allowed {
			return errors.New(why)
		}
	}
	// Regenerate the rogue-AP config from settings + live scope before we commit
	// the radio (so a config error aborts without stopping the current mode).
	if name == "fakeap" {
		if err := c.writeFakeAPConf(); err != nil {
			return fmt.Errorf("writing fakeap config: %w", err)
		}
		if err := c.writeFakeAPNet(); err != nil {
			return fmt.Errorf("writing fakeap L3 config: %w", err)
		}
	}
	if name == "stress" {
		// buildStressArgv does the per-test scope enforcement + target files.
		argv, err := c.buildStressArgv(loadStress(c.stressSettingsPath()).Test)
		if err != nil {
			return err
		}
		if err := c.writeStressArgv(argv); err != nil {
			return fmt.Errorf("writing stress argv: %w", err)
		}
	}
	if m.needsRadio {
		if holder := c.activeRadioMode(); holder != "" && holder != name {
			if err := systemctl("stop", modes[holder].units...); err != nil {
				return fmt.Errorf("freeing %s from %q: %w", c.cfg.AttackIface, holder, err)
			}
		}
	}
	return systemctl("start", m.units...)
}

func (c *Controller) stopMode(name string) error {
	m, found := modes[name]
	if !found {
		return fmt.Errorf("unknown mode: %q", name)
	}
	return systemctl("stop", m.units...)
}

func (c *Controller) status() proto.Status {
	s := loadScope(c.cfg.ScopePath)
	holder := c.activeRadioMode()
	st := proto.Status{
		Mode:   holder,
		Radios: map[string]string{},
		Scope: proto.ScopeSummary{
			Mode:           s.Mode,
			Configured:     scopeConfigured(s),
			Clients:        len(s.Clients),
			SSIDs:          len(s.SSIDs),
			AllowBroadcast: s.AllowBroadcast,
		},
		Services: map[string]bool{},
	}
	if holder == "" {
		st.Radios[c.cfg.AttackIface] = "free"
	} else {
		st.Radios[c.cfg.AttackIface] = holder
	}
	for name, m := range modes {
		st.Services[name] = unitActive(m.units[0])
	}
	return st
}
