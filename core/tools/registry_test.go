package tools_test

import (
	"context"
	"errors"
	"github.com/chadcoulter/vre-multi/core/tools"
	"testing"
	"time"
)

type plugin struct {
	name, out string
	wait      bool
}

func (p *plugin) Name() string { return p.name }
func (p *plugin) Run(ctx context.Context, in string) (string, error) {
	if p.wait {
		<-ctx.Done()
		return "", ctx.Err()
	}
	return p.out + in, nil
}
func TestRegistry(t *testing.T) {
	r := tools.New()
	for _, n := range []string{"", "../x", "a b", "a\n", "A", "é"} {
		if r.Register(&plugin{name: n}) == nil {
			t.Fatal(n)
		}
	}
	var nilTool *plugin
	if r.Register(nilTool) == nil {
		t.Fatal("typed nil")
	}
	p := &plugin{name: "inspect", out: "ok"}
	for i := 0; i < 2; i++ {
		if err := r.Register(p); err != nil {
			t.Fatal(err)
		}
	}
	if r.Register(&plugin{name: "inspect"}) == nil || r.Cacheable("inspect") {
		t.Fatal("replacement or cache escalation")
	}
	got, err := r.Run(context.Background(), "inspect", "!")
	if got != "ok!" || err != nil {
		t.Fatal(got, err)
	}
	if _, err = r.Run(context.Background(), "missing", ""); err == nil {
		t.Fatal("unknown tool")
	}
}
func TestDeadline(t *testing.T) {
	r := tools.New()
	if err := r.Register(&plugin{name: "wait", wait: true}); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	if _, err := r.Run(ctx, "wait", ""); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
}
