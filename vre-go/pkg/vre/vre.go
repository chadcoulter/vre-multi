package vre

// GematriaMap is the English gematria mapping
// A=1..Z=26 with k=20, l=30, m=40, n=50, o=60, p=70, q=80, r=90, s=100, t=200, u=21, v=22, w=23, x=24, y=25, z=26, space=0
var GematriaMap = map[rune]uint32{
	'a': 1, 'b': 2, 'c': 3, 'd': 4, 'e': 5, 'f': 6, 'g': 7, 'h': 8, 'i': 9, 'j': 10,
	'k': 20, 'l': 30, 'm': 40, 'n': 50, 'o': 60, 'p': 70, 'q': 80, 'r': 90, 's': 100,
	't': 200, 'u': 21, 'v': 22, 'w': 23, 'x': 24, 'y': 25, 'z': 26,
	' ': 0, '\n': 0, '\t': 0,
}

// Mod3AxisNames maps mod-3 values to axis names
var Mod3AxisNames = map[uint8]string{
	0: "Stasis",
	1: "Flux",
	2: "Synthesis",
}

// TokenizeResult contains the result of tokenization
type TokenizeResult struct {
	Tokens  []uint32
	Reduced []uint8 // mod-5 buckets
	Count   int
}

// ReducedResult contains only reduced (mod-5) buckets
type ReducedResult struct {
	Reduced []uint8
	Count   int
}

// SemanticAxisResult contains the semantic axis classification result
type SemanticAxisResult struct {
	Text              string
	RawTokens         []uint32
	Mod3Tokens        []uint8
	BucketCounts      map[uint8]int
	DominantAxis      uint8
	DominantAxisName  string
	StasisCount       int
	FluxCount         int
	SynthesisCount    int
}

// QMinskyParamsResult contains Q-Minsky register parameters
type QMinskyParamsResult struct {
	Text        string
	NLevels     int
	K           uint32 // cinc increment (tokens[0] % n_levels)
	M           uint32 // prep state (tokens[1] % n_levels)
	FirstTokens []uint32
}

// ProactiveTokenization contains the full proactive reasoning tokenization result
type ProactiveTokenization struct {
	Concept         string
	Timestamp       string // ISO 8601
	SemanticAxis    SemanticAxisResult
	CacheKey        string
	QMinskyParams   QMinskyParamsResult
	Provenance      string // "FALLBACK" or "MCP"
	TokenizeResult  TokenizeResult
}

// getGematriaValue returns the gematria value for a character (case-insensitive)
func getGematriaValue(ch rune) uint32 {
	if val, ok := GematriaMap[ch]; ok {
		return val
	}
	// Try lowercase
	lower := toLower(ch)
	if val, ok := GematriaMap[lower]; ok {
		return val
	}
	return 0
}

// toLower converts a rune to lowercase (ASCII only)
func toLower(ch rune) rune {
	if ch >= 'A' && ch <= 'Z' {
		return ch + ('a' - 'A')
	}
	return ch
}

// Tokenize text using English gematria mapping
func Tokenize(text string) TokenizeResult {
	tokens := make([]uint32, 0, len(text))
	reduced := make([]uint8, 0, len(text))

	for _, ch := range text {
		val := getGematriaValue(ch)
		tokens = append(tokens, val)
		reduced = append(reduced, uint8(val%5))
	}

	return TokenizeResult{
		Tokens:  tokens,
		Reduced: reduced,
		Count:   len(tokens),
	}
}

// TokenizeFallback quick standalone tokenization (no caching)
func TokenizeFallback(text string) []uint32 {
	tokens := make([]uint32, 0, len(text))
	for _, ch := range text {
		tokens = append(tokens, getGematriaValue(ch))
	}
	return tokens
}

// TokenizeReduced returns only reduced (mod-5) buckets
func TokenizeReduced(text string) ReducedResult {
	result := Tokenize(text)
	return ReducedResult{
		Reduced: result.Reduced,
		Count:   result.Count,
	}
}

// SemanticAxis computes mod-3 semantic axis classification for a concept
func ComputeSemanticAxis(text string) SemanticAxisResult {
	result := Tokenize(text)
	rawTokens := result.Tokens

	mod3Tokens := make([]uint8, len(rawTokens))
	for i, t := range rawTokens {
		mod3Tokens[i] = uint8(t % 3)
	}

	counts := make(map[uint8]int)
	for _, m := range mod3Tokens {
		counts[m]++
	}

	// Deterministic tie-breaking: Stasis(0) > Flux(1) > Synthesis(2)
	dominantAxis := uint8(0)
	maxCount := -1
	for axis := uint8(0); axis <= 2; axis++ {
		count := counts[axis]
		if count > maxCount || (count == maxCount && axis < dominantAxis) {
			maxCount = count
			dominantAxis = axis
		}
	}

	stasisCount := counts[0]
	fluxCount := counts[1]
	synthesisCount := counts[2]

	return SemanticAxisResult{
		Text:             text,
		RawTokens:        rawTokens,
		Mod3Tokens:       mod3Tokens,
		BucketCounts:     counts,
		DominantAxis:     dominantAxis,
		DominantAxisName: Mod3AxisNames[dominantAxis],
		StasisCount:      stasisCount,
		FluxCount:        fluxCount,
		SynthesisCount:   synthesisCount,
	}
}

