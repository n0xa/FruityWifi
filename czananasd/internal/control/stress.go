package control

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"czananasd/internal/proto"
)

// StressSettings is the mdk3 Stress-mode config (conf/stress/settings.json).
// Test is the mdk3 test-mode letter; the scope decides WHICH targets.
type StressSettings struct {
	Test string `json:"test"` // a|b|d|m|p
	PPS  int    `json:"pps"`  // packets/sec, 0 = mdk3 default
}

// stressNames maps the supported mdk3 test letters to human labels. Only these
// five are wired (DESIGN §5.7); mdk3's other modes are intentionally omitted.
var stressNames = map[string]string{
	"a": "auth DoS",
	"b": "beacon flood",
	"d": "deauth amok",
	"m": "michael TKIP",
	"p": "probe",
}

func defaultStress() StressSettings { return StressSettings{Test: "d", PPS: 0} }

func loadStress(path string) StressSettings {
	b, err := os.ReadFile(path)
	if err != nil {
		return defaultStress()
	}
	var s StressSettings
	if json.Unmarshal(b, &s) != nil {
		return defaultStress()
	}
	if stressNames[s.Test] == "" {
		s.Test = "d"
	}
	if s.PPS < 0 {
		s.PPS = 0
	}
	return s
}

func saveStress(path string, s StressSettings) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(b, '\n'), 0644)
}

func (c *Controller) stressDir() string {
	return filepath.Join(filepath.Dir(c.cfg.FakeAPDir), "stress")
}

func (c *Controller) stressSettingsPath() string {
	return filepath.Join(c.stressDir(), "settings.json")
}

func writeListFile(path string, items []string) error {
	return os.WriteFile(path, []byte(strings.Join(items, "\n")+"\n"), 0644)
}

// buildStressArgv enforces the engagement scope and returns the mdk3 argv (iface
// first), materializing any scope-derived target files into the stress dir. The
// returned error's message is the operator-facing refusal reason. This is where
// WHICH is enforced (scopeCanRun is only the coarse kind gate).
func (c *Controller) buildStressArgv(test string) ([]string, error) {
	if stressNames[test] == "" {
		return nil, fmt.Errorf("unknown stress test %q", test)
	}
	s := loadStress(c.stressSettingsPath())
	scope := loadScope(c.cfg.ScopePath)
	dir := c.stressDir()
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, err
	}
	argv := []string{c.cfg.AttackIface, test}
	gate := func(kind string) error {
		if ok, why := scopeCanRun(scope, kind); !ok {
			return errors.New(why)
		}
		return nil
	}

	switch test {
	case "d": // Deauth amok -- the only test that makes sense under blacklist.
		if scope.Mode == "whitelist" {
			if len(scope.WhitelistMACs) == 0 {
				return nil, errors.New("deauth under whitelist needs target MAC/BSSIDs in the MAC whitelist")
			}
			if err := gate("broadcast"); err != nil {
				return nil, err
			}
			f := filepath.Join(dir, "targets-mac.list")
			if err := writeListFile(f, scope.WhitelistMACs); err != nil {
				return nil, err
			}
			argv = append(argv, "-b", f) // mdk3 -b = run test ON these
		} else { // blacklist
			if err := gate("untargeted"); err != nil {
				return nil, err
			}
			if len(scope.BlacklistMACs) > 0 {
				f := filepath.Join(dir, "spare-mac.list")
				if err := writeListFile(f, scope.BlacklistMACs); err != nil {
					return nil, err
				}
				argv = append(argv, "-w", f) // mdk3 -w = MACs NOT to touch
			}
		}
	case "b": // Beacon flood -- names fake APs into the air (a broadcast action).
		if scope.Mode == "whitelist" {
			// Whitelist: only beacon the explicitly scoped SSIDs (-f list).
			if len(scope.WhitelistSSIDs) == 0 {
				return nil, errors.New("beacon flood under whitelist needs SSIDs in the SSID whitelist")
			}
			if err := gate("broadcast"); err != nil {
				return nil, err
			}
			f := filepath.Join(dir, "targets-ssid.list")
			if err := writeListFile(f, scope.WhitelistSSIDs); err != nil {
				return nil, err
			}
			argv = append(argv, "-f", f)
		} else { // blacklist: inventing random SSIDs IS the test -- just gate broadcast.
			// mdk3 beacon mode has no spare-SSID list, so there's nothing to
			// exclude; the broadcast gate (allow_broadcast) is the policy check.
			if err := gate("untargeted"); err != nil {
				return nil, err
			}
		}
	case "a", "m": // Single-AP DoS -- one precise BSSID from the MAC whitelist, in
		// EITHER mode. Exactly one entry so the operator deliberately picks a single
		// AP (e.g. flagged with W on the scan screen), never a whole list. The lone
		// whitelisted target IS the authorization, so this is a targeted gate, not
		// broadcast -- it works under a blacklist engagement too.
		if len(scope.WhitelistMACs) != 1 {
			return nil, fmt.Errorf("%s targets one AP: put exactly one BSSID in the MAC whitelist (W on the scan screen)", stressNames[test])
		}
		if err := gate("targeted"); err != nil {
			return nil, err
		}
		bssid := scope.WhitelistMACs[0]
		if test == "a" {
			argv = append(argv, "-a", bssid)
		} else {
			argv = append(argv, "-t", bssid)
		}
	case "p": // Probe / ESSID bruteforce -- one precise target (a BSSID or an SSID)
		// from the whitelist, in either mode. Exactly one entry total keeps it a
		// single deliberate target rather than a sweep.
		nMAC, nSSID := len(scope.WhitelistMACs), len(scope.WhitelistSSIDs)
		if nMAC+nSSID != 1 {
			return nil, errors.New("probe targets one AP: whitelist exactly one BSSID or SSID (w/W on the scan screen)")
		}
		if err := gate("targeted"); err != nil {
			return nil, err
		}
		if nMAC == 1 {
			argv = append(argv, "-t", scope.WhitelistMACs[0])
		} else {
			f := filepath.Join(dir, "targets-ssid.list")
			if err := writeListFile(f, scope.WhitelistSSIDs); err != nil {
				return nil, err
			}
			argv = append(argv, "-f", f)
		}
	}
	if s.PPS > 0 {
		argv = append(argv, "-s", strconv.Itoa(s.PPS))
	}
	return argv, nil
}

// writeStressArgv persists the argv (one token per line) for cz-stress-run.
func (c *Controller) writeStressArgv(argv []string) error {
	if err := os.MkdirAll(c.stressDir(), 0755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(c.stressDir(), "argv"), []byte(strings.Join(argv, "\n")+"\n"), 0644)
}

// stressStatus returns the current test letter + name for clients.
func (c *Controller) stressInfo() proto.StressInfo {
	s := loadStress(c.stressSettingsPath())
	return proto.StressInfo{Test: s.Test, Name: stressNames[s.Test], PPS: s.PPS}
}
