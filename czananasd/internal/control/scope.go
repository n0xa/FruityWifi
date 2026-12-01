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

// loadScope reads and validates the scope, fail-closed to mode "" on any problem
// (mirrors scope_load()). Clients/SSIDs are always non-nil so JSON emits [] not null.
func loadScope(path string) proto.Scope {
	def := proto.Scope{Mode: "", Clients: []string{}, SSIDs: []string{}, AllowBroadcast: false}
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
	clients := []string{}
	for _, c := range s.Clients {
		if n := normMAC(c); n != "" {
			clients = append(clients, n)
		}
	}
	ssids := []string{}
	for _, x := range s.SSIDs {
		if x = strings.TrimSpace(x); x != "" {
			ssids = append(ssids, x)
		}
	}
	return proto.Scope{
		Mode:           s.Mode,
		Clients:        dedupe(clients),
		SSIDs:          dedupe(ssids),
		AllowBroadcast: s.AllowBroadcast,
	}
}

// saveScope normalises and persists the scope (mirrors scope_save()).
func saveScope(path string, s proto.Scope) error {
	mode := s.Mode
	if mode != "whitelist" && mode != "blacklist" {
		mode = ""
	}
	clients := []string{}
	for _, c := range s.Clients {
		if n := normMAC(c); n != "" {
			clients = append(clients, n)
		}
	}
	ssids := []string{}
	for _, x := range s.SSIDs {
		if x = strings.TrimSpace(x); x != "" {
			ssids = append(ssids, x)
		}
	}
	obj := proto.Scope{
		Mode:           mode,
		Clients:        dedupe(clients),
		SSIDs:          dedupe(ssids),
		AllowBroadcast: s.AllowBroadcast,
	}
	b, err := json.MarshalIndent(obj, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(b, '\n'), 0644)
}

func scopeConfigured(s proto.Scope) bool { return s.Mode != "" }

// scopeCanRun mirrors scope_can_run(): fail-closed gate for an attack kind.
//
//	passive    -> always
//	targeted   -> once a scope is set
//	broadcast  -> scope set AND allow_broadcast
//	untargeted -> broadcast + refused under whitelist
func scopeCanRun(s proto.Scope, kind string) (bool, string) {
	if kind == "passive" {
		return true, ""
	}
	if !scopeConfigured(s) {
		return false, "No engagement scope is set. Choose whitelist or blacklist in setup first."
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
