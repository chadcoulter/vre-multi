package vre

// Parser - recursive descent parser for VRE token stream to AST

// Parser holds parsing state
type Parser struct {
	tokens []uint32
	pos    int
	text   string // original text for error messages
}

// NewParser creates a new parser
func NewParser(tokens []uint32, text string) *Parser {
	return &Parser{tokens: tokens, pos: 0, text: text}
}

// current returns current token
func (p *Parser) current() uint32 {
	if p.pos >= len(p.tokens) {
		return 0
	}
	return p.tokens[p.pos]
}

// advance moves to next token
func (p *Parser) advance() {
	p.pos++
}

// peek returns next token without advancing
func (p *Parser) peek() uint32 {
	if p.pos+1 >= len(p.tokens) {
		return 0
	}
	return p.tokens[p.pos+1]
}

// Parse parses the text into an AST using the original text for structure
// and gematria tokens for semantic values
func (p *Parser) Parse() (ASTNode, error) {
	if len(p.text) == 0 {
		return &Literal{Value: ""}, nil
	}
	
	// For now, simple parsing: split text by spaces and treat each word as a proposition
	// This is a simplified parser - a real implementation would be more sophisticated
	words := splitWords(p.text)
	if len(words) == 0 {
		return &Literal{Value: ""}, nil
	}
	if len(words) == 1 {
		return &Proposition{Name: words[0]}, nil
	}
	
	// Multiple words - create conjunction
	props := make([]ASTNode, len(words))
	for i, w := range words {
		props[i] = &Proposition{Name: w}
	}
	
	result := props[0]
	for i := 1; i < len(props); i++ {
		result = &Connective{Op: ConnectiveAnd, Left: result, Right: props[i]}
	}
	return result, nil
}

// splitWords splits text into words (simple space-based split)
func splitWords(text string) []string {
	// Simple split by spaces
	var words []string
	current := ""
	for _, ch := range text {
		if ch == ' ' || ch == '	' || ch == '\n' {
			if current != "" {
				words = append(words, current)
				current = ""
			}
		} else {
			current += string(ch)
		}
	}
	if current != "" {
		words = append(words, current)
	}
	return words
}

// parseExpression parses an expression (handles precedence)
func (p *Parser) parseExpression() (ASTNode, error) {
	return p.parseImplication()
}

// parseImplication handles -> and <-> (lowest precedence)
func (p *Parser) parseImplication() (ASTNode, error) {
	left, err := p.parseDisjunction()
	if err != nil {
		return nil, err
	}

	for {
		tok := p.current()
		if tok == 0 {
			break
		}
		// Check for implication/iff keywords in original text
		// For now, check token values - we'll need keyword detection
		// This is a simplified version - real impl would check for keywords
		if tok == 100 || tok == 101 { // placeholder for ->, <->
			p.advance()
			right, err := p.parseDisjunction()
			if err != nil {
				return nil, err
			}
			op := ConnectiveImplies
			if tok == 101 {
				op = ConnectiveIff
			}
			left = &Connective{Op: op, Left: left, Right: right}
		} else {
			break
		}
	}
	return left, nil
}

// parseDisjunction handles OR
func (p *Parser) parseDisjunction() (ASTNode, error) {
	left, err := p.parseConjunction()
	if err != nil {
		return nil, err
	}

	for {
		tok := p.current()
		if tok == 0 {
			break
		}
		// Check for "or" keyword
		if tok == 111 { // 'o' for "or"
			p.advance()
			right, err := p.parseConjunction()
			if err != nil {
				return nil, err
			}
			left = &Connective{Op: ConnectiveOr, Left: left, Right: right}
		} else {
			break
		}
	}
	return left, nil
}

// parseConjunction handles AND
func (p *Parser) parseConjunction() (ASTNode, error) {
	left, err := p.parseNegation()
	if err != nil {
		return nil, err
	}

	for {
		tok := p.current()
		if tok == 0 {
			break
		}
		// Check for "and" keyword
		if tok == 97 { // 'a' for "and"
			p.advance()
			right, err := p.parseNegation()
			if err != nil {
				return nil, err
			}
			left = &Connective{Op: ConnectiveAnd, Left: left, Right: right}
		} else {
			break
		}
	}
	return left, nil
}

