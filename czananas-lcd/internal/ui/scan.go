package ui

import (
	"image"
	"image/color"
	"strconv"
)

// Scan view tabs. APs comes from NetworkManager; DEV/PKT/WAR are Kismet-backed
// (docs/DESIGN-czananas.md §5.3/§5.5).
const (
	ScanAPs = iota
	ScanDevices
	ScanPackets
	ScanWardrive
	ScanWigle
	ScanViews
)

var scanTabs = [ScanViews]string{"APs", "DEV", "PKT", "WAR", "WIG"}

// ScanRows is the visible row count of the APs/DEV lists (for caller scroll math).
const ScanRows = alRows

// APRow is one access point (APs view), sourced from Kismet.
type APRow struct {
	SSID    string
	BSSID   string
	Sig     int // dBm (0 = unknown)
	Channel int
}

// DevRow is one Kismet device (DEV view).
type DevRow struct {
	Type string // AP | STA | BR | ...
	Name string
	MAC  string
	Chan int
	Sig  int // dBm
	Pkts int
}

// PktChanRow is one per-channel packet count (PKT view).
type PktChanRow struct {
	Ch   int
	Pkts int
}

// ScanData bundles everything the Scan screen can show.
type ScanData struct {
	Sel      int // selected row in the APs / DEV list (for quick-flag keys)
	APs      []APRow
	Devices  []DevRow
	Rate     int // pkts/sec
	DevCount int
	Channels []PktChanRow
	History  []int // recent pkts/sec, oldest..newest (sparkline)
	KismetUp bool
	// GPS (wardrive view)
	GpsUp      bool
	GpsDevice  bool
	GpsSilent  bool
	GpsMode    int
	GpsLat     float64
	GpsLon     float64
	GpsSats    int
	GpsSatsVis int
	HideLoc    bool // mask coordinates (for photographing the rig)
	// WiGLE (WIG view)
	WigleConfigured bool
	WigleOnline     bool
	WigleUser       string
	Wigle           []WigleRow
}

// WigleRow is one item in the WiGLE pipeline, its state given by which folder it
// lives in (LIVE/NEW/READY local) merged with WiGLE's status (W/P/D/E) once
// uploaded (WIG view).
type WigleRow struct {
	Name  string
	State string // LIVE | NEW | READY | W | P | D | E | UP
	Gps   int    // discoveredGps (uploaded + done)
	Pct   int
	Wait  int
	MB    int // size, for local captures/CSVs
}

// Scan renders the recon screen for the given view.
func Scan(t Theme, bar Bar, d ScanData, scroll, view int, sweep float64) *image.RGBA {
	c := image.NewRGBA(image.Rect(0, 0, ScreenW, ScreenH))
	drawBackground(c, t)
	drawTopBar(c, t, bar)

	// header: title, view tabs, live radar
	text(c, 8, alHdrY, "SCAN", t.Palette[2], 1)
	counts := [ScanViews]int{len(d.APs), len(d.Devices), d.Rate, len(d.Devices), len(d.Wigle)}
	tx := 8 + textWidth("SCAN  ", 1)
	for i, lab := range scanTabs {
		if i == view {
			lab += " " + itoa(counts[i])
		}
		col := dim(t.Text, 0.4)
		if i == view {
			col = t.Accent
		}
		text(c, tx, alHdrY, lab, col, 1)
		w := textWidth(lab, 1)
		if i == view {
			fillRect(c, tx, alHdrY+11, w, 1, t.Accent)
		}
		tx += w + 10
	}
	drawRadar(c, ScreenW-18, alHdrY+4, 8, sweep, t.Palette[2])
	fillRect(c, 8, alHdrY+15, ScreenW-16, 1, dim(t.Accent, 0.5))

	switch view {
	case ScanDevices:
		drawDevView(c, t, d, scroll)
	case ScanPackets:
		drawPktView(c, t, d, scroll)
	case ScanWardrive:
		drawWarView(c, t, d)
	case ScanWigle:
		drawWigView(c, t, d, scroll)
	default:
		drawAPView(c, t, d, scroll)
	}
	footerScan(c, t, view, d.KismetUp)
	return c
}

