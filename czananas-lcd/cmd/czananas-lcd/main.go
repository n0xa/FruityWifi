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
	"czananas-lcd/internal/input"
	"czananas-lcd/internal/sysinfo"
	"czananas-lcd/internal/ui"
)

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

	selIdx := *sel
	draw := func() {
		b := sysinfo.Battery()
		bar := ui.Bar{Clock: sysinfo.Clock(), Batt: b.Percent, BattOK: b.Present, Charging: b.Charging}
		panel.Blit(ui.Home(ui.Themes[themeOrder[ti]], selIdx, bar))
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
	// Refresh the clock/battery periodically even without a keypress.
	tick := time.NewTicker(10 * time.Second)
	defer tick.Stop()

	for {
		select {
		case ev, ok := <-keys:
			if !ok {
				return // device closed
			}
			switch ev.Code {
			case input.KeyEsc:
				return // hand control back to the launcher
			// Arrows come from Fn+F/Z/X/C on the Cardputer; A/D/W/S also move.
			case input.KeyLeft, input.KeyUp, input.KeyA, input.KeyW:
				selIdx = (selIdx + 4) % 5
			case input.KeyRight, input.KeyDown, input.KeyD, input.KeyS:
				selIdx = (selIdx + 1) % 5
			case input.KeyT:
				ti = (ti + 1) % len(themeOrder) // preview skins on glass
			default:
				continue // Enter/Tab reserved for screens + field nav
			}
			draw()
		case <-tick.C:
			draw()
		}
	}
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
