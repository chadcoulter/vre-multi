package memory_test

import (
	"github.com/chadcoulter/vre-multi/core/contract"
	"github.com/chadcoulter/vre-multi/core/memory"
	"testing"
)

func TestHistory(t *testing.T) {
	s := memory.New(2)
	for _, x := range []string{"a", "b", "c", "d", "e"} {
		s.Add(contract.Message{Input: x})
	}
	h := s.History()
	if len(h) != 2 || h[0].Input != "d" || h[1].Input != "e" {
		t.Fatal(h)
	}
	h[0].Input = "changed"
	if s.History()[0].Input != "d" {
		t.Fatal("aliased")
	}
	for _, n := range []int{-1, 0} {
		z := memory.New(n)
		z.Add(contract.Message{})
		if len(z.History()) != 0 {
			t.Fatal(n)
		}
	}
}
