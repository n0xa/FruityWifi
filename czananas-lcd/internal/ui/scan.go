package ui

import (
	"image"
	"image/color"
)

// APRow is one rendered access-point sighting (mapped by the caller from feed).
type APRow struct {
	SSID     string
	BSSID    string
	Strength int // 0..100
	Channel  int
}

// Scan view tabs. Only APs is populated from NetworkManager today; Devices and
// Packets are Kismet-backed (see docs/DESIGN-czananas.md §5.3 roadmap).
const (
	ScanAPs = iota
	ScanDevices
	ScanPackets
	ScanViews
)

var scanTabs = [ScanViews]string{"APs", "DEV", "PKT"}

// Scan renders the recon screen for the given view. sweep animates the header
// radar; scroll is the top visible row of the list.
func Scan(t Theme, bar Bar, rows []APRow, scroll, view int, sweep float64) *image.RGBA {
	c := image.NewRGBA(image.Rect(0, 0, ScreenW, ScreenH))
	drawBackground(c, t)
	drawTopBar(c, t, bar)

	// header: title, view tabs, live radar
	text(c, 8, alHdrY, "SCAN", t.Palette[2], 1)
	tx := 8 + textWidth("SCAN  ", 1)
	for i, lab := range scanTabs {
		if i == ScanAPs && view == ScanAPs {
			lab += " " + itoa(len(rows))
		}
		col := dim(t.Text, 0.4)
		if i == view {
			col = t.Accent
		}
		text(c, tx, alHdrY, lab, col, 1)
		w := textWidth(lab, 1)
		if i == view {
			fillRect(c, tx, alHdrY+11, w, 1, t.Accent)
		}
		tx += w + 10
	}
	drawRadar(c, ScreenW-18, alHdrY+4, 8, sweep, t.Palette[2])
	fillRect(c, 8, alHdrY+15, ScreenW-16, 1, dim(t.Accent, 0.5))

	if view != ScanAPs {
		text(c, (ScreenW-textWidth("REQUIRES KISMET", 1))/2, 74, "REQUIRES KISMET", dim(t.Text, 0.7), 1)
		sub := "device & packet recon"
		text(c, (ScreenW-textWidth(sub, 1))/2, 92, sub, dim(t.Text, 0.4), 1)
		footerScan(c, t)
		return c
	}

	if len(rows) == 0 {
		text(c, (ScreenW-textWidth("SCANNING", 2))/2, 80, "SCANNING", dim(t.Text, 0.7), 2)
		footerScan(c, t)
		return c
	}

	if scroll < 0 {
		scroll = 0
	}
	if scroll > len(rows)-1 {
		scroll = len(rows) - 1
	}
	for i := 0; i < alRows; i++ {
		idx := scroll + i
		if idx >= len(rows) {
			break
		}
		drawAPRow(c, t, alListY+i*alRowH, rows[idx])
	}
	drawScrollbar(c, t, len(rows), scroll)
	footerScan(c, t)
	return c
}

func footerScan(c *image.RGBA, t Theme) {
	y := ScreenH - 13
	fillRect(c, 0, y-3, ScreenW, 1, dim(t.Accent, 0.4))
	text(c, 8, y, "Z/C view  F/X scroll", dim(t.Text, 0.5), 1)
	hint := "Esc back"
	text(c, ScreenW-8-textWidth(hint, 1), y, hint, dim(t.Text, 0.5), 1)
}

func drawAPRow(c *image.RGBA, t Theme, y int, r APRow) {
	col := sigColor(t, r.Strength)
	// signal bars (1..4 by strength), coloured
	bars := r.Strength/25 + 1
	if bars > 4 {
		bars = 4
	}
	for b := 0; b < 4; b++ {
		bh := 2 + b*2
		bc := dim(t.Text, 0.25)
		if b < bars {
			bc = col
		}
		fillRect(c, 6+b*3, y+9-bh, 2, bh, bc)
	}
	ssid := r.SSID
	if ssid == "" {
		ssid = "<hidden>"
	}
	text(c, 22, y, truncate(ssid, 15), t.Text, 1)
	text(c, 132, y, r.BSSID, dim(t.Text, 0.55), 1)
	text(c, 256, y, "c"+itoa(r.Channel), dim(t.Text, 0.7), 1)
	s := itoa(r.Strength)
	text(c, ScreenW-12-textWidth(s, 1), y, s, col, 1)
}

// sigColor: strong = good (cyan), mid = orange, weak = red.
func sigColor(t Theme, strength int) color.RGBA {
	switch {
	case strength >= 60:
		return t.Palette[3] // cyan
	case strength >= 30:
		return rgb(0xff9f1c) // orange
	default:
		return rgb(0xff3b30) // red
	}
}
