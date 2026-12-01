package ui

import "image"

// Settings rows (docs/DESIGN-czananas.md §5.5). All adjust via left/right or a
// toggle -- no free-text entry on the cramped keyboard (SSID/keys stay on web).
const (
	SetTheme = iota
	SetSSID
	SetChannel
	SetLoud
	SetScope
	SetRows
)

// SettingsData is everything the Settings screen renders.
type SettingsData struct {
	Sel             int
	ThemeName       string
	SSID            string
	Channel         int
	Loud            bool
	ScopeMode       string // whitelist | blacklist | "" (unset)
	CtlOK           bool
	WigleConfigured bool
	AttackIface     string
}

func Settings(t Theme, bar Bar, d SettingsData) *image.RGBA {
	c := image.NewRGBA(image.Rect(0, 0, ScreenW, ScreenH))
	drawBackground(c, t)
	drawTopBar(c, t, bar)

	text(c, 8, barH+5, "SETTINGS", t.Palette[4], 2)

	y0 := barH + 30
	const rowH = 18
	setRow(c, t, y0+0*rowH, d.Sel == SetTheme, "Theme", "< "+d.ThemeName+" >")
	setRow(c, t, y0+1*rowH, d.Sel == SetSSID, "AP SSID", "< "+truncate(firstNonEmpty(d.SSID, "(unset)"), 14)+" >")
	setRow(c, t, y0+2*rowH, d.Sel == SetChannel, "AP channel", "< "+itoa(d.Channel)+" >")
	setRow(c, t, y0+3*rowH, d.Sel == SetLoud, "AP loud (KARMA)", "< "+onOffU(d.Loud)+" >")
	setRow(c, t, y0+4*rowH, d.Sel == SetScope, "Engagement scope", "< "+scopeLabel(d.ScopeMode)+" >")

	// Status footer line: control plane / radio / wigle.
	sy := ScreenH - 27
	fillRect(c, 8, sy-3, ScreenW-16, 1, dim(t.Accent, 0.35))
	cp, cpc := "czananasd DOWN", rgb(0xff3b30)
	if d.CtlOK {
		cp, cpc = "czananasd OK", rgb(0x3cffb4)
	}
	text(c, 8, sy, cp, cpc, 1)
	rad := d.AttackIface
	if rad == "" {
		rad = "?"
	}
	text(c, 8+textWidth("czananasd DOWN  ", 1), sy, "radio "+rad, dim(t.Text, 0.6), 1)
	wig, wc := "WiGLE off", dim(t.Text, 0.5)
	if d.WigleConfigured {
		wig, wc = "WiGLE set", t.Palette[3]
	}
	text(c, ScreenW-8-textWidth(wig, 1), sy, wig, wc, 1)

	y := ScreenH - 13
	text(c, 8, y, "F/X move  Z/C change", dim(t.Text, 0.5), 1)
	text(c, ScreenW-8-textWidth("Esc", 1), y, "Esc", dim(t.Text, 0.5), 1)
	return c
}

func setRow(c *image.RGBA, t Theme, y int, seld bool, label, val string) {
	if seld {
		fillRect(c, 6, y-2, ScreenW-12, 17, blend(t.BG, t.Accent, 0.26))
		strokeRect(c, 6, y-2, ScreenW-12, 17, t.Accent)
	}
	lc := dim(t.Text, 0.8)
	if seld {
		lc = t.Text
	}
	text(c, 14, y+1, label, lc, 1)
	text(c, ScreenW-16-textWidth(val, 1), y+1, val, t.Palette[3], 1)
}

func scopeLabel(mode string) string {
	switch mode {
	case "whitelist":
		return "whitelist (edit)"
	case "blacklist":
		return "blacklist (edit)"
	default:
		return "UNSET (edit)"
	}
}

func onOffU(b bool) string {
	if b {
		return "ON"
	}
	return "OFF"
}

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}
