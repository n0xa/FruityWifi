package ui

import (
	"image"
	"image/color"
	"image/draw"

	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"
	"golang.org/x/image/vector"
)

const (
	ScreenW = 320
	ScreenH = 170
	barH    = 30
	cellW   = 60
	cellH   = 52
)

// Bar is the live status shown in the top bar.
type Bar struct {
	Clock    string // "HH:MM"
	Batt     int    // 0..100
	BattOK   bool   // a battery was found
	Charging bool
	// status icons (radar / satellite dish / car)
	Scanning   bool // radar lit when Kismet recon is live
	Wardriving bool // car lit when wardriving (scanning + GPS fix)
	GpsdUp     bool
	GpsDevice  bool
	GpsSilent  bool // receiver present but sending no data
	GpsMode    int  // 0/1 none, 2 = 2D, 3 = 3D
}

// Home renders the hex-menu home screen for the given theme with tile `sel`
// (0..4) selected. Returns a fresh 320x170 RGBA frame.
func Home(t Theme, sel int, bar Bar) *image.RGBA {
	if sel < 0 || sel >= len(Labels) {
		sel = 0
	}
	c := image.NewRGBA(image.Rect(0, 0, ScreenW, ScreenH))
	drawBackground(c, t)
	drawTopBar(c, t, bar)
	drawTitle(c, t, sel)
	drawHexes(c, t, sel)
	return c
}

func drawBackground(c *image.RGBA, t Theme) {
	draw.Draw(c, c.Bounds(), image.NewUniform(t.BG), image.Point{}, draw.Src)
	// faint 16px grid
	for x := 0; x < ScreenW; x += 16 {
		fillRect(c, x, barH, 1, ScreenH-barH, t.Grid)
	}
	for y := barH; y < ScreenH; y += 16 {
		fillRect(c, 0, y, ScreenW, 1, t.Grid)
	}
	// brighter horizon band near the bottom
	band := blend(t.BG, t.Accent, 0.22)
	fillRect(c, 0, ScreenH-3, ScreenW, 3, band)
}

func drawTopBar(c *image.RGBA, t Theme, bar Bar) {
	fillRect(c, 0, 0, ScreenW, barH, t.Bar)
	fillRect(c, 0, barH-1, ScreenW, 1, dim(t.Accent, 0.6))
	clock := bar.Clock
	if clock == "" {
		clock = "--:--"
	}
	text(c, 6, 9, clock, t.Text, 1)
	// status icons: radar (scanning), satellite dish (GPS fix), car (wardriving)
	off := dim(t.Text, 0.3)
	cyan := t.Palette[3]
	radarCol := off
	if bar.Scanning {
		radarCol = cyan
	}
	drawRadar(c, 64, 14, 7, 0, radarCol)
	drawStatSat(c, 86, 13, 7, gpsColor(t, bar, off))
	carCol := off
	if bar.Wardriving {
		carCol = cyan
	}
	drawStatCar(c, 108, 14, 7, carCol)
	// battery + percent (right): proportional fill, low = warning colour
	bx := ScreenW - 52
	strokeRect(c, bx, 9, 20, 12, t.Text)
	fillRect(c, bx+20, 12, 2, 6, t.Text)
	if bar.BattOK {
		fillCol := t.Accent
		if bar.Charging {
			fillCol = t.Palette[3] // cyan while charging
		} else if bar.Batt <= 20 {
			fillCol = rgb(0xff3b30) // red when low
		}
		w := (16 * clampi(bar.Batt, 0, 100)) / 100
		if w > 0 {
			fillRect(c, bx+2, 11, w, 8, fillCol)
		}
		text(c, bx+26, 9, itoa(bar.Batt)+"%", t.Text, 1)
	} else {
		text(c, bx+26, 9, "--%", dim(t.Text, 0.5), 1)
	}
}

// gpsColor: cyan 3D, yellow 2D, red device-present-but-acquiring; grey if gpsd
// is down, no receiver, or the receiver is present but silent (no data).
func gpsColor(t Theme, bar Bar, off color.RGBA) color.RGBA {
	if !bar.GpsdUp || !bar.GpsDevice || bar.GpsSilent {
		return off
	}
	switch {
	case bar.GpsMode >= 3:
		return t.Palette[3] // cyan
	case bar.GpsMode == 2:
		return rgb(0xffd23f) // yellow
	default:
		return rgb(0xff3b30) // red
	}
}

