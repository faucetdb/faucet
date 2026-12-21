package server

import (
	"strings"
	"testing"
)

func TestRuntimeUIHTML(t *testing.T) {
	input := []byte(`<html><head><link href="/favicon.svg"><script src="/assets/app.js"></script></head></html>`)
	if got := runtimeUIHTML(input, ""); string(got) != string(input) {
		t.Fatal("root HTML changed")
	}
	got := string(runtimeUIHTML(input, "/tools/faucet"))
	for _, want := range []string{`content="/tools/faucet"`, `href="/tools/faucet/favicon.svg"`, `src="/tools/faucet/assets/app.js"`} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s in %s", want, got)
		}
	}
}
