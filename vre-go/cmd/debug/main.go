package main

import (
	"fmt"
	"strings"

	vre "vre-go/pkg/vre"
)

func main() {
	testCases := []string{
		"hello world",
		"quantum Fourier transform",
		"phase estimation",
		"quantum teleportation",
	}

	fmt.Println("GO IMPLEMENTATION OUTPUT")
	fmt.Println(strings.Repeat("=", 60))

	for _, tc := range testCases {
		result := vre.Tokenize(tc)
		axis := vre.ComputeSemanticAxis(tc)
		cache := vre.CacheKey(tc, nil)
		proactive := vre.ProactiveTokenize(tc)

		fmt.Printf("\n--- %s ---\n", tc)
		fmt.Printf("  tokens: %v\n", result.Tokens)
		fmt.Printf("  reduced: %v\n", result.Reduced)
		fmt.Printf("  mod3: %v\n", axis.Mod3Tokens)
		fmt.Printf("  dominant: %d (%s)\n", axis.DominantAxis, axis.DominantAxisName)
		fmt.Printf("  counts: %v\n", axis.BucketCounts)
		fmt.Printf("  cache: %s\n", cache)
		fmt.Printf("  proactive axis: %s\n", proactive.SemanticAxis.DominantAxisName)
		fmt.Printf("  proactive cache: %s\n", proactive.CacheKey)
	}
}