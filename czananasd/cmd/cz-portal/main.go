// cz-portal is the FakeAP captive-portal web server (DESIGN §5.7 portal
// behavior). It binds :80 and answers every request with the landing page from
// conf/fakeap/portal.json (rendered via internal/portal). Returning a page
// instead of the sentinel each OS expects is what makes the client mark the
// network "joined, captive portal present" and stop timing out on DHCP. It
// collects nothing and presents no login form.
//
// The config is re-read when the file changes, so edits (portal.set over the
// socket, or the on-device editor later) take effect without a restart.
package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"czananasd/internal/portal"
)

// cache serves the rendered page and re-renders only when portal.json changes.
type cache struct {
	path string
	mu   sync.Mutex
	mod  time.Time
	html []byte
}

func (c *cache) render() []byte {
	c.mu.Lock()
	defer c.mu.Unlock()
	var mod time.Time
	if fi, err := os.Stat(c.path); err == nil {
		mod = fi.ModTime()
	}
	if c.html == nil || !mod.Equal(c.mod) {
		c.html = portal.Load(c.path).Page()
		c.mod = mod
	}
	return c.html
}

func main() {
	addr := flag.String("addr", ":80", "listen address")
	conf := flag.String("config", "/usr/share/czananas/conf/fakeap/portal.json", "landing-page config")
	flag.String("flag", "", "portal.on flag path (unused; keeps the unit's ConditionPathExists honest)")
	flag.Parse()

	c := &cache{path: *conf}
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// Every path (incl. OS probes like /generate_204, /hotspot-detect.html)
		// gets the page -- content, not the expected sentinel -> portal detected.
		log.Printf("portal hit: %s %s%s (%s)", r.Method, r.Host, r.URL.Path, strings.Split(r.RemoteAddr, ":")[0])
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(c.render())
	})

	srv := &http.Server{
		Addr:         *addr,
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}
	log.Printf("cz-portal listening on %s (config %s)", *addr, *conf)
	if err := srv.ListenAndServe(); err != nil {
		log.Printf("cz-portal: %v", err)
		os.Exit(1)
	}
}
