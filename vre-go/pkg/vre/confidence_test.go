package vre

import "testing"

func TestParseCoverage(t *testing.T) {
	for _, tc := range []struct {
		name, text  string
		tokens      []uint32
		used, total int
		ratio       float64
		bad         bool
	}{
		{"whole", "a β", TokenizeFallback("a β"), 3, 3, 1, false},
		{"empty", "", nil, 0, 0, 0, false},
		{"extra token", "ab", TokenizeFallback("abc"), 2, 3, 2.0 / 3, true},
		{"missing token", "abc", TokenizeFallback("ab"), 2, 3, 2.0 / 3, true},
		{"different token", "abc", TokenizeFallback("axc"), 1, 3, 1.0 / 3, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ast, cov, err := ParseWithCoverage(tc.tokens, tc.text)
			if (err != nil) != tc.bad || (ast == nil) != tc.bad || cov.Consumed != tc.used || cov.Total != tc.total || cov.Ratio() != tc.ratio {
				t.Fatalf("ast=%v coverage=%+v ratio=%v err=%v", ast, cov, cov.Ratio(), err)
			}
			if !tc.bad {
				legacy, e := ParseTokens(tc.tokens, tc.text)
				if e != nil || ast.String() != legacy.String() {
					t.Fatal("changed legacy AST")
				}
			}
		})
	}
}
