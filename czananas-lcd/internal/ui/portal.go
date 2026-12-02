package ui

import (
	"image"
	"image/color"
	"strconv"
	"strings"
)

// parseHex turns "#rrggbb" / "#rgb" into a colour for the preview swatch.
func parseHex(s string) (color.RGBA, bool) {
	s = strings.TrimPrefix(strings.TrimSpace(s), "#")
	if len(s) == 3 {
		s = string([]byte{s[0], s[0], s[1], s[1], s[2], s[2]})
	}
	if len(s) != 6 {
		return color.RGBA{}, false
	}
	v, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return color.RGBA{}, false
	}
	return color.RGBA{byte(v >> 16), byte(v >> 8), byte(v), 0xff}, true
}

// Portal-form rows (reached from Settings "Portal page"). Message opens the
// multi-line TextArea; the rest open single-line entry.
const (
	PfTitle = iota
	PfHeading
	PfMessage
	PfBG
	PfFG
	PfAccent
	PfRows
)

// PortalFormData is the captive-portal editor's field list.
type PortalFormData struct {
	Sel     int
	Title   string
	Heading string
	Message string
	BG      string
	FG      string
	Accent  string
}

// PortalForm lists the portal page's editable fields with a live preview swatch.
func PortalForm(t Theme, bar Bar, d PortalFormData) *image.RGBA {
	c := image.NewRGBA(image.Rect(0, 0, ScreenW, ScreenH))
	drawBackground(c, t)
	drawTopBar(c, t, bar)
	text(c, 8, barH+5, "PORTAL PAGE", t.Palette[4], 2)

	msg := d.Message
	if msg == "" {
		msg = "(empty)"
	}
	rows := []struct {
		label, value string
		swatch       string // hex colour to show a chip, or ""
	}{
		{"Title", truncate(d.Title, 16) + "  >", ""},
		{"Heading", truncate(d.Heading, 16) + "  >", ""},
		{"Message", firstLine(msg, 15) + "  >", ""},
		{"BG colour", d.BG + "  >", d.BG},
		{"FG colour", d.FG + "  >", d.FG},
		{"Accent", d.Accent + "  >", d.Accent},
	}
	y0 := barH + 28
	const rowH = 18
	for i, r := range rows {
		y := y0 + i*rowH
		setRow(c, t, y, i == d.Sel, r.label, r.value)
		if r.swatch != "" {
			if col, ok := parseHex(r.swatch); ok {
				sx := ScreenW - 16 - textWidth(r.value, 1) - 14
				fillRect(c, sx, y, 10, 10, col)
				strokeRect(c, sx, y, 10, 10, dim(t.Text, 0.5))
			}
		}
	}

	y := ScreenH - 11
	text(c, 8, y, "Enter edit   h keys", dim(t.Text, 0.5), 1)
	text(c, ScreenW-8-textWidth("Esc", 1), y, "Esc", dim(t.Text, 0.5), 1)
	return c
}

// firstLine shows the first line of a message, truncated, with an ellipsis mark
// if there is more.
func firstLine(s string, n int) string {
	for i, r := range s {
		if r == '\n' {
			s = s[:i] + " +"
			break
		}
	}
	return truncate(s, n)
}
