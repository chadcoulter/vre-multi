package vre

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

type checkFn func(context.Context, string) (SafetyVerdict, error)

func (f checkFn) Classify(c context.Context, s string) (SafetyVerdict, error) { return f(c, s) }
func TestPhase3Routing(t *testing.T) {
	for _, tt := range []struct {
		name, text string
		verdict    SafetyVerdict
		err        error
		want       Route
	}{
		{"native", "aaaa", SafetyAllow, nil, RouteVRE}, {"unstable axis", "a", SafetyAllow, nil, RouteLLM}, {"empty", "  ", SafetyAllow, nil, RouteLLM}, {"unsupported syntax", "A -> B", SafetyAllow, nil, RouteLLM}, {"unsupported logical word", "a or b", SafetyAllow, nil, RouteLLM}, {"too deep", strings.Repeat("aaaa ", 65), SafetyAllow, nil, RouteLLM}, {"deny overrides high confidence", "aaaa", SafetyDeny, nil, RouteBlock}, {"deny overrides fallback", "a", SafetyDeny, nil, RouteBlock}, {"unknown", "aaaa", SafetyVerdict(99), nil, RouteBlock}, {"classifier error", "aaaa", SafetyAllow, errors.New("offline"), RouteBlock}} {
		t.Run(tt.name, func(t *testing.T) {
			g := ProactiveTokenizeGated(context.Background(), tt.text, checkFn(func(_ context.Context, s string) (SafetyVerdict, error) {
				if s != tt.text {
					t.Error("classifier saw different input")
				}
				return tt.verdict, tt.err
			}))
			if g.Route != tt.want || g.Reason == "" || g.Record == nil || g.Record.Concept != tt.text {
				t.Fatalf("%+v", g)
			}
		})
	}
	if g := ProactiveTokenizeGated(context.Background(), "aaaa", nil); g.Route != RouteBlock {
		t.Fatal(g)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	g := ProactiveTokenizeGated(ctx, "aaaa", checkFn(func(c context.Context, _ string) (SafetyVerdict, error) { <-c.Done(); return SafetyAllow, nil }))
	if g.Route != RouteBlock {
		t.Fatal(g)
	}
	if g := ProactiveTokenizeGated(context.Background(), strings.Repeat("a", maxGateBytes+1), nil); g.Route != RouteBlock || g.Record != nil {
		t.Fatal("oversized input must not be tokenized")
	}
}

// Pin individual metrics, not just the aggregate route.
func TestPhase3MetricEvidence(t *testing.T) {
	for _, tc := range []struct {
		s                string
		stability, score float64
		depth            int
	}{
		{"aaaa", 1, 1, 1}, {"a", 0.5, 0.875, 1}, {"aa bb", 0.5, 0.875, 2},
	} {
		rec := ProactiveTokenize(tc.s)
		q := scoreRecord(&rec)
		if q.Coverage.Consumed != len(tc.s) || !q.TypeCoherent || !q.WithinBudget || q.Depth != tc.depth || q.VariableNames != 0 || q.Stability != tc.stability || q.Score != tc.score {
			t.Errorf("%q: %+v", tc.s, q)
		}
	}
}

func TestPhase3TypesAndBudget(t *testing.T) {
	p := &Proposition{Name: "p"}
	x := &Variable{Name: "x"}
	lit := &Literal{Value: 1}
	for _, tc := range []struct {
		n  ASTNode
		ok bool
	}{{p, true}, {&Connective{Op: ConnectiveNot, Right: p}, true}, {&Connective{Op: ConnectiveNot, Left: p, Right: p}, false}, {&Connective{Op: ConnectiveAnd, Left: lit, Right: p}, false}, {&Conditional{Condition: p, ThenBranch: lit, ElseBranch: p}, false}, {&Quantifier{QuantType: QuantifierExists, Var: "x", Body: &Proposition{Name: "P", Args: []ASTNode{x}}}, true}, {(*Literal)(nil), false}, {nil, false}} {
		m := inspectFormula(tc.n)
		if m.coherent != tc.ok {
			t.Fatalf("%T -> %+v", tc.n, m)
		}
	}
	args := make([]ASTNode, 17)
	for i := range args {
		args[i] = &Variable{Name: string(rune('a' + i))}
	}
	m := inspectFormula(&Proposition{Name: "p", Args: args})
	if m.variables != 17 || m.budget {
		t.Fatal(m)
	}
	cyc := &Connective{Op: ConnectiveNot}
	cyc.Right = cyc
	if m := inspectFormula(cyc); m.budget {
		t.Fatal(m)
	}
}
