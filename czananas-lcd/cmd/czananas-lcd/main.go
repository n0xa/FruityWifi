// czananas-lcd renders the CZAnanas on-screen UI to the Cardputer Zero's panel
// (docs/DESIGN-czananas.md §5.5). It is a thin display client: a resident
// render loop driven by the onboard keyboard. Launched from APPLaunch, which
// blocks until it exits, so Back/Esc returns to the launcher.
//
//	(no flags)      run on the panel, reading the keyboard
//	-png FILE       render one home frame to PNG and exit (headless preview)
//	-icon FILE      render the 80x80 launcher icon to PNG and exit
//	-keylog         log every keycode to stderr (key-mapping discovery)
package main

import (
	"flag"
	"fmt"
	"image"
	"image/png"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"czananas-lcd/internal/ctl"
	"czananas-lcd/internal/fb"
	"czananas-lcd/internal/feed"
	"czananas-lcd/internal/input"
	"czananas-lcd/internal/sysinfo"
	"czananas-lcd/internal/ui"
)

// screens
const (
	scrHome = iota
	scrAlerts
	scrScan
	scrScopeGate
	scrFakeAP
	scrStress
	scrSettings
	scrListEdit
	scrPoolEdit
	scrPortal
	scrTextArea
)

// stressTests are the mdk3 tests the Stress screen offers (daemon enforces scope).
var stressTests = []ui.StressRow{
	{Letter: "d", Name: "deauth amok"},
	{Letter: "b", Name: "beacon flood"},
	{Letter: "a", Name: "auth DoS"},
	{Letter: "m", Name: "michael TKIP"},
	{Letter: "p", Name: "probe"},
}

// ssidPresets are the cycle choices for the FakeAP SSID on the Settings screen
// (free-text entry is a web affordance; these cover the common lures).
var ssidPresets = []string{"Free WiFi", "attwifi", "xfinitywifi", "Guest", "Starbucks WiFi", "eduroam", "Google Starbucks"}

const maxAlerts = 200

// themeOrder is the cycle order for the theme key.
var themeOrder = []string{"synthwave", "terminal", "nightcity", "holo"}

