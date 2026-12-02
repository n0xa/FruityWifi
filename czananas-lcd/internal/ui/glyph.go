package ui

import (
	"image"
	"image/color"
	"math"

	"golang.org/x/image/vector"
)

// Tile icons, drawn as Lucide-style marks. Each icon emits all of its subpaths
// into a single rasterizer so the union is filled once (clean anti-aliasing, no
// double-compositing where strokes overlap), then painted in one colour.

// drawIcon paints tile icon `idx` centred at (cx,cy) with half-extent r.
func drawIcon(dst *image.RGBA, idx, cx, cy, r int, col color.Color) {
	b := dst.Bounds()
	ra := vector.NewRasterizer(b.Dx(), b.Dy())
	fx, fy, fr := float32(cx), float32(cy), float32(r)
	switch idx {
	case 0:
		iconBell(ra, fx, fy, fr)
	case 1:
		iconTerminal(ra, fx, fy, fr)
	case 2:
		iconRadar(ra, fx, fy, fr)
	case 3:
		iconWifi(ra, fx, fy, fr)
	case 4:
		iconBolt(ra, fx, fy, fr) // STRESS
	case 5:
		iconShield(ra, fx, fy, fr) // WIDS
	case 6:
		iconSliders(ra, fx, fy, fr) // SETTINGS
	}
	ra.Draw(dst, b, image.NewUniform(col), image.Point{})
}

// --- icons -----------------------------------------------------------------

func iconBell(ra *vector.Rasterizer, cx, cy, r float32) {
	// rounded dome flaring to a flat rim -> bell silhouette
	ra.MoveTo(cx-0.8*r, cy+0.45*r) // bottom-left rim
	ra.LineTo(cx-0.5*r, cy+0.12*r)
	ra.LineTo(cx-0.42*r, cy-0.25*r)
	ra.LineTo(cx-0.28*r, cy-0.52*r)
	ra.LineTo(cx, cy-0.64*r)
	ra.LineTo(cx+0.28*r, cy-0.52*r)
	ra.LineTo(cx+0.42*r, cy-0.25*r)
	ra.LineTo(cx+0.5*r, cy+0.12*r)
	ra.LineTo(cx+0.8*r, cy+0.45*r) // bottom-right rim (ClosePath flattens the base)
	ra.ClosePath()
	addDisc(ra, cx, cy-0.72*r, 0.15*r) // top button
	addDisc(ra, cx, cy+0.68*r, 0.14*r) // clapper
}

// iconBolt: a lightning bolt (STRESS -- RF stress / jamming / DoS).
func iconBolt(ra *vector.Rasterizer, cx, cy, r float32) {
	ra.MoveTo(cx+0.18*r, cy-0.8*r)
	ra.LineTo(cx-0.45*r, cy+0.12*r)
	ra.LineTo(cx-0.05*r, cy+0.12*r)
	ra.LineTo(cx-0.18*r, cy+0.8*r)
	ra.LineTo(cx+0.45*r, cy-0.12*r)
	ra.LineTo(cx+0.05*r, cy-0.12*r)
	ra.ClosePath()
}

// iconShield: a shield silhouette (WIDS -- intrusion detection / defense).
func iconShield(ra *vector.Rasterizer, cx, cy, r float32) {
	ra.MoveTo(cx, cy-0.8*r)
	ra.LineTo(cx+0.62*r, cy-0.48*r)
	ra.LineTo(cx+0.56*r, cy+0.22*r)
	ra.LineTo(cx, cy+0.82*r)
	ra.LineTo(cx-0.56*r, cy+0.22*r)
	ra.LineTo(cx-0.62*r, cy-0.48*r)
	ra.ClosePath()
}

func iconTerminal(ra *vector.Rasterizer, cx, cy, r float32) {
	w := 0.22 * r
	// chevron ">"
	addSeg(ra, cx-0.6*r, cy-0.5*r, cx-0.1*r, cy, w)
	addSeg(ra, cx-0.1*r, cy, cx-0.6*r, cy+0.5*r, w)
	// cursor underscore "_"
	addSeg(ra, cx+0.1*r, cy+0.5*r, cx+0.62*r, cy+0.5*r, w)
}

func iconRadar(ra *vector.Rasterizer, cx, cy, r float32) {
	w := 0.16 * r
	full := float32(2 * math.Pi)
	// radar scope: outer ring + faint inner ring
	addArc(ra, cx, cy, 0.92*r, 0, full, w)
	addArc(ra, cx, cy, 0.48*r, 0, full, w*0.85)
	// sweep line from the hub + a blip sitting on it
	ang := float32(-0.95)
	addSeg(ra, cx, cy, cx+0.92*r*cos(ang), cy+0.92*r*sin(ang), w)
	addDisc(ra, cx, cy, 0.13*r)                                 // hub
	addDisc(ra, cx+0.66*r*cos(ang), cy+0.66*r*sin(ang), 0.15*r) // blip
}

func iconWifi(ra *vector.Rasterizer, cx, cy, r float32) {
	w := 0.2 * r
	yc := cy + 0.5*r
	addArc(ra, cx, yc, 0.35*r, -2.36, -0.78, w)
	addArc(ra, cx, yc, 0.7*r, -2.36, -0.78, w)
	addArc(ra, cx, yc, 1.05*r, -2.36, -0.78, w)
	addDisc(ra, cx, yc, 0.16*r)
}

