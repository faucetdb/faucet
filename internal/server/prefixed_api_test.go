package server

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

func TestPrefixedAPIAndMCP(t *testing.T) {
	env := newTestEnv(t)
	env.server.cfg.BasePath = "/tools/faucet"
	env.server.setupRouter()
	const prefix = "/tools/faucet"

	rr := env.do(t, http.MethodGet, prefix+"/openapi.json", nil, nil)
	assertStatus(t, rr, http.StatusOK)
	var spec struct {
		Servers []struct {
			URL string `json:"url"`
		} `json:"servers"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &spec); err != nil {
		t.Fatal(err)
	}
	if len(spec.Servers) != 1 || spec.Servers[0].URL != prefix {
		t.Fatalf("unexpected OpenAPI servers: %+v", spec.Servers)
	}
	assertStatus(t, env.do(t, http.MethodGet, "/openapi.json", nil, nil), http.StatusNotFound)
	assertStatus(t, env.do(t, http.MethodGet, prefix+"/healthz", nil, nil), http.StatusOK)
	assertStatus(t, env.do(t, http.MethodGet, prefix+"/readyz", nil, nil), http.StatusOK)
	assertStatus(t, env.do(t, http.MethodGet, "/healthz", nil, nil), http.StatusNotFound)
	assertStatus(t, env.do(t, http.MethodGet, prefix+"/api/v1/system/info", nil, nil), http.StatusUnauthorized)
	for _, accept := range []string{"text/event-stream", "application/json, text/event-stream", ""} {
		rr := env.do(t, http.MethodGet, prefix+"/mcp", nil, map[string]string{"Accept": accept})
		assertStatus(t, rr, http.StatusUnauthorized)
	}
	rr = env.do(t, http.MethodGet, prefix+"/mcp", nil, map[string]string{"Accept": "text/html"})
	assertStatus(t, rr, http.StatusOK)
	if !strings.Contains(rr.Body.String(), `content="/tools/faucet"`) {
		t.Error("MCP browser page missing runtime base path")
	}
}
