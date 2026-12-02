package ui

import "image"

// ListEditData drives the generic string-list editor (SSID/MAC lists, scope
// blacklist, etc). The caller owns add/remove + persistence; this just renders.
type ListEditData struct {
	Title string
	Items []string
	Sel   int
	Empty string // shown centered when Items is empty
}

// LeVisible is the list-editor viewport height in rows.
const LeVisible = 5

const (
	leListY = barH + 32
	leRowH  = 17
)

// ListEdit renders a scrollable, selectable string list with an add/remove
// footer. Esc backs out; the full key list lives under 'h'.
func ListEdit(t Theme, bar Bar, d ListEditData, scroll int) *image.RGBA {
	c := image.NewRGBA(image.Rect(0, 0, ScreenW, ScreenH))
	drawBackground(c, t)
	drawTopBar(c, t, bar)

	text(c, 8, barH+6, truncate(d.Title, 22), t.Palette[4], 2)
	cnt := "(" + itoa(len(d.Items)) + ")"
	text(c, ScreenW-8-textWidth(cnt, 1), barH+10, cnt, dim(t.Text, 0.5), 1)
	fillRect(c, 8, leListY-8, ScreenW-16, 1, dim(t.Accent, 0.5))

	if len(d.Items) == 0 {
		msg := d.Empty
		if msg == "" {
			msg = "empty"
		}
		text(c, (ScreenW-textWidth(msg, 1))/2, leListY+20, msg, dim(t.Text, 0.6), 1)
	} else {
		if scroll < 0 {
			scroll = 0
		}
		for i := 0; i < LeVisible; i++ {
			idx := scroll + i
			if idx >= len(d.Items) {
				break
			}
			y := leListY + i*leRowH
			seld := idx == d.Sel
			if seld {
				fillRect(c, 6, y-2, ScreenW-12, leRowH-2, blend(t.BG, t.Accent, 0.25))
			}
			tc := t.Text
			if !seld {
				tc = dim(t.Text, 0.85)
			}
			fillRect(c, 11, y+4, 5, 5, dim(t.Accent, 0.8))
			text(c, 22, y+1, truncate(d.Items[idx], 40), tc, 1)
		}
		drawScrollbarAt(c, t, len(d.Items), scroll, leListY, LeVisible*leRowH, LeVisible)
	}

	y := ScreenH - 11
	fillRect(c, 0, y-3, ScreenW, 1, dim(t.Accent, 0.4))
	text(c, 8, y, "A add   R del   h keys", dim(t.Text, 0.5), 1)
	text(c, ScreenW-8-textWidth("Esc", 1), y, "Esc", dim(t.Text, 0.5), 1)
	return c
}
