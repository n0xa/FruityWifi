// Package portal is the captive-portal page (DESIGN §5.7 portal behavior). It is
// shared by czananasd (which owns conf/fakeap/portal.json and serves
// portal.get/set) and cz-portal (which serves it).
//
// The page is RAW HTML the operator authors: whatever is in the `html` field is
// served verbatim as the captive-portal page. The content lives in JSON, not in
// code, so it is editable over the socket (portal.set) and in the on-device
// multi-line editor. The operator is responsible for the page content and for
// using it only in an authorized engagement.
package portal

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

// Config is the captive-portal page: a single raw-HTML document.
type Config struct {
	HTML string `json:"html"`
}

// defaultHTML is the benign page shipped on first run (the "you're connected"
// landing the operator liked). It collects nothing and has no form.
const defaultHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>Network Access</title>
<style>
  :root{color-scheme:light dark}
  body{font-family:system-ui,sans-serif;margin:0;min-height:100vh;display:grid;
       place-items:center;background:#0f1117;color:#e6e6e6}
  .card{max-width:22rem;padding:2rem;text-align:center;line-height:1.5}
  h1{font-size:1.3rem;margin:0 0 .5rem}
  p{opacity:.85;font-size:.95rem}
</style></head>
<body><div class="card">
  <h1>You're connected</h1>
  <p>This is a monitored network operated for an authorized assessment.</p>
</div></body></html>
`

// Default is the shipped page, written on first run and the fallback for a
// missing/empty file.
func Default() Config { return Config{HTML: defaultHTML} }

// Normalized falls back to the default when the HTML is blank.
func (c Config) Normalized() Config {
	if strings.TrimSpace(c.HTML) == "" {
		return Default()
	}
	return c
}

// Load reads portal.json, falling back to Default on any error.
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

// Save writes portal.json (pretty-printed).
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

// Page is the bytes cz-portal serves: the operator's raw HTML, verbatim.
func (c Config) Page() []byte { return []byte(c.Normalized().HTML) }
