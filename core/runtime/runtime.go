// Package runtime executes safety-gated turns for a single session.
package runtime

import (
	"context"
	"errors"

	"github.com/chadcoulter/vre-multi/core/compression"
	"github.com/chadcoulter/vre-multi/core/config"
	"github.com/chadcoulter/vre-multi/core/contract"
	"github.com/chadcoulter/vre-multi/core/memory"
	"github.com/chadcoulter/vre-multi/core/tools"
	"vre-go/pkg/vre"
)

type Result struct {
	Route    vre.Route `json:"route"`
	Reason   string    `json:"reason"`
	Output   string    `json:"output"`
	CacheHit bool      `json:"cache_hit"`
}

type Runtime struct {
	cfg        config.Config
	classifier vre.SafetyClassifier
	provider   contract.Provider
	registry   *tools.Registry
	store      *memory.Store
	// One authorized turn at a time observes and updates this session's state.
	active chan struct{}
	cache  map[string]string
	keys   []string // FIFO eviction ring; no allocation proportional to a config limit at startup.
	oldest int
}

func New(c config.Config, cl vre.SafetyClassifier, p contract.Provider, reg *tools.Registry) *Runtime {
	return &Runtime{cfg: c, classifier: cl, provider: p, registry: reg, store: memory.New(c.HistoryLimit), active: make(chan struct{}, 1), cache: make(map[string]string)}
}

func blocked(reason string, err error) (Result, error) {
	return Result{Route: vre.RouteBlock, Reason: reason}, err
}

// Turn returns a blocked result for a policy denial. Adapter and caller context
// errors additionally return an error; partial outputs are never retained.
func (r *Runtime) Turn(ctx context.Context, input, tool string) (Result, error) {
	gate := vre.ProactiveTokenizeGated(ctx, input, r.classifier)
	if ctx == nil {
		return blocked("cancelled", errors.New("runtime: nil context"))
	}
	if err := ctx.Err(); err != nil {
		return blocked("cancelled", err)
	}
	if gate.Route == vre.RouteBlock {
		return blocked(gate.Reason, nil)
	}
	if (gate.Route != vre.RouteVRE && gate.Route != vre.RouteLLM) || gate.Safety != vre.SafetyAllow || gate.Record == nil {
		return blocked("invalid_gate", errors.New("runtime: invalid gate result"))
	}
	select {
	case r.active <- struct{}{}:
		defer func() { <-r.active }()
	case <-ctx.Done():
		return blocked("cancelled", ctx.Err())
	}
	if err := ctx.Err(); err != nil {
		return blocked("cancelled", err)
	}
	result := Result{Route: gate.Route, Reason: gate.Reason}
	axis := gate.Record.SemanticAxis.DominantAxis
	cacheable := false
	var err error
	switch gate.Route {
	case vre.RouteVRE:
		if r.registry == nil {
			return blocked("registry_missing", errors.New("runtime: no tool registry"))
		}
		if tool == "" {
			tool = "inspect"
		}
		cacheable = r.cfg.CacheLimit > 0 && tool == "inspect" && r.registry.Cacheable(tool)
		if cacheable {
			result.Output, result.CacheHit = r.cache[input]
		}
		if !result.CacheHit {
			result.Output, err = r.registry.Run(ctx, tool, input)
		}
	case vre.RouteLLM:
		if r.provider == nil {
			return blocked("provider_missing", errors.New("runtime: no fallback provider"))
		}
		history := compression.Select(r.store.History(), axis, r.cfg.ContextLimit)
		result.Output, err = r.provider.Respond(ctx, history, input)
	}
	if ctxErr := ctx.Err(); ctxErr != nil {
		return blocked("cancelled", ctxErr)
	}
	if err != nil {
		if gate.Route == vre.RouteLLM {
			return blocked("provider_error", err)
		}
		return blocked("tool_error", err)
	}
	if cacheable && !result.CacheHit {
		r.remember(input, result.Output)
	}
	r.store.Add(contract.Message{Input: input, Output: result.Output, Axis: axis})
	return result, nil
}

func (r *Runtime) remember(input, output string) {
	if len(r.keys) == r.cfg.CacheLimit {
		delete(r.cache, r.keys[r.oldest])
		r.keys[r.oldest] = input
		r.oldest = (r.oldest + 1) % len(r.keys)
	} else {
		r.keys = append(r.keys, input)
	}
	r.cache[input] = output
}