func main() {
	theme := flag.String("theme", "synthwave", "skin: synthwave|terminal|nightcity|holo")
	sel := flag.Int("sel", 0, "selected tile 0..4 (Alerts,Scripts,Network,Wireless,Settings)")
	pngOut := flag.String("png", "", "render one frame to this PNG and exit (see -screen)")
	screenFlag := flag.String("screen", "home", "which screen to render with -png: home|gate")
	iconOut := flag.String("icon", "", "render the launcher icon to this PNG and exit")
	keylog := flag.Bool("keylog", false, "log every keycode to stderr")
	flag.Parse()

	if *iconOut != "" {
		if err := writePNG(*iconOut, ui.Icon(ui.Themes["synthwave"], 80)); err != nil {
			fmt.Fprintln(os.Stderr, "icon:", err)
			os.Exit(1)
		}
		fmt.Printf("wrote icon %s\n", *iconOut)
		return
	}

	ti := themeIndex(*theme)
	t := ui.Themes[themeOrder[ti]]

	if *pngOut != "" {
		preview := ui.Bar{Clock: "11:28", Batt: 82, BattOK: true}
		var frame *image.RGBA
		switch *screenFlag {
		case "gate":
			frame = ui.ScopeGate(t, preview, ui.GateMode, "blacklist", true)
		case "fakeap":
			frame = ui.FakeAP(t, preview, ui.FakeAPData{
				Running: true, SSID: "Free WiFi", Channel: 6, Loud: true, Presentation: "open",
				Behavior: "gateway", Rotate: true,
				Pool: []ui.FakePoolRow{
					{SSID: "attwifi", State: "active"}, {SSID: "xfinitywifi", State: "active"},
					{SSID: "Starbucks WiFi", State: "removed"}, {SSID: "eduroam", State: "active"},
					{SSID: "Google Starbucks", State: "active"},
				}, Sel: 1,
			}, 0)
		case "settings":
			frame = ui.Settings(t, preview, ui.SettingsData{
				Sel: ui.SetWhitelistMAC, Scroll: 4, SSIDFromPool: true, ThemeName: t.Name, SSID: "attwifi", Channel: 6, Loud: true,
				ScopeMode: "blacklist", WLSSIDs: 1, BLSSIDs: 2, WLMACs: 0, BLMACs: 3, CtlOK: true, WigleConfigured: true, AttackIface: "wlan1",
			})
		case "listedit":
			frame = ui.ListEdit(t, preview, ui.ListEditData{
				Title: "Blacklist SSIDs", Sel: 1, Empty: "no SSIDs blacklisted",
				Items: []string{"Free WiFi", "CorpNet-Guest", "eduroam"},
			}, 0)
		case "stress":
			frame = ui.Stress(t, preview, ui.StressData{
				Sel: 0, Tests: stressTests, ScopeMode: "whitelist", PPS: 50,
			})
		case "textarea":
			tap := ui.NewTextArea("Portal message", "This is a monitored network\noperated for an authorized\nassessment.\n\nContact the operator.")
			frame = tap.Draw(t, preview, ui.TAText)
		case "portal":
			frame = ui.PortalForm(t, preview, ui.PortalFormData{
				Sel: ui.PfMessage, Title: "Network Access", Heading: "You're connected",
				Message: "This is a monitored network\noperated for an authorized assessment.",
				BG:      "#0f1117", FG: "#e6e6e6", Accent: "#3cffb4",
			})
		case "pooledit":
			frame = ui.PoolEdit(t, preview, ui.PoolEditData{Sel: 1, Rows: []ui.FakePoolRow{
				{SSID: "Free WiFi", State: "active"}, {SSID: "attwifi", State: "active"},
				{SSID: "xfinitywifi", State: "removed"}, {SSID: "Google Starbucks", State: "active"},
			}}, 0)
		case "scan":
			frame = ui.Scan(t, preview, ui.ScanData{
				KismetUp: true, Sel: 1, Rate: 42,
				APs: []ui.APRow{
					{SSID: "CorpNet", BSSID: "aa:bb:cc:dd:ee:01", Sig: -42, Channel: 6},
					{SSID: "Guest-WiFi", BSSID: "aa:bb:cc:dd:ee:02", Sig: -58, Channel: 11},
					{SSID: "", BSSID: "aa:bb:cc:dd:ee:03", Sig: -71, Channel: 1},
				},
			}, 0, ui.ScanAPs, 0)
		case "entry":
			frame = ui.FakeAP(t, preview, ui.FakeAPData{
				Running: true, SSID: "Free WiFi", Channel: 6, Loud: true, Presentation: "open",
				Pool: []ui.FakePoolRow{{SSID: "attwifi", State: "active"}}, Sel: 0,
			}, 0)
			ui.TextEntry(frame, t, "Add pool SSID", "MyHomeNet_5G")
		case "help":
			frame = ui.FakeAP(t, preview, ui.FakeAPData{
				Running: true, SSID: "Free WiFi", Channel: 6, Loud: true, Presentation: "open",
				Behavior: "portal", Pool: []ui.FakePoolRow{{SSID: "attwifi", State: "active"}}, Sel: 0,
			}, 0)
			title, hints := helpFor(scrFakeAP, true)
			ui.HelpOverlay(frame, t, title, hints)
		default:
			frame = ui.Home(t, *sel, preview)
		}
		if err := writePNG(*pngOut, frame); err != nil {
			fmt.Fprintln(os.Stderr, "png:", err)
			os.Exit(1)
		}
		fmt.Printf("wrote %s (%s, screen=%s)\n", *pngOut, t.Name, *screenFlag)
		return
	}

	panel, err := fb.Open()
	if err != nil {
		fmt.Fprintf(os.Stderr, "framebuffer unavailable (%v) -- headless; use -png to preview\n", err)
		return
	}
	defer panel.Close()

	// Event feed: backfill recent events, then poll for new ones.
	tailer, backfill := feed.Open(feed.DefaultPath, 1500)
	var alerts []feed.Alert             // newest-first
	devices := map[string]feed.Device{} // keyed by MAC (Kismet)
	var pkt feed.PktStats
	var rateHist []int
	var gps feed.GPS
	var wStatus feed.WigleStatus
	var wTx []feed.WigleTx
	var lastKismetTS float64
	ingest := func(evs []feed.Event) (newAlert string) {
		for _, ev := range evs {
			if a, ok := feed.AsAlert(ev); ok {
				alerts = append([]feed.Alert{a}, alerts...)
				if len(alerts) > maxAlerts {
					alerts = alerts[:maxAlerts]
				}
				newAlert = a.Msg
			}
			if dv, ok := feed.AsDevice(ev); ok {
				devices[dv.MAC] = dv
				if ev.TS > lastKismetTS {
					lastKismetTS = ev.TS
				}
			}
			if ps, ok := feed.AsPktStats(ev); ok {
				pkt = ps
				rateHist = append(rateHist, ps.Rate)
				if len(rateHist) > 240 {
					rateHist = rateHist[len(rateHist)-240:]
				}
				if ev.TS > lastKismetTS {
					lastKismetTS = ev.TS
				}
			}
			if g, ok := feed.AsGPS(ev); ok {
				gps = g
			}
			if ws, ok := feed.AsWigleStatus(ev); ok {
				wStatus = ws
			}
			if tx, ok := feed.AsWigleTx(ev); ok {
				wTx = tx
			}
		}
		return
	}
	ingest(backfill)
	kismetUp := func() bool { return float64(time.Now().Unix())-lastKismetTS < 20 }

	selIdx := *sel
	screen := scrHome
	scroll := 0
	scanView := ui.ScanAPs
	scanSel := 0 // selected AP/DEV row for quick-flag keys
	hideLoc := false
	var toast string
	var toastInfo bool
	var toastUntil time.Time

	// Control plane (§5.7): the LCD drives modes/scope through czananasd, never
	// exec itself. Poll status for the scope gate + radio/mode state.
	cp := ctl.New()
	var cpStatus ctl.Status
	var cpOK bool
	refreshStatus := func() {
		if s, err := cp.Status(); err == nil {
			cpStatus, cpOK = s, true
		} else {
			cpOK = false
		}
	}
	refreshStatus()

	// Full scope (four lists) cached for the Settings row counts + the editors.
	var scopeCache ctl.Scope
	loadScopeCache := func() {
		if s, err := cp.ScopeGet(); err == nil {
			scopeCache = s
		}
	}
	loadScopeCache()

	// flagScope adds a scan-selected SSID/MAC to one of the scope's four lists
	// (the b/w/B/W quick-flag keys). Returns the toast to show. isMAC picks the
	// MAC lists + validation; white picks whitelist vs blacklist.
	flagScope := func(value string, isMAC, white bool) string {
		v := strings.TrimSpace(value)
		if isMAC {
			v = normMAC(value)
		}
		if v == "" {
			return "NO TARGET ON THIS ROW"
		}
		sc, err := cp.ScopeGet()
		if err != nil {
			return "SCOPE READ FAILED"
		}
		add := func(l []string) ([]string, bool) {
			for _, x := range l {
				if x == v {
					return l, false
				}
			}
			return append(l, v), true
		}
		var changed bool
		var label string
		switch {
		case isMAC && white:
			sc.WhitelistMACs, changed = add(sc.WhitelistMACs)
			label = "WL MAC"
		case isMAC && !white:
			sc.BlacklistMACs, changed = add(sc.BlacklistMACs)
			label = "BL MAC"
		case !isMAC && white:
			sc.WhitelistSSIDs, changed = add(sc.WhitelistSSIDs)
			label = "WL SSID"
		default:
			sc.BlacklistSSIDs, changed = add(sc.BlacklistSSIDs)
			label = "BL SSID"
		}
		if !changed {
			return v + " already listed"
		}
		if err := cp.ScopeSet(sc); err != nil {
			return "SCOPE SAVE FAILED"
		}
		loadScopeCache()
		return label + " + " + truncateStr(v, 16)
	}

	// Scope gate: fail-closed until a policy is set here (§5.2). Seed the editor
	// from whatever scope exists, then force the gate when unconfigured.
	gateSel := ui.GateMode
	gateMode := "blacklist"
	if cpStatus.Scope.Mode == "whitelist" {
		gateMode = "whitelist"
	}
	gateBroadcast := cpStatus.Scope.AllowBroadcast
	if cpOK && !cpStatus.Scope.Configured {
		screen = scrScopeGate
	}

	// FakeAP tile state (loaded on entry + after each pool/settings change).
	var faCfg ctl.FakeAP
	var faPool []ctl.PoolEntry
	faSel := 0
	loadFakeap := func() {
		if s, err := cp.FakeapGet(); err == nil {
			faCfg = s
		}
		if p, err := cp.PoolList(); err == nil {
			faPool = p
		}
		if faSel >= len(faPool) {
			faSel = 0
		}
	}
	setSel := 0    // Settings screen row
	setScroll := 0 // Settings viewport offset

	// SSID Pool editor state (shares faPool with the FakeAP tile).
	poolSel, poolScroll := 0, 0

	// Portal-page editor state.
	var pfCfg ctl.Portal
	pfSel := 0
	loadPortal := func() {
		if p, err := cp.PortalGet(); err == nil {
			pfCfg = p
		}
	}
	// Multi-line text editor (TextArea) state + opener.
	var ta *ui.TextArea
	taFocus := ui.TAText
	var taSave func(string)
	taBack := scrSettings
	openTextArea := func(title, initial string, back int, save func(string)) {
		ta = ui.NewTextArea(title, initial)
		taFocus, taSave, taBack = ui.TAText, save, back
		screen = scrTextArea
	}

	// Stress tile state.
	var stCfg ctl.Stress
	stSel := 0
	loadStress := func() {
		if s, err := cp.StressGet(); err == nil {
			stCfg = s
			for i, r := range stressTests {
				if r.Letter == s.Test {
					stSel = i
					break
				}
			}
		}
	}

	// Modal text entry (free-text fields: SSID, pool-add, ...). When editing, all
	// keys feed the buffer and the editor overlays the current screen.
	editing := false
	var editPrompt, editBuf string
	var editCommit func(string)
	startEdit := func(prompt, seed string, commit func(string)) {
		editing, editPrompt, editBuf, editCommit = true, prompt, seed, commit
	}

	// Context help overlay ('h' on any screen -> keys for that screen).
	helpOpen := false

	// Generic string-list editor (scope blacklist today; MAC/SSID lists later).
	// prevScreen is where Esc returns to. leNorm validates/normalises a new entry
	// (returns "" to reject). leSave persists the whole list via the daemon.
	var leData ui.ListEditData
	var leScroll int
	var leAddPrompt string
	leBack := scrSettings
	var leNorm func(string) string
	var leSave func([]string) error
	openListEdit := func(title string, items []string, empty, addPrompt string, norm func(string) string, save func([]string) error) {
		leData = ui.ListEditData{Title: title, Items: items, Sel: 0, Empty: empty}
		leScroll, leAddPrompt, leNorm, leSave = 0, addPrompt, norm, save
		screen = scrListEdit
	}
	// openScopeList opens the generic editor on one of the scope's four lists,
	// reading + writing the whole scope so the other three lists are preserved.
	openScopeList := func(title, addPrompt, empty string, norm func(string) string,
		get func(ctl.Scope) []string, set func(*ctl.Scope, []string)) {
		sc, err := cp.ScopeGet()
		if err != nil {
			toast, toastInfo, toastUntil = "SCOPE READ FAILED", false, time.Now().Add(4*time.Second)
			return
		}
		openListEdit(title, get(sc), empty, addPrompt, norm, func(items []string) error {
			cur, err := cp.ScopeGet()
			if err != nil {
				return err
			}
			set(&cur, items)
			if err := cp.ScopeSet(cur); err != nil {
				return err
			}
			loadScopeCache()
			return nil
		})
	}

	draw := func() {
		b := sysinfo.Battery()
		up := kismetUp()
		bar := ui.Bar{
			Clock: sysinfo.Clock(), Batt: b.Percent, BattOK: b.Present, Charging: b.Charging,
			Scanning:   up,
			Wardriving: up && gps.Mode >= 2 && !gps.Silent,
			GpsdUp:     gps.GpsdUp,
			GpsDevice:  gps.Device,
			GpsSilent:  gps.Silent,
			GpsMode:    gps.Mode,
		}
		t := ui.Themes[themeOrder[ti]]
		var frame *image.RGBA
		switch screen {
		case scrScopeGate:
			frame = ui.ScopeGate(t, bar, gateSel, gateMode, gateBroadcast)
		case scrFakeAP:
			pool := make([]ui.FakePoolRow, len(faPool))
			for i, e := range faPool {
				pool[i] = ui.FakePoolRow{SSID: e.SSID, State: e.State}
			}
			frame = ui.FakeAP(t, bar, ui.FakeAPData{
				Running:      cpStatus.Mode == "fakeap",
				SSID:         effSSID(faCfg),
				Channel:      faCfg.Channel,
				Loud:         faCfg.Loud,
				Presentation: faCfg.Presentation,
				Behavior:     faCfg.Behavior,
				Rotate:       faCfg.RotatePool,
				Pool:         pool,
				Sel:          faSel,
			}, scroll)
		case scrSettings:
			frame = ui.Settings(t, bar, ui.SettingsData{
				Sel:             setSel,
				Scroll:          setScroll,
				ThemeName:       t.Name,
				SSID:            effSSID(faCfg),
				Channel:         faCfg.Channel,
				Loud:            faCfg.Loud,
				ScopeMode:       cpStatus.Scope.Mode,
				SSIDFromPool:    anyActive(faPool),
				PoolCount:       len(faPool),
				WLSSIDs:         len(scopeCache.WhitelistSSIDs),
				BLSSIDs:         len(scopeCache.BlacklistSSIDs),
				WLMACs:          len(scopeCache.WhitelistMACs),
				BLMACs:          len(scopeCache.BlacklistMACs),
				CtlOK:           cpOK,
				WigleConfigured: wStatus.Configured,
				AttackIface:     ifaceOf(cpStatus),
			})
		case scrStress:
			frame = ui.Stress(t, bar, ui.StressData{
				Running:   cpStatus.Mode == "stress",
				Sel:       stSel,
				Tests:     stressTests,
				ScopeMode: cpStatus.Scope.Mode,
				PPS:       stCfg.PPS,
			})
		case scrListEdit:
			frame = ui.ListEdit(t, bar, leData, leScroll)
		case scrPoolEdit:
			poolRows := make([]ui.FakePoolRow, len(faPool))
			for i, e := range faPool {
				poolRows[i] = ui.FakePoolRow{SSID: e.SSID, State: e.State}
			}
			frame = ui.PoolEdit(t, bar, ui.PoolEditData{Rows: poolRows, Sel: poolSel}, poolScroll)
		case scrPortal:
			frame = ui.PortalForm(t, bar, ui.PortalFormData{
				Sel: pfSel, Title: pfCfg.Title, Heading: pfCfg.Heading, Message: pfCfg.Message,
				BG: pfCfg.Theme.BG, FG: pfCfg.Theme.FG, Accent: pfCfg.Theme.Accent,
			})
		case scrTextArea:
			if ta != nil {
				frame = ta.Draw(t, bar, taFocus)
			} else {
				frame = ui.Home(t, selIdx, bar)
			}
		case scrAlerts:
			frame = ui.Alerts(t, bar, toRows(alerts), scroll)
		case scrScan:
			sweep := math.Mod(float64(time.Now().UnixNano())/1e9*1.4, 2*math.Pi)
			sd := ui.ScanData{
				Sel:        scanSel,
				APs:        apRows(devices),
				Devices:    devRows(devices),
				Rate:       pkt.Rate,
				DevCount:   pkt.Devices,
				Channels:   chanRows(pkt.Channels),
				History:    rateHist,
				KismetUp:   kismetUp(),
				GpsUp:      gps.GpsdUp,
				GpsDevice:  gps.Device,
				GpsSilent:  gps.Silent,
				GpsMode:    gps.Mode,
				GpsLat:     gps.Lat,
				GpsLon:     gps.Lon,
				GpsSats:    gps.Sats,
				GpsSatsVis: gps.SatsVis,
				HideLoc:    hideLoc,

				WigleConfigured: wStatus.Configured,
				WigleOnline:     wStatus.Online,
				WigleUser:       wStatus.User,
			}
			if scanView == ui.ScanWigle {
				sd.Wigle = wigleLogRows(up, wTx)
			}
			frame = ui.Scan(t, bar, sd, scroll, scanView, sweep)
		default:
			frame = ui.Home(t, selIdx, bar)
		}
		if toast != "" && time.Now().Before(toastUntil) {
			if toastInfo {
				ui.DrawToastInfo(frame, t, toast)
			} else {
				ui.DrawToast(frame, t, toast)
			}
		}
		if editing {
			ui.TextEntry(frame, t, editPrompt, editBuf)
		}
		if helpOpen {
			title, hints := helpFor(screen, cpStatus.Mode == "fakeap")
			ui.HelpOverlay(frame, t, title, hints)
		}
		panel.Blit(frame)
	}
	draw()

	kbd, err := input.Open()
	if err != nil {
		// No keyboard: show the frame briefly, then hand back to the launcher.
		fmt.Fprintf(os.Stderr, "keyboard unavailable (%v)\n", err)
		time.Sleep(4 * time.Second)
		return
	}
	defer kbd.Close()

	var logfn func(uint16)
	if *keylog {
		logfn = func(code uint16) { fmt.Fprintf(os.Stderr, "key %d\n", code) }
	}

	keys := kbd.Events(logfn)
	uploadResult := make(chan string, 1)
	poll := time.NewTicker(1 * time.Second)        // feed + clock/battery
	anim := time.NewTicker(160 * time.Millisecond) // radar sweep on the Scan screen
	defer poll.Stop()
	defer anim.Stop()

	for {
		select {
		case ev, ok := <-keys:
			if !ok {
				return // device closed
			}
			// Directional cluster: F/Z/X/C = up/left/down/right (Fn+ = arrows).
			up := ev.Code == input.KeyF || ev.Code == input.KeyUp
			down := ev.Code == input.KeyX || ev.Code == input.KeyDown
			left := ev.Code == input.KeyZ || ev.Code == input.KeyLeft
			right := ev.Code == input.KeyC || ev.Code == input.KeyRight
			if editing {
				switch {
				case ev.Code == input.KeyEsc:
					editing = false
				case ev.Code == input.KeyEnter:
					editing = false
					if editCommit != nil {
						editCommit(strings.TrimSpace(editBuf))
					}
				case ev.Code == input.KeyBksp:
					if len(editBuf) > 0 {
						editBuf = editBuf[:len(editBuf)-1]
					}
				default:
					if r := input.Rune(ev.Code, ev.Shift); r != 0 && len(editBuf) < 32 {
						editBuf += string(r)
					}
				}
				draw()
				continue
			}
			// Context help: any key dismisses; 'h' on a screen opens it.
			if helpOpen {
				helpOpen = false
				draw()
				continue
			}
			if ev.Code == input.KeyH {
				helpOpen = true
				draw()
				continue
			}
			switch screen {
			case scrAlerts:
				switch {
				case ev.Code == input.KeyEsc:
					screen = scrHome
				case up:
					scroll = maxInt(0, scroll-1)
				case down:
					scroll++
				default:
					continue
				}
			case scrScan:
				switch {
				case ev.Code == input.KeyEsc:
					screen = scrHome
				case up:
					if scanView == ui.ScanAPs || scanView == ui.ScanDevices {
						if scanSel > 0 {
							scanSel--
						}
						if scanSel < scroll {
							scroll = scanSel
						}
					} else {
						scroll = maxInt(0, scroll-1)
					}
				case down:
					if scanView == ui.ScanAPs || scanView == ui.ScanDevices {
						if n := scanRowCount(scanView, devices); scanSel < n-1 {
							scanSel++
						}
						if scanSel >= scroll+ui.ScanRows {
							scroll = scanSel - ui.ScanRows + 1
						}
					} else {
						scroll++
					}
				case left:
					scanView, scroll, scanSel = (scanView+ui.ScanViews-1)%ui.ScanViews, 0, 0
				case right:
					scanView, scroll, scanSel = (scanView+1)%ui.ScanViews, 0, 0
				case ev.Code == input.KeyW || ev.Code == input.KeyB:
					// Quick-flag the selected row into the scope: w/b = SSID
					// whitelist/blacklist, W/B (shift) = MAC whitelist/blacklist.
					if scanView != ui.ScanAPs && scanView != ui.ScanDevices {
						continue
					}
					white := ev.Code == input.KeyW
					isMAC := ev.Shift
					msg := ""
					if scanView == ui.ScanAPs {
						if rows := apRows(devices); scanSel < len(rows) {
							r := rows[scanSel]
							if isMAC {
								msg = flagScope(r.BSSID, true, white)
							} else {
								msg = flagScope(r.SSID, false, white)
							}
						}
					} else { // DEV: MACs only (shift); SSIDs live on the APs tab
						if rows := devRows(devices); scanSel < len(rows) {
							if isMAC {
								msg = flagScope(rows[scanSel].MAC, true, white)
							} else {
								msg = "shift+W/B flags a MAC here"
							}
						}
					}
					if msg != "" {
						toast, toastInfo, toastUntil = msg, true, time.Now().Add(4*time.Second)
					}
				case ev.Code == input.KeyS: // start/stop the scan capture (via czananasd)
					if kismetUp() {
						go cp.ModeStop("scan")
						toast = "STOPPING SCAN"
					} else {
						go cp.ModeStart("scan")
						toast = "STARTING SCAN"
					}
					toastInfo, toastUntil = true, time.Now().Add(6*time.Second)
				case ev.Code == input.KeyP && scanView == ui.ScanWardrive:
					hideLoc = !hideLoc
					if hideLoc {
						toast = "LOCATION HIDDEN"
					} else {
						toast = "LOCATION SHOWN"
					}
					toastInfo, toastUntil = true, time.Now().Add(4*time.Second)
				case ev.Code == input.KeyU && scanView == ui.ScanWigle:
					if wStatus.Configured {
						uploadWigle(uploadResult)
						toast = "UPLOADING..."
					} else {
						toast = "SET WIGLE API KEY"
					}
					toastInfo, toastUntil = true, time.Now().Add(8*time.Second)
				case ev.Code == input.KeyR && scanView == ui.ScanWigle:
					refreshWigle()
					toast, toastInfo, toastUntil = "REFRESHING...", true, time.Now().Add(5*time.Second)
				default:
					continue
				}
			case scrFakeAP:
				switch {
				case ev.Code == input.KeyEsc:
					screen = scrHome
				case up:
					if faSel > 0 {
						faSel--
					}
					if faSel < scroll {
						scroll = faSel
					}
				case down:
					if faSel < len(faPool)-1 {
						faSel++
					}
					if faSel >= scroll+ui.FaRows {
						scroll = faSel - ui.FaRows + 1
					}
				case ev.Code == input.KeyS: // start/stop FakeAP -- commits the radio
					if cpStatus.Mode == "fakeap" {
						go cp.ModeStop("fakeap")
						toast = "STOPPING FAKEAP"
					} else {
						go func() {
							if err := cp.ModeStart("fakeap"); err != nil {
								uploadResult <- "FAKEAP: " + err.Error()
							}
						}()
						toast = "STARTING FAKEAP"
					}
					toastInfo, toastUntil = true, time.Now().Add(6*time.Second)
				case ev.Code == input.KeyL: // toggle loud (KARMA beacon harvest)
					loud := "1"
					if faCfg.Loud {
						loud = "0"
					}
					if s, err := cp.FakeapSet(map[string]string{"loud": loud}); err == nil {
						faCfg = s
					}
					toast = "LOUD " + onOff(faCfg.Loud)
					toastInfo, toastUntil = true, time.Now().Add(4*time.Second)
				case ev.Code == input.KeyR && faSel < len(faPool): // temp remove / restore
					ns := "removed"
					if faPool[faSel].State == "removed" {
						ns = "active"
					}
					_ = cp.PoolSetState(faPool[faSel].SSID, ns)
					loadFakeap()
				case ev.Code == input.KeyB && faSel < len(faPool): // blacklist (pool -> scope)
					_ = cp.PoolBlacklist(faPool[faSel].SSID)
					loadFakeap()
					if faSel >= len(faPool) && faSel > 0 {
						faSel--
					}
					toast, toastInfo, toastUntil = "SSID BLACKLISTED", true, time.Now().Add(4*time.Second)
				case ev.Code == input.KeyA: // add a new SSID to the pool (free text)
					startEdit("Add pool SSID", "", func(s string) {
						if s != "" {
							_ = cp.PoolAdd(s)
							loadFakeap()
						}
					})
				case ev.Code == input.KeyG: // cycle L3 behavior: portal <-> gateway
					nb := "gateway"
					if faCfg.Behavior == "gateway" {
						nb = "portal"
					}
					if s, err := cp.FakeapSet(map[string]string{"behavior": nb}); err == nil {
						faCfg = s
					}
					toast = "MODE " + faCfg.Behavior
					if cpStatus.Mode == "fakeap" {
						toast += " (restart to apply)"
					}
					toastInfo, toastUntil = true, time.Now().Add(5*time.Second)
				case ev.Code == input.KeyT: // toggle SSID-pool rotation
					if s, err := cp.FakeapSet(map[string]string{"rotate_pool": boolStr(!faCfg.RotatePool)}); err == nil {
						faCfg = s
					}
					toast = "ROTATE " + onOff(faCfg.RotatePool)
					if cpStatus.Mode == "fakeap" {
						toast += " (restart to apply)"
					}
					toastInfo, toastUntil = true, time.Now().Add(5*time.Second)
				default:
					continue
				}
			case scrStress:
				switch {
				case ev.Code == input.KeyEsc:
					screen = scrHome
				case up:
					if stSel > 0 {
						stSel--
					}
				case down:
					if stSel < len(stressTests)-1 {
						stSel++
					}
				case ev.Code == input.KeyS: // fire / stop the selected mdk3 test
					if cpStatus.Mode == "stress" {
						go cp.ModeStop("stress")
						toast, toastInfo, toastUntil = "STOPPING STRESS", true, time.Now().Add(5*time.Second)
					} else {
						letter := stressTests[stSel].Letter
						if s, err := cp.StressSet(map[string]string{"test": letter}); err == nil {
							stCfg = s
						}
						go func() {
							if err := cp.ModeStart("stress"); err != nil {
								uploadResult <- "STRESS: " + err.Error()
							}
						}()
						toast, toastInfo, toastUntil = "FIRING "+strings.ToUpper(letter), true, time.Now().Add(6*time.Second)
					}
				default:
					continue
				}
			case scrSettings:
				switch {
				case ev.Code == input.KeyEsc:
					screen = scrHome
				case up:
					setSel = (setSel + ui.SetRows - 1) % ui.SetRows
					setScroll = clampScroll(setSel, setScroll, ui.SetRows, ui.SetVisible)
				case down:
					setSel = (setSel + 1) % ui.SetRows
					setScroll = clampScroll(setSel, setScroll, ui.SetRows, ui.SetVisible)
				case left, right:
					delta := 1
					if left {
						delta = -1
					}
					switch setSel {
					case ui.SetTheme:
						ti = (ti + delta + len(themeOrder)) % len(themeOrder)
					case ui.SetSSID:
						if anyActive(faPool) {
							toast, toastInfo, toastUntil = "AP SSID follows pool top", true, time.Now().Add(4*time.Second)
							break
						}
						faCfg.SSID = cycleSSID(faCfg.SSID, delta)
						if s, err := cp.FakeapSet(map[string]string{"ssid": faCfg.SSID}); err == nil {
							faCfg = s
						}
					case ui.SetChannel:
						ch := faCfg.Channel + delta
						if ch < 1 {
							ch = 1
						}
						if ch > 13 {
							ch = 13
						}
						if s, err := cp.FakeapSet(map[string]string{"channel": fmt.Sprintf("%d", ch)}); err == nil {
							faCfg = s
						}
					case ui.SetLoud:
						if s, err := cp.FakeapSet(map[string]string{"loud": boolStr(!faCfg.Loud)}); err == nil {
							faCfg = s
						}
					}
				case ev.Code == input.KeyEnter:
					switch setSel {
					case ui.SetLoud:
						if s, err := cp.FakeapSet(map[string]string{"loud": boolStr(!faCfg.Loud)}); err == nil {
							faCfg = s
						}
					case ui.SetSSID:
						if anyActive(faPool) {
							toast, toastInfo, toastUntil = "AP SSID follows pool top -- edit the pool", true, time.Now().Add(4*time.Second)
							break
						}
						startEdit("AP SSID", faCfg.SSID, func(s string) {
							if s == "" {
								return
							}
							if c, err := cp.FakeapSet(map[string]string{"ssid": s}); err == nil {
								faCfg = c
							}
						})
					case ui.SetPool:
						loadFakeap() // refresh faPool
						poolSel, poolScroll, screen = 0, 0, scrPoolEdit
					case ui.SetPortal:
						loadPortal()
						pfSel, screen = 0, scrPortal
					case ui.SetScope:
						if sc, err := cp.ScopeGet(); err == nil {
							gateMode = sc.Mode
							if gateMode == "" {
								gateMode = "blacklist"
							}
							gateBroadcast = sc.AllowBroadcast
						}
						gateSel, screen = ui.GateMode, scrScopeGate
					case ui.SetWhitelistSSID:
						openScopeList("Whitelist SSIDs", "Whitelist SSID", "no SSIDs whitelisted",
							trimSSID,
							func(s ctl.Scope) []string { return s.WhitelistSSIDs },
							func(s *ctl.Scope, v []string) { s.WhitelistSSIDs = v })
					case ui.SetBlacklistSSID:
						openScopeList("Blacklist SSIDs", "Blacklist SSID", "no SSIDs blacklisted",
							trimSSID,
							func(s ctl.Scope) []string { return s.BlacklistSSIDs },
							func(s *ctl.Scope, v []string) { s.BlacklistSSIDs = v })
					case ui.SetWhitelistMAC:
						openScopeList("Whitelist MACs", "Whitelist MAC aa:bb:..", "no MACs whitelisted",
							normMAC,
							func(s ctl.Scope) []string { return s.WhitelistMACs },
							func(s *ctl.Scope, v []string) { s.WhitelistMACs = v })
					case ui.SetBlacklistMAC:
						openScopeList("Blacklist MACs", "Blacklist MAC aa:bb:..", "no MACs blacklisted",
							normMAC,
							func(s ctl.Scope) []string { return s.BlacklistMACs },
							func(s *ctl.Scope, v []string) { s.BlacklistMACs = v })
					}
				default:
					continue
				}
			case scrScopeGate:
				switch {
				case ev.Code == input.KeyEsc:
					return // can't bypass to the menu; Esc just exits to launcher
				case up:
					gateSel = (gateSel + ui.GateRows - 1) % ui.GateRows
				case down:
					gateSel = (gateSel + 1) % ui.GateRows
				case left, right:
					switch gateSel {
					case ui.GateMode:
						gateMode = toggleMode(gateMode)
					case ui.GateBroadcast:
						gateBroadcast = !gateBroadcast
					}
				case ev.Code == input.KeyEnter:
					switch gateSel {
					case ui.GateMode:
						gateMode = toggleMode(gateMode)
					case ui.GateBroadcast:
						gateBroadcast = !gateBroadcast
					case ui.GateConfirm:
						// Preserve existing MAC/SSID lists -- the gate only sets the
						// mode + broadcast axis, it must not wipe the blacklist.
						sc, _ := cp.ScopeGet()
						sc.Mode, sc.AllowBroadcast = gateMode, gateBroadcast
						if sc.Clients == nil {
							sc.Clients = []string{}
						}
						if sc.SSIDs == nil {
							sc.SSIDs = []string{}
						}
						err := cp.ScopeSet(sc)
						if err != nil {
							toast, toastInfo = "SCOPE SET FAILED", false
						} else {
							refreshStatus()
							screen, scroll = scrHome, 0
							toast, toastInfo = "SCOPE SAVED", true
						}
						toastUntil = time.Now().Add(5 * time.Second)
					}
				default:
					continue
				}
			case scrListEdit:
				switch {
				case ev.Code == input.KeyEsc:
					screen = leBack
				case up:
					if leData.Sel > 0 {
						leData.Sel--
					}
					if leData.Sel < leScroll {
						leScroll = leData.Sel
					}
				case down:
					if leData.Sel < len(leData.Items)-1 {
						leData.Sel++
					}
					if leData.Sel >= leScroll+ui.LeVisible {
						leScroll = leData.Sel - ui.LeVisible + 1
					}
				case ev.Code == input.KeyA: // add entry (free text)
					startEdit(leAddPrompt, "", func(s string) {
						n := s
						if leNorm != nil {
							n = leNorm(s)
						}
						if n == "" {
							if strings.TrimSpace(s) != "" {
								toast, toastInfo, toastUntil = "INVALID ENTRY", false, time.Now().Add(3*time.Second)
							}
							return
						}
						for _, it := range leData.Items {
							if it == n {
								return // already present
							}
						}
						items := append(append([]string{}, leData.Items...), n)
						if err := leSave(items); err != nil {
							toast, toastInfo, toastUntil = "SAVE FAILED", false, time.Now().Add(4*time.Second)
							return
						}
						leData.Items = items
						refreshStatus()
					})
				case ev.Code == input.KeyR && leData.Sel < len(leData.Items): // remove selected
					items := append(append([]string{}, leData.Items[:leData.Sel]...), leData.Items[leData.Sel+1:]...)
					if err := leSave(items); err != nil {
						toast, toastInfo, toastUntil = "SAVE FAILED", false, time.Now().Add(4*time.Second)
					} else {
						leData.Items = items
						if leData.Sel >= len(items) && leData.Sel > 0 {
							leData.Sel--
						}
						if leScroll > len(items)-ui.LeVisible {
							leScroll = len(items) - ui.LeVisible
						}
						if leScroll < 0 {
							leScroll = 0
						}
						refreshStatus()
						toast, toastInfo, toastUntil = "REMOVED", true, time.Now().Add(3*time.Second)
					}
				default:
					continue
				}
			case scrPoolEdit:
				switch {
				case ev.Code == input.KeyEsc:
					screen, setSel = scrSettings, ui.SetPool
				case up:
					if poolSel > 0 {
						poolSel--
					}
					if poolSel < poolScroll {
						poolScroll = poolSel
					}
				case down:
					if poolSel < len(faPool)-1 {
						poolSel++
					}
					if poolSel >= poolScroll+ui.PeRows {
						poolScroll = poolSel - ui.PeRows + 1
					}
				case ev.Code == input.KeyA: // add a pool SSID (free text)
					startEdit("Add pool SSID", "", func(s string) {
						if s = strings.TrimSpace(s); s != "" {
							_ = cp.PoolAdd(s)
							loadFakeap()
						}
					})
				case ev.Code == input.KeyR && poolSel < len(faPool): // toggle active/removed
					ns := "removed"
					if faPool[poolSel].State == "removed" {
						ns = "active"
					}
					_ = cp.PoolSetState(faPool[poolSel].SSID, ns)
					loadFakeap()
					toast, toastInfo, toastUntil = "POOL "+strings.ToUpper(ns), true, time.Now().Add(3*time.Second)
				case ev.Code == input.KeyB && poolSel < len(faPool): // blacklist (pool -> scope)
					_ = cp.PoolBlacklist(faPool[poolSel].SSID)
					loadFakeap()
					loadScopeCache()
					if poolSel >= len(faPool) && poolSel > 0 {
						poolSel--
					}
					toast, toastInfo, toastUntil = "SSID BLACKLISTED", true, time.Now().Add(4*time.Second)
				default:
					continue
				}
			case scrPortal:
				switch {
				case ev.Code == input.KeyEsc:
					screen, setSel = scrSettings, ui.SetPortal
				case up:
					pfSel = (pfSel + ui.PfRows - 1) % ui.PfRows
				case down:
					pfSel = (pfSel + 1) % ui.PfRows
				case ev.Code == input.KeyEnter:
					set := func(key string) func(string) {
						return func(s string) {
							if p, err := cp.PortalSet(map[string]string{key: s}); err == nil {
								pfCfg = p
							}
						}
					}
					switch pfSel {
					case ui.PfMessage:
						openTextArea("Portal message", pfCfg.Message, scrPortal, set("message"))
					case ui.PfTitle:
						startEdit("Portal title", pfCfg.Title, set("title"))
					case ui.PfHeading:
						startEdit("Portal heading", pfCfg.Heading, set("heading"))
					case ui.PfBG:
						startEdit("BG colour #hex", pfCfg.Theme.BG, set("bg"))
					case ui.PfFG:
						startEdit("FG colour #hex", pfCfg.Theme.FG, set("fg"))
					case ui.PfAccent:
						startEdit("Accent #hex", pfCfg.Theme.Accent, set("accent"))
					}
				default:
					continue
				}
			case scrTextArea:
				switch {
				case ev.Code == input.KeyTab && !ev.Shift: // cycle focus text/Save/Cancel
					taFocus = (taFocus + 1) % 3
				case ev.Code == input.KeyTab && ev.Shift: // literal tab into the text
					if taFocus == ui.TAText {
						ta.Insert('\t')
					}
				case ev.Code == input.KeyEsc:
					screen = taBack // cancel
				case taFocus == ui.TASave && ev.Code == input.KeyEnter:
					if taSave != nil {
						taSave(ta.Text())
					}
					toast, toastInfo, toastUntil = "SAVED", true, time.Now().Add(3*time.Second)
					screen = taBack
				case taFocus == ui.TACancel && ev.Code == input.KeyEnter:
					screen = taBack
				case taFocus == ui.TAText:
					switch {
					case ev.Code == input.KeyEnter:
						ta.Newline()
					case ev.Code == input.KeyBksp:
						ta.Backspace()
					case ev.Code == input.KeyUp:
						ta.Up()
					case ev.Code == input.KeyDown:
						ta.Down()
					case ev.Code == input.KeyLeft:
						ta.Left()
					case ev.Code == input.KeyRight:
						ta.Right()
					default:
						if r := input.Rune(ev.Code, ev.Shift); r != 0 {
							ta.Insert(r)
						}
					}
				default:
					continue
				}
			default: // scrHome
				switch {
				case ev.Code == input.KeyEsc:
					return // hand control back to the launcher
				case up, left:
					selIdx = (selIdx + len(ui.Labels) - 1) % len(ui.Labels)
				case down, right:
					selIdx = (selIdx + 1) % len(ui.Labels)
				case ev.Code == input.KeyEnter:
					switch selIdx {
					case 0: // ALERTS
						screen, scroll = scrAlerts, 0
					case 2: // SCAN -- default to PKT once Kismet is live, else APs
						if kismetUp() {
							scanView = ui.ScanPackets
						} else {
							scanView = ui.ScanAPs
						}
						screen, scroll, scanSel = scrScan, 0, 0
					case 3: // FAKEAP
						loadFakeap()
						screen, scroll, faSel = scrFakeAP, 0, 0
					case 4: // STRESS
						loadStress()
						loadScopeCache()
						screen = scrStress
					case 6: // SETTINGS
						loadFakeap() // settings edits the FakeAP config too
						loadScopeCache()
						screen, setSel, setScroll = scrSettings, 0, 0
					default:
						continue // SCRIPTS (1) + WIDS (5) not built yet
					}
				case ev.Code == input.KeyT:
					ti = (ti + 1) % len(themeOrder)
				default:
					continue
				}
			}
			draw()
		case <-poll.C:
			refreshStatus()
			// Fail-closed: if the scope is ever unconfigured, force the gate.
			if cpOK && !cpStatus.Scope.Configured && screen != scrScopeGate {
				screen, gateSel = scrScopeGate, ui.GateMode
			}
			if na := ingest(tailer.Poll()); na != "" {
				switch screen {
				case scrAlerts:
					scroll = 0 // jump to newest
				case scrScan:
					// stay put
				default:
					toast, toastInfo = na, false
					toastUntil = time.Now().Add(6 * time.Second)
				}
			}
			draw()
		case <-anim.C:
			if screen == scrScan {
				draw() // animate the sweep
			}
		case msg := <-uploadResult:
			toast, toastInfo = msg, true
			toastUntil = time.Now().Add(8 * time.Second)
			draw()
		}
	}
}

