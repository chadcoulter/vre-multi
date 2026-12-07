package vre

import (
	"sort"
	"strings"
)

// Canonicalize applies all canonicalization rules to produce a canonical form
func Canonicalize(node ASTNode) ASTNode {
	// 1. Push negations inward (to NNF) if needed
	node = PushNegationsInward(node)

	// 2. Flatten nested associative connectives (AND/OR)
	node = FlattenAssociative(node)

	// 3. Sort commutative connectives (AND/OR) for deterministic ordering
	node = SortCommutative(node)

	// 4. Apply alpha-equivalence normalization (rename bound vars)
	node = AlphaNormalize(node)

	// 5. Simplify
	node = Simplify(node)

	return node
}

// PushNegationsInward pushes negations inward (to NNF) without adding negations
func PushNegationsInward(node ASTNode) ASTNode {
	switch n := node.(type) {
	case *Connective:
		if n.Op == ConnectiveNot {
			// This is a negation - apply De Morgan
			return Negate(node)
		}
		// Recursively process children
		left := PushNegationsInward(n.Left)
		var right ASTNode
		if n.Right != nil {
			right = PushNegationsInward(n.Right)
		}
		return &Connective{Op: n.Op, Left: left, Right: right}

	case *Quantifier:
		return &Quantifier{
			QuantType: n.QuantType,
			Var:       n.Var,
			Body:      PushNegationsInward(n.Body),
		}

	case *Conditional:
		return &Conditional{
			Condition:  PushNegationsInward(n.Condition),
			ThenBranch: PushNegationsInward(n.ThenBranch),
			ElseBranch: PushNegationsInward(n.ElseBranch),
		}

	default:
		return node
	}
}

// FlattenAssociative flattens nested AND/OR connectives
// (A ∧ B) ∧ C  →  A ∧ B ∧ C
// (A ∨ B) ∨ C  →  A ∨ B ∨ C
func FlattenAssociative(node ASTNode) ASTNode {
	switch n := node.(type) {
	case *Connective:
		if n.Op == ConnectiveAnd || n.Op == ConnectiveOr {
			// Collect all operands at this level
			operands := collectOperands(n, n.Op)
			// Recursively flatten each operand
			flattened := make([]ASTNode, len(operands))
			for i, op := range operands {
				flattened[i] = FlattenAssociative(op)
			}
			// Rebuild as right-associative tree (or left, doesn't matter after sorting)
			return buildTree(flattened, n.Op)
		}
		// Recursively process children
		left := FlattenAssociative(n.Left)
		var right ASTNode
		if n.Right != nil {
			right = FlattenAssociative(n.Right)
		}
		return &Connective{Op: n.Op, Left: left, Right: right}

	case *Quantifier:
		return &Quantifier{
			QuantType: n.QuantType,
			Var:       n.Var,
			Body:      FlattenAssociative(n.Body),
		}

	case *Conditional:
		return &Conditional{
			Condition:  FlattenAssociative(n.Condition),
			ThenBranch: FlattenAssociative(n.ThenBranch),
			ElseBranch: FlattenAssociative(n.ElseBranch),
		}

	default:
		return node
	}
}

// collectOperands recursively collects all operands of the same connective type
func collectOperands(node ASTNode, op ConnectiveType) []ASTNode {
	result := []ASTNode{}
	switch n := node.(type) {
	case *Connective:
		if n.Op == op {
			result = append(result, collectOperands(n.Left, op)...)
			if n.Right != nil {
				result = append(result, collectOperands(n.Right, op)...)
			}
		} else {
			result = append(result, node)
		}
	default:
		result = append(result, node)
	}
	return result
}

// buildTree builds a right-associative tree from operands
func buildTree(operands []ASTNode, op ConnectiveType) ASTNode {
	if len(operands) == 0 {
		return &Literal{Value: true} // Identity for AND
	}
	if len(operands) == 1 {
		return operands[0]
	}
	// Right-associative: A ∧ (B ∧ C)
	return &Connective{
		Op:    op,
		Left:  operands[0],
		Right: buildTree(operands[1:], op),
	}
}

