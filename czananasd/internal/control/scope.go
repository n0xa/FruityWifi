package control

import (
	"encoding/json"
	"os"
	"regexp"
	"strings"

	"czananasd/internal/proto"
)

var macRe = regexp.MustCompile(`^([0-9a-f]{2}:){5}[0-9a-f]{2}$`)

// normMAC lowercases/normalises a MAC to aa:bb:cc:dd:ee:ff, or "" if invalid --
// identical to engagement_scope.php's scope_norm_mac().
func normMAC(m string) string {
	m = strings.ToLower(strings.TrimSpace(m))
	m = strings.ReplaceAll(m, "-", ":")
	if macRe.MatchString(m) {
		return m
	}
	return ""
}

func dedupe(in []string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, s := range in {
		if s != "" && !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

func normMACs(in []string) []string {
	out := []string{}
	for _, c := range in {
		if n := normMAC(c); n != "" {
			out = append(out, n)
		}
	}
	return dedupe(out)
}

func trimSSIDs(in []string) []string {
	out := []string{}
	for _, x := range in {
		if x = strings.TrimSpace(x); x != "" {
			out = append(out, x)
		}
	}
	return dedupe(out)
}

// activeMACs / activeSSIDs are the lists the current mode puts in force -- the
// whitelist under whitelist mode, the blacklist under blacklist mode. These feed
// the PHP-compat clients/ssids fields and the enforcement checks.
func activeMACs(s proto.Scope) []string {
	if s.Mode == "whitelist" {
		return s.WhitelistMACs
	}
	if s.Mode == "blacklist" {
		return s.BlacklistMACs
	}
	return []string{}
}

func activeSSIDs(s proto.Scope) []string {
	if s.Mode == "whitelist" {
		return s.WhitelistSSIDs
	}
	if s.Mode == "blacklist" {
		return s.BlacklistSSIDs
	}
	return []string{}
}

// loadScope reads and validates the scope, fail-closed to mode "" on any problem.
// A legacy {clients,ssids} file (no four-list fields) migrates into the active
// mode's lists. All slices are non-nil so JSON emits [] not null.
func loadScope(path string) proto.Scope {
	def := proto.Scope{
		Mode: "", AllowBroadcast: false,
		WhitelistMACs: []string{}, BlacklistMACs: []string{},
		WhitelistSSIDs: []string{}, BlacklistSSIDs: []string{},
		Clients: []string{}, SSIDs: []string{},
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return def
	}
	var s proto.Scope
	if json.Unmarshal(b, &s) != nil {
		return def
	}
	if s.Mode != "whitelist" && s.Mode != "blacklist" {
		s.Mode = ""
	}
	out := proto.Scope{
		Mode:           s.Mode,
		AllowBroadcast: s.AllowBroadcast,
		WhitelistMACs:  normMACs(s.WhitelistMACs),
		BlacklistMACs:  normMACs(s.BlacklistMACs),
		WhitelistSSIDs: trimSSIDs(s.WhitelistSSIDs),
		BlacklistSSIDs: trimSSIDs(s.BlacklistSSIDs),
	}
	// Migrate a pre-four-list file: fold legacy clients/ssids into the active
	// mode's list if that list is otherwise empty (idempotent -- a file the daemon
	// itself wrote has clients==active list, so this is a no-op on re-read).
	legMACs, legSSIDs := normMACs(s.Clients), trimSSIDs(s.SSIDs)
	switch out.Mode {
	case "whitelist":
		if len(out.WhitelistMACs) == 0 {
			out.WhitelistMACs = legMACs
		}
		if len(out.WhitelistSSIDs) == 0 {
			out.WhitelistSSIDs = legSSIDs
		}
	case "blacklist":
		if len(out.BlacklistMACs) == 0 {
			out.BlacklistMACs = legMACs
		}
		if len(out.BlacklistSSIDs) == 0 {
			out.BlacklistSSIDs = legSSIDs
		}
	}
	out.Clients = append([]string{}, activeMACs(out)...)
	out.SSIDs = append([]string{}, activeSSIDs(out)...)
	return out
}

// saveScope normalises the four lists, derives the PHP-compat clients/ssids from
// the active mode, and persists everything.
func saveScope(path string, s proto.Scope) error {
	mode := s.Mode
	if mode != "whitelist" && mode != "blacklist" {
		mode = ""
	}
	obj := proto.Scope{
		Mode:           mode,
		AllowBroadcast: s.AllowBroadcast,
		WhitelistMACs:  normMACs(s.WhitelistMACs),
		BlacklistMACs:  normMACs(s.BlacklistMACs),
		WhitelistSSIDs: trimSSIDs(s.WhitelistSSIDs),
		BlacklistSSIDs: trimSSIDs(s.BlacklistSSIDs),
	}
	obj.Clients = append([]string{}, activeMACs(obj)...)
	obj.SSIDs = append([]string{}, activeSSIDs(obj)...)
	b, err := json.MarshalIndent(obj, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(b, '\n'), 0644)
}

func scopeConfigured(s proto.Scope) bool { return s.Mode != "" }

// scopeCanRun is the fail-closed gate for an attack kind (2026-12-01 semantics):
//
//	passive    -> always
//	configured -> a mode is set (else nothing offensive runs)
//	whitelist with BOTH whitelists empty -> inert (nothing is in scope)
//	blacklist  -> permissive, except broadcast needs allow_broadcast
//	broadcast  -> scope set AND allow_broadcast
//	untargeted -> broadcast + refused under whitelist
//
// Per-target checks (an SSID must be in the SSID whitelist, a deauth MAC must be
// enumerated) are enforced where a mode consumes a specific target; this is the
// coarse kind-level gate.
func scopeCanRun(s proto.Scope, kind string) (bool, string) {
	if kind == "passive" {
		return true, ""
	}
	if !scopeConfigured(s) {
		return false, "No engagement scope is set. Choose whitelist or blacklist in setup first."
	}
	if s.Mode == "whitelist" && len(s.WhitelistMACs) == 0 && len(s.WhitelistSSIDs) == 0 {
		return false, "Whitelist scope is empty -- nothing is in scope to act on. Add an SSID or MAC to a whitelist first."
	}
	if kind == "broadcast" || kind == "untargeted" {
		if !s.AllowBroadcast {
			return false, "Broadcast actions are disabled in this engagement scope. Enable 'allow broadcast' to permit loud beacons / whole-AP deauth."
		}
		if kind == "untargeted" && s.Mode == "whitelist" {
			return false, "An untargeted sweep has no scoped AP to aim at under whitelist. Name the target, or use blacklist."
		}
	}
	return true, ""
}
