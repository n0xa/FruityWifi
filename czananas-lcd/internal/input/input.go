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
	KeyW     = 17
	KeyR     = 19
	KeyT     = 20
	KeyU     = 22
	KeyP     = 25
	KeyL     = 38
	KeyB     = 48
	KeyEnter = 28
	KeyS     = 31
	KeyG     = 34
	KeyH     = 35
	KeyF     = 33 // Up
	KeyZ     = 44 // Left
	KeyX     = 45 // Down
	KeyC     = 46 // Right
	KeyA     = 30
	KeyGrave = 41
	KeyComma = 51
	KeySpace = 57
	KeyUp    = 103
	KeyLeft  = 105
	KeyRight = 106
	KeyDown  = 108

	keyLeftShift  = 42
	keyRightShift = 54
	keySym        = 383 // the CZ "sym" modifier emits this; it carries no char
)

// Event is a key press or auto-repeat (releases are dropped). Shift reflects
// whether a shift key was held at the time, so text entry can map case/symbols.
type Event struct {
	Code  uint16
	Shift bool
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
		shift := false
		for {
			if _, err := io.ReadFull(r.f, buf); err != nil {
				return
			}
			typ := binary.LittleEndian.Uint16(buf[16:18])
			code := binary.LittleEndian.Uint16(buf[18:20])
			val := int32(binary.LittleEndian.Uint32(buf[20:24]))
			if typ != evKey {
				continue
			}
			if code == keyLeftShift || code == keyRightShift {
				shift = val != 0 // down/repeat = held, release = up
				continue
			}
			if code == keySym {
				continue // modifier only; the symbol comes on the next key
			}
			if val == 0 { // release
				continue
			}
			if keylog != nil {
				keylog(code)
			}
			ch <- Event{Code: code, Shift: shift}
		}
	}()
	return ch
}

// US-layout keycode -> rune, base and shifted. Printable keys only; everything
// else (arrows, Esc, Enter, Bksp, Fn layer) returns 0 from Rune.
// baseMap is the CZ base layer: numbers, letters, space. The CZ has NO dedicated
// punctuation keys -- punctuation is the Sym layer (symCodes) -- so the US punct
// codes (26,27,39,40,41,43,51,52,53) are deliberately absent: the only thing that
// emits them here is Sym+number, which should therefore produce nothing.
var baseMap = map[uint16]rune{
	2: '1', 3: '2', 4: '3', 5: '4', 6: '5', 7: '6', 8: '7', 9: '8', 10: '9', 11: '0',
	16: 'q', 17: 'w', 18: 'e', 19: 'r', 20: 't', 21: 'y', 22: 'u', 23: 'i', 24: 'o', 25: 'p',
	30: 'a', 31: 's', 32: 'd', 33: 'f', 34: 'g', 35: 'h', 36: 'j', 37: 'k', 38: 'l',
	44: 'z', 45: 'x', 46: 'c', 47: 'v', 48: 'b', 49: 'n', 50: 'm', 57: ' ',
}

var shiftMap = map[uint16]rune{
	2: '!', 3: '@', 4: '#', 5: '$', 6: '%', 7: '^', 8: '&', 9: '*', 10: '(', 11: ')', 12: '_', 13: '+',
	16: 'Q', 17: 'W', 18: 'E', 19: 'R', 20: 'T', 21: 'Y', 22: 'U', 23: 'I', 24: 'O', 25: 'P', 26: '{', 27: '}',
	30: 'A', 31: 'S', 32: 'D', 33: 'F', 34: 'G', 35: 'H', 36: 'J', 37: 'K', 38: 'L', 39: ':', 40: '"', 41: '~', 43: '|',
	44: 'Z', 45: 'X', 46: 'C', 47: 'V', 48: 'B', 49: 'N', 50: 'M', 51: '<', 52: '>', 53: '?', 57: ' ',
}

// symCodes is THIS Cardputer Zero's Sym-layer table, captured on-device: Sym +
// a letter key emits a unique code (55, 69..93; no shift) that maps to the symbol
// printed on that key. These do NOT collide with the base alnum codes (2..53),
// so resolving them first is unambiguous. Without this, ':' (MACs) and '<>/="'
// (raw-HTML editing) never resolve. (Sym + a number emits a stray base-punct code
// instead -- see the trimmed baseMap below -- so it now yields nothing, not a
// wrong symbol.)
var symCodes = map[uint16]rune{
	55: '~', 69: '`', 70: '_', 71: '-', 72: '+', 73: '=', // Q W E R T Y
	74: '[', 75: ']', 76: '{', 77: '}', // U I O P
	79: ';', 80: ':', 81: '\'', 82: '"', 83: '<', 85: '>', 86: '\\', 89: '|', // A S D G H J K L
	90: ',', 91: '.', 92: '/', 93: '?', // V B N M
}

// Rune maps a keycode (+ shift) to its printable character, or 0 if the key is
// not a printable character (so callers skip it in text entry). Sym-layer symbol
// codes are resolved first (they come pre-banked, so shift does not apply).
func Rune(code uint16, shift bool) rune {
	if r, ok := symCodes[code]; ok {
		return r
	}
	if shift {
		if r, ok := shiftMap[code]; ok {
			return r
		}
	}
	return baseMap[code]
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
