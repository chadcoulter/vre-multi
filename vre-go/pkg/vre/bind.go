package vre

// Bind - variable binding and substitution

// Substitution represents a variable substitution mapping
type Substitution map[string]ASTNode

// NewSubstitution creates a new substitution
func NewSubstitution() Substitution {
	return make(Substitution)
}

// Apply applies substitution to an AST node
func (s Substitution) Apply(node ASTNode) ASTNode {
	if node == nil {
		return nil
	}

	switch n := node.(type) {
	case *Variable:
		if repl, ok := s[n.Name]; ok {
			return repl
		}
		return node

	case *Proposition:
		newArgs := make([]ASTNode, len(n.Args))
		for i, arg := range n.Args {
			newArgs[i] = s.Apply(arg)
		}
		return &Proposition{Name: n.Name, Args: newArgs}

	case *Function:
		newArgs := make([]ASTNode, len(n.Args))
		for i, arg := range n.Args {
			newArgs[i] = s.Apply(arg)
		}
		return &Function{Name: n.Name, Args: newArgs}

	case *Connective:
		var newLeft, newRight ASTNode
		if n.Left != nil {
			newLeft = s.Apply(n.Left)
		}
		if n.Right != nil {
			newRight = s.Apply(n.Right)
		}
		return &Connective{Op: n.Op, Left: newLeft, Right: newRight}

	case *Quantifier:
		// Don't substitute bound variable
		newSubst := make(Substitution)
		for k, v := range s {
			if k != n.Var {
				newSubst[k] = v
			}
		}
		binder, body := n.Var, n.Body
		used := map[string]bool{}
		incoming := map[string]bool{}
		for _, v := range FreeVars(body) {
			used[v] = true
		}
		for k, repl := range newSubst {
			if used[k] {
				for _, v := range FreeVars(repl) {
					incoming[v] = true
				}
			}
		}
		if incoming[binder] {
			fresh := binder + "_"
			for used[fresh] || incoming[fresh] || newSubst[fresh] != nil {
				fresh += "_"
			}
			body = Substitution{binder: &Variable{Name: fresh}}.Apply(body)
			binder = fresh
		}
		return &Quantifier{
			QuantType: n.QuantType, Var: binder, Body: newSubst.Apply(body),
		}

	case *Conditional:
		return &Conditional{
			Condition:  s.Apply(n.Condition),
			ThenBranch: s.Apply(n.ThenBranch),
			ElseBranch: s.Apply(n.ElseBranch),
		}

	case *Literal:
		return node

	default:
		return node
	}
}

// Compose composes two substitutions (s1 after s2)
func (s1 Substitution) Compose(s2 Substitution) Substitution {
	result := make(Substitution)
	// Apply s1 to s2's values, then add s1's own mappings
	for k, v := range s2 {
		result[k] = s1.Apply(v)
	}
	for k, v := range s1 {
		if _, ok := s2[k]; !ok {
			result[k] = v
		}
	}
	return result
}

// AlphaEquiv checks alpha-equivalence (bound variable renaming)
func AlphaEquiv(a, b ASTNode) bool {
	return alphaEquiv(a, b, NewSubstitution(), NewSubstitution())
}

