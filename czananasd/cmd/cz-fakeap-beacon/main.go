// cz-fakeap-beacon makes the FakeAP SSID pool visible like a Pineapple's.
//
// hostapd-mana v2.6 is probe-driven: it won't beacon a static pool, only SSIDs
// it has learned from probes (DESIGN §5.6). So we rotate the AP's advertised SSID
// through the active pool (~2s each) via hostapd-mana's MANA_CHANGE_SSID ctrl
// command -- the pool then shows up across a device's scan window, while KARMA
// still answers directed probes for every SSID. Part of cz-fakeap.target.
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"os/exec"
	"strings"
	"time"
)

func main() {
	sock := flag.String("sock", "/run/czananasd/czananasd.sock", "czananasd socket")
	ctrlDir := flag.String("ctrl", "/var/run/hostapd-mana", "hostapd-mana ctrl interface dir")
	conf := flag.String("conf", "/usr/share/czananas/conf/fakeap/hostapd-mana.conf", "generated conf (iface + primary ssid)")
	interval := flag.Duration("interval", 2*time.Second, "SSID rotation interval")
	flag.Parse()

	iface, primary := parseConf(*conf)
	if iface == "" {
		iface = "wlan1"
	}

	// Wait for hostapd-mana's ctrl socket to appear.
	ctrlPath := *ctrlDir + "/" + iface
	ready := false
	for i := 0; i < 60; i++ {
		if _, err := os.Stat(ctrlPath); err == nil {
			ready = true
			break
		}
		time.Sleep(time.Second)
	}
	if !ready {
		log.Fatalf("ctrl socket %s never appeared", ctrlPath)
	}
	log.Printf("cz-fakeap-beacon: rotating pool on %s every %s", iface, *interval)

	t := time.NewTicker(*interval)
	defer t.Stop()
	i := 0
	for range t.C {
		// Freeze rotation while any station is associated: a client joins the SSID
		// that was beaconing when it associated, and moving the beacon out from
		// under it breaks DHCP/portal. Rotate only to *attract*, hold to *keep*.
		if stationsAssociated(*ctrlDir, iface) {
			continue
		}
		// Rotation set = primary + active pool, deduped, refreshed each tick so
		// pool edits take effect without a restart.
		rot := dedupe(append([]string{primary}, activePool(*sock)...))
		if len(rot) == 0 {
			continue
		}
		ssid := rot[i%len(rot)]
		i++
		if err := changeSSID(*ctrlDir, iface, ssid); err != nil {
			log.Printf("change ssid %q: %v", ssid, err)
		}
	}
}

func changeSSID(ctrlDir, iface, ssid string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "hostapd_cli", "-p", ctrlDir, "-i", iface, "MANA_CHANGE_SSID", ssid).CombinedOutput()
	if err != nil {
		return fmt.Errorf("%v: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

// stationsAssociated reports whether hostapd has any associated station. It uses
// `all_sta`, which prints a stanza per station (empty when none).
func stationsAssociated(ctrlDir, iface string) bool {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "hostapd_cli", "-p", ctrlDir, "-i", iface, "all_sta").Output()
	if err != nil {
		return false // can't tell -> don't wedge rotation
	}
	return strings.Contains(string(out), ":") // a MAC line means a station
}

func activePool(sock string) []string {
	conn, err := net.DialTimeout("unix", sock, 2*time.Second)
	if err != nil {
		return nil
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(3 * time.Second))
	_, _ = conn.Write([]byte(`{"intent":"pool.list"}` + "\n"))
	line, _ := bufio.NewReader(conn).ReadBytes('\n')
	var resp struct {
		OK   bool `json:"ok"`
		Data struct {
			SSIDs []struct {
				SSID  string `json:"ssid"`
				State string `json:"state"`
			} `json:"ssids"`
		} `json:"data"`
	}
	if json.Unmarshal(line, &resp) != nil {
		return nil
	}
	var out []string
	for _, e := range resp.Data.SSIDs {
		if e.State != "removed" {
			out = append(out, e.SSID)
		}
	}
	return out
}

func parseConf(path string) (iface, ssid string) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", ""
	}
	for _, line := range strings.Split(string(b), "\n") {
		if v, ok := strings.CutPrefix(line, "interface="); ok {
			iface = strings.TrimSpace(v)
		}
		if v, ok := strings.CutPrefix(line, "ssid="); ok {
			ssid = strings.TrimSpace(v)
		}
	}
	return iface, ssid
}

func dedupe(in []string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, s := range in {
		if s != "" && !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}
