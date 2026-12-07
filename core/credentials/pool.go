// Package credentials holds independent in-memory bearer-token pools.
package credentials

import (
	"errors"
	"os"
	"regexp"
	"strings"
	"sync/atomic"
)

var bearer = regexp.MustCompile(`^[A-Za-z0-9._~+/-]+=*$`)

type Pool struct {
	tokens []string
	cursor atomic.Uint64
}

func (*Pool) String() string   { return "[redacted]" }
func (*Pool) GoString() string { return "[redacted]" }
func FromEnv(name string) (*Pool, error) {
	p := new(Pool)
	raw := os.Getenv(name)
	if raw == "" {
		return p, nil
	}
	p.tokens = strings.Split(raw, ",")
	for _, v := range p.tokens {
		if !bearer.MatchString(v) {
			return nil, errors.New("invalid bearer credential pool")
		}
	}
	return p, nil
}

// Next returns a secret for the Authorization header only. Do not log it.
func (p *Pool) Next() string {
	if len(p.tokens) == 0 {
		return ""
	}
	return p.tokens[(p.cursor.Add(1)-1)%uint64(len(p.tokens))]
}
