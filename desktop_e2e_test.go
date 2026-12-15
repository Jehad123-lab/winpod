//go:build windows

package main

import (
	"bytes"
	"encoding/base64"
	"image/jpeg"
	"os"
	"testing"
)

// TestLiveDesktopScreenshot exercises the real screen-capture path end to
// end against the machine's actual desktop: capture, JPEG structure,
// dimensions consistent with the reported metadata, and - most
// importantly - real pixel content. A broken capture path (wrong session,
// blank desktop) yields a flat black or solid frame, which the distinct-
// color check catches; a size check cannot, since flat frames compress to
// nearly the same size as a sparse real desktop.
//
// Skipped unless WINPOD_DESKTOP_E2E=1: it needs a real interactive
// desktop, so it only runs in CI on desktop-enabled Windows runners.
// The capture is written to screenshot-e2e.jpg in the package directory
// so CI can upload it as visual evidence.
func TestLiveDesktopScreenshot(t *testing.T) {
	if os.Getenv("WINPOD_DESKTOP_E2E") != "1" {
		t.Skip("WINPOD_DESKTOP_E2E not set; needs a real interactive desktop")
	}
	shot, err := platformScreenshot(1280, 75)
	if err != nil {
		t.Fatalf("platformScreenshot: %v", err)
	}
	encoded, _ := shot["base64"].(string)
	if encoded == "" {
		t.Fatalf("no base64 payload in result: %v", keysOf(shot))
	}
	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		t.Fatalf("base64 payload does not decode: %v", err)
	}
	// Write the artifact first so it survives a validation failure for
	// debugging.
	if err := os.WriteFile("screenshot-e2e.jpg", raw, 0o644); err != nil {
		t.Fatalf("write artifact: %v", err)
	}
	img, err := jpeg.Decode(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("payload is not a decodable JPEG: %v", err)
	}
	b := img.Bounds()
	if b.Dx() < 100 || b.Dy() < 100 {
		t.Fatalf("degenerate capture dimensions %dx%d", b.Dx(), b.Dy())
	}
	if w, _ := shot["image_width"].(int); w != b.Dx() {
		t.Fatalf("JPEG width %d does not match reported image_width %d", b.Dx(), w)
	}
	if h, _ := shot["image_height"].(int); h != b.Dy() {
		t.Fatalf("JPEG height %d does not match reported image_height %d", b.Dy(), h)
	}
	// Count distinct colors over a coarse pixel grid. A real desktop -
	// wallpaper, taskbar, icons, clock text - yields far more than the
	// threshold; a flat capture yields one or two.
	seen := map[uint32]bool{}
	for x := b.Min.X; x < b.Max.X; x += 5 {
		for y := b.Min.Y; y < b.Max.Y; y += 5 {
			r, g, bl, _ := img.At(x, y).RGBA()
			seen[((r>>8)&0xFF)<<16|((g>>8)&0xFF)<<8|((bl>>8)&0xFF)] = true
		}
	}
	if len(seen) < 16 {
		t.Fatalf("capture looks flat: only %d distinct sampled colors in %dx%d (broken or blank session capture)", len(seen), b.Dx(), b.Dy())
	}
	t.Logf("capture valid: %dx%d JPEG, %d distinct sampled colors, %d bytes", b.Dx(), b.Dy(), len(seen), len(raw))
}

func keysOf(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}
