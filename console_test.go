package main

import (
	"bytes"
	"strings"
	"sync"
	"testing"
)

// captureProcessOut diverts emit/log output into a buffer for the duration of
// a test. Console output is the whole user interface here, so tests assert on
// what the owner would see.
func captureProcessOut(t *testing.T) *bytes.Buffer {
	t.Helper()
	buf := &bytes.Buffer{}
	processOut.mu.Lock()
	old := processOut.w
	processOut.w = buf
	processOut.mu.Unlock()
	t.Cleanup(func() {
		processOut.mu.Lock()
		processOut.w = old
		processOut.mu.Unlock()
	})
	return buf
}

func TestReadyBannerDoesNotPrintHiddenCode(t *testing.T) {
	buf := captureProcessOut(t)
	app := newApp(t.TempDir())
	app.rotatePairingCode("test")
	code, err := app.currentPairingCode()
	if err != nil {
		t.Fatal(err)
	}
	app.publicBase = "https://winpod.example.ts.net"

	consolePairingVisible.Store(true)
	app.printReadyBanner()
	if !strings.Contains(buf.String(), "Pairing code: "+code[:3]) {
		t.Errorf("visible code missing from banner:\n%s", buf.String())
	}

	// After a successful wipe the banner must only print the hint. Printing the
	// code here is what re-exposed it with the capture guard disabled.
	buf.Reset()
	consolePairingVisible.Store(false)
	app.printReadyBanner()
	out := buf.String()
	if strings.Contains(out, code) {
		t.Errorf("banner printed the pairing code while hidden:\n%s", out)
	}
	if !strings.Contains(out, "Pairing code hidden") {
		t.Errorf("banner missing the hidden hint:\n%s", out)
	}
	consolePairingVisible.Store(false)
}

// Reveal, wipe and the startup banner all print or erase the pairing code and
// must stay consistent under concurrency: the race detector covers the data
// races, and a deadlock would simply never finish the test.
func TestPairingConsoleConcurrentAccess(t *testing.T) {
	captureProcessOut(t)
	app := newApp(t.TempDir())
	app.rotatePairingCode("test")
	var wg sync.WaitGroup
	for i := 0; i < 30; i++ {
		wg.Add(3)
		go func() { defer wg.Done(); app.revealPairingCode() }()
		go func() { defer wg.Done(); app.hidePairingCode("test") }()
		go func() { defer wg.Done(); app.printReadyBanner() }()
	}
	wg.Wait()
	consolePairingVisible.Store(false)
}
