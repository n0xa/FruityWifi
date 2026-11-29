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
	cellW   = 70
	cellH   = 61
)

// Home renders the hex-menu home screen for the given theme with tile `sel`
// (0..4) selected. Returns a fresh 320x170 RGBA frame.
func Home(t Theme, sel int) *image.RGBA {
	if sel < 0 || sel > 4 {
		sel = 0
	}
	c := image.NewRGBA(image.Rect(0, 0, ScreenW, ScreenH))
	drawBackground(c, t)
	drawTopBar(c, t)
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

func drawTopBar(c *image.RGBA, t Theme) {
	fillRect(c, 0, 0, ScreenW, barH, t.Bar)
	fillRect(c, 0, barH-1, ScreenW, 1, dim(t.Accent, 0.6))
	text(c, 6, 9, "11:28", t.Text, 1)
	// three "running task" slots
	for i := 0; i < 3; i++ {
		x := 54 + i*22
		on := i < 2
		col := t.Accent
		if !on {
			col = dim(t.Text, 0.4)
		}
		strokeRect(c, x, 7, 18, 15, col)
	}
	// battery + percent (right)
	bx := ScreenW - 52
	strokeRect(c, bx, 9, 20, 12, t.Text)
	fillRect(c, bx+20, 12, 2, 6, t.Text)
	fillRect(c, bx+2, 11, 14, 8, t.Accent)
	text(c, bx+26, 9, "82%", t.Text, 1)
}

func drawTitle(c *image.RGBA, t Theme, sel int) {
	col := t.Palette[sel]
	label := Labels[sel]
	tw := textWidth(label, 2)
	text(c, (ScreenW-tw)/2, 36, label, col, 2)
}

func drawHexes(c *image.RGBA, t Theme, sel int) {
	for i := 0; i < 5; i++ {
		ox := 13 + i*56
		oy := 72
		if i%2 == 1 {
			oy = 104
		}
		col := t.Palette[i]
		if i == sel {
			// white ring, full-colour fill, mark
			drawHex(c, ox, oy, 0, color.RGBA{0xff, 0xff, 0xff, 0xff})
			drawHex(c, ox, oy, 3, col)
		} else {
			drawHex(c, ox, oy, 3, dim(col, 0.6))
		}
		// placeholder mark, centred, in black on the tile
		mw := textWidth(Marks[i], 2)
		text(c, ox+(cellW-mw)/2, oy+cellH/2-7, Marks[i], color.RGBA{0, 0, 0, 0xff}, 2)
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
