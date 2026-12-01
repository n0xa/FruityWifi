package ui

import "image"

// FakePoolRow is one SSID-pool entry for the FakeAP screen.
type FakePoolRow struct {
	SSID  string
	State string // active | removed
}

// FakeAPData is everything the FakeAP screen renders (mapped from czananasd).
type FakeAPData struct {
	Running      bool
	SSID         string
	Channel      int
	Loud         bool
	Presentation string
	Pool         []FakePoolRow
	Sel          int // selected pool row (for remove/blacklist)
}

const (
	faTitleY = barH + 4
	faSetY   = barH + 32
	faHdrY   = barH + 48
	faListY  = barH + 62
	faRowH   = 15
	FaRows   = 4 // visible pool rows (exported for the caller's scroll math)
)

// FakeAP renders the rogue-AP control screen (DESIGN §5.6): a settings line, then
// the SSID pool with the selected row highlighted for R (remove) / B (blacklist).
func FakeAP(t Theme, bar Bar, d FakeAPData, scroll int) *image.RGBA {
	c := image.NewRGBA(image.Rect(0, 0, ScreenW, ScreenH))
	drawBackground(c, t)
	drawTopBar(c, t, bar)

	// Title + running badge.
	text(c, 8, faTitleY, "FAKEAP", t.Palette[3], 2)
	badge, bcol := "STOPPED", dim(t.Text, 0.5)
	if d.Running {
		badge, bcol = "ON AIR", rgb(0x3cffb4)
	}
	bw := textWidth(badge, 1) + 10
	bx := ScreenW - 8 - bw
	strokeRect(c, bx, faTitleY+2, bw, 14, bcol)
	text(c, bx+5, faTitleY+4, badge, bcol, 1)

	// Settings line: "SSID"  chN  LOUD/quiet  presentation (running x cursor).
	ssid := d.SSID
	if ssid == "" {
		ssid = "(unset)"
	}
	loud, lcol := "quiet", dim(t.Text, 0.5)
	if d.Loud {
		loud, lcol = "LOUD", rgb(0xffd23f)
	}
	x := 8
	s := "\"" + truncate(ssid, 14) + "\""
	text(c, x, faSetY, s, t.Text, 1)
	x += textWidth(s, 1) + 8
	s = "ch" + itoa(d.Channel)
	text(c, x, faSetY, s, dim(t.Text, 0.7), 1)
	x += textWidth(s, 1) + 12
	text(c, x, faSetY, loud, lcol, 1)
	x += textWidth(loud, 1) + 12
	text(c, x, faSetY, d.Presentation, dim(t.Palette[3], 0.9), 1)

	// Pool header + divider.
	hdr := "SSID POOL"
	text(c, 8, faHdrY, hdr, dim(t.Text, 0.7), 1)
	cnt := "(" + itoa(len(d.Pool)) + ")"
	text(c, 8+textWidth(hdr+" ", 1), faHdrY, cnt, dim(t.Text, 0.45), 1)
	fillRect(c, 8, faHdrY+14, ScreenW-16, 1, dim(t.Accent, 0.5))

	if len(d.Pool) == 0 {
		text(c, (ScreenW-textWidth("POOL EMPTY", 1))/2, faListY+12, "POOL EMPTY", dim(t.Text, 0.6), 1)
	} else {
		if scroll < 0 {
			scroll = 0
		}
		for i := 0; i < FaRows; i++ {
			idx := scroll + i
			if idx >= len(d.Pool) {
				break
			}
			drawPoolRow(c, t, faListY+i*faRowH, d.Pool[idx], idx == d.Sel)
		}
		drawScrollbarAt(c, t, len(d.Pool), scroll, faListY, FaRows*faRowH, FaRows)
	}

	faFooter(c, t, d.Running)
	return c
}

func drawPoolRow(c *image.RGBA, t Theme, y int, r FakePoolRow, seld bool) {
	if seld {
		fillRect(c, 6, y-1, ScreenW-12, faRowH-1, blend(t.BG, t.Accent, 0.25))
	}
	active := r.State != "removed"
	dot, tc, tag := rgb(0x3cffb4), t.Text, ""
	if !active {
		dot, tc, tag = dim(t.Text, 0.4), dim(t.Text, 0.5), "off"
	}
	fillRect(c, 10, y+3, 5, 5, dot)
	text(c, 22, y, truncate(r.SSID, 32), tc, 1)
	if tag != "" {
		text(c, ScreenW-16-textWidth(tag, 1), y, tag, dim(t.Text, 0.5), 1)
	}
}

func faFooter(c *image.RGBA, t Theme, running bool) {
	y := ScreenH - 13
	fillRect(c, 0, y-3, ScreenW, 1, dim(t.Accent, 0.4))
	left := "S start  L loud  R off  B blk"
	if running {
		left = "S stop  L loud  R off  B blk"
	}
	text(c, 8, y, left, dim(t.Text, 0.5), 1)
	text(c, ScreenW-8-textWidth("Esc", 1), y, "Esc", dim(t.Text, 0.5), 1)
}