func clampi(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func itoa(v int) string {
	if v == 0 {
		return "0"
	}
	neg := v < 0
	if neg {
		v = -v
	}
	var b [12]byte
	i := len(b)
	for v > 0 {
		i--
		b[i] = byte('0' + v%10)
		v /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}

func drawTitle(c *image.RGBA, t Theme, sel int) {
	col := homeTileColor(t, sel)
	label := Labels[sel]
	tw := textWidth(label, 2)
	text(c, (ScreenW-tw)/2, 36, label, col, 2)
}

// hexPos is the 7-tile honeycomb, indexed by tile (= nav order 1..7):
//
//	  2   5
//	1   4   7
//	  3   6
//
// mid tiles (0,3,6) on the centre line; paired tiles (1,2 / 4,5) above & below.
var hexPos = [7][2]int{
	{34, 85},   // 0 ALERTS   -- mid left
	{82, 59},   // 1 SCRIPTS  -- top
	{82, 111},  // 2 SCAN     -- bottom
	{130, 85},  // 3 FAKEAP   -- mid centre
	{178, 59},  // 4 STRESS   -- top
	{178, 111}, // 5 WIDS     -- bottom
	{226, 85},  // 6 SETTINGS -- mid right
}

// homeTileColor gives each of the 7 tiles a distinct accent, reusing the 5-entry
// theme palette and deriving two extra hues (STRESS red; WIDS a teal/pink blend).
func homeTileColor(t Theme, i int) color.RGBA {
	switch i {
	case 4:
		return rgb(0xff3b30) // STRESS -- offensive red
	case 5:
		return blend(t.Palette[3], t.Palette[0], 0.5) // WIDS
	case 6:
		return t.Palette[4] // SETTINGS
	default:
		return t.Palette[i] // 0-3 ALERTS/SCRIPTS/SCAN/FAKEAP
	}
}

func drawHexes(c *image.RGBA, t Theme, sel int) {
	ink := color.RGBA{0x12, 0x08, 0x1a, 0xff}
	// Two passes so the highlighted tile sits on top of its overlapping neighbours.
	for pass := 0; pass < 2; pass++ {
		for i := 0; i < len(Labels) && i < len(hexPos); i++ {
			if (i == sel) != (pass == 1) {
				continue
			}
			ox, oy := hexPos[i][0], hexPos[i][1]
			col := homeTileColor(t, i)
			if i == sel {
				drawHex(c, ox, oy, 0, color.RGBA{0xff, 0xff, 0xff, 0xff}) // white ring
				drawHex(c, ox, oy, 3, col)
			} else {
				drawHex(c, ox, oy, 3, dim(col, 0.6))
			}
			drawIcon(c, i, ox+cellW/2, oy+cellH/2, 13, ink)
		}
	}
}

// drawHex rasterises the clip-path hexagon (25/75% top, apexes at mid-height)
// into the cellW x cellH box at (ox,oy), inset by `inset` px, filled with col.
func drawHex(dst draw.Image, ox, oy int, inset float32, col color.Color) {
	r := vector.NewRasterizer(cellW, cellH)
	W, H := float32(cellW), float32(cellH)
	x0, x1 := inset, W-inset
	y0, y1 := inset, H-inset
	xq1 := x0 + 0.25*(x1-x0)
	xq3 := x0 + 0.75*(x1-x0)
	ym := (y0 + y1) / 2
	r.MoveTo(xq1, y0)
	r.LineTo(xq3, y0)
	r.LineTo(x1, ym)
	r.LineTo(xq3, y1)
	r.LineTo(xq1, y1)
	r.LineTo(x0, ym)
	r.ClosePath()
	r.Draw(dst, image.Rect(ox, oy, ox+cellW, oy+cellH), image.NewUniform(col), image.Point{})
}

// ---- small drawing helpers ------------------------------------------------

func fillRect(c *image.RGBA, x, y, w, h int, col color.Color) {
	draw.Draw(c, image.Rect(x, y, x+w, y+h), image.NewUniform(col), image.Point{}, draw.Over)
}

func strokeRect(c *image.RGBA, x, y, w, h int, col color.Color) {
	fillRect(c, x, y, w, 1, col)
	fillRect(c, x, y+h-1, w, 1, col)
	fillRect(c, x, y, 1, h, col)
	fillRect(c, x+w-1, y, 1, h, col)
}

// drawSelBand draws the one canonical selection highlight shared by every
// list/row editor (Settings, ListEdit, the SSID pool): a tinted fill with a
// bright accent border. Rows draw their text at y+1, so the band is centered on
// it. Keeping this in one place keeps the highlight style consistent.
func drawSelBand(c *image.RGBA, t Theme, x, y, w, h int) {
	fillRect(c, x, y, w, h, blend(t.BG, t.Accent, 0.26))
	strokeRect(c, x, y, w, h, t.Accent)
}

func blend(a, b color.RGBA, f float64) color.RGBA {
	g := 1 - f
	return color.RGBA{
		byte(float64(a.R)*g + float64(b.R)*f),
		byte(float64(a.G)*g + float64(b.G)*f),
		byte(float64(a.B)*g + float64(b.B)*f),
		0xff,
	}
}

// text draws s with the built-in 7x13 mono face, nearest-scaled by `scale`.
// (x,y) is the top-left. Real TTF faces (Chakra Petch, etc.) come next.
func text(dst draw.Image, x, y int, s string, col color.Color, scale int) {
	if scale < 1 {
		scale = 1
	}
	face := basicfont.Face7x13
	asc := face.Metrics().Ascent.Ceil()
	w := font.MeasureString(face, s).Round()
	if w < 1 {
		w = 1
	}
	h := 13
	tmp := image.NewRGBA(image.Rect(0, 0, w, h))
	d := &font.Drawer{Dst: tmp, Src: image.NewUniform(col), Face: face, Dot: fixed.P(0, asc)}
	d.DrawString(s)
	if scale == 1 {
		draw.Draw(dst, image.Rect(x, y, x+w, y+h), tmp, image.Point{}, draw.Over)
		return
	}
	rgba, _ := dst.(*image.RGBA)
	for yy := 0; yy < h*scale; yy++ {
		for xx := 0; xx < w*scale; xx++ {
			px := tmp.RGBAAt(xx/scale, yy/scale)
			if px.A == 0 {
				continue
			}
			if rgba != nil {
				rgba.SetRGBA(x+xx, y+yy, px)
			} else {
				dst.Set(x+xx, y+yy, px)
			}
		}
	}
}

func textWidth(s string, scale int) int {
	if scale < 1 {
		scale = 1
	}
	return font.MeasureString(basicfont.Face7x13, s).Round() * scale
}
