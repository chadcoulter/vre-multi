// Package tools dispatches only explicitly registered, statically linked Go tools.
package tools

import (
	"context"
	"errors"
	"fmt"
	"github.com/chadcoulter/vre-multi/core/contract"
	"reflect"
	"regexp"
	"sync"
	"time"
)

var safeName = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,63}$`)

type entry struct {
	tool      contract.Tool
	cacheable bool
}
type Registry struct {
	mu      sync.RWMutex
	entries map[string]entry
}

func New() *Registry { return &Registry{} }

// Register installs a trusted tool. Re-registering the same comparable tool is
// harmless; a different implementation may never replace an existing name.
func (r *Registry) Register(t contract.Tool) error { return r.register(t, false) }
func (r *Registry) register(t contract.Tool, builtin bool) error {
	if r == nil || t == nil {
		return errors.New("nil registry or tool")
	}
	v := reflect.ValueOf(t)
	switch v.Kind() {
	case reflect.Pointer, reflect.Func, reflect.Map, reflect.Slice, reflect.Chan:
		if v.IsNil() {
			return errors.New("nil tool")
		}
	}
	n := t.Name()
	if !safeName.MatchString(n) {
		return fmt.Errorf("invalid tool name %q", n)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if old, ok := r.entries[n]; ok {
		if old.cacheable == builtin && v.Comparable() && reflect.ValueOf(old.tool).Comparable() && old.tool == t {
			return nil
		}
		return fmt.Errorf("tool %q already registered", n)
	}
	if r.entries == nil {
		r.entries = make(map[string]entry)
	}
	r.entries[n] = entry{t, builtin}
	return nil
}
func (r *Registry) Cacheable(name string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.entries[name].cacheable
}

// Run passes the earlier of the caller's deadline and the registry ceiling to
// the tool. Native tools must cooperate with cancellation; this is not isolation.
func (r *Registry) Run(ctx context.Context, name, input string) (string, error) {
	if ctx == nil {
		return "", errors.New("nil tool context")
	}
	r.mu.RLock()
	e, ok := r.entries[name]
	r.mu.RUnlock()
	if !ok {
		return "", fmt.Errorf("unknown tool %q", name)
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := ctx.Err(); err != nil {
		return "", err
	}
	out, err := e.tool.Run(ctx, input)
	if cause := ctx.Err(); cause != nil {
		return "", cause
	}
	return out, err
}
