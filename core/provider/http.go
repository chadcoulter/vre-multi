// Package provider implements the optional safety and reasoning JSON endpoints.
package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"github.com/chadcoulter/vre-multi/core/config"
	"github.com/chadcoulter/vre-multi/core/contract"
	"github.com/chadcoulter/vre-multi/core/credentials"
	"io"
	"mime"
	"net"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"
	"vre-go/pkg/vre"
)

const maxResponse = 1 << 20

var invalid = errors.New("invalid provider response")

// Direct connections only: do not entrust prompts or keys to an environment proxy.
var client = &http.Client{Transport: &http.Transport{DialContext: (&net.Dialer{Timeout: 5 * time.Second, KeepAlive: 30 * time.Second}).DialContext, TLSHandshakeTimeout: 5 * time.Second, IdleConnTimeout: 30 * time.Second, MaxResponseHeaderBytes: 32 << 10, DisableCompression: true}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

type endpoint struct {
	url     string
	pool    *credentials.Pool
	timeout time.Duration
}
type safety struct{ *endpoint }
type reasoning struct{ *endpoint }

func New(c config.Config) (vre.SafetyClassifier, contract.Provider, error) {
	if c.Timeout == 0 {
		c.Timeout = config.DefaultTimeout
	}
	if c.Timeout < 0 || c.Timeout > config.MaxTimeout {
		return nil, nil, errors.New("invalid provider timeout")
	}
	makeEndpoint := func(url, env string) (*endpoint, error) {
		if url == "" {
			return nil, nil
		}
		if err := config.ValidateEndpoint(url); err != nil {
			return nil, err
		}
		p, err := credentials.FromEnv(env)
		if err != nil {
			return nil, err
		}
		return &endpoint{url, p, c.Timeout}, nil
	}
	a, e := makeEndpoint(c.SafetyURL, "HERMES_GO_SAFETY_TOKENS")
	if e != nil {
		return nil, nil, e
	}
	b, e := makeEndpoint(c.ReasoningURL, "HERMES_GO_REASONING_TOKENS")
	if e != nil {
		return nil, nil, e
	}
	var s vre.SafetyClassifier
	var r contract.Provider
	if a != nil {
		s = safety{a}
	}
	if b != nil {
		r = reasoning{b}
	}
	return s, r, nil
}

// singleString accepts exactly one case-sensitive field. Struct decoding silently
// accepts repeated or case-folded verdicts, which is unsafe for a safety gate.
func singleString(data []byte, field string) (string, error) {
	if !utf8.Valid(data) {
		return "", invalid
	}
	d := json.NewDecoder(bytes.NewReader(data))
	open, e := d.Token()
	if e != nil || open != json.Delim('{') {
		return "", invalid
	}
	key, e := d.Token()
	if e != nil || key != field {
		return "", invalid
	}
	value, e := d.Token()
	s, ok := value.(string)
	if e != nil || !ok {
		return "", invalid
	}
	close, e := d.Token()
	if e != nil || close != json.Delim('}') {
		return "", invalid
	}
	if _, e = d.Token(); e != io.EOF {
		return "", invalid
	}
	return s, nil
}
func (p *endpoint) post(ctx context.Context, payload any, field string) (string, error) {
	if ctx == nil {
		return "", errors.New("missing provider context")
	}
	ctx, cancel := context.WithTimeout(ctx, p.timeout)
	defer cancel()
	if e := ctx.Err(); e != nil {
		return "", e
	}
	data, e := json.Marshal(payload)
	if e != nil {
		return "", errors.New("invalid provider request")
	}
	req, e := http.NewRequestWithContext(ctx, http.MethodPost, p.url, bytes.NewReader(data))
	if e != nil {
		return "", errors.New("invalid provider request")
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	if token := p.pool.Next(); token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, e := client.Do(req)
	if e != nil {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		return "", errors.New("provider unavailable")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", errors.New("provider returned unsuccessful status")
	}
	typ, _, e := mime.ParseMediaType(resp.Header.Get("Content-Type"))
	if e != nil || typ != "application/json" {
		return "", invalid
	}
	body, e := io.ReadAll(io.LimitReader(resp.Body, maxResponse+1))
	if e != nil || len(body) > maxResponse {
		return "", invalid
	}
	s, e := singleString(body, field)
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	return s, e
}
func (s safety) Classify(ctx context.Context, input string) (vre.SafetyVerdict, error) {
	v, e := s.post(ctx, struct {
		Input string `json:"input"`
	}{input}, "verdict")
	if e != nil {
		return vre.SafetyUnknown, e
	}
	switch v {
	case "allow":
		return vre.SafetyAllow, nil
	case "deny":
		return vre.SafetyDeny, nil
	}
	return vre.SafetyUnknown, invalid
}

type turn struct {
	Input  string `json:"input"`
	Output string `json:"output"`
	Axis   uint8  `json:"axis"`
}

func (r reasoning) Respond(ctx context.Context, history []contract.Message, input string) (string, error) {
	turns := make([]turn, len(history))
	for i, m := range history {
		turns[i] = turn{m.Input, m.Output, m.Axis}
	}
	v, e := r.post(ctx, struct {
		Input   string `json:"input"`
		History []turn `json:"history"`
	}{input, turns}, "output")
	if e != nil {
		return "", e
	}
	if strings.TrimSpace(v) == "" {
		return "", invalid
	}
	return v, nil
}