func toRows(a []feed.Alert) []ui.AlertRow {
	rows := make([]ui.AlertRow, len(a))
	for i, al := range a {
		rows[i] = ui.AlertRow{
			Time: time.Unix(int64(al.TS), 0).Format("15:04:05"),
			Sev:  al.Sev,
			Msg:  al.Msg,
			Kind: al.Kind,
		}
	}
	return rows
}

// apRows builds the APs list from the Kismet device table (type == AP),
// strongest (least-negative dBm) first. No NetworkManager -- Kismet is the only
// source, so with the scan off there are simply no APs.
func apRows(m map[string]feed.Device) []ui.APRow {
	var list []feed.Device
	for _, d := range m {
		if d.DType == "AP" {
			list = append(list, d)
		}
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].Sig != list[j].Sig {
			return list[i].Sig > list[j].Sig // -34 beats -61
		}
		return list[i].Name < list[j].Name
	})
	rows := make([]ui.APRow, len(list))
	for i, d := range list {
		rows[i] = ui.APRow{SSID: d.Name, BSSID: d.MAC, Sig: d.Sig, Channel: d.Chan}
	}
	return rows
}

// toggleMode flips the scope-gate policy between the two valid values.
func toggleMode(m string) string {
	if m == "whitelist" {
		return "blacklist"
	}
	return "whitelist"
}

