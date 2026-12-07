package runtime

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/chadcoulter/vre-multi/core/config"
	"github.com/chadcoulter/vre-multi/core/contract"
	"github.com/chadcoulter/vre-multi/core/skills"
	"github.com/chadcoulter/vre-multi/core/tools"
	"vre-go/pkg/vre"
)

type classify func(context.Context, string) (vre.SafetyVerdict, error)

func (f classify) Classify(c context.Context, s string) (vre.SafetyVerdict, error) { return f(c, s) }

type respond func(context.Context, []contract.Message, string) (string, error)

func (f respond) Respond(c context.Context, h []contract.Message, s string) (string, error) {
	return f(c, h, s)
}

var allow = classify(func(context.Context, string) (vre.SafetyVerdict, error) { return vre.SafetyAllow, nil })

type counter struct {
	name  string
	calls int
}

func (t *counter) Name() string { return t.name }
func (t *counter) Run(_ context.Context, input string) (string, error) {
	t.calls++
	return "action:" + input, nil
}

func TestInspectCacheIsExactBoundedSessionLocalAndRegated(t *testing.T) {
	ctx := context.Background()
	reg := tools.New()
	if err := skills.Install(reg); err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{CacheLimit: 1, HistoryLimit: 4}
	verdict := vre.SafetyAllow
	calls := 0
	cl := classify(func(context.Context, string) (vre.SafetyVerdict, error) { calls++; return verdict, nil })
	r := New(cfg, cl, nil, reg)
	native := func(r *Runtime, input string, hit bool) {
		t.Helper()
		got, err := r.Turn(ctx, input, "")
		if err != nil || got.Route != vre.RouteVRE || got.CacheHit != hit || got.Output == "" {
			t.Fatalf("%q: %+v, %v", input, got, err)
		}
	}
	native(r, "aaaa", false)
	native(r, "aaaa", true)
	before := r.store.History()
	verdict = vre.SafetyDeny
	got, err := r.Turn(ctx, "aaaa", "")
	if err != nil || got.Route != vre.RouteBlock || got.CacheHit || got.Output != "" || !reflect.DeepEqual(before, r.store.History()) {
		t.Fatal(got, err)
	}
	verdict = vre.SafetyAllow
	native(r, "AAAA", false)
	native(r, "aaaa", false)
	native(New(cfg, cl, nil, reg), "aaaa", false)
	if calls != 6 {
		t.Fatal("not every turn was classified", calls)
	}
}

func TestPluginNamedInspectNeverCached(t *testing.T) {
	reg := tools.New()
	plugin := &counter{name: "inspect"}
	if err := reg.Register(plugin); err != nil {
		t.Fatal(err)
	}
	r := New(config.Config{CacheLimit: 2}, allow, nil, reg)
	for i := 0; i < 2; i++ {
		got, err := r.Turn(context.Background(), "aaaa", "")
		if err != nil || got.CacheHit || got.Output != "action:aaaa" {
			t.Fatal(got, err)
		}
	}
	if plugin.calls != 2 {
		t.Fatal(plugin.calls)
	}
}

func TestFallbackOnlyReceivesSuccessfulCompressedHistory(t *testing.T) {
	reg := tools.New()
	plugin := &counter{name: "action"}
	if err := reg.Register(plugin); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	var history []contract.Message
	calls := 0
	failure := errors.New("adapter failed")
	p := respond(func(_ context.Context, h []contract.Message, s string) (string, error) {
		history = h
		calls++
		if s == "fail?" {
			return "partial", failure
		}
		return "answer", nil
	})
	r := New(config.Config{HistoryLimit: 2, ContextLimit: 1}, allow, p, reg)
	native, err := r.Turn(ctx, "aaaa", "action")
	if err != nil || native.Output != "action:aaaa" {
		t.Fatal(native, err)
	}
	if _, err = r.Turn(ctx, "aaaa", "missing"); err == nil {
		t.Fatal("missing tool accepted")
	}
	got, err := r.Turn(ctx, "fail?", "action")
	if !errors.Is(err, failure) || got.Output != "" || got.Route != vre.RouteBlock {
		t.Fatal(got, err)
	}
	got, err = r.Turn(ctx, "A -> B", "action")
	if err != nil || got.Route != vre.RouteLLM || got.Output != "answer" || len(history) != 1 || history[0].Input != "aaaa" || history[0].Output != native.Output {
		t.Fatal(got, err, history)
	}
	got, err = r.Turn(ctx, "A -> B", "action")
	if err != nil || got.CacheHit || len(history) != 1 || history[0].Input != "A -> B" || calls != 3 || plugin.calls != 1 {
		t.Fatal(got, err, history, calls, plugin.calls)
	}
	if h := r.store.History(); len(h) != 2 || h[0].Input != "A -> B" || h[1].Input != "A -> B" {
		t.Fatal(h)
	}
}

func TestCancellationDiscardsAdapterOutput(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	calls := 0
	p := respond(func(context.Context, []contract.Message, string) (string, error) {
		calls++
		cancel()
		return "partial", nil
	})
	r := New(config.Config{HistoryLimit: 2}, allow, p, nil)
	for i := 0; i < 2; i++ {
		got, err := r.Turn(ctx, "A -> B", "")
		if !errors.Is(err, context.Canceled) || got.Output != "" || got.Route != vre.RouteBlock {
			t.Fatal(got, err)
		}
	}
	if calls != 1 || len(r.store.History()) != 0 {
		t.Fatal(calls, r.store.History())
	}
}

func TestMissingClassifierBlocksBothPaths(t *testing.T) {
	r := New(config.Config{}, nil, nil, nil)
	for _, input := range []string{"aaaa", "A -> B"} {
		got, _ := r.Turn(context.Background(), input, "")
		if got.Route != vre.RouteBlock || got.Reason != "classifier_missing" || got.Output != "" || got.CacheHit {
			t.Fatalf("%q: %+v", input, got)
		}
	}
}
