package main

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

// The router is a plain switch on the path. This pins what each path and
// method answers, so that moving a route cannot quietly change it.
func TestRoutesAnswerByPathAndMethod(t *testing.T) {
	_, _, srv := newTestApp(t)
	clientID := registerClient(t, srv, testRedirect)
	access, _ := issueToken(t, srv, clientID)

	for _, tc := range []struct {
		name, method, path, token, body string
		want                            int
		contains                        string
	}{
		{"preflight", "OPTIONS", "/mcp", "", "", http.StatusNoContent, ""},
		{"preflight on an unknown path", "OPTIONS", "/nope", "", "", http.StatusNoContent, ""},
		{"health without a token", "GET", "/health", "", "", http.StatusOK, `"service":"winpod"`},
		{"root is health", "GET", "/", "", "", http.StatusOK, `"service":"winpod"`},
		{"resource metadata", "GET", "/.well-known/oauth-protected-resource", "", "", http.StatusOK, `/mcp"`},
		{"resource metadata for /mcp", "GET", "/.well-known/oauth-protected-resource/mcp", "", "", http.StatusOK, `"authorization_servers"`},
		{"server metadata", "GET", "/.well-known/oauth-authorization-server", "", "", http.StatusOK, `"token_endpoint"`},
		{"device endpoint", "GET", "/.well-known/oauth-authorization-server", "", "", 200, `/oauth/device"`},
		{"device grant", "GET", "/.well-known/oauth-authorization-server", "", "", 200, deviceGrantType},
		{"device wants POST", "GET", "/oauth/device", "", "", 405, "method_not_allowed"},
		{"openid alias", "GET", "/.well-known/openid-configuration", "", "", http.StatusOK, `"registration_endpoint"`},
		{"register wants POST", "GET", "/oauth/register", "", "", http.StatusMethodNotAllowed, "method_not_allowed"},
		{"register without redirects", "POST", "/oauth/register", "", `{}`, http.StatusBadRequest, "invalid_redirect_uri"},
		{"mcp without a token", "POST", "/mcp", "", `{}`, http.StatusUnauthorized, "unauthorized"},
		{"mcp stream without a token", "GET", "/mcp", "", "", http.StatusUnauthorized, "unauthorized"},
		{"mcp call", "POST", "/mcp", access, `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`, http.StatusOK, `"tools"`},
		{"mcp notification", "POST", "/mcp", access, `{"jsonrpc":"2.0","method":"notifications/initialized"}`, http.StatusAccepted, ""},
		{"mcp batch", "POST", "/mcp", access, `[{"jsonrpc":"2.0","id":1,"method":"ping"}]`, http.StatusOK, `[{`},
		{"mcp bad JSON", "POST", "/mcp", access, `{`, http.StatusBadRequest, "-32700"},
		{"mcp session end", "DELETE", "/mcp", access, "", http.StatusOK, ""},
		{"mcp with another method", "PUT", "/mcp", access, `{}`, http.StatusNotFound, "not_found"},
		{"unknown path", "GET", "/nope", "", "", http.StatusNotFound, "not_found"},
		{"unknown path with a token", "GET", "/oauth", access, "", http.StatusNotFound, "not_found"},
	} {
		req, err := http.NewRequest(tc.method, srv.URL+tc.path, strings.NewReader(tc.body))
		if err != nil {
			t.Fatal(err)
		}
		if tc.token != "" {
			req.Header.Set("Authorization", "Bearer "+tc.token)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != tc.want {
			t.Errorf("%s: %s %s = %d, want %d (%s)", tc.name, tc.method, tc.path, resp.StatusCode, tc.want, body)
		}
		if tc.contains != "" && !strings.Contains(string(body), tc.contains) {
			t.Errorf("%s: body %s should contain %s", tc.name, body, tc.contains)
		}
	}

	// A token that is not ours is told where to get one.
	req, _ := http.NewRequest("POST", srv.URL+"/mcp", strings.NewReader(`{}`))
	req.Header.Set("Authorization", "Bearer nope")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if h := resp.Header.Get("WWW-Authenticate"); !strings.Contains(h, "/.well-known/oauth-protected-resource") {
		t.Errorf("WWW-Authenticate = %q, want a pointer to the resource metadata", h)
	}
}

func TestMCPJSONRPCBatchSemantics(t *testing.T) {
	_, _, srv := newTestApp(t)
	clientID := registerClient(t, srv, testRedirect)
	access, _ := issueToken(t, srv, clientID)
	post := func(body string) (int, []byte) {
		t.Helper()
		req, _ := http.NewRequest("POST", srv.URL+"/mcp", strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+access)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		raw, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, raw
	}

	status, raw := post(`[]`)
	if status != http.StatusBadRequest {
		t.Fatalf("empty batch: status %d, want 400", status)
	}
	var single map[string]any
	if err := json.Unmarshal(raw, &single); err != nil {
		t.Fatalf("empty batch response is not one object: %s", raw)
	}
	if errObj, _ := single["error"].(map[string]any); errObj["code"] != float64(-32600) {
		t.Fatalf("empty batch response = %s, want invalid request", raw)
	}

	status, raw = post(`[{"jsonrpc":"2.0","id":1,"method":"ping"},{"jsonrpc":"2.0","method":"ping"},1]`)
	if status != http.StatusOK {
		t.Fatalf("mixed batch: status %d, want 200 (%s)", status, raw)
	}
	var batch []map[string]any
	if err := json.Unmarshal(raw, &batch); err != nil || len(batch) != 2 {
		t.Fatalf("mixed batch did not produce one array of two responses: %s", raw)
	}
	if batch[0]["id"] != float64(1) {
		t.Errorf("first batch response id = %v, want 1", batch[0]["id"])
	}
	if errObj, _ := batch[1]["error"].(map[string]any); errObj["code"] != float64(-32600) {
		t.Errorf("invalid batch entry response = %v, want invalid request", batch[1])
	}

	status, raw = post(`[{"jsonrpc":"2.0","method":"ping"}]`)
	if status != http.StatusAccepted || len(raw) != 0 {
		t.Errorf("notification-only batch: status %d body %q, want 202 empty", status, raw)
	}
}