func onOff(b bool) string {
	if b {
		return "ON"
	}
	return "OFF"
}

func boolStr(b bool) string {
	if b {
		return "1"
	}
	return "0"
}

// truncateStr caps a string for a toast label.
func truncateStr(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}

// scanRowCount is the number of selectable rows in the current scan view.
func scanRowCount(view int, devices map[string]feed.Device) int {
	switch view {
	case ui.ScanAPs:
		return len(apRows(devices))
	case ui.ScanDevices:
		return len(devRows(devices))
	}
	return 0
}

// trimSSID / normMAC validate a list-editor entry (return "" to reject).
func trimSSID(s string) string { return strings.TrimSpace(s) }

var macReLCD = regexp.MustCompile(`^([0-9a-f]{2}:){5}[0-9a-f]{2}$`)

func normMAC(m string) string {
	m = strings.ReplaceAll(strings.ToLower(strings.TrimSpace(m)), "-", ":")
	if macReLCD.MatchString(m) {
		return m
	}
	return ""
}

// anyActive reports whether the pool has a non-removed entry (so the primary
// SSID is pool-derived and the AP SSID setting row is read-only).
func anyActive(p []ctl.PoolEntry) bool {
	for _, e := range p {
		if e.State != "removed" {
			return true
		}
	}
	return false
}

