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
	"os"
	"time"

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
)

const maxAlerts = 200

// themeOrder is the cycle order for the theme key.
var themeOrder = []string{"synthwave", "terminal", "nightcity", "holo"}

func main() {
	theme := flag.String("theme", "synthwave", "skin: synthwave|terminal|nightcity|holo")
	sel := flag.Int("sel", 0, "selected tile 0..4 (Alerts,Scripts,Network,Wireless,Settings)")
	pngOut := flag.String("png", "", "render one home frame to this PNG and exit")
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
		if err := writePNG(*pngOut, ui.Home(t, *sel, preview)); err != nil {
			fmt.Fprintln(os.Stderr, "png:", err)
			os.Exit(1)
		}
		fmt.Printf("wrote %s (%s, sel=%d)\n", *pngOut, t.Name, *sel)
		return
	}

	panel, err := fb.Open()
	if err != nil {
		fmt.Fprintf(os.Stderr, "framebuffer unavailable (%v) -- headless; use -png to preview\n", err)
		return
	}
	defer panel.Close()

	// Event feed: backfill recent alerts, then poll for new ones.
	tailer, alerts := feed.Open(feed.DefaultPath, maxAlerts)
	reverse(alerts) // newest-first

	selIdx := *sel
	screen := scrHome
	scroll := 0
	var toast string
	var toastUntil time.Time

	draw := func() {
		b := sysinfo.Battery()
		bar := ui.Bar{Clock: sysinfo.Clock(), Batt: b.Percent, BattOK: b.Present, Charging: b.Charging}
		t := ui.Themes[themeOrder[ti]]
		var frame *image.RGBA
		switch screen {
		case scrAlerts:
			frame = ui.Alerts(t, bar, toRows(alerts), scroll)
		default:
			frame = ui.Home(t, selIdx, bar)
			if toast != "" && time.Now().Before(toastUntil) {
				ui.DrawToast(frame, t, toast)
			}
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
	tick := time.NewTicker(1 * time.Second) // poll feed + refresh clock/battery
	defer tick.Stop()

	for {
		select {
		case ev, ok := <-keys:
			if !ok {
				return // device closed
			}
			up := ev.Code == input.KeyF || ev.Code == input.KeyZ || ev.Code == input.KeyUp || ev.Code == input.KeyLeft
			down := ev.Code == input.KeyX || ev.Code == input.KeyC || ev.Code == input.KeyDown || ev.Code == input.KeyRight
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
			default: // scrHome
				switch {
				case ev.Code == input.KeyEsc:
					return // hand control back to the launcher
				case up:
					selIdx = (selIdx + 4) % 5
				case down:
					selIdx = (selIdx + 1) % 5
				case ev.Code == input.KeyEnter:
					if selIdx == 0 { // ALERTS
						screen, scroll = scrAlerts, 0
					} else {
						continue // other screens come next
					}
				case ev.Code == input.KeyT:
					ti = (ti + 1) % len(themeOrder)
				default:
					continue
				}
			}
			draw()
		case <-tick.C:
			if nw := tailer.Poll(); len(nw) > 0 {
				reverse(nw)
				alerts = append(nw, alerts...) // newest-first
				if len(alerts) > maxAlerts {
					alerts = alerts[:maxAlerts]
				}
				if screen != scrAlerts {
					toast = nw[0].Msg
					toastUntil = time.Now().Add(6 * time.Second)
				} else {
					scroll = 0 // jump to newest
				}
			}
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

func reverse(a []feed.Alert) {
	for i, j := 0, len(a)-1; i < j; i, j = i+1, j-1 {
		a[i], a[j] = a[j], a[i]
	}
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
