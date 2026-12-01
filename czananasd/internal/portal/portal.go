// Package portal is the captive-portal landing-page config (DESIGN §5.7 portal
// behavior). It is shared by czananasd (which owns conf/fakeap/portal.json and
// serves portal.get/set) and cz-portal (which renders it). Keeping the model +
// default + renderer here means one source of truth and one shipped default.
//
// The page content lives in JSON, not in code, so it is editable -- today via
// portal.set over the socket, later via the on-device editor (the same path
// that will edit the SSID pool and scope).
package portal

import (
	"bytes"
	"encoding/json"
	"html/template"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Theme is the page's colors. All are validated as hex before they reach CSS.
type Theme struct {
	BG     string `json:"bg"`     // page background
	FG     string `json:"fg"`     // body text
	Accent string `json:"accent"` // heading
}

// Config is the full editable landing page.
type Config struct {
	Title   string `json:"title"`   // browser tab / <title>
	Heading string `json:"heading"` // big line
	Message string `json:"message"` // body paragraph (newlines preserved)
	Theme   Theme  `json:"theme"`
}

// Default is the shipped look -- the one the operator liked. It is written to
// disk when no portal.json exists yet, and is the fallback when one is corrupt.
func Default() Config {
	return Config{
		Title:   "Network Access",
		Heading: "You're connected",
		Message: "This is a monitored network operated for an authorized assessment.",
		Theme:   Theme{BG: "#0f1117", FG: "#e6e6e6", Accent: "#e6e6e6"},
	}
}

var hexColor = regexp.MustCompile(`^#(?:[0-9a-fA-F]{3}|[0-9a-fA-F]{6})$`)

func pick(v, def string) string {
	if strings.TrimSpace(v) == "" {
		return def
	}
	return v
}

func pickColor(v, def string) string {
	if hexColor.MatchString(strings.TrimSpace(v)) {
		return strings.TrimSpace(v)
	}
	return def
}

// Normalized fills blank/invalid fields from Default so a partial or hand-broken
// file still renders something sane.
func (c Config) Normalized() Config {
	d := Default()
	return Config{
		Title:   pick(c.Title, d.Title),
		Heading: pick(c.Heading, d.Heading),
		Message: pick(c.Message, d.Message),
		Theme: Theme{
			BG:     pickColor(c.Theme.BG, d.Theme.BG),
			FG:     pickColor(c.Theme.FG, d.Theme.FG),
			Accent: pickColor(c.Theme.Accent, d.Theme.Accent),
		},
	}
}

// Load reads portal.json, falling back to Default on any error, and normalizes.
func Load(path string) Config {
	b, err := os.ReadFile(path)
	if err != nil {
		return Default()
	}
	var c Config
	if json.Unmarshal(b, &c) != nil {
		return Default()
	}
	return c.Normalized()
}

// Save writes portal.json (pretty-printed for hand/editor edits).
func Save(path string, c Config) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(c.Normalized(), "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(b, '\n'), 0644)
}

var page = template.Must(template.New("portal").Parse(`<!doctype html>
<html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>{{.Title}}</title>
<style>
  :root{color-scheme:light dark}
  body{font-family:system-ui,sans-serif;margin:0;min-height:100vh;display:grid;
       place-items:center;background:{{.BG}};color:{{.FG}}}
  .card{max-width:22rem;padding:2rem;text-align:center;line-height:1.5}
  h1{font-size:1.3rem;margin:0 0 .5rem;color:{{.Accent}}}
  p{opacity:.85;font-size:.95rem;white-space:pre-wrap;margin:0}
</style></head>
<body><div class="card">
  <h1>{{.Heading}}</h1>
  <p>{{.Message}}</p>
</div></body></html>
`))

// HTML renders the landing page. Text fields are auto-escaped in HTML context;
// colors are hex-validated (Normalized) then passed as template.CSS so they land
// in <style> without being blanked -- no CSS/HTML injection from the JSON.
func (c Config) HTML() []byte {
	n := c.Normalized()
	var buf bytes.Buffer
	_ = page.Execute(&buf, struct {
		Title, Heading, Message string
		BG, FG, Accent          template.CSS
	}{
		Title:   n.Title,
		Heading: n.Heading,
		Message: n.Message,
		BG:      template.CSS(n.Theme.BG),
		FG:      template.CSS(n.Theme.FG),
		Accent:  template.CSS(n.Theme.Accent),
	})
	return buf.Bytes()
}
