// Package ctl is the LCD's thin client of the czananasd control plane
// (docs/DESIGN-czananas.md §5.7). Each call is a short-lived Unix-socket
// round-trip: one JSON request line, one JSON response line. The LCD holds no
// privilege -- it sends intents and renders what comes back; czananasd decides.
package ctl

import (
	"bufio"
	"encoding/json"
	"errors"
	"net"
	"time"
)

// DefaultSock is where czananasd.service listens (RuntimeDirectory=czananasd).
const DefaultSock = "/run/czananasd/czananasd.sock"

// Scope mirrors the daemon's full scope object (scope.get/set). Four explicit
// lists; Clients/SSIDs are daemon-derived compat fields (read-only here).
type Scope struct {
	Mode           string   `json:"mode"` // "" | whitelist | blacklist
	AllowBroadcast bool     `json:"allow_broadcast"`
	WhitelistMACs  []string `json:"whitelist_macs"`
	BlacklistMACs  []string `json:"blacklist_macs"`
	WhitelistSSIDs []string `json:"whitelist_ssids"`
	BlacklistSSIDs []string `json:"blacklist_ssids"`
	Clients        []string `json:"clients"`
	SSIDs          []string `json:"ssids"`
}

// ScopeSummary is the counts-only view inside Status.
type ScopeSummary struct {
	Mode           string `json:"mode"`
	Configured     bool   `json:"configured"`
	Clients        int    `json:"clients"`
	SSIDs          int    `json:"ssids"`
	AllowBroadcast bool   `json:"allow_broadcast"`
}

// Status is the control-plane snapshot the UI renders at a glance.
type Status struct {
	Mode     string            `json:"mode"`
	Radios   map[string]string `json:"radios"`
	Scope    ScopeSummary      `json:"scope"`
	Services map[string]bool   `json:"services"`
}

// PoolEntry is one FakeAP SSID-pool row.
type PoolEntry struct {
	SSID  string `json:"ssid"`
	State string `json:"state"` // active | removed
}

type request struct {
	Intent string            `json:"intent"`
	Mode   string            `json:"mode,omitempty"`
	SSID   string            `json:"ssid,omitempty"`
	State  string            `json:"state,omitempty"`
	Scope  *Scope            `json:"scope,omitempty"`
	Opts   map[string]string `json:"opts,omitempty"`
}

type response struct {
	OK   bool            `json:"ok"`
	Err  string          `json:"err"`
	Data json.RawMessage `json:"data"`
}

// Client talks to one czananasd socket.
type Client struct{ Sock string }

func New() *Client { return &Client{Sock: DefaultSock} }

func (c *Client) call(req request, out interface{}) error {
	sock := c.Sock
	if sock == "" {
		sock = DefaultSock
	}
	conn, err := net.DialTimeout("unix", sock, 2*time.Second)
	if err != nil {
		return errors.New("control plane unavailable")
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(3 * time.Second))

	b, _ := json.Marshal(req)
	if _, err := conn.Write(append(b, '\n')); err != nil {
		return err
	}
	line, err := bufio.NewReader(conn).ReadBytes('\n')
	if err != nil && len(line) == 0 {
		return err
	}
	var resp response
	if err := json.Unmarshal(line, &resp); err != nil {
		return err
	}
	if !resp.OK {
		if resp.Err == "" {
			resp.Err = "request failed"
		}
		return errors.New(resp.Err)
	}
	if out != nil && len(resp.Data) > 0 {
		return json.Unmarshal(resp.Data, out)
	}
	return nil
}

// Status returns the control-plane snapshot.
func (c *Client) Status() (Status, error) {
	var s Status
	err := c.call(request{Intent: "status"}, &s)
	return s, err
}

// ScopeGet / ScopeSet read and write the full engagement scope.
func (c *Client) ScopeGet() (Scope, error) {
	var s Scope
	err := c.call(request{Intent: "scope.get"}, &s)
	return s, err
}

func (c *Client) ScopeSet(s Scope) error {
	return c.call(request{Intent: "scope.set", Scope: &s}, nil)
}

// ModeStart / ModeStop start or stop an operating mode (scope-checked and
// radio-arbitrated by the daemon).
func (c *Client) ModeStart(mode string) error {
	return c.call(request{Intent: "mode.start", Mode: mode}, nil)
}

func (c *Client) ModeStop(mode string) error {
	return c.call(request{Intent: "mode.stop", Mode: mode}, nil)
}

type poolResp struct {
	SSIDs []PoolEntry `json:"ssids"`
}

// PoolList / PoolAdd / PoolSetState / PoolBlacklist manage the FakeAP SSID pool.
func (c *Client) PoolList() ([]PoolEntry, error) {
	var p poolResp
	err := c.call(request{Intent: "pool.list"}, &p)
	return p.SSIDs, err
}

func (c *Client) PoolAdd(ssid string) error {
	return c.call(request{Intent: "pool.add", SSID: ssid}, nil)
}

func (c *Client) PoolSetState(ssid, state string) error {
	return c.call(request{Intent: "pool.setstate", SSID: ssid, State: state}, nil)
}

func (c *Client) PoolBlacklist(ssid string) error {
	return c.call(request{Intent: "pool.blacklist", SSID: ssid}, nil)
}

// FakeAP is the rogue-AP settings (fakeap.get/set).
type FakeAP struct {
	SSID         string `json:"ssid"`
	Channel      int    `json:"channel"`
	Loud         bool   `json:"loud"`
	Presentation string `json:"presentation"`
	Behavior     string `json:"behavior"`     // portal | gateway
	RotatePool   bool   `json:"rotate_pool"`  // SSID-pool spray (fights sustained joins)
	PrimarySSID  string `json:"primary_ssid"` // resolved beacon SSID (top-of-pool/else)
}

// Portal is the captive-portal landing page (portal.get/set).
type Portal struct {
	Title   string `json:"title"`
	Heading string `json:"heading"`
	Message string `json:"message"`
	Theme   struct {
		BG     string `json:"bg"`
		FG     string `json:"fg"`
		Accent string `json:"accent"`
	} `json:"theme"`
}

func (c *Client) PortalGet() (Portal, error) {
	var p Portal
	err := c.call(request{Intent: "portal.get"}, &p)
	return p, err
}

func (c *Client) PortalSet(opts map[string]string) (Portal, error) {
	var p Portal
	err := c.call(request{Intent: "portal.set", Opts: opts}, &p)
	return p, err
}

// Stress is the mdk3 Stress-mode settings (stress.get/set).
type Stress struct {
	Test string `json:"test"` // a|b|d|m|p
	Name string `json:"name"`
	PPS  int    `json:"pps"`
}

func (c *Client) StressGet() (Stress, error) {
	var s Stress
	err := c.call(request{Intent: "stress.get"}, &s)
	return s, err
}

func (c *Client) StressSet(opts map[string]string) (Stress, error) {
	var s Stress
	err := c.call(request{Intent: "stress.set", Opts: opts}, &s)
	return s, err
}

func (c *Client) FakeapGet() (FakeAP, error) {
	var f FakeAP
	err := c.call(request{Intent: "fakeap.get"}, &f)
	return f, err
}

// FakeapSet overrides only the keys present in opts (ssid/channel/loud/presentation).
func (c *Client) FakeapSet(opts map[string]string) (FakeAP, error) {
	var f FakeAP
	err := c.call(request{Intent: "fakeap.set", Opts: opts}, &f)
	return f, err
}
