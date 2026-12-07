// Run from vre-go: go run ../vre-test-suite/phase3_reference.go
package main

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"vre-go/pkg/vre"
)

type classifier string

func (c classifier) Classify(context.Context, string) (vre.SafetyVerdict, error) {
	switch c {
	case "allow":
		return vre.SafetyAllow, nil
	case "deny":
		return vre.SafetyDeny, nil
	case "error":
		return vre.SafetyAllow, errors.New("fixture error")
	}
	return vre.SafetyUnknown, nil
}

type vector struct {
	Text       string
	Repeat     int
	Classifier string
	Route      vre.Route
	Reason     string
	Safety     vre.SafetyVerdict
	HasRecord  bool
	Confidence vre.Confidence
}

func main() {
	var vs []vector
	for _, input := range []struct {
		text string
		n    int
	}{{"aaaa", 1}, {"a", 1}, {"", 1}, {"  ", 1}, {"A or B", 1}, {"a ∧ b", 1}, {"hello world", 1}, {"aa bb", 1}, {"aa\tbb\n", 1}, {"foo\u00a0bar", 1}, {"aaaa ", 64}, {"aaaa ", 65}, {"x", 8192}, {"β", 4097}} {
		for _, mode := range []string{"allow", "deny", "unknown", "error", "missing", "cancelled"} {
			ctx, cancel := context.WithCancel(context.Background())
			var c vre.SafetyClassifier = classifier(mode)
			if mode == "missing" {
				c = nil
			}
			if mode == "cancelled" {
				cancel()
			}
			g := vre.ProactiveTokenizeGated(ctx, strings.Repeat(input.text, input.n), c)
			cancel()
			vs = append(vs, vector{input.text, input.n, mode, g.Route, g.Reason, g.Safety, g.Record != nil, g.Confidence})
		}
	}
	e := json.NewEncoder(os.Stdout)
	e.SetIndent("", "  ")
	if err := e.Encode(vs); err != nil {
		panic(err)
	}
}
