package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	vre "vre-go/pkg/vre"
)

type TestVectors struct {
	TestVectors []TestCase       `json:"test_vectors"`
	QMinskyTests []QMinskyTestCase `json:"qminsky_params_tests"`
}

type TestCase struct {
	Name     string        `json:"name"`
	Input    string        `json:"input"`
	Expected ExpectedOutput `json:"expected"`
}

type ExpectedOutput struct {
	Tokens       []uint32          `json:"tokens"`
	Count        int               `json:"count"`
	ReducedMod5  []uint8           `json:"reduced_mod5"`
	Mod3         []uint8           `json:"mod3"`
	DominantAxis uint8             `json:"dominant_axis"`
	DominantAxisName string        `json:"dominant_axis_name"`
	Counts       map[string]int    `json:"counts"`
	CacheKey     string            `json:"cache_key"`
}

type QMinskyTestCase struct {
	Name     string           `json:"name"`
	Input    string           `json:"input"`
	NLevels  int              `json:"n_levels"`
	Expected QMinskyExpected  `json:"expected"`
}

type QMinskyExpected struct {
	K uint32 `json:"k"`
	M uint32 `json:"m"`
}

func main() {
	// Find test_vectors.json - try multiple locations
	testDataPaths := []string{
		filepath.Join("..", "..", "..", "vre-test-suite", "test_vectors.json"),
		filepath.Join("..", "..", "..", "..", "vre-test-suite", "test_vectors.json"),
		"/home/ccoulter/.hermes/cache/scratch/vre-test-suite/test_vectors.json",
	}

	var jsonContent []byte
	var err error
	for _, testDataPath := range testDataPaths {
		jsonContent, err = os.ReadFile(testDataPath)
		if err == nil {
			break
		}
	}
	if err != nil {
		fmt.Printf("Error reading test vectors: %v\n", err)
		os.Exit(1)
	}

	var testData TestVectors
	if err := json.Unmarshal(jsonContent, &testData); err != nil {
		fmt.Printf("Error parsing test vectors: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("============================================================")
	fmt.Println("VRE Test Suite - Go Validator")
	fmt.Println("============================================================")

	allPassed := true
	totalTests := 0
	passedTests := 0

	// Test basic tokenization and semantic axis
	for _, tc := range testData.TestVectors {
		totalTests += 4
		fmt.Printf("\nTesting: %s\n", tc.Name)

		// Tokenize
		result := vre.Tokenize(tc.Input)
		errors := []string{}

		if !equalUint32Slice(result.Tokens, tc.Expected.Tokens) {
			errors = append(errors, fmt.Sprintf("tokens mismatch: got %v, expected %v", result.Tokens, tc.Expected.Tokens))
		}
		if result.Count != tc.Expected.Count {
			errors = append(errors, fmt.Sprintf("count mismatch: got %d, expected %d", result.Count, tc.Expected.Count))
		}
		if !equalUint8Slice(result.Reduced, tc.Expected.ReducedMod5) {
			errors = append(errors, fmt.Sprintf("reduced mismatch: got %v, expected %v", result.Reduced, tc.Expected.ReducedMod5))
		}

		if len(errors) == 0 {
			fmt.Println("  ✅ tokenize")
			passedTests++
		} else {
			fmt.Printf("  ❌ tokenize: %s\n", joinErrors(errors))
			allPassed = false
		}

		// Semantic axis
		axis := vre.ComputeSemanticAxis(tc.Input)
		errors = []string{}

		if axis.DominantAxis != tc.Expected.DominantAxis {
			errors = append(errors, fmt.Sprintf("dominant_axis mismatch: got %d, expected %d", axis.DominantAxis, tc.Expected.DominantAxis))
		}
		if axis.DominantAxisName != tc.Expected.DominantAxisName {
			errors = append(errors, fmt.Sprintf("dominant_axis_name mismatch: got %s, expected %s", axis.DominantAxisName, tc.Expected.DominantAxisName))
		}
		if !equalUint8Slice(axis.Mod3Tokens, tc.Expected.Mod3) {
			errors = append(errors, fmt.Sprintf("mod3_tokens mismatch: got %v, expected %v", axis.Mod3Tokens, tc.Expected.Mod3))
		}
		// Compare counts for each axis (0, 1, 2)
		for _, axisKey := range []string{"0", "1", "2"} {
			expectedCount := tc.Expected.Counts[axisKey]
			actualCount := axis.BucketCounts[parseUint8(axisKey)]
			if expectedCount != actualCount {
				errors = append(errors, fmt.Sprintf("bucket_counts[%s] mismatch: got %d, expected %d", axisKey, actualCount, expectedCount))
			}
		}

		if len(errors) == 0 {
			fmt.Println("  ✅ semantic_axis")
			passedTests++
		} else {
			fmt.Printf("  ❌ semantic_axis: %s\n", joinErrors(errors))
			allPassed = false
		}

		// Cache key
		cache := vre.CacheKey(tc.Input, nil)
		if cache == tc.Expected.CacheKey {
			fmt.Println("  ✅ cache_key")
			passedTests++
		} else {
			fmt.Printf("  ❌ cache_key: got '%s', expected '%s'\n", cache, tc.Expected.CacheKey)
			allPassed = false
		}

		// Proactive tokenize
		proactive := vre.ProactiveTokenize(tc.Input)
		errors = []string{}

		if proactive.Concept != tc.Input {
			errors = append(errors, fmt.Sprintf("concept mismatch: got '%s', expected '%s'", proactive.Concept, tc.Input))
		}
		if proactive.Provenance != "FALLBACK" {
			errors = append(errors, fmt.Sprintf("provenance mismatch: got '%s', expected 'FALLBACK'", proactive.Provenance))
		}
		if proactive.SemanticAxis.DominantAxis != tc.Expected.DominantAxis {
			errors = append(errors, "semantic axis mismatch in proactive")
		}
		if proactive.CacheKey != tc.Expected.CacheKey {
			errors = append(errors, fmt.Sprintf("cache_key mismatch in proactive: got '%s', expected '%s'", proactive.CacheKey, tc.Expected.CacheKey))
		}

		if len(errors) == 0 {
			fmt.Println("  ✅ proactive")
			passedTests++
		} else {
			fmt.Printf("  ❌ proactive: %s\n", joinErrors(errors))
			allPassed = false
		}
	}

	// Test Q-Minsky params
	for _, tc := range testData.QMinskyTests {
		totalTests++
		fmt.Printf("\nTesting Q-Minsky: %s\n", tc.Name)

		params := vre.ComputeQMinskyParams(tc.Input, tc.NLevels)
		errors := []string{}

		if params.K != tc.Expected.K {
			errors = append(errors, fmt.Sprintf("k mismatch: got %d, expected %d", params.K, tc.Expected.K))
		}
		if params.M != tc.Expected.M {
			errors = append(errors, fmt.Sprintf("m mismatch: got %d, expected %d", params.M, tc.Expected.M))
		}

		if len(errors) == 0 {
			fmt.Println("  ✅ qminsky_params")
			passedTests++
		} else {
			fmt.Printf("  ❌ qminsky_params: %s\n", joinErrors(errors))
			allPassed = false
		}
	}

	fmt.Println("\n============================================================")
	fmt.Printf("Results: %d/%d tests passed\n", passedTests, totalTests)
	fmt.Println("============================================================")

	if !allPassed {
		os.Exit(1)
	}
}

func equalUint32Slice(a, b []uint32) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func equalUint8Slice(a, b []uint8) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func parseUint8(s string) uint8 {
	var n uint8
	fmt.Sscanf(s, "%d", &n)
	return n
}

func joinErrors(errors []string) string {
	if len(errors) == 0 {
		return ""
	}
	result := errors[0]
	for i := 1; i < len(errors); i++ {
		result += "; " + errors[i]
	}
	return result
}