// clampScroll keeps the selected row inside a viewport of `visible` rows.
func clampScroll(sel, scroll, total, visible int) int {
	if sel < scroll {
		return sel
	}
	if sel >= scroll+visible {
		return sel - visible + 1
	}
	return scroll
}

// effSSID is the SSID the AP will actually beacon: the daemon-resolved primary
// (top-of-pool, else stored, else default), falling back to the raw setting.
func effSSID(f ctl.FakeAP) string {
	if f.PrimarySSID != "" {
		return f.PrimarySSID
	}
	return f.SSID
}

// helpFor returns the title + hotkey hints for the 'h' context-help overlay on a
// given screen. Screens keep a one-line footer and defer the full key list here.
func helpFor(screen int, fakeapRunning bool) (string, []ui.Hint) {
	h := func(key, action string) ui.Hint { return ui.Hint{Key: key, Action: action} }
	switch screen {
	case scrFakeAP:
		sKey := "start FakeAP"
		if fakeapRunning {
			sKey = "stop FakeAP"
		}
		return "FakeAP keys", []ui.Hint{
			h("F / X", "select pool SSID"),
			h("S", sKey),
			h("L", "loud / KARMA on-off"),
			h("R", "remove / restore SSID"),
			h("B", "blacklist SSID (no undo)"),
			h("A", "add pool SSID"),
			h("G", "behavior portal / gateway"),
			h("T", "rotate pool on-off"),
			h("Esc", "back"),
		}
	case scrSettings:
		return "Settings keys", []ui.Hint{
			h("F / X", "move row"),
			h("Z / C", "change value"),
			h("Enter", "edit / open"),
			h("Esc", "back"),
		}
	case scrScan:
		return "Scan keys", []ui.Hint{
			h("Z / C", "switch tab"),
			h("F / X", "select row"),
			h("w / b", "SSID -> white / black"),
			h("W / B", "MAC -> white / black"),
			h("S", "start / stop scan"),
			h("Esc", "back"),
		}
	case scrAlerts:
		return "Alerts keys", []ui.Hint{
			h("F / X", "scroll"),
			h("Esc", "back"),
		}
	case scrScopeGate:
		return "Scope gate keys", []ui.Hint{
			h("F / X", "move row"),
			h("Z / C", "change"),
			h("Enter", "confirm"),
		}
	case scrListEdit:
		return "List editor keys", []ui.Hint{
			h("F / X", "select entry"),
			h("A", "add entry"),
			h("R", "remove selected (no undo)"),
			h("Esc", "back"),
		}
	case scrStress:
		return "Stress keys", []ui.Hint{
			h("F / X", "select mdk3 test"),
			h("S", "fire / stop (live RF!)"),
			h("Esc", "back"),
		}
	case scrPoolEdit:
		return "SSID Pool keys", []ui.Hint{
			h("F / X", "select SSID"),
			h("A", "add SSID"),
			h("R", "active / removed"),
			h("B", "blacklist (-> scope)"),
			h("Esc", "back"),
		}
	case scrPortal:
		return "Portal page keys", []ui.Hint{
			h("F / X", "select field"),
			h("Enter", "edit field"),
			h("Esc", "back"),
		}
	case scrTextArea:
		return "Editor keys", []ui.Hint{
			h("Tab", "focus text / Save / Cancel"),
			h("Shift+Tab", "insert a tab"),
			h("Fn+F/Z/X/C", "move cursor"),
			h("Enter", "newline / activate"),
			h("Bksp", "delete"),
			h("Esc", "cancel"),
		}
	default:
		return "Keys", []ui.Hint{
			h("F/Z/X/C", "navigate"),
			h("Enter", "open tile"),
			h("h", "help on any screen"),
		}
	}
}

