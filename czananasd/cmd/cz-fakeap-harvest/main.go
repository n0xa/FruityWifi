// cz-fakeap-harvest tails the FakeAP (hostapd-mana loud) log and folds every
// probed SSID into the pool via czananasd's pool.harvest intent
// (docs/DESIGN-czananas.md §5.6). It runs as part of cz-fakeap.target and stops
// with it; it holds no privilege, just the socket + read on the log file.
//
// The parser matches hostapd-mana's single-quoted SSID form (e.g. "Directed
// probe request for SSID 'Foo'"); verify/tune against the box's real loud output.
package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"flag"
	"io"
	"log"
	"net"
	"os"
	"regexp"
	"time"
)

var ssidRe = regexp.MustCompile(`SSID '([^']{1,32})'`)

func main() {
	logPath := flag.String("log", "/usr/share/czananas/logs/fakeap.log", "fakeap (hostapd-mana) log to tail")
	sock := flag.String("sock", "/run/czananasd/czananasd.sock", "czananasd socket")
	flag.Parse()

	f, err := openTail(*logPath)
	if err != nil {
		log.Fatalf("open %s: %v", *logPath, err)
	}
	defer f.Close()

	log.Printf("cz-fakeap-harvest: tailing %s", *logPath)
	r := bufio.NewReader(f)
	seen := map[string]bool{}
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			if err == io.EOF {
				time.Sleep(500 * time.Millisecond)
				continue
			}
			log.Printf("read: %v", err)
			time.Sleep(time.Second)
			continue
		}
		for _, m := range ssidRe.FindAllStringSubmatch(line, -1) {
			ssid := m[1]
			if ssid == "" || seen[ssid] {
				continue
			}
			seen[ssid] = true
			if err := harvest(*sock, ssid); err != nil {
				log.Printf("harvest %q: %v", ssid, err)
				delete(seen, ssid) // allow a retry on the next sighting
			} else {
				log.Printf("harvested SSID %q", ssid)
			}
		}
	}
}

// openTail waits for the log to exist (the AP service creates it on start), then
// opens it and seeks to the end so we only read probes from here on.
func openTail(path string) (*os.File, error) {
	for i := 0; i < 120; i++ {
		f, err := os.Open(path)
		if err == nil {
			_, _ = f.Seek(0, io.SeekEnd)
			return f, nil
		}
		time.Sleep(time.Second)
	}
	return nil, errors.New("fakeap log never appeared")
}

func harvest(sock, ssid string) error {
	conn, err := net.DialTimeout("unix", sock, 2*time.Second)
	if err != nil {
		return err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(3 * time.Second))
	req, _ := json.Marshal(map[string]string{"intent": "pool.harvest", "ssid": ssid})
	if _, err := conn.Write(append(req, '\n')); err != nil {
		return err
	}
	line, err := bufio.NewReader(conn).ReadBytes('\n')
	if err != nil && len(line) == 0 {
		return err
	}
	var resp struct {
		OK  bool   `json:"ok"`
		Err string `json:"err"`
	}
	if err := json.Unmarshal(line, &resp); err != nil {
		return err
	}
	if !resp.OK {
		return errors.New(resp.Err)
	}
	return nil
}
