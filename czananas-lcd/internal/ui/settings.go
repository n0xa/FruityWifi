package ui

import "image"

// Settings rows (docs/DESIGN-czananas.md §5.5). Toggle rows adjust via
// left/right; editor rows (marked ">") open a sub-screen on Enter. The list
// scrolls, so more editors can be appended without crowding.
const (
	SetTheme = iota
	SetSSID
	SetChannel
	SetLoud
	SetPool
	SetPortal
	SetScope
	SetWhitelistSSID
	SetBlacklistSSID
	SetWhitelistMAC
	SetBlacklistMAC
	SetRows
)

// SetVisible is how many rows fit in the scroll viewport.
const SetVisible = 5

// SettingsData is everything the Settings screen renders.
type SettingsData struct {
	Sel             int
	Scroll          int
	ThemeName       string
	SSID            string
	Channel         int
	Loud            bool
	ScopeMode       string // whitelist | blacklist | "" (unset)
	SSIDFromPool    bool   // primary SSID is pool-derived -> AP SSID row read-only
	PoolCount       int    // SSID pool size
	WLSSIDs         int    // scope list sizes
	BLSSIDs         int
	WLMACs          int
	BLMACs          int
	CtlOK           bool
	WigleConfigured bool
	AttackIface     string
}

type setRowDef struct {
	label string
	value string
}

func Settings(t Theme, bar Bar, d SettingsData) *image.RGBA {
	c := image.NewRGBA(image.Rect(0, 0, ScreenW, ScreenH))
	drawBackground(c, t)
	drawTopBar(c, t, bar)

	text(c, 8, barH+4, "SETTINGS", t.Palette[4], 2)

	// Row models in SetXxx order (the index is the Sel/key contract).
	apSSID := "< " + truncate(firstNonEmpty(d.SSID, "(unset)"), 14) + " >"
	if d.SSIDFromPool {
		// Pool-derived: no cycle arrows, show it's sourced from the pool top.
		apSSID = truncate(firstNonEmpty(d.SSID, "(unset)"), 13) + " (pool)"
	}
	rows := []setRowDef{
		{"Theme", "< " + d.ThemeName + " >"},
		{"AP SSID", apSSID},
		{"AP channel", "< " + itoa(d.Channel) + " >"},
		{"AP loud (KARMA)", "< " + onOffU(d.Loud) + " >"},
		{"SSID Pool", itoa(d.PoolCount) + "  >"},
		{"Portal page", "edit  >"},
		{"Engagement scope", scopeLabel(d.ScopeMode) + "  >"},
		{"Whitelist SSIDs", itoa(d.WLSSIDs) + "  >"},
		{"Blacklist SSIDs", itoa(d.BLSSIDs) + "  >"},
		{"Whitelist MACs", itoa(d.WLMACs) + "  >"},
		{"Blacklist MACs", itoa(d.BLMACs) + "  >"},
	}

	// The scale-2 title occupies barH+4 .. barH+30, so rows start below it to
	// keep the first row's highlight band off the heading.
	y0 := barH + 33
	const rowH = 16
	for i := 0; i < SetVisible; i++ {
		idx := d.Scroll + i
		if idx >= len(rows) {
			break
		}
		setRow(c, t, y0+i*rowH, idx == d.Sel, rows[idx].label, rows[idx].value)
	}
	if len(rows) > SetVisible {
		drawScrollbarAt(c, t, len(rows), d.Scroll, y0-2, SetVisible*rowH, SetVisible)
	}

	// Status footer line: control plane / radio / wigle.
	sy := ScreenH - 24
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

	y := ScreenH - 11
	text(c, 8, y, "h keys", dim(t.Text, 0.5), 1)
	text(c, ScreenW-8-textWidth("Esc", 1), y, "Esc", dim(t.Text, 0.5), 1)
	return c
}

func setRow(c *image.RGBA, t Theme, y int, seld bool, label, val string) {
	if seld {
		fillRect(c, 6, y-2, ScreenW-12, 15, blend(t.BG, t.Accent, 0.26))
		strokeRect(c, 6, y-2, ScreenW-12, 15, t.Accent)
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
		return "whitelist"
	case "blacklist":
		return "blacklist"
	default:
		return "UNSET"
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
