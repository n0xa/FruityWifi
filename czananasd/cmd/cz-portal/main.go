// cz-portal is the FakeAP captive-portal web server (DESIGN §5.7 portal
// behavior). It binds :80 on the AP's gateway address and answers every request
// with a neutral landing page. That is deliberately all it does: returning a
// page (instead of the sentinel each OS expects) is what makes the client mark
// the network "joined, captive portal present" and stop timing out on DHCP. It
// collects nothing and presents no login form.
package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

const landing = `<!doctype html>
<html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>Network Access</title>
<style>
  :root{color-scheme:light dark}
  body{font-family:system-ui,sans-serif;margin:0;min-height:100vh;display:grid;
       place-items:center;background:#0f1117;color:#e6e6e6}
  .card{max-width:22rem;padding:2rem;text-align:center;line-height:1.5}
  h1{font-size:1.3rem;margin:0 0 .5rem}
  p{opacity:.8;font-size:.95rem}
</style></head>
<body><div class="card">
  <h1>You're connected</h1>
  <p>This is a monitored network operated for an authorized assessment.</p>
</div></body></html>`

func main() {
	addr := flag.String("addr", ":80", "listen address")
	flag.String("flag", "", "portal.on flag path (unused; keeps the unit's ConditionPathExists honest)")
	flag.Parse()

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// Android's /generate_204 probe: answer with content (not 204) so the
		// captive portal is detected rather than the client thinking it's online.
		log.Printf("portal hit: %s %s%s (%s)", r.Method, r.Host, r.URL.Path, strings.Split(r.RemoteAddr, ":")[0])
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(landing))
	})

	srv := &http.Server{
		Addr:         *addr,
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}
	log.Printf("cz-portal listening on %s", *addr)
	if err := srv.ListenAndServe(); err != nil {
		log.Printf("cz-portal: %v", err)
		os.Exit(1)
	}
}
