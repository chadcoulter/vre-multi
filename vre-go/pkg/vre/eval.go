package vre

// Evaluator - evaluates AST nodes with an environment

// Evaluator evaluates AST nodes
type Evaluator struct {
	env Environment
}

// NewEvaluator creates a new evaluator
func NewEvaluator() *Evaluator {
	return &Evaluator{env: NewEnvironment()}
}

// NewEvaluatorWithEnv creates evaluator with initial environment
func NewEvaluatorWithEnv(env Environment) *Evaluator {
	return &Evaluator{env: env}
}

// SetVar sets a variable in the environment
func (e *Evaluator) SetVar(name string, value interface{}) {
	e.env.Set(name, value)
}

// GetVar gets a variable from the environment
func (e *Evaluator) GetVar(name string) (interface{}, bool) {
	return e.env.Get(name)
}

// Eval evaluates an AST node
func (e *Evaluator) Eval(node ASTNode) (interface{}, error) {
	switch n := node.(type) {
	case *Literal:
		return n.Value, nil

	case *Variable:
		val, ok := e.env.Get(n.Name)
		if !ok {
			return nil, &EvalError{Msg: "undefined variable: " + n.Name}
		}
		return val, nil

	case *Proposition:
		// Evaluate arguments
		args := make([]interface{}, len(n.Args))
		for i, arg := range n.Args {
			val, err := e.Eval(arg)
			if err != nil {
				return nil, err
			}
			args[i] = val
		}
		// For now, return proposition as string representation
		// In a real impl, this would call a predicate function
		return n.String(), nil

	case *Function:
		args := make([]interface{}, len(n.Args))
		for i, arg := range n.Args {
			val, err := e.Eval(arg)
			if err != nil {
				return nil, err
			}
			args[i] = val
		}
		// Return function application as string
		return n.String(), nil

	case *Connective:
		return e.evalConnective(n)

	case *Quantifier:
		return e.evalQuantifier(n)

	case *Conditional:
		return e.evalConditional(n)

	default:
		return nil, &EvalError{Msg: "unknown node type"}
	}
}

func (e *Evaluator) evalConnective(c *Connective) (interface{}, error) {
	switch c.Op {
	case ConnectiveNot:
		right, err := e.Eval(c.Right)
		if err != nil {
			return nil, err
		}
		return toBool(right) == false, nil

	case ConnectiveAnd:
		left, err := e.Eval(c.Left)
		if err != nil {
			return nil, err
		}
		if toBool(left) == false {
			return false, nil // short-circuit
		}
		right, err := e.Eval(c.Right)
		if err != nil {
			return nil, err
		}
		return toBool(right), nil

	case ConnectiveOr:
		left, err := e.Eval(c.Left)
		if err != nil {
			return nil, err
		}
		if toBool(left) == true {
			return true, nil // short-circuit
		}
		right, err := e.Eval(c.Right)
		if err != nil {
			return nil, err
		}
		return toBool(right), nil

	case ConnectiveImplies:
		left, err := e.Eval(c.Left)
		if err != nil {
			return nil, err
		}
		if toBool(left) == false {
			return true, nil // false -> anything = true
		}
		right, err := e.Eval(c.Right)
		if err != nil {
			return nil, err
		}
		return toBool(right), nil

	case ConnectiveIff:
		left, err := e.Eval(c.Left)
		if err != nil {
			return nil, err
		}
		right, err := e.Eval(c.Right)
		if err != nil {
			return nil, err
		}
		return toBool(left) == toBool(right), nil

	default:
		return nil, &EvalError{Msg: "unknown connective"}
	}
}

func (e *Evaluator) evalQuantifier(q *Quantifier) (interface{}, error) {
	// For simplicity, we evaluate over a finite domain
	// In a real impl, this would iterate over a domain
	domain := []interface{}{true, false, 0, 1, 2, "a", "b", "c"}

	switch q.QuantType {
	case QuantifierForall:
		for _, val := range domain {
			newEnv := e.env.Copy()
			newEnv.Set(q.Var, val)
			eval := NewEvaluatorWithEnv(newEnv)
			result, err := eval.Eval(q.Body)
			if err != nil {
				return nil, err
			}
			if toBool(result) == false {
				return false, nil
			}
		}
		return true, nil

	case QuantifierExists:
		for _, val := range domain {
			newEnv := e.env.Copy()
			newEnv.Set(q.Var, val)
			eval := NewEvaluatorWithEnv(newEnv)
			result, err := eval.Eval(q.Body)
			if err != nil {
				return nil, err
			}
			if toBool(result) == true {
				return true, nil
			}
		}
		return false, nil

	default:
		return nil, &EvalError{Msg: "unknown quantifier"}
	}
}

func (e *Evaluator) evalConditional(c *Conditional) (interface{}, error) {
	cond, err := e.Eval(c.Condition)
	if err != nil {
		return nil, err
	}
	if toBool(cond) {
		return e.Eval(c.ThenBranch)
	}
	return e.Eval(c.ElseBranch)
}

// toBool converts various types to bool
func toBool(v interface{}) bool {
	switch val := v.(type) {
	case bool:
		return val
	case int:
		return val != 0
	case float64:
		return val != 0
	case string:
		return val != "" && val != "false" && val != "0"
	case nil:
		return false
	default:
		return false
	}
}

// EvalError represents an evaluation error
type EvalError struct {
	Msg string
}

func (e *EvalError) Error() string {
	return "eval error: " + e.Msg
}