package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestCLIBlockAndContinue(t *testing.T) {
	for _, entry := range os.Environ() {
		k, _, _ := strings.Cut(entry, "=")
		if strings.HasPrefix(k, "HERMES_GO_") {
			t.Setenv(k, "")
		}
	}
	var out bytes.Buffer
	err := run(context.Background(), nil, strings.NewReader(strings.Repeat("x", 65536)+"\naaaa\r\n"), &out, &out)
	if err != nil {
		t.Fatal(err)
	}
	dec := json.NewDecoder(&out)
	for _, reason := range []string{"input_limit", "classifier_missing"} {
		var got struct{ Route, Reason string }
		if err := dec.Decode(&got); err != nil || got.Route != "block" || got.Reason != reason {
			t.Fatalf("%+v %v", got, err)
		}
	}
}
