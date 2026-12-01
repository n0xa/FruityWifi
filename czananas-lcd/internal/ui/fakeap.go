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
	Behavior     string // portal | gateway (L3 disposition)
	Rotate       bool   // SSID-pool rotation (visibility vs connectability)
	Pool         []FakePoolRow
	Sel          int // selected pool row (for remove/blacklist)
}

const (
	faTitleY = barH + 4
	faSetY   = barH + 32
	faHdrY   = barH + 48
	faListY  = barH + 62
	faRowH   = 15
	FaRows   = 3 // visible pool rows (exported for the caller's scroll math)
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

	// Settings line: "SSID"  chN  LOUD/quiet  behavior  rot:on/off.
	ssid := d.SSID
	if ssid == "" {
		ssid = "(unset)"
	}
	loud, lcol := "quiet", dim(t.Text, 0.5)
	if d.Loud {
		loud, lcol = "LOUD", rgb(0xffd23f)
	}
	beh, bcol2 := d.Behavior, dim(t.Palette[3], 0.9)
	if beh == "" {
		beh = "portal"
	}
	if beh == "gateway" {
		bcol2 = rgb(0xff9f45) // gateway = routes victim traffic out: warmer colour
	}
	rot, rcol := "rot:off", dim(t.Text, 0.45)
	if d.Rotate {
		rot, rcol = "rot:on", rgb(0xffd23f)
	}
	x := 8
	s := "\"" + truncate(ssid, 12) + "\""
	text(c, x, faSetY, s, t.Text, 1)
	x += textWidth(s, 1) + 8
	s = "ch" + itoa(d.Channel)
	text(c, x, faSetY, s, dim(t.Text, 0.7), 1)
	x += textWidth(s, 1) + 10
	text(c, x, faSetY, loud, lcol, 1)
	x += textWidth(loud, 1) + 10
	text(c, x, faSetY, beh, bcol2, 1)
	x += textWidth(beh, 1) + 10
	text(c, x, faSetY, rot, rcol, 1)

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
	// Two lines: power/pool keys, then add/behavior/rotation keys.
	y1, y2 := ScreenH-24, ScreenH-12
	fillRect(c, 0, y1-3, ScreenW, 1, dim(t.Accent, 0.4))
	line1 := "S start  L loud  R off  B blk"
	if running {
		line1 = "S stop  L loud  R off  B blk"
	}
	text(c, 8, y1, line1, dim(t.Text, 0.5), 1)
	text(c, 8, y2, "A add  G mode  T rot", dim(t.Text, 0.5), 1)
	text(c, ScreenW-8-textWidth("Esc", 1), y2, "Esc", dim(t.Text, 0.5), 1)
}
