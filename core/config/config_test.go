package config

import (
	"strings"
	"testing"
)

func TestLoad(t *testing.T) {
	t.Setenv("HERMES_GO_HISTORY_LIMIT", "17")
	c, e := Load()
	if e != nil || c.HistoryLimit != 17 || c.ContextLimit < 1 || c.CacheLimit < 1 {
		t.Fatal("config not loaded")
	}
	t.Setenv("HERMES_GO_HISTORY_LIMIT", "private-value")
	_, e = Load()
	if e == nil || strings.Contains(e.Error(), "private-value") {
		t.Fatal("invalid config not safely rejected")
	}
}
func TestEndpoint(t *testing.T) {
	for _, s := range []string{"http://example.org/a", "http://localhost/a", "https://user:secret@example.org", "https://example.org/a?token=secret", "https://example.org/a#secret", "file:///etc"} {
		if ValidateEndpoint(s) == nil {
			t.Error("accepted invalid endpoint")
		}
	}
	for _, s := range []string{"", "https://example.org/safety", "http://127.0.0.1:3000/safety", "http://[::1]/safety"} {
		if ValidateEndpoint(s) != nil {
			t.Error("rejected valid endpoint")
		}
	}
}
