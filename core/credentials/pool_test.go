package credentials

import (
	"fmt"
	"strings"
	"testing"
)

func TestPool(t *testing.T) {
	t.Setenv("HERMES_GO_SAFETY_TOKENS", "private1,private2")
	p, e := FromEnv("HERMES_GO_SAFETY_TOKENS")
	if e != nil {
		t.Fatal(e)
	}
	for _, s := range []string{"private1", "private2", "private1"} {
		if p.Next() != s {
			t.Fatal("bad rotation")
		}
	}
	if strings.Contains(fmt.Sprintf("%v %+v %#v", p, p, p), "private") {
		t.Fatal("format leaked")
	}
	t.Setenv("HERMES_GO_SAFETY_TOKENS", "private key")
	_, e = FromEnv("HERMES_GO_SAFETY_TOKENS")
	if e == nil || strings.Contains(e.Error(), "private") {
		t.Fatal("unsafe credential handling")
	}
}