// SortCommutative sorts the operands of commutative connectives (AND, OR)
// for canonical ordering
func SortCommutative(node ASTNode) ASTNode {
	switch n := node.(type) {
	case *Connective:
		if n.Op == ConnectiveAnd || n.Op == ConnectiveOr {
			// Collect operands
			operands := collectOperands(n, n.Op)
			// Sort by string representation for deterministic order
			sort.Slice(operands, func(i, j int) bool {
				return operands[i].String() < operands[j].String()
			})
			// Rebuild
			return buildTree(operands, n.Op)
		}
		// Recursively process children
		left := SortCommutative(n.Left)
		var right ASTNode
		if n.Right != nil {
			right = SortCommutative(n.Right)
		}
		return &Connective{Op: n.Op, Left: left, Right: right}

	case *Quantifier:
		return &Quantifier{
			QuantType: n.QuantType,
			Var:       n.Var,
			Body:      SortCommutative(n.Body),
		}

	case *Conditional:
		return &Conditional{
			Condition:  SortCommutative(n.Condition),
			ThenBranch: SortCommutative(n.ThenBranch),
			ElseBranch: SortCommutative(n.ElseBranch),
		}

	default:
		return node
	}
}

// AlphaNormalize renames bound variables to canonical names (v0, v1, v2...)
// for alpha-equivalence checking
func AlphaNormalize(node ASTNode) ASTNode {
	normalizer := &alphaNormalizer{
		varCounter: 0,
		varMap:     make(map[string]string),
	}
	return normalizer.normalize(node)
}

type alphaNormalizer struct {
	varCounter int
	varMap     map[string]string
}

func (an *alphaNormalizer) normalize(node ASTNode) ASTNode {
	switch n := node.(type) {
	case *Variable:
		// Replace bound variable with canonical name
		if canonical, ok := an.varMap[n.Name]; ok {
			return &Variable{Name: canonical}
		}
		return node

	case *Proposition:
		args := make([]ASTNode, len(n.Args))
		for i, a := range n.Args {
			args[i] = an.normalize(a)
		}
		return &Proposition{Name: n.Name, Args: args}

	case *Function:
		args := make([]ASTNode, len(n.Args))
		for i, a := range n.Args {
			args[i] = an.normalize(a)
		}
		return &Function{Name: n.Name, Args: args}

	case *Connective:
		return &Connective{
			Op:    n.Op,
			Left:  an.normalize(n.Left),
			Right: an.normalize(n.Right),
		}

	case *Quantifier:
		// Assign canonical name to bound variable
		canonical := "v" + itoa(an.varCounter)
		an.varCounter++
		oldMap := an.varMap
		an.varMap = make(map[string]string)
		for k, v := range oldMap {
			an.varMap[k] = v
		}
		an.varMap[n.Var] = canonical

		body := an.normalize(n.Body)
		return &Quantifier{
			QuantType: n.QuantType,
			Var:       canonical,
			Body:      body,
		}

	case *Conditional:
		return &Conditional{
			Condition:  an.normalize(n.Condition),
			ThenBranch: an.normalize(n.ThenBranch),
			ElseBranch: an.normalize(n.ElseBranch),
		}

	default:
		return node
	}
}

// Equivalent checks if two AST nodes are semantically equivalent
func Equivalent(a, b ASTNode) bool {
	return Canonicalize(a).String() == Canonicalize(b).String()
}

// SemanticCacheKey generates a semantic cache key from an AST node
// This is the HMAC of the canonical AST representation
func SemanticCacheKey(node ASTNode, secret []byte) string {
	canonical := Canonicalize(node)
	return HmacCacheKeyFromString(canonical.String(), secret)
}

// itoa converts int to string (simple implementation)
func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	neg := false
	if i < 0 {
		neg = true
		i = -i
	}
	var buf strings.Builder
	for i > 0 {
		buf.WriteByte(byte('0' + i%10))
		i /= 10
	}
	s := buf.String()
	// Reverse
	runes := []rune(s)
	for j, k := 0, len(runes)-1; j < k; j, k = j+1, k-1 {
		runes[j], runes[k] = runes[k], runes[j]
	}
	if neg {
		return "-" + string(runes)
	}
	return string(runes)
}

// Convenience functions for common equivalences

// CommutativeEquiv checks A ∧ B ≡ B ∧ A, A ∨ B ≡ B ∨ A
func CommutativeEquiv(a, b ASTNode) bool {
	return Equivalent(a, b)
}

// DeMorganEquiv checks ¬(A ∧ B) ≡ ¬A ∨ ¬B, ¬(A ∨ B) ≡ ¬A ∧ ¬B
func DeMorganEquiv(a, b ASTNode) bool {
	return Equivalent(a, b)
}

// AssociativeEquiv checks (A ∧ B) ∧ C ≡ A ∧ (B ∧ C)
func AssociativeEquiv(a, b ASTNode) bool {
	return Equivalent(a, b)
}