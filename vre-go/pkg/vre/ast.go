package vre

import "fmt"

// AST types for compositional semantic layer

// NodeType represents the type of an AST node
type NodeType int

const (
	NodeProposition NodeType = iota
	NodeVariable
	NodeFunction
	NodeConnective
	NodeQuantifier
	NodeConditional
	NodeLiteral
)

// ConnectiveType represents logical connectives
type ConnectiveType int

const (
	ConnectiveNot ConnectiveType = iota
	ConnectiveAnd
	ConnectiveOr
	ConnectiveImplies
	ConnectiveIff
)

// QuantifierType represents quantifiers
type QuantifierType int

const (
	QuantifierForall QuantifierType = iota
	QuantifierExists
)

// ASTNode is the base interface for all AST nodes
type ASTNode interface {
	Type() NodeType
	String() string
	Variables() []string // Free variables in this node
}

// Proposition represents an atomic proposition
type Proposition struct {
	Name string
	Args []ASTNode
}

func (p *Proposition) Type() NodeType { return NodeProposition }
func (p *Proposition) String() string {
	if len(p.Args) == 0 {
		return p.Name
	}
	args := make([]string, len(p.Args))
	for i, a := range p.Args {
		args[i] = a.String()
	}
	return p.Name + "(" + join(args, ", ") + ")"
}
func (p *Proposition) Variables() []string {
	vars := []string{}
	for _, a := range p.Args {
		vars = append(vars, a.Variables()...)
	}
	return unique(vars)
}

// Variable represents a variable reference
type Variable struct {
	Name string
}

func (v *Variable) Type() NodeType { return NodeVariable }
func (v *Variable) String() string { return v.Name }
func (v *Variable) Variables() []string { return []string{v.Name} }

// Function represents a function application
type Function struct {
	Name string
	Args []ASTNode
}

func (f *Function) Type() NodeType { return NodeFunction }
func (f *Function) String() string {
	args := make([]string, len(f.Args))
	for i, a := range f.Args {
		args[i] = a.String()
	}
	return f.Name + "(" + join(args, ", ") + ")"
}
func (f *Function) Variables() []string {
	vars := []string{}
	for _, a := range f.Args {
		vars = append(vars, a.Variables()...)
	}
	return unique(vars)
}

// Connective represents a logical connective (NOT, AND, OR, IMPLIES, IFF)
type Connective struct {
	Op    ConnectiveType
	Left  ASTNode
	Right ASTNode // nil for NOT
}

func (c *Connective) Type() NodeType { return NodeConnective }
func (c *Connective) String() string {
	switch c.Op {
	case ConnectiveNot:
		return "¬" + c.Right.String()
	case ConnectiveAnd:
		return "(" + c.Left.String() + " ∧ " + c.Right.String() + ")"
	case ConnectiveOr:
		return "(" + c.Left.String() + " ∨ " + c.Right.String() + ")"
	case ConnectiveImplies:
		return "(" + c.Left.String() + " → " + c.Right.String() + ")"
	case ConnectiveIff:
		return "(" + c.Left.String() + " ↔ " + c.Right.String() + ")"
	}
	return ""
}
func (c *Connective) Variables() []string {
	vars := c.Left.Variables()
	if c.Right != nil {
		vars = append(vars, c.Right.Variables()...)
	}
	return unique(vars)
}

// Quantifier represents a quantifier (FORALL, EXISTS)
type Quantifier struct {
	QuantType QuantifierType
	Var       string
	Body      ASTNode
}

func (q *Quantifier) Type() NodeType { return NodeQuantifier }
func (q *Quantifier) String() string {
	sym := "∀"
	if q.QuantType == QuantifierExists {
		sym = "∃"
	}
	return sym + q.Var + "." + q.Body.String()
}
func (q *Quantifier) Variables() []string {
	vars := q.Body.Variables()
	// Remove bound variable
	result := []string{}
	for _, v := range vars {
		if v != q.Var {
			result = append(result, v)
		}
	}
	return unique(result)
}

// Conditional represents IF-THEN-ELSE
type Conditional struct {
	Condition ASTNode
	ThenBranch ASTNode
	ElseBranch ASTNode
}

func (c *Conditional) Type() NodeType { return NodeConditional }
func (c *Conditional) String() string {
	return "(if " + c.Condition.String() + " then " + c.ThenBranch.String() + " else " + c.ElseBranch.String() + ")"
}
func (c *Conditional) Variables() []string {
	vars := c.Condition.Variables()
	vars = append(vars, c.ThenBranch.Variables()...)
	vars = append(vars, c.ElseBranch.Variables()...)
	return unique(vars)
}

// Literal represents a literal value
type Literal struct {
	Value interface{}
}

func (l *Literal) Type() NodeType { return NodeLiteral }
func (l *Literal) String() string {
	return fmt.Sprintf("%v", l.Value)
}
func (l *Literal) Variables() []string { return []string{} }

// Environment for variable bindings
type Environment map[string]interface{}

func NewEnvironment() Environment {
	return make(Environment)
}

func (e Environment) Get(name string) (interface{}, bool) {
	val, ok := e[name]
	return val, ok
}

func (e Environment) Set(name string, value interface{}) {
	e[name] = value
}

func (e Environment) Copy() Environment {
	newEnv := make(Environment)
	for k, v := range e {
		newEnv[k] = v
	}
	return newEnv
}

// Helper functions
func join(strs []string, sep string) string {
	if len(strs) == 0 {
		return ""
	}
	result := strs[0]
	for i := 1; i < len(strs); i++ {
		result += sep + strs[i]
	}
	return result
}

func unique(strs []string) []string {
	seen := make(map[string]bool)
	result := []string{}
	for _, s := range strs {
		if !seen[s] {
			seen[s] = true
			result = append(result, s)
		}
	}
	return result
}