// cycleSSID steps through the FakeAP SSID presets from the current value.
func cycleSSID(cur string, delta int) string {
	idx := 0
	for i, s := range ssidPresets {
		if s == cur {
			idx = i
			break
		}
	}
	idx = (idx + delta + len(ssidPresets)) % len(ssidPresets)
	return ssidPresets[idx]
}

// ifaceOf returns the one attack-radio interface czananasd reports.
func ifaceOf(s ctl.Status) string {
	for k := range s.Radios {
		return k
	}
	return ""
}

func devRows(m map[string]feed.Device) []ui.DevRow {
	list := make([]feed.Device, 0, len(m))
	for _, d := range m {
		list = append(list, d)
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].TS != list[j].TS {
			return list[i].TS > list[j].TS // most recently seen first
		}
		return list[i].Pkts > list[j].Pkts
	})
	rows := make([]ui.DevRow, len(list))
	for i, d := range list {
		rows[i] = ui.DevRow{Type: d.DType, Name: d.Name, MAC: d.MAC, Chan: d.Chan, Sig: d.Sig, Pkts: d.Pkts}
	}
	return rows
}

func kismetLogDir() string {
	if h := os.Getenv("HOME"); h != "" {
		return filepath.Join(h, "kismet-logs")
	}
	return "/home/kali/kismet-logs"
}

