package control

import (
	"encoding/json"
	"os"

	"czananasd/internal/proto"
)

// defaultPool seeds a fresh install with common lures (§5.6); harvest grows it.
var defaultPool = []proto.PoolEntry{
	{SSID: "Free_WiFi", State: "active"},
	{SSID: "attwifi", State: "active"},
	{SSID: "xfinitywifi", State: "active"},
	{SSID: "Google Starbucks", State: "active"},
	{SSID: "eduroam", State: "active"},
}

type poolFile struct {
	SSIDs []proto.PoolEntry `json:"ssids"`
}

// loadPool reads conf/pool.json, seeding defaults when absent/invalid. Any state
// that isn't "removed" is normalised to "active".
func loadPool(path string) []proto.PoolEntry {
	b, err := os.ReadFile(path)
	if err != nil {
		return append([]proto.PoolEntry(nil), defaultPool...)
	}
	var pf poolFile
	if json.Unmarshal(b, &pf) != nil || pf.SSIDs == nil {
		return append([]proto.PoolEntry(nil), defaultPool...)
	}
	for i := range pf.SSIDs {
		if pf.SSIDs[i].State != "removed" {
			pf.SSIDs[i].State = "active"
		}
	}
	return pf.SSIDs
}

func savePool(path string, entries []proto.PoolEntry) error {
	if entries == nil {
		entries = []proto.PoolEntry{}
	}
	b, err := json.MarshalIndent(poolFile{SSIDs: entries}, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(b, '\n'), 0644)
}

func poolHas(entries []proto.PoolEntry, ssid string) bool {
	for _, e := range entries {
		if e.SSID == ssid {
			return true
		}
	}
	return false
}

func removePoolEntry(entries []proto.PoolEntry, ssid string) []proto.PoolEntry {
	out := []proto.PoolEntry{}
	for _, e := range entries {
		if e.SSID != ssid {
			out = append(out, e)
		}
	}
	return out
}

func setPoolState(entries []proto.PoolEntry, ssid, state string) []proto.PoolEntry {
	for i := range entries {
		if entries[i].SSID == ssid {
			entries[i].State = state
		}
	}
	return entries
}

func containsStr(xs []string, x string) bool {
	for _, v := range xs {
		if v == x {
			return true
		}
	}
	return false
}
