// czananasd is the CZAnanas control plane (docs/DESIGN-czananas.md §5.7): a
// single unprivileged daemon that owns a Unix socket and is the only thing that
// starts/stops operating modes. It enforces the engagement scope (fail-closed)
// and the attack-radio lease centrally; the LCD and the future web UI are thin
// clients that send JSON intents and hold no privilege of their own.
//
// Wire: one JSON object per line, request then response (see internal/proto).
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"log"
	"net"
	"os"
	"os/signal"
	"os/user"
	"path/filepath"
	"strconv"
	"syscall"

	"czananasd/internal/control"
	"czananasd/internal/proto"
)

func main() {
	sock := flag.String("sock", "/run/czananasd/czananasd.sock", "unix socket path")
	scopePath := flag.String("scope", "/usr/share/czananas/conf/engagement-scope.json", "engagement scope json (shared with the PHP gate)")
	poolPath := flag.String("pool", "/usr/share/czananas/conf/pool.json", "fakeap ssid pool json")
	fakeapDir := flag.String("fakeap", "/usr/share/czananas/conf/fakeap", "fakeap config dir (generated conf + settings)")
	iface := flag.String("iface", "wlan1", "attack radio interface the arbiter leases")
	group := flag.String("group", "czconsole", "unix group granted socket access")
	flag.Parse()

	ctrl := control.New(control.Config{
		ScopePath:   *scopePath,
		PoolPath:    *poolPath,
		FakeAPDir:   *fakeapDir,
		AttackIface: *iface,
	})

	if err := os.MkdirAll(filepath.Dir(*sock), 0755); err != nil {
		log.Fatalf("mkdir %s: %v", filepath.Dir(*sock), err)
	}
	_ = os.Remove(*sock) // clear a stale socket from an unclean exit
	ln, err := net.Listen("unix", *sock)
	if err != nil {
		log.Fatalf("listen %s: %v", *sock, err)
	}

	// Group-gate the socket: owner rw, group rw, others none, so a client in the
	// operator group (czconsole) can connect and nobody else can.
	if g, gerr := user.LookupGroup(*group); gerr == nil {
		if gid, cerr := strconv.Atoi(g.Gid); cerr == nil {
			_ = os.Chown(*sock, -1, gid)
		}
	} else {
		log.Printf("warning: group %q not found; leaving socket group unchanged", *group)
	}
	_ = os.Chmod(*sock, 0660)

	// Clean up the socket on SIGINT/SIGTERM so restarts don't trip on it.
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sig
		_ = ln.Close()
		_ = os.Remove(*sock)
		os.Exit(0)
	}()

	log.Printf("czananasd listening on %s (iface=%s group=%s)", *sock, *iface, *group)
	for {
		conn, aerr := ln.Accept()
		if aerr != nil {
			if ne, ok := aerr.(net.Error); ok && ne.Timeout() {
				continue
			}
			return // listener closed (shutdown)
		}
		go serve(conn, ctrl)
	}
}

// serve handles one client connection: read request lines, dispatch, write one
// JSON response line each. A client may pipeline many requests on one connection.
func serve(conn net.Conn, ctrl *control.Controller) {
	defer conn.Close()
	sc := bufio.NewScanner(conn)
	sc.Buffer(make([]byte, 0, 64*1024), 1<<20)
	enc := json.NewEncoder(conn) // Encode writes a trailing newline => line-delimited
	for sc.Scan() {
		line := sc.Bytes()
		if len(line) == 0 {
			continue
		}
		var req proto.Request
		if err := json.Unmarshal(line, &req); err != nil {
			_ = enc.Encode(proto.Response{OK: false, Err: "bad json: " + err.Error()})
			continue
		}
		_ = enc.Encode(ctrl.Handle(req))
	}
}
