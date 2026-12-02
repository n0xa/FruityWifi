package ui

import (
	"image"
	"image/color"
)

// TextEntry overlays a modal input box on an existing frame: a prompt, the
// current text with a caret at `cursor` (rune index), and key hints. The field
// windows horizontally so the caret stays visible. The caller feeds it runes /
// backspace / caret moves and decides commit vs cancel.
func TextEntry(dst *image.RGBA, t Theme, prompt, buf string, cursor int) {
	const w, h = ScreenW - 40, 70
	x := (ScreenW - w) / 2
	y := (ScreenH - h) / 2

	fillRect(dst, 0, 0, ScreenW, ScreenH, color.RGBA{0, 0, 0, 150}) // dim backdrop
	fillRect(dst, x, y, w, h, blend(t.BG, t.Accent, 0.12))
	strokeRect(dst, x, y, w, h, t.Accent)

	text(dst, x+10, y+8, truncate(prompt, (w-20)/7), t.Palette[3], 1)

	// Input field, windowed so the caret is on-screen.
	fy := y + 26
	fillRect(dst, x+10, fy, w-20, 18, blend(t.BG, t.Text, 0.08))
	strokeRect(dst, x+10, fy, w-20, 18, dim(t.Text, 0.5))

	runes := []rune(buf)
	if cursor < 0 {
		cursor = 0
	}
	if cursor > len(runes) {
		cursor = len(runes)
	}
	maxch := (w - 28) / 7
	if maxch < 1 {
		maxch = 1
	}
	start := 0
	if cursor > maxch-1 {
		start = cursor - (maxch - 1)
	}
	end := start + maxch
	if end > len(runes) {
		end = len(runes)
	}
	text(dst, x+14, fy+3, string(runes[start:end]), t.Text, 1)
	cx := x + 14 + (cursor-start)*7
	fillRect(dst, cx, fy+2, 6, 12, dim(t.Accent, 0.9)) // block caret

	text(dst, x+10, y+h-14, "Fn+Z/C move  Bksp del  Enter ok  Esc", dim(t.Text, 0.5), 1)
}
