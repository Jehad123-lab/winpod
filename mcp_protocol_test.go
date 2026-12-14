package main

import (
	"context"
	"testing"
)

func TestInitializeNegotiatesSupportedProtocol(t *testing.T) {
	app := newApp(t.TempDir())
	for _, requested := range []string{"1999-01-01", mcpProtocolVersion} {
		resp := app.handleRPC(context.Background(), map[string]any{
			"jsonrpc": "2.0", "id": requested, "method": "initialize",
			"params": map[string]any{"protocolVersion": requested},
		})
		result, _ := resp["result"].(map[string]any)
		if result["protocolVersion"] != mcpProtocolVersion {
			t.Errorf("requested %s: protocolVersion = %v, want %s", requested, result["protocolVersion"], mcpProtocolVersion)
		}
		info, _ := result["serverInfo"].(map[string]any)
		if info["version"] != serverVersion {
			t.Errorf("serverInfo version = %v, want %s", info["version"], serverVersion)
		}
	}
}

func TestRPCNotificationsAndEnvelopeValidation(t *testing.T) {
	app := newApp(t.TempDir())
	if resp := app.handleRPC(context.Background(), map[string]any{"jsonrpc": "2.0", "method": "ping"}); resp != nil {
		t.Fatalf("ping notification received a response: %v", resp)
	}
	if resp := app.handleRPC(context.Background(), map[string]any{"jsonrpc": "2.0", "method": "tools/call", "params": map[string]any{"name": "pc_status"}}); resp != nil {
		t.Fatalf("id-less tools/call received a response: %v", resp)
	}
	for name, msg := range map[string]map[string]any{
		"missing jsonrpc":      {"id": 1, "method": "ping"},
		"wrong jsonrpc":        {"jsonrpc": "1.0", "id": 1, "method": "ping"},
		"missing method":       {"jsonrpc": "2.0", "id": 1},
		"notification with id": {"jsonrpc": "2.0", "id": 1, "method": "notifications/initialized"},
	} {
		resp := app.handleRPC(context.Background(), msg)
		errObj, _ := resp["error"].(map[string]any)
		if errObj["code"] != -32600 {
			t.Errorf("%s: response %v, want invalid request", name, resp)
		}
	}
}
