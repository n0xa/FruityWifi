// Package input is a pure-Go (no cgo) evdev keyboard reader for the Cardputer
// Zero's onboard keyboard (a tca8418 i2c matrix, exposed as /dev/input/event3
// with a stable /dev/input/cardputer-zero-internal symlink). The desktop user
// is in the "input" group, so this needs no privilege.
//
// The base keys emit the standard Linux keycodes below; only the Fn-symbol
// layer is remapped by the console keymap, which does not affect evdev.
package input

import (
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// evdev event type we care about.
const evKey = 0x01

// Linux input-event-codes.h keycodes. The Cardputer Zero's directional cluster
// is F/Z/X/C = Up/Left/Down/Right (plain keys), and Fn+F/Z/X/C emit the arrow
// keycodes -- we accept both, and leave F/Z/X/C unbound for any other use.
const (
	KeyEsc   = 1
	KeyBksp  = 14
	KeyTab   = 15
	KeyR     = 19
	KeyT     = 20
	KeyU     = 22
	KeyP     = 25
	KeyL     = 38
	KeyB     = 48
	KeyEnter = 28
	KeyS     = 31
	KeyF     = 33 // Up
	KeyZ     = 44 // Left
	KeyX     = 45 // Down
	KeyC     = 46 // Right
	KeyGrave = 41
	KeyComma = 51
	KeySpace = 57
	KeyUp    = 103
	KeyLeft  = 105
	KeyRight = 106
	KeyDown  = 108
)

// Event is a key press or auto-repeat (releases are dropped).
type Event struct {
	Code uint16
}

// Reader streams key events from the keyboard device.
type Reader struct {
	f *os.File
}

// Open finds and opens the Cardputer keyboard. Returns an error (not a panic)
// so the caller can degrade gracefully when there is no keyboard.
func Open() (*Reader, error) {
	dev, err := findKbd()
	if err != nil {
		return nil, err
	}
	f, err := os.Open(dev)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", dev, err)
	}
	return &Reader{f: f}, nil
}

// Events returns a channel of key presses (and auto-repeats). The channel
// closes when the device is closed or errors. keylog, when non-nil, receives
// every keycode seen -- used by the -keylog discovery mode.
func (r *Reader) Events(keylog func(code uint16)) <-chan Event {
	ch := make(chan Event, 16)
	go func() {
		defer close(ch)
		// input_event on arm64: timeval(16) + type(2) + code(2) + value(4) = 24.
		buf := make([]byte, 24)
		for {
			if _, err := io.ReadFull(r.f, buf); err != nil {
				return
			}
			typ := binary.LittleEndian.Uint16(buf[16:18])
			code := binary.LittleEndian.Uint16(buf[18:20])
			val := int32(binary.LittleEndian.Uint32(buf[20:24]))
			if typ != evKey || val == 0 { // 0 == release
				continue
			}
			if keylog != nil {
				keylog(code)
			}
			ch <- Event{Code: code}
		}
	}()
	return ch
}

// Close closes the device, which also ends the Events stream.
func (r *Reader) Close() error {
	if r.f != nil {
		return r.f.Close()
	}
	return nil
}

// findKbd prefers the stable symlinks, then matches the tca8418 by name.
func findKbd() (string, error) {
	for _, p := range []string{
		"/dev/input/cardputer-zero-internal",
		"/dev/input/by-path/platform-3f804000.i2c-event",
	} {
		if _, err := os.Stat(p); err == nil {
			return p, nil
		}
	}
	nodes, _ := filepath.Glob("/sys/class/input/event*")
	for _, n := range nodes {
		name := readTrim(filepath.Join(n, "device/name"))
		if strings.Contains(strings.ToLower(name), "tca8418") {
			return "/dev/input/" + filepath.Base(n), nil
		}
	}
	return "", fmt.Errorf("keyboard device not found")
}

func readTrim(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}
