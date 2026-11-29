// Package fb is a pure-Go (no cgo) Linux framebuffer blitter for the Cardputer
// Zero's onboard panel. The panel is a real fbdev device (RGB565, 320x170) that
// reports its driver name as "panel-mipi-dbid"; a stable /dev/fb_lcd symlink
// points at it. The desktop user is in the "video" group, so this needs no
// privilege.
package fb

import (
	"fmt"
	"image"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

// FB is an mmap'd framebuffer ready to receive RGBA frames.
type FB struct {
	f      *os.File
	mem    []byte
	W, H   int
	stride int // bytes per row
}

// Open finds and mmaps the onboard panel. Returns an error (not a panic) so the
// caller can run headless -- e.g. only dumping a PNG -- on a dev box.
func Open() (*FB, error) {
	dev, sysfs, err := findDevice()
	if err != nil {
		return nil, err
	}
	w, h, stride, err := geometry(sysfs)
	if err != nil {
		return nil, err
	}
	f, err := os.OpenFile(dev, os.O_RDWR, 0)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", dev, err)
	}
	mem, err := syscall.Mmap(int(f.Fd()), 0, stride*h,
		syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_SHARED)
	if err != nil {
		f.Close()
		return nil, fmt.Errorf("mmap %s: %w", dev, err)
	}
	return &FB{f: f, mem: mem, W: w, H: h, stride: stride}, nil
}

// Blit converts an RGBA frame to RGB565 and writes it to the panel. The frame
// is expected to be panel-sized; anything larger is clipped.
func (fb *FB) Blit(img *image.RGBA) {
	w, h := fb.W, fb.H
	if img.Rect.Dx() < w {
		w = img.Rect.Dx()
	}
	if img.Rect.Dy() < h {
		h = img.Rect.Dy()
	}
	for y := 0; y < h; y++ {
		src := img.PixOffset(img.Rect.Min.X, img.Rect.Min.Y+y)
		dst := y * fb.stride
		for x := 0; x < w; x++ {
			r := img.Pix[src]
			g := img.Pix[src+1]
			b := img.Pix[src+2]
			// RGB565: r5<<11 | g6<<5 | b5, little-endian.
			v := (uint16(r>>3) << 11) | (uint16(g>>2) << 5) | uint16(b>>3)
			fb.mem[dst] = byte(v)
			fb.mem[dst+1] = byte(v >> 8)
			src += 4
			dst += 2
		}
	}
}

// Close unmaps and closes the device.
func (fb *FB) Close() error {
	if fb.mem != nil {
		syscall.Munmap(fb.mem)
		fb.mem = nil
	}
	if fb.f != nil {
		return fb.f.Close()
	}
	return nil
}

// findDevice prefers the stable /dev/fb_lcd symlink, then a panel match by
// driver name, then any 320x170 fb, then /dev/fb0.
func findDevice() (dev, sysfs string, err error) {
	if target, e := os.Readlink("/dev/fb_lcd"); e == nil {
		name := filepath.Base(target) // e.g. "fb0"
		return "/dev/fb_lcd", "/sys/class/graphics/" + name, nil
	}
	nodes, _ := filepath.Glob("/sys/class/graphics/fb[0-9]*")
	for _, n := range nodes {
		name := readTrim(n + "/name")
		if strings.Contains(name, "panel-mipi") || strings.Contains(name, "st7789") {
			return "/dev/" + filepath.Base(n), n, nil
		}
	}
	for _, n := range nodes {
		if readTrim(n+"/virtual_size") == "320,170" {
			return "/dev/" + filepath.Base(n), n, nil
		}
	}
	if _, e := os.Stat("/dev/fb0"); e == nil {
		return "/dev/fb0", "/sys/class/graphics/fb0", nil
	}
	return "", "", fmt.Errorf("no framebuffer panel found")
}

func geometry(sysfs string) (w, h, stride int, err error) {
	vs := strings.Split(readTrim(sysfs+"/virtual_size"), ",")
	if len(vs) != 2 {
		return 0, 0, 0, fmt.Errorf("bad virtual_size in %s", sysfs)
	}
	w, _ = strconv.Atoi(strings.TrimSpace(vs[0]))
	h, _ = strconv.Atoi(strings.TrimSpace(vs[1]))
	stride, _ = strconv.Atoi(readTrim(sysfs + "/stride"))
	if stride == 0 {
		stride = w * 2 // RGB565 fallback
	}
	if w == 0 || h == 0 {
		return 0, 0, 0, fmt.Errorf("zero geometry in %s", sysfs)
	}
	return w, h, stride, nil
}

func readTrim(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}