func iconSliders(ra *vector.Rasterizer, cx, cy, r float32) {
	w := 0.17 * r
	rows := []struct {
		y, knob float32
	}{
		{cy - 0.55*r, cx - 0.28*r},
		{cy, cx + 0.33*r},
		{cy + 0.55*r, cx - 0.12*r},
	}
	for _, rw := range rows {
		addSeg(ra, cx-0.8*r, rw.y, cx+0.8*r, rw.y, w)
		addDisc(ra, rw.knob, rw.y, 0.16*r)
	}
}

// --- stroke primitives (each adds one or more filled subpaths) -------------

func addDisc(ra *vector.Rasterizer, cx, cy, r float32) {
	const n = 20
	ra.MoveTo(cx+r, cy)
	for i := 1; i <= n; i++ {
		a := 2 * math.Pi * float64(i) / n
		ra.LineTo(cx+r*float32(math.Cos(a)), cy+r*float32(math.Sin(a)))
	}
	ra.ClosePath()
}

func addQuad(ra *vector.Rasterizer, ax, ay, bx, by, cx, cy, dx, dy float32) {
	ra.MoveTo(ax, ay)
	ra.LineTo(bx, by)
	ra.LineTo(cx, cy)
	ra.LineTo(dx, dy)
	ra.ClosePath()
}

// addSeg is a thick segment with round caps (also gives round joins when chained).
func addSeg(ra *vector.Rasterizer, x0, y0, x1, y1, w float32) {
	dx, dy := x1-x0, y1-y0
	l := float32(math.Hypot(float64(dx), float64(dy)))
	if l == 0 {
		addDisc(ra, x0, y0, w/2)
		return
	}
	nx, ny := -dy/l*(w/2), dx/l*(w/2)
	addQuad(ra, x0+nx, y0+ny, x1+nx, y1+ny, x1-nx, y1-ny, x0-nx, y0-ny)
	addDisc(ra, x0, y0, w/2)
	addDisc(ra, x1, y1, w/2)
}

func addArc(ra *vector.Rasterizer, cx, cy, r, a0, a1, w float32) {
	const steps = 22
	var px, py float32
	for i := 0; i <= steps; i++ {
		a := a0 + (a1-a0)*float32(i)/steps
		x := cx + r*cos(a)
		y := cy + r*sin(a)
		if i > 0 {
			addSeg(ra, px, py, x, y, w)
		}
		px, py = x, y
	}
}

func cos(a float32) float32 { return float32(math.Cos(float64(a))) }
func sin(a float32) float32 { return float32(math.Sin(float64(a))) }

// drawStatSat paints a small satellite dish (GPS status icon).
func drawStatSat(dst *image.RGBA, cx, cy, r int, col color.Color) {
	b := dst.Bounds()
	ra := vector.NewRasterizer(b.Dx(), b.Dy())
	fx, fy, fr := float32(cx), float32(cy), float32(r)
	w := fr * 0.24
	bcx, bcy := fx-0.15*fr, fy+0.45*fr
	// dish bowl (arc opening up-right)
	addArc(ra, bcx, bcy, fr*0.95, -2.5, 0.25, w)
	// feed arm + horn
	hx, hy := bcx+fr*0.85*cos(-0.85), bcy+fr*0.85*sin(-0.85)
	addSeg(ra, bcx, bcy, hx, hy, w*0.8)
	addDisc(ra, hx, hy, fr*0.2)
	// stand + base
	addSeg(ra, bcx, bcy, fx+0.1*fr, fy+fr, w*0.8)
	addSeg(ra, fx-0.35*fr, fy+fr, fx+0.55*fr, fy+fr, w*0.8)
	ra.Draw(dst, b, image.NewUniform(col), image.Point{})
}

// drawStatCar paints a small side-view car (wardriving status icon).
func drawStatCar(dst *image.RGBA, cx, cy, r int, col color.Color) {
	b := dst.Bounds()
	ra := vector.NewRasterizer(b.Dx(), b.Dy())
	fx, fy, fr := float32(cx), float32(cy), float32(r)
	ra.MoveTo(fx-fr, fy+0.05*fr)
	ra.LineTo(fx-fr, fy-0.12*fr)
	ra.LineTo(fx-0.5*fr, fy-0.12*fr)
	ra.LineTo(fx-0.22*fr, fy-0.55*fr)
	ra.LineTo(fx+0.38*fr, fy-0.55*fr)
	ra.LineTo(fx+0.6*fr, fy-0.12*fr)
	ra.LineTo(fx+fr, fy-0.12*fr)
	ra.LineTo(fx+fr, fy+0.05*fr)
	ra.ClosePath()
	addDisc(ra, fx-0.48*fr, fy+0.28*fr, 0.32*fr)
	addDisc(ra, fx+0.48*fr, fy+0.28*fr, 0.32*fr)
	ra.Draw(dst, b, image.NewUniform(col), image.Point{})
}

// drawRadar paints a small radar scope with the sweep line at `sweep` radians
// (used as a live indicator in the Scan header).
func drawRadar(dst *image.RGBA, cx, cy, r int, sweep float64, col color.Color) {
	b := dst.Bounds()
	ra := vector.NewRasterizer(b.Dx(), b.Dy())
	fx, fy, fr := float32(cx), float32(cy), float32(r)
	w := 0.14 * fr
	full := float32(2 * math.Pi)
	ang := float32(sweep)
	addArc(ra, fx, fy, 0.95*fr, 0, full, w)
	addSeg(ra, fx, fy, fx+0.95*fr*cos(ang), fy+0.95*fr*sin(ang), w)
	addDisc(ra, fx, fy, 0.16*fr)
	addDisc(ra, fx+0.6*fr*cos(ang), fy+0.6*fr*sin(ang), 0.16*fr)
	ra.Draw(dst, b, image.NewUniform(col), image.Point{})
}
