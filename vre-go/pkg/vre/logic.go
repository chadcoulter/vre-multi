package vre

// Logic - connective/quantifier transformations (De Morgan, etc.)

// Negate applies De Morgan's laws to push negation inward
func Negate(node ASTNode) ASTNode {
	switch n := node.(type) {
	case *Connective:
		if n.Op == ConnectiveNot {
			// Double negation elimination: ¬(¬P) = P
			if inner, ok := n.Right.(*Connective); ok && inner.Op == ConnectiveNot {
				return inner.Right
			}
			// ¬(P ∧ Q) = ¬P ∨ ¬Q
			if inner, ok := n.Right.(*Connective); ok && inner.Op == ConnectiveAnd {
				return &Connective{
					Op: ConnectiveOr,
					Left:  &Connective{Op: ConnectiveNot, Right: inner.Left},
					Right: &Connective{Op: ConnectiveNot, Right: inner.Right},
				}
			}
			// ¬(P ∨ Q) = ¬P ∧ ¬Q
			if inner, ok := n.Right.(*Connective); ok && inner.Op == ConnectiveOr {
				return &Connective{
					Op: ConnectiveAnd,
					Left:  &Connective{Op: ConnectiveNot, Right: inner.Left},
					Right: &Connective{Op: ConnectiveNot, Right: inner.Right},
				}
			}
			// ¬(P → Q) = P ∧ ¬Q
			if inner, ok := n.Right.(*Connective); ok && inner.Op == ConnectiveImplies {
				return &Connective{
					Op: ConnectiveAnd,
					Left:  inner.Left,
					Right: &Connective{Op: ConnectiveNot, Right: inner.Right},
				}
			}
			// ¬(P ↔ Q) = (P ∧ ¬Q) ∨ (¬P ∧ Q)
			if inner, ok := n.Right.(*Connective); ok && inner.Op == ConnectiveIff {
				return &Connective{
					Op: ConnectiveOr,
					Left: &Connective{
						Op: ConnectiveAnd,
						Left:  inner.Left,
						Right: &Connective{Op: ConnectiveNot, Right: inner.Right},
					},
					Right: &Connective{
						Op: ConnectiveAnd,
						Left:  &Connective{Op: ConnectiveNot, Right: inner.Left},
						Right: inner.Right,
					},
				}
			}
			// ¬(∀x.P) = ∃x.¬P
			if quant, ok := n.Right.(*Quantifier); ok && quant.QuantType == QuantifierForall {
				return &Quantifier{
					QuantType: QuantifierExists,
					Var:       quant.Var,
					Body:      &Connective{Op: ConnectiveNot, Right: quant.Body},
				}
			}
			// ¬(∃x.P) = ∀x.¬P
			if quant, ok := n.Right.(*Quantifier); ok && quant.QuantType == QuantifierExists {
				return &Quantifier{
					QuantType: QuantifierForall,
					Var:       quant.Var,
					Body:      &Connective{Op: ConnectiveNot, Right: quant.Body},
				}
			}
			return node // already in negation normal form
		}
		// For other connectives, negate both sides
		return &Connective{
			Op:    ConnectiveNot,
			Right: node,
		}

	case *Quantifier:
		// Already handled in ¬(∀/∃) case above
		return &Connective{Op: ConnectiveNot, Right: node}

	default:
		return &Connective{Op: ConnectiveNot, Right: node}
	}
}

// Simplify applies basic logical simplifications
func Simplify(node ASTNode) ASTNode {
	switch n := node.(type) {
	case *Connective:
		switch n.Op {
		case ConnectiveAnd:
			// P ∧ true = P, P ∧ false = false
			if isLiteralTrue(n.Right) {
				return n.Left
			}
			if isLiteralFalse(n.Right) {
				return &Literal{Value: false}
			}
			if isLiteralTrue(n.Left) {
				return n.Right
			}
			if isLiteralFalse(n.Left) {
				return &Literal{Value: false}
			}
			// Idempotent: P ∧ P = P
			if equal(n.Left, n.Right) {
				return n.Left
			}
			return &Connective{
				Op:    ConnectiveAnd,
				Left:  Simplify(n.Left),
				Right: Simplify(n.Right),
			}

		case ConnectiveOr:
			if isLiteralFalse(n.Right) {
				return n.Left
			}
			if isLiteralTrue(n.Right) {
				return &Literal{Value: true}
			}
			if isLiteralFalse(n.Left) {
				return n.Right
			}
			if isLiteralTrue(n.Left) {
				return &Literal{Value: true}
			}
			if equal(n.Left, n.Right) {
				return n.Left
			}
			return &Connective{
				Op:    ConnectiveOr,
				Left:  Simplify(n.Left),
				Right: Simplify(n.Right),
			}

		case ConnectiveImplies:
			// P → true = true, P → false = ¬P, true → Q = Q, false → Q = true
			if isLiteralTrue(n.Right) {
				return &Literal{Value: true}
			}
			if isLiteralFalse(n.Right) {
				return &Connective{Op: ConnectiveNot, Right: n.Left}
			}
			if isLiteralTrue(n.Left) {
				return n.Right
			}
			if isLiteralFalse(n.Left) {
				return &Literal{Value: true}
			}
			return &Connective{
				Op:    ConnectiveImplies,
				Left:  Simplify(n.Left),
				Right: Simplify(n.Right),
			}

		case ConnectiveIff:
			if equal(n.Left, n.Right) {
				return &Literal{Value: true}
			}
			if isLiteralTrue(n.Left) {
				return n.Right
			}
			if isLiteralTrue(n.Right) {
				return n.Left
			}
			if isLiteralFalse(n.Left) {
				return &Connective{Op: ConnectiveNot, Right: n.Right}
			}
			if isLiteralFalse(n.Right) {
				return &Connective{Op: ConnectiveNot, Right: n.Left}
			}
			return &Connective{
				Op:    ConnectiveIff,
				Left:  Simplify(n.Left),
				Right: Simplify(n.Right),
			}

		case ConnectiveNot:
			return Negate(Simplify(n.Right))
		}
		return node

	case *Quantifier:
		return &Quantifier{
			QuantType: n.QuantType,
			Var:       n.Var,
			Body:      Simplify(n.Body),
		}

	case *Conditional:
		return &Conditional{
			Condition:  Simplify(n.Condition),
			ThenBranch: Simplify(n.ThenBranch),
			ElseBranch: Simplify(n.ElseBranch),
		}

	default:
		return node
	}
}