func drawWigView(c *image.RGBA, t Theme, d ScanData, scroll int) {
	if !d.WigleConfigured {
		text(c, (ScreenW-textWidth("WIGLE NOT CONFIGURED", 1))/2, 74, "WIGLE NOT CONFIGURED", dim(t.Text, 0.7), 1)
		sub := "add API key to /etc/czananas/wigle.env"
		text(c, (ScreenW-textWidth(sub, 1))/2, 92, sub, dim(t.Text, 0.4), 1)
		return
	}
	// headline: new nets contributed (sum of discoveredGps across done uploads)
	sumGps := 0
	for _, w := range d.Wigle {
		if w.State == "D" {
			sumGps += w.Gps
		}
	}
	y := barH + 24
	text(c, 8, y, itoa(sumGps), t.Palette[3], 2)
	text(c, 8+textWidth(itoa(sumGps), 2)+4, y+7, "new nets", dim(t.Text, 0.7), 1)
	who := d.WigleUser
	if !d.WigleOnline {
		who = "offline"
	}
	text(c, ScreenW-8-textWidth(who, 1), y+7, who, dim(t.Text, 0.55), 1)

	// transaction list
	top := barH + 50
	rowH := 16
	vis := (ScreenH - 14 - top) / rowH
	scroll = clampScroll(scroll, len(d.Wigle))
	for i := 0; i < vis && scroll+i < len(d.Wigle); i++ {
		drawWigRow(c, t, top+i*rowH, d.Wigle[scroll+i])
	}
	drawScrollbarAt(c, t, len(d.Wigle), scroll, top, vis*rowH, vis)
}

func drawWigRow(c *image.RGBA, t Theme, y int, w WigleRow) {
	col := wigColor(t, w.State)
	fillRect(c, 8, y+2, 6, 6, col)
	text(c, 20, y, truncate(wigShortFile(w.Name), 22), t.Text, 1)
	val := wigValue(w)
	text(c, ScreenW-10-textWidth(val, 1), y, val, col, 1)
}

func wigColor(t Theme, state string) color.RGBA {
	switch state {
	case "LIVE":
		return t.Palette[0] // capturing now
	case "NEW":
		return rgb(0xffd23f) // captured, needs processing
	case "NOGPS":
		return dim(t.Text, 0.4) // no location data -- unuploadable
	case "READY":
		return t.Palette[3] // converted, ready to upload
	case "W":
		return rgb(0xff9f1c) // queued at WiGLE
	case "P":
		return t.Palette[3] // processing
	case "D":
		return rgb(0x3ddb6e) // done
	case "E":
		return rgb(0xff3b30) // error
	default:
		return dim(t.Text, 0.5) // UP / unknown
	}
}

func wigValue(w WigleRow) string {
	switch w.State {
	case "LIVE":
		return "live"
	case "NEW":
		return itoa(w.MB) + "M"
	case "NOGPS":
		return "no gps"
	case "READY":
		return "ready"
	case "W":
		return "wait " + itoa(w.Wait)
	case "P":
		return itoa(w.Pct) + "%"
	case "D":
		return "+" + itoa(w.Gps)
	case "E":
		return "ERR"
	default:
		return "up"
	}
}

// wigShortFile strips WiGLE's numeric upload prefix and the .csv/.kismet tails.
func wigShortFile(f string) string {
	if i := indexByte(f, '_'); i >= 0 && i < 14 { // "1796001602_..."
		f = f[i+1:]
	}
	for _, suf := range []string{".kismet.csv", ".csv", ".kismet"} {
		if hasSuffix(f, suf) {
			f = f[:len(f)-len(suf)]
			break
		}
	}
	return f
}

func indexByte(s string, b byte) int {
	for i := 0; i < len(s); i++ {
		if s[i] == b {
			return i
		}
	}
	return -1
}

func hasSuffix(s, suf string) bool {
	return len(s) >= len(suf) && s[len(s)-len(suf):] == suf
}

func drawWarView(c *image.RGBA, t Theme, d ScanData) {
	if !d.KismetUp {
		kismetStub(c, t)
		return
	}
	aps, clients := 0, 0
	for _, dev := range d.Devices {
		switch dev.Type {
		case "AP":
			aps++
		case "STA":
			clients++
		}
	}
	y := barH + 24
	bigStat(c, t, 80, y, itoa(aps), "APs LOGGED", t.Palette[0])
	bigStat(c, t, 240, y, itoa(clients), "CLIENTS", t.Palette[3])

	// GPS block
	gy := y + 62
	fillRect(c, 8, gy-8, ScreenW-16, 1, dim(t.Accent, 0.4))
	label, fcol := gpsFix(t, d.GpsUp, d.GpsDevice, d.GpsSilent, d.GpsMode)
	text(c, 8, gy, "GPS", dim(t.Text, 0.8), 1)
	text(c, 44, gy, label, fcol, 1)
	sats := "sats " + itoa(d.GpsSats) + "/" + itoa(d.GpsSatsVis)
	text(c, ScreenW-8-textWidth(sats, 1), gy, sats, dim(t.Text, 0.7), 1)
	coord := "position unavailable"
	ccol := t.Text
	switch {
	case d.HideLoc:
		coord, ccol = "location hidden  [P]", dim(t.Text, 0.6)
	case d.GpsSilent:
		coord, ccol = "no data - check receiver power", rgb(0xff9f1c)
	case d.GpsMode >= 2:
		coord = ftoa(d.GpsLat, 5) + ", " + ftoa(d.GpsLon, 5)
	}
	text(c, 8, gy+16, coord, ccol, 1)
}

