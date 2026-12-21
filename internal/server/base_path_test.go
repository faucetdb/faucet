package server

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNormalizeBasePath(t *testing.T) {
	for input, want := range map[string]string{"": "", "/": "", "/faucet": "/faucet", "/tools/faucet/": "/tools/faucet"} {
		got, err := NormalizeBasePath(input)
		if err != nil || got != want {
			t.Errorf("NormalizeBasePath(%q) = %q, %v; want %q", input, got, err, want)
		}
	}
	for _, input := range []string{"faucet", "//", "/a//b", "/a/../b", "/a/.", "/a?b", "/a#b", "/%2f", "/a b"} {
		if _, err := NormalizeBasePath(input); err == nil {
			t.Errorf("accepted invalid prefix %q", input)
		}
	}
}

func TestMountBasePath(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/healthz" {
			t.Errorf("unexpected internal path %q", r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
	})
	for _, tc := range []struct {
		path     string
		code     int
		location string
	}{
		{"/faucet/healthz", 200, ""},
		{"/healthz", 404, ""},
		{"/faucet-other/healthz", 404, ""},
		{"/faucet?x=1", 308, "/faucet/?x=1"},
	} {
		w := httptest.NewRecorder()
		mountBasePath("/faucet", next).ServeHTTP(w, httptest.NewRequest(http.MethodGet, tc.path, nil))
		if w.Code != tc.code || w.Header().Get("Location") != tc.location {
			t.Errorf("%s: got %d %q", tc.path, w.Code, w.Header().Get("Location"))
		}
	}
}
