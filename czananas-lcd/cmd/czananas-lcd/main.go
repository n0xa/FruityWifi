// czananas-lcd renders the CZAnanas on-screen UI to the Cardputer Zero's panel.
// First increment: a static hex-menu home screen (docs/DESIGN-czananas.md §5.5).
// Input, the event-feed alert sink, and backend control come next.
package main

import (
	"flag"
	"fmt"
	"image/png"
	"os"

	"czananas-lcd/internal/fb"
	"czananas-lcd/internal/ui"
)

func main() {
	theme := flag.String("theme", "synthwave", "skin: synthwave|terminal|nightcity|holo")
	sel := flag.Int("sel", 0, "selected tile 0..4 (Alerts,Scripts,Network,Wireless,Settings)")
	pngOut := flag.String("png", "", "also write the frame to this PNG (for headless preview)")
	flag.Parse()

	t, ok := ui.Themes[*theme]
	if !ok {
		fmt.Fprintf(os.Stderr, "unknown theme %q\n", *theme)
		os.Exit(2)
	}

	frame := ui.Home(t, *sel)

	if *pngOut != "" {
		f, err := os.Create(*pngOut)
		if err != nil {
			fmt.Fprintln(os.Stderr, "png:", err)
			os.Exit(1)
		}
		if err := png.Encode(f, frame); err != nil {
			fmt.Fprintln(os.Stderr, "png encode:", err)
		}
		f.Close()
		fmt.Printf("wrote %s (%s, sel=%d)\n", *pngOut, t.Name, *sel)
	}

	panel, err := fb.Open()
	if err != nil {
		fmt.Fprintf(os.Stderr, "framebuffer unavailable (%v) -- headless; use -png to preview\n", err)
		return
	}
	defer panel.Close()
	panel.Blit(frame)
	fmt.Printf("blitted %s (%dx%d) sel=%d\n", t.Name, panel.W, panel.H, *sel)
}