func bigStat(c *image.RGBA, t Theme, cx, y int, num, label string, col color.RGBA) {
	nw := textWidth(num, 3)
	text(c, cx-nw/2, y, num, col, 3)
	lw := textWidth(label, 1)
	text(c, cx-lw/2, y+42, label, dim(t.Text, 0.7), 1)
}

// gpsFix returns a fix label and its colour.
func gpsFix(t Theme, up, device, silent bool, mode int) (string, color.RGBA) {
	switch {
	case !up:
		return "GPSD DOWN", dim(t.Text, 0.5)
	case !device:
		return "NO RECEIVER", dim(t.Text, 0.5)
	case silent:
		return "NO DATA", rgb(0xff9f1c)
	case mode >= 3:
		return "3D FIX", t.Palette[3]
	case mode == 2:
		return "2D FIX", rgb(0xffd23f)
	default:
		return "NO FIX", rgb(0xff3b30)
	}
}

func ftoa(v float64, dec int) string {
	return strconv.FormatFloat(v, 'f', dec, 64)
}

func drawAPView(c *image.RGBA, t Theme, d ScanData, scroll int) {
	if !d.KismetUp {
		kismetStub(c, t)
		return
	}
	rows := d.APs
	if len(rows) == 0 {
		center2(c, t, "NO APs", 80)
		return
	}
	scroll = clampScroll(scroll, len(rows))
	for i := 0; i < alRows && scroll+i < len(rows); i++ {
		y := alListY + i*alRowH
		if scroll+i == d.Sel {
			fillRect(c, 4, y-2, ScreenW-8, alRowH-2, blend(t.BG, t.Accent, 0.22))
		}
		drawAPRow(c, t, y, rows[scroll+i])
	}
	drawScrollbar(c, t, len(rows), scroll)
}

func drawDevView(c *image.RGBA, t Theme, d ScanData, scroll int) {
	if !d.KismetUp {
		kismetStub(c, t)
		return
	}
	if len(d.Devices) == 0 {
		center2(c, t, "NO DEVICES", 80)
		return
	}
	scroll = clampScroll(scroll, len(d.Devices))
	for i := 0; i < alRows && scroll+i < len(d.Devices); i++ {
		y := alListY + i*alRowH
		if scroll+i == d.Sel {
			fillRect(c, 4, y-2, ScreenW-8, alRowH-2, blend(t.BG, t.Accent, 0.22))
		}
		drawDevRow(c, t, y, d.Devices[scroll+i])
	}
	drawScrollbar(c, t, len(d.Devices), scroll)
}

func drawPktView(c *image.RGBA, t Theme, d ScanData, scroll int) {
	if !d.KismetUp {
		kismetStub(c, t)
		return
	}
	y := barH + 22
	// headline: rate + device count
	text(c, 8, y, itoa(d.Rate), t.Palette[2], 2)
	text(c, 8+textWidth(itoa(d.Rate), 2)+4, y+7, "pkts/s", dim(t.Text, 0.7), 1)
	dc := itoa(d.DevCount) + " dev"
	text(c, ScreenW-8-textWidth(dc, 1), y+7, dc, dim(t.Text, 0.7), 1)
	// sparkline of recent rate
	drawSparkline(c, 8, y+24, ScreenW-16, 16, d.History, t.Palette[2])
	// per-channel bars
	by := y + 46
	maxP := 1
	for _, ch := range d.Channels {
		if ch.Pkts > maxP {
			maxP = ch.Pkts
		}
	}
	rowH := 13
	vis := (ScreenH - 14 - by) / rowH
	scroll = clampScroll(scroll, len(d.Channels))
	for i := 0; i < vis && scroll+i < len(d.Channels); i++ {
		ch := d.Channels[scroll+i]
		ry := by + i*rowH
		lbl := "c" + itoa(ch.Ch)
		text(c, 8, ry, lbl, dim(t.Text, 0.8), 1)
		bx := 8 + textWidth("c149 ", 1)
		bw := ScreenW - 8 - 44 - bx
		fillRect(c, bx, ry, bw, 7, dim(t.Text, 0.12))
		w := bw * ch.Pkts / maxP
		fillRect(c, bx, ry, w, 7, t.Palette[2])
		v := itoa(ch.Pkts)
		text(c, ScreenW-8-textWidth(v, 1), ry, v, dim(t.Text, 0.7), 1)
	}
	if len(d.Channels) > vis {
		drawScrollbarAt(c, t, len(d.Channels), scroll, by, vis*rowH, vis)
	}
}

