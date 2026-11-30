// Package feed tails the CZAnanas event bus JSONL sink (§5.3,
// /run/czananas/events.jsonl) and hands back raw events. Consumers classify
// each event into what they need: AsAlert for the Alerts screen, AsAP for the
// Scan screen. The feed is append-only on tmpfs; we track a byte offset and
// only ever consume whole lines, so a half-written tail line is picked up next
// poll.
package feed

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"strings"
)

// DefaultPath is the §5.3 feed sink.
const DefaultPath = "/run/czananas/events.jsonl"

// Event is one parsed feed line.
type Event struct {
	Type string
	TS   float64
	Raw  map[string]any
}

// Alert is a user-facing event for the Alerts screen.
type Alert struct {
	TS   float64
	Sev  int
	Msg  string
	Kind string // notify | alert | error
}

// AP is one access-point sighting for the Scan screen.
type AP struct {
	SSID     string
	BSSID    string
	Strength int // 0..100 (NetworkManager quality)
	Freq     int // MHz
	Channel  int
	TS       float64 // last seen
}

// Device is one Kismet device sighting (Scan DEV view).
type Device struct {
	MAC   string
	Name  string
	DType string // AP | STA | BR | DEV | ADH | WDS | ?
	Chan  int
	Sig   int // dBm (0 = unknown)
	Pkts  int
	TS    float64 // last seen
}

// PktChan is a per-channel packet count (last 60s).
type PktChan struct {
	Ch   int
	Pkts int
	Rate int
}

// PktStats is a Kismet packet-rate snapshot (Scan PKT view).
type PktStats struct {
	Rate     int // pkts/sec (avg over last minute)
	Total60  int // packets in the last 60s
	Devices  int
	Channels []PktChan
	TS       float64
}

// GPS is a gpsd fix snapshot (status bar + wardrive screen).
type GPS struct {
	GpsdUp  bool
	Device  bool
	Silent  bool // device present but sending no data (unpowered/disconnected)
	Mode    int  // 0/1 none, 2 = 2D, 3 = 3D
	Lat     float64
	Lon     float64
	Sats    int // satellites used
	SatsVis int // satellites in view
	TS      float64
}

// Tailer follows the feed from a byte offset.
type Tailer struct {
	path string
	off  int64
}

// Open opens the feed and returns up to keepLast backfilled events (so screens
// aren't empty if events predate launch). A missing feed is not an error.
func Open(path string, keepLast int) (*Tailer, []Event) {
	t := &Tailer{path: path}
	data, end := t.read(0)
	t.off = end
	all := parseLines(data)
	if len(all) > keepLast {
		all = all[len(all)-keepLast:]
	}
	return t, all
}

// Poll returns events appended since the last call.
func (t *Tailer) Poll() []Event {
	data, end := t.read(t.off)
	t.off = end
	return parseLines(data)
}

// AsAlert distils an event into a user-facing alert (notify / kismet.alert /
// failure states); ap.seen and status noise return false.
func AsAlert(ev Event) (Alert, bool) {
	m := ev.Raw
	switch ev.Type {
	case "notify":
		return Alert{TS: ev.TS, Sev: int(toF(m["severity"])), Msg: str(m["msg"]), Kind: "notify"}, true
	case "kismet.alert":
		msg := strings.TrimSpace(str(m["alert"]))
		if c := str(m["class"]); c != "" {
			msg = strings.TrimSpace(msg + " [" + c + "]")
		}
		if b := str(m["bssid"]); b != "" {
			msg += " " + b
		}
		if ch := str(m["channel"]); ch != "" {
			msg += " ch" + ch
		}
		return Alert{TS: ev.TS, Sev: int(toF(m["severity"])), Msg: msg, Kind: "alert"}, true
	case "rule.error":
		return Alert{TS: ev.TS, Sev: 20, Msg: "rule error: " + str(m["rule"]), Kind: "error"}, true
	case "device.state":
		if str(m["state"]) == "failed" {
			return Alert{TS: ev.TS, Sev: 15, Msg: "iface " + str(m["device"]) + " failed", Kind: "error"}, true
		}
	}
	return Alert{}, false
}

// AsAP distils an ap.seen event into an AP sighting.
func AsAP(ev Event) (AP, bool) {
	if ev.Type != "ap.seen" {
		return AP{}, false
	}
	m := ev.Raw
	freq := int(toF(m["freq"]))
	ap := AP{
		SSID:     str(m["ssid"]),
		BSSID:    str(m["bssid"]),
		Strength: int(toF(m["strength"])),
		Freq:     freq,
		Channel:  FreqToChan(freq),
		TS:       ev.TS,
	}
	if ap.BSSID == "" {
		return AP{}, false
	}
	return ap, true
}

// AsDevice distils a device.seen event into a Device sighting.
func AsDevice(ev Event) (Device, bool) {
	if ev.Type != "device.seen" {
		return Device{}, false
	}
	m := ev.Raw
	mac := str(m["mac"])
	if mac == "" {
		return Device{}, false
	}
	return Device{
		MAC:   mac,
		Name:  str(m["name"]),
		DType: str(m["dtype"]),
		Chan:  int(toF(m["chan"])),
		Sig:   int(toF(m["sig"])),
		Pkts:  int(toF(m["pkts"])),
		TS:    ev.TS,
	}, true
}

