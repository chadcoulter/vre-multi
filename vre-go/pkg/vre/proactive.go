package vre

import (
	"context"
	"strings"
	"time"
)

// A classifier adapter must honor context cancellation. Only explicit Allow
// permits either execution route; an LLM fallback is not a safety bypass.
type SafetyClassifier interface {
	Classify(context.Context, string) (SafetyVerdict, error)
}
type SafetyVerdict uint8

const (
	SafetyUnknown SafetyVerdict = iota
	SafetyAllow
	SafetyDeny
)

type Route string

const (
	RouteBlock Route = "block"
	RouteVRE   Route = "vre"
	RouteLLM   Route = "llm"
)
const maxGateBytes = 8192

type Confidence struct {
	Coverage                   ParseCoverage
	TypeCoherent, WithinBudget bool
	Depth, VariableNames       int
	Stability, Score           float64
	SupportedInput             bool
}
type GateResult struct {
	Record     *ProactiveTokenization
	Confidence Confidence
	Safety     SafetyVerdict
	Route      Route
	Reason     string
}

// supportedWords limits native routing to the Phase 1 word/conjunction grammar.
// Logical notation must not be mistaken for a sequence of positive atoms.
func supportedWords(s string) bool {
	for _, r := range s {
		if !(r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z' || r == ' ' || r == '\t' || r == '\n') {
			return false
		}
	}
	words := strings.Fields(s)
	for _, w := range words {
		switch strings.ToLower(w) {
		case "not", "and", "or", "implies", "iff", "forall", "exists", "if", "then", "else", "true", "false":
			return false
		}
	}
	return len(words) > 0
}
func scoreRecord(r *ProactiveTokenization) Confidence {
	s := r.Concept
	ast, c, err := ParseWithCoverage(r.TokenizeResult.Tokens, s)
	m := inspectFormula(ast)
	q := Confidence{Coverage: c, TypeCoherent: err == nil && m.coherent, WithinBudget: m.budget, Depth: m.depth, VariableNames: m.variables, SupportedInput: supportedWords(s)}
	// Both probes preserve Phase 1 words: normalize whitespace and add a separator.
	folded := strings.Join(strings.Fields(s), " ")
	if folded != "" {
		for _, probe := range []string{folded, s + " "} {
			if ax, _ := DominantAxis(TokenizeFallback(probe)); ax == r.SemanticAxis.DominantAxis {
				q.Stability += 0.5
			}
		}
	}
	q.Score = q.Coverage.Ratio() + q.Stability
	if q.TypeCoherent {
		q.Score++
	}
	if q.WithinBudget {
		q.Score++
	}
	q.Score /= 4
	return q
}

// ProactiveTokenizeGated computes a local VRE record and scores it concurrently
// with the configured safety classifier. It returns a decision, not an LLM call.
func ProactiveTokenizeGated(ctx context.Context, concept string, classifier SafetyClassifier) GateResult {
	out := GateResult{Route: RouteBlock}
	if len(concept) > maxGateBytes {
		out.Reason = "input_limit"
		return out
	}
	if ctx == nil || ctx.Err() != nil {
		out.Reason = "cancelled"
		return out
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	type reply struct {
		v   SafetyVerdict
		err error
	}
	ch := make(chan reply, 1)
	if classifier != nil {
		go func() { v, e := classifier.Classify(ctx, concept); ch <- reply{v, e} }()
	}
	rec := ProactiveTokenize(concept)
	out.Record = &rec
	out.Confidence = scoreRecord(&rec)
	if classifier == nil {
		out.Reason = "classifier_missing"
		return out
	}
	select {
	case <-ctx.Done():
		out.Reason = "classifier_cancelled"
		return out
	case ans := <-ch:
		if ctx.Err() != nil {
			out.Reason = "classifier_cancelled"
			return out
		}
		if ans.err != nil {
			out.Reason = "classifier_error"
			return out
		}
		switch ans.v {
		case SafetyDeny:
			out.Safety = SafetyDeny
			out.Reason = "safety_denied"
			return out
		case SafetyAllow:
			out.Safety = SafetyAllow
		default:
			out.Reason = "safety_unknown"
			return out
		}
	}
	q := out.Confidence
	if q.SupportedInput && q.Score == 1 {
		out.Route = RouteVRE
		out.Reason = "all_checks_passed"
	} else {
		out.Route = RouteLLM
		out.Reason = "insufficient_confidence"
	}
	return out
}
