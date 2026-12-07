package skills_test

import (
	"context"
	"encoding/json"
	"github.com/chadcoulter/vre-multi/core/skills"
	"github.com/chadcoulter/vre-multi/core/tools"
	"reflect"
	"testing"
	"vre-go/pkg/vre"
)

func TestInspect(t *testing.T) {
	r := tools.New()
	for i := 0; i < 2; i++ {
		if err := skills.Install(r); err != nil {
			t.Fatal(err)
		}
	}
	if !r.Cacheable("inspect") {
		t.Fatal("inspect not cacheable")
	}
	s, err := r.Run(context.Background(), "inspect", "Hello!")
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		Tokens []uint32
		Axis   uint8
	}
	if err = json.Unmarshal([]byte(s), &got); err != nil {
		t.Fatal(err)
	}
	want := vre.Tokenize("Hello!").Tokens
	ax, _ := vre.DominantAxis(want)
	if !reflect.DeepEqual(got.Tokens, want) || got.Axis != ax {
		t.Fatal(s)
	}
}
