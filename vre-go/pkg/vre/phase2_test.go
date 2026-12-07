package vre

import (
	"testing"
)

// TestCanonicalize tests AST canonicalization
func TestCanonicalize(t *testing.T) {
	// Test commutative: A ∧ B ≡ B ∧ A
	andAB := &Connective{Op: ConnectiveAnd, Left: &Proposition{Name: "A"}, Right: &Proposition{Name: "B"}}
	andBA := &Connective{Op: ConnectiveAnd, Left: &Proposition{Name: "B"}, Right: &Proposition{Name: "A"}}

	canonAB := Canonicalize(andAB)
	canonBA := Canonicalize(andBA)

	if canonAB.String() != canonBA.String() {
		t.Errorf("Commutative failed: %s != %s", canonAB.String(), canonBA.String())
	}

	// Test commutative OR
	orAB := &Connective{Op: ConnectiveOr, Left: &Proposition{Name: "A"}, Right: &Proposition{Name: "B"}}
	orBA := &Connective{Op: ConnectiveOr, Left: &Proposition{Name: "B"}, Right: &Proposition{Name: "A"}}

	canonOrAB := Canonicalize(orAB)
	canonOrBA := Canonicalize(orBA)

	if canonOrAB.String() != canonOrBA.String() {
		t.Errorf("Commutative OR failed: %s != %s", canonOrAB.String(), canonOrBA.String())
	}
}

// TestFlattenAssociative tests associativity flattening
func TestFlattenAssociative(t *testing.T) {
	// (A ∧ B) ∧ C → A ∧ B ∧ C
	andABC := &Connective{
		Op: ConnectiveAnd,
		Left: &Connective{
			Op:    ConnectiveAnd,
			Left:  &Proposition{Name: "A"},
			Right: &Proposition{Name: "B"},
		},
		Right: &Proposition{Name: "C"},
	}

	flattened := FlattenAssociative(andABC)
	// Should have all three at same level
	props := collectOperands(flattened, ConnectiveAnd)
	if len(props) != 3 {
		t.Errorf("Expected 3 operands, got %d: %s", len(props), flattened.String())
	}

	// (A ∨ B) ∨ C → A ∨ B ∨ C
	orABC := &Connective{
		Op: ConnectiveOr,
		Left: &Connective{
			Op:    ConnectiveOr,
			Left:  &Proposition{Name: "A"},
			Right: &Proposition{Name: "B"},
		},
		Right: &Proposition{Name: "C"},
	}

	flattened = FlattenAssociative(orABC)
	props = collectOperands(flattened, ConnectiveOr)
	if len(props) != 3 {
		t.Errorf("Expected 3 operands, got %d: %s", len(props), flattened.String())
	}
}

// TestSortCommutative tests sorting of commutative operands
func TestSortCommutative(t *testing.T) {
	// B ∧ A should become A ∧ B after canonicalization
	andBA := &Connective{Op: ConnectiveAnd, Left: &Proposition{Name: "B"}, Right: &Proposition{Name: "A"}}
	canon := Canonicalize(andBA)

	// Should be sorted alphabetically: A ∧ B
	if canon.String() != "(A ∧ B)" {
		t.Errorf("Expected (A ∧ B), got %s", canon.String())
	}
}

// TestAlphaNormalize tests alpha-equivalence normalization
func TestAlphaNormalize(t *testing.T) {
	// ∀x.P(x) should become ∀v0.P(v0)
	forallX := &Quantifier{
		QuantType: QuantifierForall,
		Var:       "x",
		Body:      &Proposition{Name: "P", Args: []ASTNode{&Variable{Name: "x"}}},
	}

	normalized := AlphaNormalize(forallX)
	if quant, ok := normalized.(*Quantifier); ok {
		if quant.Var != "v0" {
			t.Errorf("Expected v0, got %s", quant.Var)
		}
		if prop, ok := quant.Body.(*Proposition); ok {
			if len(prop.Args) == 1 {
				if v, ok := prop.Args[0].(*Variable); ok {
					if v.Name != "v0" {
						t.Errorf("Expected v0 in body, got %s", v.Name)
					}
				}
			}
		}
	} else {
		t.Errorf("Expected Quantifier")
	}

	// ∀y.P(y) should also become ∀v0.P(v0)
	forallY := &Quantifier{
		QuantType: QuantifierForall,
		Var:       "y",
		Body:      &Proposition{Name: "P", Args: []ASTNode{&Variable{Name: "y"}}},
	}

	normalizedY := AlphaNormalize(forallY)
	if !Equivalent(normalized, normalizedY) {
		t.Errorf("Alpha normalization failed for different bound vars")
	}
}

