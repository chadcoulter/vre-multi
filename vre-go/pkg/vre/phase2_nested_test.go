package vre

import "testing"

func TestPhase2SimplifiesInsideArguments(t *testing.T) {
	a := &Proposition{Name: "A"}
	withTrue := &Connective{Op: ConnectiveAnd, Left: a, Right: &Literal{Value: true}}
	wrap := func(x ASTNode) ASTNode {
		return &Function{Name: "f", Args: []ASTNode{&Proposition{Name: "P", Args: []ASTNode{x}}}}
	}
	l, r := wrap(withTrue), wrap(a)
	if !Equivalent(l, r) || SemanticCacheKey(l, nil) != SemanticCacheKey(r, nil) {
		t.Fatal("simplification stopped at argument boundary")
	}
}
