package ui

import (
	"image"
	"image/color"
)

// AlertRow is one rendered alert line (data mapped by the caller from the feed).
type AlertRow struct {
	Time string // "15:04:05"
	Sev  int
	Msg  string
	Kind string // notify | alert | error
}

const (
	alHdrY  = barH + 6
	alListY = barH + 26
	alRowH  = 19
	alRows  = 5 // visible rows above the footer
)

// Alerts renders the alert list. rows are newest-first; scroll is the index of
// the top visible row.
func Alerts(t Theme, bar Bar, rows []AlertRow, scroll int) *image.RGBA {
	c := image.NewRGBA(image.Rect(0, 0, ScreenW, ScreenH))
	drawBackground(c, t)
	drawTopBar(c, t, bar)

	// header: title + count
	text(c, 8, alHdrY, "ALERTS", t.Palette[0], 1)
	cnt := "(" + itoa(len(rows)) + ")"
	text(c, 8+textWidth("ALERTS ", 1), alHdrY, cnt, dim(t.Text, 0.6), 1)
	fillRect(c, 8, alHdrY+15, ScreenW-16, 1, dim(t.Accent, 0.5))

	if len(rows) == 0 {
		msg := "NO ALERTS"
		text(c, (ScreenW-textWidth(msg, 2))/2, 78, msg, dim(t.Text, 0.7), 2)
		sub := "monitoring event feed"
		text(c, (ScreenW-textWidth(sub, 1))/2, 102, sub, dim(t.Text, 0.4), 1)
		footer(c, t)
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
		drawAlertRow(c, t, alListY+i*alRowH, rows[idx])
	}
	drawScrollbar(c, t, len(rows), scroll)
	footer(c, t)
	return c
}

func drawAlertRow(c *image.RGBA, t Theme, y int, r AlertRow) {
	// severity dot
	sc := sevColor(t, r.Sev, r.Kind)
	fillRect(c, 8, y+3, 6, 6, sc)
	// time
	text(c, 20, y, r.Time, dim(t.Text, 0.55), 1)
	// message, truncated to the remaining width
	msgX := 20 + textWidth("00:00:00 ", 1)
	avail := ScreenW - 10 - msgX
	text(c, msgX, y, truncate(r.Msg, avail/7), t.Text, 1)
}

func drawScrollbar(c *image.RGBA, t Theme, n, scroll int) {
	drawScrollbarAt(c, t, n, scroll, alListY, alRows*alRowH, alRows)
}

func drawScrollbarAt(c *image.RGBA, t Theme, n, scroll, top, h, visible int) {
	if n <= visible {
		return
	}
	x := ScreenW - 4
	fillRect(c, x, top, 2, h, dim(t.Text, 0.25))
	th := h * visible / n
	if th < 8 {
		th = 8
	}
	ty := top + (h-th)*scroll/maxi(1, n-visible)
	fillRect(c, x, ty, 2, th, t.Accent)
}

func footer(c *image.RGBA, t Theme) {
	y := ScreenH - 13
	fillRect(c, 0, y-3, ScreenW, 1, dim(t.Accent, 0.4))
	text(c, 8, y, "F/X scroll", dim(t.Text, 0.5), 1)
	hint := "Esc back"
	text(c, ScreenW-8-textWidth(hint, 1), y, hint, dim(t.Text, 0.5), 1)
}

// DrawToast overlays a transient banner near the bottom of an existing frame.
func DrawToast(dst *image.RGBA, t Theme, msg string) {
	h := 22
	y := ScreenH - h - 6
	bg := blend(t.BG, t.Palette[0], 0.85)
	fillRect(dst, 6, y, ScreenW-12, h, bg)
	strokeRect(dst, 6, y, ScreenW-12, h, t.Palette[0])
	label := "ALERT "
	text(dst, 12, y+5, label, color.RGBA{0, 0, 0, 0xff}, 1)
	mx := 12 + textWidth(label, 1)
	text(dst, mx, y+5, truncate(msg, (ScreenW-18-mx)/7), color.RGBA{0, 0, 0, 0xff}, 1)
}

// DrawToastInfo overlays a neutral (cyan) transient banner -- control feedback.
func DrawToastInfo(dst *image.RGBA, t Theme, msg string) {
	h := 22
	y := ScreenH - h - 6
	bg := blend(t.BG, t.Palette[3], 0.85)
	fillRect(dst, 6, y, ScreenW-12, h, bg)
	strokeRect(dst, 6, y, ScreenW-12, h, t.Palette[3])
	text(dst, 12, y+5, truncate(msg, (ScreenW-24)/7), color.RGBA{0, 0, 0, 0xff}, 1)
}

func sevColor(t Theme, sev int, kind string) color.RGBA {
	switch {
	case sev >= 15 || kind == "error":
		return rgb(0xff3b30) // red
	case sev >= 5:
		return rgb(0xff9f1c) // orange
	default:
		return t.Palette[3] // cyan / info
	}
}

func truncate(s string, max int) string {
	if max < 1 {
		return ""
	}
	if len(s) <= max {
		return s
	}
	if max <= 2 {
		return s[:max]
	}
	return s[:max-2] + ".."
}

func maxi(a, b int) int {
	if a > b {
		return a
	}
	return b
}
