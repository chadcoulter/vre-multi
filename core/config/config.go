// Package config reads local runtime settings, never credential values.
package config

import (
	"errors"
	"net/netip"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	HistoryLimit, ContextLimit, CacheLimit int
	SafetyURL, ReasoningURL                string
	Timeout                                time.Duration
}

const DefaultTimeout = 10 * time.Second
const MaxTimeout = 2 * time.Minute

// ValidateEndpoint permits cleartext only on literal loopback IP addresses.
func ValidateEndpoint(raw string) error {
	if raw == "" {
		return nil
	}
	u, e := url.Parse(raw)
	if e == nil && u.Hostname() != "" && u.User == nil && !strings.ContainsAny(raw, "?#") && u.Opaque == "" {
		ip, _ := netip.ParseAddr(u.Hostname())
		if u.Scheme == "https" || (u.Scheme == "http" && ip.IsLoopback()) {
			return nil
		}
	}
	return errors.New("invalid provider endpoint")
}
func Load() (Config, error) {
	c := Config{HistoryLimit: 64, ContextLimit: 16, CacheLimit: 256, Timeout: DefaultTimeout, SafetyURL: os.Getenv("HERMES_GO_SAFETY_URL"), ReasoningURL: os.Getenv("HERMES_GO_REASONING_URL")}
	for _, v := range []struct {
		k string
		p *int
	}{{"HISTORY_LIMIT", &c.HistoryLimit}, {"CONTEXT_LIMIT", &c.ContextLimit}, {"CACHE_LIMIT", &c.CacheLimit}} {
		if raw, ok := os.LookupEnv("HERMES_GO_" + v.k); ok {
			n, e := strconv.Atoi(raw)
			if e != nil || n < 1 || n > 65536 {
				return Config{}, errors.New("invalid HERMES_GO_" + v.k)
			}
			*v.p = n
		}
	}
	if raw, ok := os.LookupEnv("HERMES_GO_TIMEOUT"); ok {
		d, e := time.ParseDuration(raw)
		if e != nil || d <= 0 || d > MaxTimeout {
			return Config{}, errors.New("invalid HERMES_GO_TIMEOUT")
		}
		c.Timeout = d
	}
	for _, s := range []string{c.SafetyURL, c.ReasoningURL} {
		if e := ValidateEndpoint(s); e != nil {
			return Config{}, e
		}
	}
	return c, nil
}
