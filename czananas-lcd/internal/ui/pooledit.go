package ui

import "image"

// PoolEditData drives the full-screen SSID Pool editor (reached from Settings).
// Rows carry active/removed state, so it reuses drawPoolRow (shared with the
// FakeAP tile) rather than the plain ListEdit.
type PoolEditData struct {
	Rows []FakePoolRow
	Sel  int
}

const (
	peListY = barH + 32
	peRowH  = 17
	PeRows  = 5 // visible rows (exported for the caller's scroll math)
)

// PoolEdit renders the SSID pool with add / toggle / blacklist controls.
func PoolEdit(t Theme, bar Bar, d PoolEditData, scroll int) *image.RGBA {
	c := image.NewRGBA(image.Rect(0, 0, ScreenW, ScreenH))
	drawBackground(c, t)
	drawTopBar(c, t, bar)

	text(c, 8, barH+6, "SSID POOL", t.Palette[3], 2)
	cnt := "(" + itoa(len(d.Rows)) + ")"
	text(c, ScreenW-8-textWidth(cnt, 1), barH+10, cnt, dim(t.Text, 0.5), 1)
	fillRect(c, 8, peListY-8, ScreenW-16, 1, dim(t.Accent, 0.5))

	if len(d.Rows) == 0 {
		msg := "POOL EMPTY"
		text(c, (ScreenW-textWidth(msg, 1))/2, peListY+22, msg, dim(t.Text, 0.6), 1)
	} else {
		if scroll < 0 {
			scroll = 0
		}
		for i := 0; i < PeRows; i++ {
			idx := scroll + i
			if idx >= len(d.Rows) {
				break
			}
			drawPoolRow(c, t, peListY+i*peRowH, peRowH, d.Rows[idx], idx == d.Sel)
		}
		drawScrollbarAt(c, t, len(d.Rows), scroll, peListY, PeRows*peRowH, PeRows)
	}

	y := ScreenH - 13
	fillRect(c, 0, y-3, ScreenW, 1, dim(t.Accent, 0.4))
	text(c, 8, y, "A add   R on/off   B blk   h keys", dim(t.Text, 0.5), 1)
	text(c, ScreenW-8-textWidth("Esc", 1), y, "Esc", dim(t.Text, 0.5), 1)
	return c
}
