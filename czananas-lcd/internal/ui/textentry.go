package ui

import (
	"image"
	"image/color"
)

// TextEntry overlays a modal input box on an existing frame: a prompt, the
// current text with a block cursor, and key hints. The caller feeds it runes /
// backspace and decides commit vs cancel.
func TextEntry(dst *image.RGBA, t Theme, prompt, buf string) {
	const w, h = ScreenW - 40, 70
	x := (ScreenW - w) / 2
	y := (ScreenH - h) / 2

	fillRect(dst, 0, 0, ScreenW, ScreenH, color.RGBA{0, 0, 0, 150}) // dim backdrop
	fillRect(dst, x, y, w, h, blend(t.BG, t.Accent, 0.12))
	strokeRect(dst, x, y, w, h, t.Accent)

	text(dst, x+10, y+8, truncate(prompt, (w-20)/7), t.Palette[3], 1)

	// Input field, showing the tail of the buffer if it overflows.
	fy := y + 26
	fillRect(dst, x+10, fy, w-20, 18, blend(t.BG, t.Text, 0.08))
	strokeRect(dst, x+10, fy, w-20, 18, dim(t.Text, 0.5))
	shown := buf
	maxch := (w - 28) / 7
	if len(shown) > maxch {
		shown = shown[len(shown)-maxch:]
	}
	text(dst, x+14, fy+3, shown, t.Text, 1)
	cx := x + 14 + textWidth(shown, 1)
	fillRect(dst, cx, fy+2, 6, 12, dim(t.Accent, 0.9)) // block cursor

	text(dst, x+10, y+h-14, "Bksp del  Enter ok  Esc cancel", dim(t.Text, 0.5), 1)
}