// AsPktStats distils a packet.stats event into a PktStats snapshot.
func AsPktStats(ev Event) (PktStats, bool) {
	if ev.Type != "packet.stats" {
		return PktStats{}, false
	}
	m := ev.Raw
	p := PktStats{
		Rate:    int(toF(m["rate"])),
		Total60: int(toF(m["total60"])),
		Devices: int(toF(m["devices"])),
		TS:      ev.TS,
	}
	if raw, ok := m["channels"].([]any); ok {
		for _, c := range raw {
			cm, ok := c.(map[string]any)
			if !ok {
				continue
			}
			p.Channels = append(p.Channels, PktChan{
				Ch:   int(toF(cm["ch"])),
				Pkts: int(toF(cm["pkts"])),
				Rate: int(toF(cm["rate"])),
			})
		}
	}
	return p, true
}

// WigleStatus is the WiGLE adapter heartbeat (WIG view).
type WigleStatus struct {
	Configured bool
	Online     bool
	User       string
	Error      string
	TS         float64
}

// WigleTx is one WiGLE upload transaction.
type WigleTx struct {
	Transid  string
	File     string
	Status   string // W queued / P processing / D done / E error
	Pct      int
	Wait     int
	Gps      int // discoveredGps -- new geolocated APs (leaderboard)
	TotalGps int
	Gen      int // new cell towers
	Bt       int // new bluetooth
}

// AsWigleStatus distils a wigle.status event.
func AsWigleStatus(ev Event) (WigleStatus, bool) {
	if ev.Type != "wigle.status" {
		return WigleStatus{}, false
	}
	m := ev.Raw
	return WigleStatus{
		Configured: boolOf(m["configured"]),
		Online:     boolOf(m["online"]),
		User:       str(m["user"]),
		Error:      str(m["error"]),
		TS:         ev.TS,
	}, true
}

// AsWigleTx distils a wigle.transactions event into the upload list.
func AsWigleTx(ev Event) ([]WigleTx, bool) {
	if ev.Type != "wigle.transactions" {
		return nil, false
	}
	raw, ok := ev.Raw["items"].([]any)
	if !ok {
		return nil, true // empty list is valid
	}
	var out []WigleTx
	for _, it := range raw {
		m, ok := it.(map[string]any)
		if !ok {
			continue
		}
		out = append(out, WigleTx{
			Transid:  str(m["transid"]),
			File:     str(m["file"]),
			Status:   str(m["status"]),
			Pct:      int(toF(m["pct"])),
			Wait:     int(toF(m["wait"])),
			Gps:      int(toF(m["gps"])),
			TotalGps: int(toF(m["totalGps"])),
			Gen:      int(toF(m["gen"])),
			Bt:       int(toF(m["bt"])),
		})
	}
	return out, true
}

// AsGPS distils a gps.status event into a GPS snapshot.
func AsGPS(ev Event) (GPS, bool) {
	if ev.Type != "gps.status" {
		return GPS{}, false
	}
	m := ev.Raw
	g := GPS{
		GpsdUp:  boolOf(m["gpsd"]),
		Device:  boolOf(m["device"]),
		Silent:  boolOf(m["silent"]),
		Mode:    int(toF(m["mode"])),
		Lat:     toF(m["lat"]),
		Lon:     toF(m["lon"]),
		Sats:    int(toF(m["sats"])),
		SatsVis: int(toF(m["sats_vis"])),
		TS:      ev.TS,
	}
	return g, true
}

func boolOf(v any) bool {
	b, _ := v.(bool)
	return b
}

// FreqToChan maps a centre frequency (MHz) to a Wi-Fi channel number.
func FreqToChan(mhz int) int {
	switch {
	case mhz == 2484:
		return 14
	case mhz >= 2412 && mhz <= 2472:
		return (mhz - 2407) / 5
	case mhz >= 5000 && mhz < 5900:
		return (mhz - 5000) / 5
	case mhz >= 5955 && mhz <= 7115: // 6 GHz
		return (mhz - 5950) / 5
	}
	return 0
}

func (t *Tailer) read(from int64) ([]byte, int64) {
	f, err := os.Open(t.path)
	if err != nil {
		return nil, from
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil {
		return nil, from
	}
	size := fi.Size()
	if size < from { // truncated/rotated
		from = 0
	}
	if size <= from {
		return nil, from
	}
	if _, err := f.Seek(from, io.SeekStart); err != nil {
		return nil, from
	}
	data, err := io.ReadAll(f)
	if err != nil {
		return nil, from
	}
	nl := bytes.LastIndexByte(data, '\n')
	if nl < 0 {
		return nil, from
	}
	return data[:nl+1], from + int64(nl+1)
}

func parseLines(data []byte) []Event {
	if len(data) == 0 {
		return nil
	}
	var out []Event
	for _, line := range bytes.Split(data, []byte{'\n'}) {
		if len(bytes.TrimSpace(line)) == 0 {
			continue
		}
		var m map[string]any
		if json.Unmarshal(line, &m) != nil {
			continue
		}
		typ, _ := m["type"].(string)
		if typ == "" {
			continue
		}
		out = append(out, Event{Type: typ, TS: toF(m["ts"]), Raw: m})
	}
	return out
}

func toF(v any) float64 {
	switch n := v.(type) {
	case float64:
		return n
	case json.Number:
		f, _ := n.Float64()
		return f
	}
	return 0
}

func str(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}
