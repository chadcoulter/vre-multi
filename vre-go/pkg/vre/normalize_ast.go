package vre

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// Canonicalize normalizes binding before ordering operands, and repeats when
// simplification exposes another rewrite (or removes a formerly free name).
func Canonicalize(node ASTNode) ASTNode {
	for {
		next := Simplify(SortCommutative(PushNegationsInward(AlphaNormalize(node))))
		if equal(node, next) {
			return next
		}
		node = next
	}
}

// mapChildren rebuilds one level without changing the input or argument order.
func mapChildren(node ASTNode, f func(ASTNode) ASTNode) ASTNode {
	args := func(xs []ASTNode) []ASTNode {
		out := make([]ASTNode, len(xs))
		for i, x := range xs {
			out[i] = f(x)
		}
		return out
	}
	switch n := node.(type) {
	case *Function:
		return &Function{Name: n.Name, Args: args(n.Args)}
	case *Proposition:
		return &Proposition{Name: n.Name, Args: args(n.Args)}
	case *Connective:
		return &Connective{Op: n.Op, Left: f(n.Left), Right: f(n.Right)}
	case *Quantifier:
		return &Quantifier{QuantType: n.QuantType, Var: n.Var, Body: f(n.Body)}
	case *Conditional:
		return &Conditional{Condition: f(n.Condition), ThenBranch: f(n.ThenBranch), ElseBranch: f(n.ElseBranch)}
	default:
		return node
	}
}

// PushNegationsInward recursively applies the one-step negation rules.
func PushNegationsInward(node ASTNode) ASTNode {
	if n, ok := node.(*Connective); ok && n.Op == ConnectiveNot {
		if next := Negate(n); next != node {
			return PushNegationsInward(next)
		}
	}
	return mapChildren(node, PushNegationsInward)
}

func FlattenAssociative(node ASTNode) ASTNode {
	if n, ok := node.(*Connective); ok && (n.Op == ConnectiveAnd || n.Op == ConnectiveOr) {
		ops := collectOperands(n, n.Op)
		for i, x := range ops {
			ops[i] = FlattenAssociative(x)
		}
		return buildTree(ops, n.Op)
	}
	return mapChildren(node, FlattenAssociative)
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

// SortCommutative flattens and orders each group by typed structural identity.
func SortCommutative(node ASTNode) ASTNode {
	if n, ok := node.(*Connective); ok && (n.Op == ConnectiveAnd || n.Op == ConnectiveOr) {
		ops := collectOperands(n, n.Op)
		byKey := make(map[string]ASTNode, len(ops))
		keys := make([]string, 0, len(ops))
		for _, x := range ops {
			x = SortCommutative(x)
			k := structuralKey(x)
			if _, seen := byKey[k]; !seen {
				keys = append(keys, k)
				byKey[k] = x
			}
		}
		sort.Strings(keys)
		ops = ops[:0]
		for _, k := range keys {
			ops = append(ops, byKey[k])
		}
		return buildTree(ops, n.Op)
	}
	return mapChildren(node, SortCommutative)
}

// AlphaNormalize chooses names by lexical depth, skipping all free names.
func AlphaNormalize(node ASTNode) ASTNode {
	free := map[string]bool{}
	for _, v := range FreeVars(node) {
		free[v] = true
	}
	env := map[string]string{}
	var visit func(ASTNode, int) ASTNode
	visit = func(node ASTNode, depth int) ASTNode {
		switch n := node.(type) {
		case *Quantifier:
			name := "v" + strconv.Itoa(depth)
			for free[name] {
				depth++
				name = "v" + strconv.Itoa(depth)
			}
			prev, shadow := env[n.Var]
			env[n.Var] = name
			body := visit(n.Body, depth+1)
			if shadow {
				env[n.Var] = prev
			} else {
				delete(env, n.Var)
			}
			return &Quantifier{QuantType: n.QuantType, Var: name, Body: body}
		case *Variable:
			if name, ok := env[n.Name]; ok {
				return &Variable{Name: name}
			}
			return n
		default:
			return mapChildren(node, func(child ASTNode) ASTNode { return visit(child, depth) })
		}
	}
	return visit(node, 0)
}

// structuralKey is a tagged, self-delimiting encoding, not a display string.
func structuralKey(node ASTNode) string {
	var b strings.Builder
	var put func(ASTNode)
	put = func(node ASTNode) {
		switch n := node.(type) {
		case nil:
			b.WriteByte('-')
		case *Variable:
			b.WriteString("V" + strconv.Quote(n.Name))
		case *Proposition:
			b.WriteString("P" + strconv.Quote(n.Name) + "[")
			for _, a := range n.Args {
				put(a)
			}
			b.WriteByte(']')
		case *Function:
			b.WriteString("F" + strconv.Quote(n.Name) + "[")
			for _, a := range n.Args {
				put(a)
			}
			b.WriteByte(']')
		case *Connective:
			fmt.Fprintf(&b, "C%d:", n.Op)
			put(n.Left)
			put(n.Right)
		case *Quantifier:
			fmt.Fprintf(&b, "Q%d:%s", n.QuantType, strconv.Quote(n.Var))
			put(n.Body)
		case *Conditional:
			b.WriteByte('I')
			put(n.Condition)
			put(n.ThenBranch)
			put(n.ElseBranch)
		case *Literal:
			b.WriteString("L" + strconv.Quote(fmt.Sprintf("%T:%#v", n.Value, n.Value)))
		default:
			panic(fmt.Sprintf("unknown AST node %T", node))
		}
	}
	put(node)
	return b.String()
}

func Equivalent(a, b ASTNode) bool { return equal(Canonicalize(a), Canonicalize(b)) }
func SemanticCacheKey(node ASTNode, secret []byte) string {
	return HmacCacheKeyFromString(structuralKey(Canonicalize(node)), secret)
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
