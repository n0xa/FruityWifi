package ui

import (
	"image"
	"image/color"
)

// Scope-gate selectable rows (docs/DESIGN-czananas.md §5.2/§5.7).
const (
	GateMode = iota
	GateBroadcast
	GateConfirm
	GateRows
)

// ScopeGate renders the first-run engagement-scope gate: the box is fail-closed
// until the operator picks a policy here (the on-device equivalent of the web
// scope_setup flow). sel is the active row; mode is "whitelist"|"blacklist".
func ScopeGate(t Theme, bar Bar, sel int, mode string, broadcast bool) *image.RGBA {
	c := image.NewRGBA(image.Rect(0, 0, ScreenW, ScreenH))
	drawBackground(c, t)
	drawTopBar(c, t, bar)

	warn := rgb(0xffd23f)
	title := "ENGAGEMENT SCOPE"
	text(c, (ScreenW-textWidth(title, 2))/2, barH+6, title, warn, 2)
	sub := "fail-closed -- set a policy to unlock"
	text(c, (ScreenW-textWidth(sub, 1))/2, barH+26, sub, dim(t.Text, 0.55), 1)

	y0 := barH + 44
	const rowH = 24
	gateRow(c, t, y0+0*rowH, sel == GateMode, "POLICY", gatePolicyVal(mode))
	gateRow(c, t, y0+1*rowH, sel == GateBroadcast, "BROADCAST", gateOnOff(broadcast))
	gateConfirm(c, t, y0+2*rowH, sel == GateConfirm)

	y := ScreenH - 13
	fillRect(c, 0, y-3, ScreenW, 1, dim(t.Accent, 0.4))
	text(c, 8, y, "F/X move  C change", dim(t.Text, 0.5), 1)
	hint := "Enter select"
	text(c, ScreenW-8-textWidth(hint, 1), y, hint, dim(t.Text, 0.5), 1)
	return c
}

func gateRow(c *image.RGBA, t Theme, y int, seld bool, label, val string) {
	if seld {
		fillRect(c, 8, y-2, ScreenW-16, 20, blend(t.BG, t.Accent, 0.28))
		strokeRect(c, 8, y-2, ScreenW-16, 20, t.Accent)
	}
	lc := dim(t.Text, 0.8)
	if seld {
		lc = t.Text
	}
	text(c, 16, y+2, label, lc, 1)
	text(c, ScreenW-20-textWidth(val, 1), y+2, val, t.Palette[3], 1)
}

func gateConfirm(c *image.RGBA, t Theme, y int, seld bool) {
	label := "CONFIRM & UNLOCK"
	w := textWidth(label, 1) + 24
	x := (ScreenW - w) / 2
	col := t.Palette[2]
	ink := color.RGBA{0x12, 0x08, 0x1a, 0xff}
	if seld {
		fillRect(c, x, y-2, w, 20, col)
		text(c, x+12, y+2, label, ink, 1)
	} else {
		strokeRect(c, x, y-2, w, 20, dim(col, 0.8))
		text(c, x+12, y+2, label, dim(col, 0.9), 1)
	}
}

func gatePolicyVal(mode string) string {
	if mode == "whitelist" {
		return "< WHITELIST >"
	}
	return "< BLACKLIST >"
}

func gateOnOff(b bool) string {
	if b {
		return "< ALLOWED >"
	}
	return "< BLOCKED >"
}