type fileInfo struct {
	path  string
	size  int64
	mtime time.Time
}

func statGlob(pattern string) []fileInfo {
	paths, _ := filepath.Glob(pattern)
	out := make([]fileInfo, 0, len(paths))
	for _, p := range paths {
		fi, err := os.Stat(p)
		if err != nil {
			continue
		}
		out = append(out, fileInfo{p, fi.Size(), fi.ModTime()})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].mtime.After(out[j].mtime) })
	return out
}

// wigleLogRows reads the kismet-logs folders (the pipeline state machine) and
// merges in WiGLE's per-upload status: root *.kismet = NEW (newest = LIVE while
// scanning), root *.csv = READY, uploaded/*.csv = W/P/D/E (from the feed).
func wigleLogRows(scanning bool, tx []feed.WigleTx) []ui.WigleRow {
	dir := kismetLogDir()
	const maxTotal = 10
	var rows []ui.WigleRow
	shown := map[string]bool{} // WiGLE filenames already represented by a local file
	for i, f := range statGlob(filepath.Join(dir, "*.kismet")) {
		st := "NEW"
		if scanning && i == 0 {
			st = "LIVE"
		}
		rows = append(rows, ui.WigleRow{Name: filepath.Base(f.path), State: st, MB: int(f.size >> 20)})
	}
	for n, f := range statGlob(filepath.Join(dir, "nogps", "*.kismet")) {
		if n >= 6 {
			break
		}
		rows = append(rows, ui.WigleRow{Name: filepath.Base(f.path), State: "NOGPS", MB: int(f.size >> 20)})
	}
	for _, f := range statGlob(filepath.Join(dir, "*.csv")) {
		rows = append(rows, ui.WigleRow{Name: filepath.Base(f.path), State: "READY", MB: int(f.size >> 20)})
	}
	for _, f := range statGlob(filepath.Join(dir, "uploaded", "*.csv")) {
		base := filepath.Base(f.path)
		r := ui.WigleRow{Name: base, State: "UP"}
		for _, t := range tx {
			if t.File != "" && strings.Contains(t.File, base) {
				r.State, r.Gps, r.Pct, r.Wait = t.Status, t.Gps, t.Pct, t.Wait
				shown[t.File] = true
				break
			}
		}
		rows = append(rows, r)
	}
	// Round out with recent WiGLE history not present locally -- uploads whose
	// CSVs were deleted, or done before the folder pipeline existed. tx is
	// newest-first, so this surfaces the latest done/queued ones.
	for _, t := range tx {
		if len(rows) >= maxTotal {
			break
		}
		if t.File == "" || shown[t.File] {
			continue
		}
		rows = append(rows, ui.WigleRow{Name: t.File, State: t.Status, Gps: t.Gps, Pct: t.Pct, Wait: t.Wait})
	}
	return rows
}

// refreshWigle forces an immediate WiGLE poll by restarting the adapter (it
// re-polls on start). Polkit-scoped to that unit; also re-reads wigle.env.
func refreshWigle() {
	go func() {
		_ = exec.Command("systemctl", "restart", "wigle-adapter.service").Run()
	}()
}

// uploadWigle runs the convert+upload helper in the background and sends its
// one-line result to ch (read by the main loop, so no race with drawing).
func uploadWigle(ch chan<- string) {
	go func() {
		out, err := exec.Command("/usr/local/bin/czananas-wigle-upload").Output()
		msg := strings.TrimSpace(string(out))
		if msg == "" {
			if err != nil {
				msg = "UPLOAD FAILED"
			} else {
				msg = "UPLOAD DONE"
			}
		}
		ch <- msg
	}()
}

func chanRows(cs []feed.PktChan) []ui.PktChanRow {
	rows := make([]ui.PktChanRow, len(cs))
	for i, c := range cs {
		rows[i] = ui.PktChanRow{Ch: c.Ch, Pkts: c.Pkts}
	}
	return rows
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func themeIndex(name string) int {
	for i, n := range themeOrder {
		if n == name {
			return i
		}
	}
	return 0
}

func writePNG(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}
