package ui

import (
	"image"
	"image/color"

	"golang.org/x/image/vector"
)

// Icon renders a square launcher icon: a themed hex badge with a stylised
// pineapple (ananas -> CZAnanas). Transparent outside the badge so it sits on
// the launcher's own background. Rendered by the same engine as the UI so the
// brand mark and the running app always match.
func Icon(t Theme, size int) *image.RGBA {
	ic := image.NewRGBA(image.Rect(0, 0, size, size))
	s := float32(size)
	cx, cy := s/2, s/2
	hw, hh := s*0.47, s*0.44
	ring := s * 0.035
	// badge: accent ring, then the Alerts-pink fill with a darker inner shade.
	fillHex(ic, cx, cy, hw, hh, t.Palette[3])           // cyan edge
	fillHex(ic, cx, cy, hw-ring, hh-ring, t.Palette[0]) // pink body
	fillHex(ic, cx, cy, hw-ring*2.2, hh-ring*2.2, dim(t.Palette[0], 0.72))
	drawPineapple(ic, t, cx, cy+s*0.03, s)
	return ic
}

// fillHex rasterises a pointy-left/right hexagon centred at (cx,cy).
func fillHex(dst *image.RGBA, cx, cy, hw, hh float32, col color.Color) {
	b := dst.Bounds()
	r := vector.NewRasterizer(b.Dx(), b.Dy())
	x0, x1 := cx-hw, cx+hw
	y0, y1 := cy-hh, cy+hh
	xq1 := x0 + 0.25*(x1-x0)
	xq3 := x0 + 0.75*(x1-x0)
	r.MoveTo(xq1, y0)
	r.LineTo(xq3, y0)
	r.LineTo(x1, cy)
	r.LineTo(xq3, y1)
	r.LineTo(xq1, y1)
	r.LineTo(x0, cy)
	r.ClosePath()
	r.Draw(dst, b, image.NewUniform(col), image.Point{})
}

// drawPineapple draws a small pineapple centred at (cx,cy); h is the icon size.
func drawPineapple(dst *image.RGBA, t Theme, cx, cy, h float32) {
	gold := t.Palette[2]
	hatch := dim(gold, 0.55)
	leaf := t.Palette[3]

	bodyW := h * 0.20
	bodyH := h * 0.24
	bcy := cy + h*0.07 // body sits below the leaves

	// body: filled ellipse
	fillEllipse(dst, cx, bcy, bodyW, bodyH, gold)
	// diamond cross-hatch, clipped to the body ellipse
	step := h * 0.055
	for d := -bodyW - bodyH; d <= bodyW+bodyH; d += step {
		hatchLine(dst, cx, bcy, bodyW, bodyH, d, +1, hatch)
		hatchLine(dst, cx, bcy, bodyW, bodyH, d, -1, hatch)
	}
	// crown: three leaves (triangles) above the body
	lb := bcy - bodyH*0.85 // leaf base line
	lh := h * 0.18
	fillTri(dst, cx, lb-lh, cx-bodyW*0.75, lb, cx-bodyW*0.1, lb, leaf)
	fillTri(dst, cx, lb-lh*1.25, cx-bodyW*0.35, lb, cx+bodyW*0.35, lb, dim(leaf, 1.0))
	fillTri(dst, cx, lb-lh, cx+bodyW*0.1, lb, cx+bodyW*0.75, lb, dim(leaf, 0.82))
}

func fillEllipse(dst *image.RGBA, cx, cy, a, b float32, col color.RGBA) {
	x0, x1 := int(cx-a), int(cx+a)
	y0, y1 := int(cy-b), int(cy+b)
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			dx := (float32(x) + 0.5 - cx) / a
			dy := (float32(y) + 0.5 - cy) / b
			if dx*dx+dy*dy <= 1 {
				dst.SetRGBA(x, y, col)
			}
		}
	}
}

// hatchLine draws a diagonal (slope = sign) 1px line, keeping only the part
// inside the body ellipse.
func hatchLine(dst *image.RGBA, cx, cy, a, b, offset, sign float32, col color.RGBA) {
	x0 := int(cx - a)
	x1 := int(cx + a)
	for x := x0; x <= x1; x++ {
		fx := float32(x) + 0.5
		fy := cy + sign*(fx-cx) + offset
		y := int(fy)
		dx := (fx - cx) / a
		dy := (fy - cy) / b
		if dx*dx+dy*dy <= 1 {
			dst.SetRGBA(x, y, col)
		}
	}
}

func fillTri(dst *image.RGBA, ax, ay, bx, by, cx, cy float32, col color.RGBA) {
	b := dst.Bounds()
	r := vector.NewRasterizer(b.Dx(), b.Dy())
	r.MoveTo(ax, ay)
	r.LineTo(bx, by)
	r.LineTo(cx, cy)
	r.ClosePath()
	r.Draw(dst, b, image.NewUniform(col), image.Point{})
}
