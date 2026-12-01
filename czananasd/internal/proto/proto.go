// Package proto is the wire contract between czananasd and its clients (the LCD
// today, the rebuilt web UI later). One JSON object per line, request then
// response, over the Unix socket (docs/DESIGN-czananas.md §5.7).
//
// It is DTOs only -- no behaviour -- so a client in any language can speak it.
package proto

// Request is one line of JSON from a client.
type Request struct {
	Intent string            `json:"intent"`
	Mode   string            `json:"mode,omitempty"`  // mode.start / mode.stop
	SSID   string            `json:"ssid,omitempty"`  // pool.*
	State  string            `json:"state,omitempty"` // pool.setstate: active|removed
	Scope  *Scope            `json:"scope,omitempty"` // scope.set
	Opts   map[string]string `json:"opts,omitempty"`  // mode options (presentation/behavior)
}

// Response is one line of JSON back. Data carries the intent-specific payload.
type Response struct {
	OK   bool        `json:"ok"`
	Err  string      `json:"err,omitempty"`
	Data interface{} `json:"data,omitempty"`
}

// Scope mirrors engagement_scope.php's on-disk object EXACTLY, so the daemon and
// the legacy PHP gate share one source of truth during the transition.
type Scope struct {
	Mode           string   `json:"mode"` // "" (fail-closed) | whitelist | blacklist
	Clients        []string `json:"clients"`
	SSIDs          []string `json:"ssids"`
	AllowBroadcast bool     `json:"allow_broadcast"`
}

// Status is the "status" intent payload: a snapshot the UI renders at a glance.
type Status struct {
	Mode     string            `json:"mode"`     // radio mode active now, "" if none
	Radios   map[string]string `json:"radios"`   // iface -> mode holding it, or "free"
	Scope    ScopeSummary      `json:"scope"`    // scope at a glance
	Services map[string]bool   `json:"services"` // mode -> primary unit active
}

// ScopeSummary is the status view of the scope (counts, not the full lists).
type ScopeSummary struct {
	Mode           string `json:"mode"`
	Configured     bool   `json:"configured"`
	Clients        int    `json:"clients"`
	SSIDs          int    `json:"ssids"`
	AllowBroadcast bool   `json:"allow_broadcast"`
}

// PoolEntry mirrors one conf/pool.json SSID (§5.6): active = beaconed,
// removed = soft-excluded (re-activated if probed again).
type PoolEntry struct {
	SSID  string `json:"ssid"`
	State string `json:"state"` // active | removed
}
