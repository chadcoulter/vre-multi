package vre

import (
	"fmt"
	"testing"
)

func TestParseSimple(t *testing.T) {
	text := "hello world"
	tokens := TokenizeFallback(text)
	
	ast, err := ParseTokens(tokens, text)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}
	fmt.Printf("AST: %s\n", ast.String())
}

func TestParseProposition(t *testing.T) {
	// "works" -> should parse as Proposition("works")
	text := "works"
	tokens := TokenizeFallback(text)
	
	ast, err := ParseTokens(tokens, text)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}
	fmt.Printf("AST: %s\n", ast.String())
	
	if prop, ok := ast.(*Proposition); ok {
		if prop.Name != "works" {
			t.Errorf("Expected 'works', got %s", prop.Name)
		}
	}
}

func TestNegation(t *testing.T) {
	// Test double negation elimination
	notNot := &Connective{
		Op: ConnectiveNot,
		Right: &Connective{
			Op: ConnectiveNot,
			Right: &Proposition{Name: "P"},
		},
	}
	
	result := Negate(notNot)
	if prop, ok := result.(*Proposition); ok {
		if prop.Name != "P" {
			t.Errorf("Expected P, got %s", prop.Name)
		}
	} else {
		t.Errorf("Expected Proposition, got %T", result)
	}
}

func TestDeMorgan(t *testing.T) {
	// ¬(A ∧ B) = ¬A ∨ ¬B
	and := &Connective{Op: ConnectiveAnd, Left: &Proposition{Name: "A"}, Right: &Proposition{Name: "B"}}
	notAnd := &Connective{Op: ConnectiveNot, Right: and}
	
	result := Negate(notAnd)
	or, ok := result.(*Connective)
	if !ok || or.Op != ConnectiveOr {
		t.Errorf("Expected Or, got %T", result)
	}
	
	// Check left is ¬A
	leftNot, ok := or.Left.(*Connective)
	if !ok || leftNot.Op != ConnectiveNot {
		t.Errorf("Expected Not on left")
	}
	
	// Check right is ¬B
	rightNot, ok := or.Right.(*Connective)
	if !ok || rightNot.Op != ConnectiveNot {
		t.Errorf("Expected Not on right")
	}
}

func TestQuantifierNegation(t *testing.T) {
	// ¬(∀x.P(x)) = ∃x.¬P(x)
	forall := &Quantifier{QuantType: QuantifierForall, Var: "x", Body: &Proposition{Name: "P"}}
	notForall := &Connective{Op: ConnectiveNot, Right: forall}
	
	result := Negate(notForall)
	exists, ok := result.(*Quantifier)
	if !ok || exists.QuantType != QuantifierExists {
		t.Errorf("Expected Exists quantifier, got %T", result)
	}
	
	// Check body is ¬P(x)
	notBody, ok := exists.Body.(*Connective)
	if !ok || notBody.Op != ConnectiveNot {
		t.Errorf("Expected Not in body")
	}
}

func TestSimplify(t *testing.T) {
	// P ∧ true = P
	andTrue := &Connective{Op: ConnectiveAnd, Left: &Proposition{Name: "P"}, Right: &Literal{Value: true}}
	result := Simplify(andTrue)
	if prop, ok := result.(*Proposition); ok {
		if prop.Name != "P" {
			t.Errorf("Expected P, got %s", prop.Name)
		}
	} else {
		t.Errorf("Expected Proposition, got %T", result)
	}
	
	// P ∧ false = false
	andFalse := &Connective{Op: ConnectiveAnd, Left: &Proposition{Name: "P"}, Right: &Literal{Value: false}}
	result = Simplify(andFalse)
	if lit, ok := result.(*Literal); ok {
		if toBool(lit.Value) != false {
			t.Errorf("Expected false")
		}
	} else {
		t.Errorf("Expected Literal false, got %T", result)
	}
}

func TestSubstitution(t *testing.T) {
	subst := Substitution{"x": &Proposition{Name: "P"}}
	
	// Substitute x in variable
	v := &Variable{Name: "x"}
	result := subst.Apply(v)
	if prop, ok := result.(*Proposition); ok {
		if prop.Name != "P" {
			t.Errorf("Expected P, got %s", prop.Name)
		}
	} else {
		t.Errorf("Expected Proposition, got %T", result)
	}
	
	// Substitute x in connective
	and := &Connective{Op: ConnectiveAnd, Left: &Variable{Name: "x"}, Right: &Proposition{Name: "Q"}}
	result = subst.Apply(and)
	conn, ok := result.(*Connective)
	if !ok {
		t.Errorf("Expected Connective")
	}
	if prop, ok := conn.Left.(*Proposition); ok {
		if prop.Name != "P" {
			t.Errorf("Expected P, got %s", prop.Name)
		}
	}
}

func TestAlphaEquiv(t *testing.T) {
	// ∀x.P(x) ≡ ∀y.P(y)
	forallX := &Quantifier{QuantType: QuantifierForall, Var: "x", Body: &Proposition{Name: "P", Args: []ASTNode{&Variable{Name: "x"}}}}
	forallY := &Quantifier{QuantType: QuantifierForall, Var: "y", Body: &Proposition{Name: "P", Args: []ASTNode{&Variable{Name: "y"}}}}
	
	if !AlphaEquiv(forallX, forallY) {
		t.Errorf("Expected alpha-equivalence")
	}
	
	// ∀x.P(x) ≢ ∀y.P(z)
	forallZ := &Quantifier{QuantType: QuantifierForall, Var: "y", Body: &Proposition{Name: "P", Args: []ASTNode{&Variable{Name: "z"}}}}
	if AlphaEquiv(forallX, forallZ) {
		t.Errorf("Expected non-equivalence")
	}
}

func TestFreeVars(t *testing.T) {
	// Free vars in P(x) = {x}
	prop := &Proposition{Name: "P", Args: []ASTNode{&Variable{Name: "x"}}}
	vars := FreeVars(prop)
	if len(vars) != 1 || vars[0] != "x" {
		t.Errorf("Expected [x], got %v", vars)
	}
	
	// Free vars in ∀x.P(x) = {}
	quant := &Quantifier{QuantType: QuantifierForall, Var: "x", Body: &Proposition{Name: "P", Args: []ASTNode{&Variable{Name: "x"}}}}
	vars = FreeVars(quant)
	if len(vars) != 0 {
		t.Errorf("Expected [], got %v", vars)
	}
	
	// Free vars in ∀x.P(y) = {y}
	quant = &Quantifier{QuantType: QuantifierForall, Var: "x", Body: &Proposition{Name: "P", Args: []ASTNode{&Variable{Name: "y"}}}}
	vars = FreeVars(quant)
	if len(vars) != 1 || vars[0] != "y" {
		t.Errorf("Expected [y], got %v", vars)
	}
}

func TestEval(t *testing.T) {
	eval := NewEvaluator()
	eval.SetVar("x", true)
	eval.SetVar("y", false)
	
	// Test variable
	v := &Variable{Name: "x"}
	result, err := eval.Eval(v)
	if err != nil {
		t.Fatalf("Eval error: %v", err)
	}
	if toBool(result) != true {
		t.Errorf("Expected true, got %v", result)
	}
	
	// Test connective
	and := &Connective{Op: ConnectiveAnd, Left: &Variable{Name: "x"}, Right: &Variable{Name: "y"}}
	result, err = eval.Eval(and)
	if err != nil {
		t.Fatalf("Eval error: %v", err)
	}
	if toBool(result) != false {
		t.Errorf("Expected false, got %v", result)
	}
}