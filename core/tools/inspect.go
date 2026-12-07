package tools

import (
	"context"
	"encoding/json"
	"errors"
	"vre-go/pkg/vre"
)

// RegisterInspect installs only the linked, deterministic implementation. No
// caller-supplied tool can opt itself into caching by claiming its name.
func (r *Registry) RegisterInspect() error { return r.register(inspect{}, true) }

type inspect struct{}

func (inspect) Name() string { return "inspect" }
func (inspect) Run(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if len(input) > 8192 {
		return "", errors.New("inspect input exceeds 8192 bytes")
	}
	t := vre.Tokenize(input)
	axis, name := vre.DominantAxis(t.Tokens)
	b, err := json.Marshal(struct {
		Tokens   []uint32 `json:"tokens"`
		Axis     uint8    `json:"axis"`
		AxisName string   `json:"axis_name"`
	}{Tokens: t.Tokens, Axis: axis, AxisName: name})
	return string(b), err
}