// parseNegation handles NOT
func (p *Parser) parseNegation() (ASTNode, error) {
	tok := p.current()
	if tok == 110 { // 'n' for "not"
		p.advance()
		expr, err := p.parseNegation()
		if err != nil {
			return nil, err
		}
		return &Connective{Op: ConnectiveNot, Right: expr}, nil
	}
	return p.parseQuantifier()
}

// parseQuantifier handles FORALL, EXISTS
func (p *Parser) parseQuantifier() (ASTNode, error) {
	tok := p.current()
	if tok == 102 { // 'f' for "forall"
		p.advance()
		// Expect variable name
		varTok := p.current()
		if varTok == 0 {
			return nil, &ParseError{Msg: "expected variable after forall"}
		}
		varName := runeToString(varTok)
		p.advance()
		// Expect "."
		dotTok := p.current()
		if dotTok != 46 { // '.'
			return nil, &ParseError{Msg: "expected . after quantifier variable"}
		}
		p.advance()
		body, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		return &Quantifier{QuantType: QuantifierForall, Var: varName, Body: body}, nil
	}
	if tok == 101 { // 'e' for "exists"
		p.advance()
		varTok := p.current()
		if varTok == 0 {
			return nil, &ParseError{Msg: "expected variable after exists"}
		}
		varName := runeToString(varTok)
		p.advance()
		dotTok := p.current()
		if dotTok != 46 {
			return nil, &ParseError{Msg: "expected . after quantifier variable"}
		}
		p.advance()
		body, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		return &Quantifier{QuantType: QuantifierExists, Var: varName, Body: body}, nil
	}
	return p.parseConditional()
}

// parseConditional handles IF-THEN-ELSE
func (p *Parser) parseConditional() (ASTNode, error) {
	tok := p.current()
	if tok == 105 { // 'i' for "if"
		p.advance()
		cond, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		// Expect "then"
		thenTok := p.current()
		if thenTok != 116 { // 't' for "then"
			return nil, &ParseError{Msg: "expected then after if"}
		}
		p.advance()
		thenBranch, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		// Expect "else"
		elseTok := p.current()
		if elseTok != 101 { // 'e' for "else"
			return nil, &ParseError{Msg: "expected else after then"}
		}
		p.advance()
		elseBranch, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		return &Conditional{Condition: cond, ThenBranch: thenBranch, ElseBranch: elseBranch}, nil
	}
	return p.parseAtom()
}

// parseAtom handles literals, variables, functions, propositions
func (p *Parser) parseAtom() (ASTNode, error) {
	tok := p.current()
	if tok == 0 {
		return &Literal{Value: ""}, nil
	}

	// Check if it's a variable (single letter)
	if tok >= 97 && tok <= 122 && p.peek() == 0 { // single lowercase letter
		p.advance()
		return &Variable{Name: string(rune(tok))}, nil
	}

	// Check for proposition/function call
	// Simplified: treat as proposition name
	name := runeToString(tok)
	p.advance()

	// Check for function application "("
	if p.current() == 40 { // '('
		p.advance()
		args := []ASTNode{}
		for p.current() != 41 && p.current() != 0 { // not ')'
			arg, err := p.parseExpression()
			if err != nil {
				return nil, err
			}
			args = append(args, arg)
			if p.current() == 44 { // ','
				p.advance()
			}
		}
		if p.current() == 41 {
			p.advance()
		}
		if len(args) == 0 {
			return &Proposition{Name: name}, nil
		}
		return &Function{Name: name, Args: args}, nil
	}

	return &Proposition{Name: name}, nil
}

// ParseError represents a parsing error
type ParseError struct {
	Msg string
}

func (e *ParseError) Error() string {
	return "parse error: " + e.Msg
}

// Helper: convert token to string (for single-char tokens)
func runeToString(tok uint32) string {
	if tok >= 97 && tok <= 122 {
		return string(rune(tok))
	}
	if tok >= 65 && tok <= 90 {
		return string(rune(tok))
	}
	return "?"
}

// ParseTokens parses a token slice into AST
func ParseTokens(tokens []uint32, text string) (ASTNode, error) {
	parser := NewParser(tokens, text)
	return parser.Parse()
}