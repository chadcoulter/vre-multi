package vre

import "strings"

// Conservative static sorts; variables and uninterpreted functions are terms,
// predicates are formulas. No evaluator or user-supplied methods are invoked.
type sortKind int

const (
	invalid sortKind = iota
	formula
	term
	number
	textValue
)

type inspection struct {
	coherent, budget bool
	depth, variables int
}

const (
	maxFormulaDepth  = 64
	maxVariableNames = 16
	maxVisits        = 8192
)

func inspectFormula(root ASTNode) inspection {
	m := inspection{budget: true}
	names := map[string]bool{}
	visits := 0
	var visit func(ASTNode, int) sortKind
	visit = func(node ASTNode, depth int) sortKind {
		if !m.budget {
			return invalid
		}
		visits++
		m.depth = max(m.depth, depth)
		if depth > maxFormulaDepth || visits > maxVisits {
			m.budget = false
			return invalid
		}
		variable := func(s string) bool {
			if strings.TrimSpace(s) == "" {
				return false
			}
			names[s] = true
			m.variables = len(names)
			if m.variables > maxVariableNames {
				m.budget = false
			}
			return m.budget
		}
		argsOK := func(args []ASTNode) bool {
			for _, a := range args {
				if visit(a, depth+1) == invalid {
					return false
				}
			}
			return true
		}
		switch n := node.(type) {
		case *Literal:
			if n != nil {
				switch n.Value.(type) {
				case bool:
					return formula
				case int, float64:
					return number
				case string:
					return textValue
				}
			}
		case *Variable:
			if n != nil && variable(n.Name) {
				return term
			}
		case *Proposition:
			if n != nil && strings.TrimSpace(n.Name) != "" && argsOK(n.Args) {
				return formula
			}
		case *Function:
			if n != nil && strings.TrimSpace(n.Name) != "" && argsOK(n.Args) {
				return term
			}
		case *Connective:
			if n == nil {
				return invalid
			}
			switch n.Op {
			case ConnectiveNot:
				if n.Left == nil && visit(n.Right, depth+1) == formula {
					return formula
				}
			case ConnectiveAnd, ConnectiveOr, ConnectiveImplies, ConnectiveIff:
				if visit(n.Left, depth+1) == formula && visit(n.Right, depth+1) == formula {
					return formula
				}
			}
		case *Quantifier:
			if n != nil && (n.QuantType == QuantifierForall || n.QuantType == QuantifierExists) && variable(n.Var) && visit(n.Body, depth+1) == formula {
				return formula
			}
		case *Conditional:
			if n != nil && visit(n.Condition, depth+1) == formula {
				a := visit(n.ThenBranch, depth+1)
				if a != invalid && a == visit(n.ElseBranch, depth+1) {
					return a
				}
			}
		}
		return invalid
	}
	m.coherent = visit(root, 1) == formula
	return m
}
