package vre

import "testing"

func TestBindingCapture(t *testing.T) {
	x := &Variable{Name: "x"}
	y := &Variable{Name: "y"}
	q := &Quantifier{Var: "y", Body: &Function{Name: "f", Args: []ASTNode{x, y}}}
	vs := FreeVars(Substitute(q, "x", y))
	if len(vs) != 1 || vs[0] != "y" {
		t.Fatal(vs)
	}
	z := &Variable{Name: "z"}
	if (Substitution{"x": y}).Compose(Substitution{"x": z}).Apply(x) != z {
		t.Fatal("composition")
	}
}
