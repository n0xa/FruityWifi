// Package sysinfo reads live device status for the top bar -- clock and
// battery -- straight from the kernel, no cgo. The Cardputer Zero's battery is
// a bq27220 fuel gauge exposed at /sys/class/power_supply/bq27220-0.
package sysinfo

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Batt is a battery reading. Present is false when no battery is found.
type Batt struct {
	Present  bool
	Percent  int // 0..100
	Charging bool
}

// Battery returns the first power_supply of type "Battery".
func Battery() Batt {
	dirs, _ := filepath.Glob("/sys/class/power_supply/*")
	for _, d := range dirs {
		if readTrim(filepath.Join(d, "type")) != "Battery" {
			continue
		}
		b := Batt{Present: true}
		if p, err := strconv.Atoi(readTrim(filepath.Join(d, "capacity"))); err == nil {
			b.Percent = clamp(p, 0, 100)
		}
		switch readTrim(filepath.Join(d, "status")) {
		case "Charging", "Full":
			b.Charging = true
		}
		return b
	}
	return Batt{}
}

// Clock returns the local time as HH:MM (24-hour).
func Clock() string { return time.Now().Format("15:04") }

func readTrim(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
