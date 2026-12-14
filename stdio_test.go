package main

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func TestWantsStdio(t *testing.T) {
	none := func(string) string { return "" }
	if wantsStdio(nil, none) {
		t.Fatal("no args/env must stay in HTTP mode")
	}
	if !wantsStdio([]string{"--stdio"}, none) {
		t.Fatal("--stdio not detected")
	}
	if !wantsStdio(nil, func(k string) string {
		if k == "WINPOD_STDIO" {
			return "1"
		}
		return ""
	}) {
		t.Fatal("WINPOD_STDIO=1 not detected")
	}
}

func TestServeStdioInitializeAndToolsList(t *testing.T) {
	app := newApp(t.TempDir())
	in := strings.Join([]string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26","capabilities":{},"clientInfo":{"name":"test","version":"0"}}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}`,
		`not json`,
		``,
	}, "\n")
	var out bytes.Buffer
	if err := serveStdio(context.Background(), strings.NewReader(in), &out, app); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 3 {
		t.Fatalf("want 3 responses (notification gets none), got %d: %s", len(lines), out.String())
	}
	var init map[string]any
	if err := json.Unmarshal([]byte(lines[0]), &init); err != nil {
		t.Fatal(err)
	}
	result, _ := init["result"].(map[string]any)
	info, _ := result["serverInfo"].(map[string]any)
	if info["name"] != "winpod" {
		t.Fatalf("serverInfo = %v", info)
	}
	if !strings.Contains(lines[1], `"pc_status"`) || !strings.Contains(lines[1], `"pc_click"`) {
		t.Fatalf("tools/list missing expected tools: %s", lines[1])
	}
	if !strings.Contains(lines[2], `-32700`) {
		t.Fatalf("bad JSON should be a parse error: %s", lines[2])
	}
	// Stdout must be pure JSON-RPC: every line parses.
	for _, line := range lines {
		var v map[string]any
		if err := json.Unmarshal([]byte(line), &v); err != nil {
			t.Fatalf("non-JSON on stdout: %q", line)
		}
	}
}
