package ui

import (
	"image"
	"image/color"
)

// Hint is one key -> action row for the context-help overlay.
type Hint struct {
	Key    string
	Action string
}

// HelpOverlay draws a centered modal listing the current screen's hotkeys, so
// screens can keep a one-line footer instead of spelling every key out. Any key
// dismisses it (the caller handles that). This is the project's standard "press
// h for keys" pattern -- every screen supplies its own hints.
func HelpOverlay(dst *image.RGBA, t Theme, title string, hints []Hint) {
	const rowH = 12
	pw := ScreenW - 44
	ph := 26 + len(hints)*rowH + 10
	if ph > ScreenH-4 {
		ph = ScreenH - 4
	}
	x := (ScreenW - pw) / 2
	y := (ScreenH - ph) / 2

	fillRect(dst, 0, 0, ScreenW, ScreenH, color.RGBA{0, 0, 0, 150}) // dim backdrop
	fillRect(dst, x, y, pw, ph, blend(t.BG, t.Accent, 0.12))
	strokeRect(dst, x, y, pw, ph, t.Accent)

	text(dst, x+12, y+6, title, t.Palette[3], 1)
	fillRect(dst, x+12, y+18, pw-24, 1, dim(t.Accent, 0.5))

	ky := y + 24
	footerY := y + ph - 11
	for _, h := range hints {
		if ky+rowH > footerY {
			break // never overrun the footer line
		}
		kw := textWidth(h.Key, 1) + 8
		strokeRect(dst, x+14, ky-1, kw, 11, dim(t.Accent, 0.7))
		text(dst, x+18, ky, h.Key, t.Text, 1)
		text(dst, x+14+kw+8, ky, h.Action, dim(t.Text, 0.85), 1)
		ky += rowH
	}
	text(dst, x+12, footerY, "any key closes", dim(t.Text, 0.5), 1)
}
