package compression_test

import (
	"github.com/chadcoulter/vre-multi/core/compression"
	"github.com/chadcoulter/vre-multi/core/contract"
	"reflect"
	"testing"
)

func TestSelect(t *testing.T) {
	h := []contract.Message{{Input: "a", Axis: 1}, {Input: "b", Axis: 1}, {Input: "c", Axis: 0}, {Input: "d", Axis: 2}}
	for _, tc := range []struct {
		axis uint8
		n    int
		want []contract.Message
	}{{1, 1, h[1:2]}, {1, 3, []contract.Message{h[0], h[1], h[3]}}, {0, 2, h[2:]}, {2, 0, nil}, {2, 10, h}} {
		got := compression.Select(h, tc.axis, tc.n)
		if !reflect.DeepEqual(got, tc.want) {
			t.Fatal(tc, got)
		}
	}
	compression.Select(h, 1, 10)[0].Input = "modified"
	if h[0].Input != "a" {
		t.Fatal("aliased")
	}
}