// toNNF converts to Negation Normal Form (negations only on literals)
func ToNNF(node ASTNode) ASTNode {
	return Negate(Simplify(node))
}

// equal checks structural equality of AST nodes
func equal(a, b ASTNode) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return a.String() == b.String()
}

func isLiteralTrue(node ASTNode) bool {
	if lit, ok := node.(*Literal); ok {
		return toBool(lit.Value)
	}
	return false
}

func isLiteralFalse(node ASTNode) bool {
	if lit, ok := node.(*Literal); ok {
		return !toBool(lit.Value)
	}
	return false
}

// DeMorgan applies De Morgan's laws: ¬(A ∧ B) = ¬A ∨ ¬B, ¬(A ∨ B) = ¬A ∧ ¬B
func DeMorgan(node ASTNode) ASTNode {
	return Negate(node) // Negate already applies De Morgan
}

// Distribute distributes AND over OR: A ∧ (B ∨ C) = (A ∧ B) ∨ (A ∧ C)
func Distribute(node ASTNode) ASTNode {
	switch n := node.(type) {
	case *Connective:
		if n.Op == ConnectiveAnd {
			// A ∧ (B ∨ C) = (A ∧ B) ∨ (A ∧ C)
			if or, ok := n.Right.(*Connective); ok && or.Op == ConnectiveOr {
				return &Connective{
					Op: ConnectiveOr,
					Left: &Connective{Op: ConnectiveAnd, Left: n.Left, Right: or.Left},
					Right: &Connective{Op: ConnectiveAnd, Left: n.Left, Right: or.Right},
				}
			}
			if or, ok := n.Left.(*Connective); ok && or.Op == ConnectiveOr {
				return &Connective{
					Op: ConnectiveOr,
					Left: &Connective{Op: ConnectiveAnd, Left: or.Left, Right: n.Right},
					Right: &Connective{Op: ConnectiveAnd, Left: or.Right, Right: n.Right},
				}
			}
		}
	}
	return node
}

// toCNF converts to Conjunctive Normal Form
func ToCNF(node ASTNode) ASTNode {
	nnf := ToNNF(node)
	// Apply distribution until fixed point
	prev := ""
	for {
		dist := Distribute(nnf)
		s := dist.String()
		if s == prev {
			break
		}
		prev = s
		nnf = dist
	}
	return Simplify(nnf)
}

// toDNF converts to Disjunctive Normal Form
func ToDNF(node ASTNode) ASTNode {
	nnf := ToNNF(node)
	// Distribute OR over AND
	prev := ""
	for {
		// Apply dual distribution
		dist := distributeOrOverAnd(nnf)
		s := dist.String()
		if s == prev {
			break
		}
		prev = s
		nnf = dist
	}
	return Simplify(nnf)
}

func distributeOrOverAnd(node ASTNode) ASTNode {
	switch n := node.(type) {
	case *Connective:
		if n.Op == ConnectiveOr {
			// A ∨ (B ∧ C) = (A ∨ B) ∧ (A ∨ C)
			if and, ok := n.Right.(*Connective); ok && and.Op == ConnectiveAnd {
				return &Connective{
					Op: ConnectiveAnd,
					Left: &Connective{Op: ConnectiveOr, Left: n.Left, Right: and.Left},
					Right: &Connective{Op: ConnectiveOr, Left: n.Left, Right: and.Right},
				}
			}
			if and, ok := n.Left.(*Connective); ok && and.Op == ConnectiveAnd {
				return &Connective{
					Op: ConnectiveAnd,
					Left: &Connective{Op: ConnectiveOr, Left: and.Left, Right: n.Right},
					Right: &Connective{Op: ConnectiveOr, Left: and.Right, Right: n.Right},
				}
			}
		}
	}
	return node
}