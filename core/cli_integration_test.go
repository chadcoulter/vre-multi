package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPhase4CLIRoutes(t *testing.T) {
	calls := 0
	model := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/safety":
			calls++
			v := "allow"
			if calls == 3 {
				v = "deny"
			}
			json.NewEncoder(w).Encode(map[string]string{"verdict": v})
		case "/reason":
			model++
			var req struct {
				History []struct{ Input string }
				Input   string
			}
			if e := json.NewDecoder(r.Body).Decode(&req); e != nil || len(req.History) != 2 || req.Input != "a" {
				t.Errorf("unexpected fallback: %+v %v", req, e)
			}
			json.NewEncoder(w).Encode(map[string]string{"output": "fixture reply"})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	t.Setenv("HERMES_GO_SAFETY_URL", srv.URL+"/safety")
	t.Setenv("HERMES_GO_REASONING_URL", srv.URL+"/reason")
	t.Setenv("HERMES_GO_SAFETY_TOKENS", "")
	t.Setenv("HERMES_GO_REASONING_TOKENS", "")
	var out bytes.Buffer
	if e := run(context.Background(), nil, strings.NewReader("aaaa\naaaa\naaaa\na\n"), &out, &out); e != nil {
		t.Fatal(e)
	}
	d := json.NewDecoder(&out)
	for i, route := range []string{"vre", "vre", "block", "llm"} {
		var item struct {
			Route, Output string
			Hit           bool `json:"cache_hit"`
		}
		if e := d.Decode(&item); e != nil || item.Route != route || item.Hit != (i == 1) || (i == 2 && item.Output != "") || (i == 3 && item.Output != "fixture reply") {
			t.Fatalf("turn %d: %+v %v", i, item, e)
		}
	}
	if calls != 4 || model != 1 {
		t.Fatalf("safety=%d reasoning=%d", calls, model)
	}
}