// Mod3Axis computes mod-3 axis for a list of tokens
func Mod3Axis(tokens []uint32) []uint8 {
	mod3 := make([]uint8, len(tokens))
	for i, t := range tokens {
		mod3[i] = uint8(t % 3)
	}
	return mod3
}

// DominantAxis gets dominant axis from tokens
func DominantAxis(tokens []uint32) (uint8, string) {
	mod3 := Mod3Axis(tokens)
	counts := make(map[uint8]int)
	for _, m := range mod3 {
		counts[m]++
	}

	dominant := uint8(0)
	maxCount := -1
	for axis := uint8(0); axis <= 2; axis++ {
		count := counts[axis]
		if count > maxCount || (count == maxCount && axis < dominant) {
			maxCount = count
			dominant = axis
		}
	}
	return dominant, Mod3AxisNames[dominant]
}

// CacheKey generates deterministic cache key from raw tokens (join with '.')
func CacheKey(text string, prefixLength *int) string {
	result := Tokenize(text)
	prefixLen := 10
	if prefixLength != nil && *prefixLength < prefixLen {
		prefixLen = *prefixLength
	}
	if prefixLen > len(result.Tokens) {
		prefixLen = len(result.Tokens)
	}

	parts := make([]string, prefixLen)
	for i := 0; i < prefixLen; i++ {
		parts[i] = uint32ToString(result.Tokens[i])
	}
	return joinStrings(parts, ".")
}

// CacheKeyFromTokens generates cache key from token list
func CacheKeyFromTokens(tokens []uint32, prefixLength *int) string {
	prefixLen := 10
	if prefixLength != nil && *prefixLength < prefixLen {
		prefixLen = *prefixLength
	}
	if prefixLen > len(tokens) {
		prefixLen = len(tokens)
	}

	parts := make([]string, prefixLen)
	for i := 0; i < prefixLen; i++ {
		parts[i] = uint32ToString(tokens[i])
	}
	return joinStrings(parts, ".")
}

// uint32ToString converts uint32 to string
func uint32ToString(n uint32) string {
	if n == 0 {
		return "0"
	}
	digits := make([]byte, 0, 10)
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}
	return string(digits)
}

// joinStrings joins strings with separator
func joinStrings(parts []string, sep string) string {
	if len(parts) == 0 {
		return ""
	}
	result := parts[0]
	for i := 1; i < len(parts); i++ {
		result += sep + parts[i]
	}
	return result
}

// QMinskyParams derives Q-Minsky register parameters from gematria tokens
// k = tokens[0] % n_levels (cinc increment)
// m = tokens[1] % n_levels (prep state)
func ComputeQMinskyParams(text string, nLevels int) QMinskyParamsResult {
	result := Tokenize(text)
	raw := result.Tokens

	var k, m uint32
	if len(raw) > 0 {
		k = raw[0] % uint32(nLevels)
	}
	if len(raw) > 1 {
		m = raw[1] % uint32(nLevels)
	} else {
		m = 1 % uint32(nLevels)
	}

	firstTokens := raw
	if len(firstTokens) > 5 {
		firstTokens = firstTokens[:5]
	}

	return QMinskyParamsResult{
		Text:        text,
		NLevels:     nLevels,
		K:           k,
		M:           m,
		FirstTokens: firstTokens,
	}
}

// QMinskyParamsFromTokens derives Q-Minsky params from pre-computed tokens
func QMinskyParamsFromTokens(tokens []uint32, nLevels int) QMinskyParamsResult {
	var k, m uint32
	if len(tokens) > 0 {
		k = tokens[0] % uint32(nLevels)
	}
	if len(tokens) > 1 {
		m = tokens[1] % uint32(nLevels)
	} else {
		m = 1 % uint32(nLevels)
	}

	firstTokens := tokens
	if len(firstTokens) > 5 {
		firstTokens = firstTokens[:5]
	}

	return QMinskyParamsResult{
		Text:        "from_tokens",
		NLevels:     nLevels,
		K:           k,
		M:           m,
		FirstTokens: firstTokens,
	}
}

// ProactiveTokenize performs proactive reasoning tokenization (required at each reasoning step)
func ProactiveTokenize(concept string) ProactiveTokenization {
	return ProactiveTokenizeWithOptions(concept, nil)
}

// ProactiveTokenizeWithOptions performs proactive tokenization with custom n_levels
func ProactiveTokenizeWithOptions(concept string, nLevels *int) ProactiveTokenization {
	nl := 256
	if nLevels != nil {
		nl = *nLevels
	}

	// Generate ISO 8601 timestamp (placeholder for now)
	timestamp := "2024-01-01T00:00:00.000Z"

	return ProactiveTokenization{
		Concept:        concept,
		Timestamp:      timestamp,
		SemanticAxis:   ComputeSemanticAxis(concept),
		CacheKey:       CacheKey(concept, nil),
		QMinskyParams:  ComputeQMinskyParams(concept, nl),
		Provenance:     "FALLBACK",
		TokenizeResult: Tokenize(concept),
	}
}

// BatchProactiveTokenize performs batch proactive tokenization
func BatchProactiveTokenize(concepts []string, nLevels *int) []ProactiveTokenization {
	results := make([]ProactiveTokenization, len(concepts))
	for i, c := range concepts {
		results[i] = ProactiveTokenizeWithOptions(c, nLevels)
	}
	return results
}