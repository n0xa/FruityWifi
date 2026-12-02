package ui

import "image"

// StressRow is one selectable mdk3 test.
type StressRow struct {
	Letter string
	Name   string
}

// StressData is everything the Stress screen renders.
type StressData struct {
	Running   bool
	Sel       int // selected test row
	Tests     []StressRow
	ScopeMode string // whitelist | blacklist | "" (unset)
	PPS       int
}

const (
	stListY = barH + 26
	stRowH  = 18
)

// Stress renders the mdk3 Stress-mode screen: pick a test, see the active scope,
// S to fire (the daemon enforces WHICH against the engagement scope). Offensive
// RF is the operator's responsibility.
func Stress(t Theme, bar Bar, d StressData) *image.RGBA {
	c := image.NewRGBA(image.Rect(0, 0, ScreenW, ScreenH))
	drawBackground(c, t)
	drawTopBar(c, t, bar)

	red := rgb(0xff3b30)
	text(c, 8, barH+5, "STRESS", red, 2)
	badge, bcol := "IDLE", dim(t.Text, 0.5)
	if d.Running {
		badge, bcol = "FIRING", red
	}
	bw := textWidth(badge, 1) + 10
	bx := ScreenW - 8 - bw
	strokeRect(c, bx, barH+6, bw, 14, bcol)
	text(c, bx+5, barH+8, badge, bcol, 1)

	// Test list (left) -- the selected one is what S fires.
	for i, r := range d.Tests {
		y := stListY + i*stRowH
		seld := i == d.Sel
		if seld {
			fillRect(c, 6, y-2, 150, 16, blend(t.BG, red, 0.28))
			strokeRect(c, 6, y-2, 150, 16, red)
		}
		lc := dim(t.Text, 0.8)
		if seld {
			lc = t.Text
		}
		// letter chip
		strokeRect(c, 12, y-1, 11, 12, dim(red, 0.8))
		text(c, 15, y, r.Letter, red, 1)
		text(c, 30, y, r.Name, lc, 1)
	}

	// Right column: engagement scope context.
	rx := 172
	text(c, rx, stListY, "SCOPE", dim(t.Text, 0.55), 1)
	sm := d.ScopeMode
	smc := rgb(0xff3b30)
	switch sm {
	case "whitelist":
		sm, smc = "whitelist", rgb(0x3cffb4)
	case "blacklist":
		sm, smc = "blacklist", rgb(0xffd23f)
	default:
		sm = "UNSET"
	}
	text(c, rx, stListY+13, sm, smc, 1)
	hint := "whitelist = aim at"
	hint2 := "scoped targets"
	if d.ScopeMode == "blacklist" {
		hint, hint2 = "blacklist = deauth", "all but spared"
	}
	text(c, rx, stListY+32, hint, dim(t.Text, 0.6), 1)
	text(c, rx, stListY+44, hint2, dim(t.Text, 0.6), 1)
	if d.PPS > 0 {
		text(c, rx, stListY+62, "pps "+itoa(d.PPS), dim(t.Text, 0.6), 1)
	}

	y := ScreenH - 13
	fillRect(c, 0, y-3, ScreenW, 1, dim(t.Accent, 0.4))
	key := "S fire"
	if d.Running {
		key = "S stop"
	}
	text(c, 8, y, key+"   h keys", dim(t.Text, 0.5), 1)
	text(c, ScreenW-8-textWidth("Esc", 1), y, "Esc", dim(t.Text, 0.5), 1)
	return c
}
