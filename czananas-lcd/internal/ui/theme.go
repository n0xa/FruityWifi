package ui

import "image/color"

// Theme is the look of one skin. The renderer is theme-driven from day one; the
// four skins below come straight from the 320x170 Hex Menu design (Synthwave
// Grid / Acid Terminal / Night City Rain / Holo Pastel).
type Theme struct {
	Name    string
	BG      color.RGBA
	Bar     color.RGBA    // top-bar background
	Grid    color.RGBA    // faint background grid lines
	Text    color.RGBA    // default foreground text
	Accent  color.RGBA    // dividers / highlights
	Palette [5]color.RGBA // Alerts, Scripts, Network, Wireless, Settings
}

func rgb(h uint32) color.RGBA {
	return color.RGBA{byte(h >> 16), byte(h >> 8), byte(h), 0xff}
}

// Themes, keyed by short name.
var Themes = map[string]Theme{
	"synthwave": {
		Name: "Synthwave Grid", BG: rgb(0x0b0618), Bar: rgb(0x0a0418),
		Grid: rgb(0x241a3a), Text: rgb(0xf2eaff), Accent: rgb(0xff2e97),
		Palette: [5]color.RGBA{rgb(0xff2e97), rgb(0xff8a3d), rgb(0xffd23f), rgb(0x2de2e6), rgb(0xa66bff)},
	},
	"terminal": {
		Name: "Acid Terminal", BG: rgb(0x040b08), Bar: rgb(0x061109),
		Grid: rgb(0x113322), Text: rgb(0xd6ffe4), Accent: rgb(0x3cffb4),
		Palette: [5]color.RGBA{rgb(0xb8ff3c), rgb(0x3cffb4), rgb(0xffb000), rgb(0xff6b5a), rgb(0xc9b6ff)},
	},
	"nightcity": {
		Name: "Night City Rain", BG: rgb(0x070e18), Bar: rgb(0x050a12),
		Grid: rgb(0x14263a), Text: rgb(0xeef3f8), Accent: rgb(0xff3b4e),
		Palette: [5]color.RGBA{rgb(0xff3b4e), rgb(0xff9f1c), rgb(0xf2ecd8), rgb(0x3ddbd9), rgb(0x4d8bff)},
	},
	"holo": {
		Name: "Holo Pastel", BG: rgb(0x0d0e1a), Bar: rgb(0x0d0e1a),
		Grid: rgb(0x1e1f33), Text: rgb(0xeceaf7), Accent: rgb(0xc9a6ff),
		Palette: [5]color.RGBA{rgb(0xff9ecf), rgb(0xffd59e), rgb(0xc6ff9e), rgb(0x9ee7ff), rgb(0xc9a6ff)},
	},
}

// Labels for the five fixed top-level destinations.
var Labels = [5]string{"ALERTS", "SCRIPTS", "NETWORK", "WIRELESS", "SETTINGS"}

// Marks are placeholder glyphs until the Lucide-style icon sprites land.
var Marks = [5]string{"!", ">", "#", "~", "*"}

// dim returns c scaled toward black (for un-selected tiles).
func dim(c color.RGBA, f float64) color.RGBA {
	return color.RGBA{byte(float64(c.R) * f), byte(float64(c.G) * f), byte(float64(c.B) * f), c.A}
}
