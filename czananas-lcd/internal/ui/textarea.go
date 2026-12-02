package ui

import (
	"image"
	"image/color"
	"strings"
)

// TextArea is a multi-line text editor widget: a slice of logical lines with a
// (col,row) caret, a vertical viewport, and a single horizontal scroll that
// keeps the caret visible. Real arrow keys move the caret; printable runes
// (including the d-pad letters f/z/x/c) insert. The owning screen drives focus
// (text vs the SAVE/CANCEL buttons) and commit.
type TextArea struct {
	Title string
	Lines []string // never empty (at least one "")
	Cx    int      // caret column (rune index in the current line)
	Cy    int      // caret line
	vtop  int      // first visible line
	hoff  int      // horizontal scroll (columns)
}

// Focus targets for the editor screen.
const (
	TAText = iota
	TASave
	TACancel
)

// text-box + button geometry.
const (
	taBoxX  = 6
	taBoxY  = barH + 16
	taBoxW  = ScreenW - 12
	taBoxH  = ScreenH - barH - 16 - 26 // leave a button strip at the bottom
	taCharW = 7
	taLineH = 11
)

// NewTextArea splits initial on newlines into editable lines.
func NewTextArea(title, initial string) *TextArea {
	lines := strings.Split(initial, "\n")
	if len(lines) == 0 {
		lines = []string{""}
	}
	a := &TextArea{Title: title, Lines: lines}
	a.Cy = len(lines) - 1
	a.Cx = len([]rune(lines[a.Cy]))
	return a
}

// Text joins the lines back with newlines.
func (a *TextArea) Text() string { return strings.Join(a.Lines, "\n") }

func (a *TextArea) curRunes() []rune { return []rune(a.Lines[a.Cy]) }

func (a *TextArea) setLine(r []rune) { a.Lines[a.Cy] = string(r) }

// Insert writes a printable rune at the caret.
func (a *TextArea) Insert(r rune) {
	line := a.curRunes()
	if a.Cx > len(line) {
		a.Cx = len(line)
	}
	line = append(line[:a.Cx], append([]rune{r}, line[a.Cx:]...)...)
	a.setLine(line)
	a.Cx++
}

// Newline splits the current line at the caret.
func (a *TextArea) Newline() {
	line := a.curRunes()
	head, tail := string(line[:a.Cx]), string(line[a.Cx:])
	a.Lines[a.Cy] = head
	rest := append([]string{tail}, a.Lines[a.Cy+1:]...)
	a.Lines = append(a.Lines[:a.Cy+1], rest...)
	a.Cy++
	a.Cx = 0
}

// Backspace deletes the char before the caret, joining lines at column 0.
func (a *TextArea) Backspace() {
	if a.Cx > 0 {
		line := a.curRunes()
		line = append(line[:a.Cx-1], line[a.Cx:]...)
		a.setLine(line)
		a.Cx--
		return
	}
	if a.Cy > 0 {
		prev := []rune(a.Lines[a.Cy-1])
		cur := a.curRunes()
		a.Cx = len(prev)
		a.Lines[a.Cy-1] = string(append(prev, cur...))
		a.Lines = append(a.Lines[:a.Cy], a.Lines[a.Cy+1:]...)
		a.Cy--
	}
}

// caret movement (real arrows only).
func (a *TextArea) Left() {
	if a.Cx > 0 {
		a.Cx--
	} else if a.Cy > 0 {
		a.Cy--
		a.Cx = len(a.curRunes())
	}
}

func (a *TextArea) Right() {
	if a.Cx < len(a.curRunes()) {
		a.Cx++
	} else if a.Cy < len(a.Lines)-1 {
		a.Cy++
		a.Cx = 0
	}
}

func (a *TextArea) Up() {
	if a.Cy > 0 {
		a.Cy--
		if n := len(a.curRunes()); a.Cx > n {
			a.Cx = n
		}
	}
}

func (a *TextArea) Down() {
	if a.Cy < len(a.Lines)-1 {
		a.Cy++
		if n := len(a.curRunes()); a.Cx > n {
			a.Cx = n
		}
	}
}

func taRows() int { return (taBoxH - 6) / taLineH }
func taCols() int { return (taBoxW - 8) / taCharW }

// Draw renders the editor: a bordered multi-line box plus SAVE/CANCEL buttons,
// the focused element outlined in the accent colour.
func (a *TextArea) Draw(t Theme, bar Bar, focus int) *image.RGBA {
	c := image.NewRGBA(image.Rect(0, 0, ScreenW, ScreenH))
	drawBackground(c, t)
	drawTopBar(c, t, bar)
	text(c, 8, barH+2, truncate(a.Title, 34), t.Palette[4], 1)

	rows, cols := taRows(), taCols()
	// keep caret in view
	if a.Cy < a.vtop {
		a.vtop = a.Cy
	}
	if a.Cy >= a.vtop+rows {
		a.vtop = a.Cy - rows + 1
	}
	if a.Cx < a.hoff {
		a.hoff = a.Cx
	}
	if a.Cx >= a.hoff+cols {
		a.hoff = a.Cx - cols + 1
	}

	// box
	boxBorder := dim(t.Text, 0.5)
	if focus == TAText {
		boxBorder = t.Accent
	}
	fillRect(c, taBoxX, taBoxY, taBoxW, taBoxH, blend(t.BG, t.Text, 0.05))
	strokeRect(c, taBoxX, taBoxY, taBoxW, taBoxH, boxBorder)

	for i := 0; i < rows; i++ {
		li := a.vtop + i
		if li >= len(a.Lines) {
			break
		}
		r := []rune(a.Lines[li])
		s := a.hoff
		if s > len(r) {
			s = len(r)
		}
		e := s + cols
		if e > len(r) {
			e = len(r)
		}
		y := taBoxY + 4 + i*taLineH
		// tabs render as a visible marker so literal tabs are legible
		shown := strings.ReplaceAll(string(r[s:e]), "\t", "  ")
		text(c, taBoxX+4, y, shown, t.Text, 1)
	}
	// caret
	if focus == TAText {
		cxp := taBoxX + 4 + (a.Cx-a.hoff)*taCharW
		cyp := taBoxY + 3 + (a.Cy-a.vtop)*taLineH
		fillRect(c, cxp, cyp, 6, taLineH-1, dim(t.Accent, 0.9))
	}

	// buttons, lower-right
	by := ScreenH - 22
	drawTAButton(c, t, ScreenW-120, by, "SAVE", focus == TASave, rgb(0x3cffb4))
	drawTAButton(c, t, ScreenW-58, by, "CANCEL", focus == TACancel, rgb(0xff6b5a))

	text(c, 8, ScreenH-10, "Tab focus  ShTab=tab", dim(t.Text, 0.5), 1)
	return c
}

func drawTAButton(c *image.RGBA, t Theme, x, y int, label string, focused bool, accent color.RGBA) {
	w := textWidth(label, 1) + 14
	bg := blend(t.BG, accent, 0.18)
	border := dim(accent, 0.7)
	if focused {
		bg = blend(t.BG, accent, 0.4)
		border = accent
	}
	fillRect(c, x, y, w, 16, bg)
	strokeRect(c, x, y, w, 16, border)
	text(c, x+7, y+4, label, t.Text, 1)
}