func alphaEquiv(a, b ASTNode, subA, subB Substitution) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}

	// Apply substitutions
	a = subA.Apply(a)
	b = subB.Apply(b)

	switch na := a.(type) {
	case *Variable:
		nb, ok := b.(*Variable)
		if !ok {
			return false
		}
		// Check if both are mapped to same canonical name
		canonA := canonicalName(na.Name, subA)
		canonB := canonicalName(nb.Name, subB)
		return canonA == canonB

	case *Proposition:
		nb, ok := b.(*Proposition)
		if !ok || na.Name != nb.Name || len(na.Args) != len(nb.Args) {
			return false
		}
		for i := range na.Args {
			if !alphaEquiv(na.Args[i], nb.Args[i], subA, subB) {
				return false
			}
		}
		return true

	case *Function:
		nb, ok := b.(*Function)
		if !ok || na.Name != nb.Name || len(na.Args) != len(nb.Args) {
			return false
		}
		for i := range na.Args {
			if !alphaEquiv(na.Args[i], nb.Args[i], subA, subB) {
				return false
			}
		}
		return true

	case *Connective:
		nb, ok := b.(*Connective)
		if !ok || na.Op != nb.Op {
			return false
		}
		return alphaEquiv(na.Left, nb.Left, subA, subB) &&
			alphaEquiv(na.Right, nb.Right, subA, subB)

	case *Quantifier:
		nb, ok := b.(*Quantifier)
		if !ok || na.QuantType != nb.QuantType {
			return false
		}
		// Extend substitutions with fresh variable mapping
		fresh := freshVarName()
		newSubA := subA.Compose(Substitution{na.Var: &Variable{Name: fresh}})
		newSubB := subB.Compose(Substitution{nb.Var: &Variable{Name: fresh}})
		return alphaEquiv(na.Body, nb.Body, newSubA, newSubB)

	case *Conditional:
		nb, ok := b.(*Conditional)
		if !ok {
			return false
		}
		return alphaEquiv(na.Condition, nb.Condition, subA, subB) &&
			alphaEquiv(na.ThenBranch, nb.ThenBranch, subA, subB) &&
			alphaEquiv(na.ElseBranch, nb.ElseBranch, subA, subB)

	case *Literal:
		nb, ok := b.(*Literal)
		if !ok {
			return false
		}
		return equalLiterals(na.Value, nb.Value)

	default:
		return false
	}
}

func canonicalName(name string, sub Substitution) string {
	// Follow substitution chain
	for {
		if repl, ok := sub[name]; ok {
			if v, ok := repl.(*Variable); ok {
				name = v.Name
				continue
			}
		}
		break
	}
	return name
}

func freshVarName() string {
	// Simple fresh name generator
	return "_v" + string(rune(len("fresh")+'a'))
}

func equalLiterals(a, b interface{}) bool {
	return a == b
}

// Rename renames a bound variable in a quantifier
func Rename(node ASTNode, oldName, newName string) ASTNode {
	if oldName == newName {
		return node
	}
	subst := Substitution{oldName: &Variable{Name: newName}}
	return subst.Apply(node)
}

// Substitute substitutes a variable with an expression
func Substitute(node ASTNode, varName string, replacement ASTNode) ASTNode {
	subst := Substitution{varName: replacement}
	return subst.Apply(node)
}

// BetaReduce performs beta-reduction on function applications
func BetaReduce(node ASTNode) ASTNode {
	switch node.(type) {
	case *Function:
		// If this is a lambda application, reduce
		// For now, just return as-is
		return node
	default:
		return node
	}
}

// FreeVars returns all free variables in an AST node
func FreeVars(node ASTNode) []string {
	var vars []string
	collectFreeVars(node, make(map[string]bool), &vars)
	return unique(vars)
}

func collectFreeVars(node ASTNode, bound map[string]bool, vars *[]string) {
	if node == nil {
		return
	}

	switch n := node.(type) {
	case *Variable:
		if !bound[n.Name] {
			*vars = append(*vars, n.Name)
		}

	case *Proposition:
		for _, arg := range n.Args {
			collectFreeVars(arg, bound, vars)
		}

	case *Function:
		for _, arg := range n.Args {
			collectFreeVars(arg, bound, vars)
		}

	case *Connective:
		collectFreeVars(n.Left, bound, vars)
		collectFreeVars(n.Right, bound, vars)

	case *Quantifier:
		// Add bound variable to bound set
		newBound := make(map[string]bool)
		for k, v := range bound {
			newBound[k] = v
		}
		newBound[n.Var] = true
		collectFreeVars(n.Body, newBound, vars)

	case *Conditional:
		collectFreeVars(n.Condition, bound, vars)
		collectFreeVars(n.ThenBranch, bound, vars)
		collectFreeVars(n.ElseBranch, bound, vars)
	}
}
