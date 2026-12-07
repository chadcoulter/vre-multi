package vre

import "unicode/utf8"

// ParseCoverage measures lexical consumption, not semantic understanding. Total
// includes unmatched source runes or trailing tokens if the streams differ.
type ParseCoverage struct{ Consumed, Total int }

func (c ParseCoverage) Ratio() float64 {
	if c.Total == 0 {
		return 0
	}
	return float64(c.Consumed) / float64(c.Total)
}

// ParseWithCoverage uses the Phase 1 word parser and validates the supplied
// gematria stream as it scans. An incomplete parse never returns a usable AST.
func ParseWithCoverage(tokens []uint32, text string) (ASTNode, ParseCoverage, error) {
	c := ParseCoverage{Total: max(len(tokens), utf8.RuneCountInString(text))}
	words, err := scanWords(text, func(ch rune) error {
		if c.Consumed >= len(tokens) || tokens[c.Consumed] != getGematriaValue(ch) {
			return &ParseError{Msg: "token stream does not match source"}
		}
		c.Consumed++
		return nil
	})
	if err != nil {
		return nil, c, err
	}
	if c.Consumed != len(tokens) {
		return nil, c, &ParseError{Msg: "trailing tokens"}
	}
	return wordsToAST(words), c, nil
}
