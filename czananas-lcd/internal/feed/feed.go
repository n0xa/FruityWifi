// Package feed tails the CZAnanas event bus JSONL sink (§5.3,
// /run/czananas/events.jsonl) and distils it to user-facing Alerts. The feed
// is append-only on tmpfs; we track a byte offset and only ever consume whole
// lines, so a half-written tail line is picked up on the next poll.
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

// Alert is one user-facing event distilled from the feed. Noise (ap.seen,
// status, rule.matched/skipped) is dropped.
type Alert struct {
	TS   float64
	Sev  int    // severity; higher is worse, 0 unknown
	Msg  string // one-line message
	Kind string // notify | alert | error
}

// Tailer follows the feed from a byte offset.
type Tailer struct {
	path string
	off  int64
}

// Open opens the feed and returns up to keepLast backfilled alerts (so the
// screen isn't empty if events predate launch). A missing feed is not an error.
func Open(path string, keepLast int) (*Tailer, []Alert) {
	t := &Tailer{path: path}
	data, end := t.read(0)
	t.off = end
	all := parseLines(data)
	if len(all) > keepLast {
		all = all[len(all)-keepLast:]
	}
	return t, all
}

// Poll returns alerts appended since the last call.
func (t *Tailer) Poll() []Alert {
	data, end := t.read(t.off)
	t.off = end
	return parseLines(data)
}

// read returns whole lines available from `from` and the new offset (advanced
// only past the last complete line). Handles truncation/rotation.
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
		return nil, from // no complete line yet
	}
	return data[:nl+1], from + int64(nl+1)
}

func parseLines(data []byte) []Alert {
	if len(data) == 0 {
		return nil
	}
	var out []Alert
	for _, line := range bytes.Split(data, []byte{'\n'}) {
		if len(bytes.TrimSpace(line)) == 0 {
			continue
		}
		if a, ok := parse(line); ok {
			out = append(out, a)
		}
	}
	return out
}

func parse(line []byte) (Alert, bool) {
	var m map[string]any
	if json.Unmarshal(line, &m) != nil {
		return Alert{}, false
	}
	typ, _ := m["type"].(string)
	ts := toF(m["ts"])
	switch typ {
	case "notify":
		return Alert{TS: ts, Sev: int(toF(m["severity"])), Msg: str(m["msg"]), Kind: "notify"}, true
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
		return Alert{TS: ts, Sev: int(toF(m["severity"])), Msg: msg, Kind: "alert"}, true
	case "rule.error":
		return Alert{TS: ts, Sev: 20, Msg: "rule error: " + str(m["rule"]), Kind: "error"}, true
	case "device.state":
		if str(m["state"]) == "failed" {
			return Alert{TS: ts, Sev: 15, Msg: "iface " + str(m["device"]) + " failed", Kind: "error"}, true
		}
	}
	return Alert{}, false
}

func toF(v any) float64 {
	switch n := v.(type) {
	case float64:
		return n
	case json.Number:
		f, _ := n.Float64()
		return f
	case string:
		var f float64
		_, _ = sscan(n, &f)
		return f
	}
	return 0
}

func str(v any) string {
	switch s := v.(type) {
	case string:
		return s
	case float64:
		// render whole numbers without a trailing .0
		if s == float64(int64(s)) {
			return itoa(int64(s))
		}
	}
	return ""
}

func sscan(s string, f *float64) (int, error) {
	var neg bool
	i := 0
	if i < len(s) && (s[i] == '-' || s[i] == '+') {
		neg = s[i] == '-'
		i++
	}
	var val float64
	seen := false
	for ; i < len(s) && s[i] >= '0' && s[i] <= '9'; i++ {
		val = val*10 + float64(s[i]-'0')
		seen = true
	}
	if !seen {
		return 0, errNoNum
	}
	if neg {
		val = -val
	}
	*f = val
	return 1, nil
}

var errNoNum = errString("no number")

type errString string

func (e errString) Error() string { return string(e) }

func itoa(v int64) string {
	if v == 0 {
		return "0"
	}
	neg := v < 0
	if neg {
		v = -v
	}
	var b [20]byte
	i := len(b)
	for v > 0 {
		i--
		b[i] = byte('0' + v%10)
		v /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}