func drawAPRow(c *image.RGBA, t Theme, y int, r APRow) {
	col := sigColorDbm(t, r.Sig)
	bars := barsDbm(r.Sig)
	for b := 0; b < 4; b++ {
		bh := 2 + b*2
		bc := dim(t.Text, 0.25)
		if b < bars {
			bc = col
		}
		fillRect(c, 6+b*3, y+9-bh, 2, bh, bc)
	}
	ssid := r.SSID
	if ssid == "" || ssid == r.BSSID {
		ssid = "<hidden>"
	}
	text(c, 22, y, truncate(ssid, 15), t.Text, 1)
	text(c, 132, y, r.BSSID, dim(t.Text, 0.55), 1)
	text(c, 256, y, "c"+itoa(r.Channel), dim(t.Text, 0.7), 1)
	s := "--"
	if r.Sig != 0 {
		s = itoa(r.Sig)
	}
	text(c, ScreenW-12-textWidth(s, 1), y, s, col, 1)
}

func drawDevRow(c *image.RGBA, t Theme, y int, r DevRow) {
	tc := typeColor(t, r.Type)
	text(c, 6, y, r.Type, tc, 1)
	name := r.Name
	if name == "" {
		name = r.MAC
	}
	text(c, 36, y, truncate(name, 18), t.Text, 1)
	ch := "--"
	if r.Chan > 0 {
		ch = "c" + itoa(r.Chan)
	}
	text(c, 172, y, ch, dim(t.Text, 0.7), 1)
	if r.Sig != 0 {
		sg := itoa(r.Sig)
		text(c, 200, y, sg, dim(t.Text, 0.6), 1)
	}
	p := itoa(r.Pkts)
	text(c, ScreenW-12-textWidth(p, 1), y, p, dim(t.Text, 0.75), 1)
}

func drawSparkline(c *image.RGBA, x, y, w, h int, data []int, col color.RGBA) {
	fillRect(c, x, y, w, h, dim(col, 0.10))
	if len(data) == 0 {
		return
	}
	maxV := 1
	for _, v := range data {
		if v > maxV {
			maxV = v
		}
	}
	n := len(data)
	start := 0
	if n > w {
		start = n - w // show the most recent w samples
	}
	for i := start; i < n; i++ {
		bh := data[i] * h / maxV
		if bh < 1 && data[i] > 0 {
			bh = 1
		}
		fillRect(c, x+(i-start), y+h-bh, 1, bh, col)
	}
}

func kismetStub(c *image.RGBA, t Theme) {
	text(c, (ScreenW-textWidth("REQUIRES KISMET", 1))/2, 74, "REQUIRES KISMET", dim(t.Text, 0.7), 1)
	sub := "start kismet recon capture"
	text(c, (ScreenW-textWidth(sub, 1))/2, 92, sub, dim(t.Text, 0.4), 1)
}

func center2(c *image.RGBA, t Theme, s string, y int) {
	text(c, (ScreenW-textWidth(s, 2))/2, y, s, dim(t.Text, 0.7), 2)
}

func footerScan(c *image.RGBA, t Theme, view int, scanning bool) {
	y := ScreenH - 13
	fillRect(c, 0, y-3, ScreenW, 1, dim(t.Accent, 0.4))
	act := "S start"
	if scanning {
		act = "S stop"
	}
	left := act + "  Z/C tab  F/X scroll"
	switch view {
	case ScanWardrive:
		left = act + "  Z/C tab  P hide-loc"
	case ScanWigle:
		left = "U upload  R refresh  Z/C tab"
	}
	text(c, 8, y, left, dim(t.Text, 0.5), 1)
	hint := "Esc back"
	text(c, ScreenW-8-textWidth(hint, 1), y, hint, dim(t.Text, 0.5), 1)
}

func clampScroll(scroll, n int) int {
	if scroll < 0 || n == 0 {
		return 0
	}
	if scroll > n-1 {
		return n - 1
	}
	return scroll
}

// sigColorDbm / barsDbm map a dBm signal to colour and a 0..4 bar count.
func sigColorDbm(t Theme, dbm int) color.RGBA {
	switch {
	case dbm == 0:
		return dim(t.Text, 0.3) // unknown
	case dbm >= -60:
		return t.Palette[3] // cyan (strong)
	case dbm >= -75:
		return rgb(0xff9f1c) // orange
	default:
		return rgb(0xff3b30) // red (weak)
	}
}

func barsDbm(dbm int) int {
	switch {
	case dbm == 0:
		return 0
	case dbm >= -55:
		return 4
	case dbm >= -67:
		return 3
	case dbm >= -78:
		return 2
	default:
		return 1
	}
}

func typeColor(t Theme, dtype string) color.RGBA {
	switch dtype {
	case "AP":
		return t.Palette[0]
	case "STA":
		return t.Palette[3]
	case "BR", "WDS":
		return rgb(0xff9f1c)
	default:
		return dim(t.Text, 0.6)
	}
}