// TestEquivalent tests semantic equivalence
func TestEquivalent(t *testing.T) {
	// Commutative equivalence
	andAB := &Connective{Op: ConnectiveAnd, Left: &Proposition{Name: "A"}, Right: &Proposition{Name: "B"}}
	andBA := &Connective{Op: ConnectiveAnd, Left: &Proposition{Name: "B"}, Right: &Proposition{Name: "A"}}

	if !Equivalent(andAB, andBA) {
		t.Errorf("Expected commutative equivalence")
	}

	// De Morgan equivalence
	notAnd := &Connective{Op: ConnectiveNot, Right: &Connective{Op: ConnectiveAnd, Left: &Proposition{Name: "A"}, Right: &Proposition{Name: "B"}}}
	orNot := &Connective{Op: ConnectiveOr, Left: &Connective{Op: ConnectiveNot, Right: &Proposition{Name: "A"}}, Right: &Connective{Op: ConnectiveNot, Right: &Proposition{Name: "B"}}}

	if !Equivalent(notAnd, orNot) {
		t.Errorf("Expected De Morgan equivalence")
	}

	// Associative equivalence
	andABC := &Connective{
		Op: ConnectiveAnd,
		Left: &Connective{
			Op:    ConnectiveAnd,
			Left:  &Proposition{Name: "A"},
			Right: &Proposition{Name: "B"},
		},
		Right: &Proposition{Name: "C"},
	}
	andBCA := &Connective{
		Op: ConnectiveAnd,
		Left: &Proposition{Name: "A"},
		Right: &Connective{
			Op:    ConnectiveAnd,
			Left:  &Proposition{Name: "B"},
			Right: &Proposition{Name: "C"},
		},
	}

	if !Equivalent(andABC, andBCA) {
		t.Errorf("Expected associative equivalence")
	}

	// Alpha equivalence
	forallX := &Quantifier{QuantType: QuantifierForall, Var: "x", Body: &Proposition{Name: "P", Args: []ASTNode{&Variable{Name: "x"}}}}
	forallY := &Quantifier{QuantType: QuantifierForall, Var: "y", Body: &Proposition{Name: "P", Args: []ASTNode{&Variable{Name: "y"}}}}

	if !Equivalent(forallX, forallY) {
		t.Errorf("Expected alpha equivalence")
	}
}

// TestSemanticCacheKey tests semantic cache key generation
func TestSemanticCacheKey(t *testing.T) {
	secret := []byte("test-secret")

	// Commutative should have same cache key
	andAB := &Connective{Op: ConnectiveAnd, Left: &Proposition{Name: "A"}, Right: &Proposition{Name: "B"}}
	andBA := &Connective{Op: ConnectiveAnd, Left: &Proposition{Name: "B"}, Right: &Proposition{Name: "A"}}

	keyAB := SemanticCacheKey(andAB, secret)
	keyBA := SemanticCacheKey(andBA, secret)

	if keyAB != keyBA {
		t.Errorf("Expected same cache key for commutative: %s != %s", keyAB, keyBA)
	}

	// Alpha equivalent should have same cache key
	forallX := &Quantifier{QuantType: QuantifierForall, Var: "x", Body: &Proposition{Name: "P", Args: []ASTNode{&Variable{Name: "x"}}}}
	forallY := &Quantifier{QuantType: QuantifierForall, Var: "y", Body: &Proposition{Name: "P", Args: []ASTNode{&Variable{Name: "y"}}}}

	keyX := SemanticCacheKey(forallX, secret)
	keyY := SemanticCacheKey(forallY, secret)

	if keyX != keyY {
		t.Errorf("Expected same cache key for alpha-equivalent: %s != %s", keyX, keyY)
	}
}

// TestConvenienceEquivs tests convenience equivalence functions
func TestConvenienceEquivs(t *testing.T) {
	andAB := &Connective{Op: ConnectiveAnd, Left: &Proposition{Name: "A"}, Right: &Proposition{Name: "B"}}
	andBA := &Connective{Op: ConnectiveAnd, Left: &Proposition{Name: "B"}, Right: &Proposition{Name: "A"}}

	if !CommutativeEquiv(andAB, andBA) {
		t.Errorf("CommutativeEquiv failed")
	}

	if !DeMorganEquiv(
		&Connective{Op: ConnectiveNot, Right: &Connective{Op: ConnectiveAnd, Left: &Proposition{Name: "A"}, Right: &Proposition{Name: "B"}}},
		&Connective{Op: ConnectiveOr, Left: &Connective{Op: ConnectiveNot, Right: &Proposition{Name: "A"}}, Right: &Connective{Op: ConnectiveNot, Right: &Proposition{Name: "B"}}},
	) {
		t.Errorf("DeMorganEquiv failed")
	}

	if !AssociativeEquiv(
		&Connective{Op: ConnectiveAnd, Left: &Proposition{Name: "A"}, Right: &Connective{Op: ConnectiveAnd, Left: &Proposition{Name: "B"}, Right: &Proposition{Name: "C"}}},
		&Connective{Op: ConnectiveAnd, Left: &Connective{Op: ConnectiveAnd, Left: &Proposition{Name: "A"}, Right: &Proposition{Name: "B"}}, Right: &Proposition{Name: "C"}},
	) {
		t.Errorf("AssociativeEquiv failed")
	}

	forallX := &Quantifier{QuantType: QuantifierForall, Var: "x", Body: &Proposition{Name: "P", Args: []ASTNode{&Variable{Name: "x"}}}}
	forallY := &Quantifier{QuantType: QuantifierForall, Var: "y", Body: &Proposition{Name: "P", Args: []ASTNode{&Variable{Name: "y"}}}}

	if !AlphaEquiv(forallX, forallY) {
		t.Errorf("AlphaEquiv failed")
	}
}