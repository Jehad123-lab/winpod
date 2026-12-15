package main

import (
	"context"
	"encoding/json"
	"testing"
)

// newTestOnlyApp returns an App whose desktop backend is a fake: the
// suite must never inject real input into the host desktop, and outcomes
// must not depend on which OS or window manager runs the tests.
func newTestOnlyApp(t *testing.T) *App {
	t.Helper()
	a := newApp(t.TempDir())
	a.desktop = newFakeDesktop()
	return a
}

// fakeDesktop is a deterministic desktopOps. By default it behaves like
// the non-Windows stub backend — mutating calls return unsupported — so
// expectations written for the Linux suite hold on Windows too. Tests set
// fields to script other shapes: locked screens, sent deliveries, custom
// window lists.
type fakeDesktop struct {
	info     pcInfo
	windows  []windowInfo
	console  consoleWindowState
	shot     map[string]any
	shotErr  error
	opErr    map[string]error
	calls    []string
	lastType string
}

func newFakeDesktop() *fakeDesktop {
	return &fakeDesktop{
		info: pcInfo{Hostname: "winpod-test", OSVersion: "test-os", ScreenW: 1920, ScreenH: 1080},
	}
}

func (f *fakeDesktop) record(op string) error {
	f.calls = append(f.calls, op)
	if f.opErr != nil {
		if err, ok := f.opErr[op]; ok {
			return err
		}
	}
	return unsupported()
}

func (f *fakeDesktop) status() pcInfo                         { return f.info }
func (f *fakeDesktop) listWindows() []windowInfo              { return f.windows }
func (f *fakeDesktop) consoleWindowState() consoleWindowState { return f.console }
func (f *fakeDesktop) screenshot(maxWidth, quality int) (map[string]any, error) {
	f.calls = append(f.calls, "screenshot")
	if f.shotErr != nil {
		return nil, f.shotErr
	}
	if f.shot != nil {
		return f.shot, nil
	}
	return nil, unsupported()
}
func (f *fakeDesktop) click(x, y int, button string, double bool) error {
	return f.record("click")
}
func (f *fakeDesktop) scroll(x, y, delta int, horizontal bool) error {
	return f.record("scroll")
}
func (f *fakeDesktop) typeText(text string) error {
	f.lastType = text
	return f.record("type")
}
func (f *fakeDesktop) key(combo string) error   { return f.record("key") }
func (f *fakeDesktop) openApp(app string) error { return f.record("open_app") }
func (f *fakeDesktop) openURL(url string) error { return f.record("open_url") }

// A scripted sent outcome reaches the dispatch layer and lands in
// last_actions — and on Windows it still never touches the real desktop.
func TestFakeDesktopDeliversSent(t *testing.T) {
	app := newTestOnlyApp(t)
	fake := app.desktop.(*fakeDesktop)
	fake.opErr = map[string]error{"click": nil}

	raw, err := app.callBackend(context.Background(), "click",
		map[string]any{"x": 1.0, "y": 2.0}, rpcCaller{})
	if err != nil {
		t.Fatalf("click via fake backend: %v", err)
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	if m["outcome"] != outcomeSent {
		t.Errorf("outcome = %v, want sent", m["outcome"])
	}
	if len(fake.calls) == 0 || fake.calls[0] != "click" {
		t.Errorf("fake did not record the click: %v", fake.calls)
	}
}

// A locked fake desktop rejects input with device_locked before delivery,
// exactly like a locked real one.
func TestFakeDesktopLockedRejectsInput(t *testing.T) {
	app := newTestOnlyApp(t)
	fake := app.desktop.(*fakeDesktop)
	fake.opErr = map[string]error{"click": nil}
	fake.info.Locked = true
	_, err := app.callBackend(context.Background(), "click",
		map[string]any{"x": 1.0, "y": 2.0}, rpcCaller{})
	be, ok := err.(*backendError)
	if !ok || be.Outcome != outcomeNotSent || be.Code != "device_locked" {
		t.Errorf("locked fake: got %v, want not_sent device_locked", err)
	}
	if len(fake.calls) != 0 {
		t.Errorf("input reached the fake while locked: %v", fake.calls)
	}
}
