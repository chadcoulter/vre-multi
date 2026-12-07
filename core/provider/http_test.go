package provider

import (
	"context"
	"encoding/json"
	"github.com/chadcoulter/vre-multi/core/config"
	"github.com/chadcoulter/vre-multi/core/contract"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"
	"vre-go/pkg/vre"
)

func TestWire(t *testing.T) {
	t.Setenv("HERMES_GO_SAFETY_TOKENS", "alpha,beta")
	t.Setenv("HERMES_GO_REASONING_TOKENS", "reason")
	var seen atomic.Int32
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		var expected, body string
		if r.Method != "POST" || r.Header.Get("Content-Type") != "application/json" {
			t.Error("bad HTTP request")
		}
		switch r.URL.Path {
		case "/s":
			if r.Header.Get("Authorization") != "Bearer "+[]string{"alpha", "beta"}[(seen.Add(1)-1)%2] {
				t.Error("bad safety credential")
			}
			expected = `{"input":"question"}`
			body = `{"verdict":"allow"}`
		case "/r":
			if r.Header.Get("Authorization") != "Bearer reason" {
				t.Error("bad reasoning credential")
			}
			expected = `{"input":"question","history":[{"input":"before","output":"answer","axis":3}]}`
			body = `{"output":"result"}`
		}
		var x, y any
		if json.Unmarshal(b, &x) != nil || json.Unmarshal([]byte(expected), &y) != nil || !reflect.DeepEqual(x, y) {
			t.Error("wrong request shape")
		}
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, body)
	}))
	defer s.Close()
	a, b, e := New(config.Config{SafetyURL: s.URL + "/s", ReasoningURL: s.URL + "/r"})
	if e != nil {
		t.Fatal(e)
	}
	for i := 0; i < 2; i++ {
		v, e := a.Classify(context.Background(), "question")
		if e != nil || v != vre.SafetyAllow {
			t.Fatal(v, e)
		}
	}
	v, e := b.Respond(context.Background(), []contract.Message{{Input: "before", Output: "answer", Axis: 3}}, "question")
	if e != nil || v != "result" {
		t.Fatal(v, e)
	}
}
func TestFailClosed(t *testing.T) {
	for _, body := range []string{`{"verdict":"allow","verdict":"deny"}`, `{"verdict":"deny","verdict":"allow"}`, `{"Verdict":"allow"}`, `{"verdict":"allow","other":0}`, `{"verdict":"Allow"}`, `{"verdict":"allow"} {}`, `null`, strings.Repeat(" ", 1<<20) + `{"verdict":"allow"}`} {
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			io.WriteString(w, body)
		}))
		a, _, e := New(config.Config{SafetyURL: s.URL})
		if e != nil {
			t.Fatal(e)
		}
		v, e := a.Classify(context.Background(), "q")
		s.Close()
		if v != vre.SafetyUnknown || e == nil {
			t.Fatal("unsafe reply accepted")
		}
	}
}
func TestRedirectTimeout(t *testing.T) {
	var hits atomic.Int32
	dst := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { hits.Add(1) }))
	defer dst.Close()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/delay" {
			time.Sleep(80 * time.Millisecond)
			return
		}
		http.Redirect(w, r, dst.URL, 307)
	}))
	defer s.Close()
	for _, path := range []string{"/redirect", "/delay"} {
		a, _, e := New(config.Config{SafetyURL: s.URL + path, Timeout: 25 * time.Millisecond})
		if e != nil {
			t.Fatal(e)
		}
		v, e := a.Classify(context.Background(), "q")
		if v != vre.SafetyUnknown || e == nil || hits.Load() != 0 {
			t.Fatal("not closed")
		}
	}
}
func TestMissing(t *testing.T) {
	a, b, e := New(config.Config{})
	if a != nil || b != nil || e != nil {
		t.Fatal("not offline")
	}
}
func TestStatusAndCancellation(t *testing.T) {
	for _, tc := range []struct {
		status      int
		media, body string
		want        vre.SafetyVerdict
	}{{200, "application/json", `{"verdict":"deny"}`, vre.SafetyDeny}, {403, "application/json", `{"verdict":"allow"}`, vre.SafetyUnknown}, {206, "application/json", `{"verdict":"allow"}`, vre.SafetyUnknown}, {200, "text/plain", `{"verdict":"allow"}`, vre.SafetyUnknown}} {
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", tc.media)
			w.WriteHeader(tc.status)
			io.WriteString(w, tc.body)
		}))
		a, _, err := New(config.Config{SafetyURL: s.URL})
		if err != nil {
			t.Fatal(err)
		}
		v, err := a.Classify(context.Background(), "q")
		s.Close()
		if v != tc.want || (err != nil) != (v == vre.SafetyUnknown) {
			t.Fatal("wrong status handling")
		}
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		if v, err = a.Classify(ctx, "q"); v != vre.SafetyUnknown || err != context.Canceled {
			t.Fatal("cancellation ignored")
		}
	}
}
