package control

import (
	"path/filepath"
	"strings"
	"testing"

	"czananasd/internal/proto"
)

// newStressCtl builds a Controller rooted in a temp dir and writes the scope.
func newStressCtl(t *testing.T, s proto.Scope) *Controller {
	t.Helper()
	dir := t.TempDir()
	c := New(Config{
		ScopePath:   filepath.Join(dir, "scope.json"),
		FakeAPDir:   filepath.Join(dir, "fakeap"),
		AttackIface: "wlan1",
	})
	if err := saveScope(c.cfg.ScopePath, s); err != nil {
		t.Fatalf("saveScope: %v", err)
	}
	return c
}

func TestBuildStressArgv_BeaconBlacklist(t *testing.T) {
	// Blacklist + allow_broadcast: inventing random SSIDs is the test, so argv is
	// just "iface b" with no -f target file (mdk3 beacon mode has no spare list).
	c := newStressCtl(t, proto.Scope{Mode: "blacklist", AllowBroadcast: true})
	argv, err := c.buildStressArgv("b")
	if err != nil {
		t.Fatalf("beacon/blacklist/broadcast: unexpected err: %v", err)
	}
	if got := strings.Join(argv, " "); got != "wlan1 b" {
		t.Fatalf("beacon/blacklist argv = %q, want %q", got, "wlan1 b")
	}
}

func TestBuildStressArgv_BeaconBlacklistNeedsBroadcast(t *testing.T) {
	// Blacklist WITHOUT allow_broadcast: beacon flood is a broadcast action, so
	// it's gated (not refused outright -- the refusal is the broadcast policy).
	c := newStressCtl(t, proto.Scope{Mode: "blacklist", AllowBroadcast: false})
	if _, err := c.buildStressArgv("b"); err == nil {
		t.Fatal("beacon/blacklist without allow_broadcast should be gated")
	}
}

func TestBuildStressArgv_BeaconWhitelist(t *testing.T) {
	// Whitelist: beacon only the scoped SSIDs via a -f target file.
	c := newStressCtl(t, proto.Scope{
		Mode: "whitelist", AllowBroadcast: true,
		WhitelistSSIDs: []string{"CorpNet-Guest", "eduroam"},
	})
	argv, err := c.buildStressArgv("b")
	if err != nil {
		t.Fatalf("beacon/whitelist: unexpected err: %v", err)
	}
	joined := strings.Join(argv, " ")
	if !strings.Contains(joined, "-f ") {
		t.Fatalf("beacon/whitelist argv = %q, want a -f target file", joined)
	}
	f := filepath.Join(c.stressDir(), "targets-ssid.list")
	if argv[len(argv)-1] != f {
		t.Fatalf("beacon/whitelist last arg = %q, want %q", argv[len(argv)-1], f)
	}
}

func TestBuildStressArgv_BeaconWhitelistEmpty(t *testing.T) {
	// Whitelist with no scoped SSIDs: nothing to beacon, so refused.
	c := newStressCtl(t, proto.Scope{Mode: "whitelist", AllowBroadcast: true, WhitelistMACs: []string{"aa:bb:cc:dd:ee:ff"}})
	if _, err := c.buildStressArgv("b"); err == nil {
		t.Fatal("beacon/whitelist with empty SSID whitelist should be refused")
	}
}

func TestBuildStressArgv_SingleTargetBlacklist(t *testing.T) {
	// a/m target one AP: the lone whitelisted BSSID is used even under a blacklist
	// engagement, without allow_broadcast (the single entry is the authorization).
	for _, tc := range []struct{ test, flag string }{{"a", "-a"}, {"m", "-t"}} {
		c := newStressCtl(t, proto.Scope{
			Mode: "blacklist", AllowBroadcast: false,
			WhitelistMACs: []string{"aa:bb:cc:dd:ee:01"},
		})
		argv, err := c.buildStressArgv(tc.test)
		if err != nil {
			t.Fatalf("%s/blacklist/1-MAC: unexpected err: %v", tc.test, err)
		}
		if got, want := strings.Join(argv, " "), "wlan1 "+tc.test+" "+tc.flag+" aa:bb:cc:dd:ee:01"; got != want {
			t.Fatalf("%s argv = %q, want %q", tc.test, got, want)
		}
	}
}

func TestBuildStressArgv_SingleTargetRequiresExactlyOne(t *testing.T) {
	// Zero or many whitelisted BSSIDs -> refused: the target must be unambiguous.
	for _, macs := range [][]string{
		{},
		{"aa:bb:cc:dd:ee:01", "aa:bb:cc:dd:ee:02"},
	} {
		c := newStressCtl(t, proto.Scope{Mode: "whitelist", AllowBroadcast: true, WhitelistMACs: macs})
		if _, err := c.buildStressArgv("a"); err == nil {
			t.Fatalf("auth DoS with %d whitelisted MACs should be refused", len(macs))
		}
	}
}

func TestBuildStressArgv_ProbeBlacklistOneSSID(t *testing.T) {
	// Probe with exactly one whitelisted SSID (and no MAC) uses -f, under blacklist.
	c := newStressCtl(t, proto.Scope{
		Mode: "blacklist", AllowBroadcast: false,
		WhitelistSSIDs: []string{"CorpNet-Guest"},
	})
	argv, err := c.buildStressArgv("p")
	if err != nil {
		t.Fatalf("probe/blacklist/1-SSID: unexpected err: %v", err)
	}
	if joined := strings.Join(argv, " "); !strings.Contains(joined, "-f ") {
		t.Fatalf("probe argv = %q, want a -f target file", joined)
	}
}

func TestBuildStressArgv_ProbeRejectsMultiple(t *testing.T) {
	// One MAC + one SSID = two entries -> ambiguous, refused.
	c := newStressCtl(t, proto.Scope{
		Mode: "whitelist", AllowBroadcast: true,
		WhitelistMACs: []string{"aa:bb:cc:dd:ee:01"}, WhitelistSSIDs: []string{"CorpNet"},
	})
	if _, err := c.buildStressArgv("p"); err == nil {
		t.Fatal("probe with two whitelist entries should be refused")
	}
}

func TestBuildStressArgv_DeauthBlacklistSpareList(t *testing.T) {
	// Deauth amok under blacklist writes the blacklist MACs as a -w spare list.
	c := newStressCtl(t, proto.Scope{
		Mode: "blacklist", AllowBroadcast: true,
		BlacklistMACs: []string{"aa:bb:cc:dd:ee:01"},
	})
	argv, err := c.buildStressArgv("d")
	if err != nil {
		t.Fatalf("deauth/blacklist: unexpected err: %v", err)
	}
	if joined := strings.Join(argv, " "); !strings.Contains(joined, "-w ") {
		t.Fatalf("deauth/blacklist argv = %q, want a -w spare list", joined)
	}
}
