# VRE Implementation Plan: Multi-Language Reference, Pure Go Rewrite

## Decision Summary

| Layer | Language | Purpose |
|-------|----------|---------|
| **Hermes Rewrite** | **Pure Go** | Single binary, native plugins, VRE embedded |
| **VRE Reference Implementations** | **4 Languages** | Cross-validation, advantage evaluation |
| - Python | `photonic-vre` | Original, MCP tools, accessibility |
| - Rust | `vre-rust` | Performance baseline, cdylib option |
| - Go | `vre-go` | **Primary for rewrite** (embedded) |
| - Lean 4 | `vre-lean` | Formal proofs (AST, parser, normalization) |
| - Ruby | `vre-ruby` | Independent validation |

---

## VRE Minimums (Phase 0 — All 4 Languages)

Each implementation must pass **identical test vectors** (13 cases from `vre-test-suite/test_vectors.json`):

### Core Tokenization
- `gematria_tokenize(text)` → tokens[], reduced_mod5[], count
- Exact gematria map: A=1..Z=26, k=20, l=30, m=40, n=50, o=60, p=70, q=80, r=90, s=100, t=200, u=21, v=22, w=23, x=24, y=25, z=26, space=0

### Secure Foundation (P0)
- `normalize_input(text)` → NFC + strip control chars (keep \n, \t)
- `hmac_cache_key(tokens, secret)` → HMAC-BLAKE2b(full_token_sequence)
- `qminsky_params(tokens, n_levels)` → splitmix64 over ALL tokens → k, m

### Validation
- All 4 implementations produce identical outputs for 13 test vectors
- Cross-language test runner in CI

---

## Phase 1: Semantic Layer (Go + Lean 4)

**Go** (`vre-go` extended):
- AST types (`ast.go`)
- Recursive descent parser (`parse.go`)
- Evaluator with environment (`eval.go`)
- Connectives/quantifiers as transforms (`logic.go`)
- Variable binding/substitution (`bind.go`)

**Lean 4** (`vre-lean`):
- `AST.lean` — type definitions + well-formedness
- `Parser.lean` — grammar + soundness proof
- `Normalize.lean` — canonicalization proofs (commutativity, De Morgan, alpha-equiv, associativity)
- `Evaluator.lean` — type preservation proof

---

## Phase 2: Semantic Equivalence (Go)

- `normalize_ast.go` — canonicalization rules
- `cache.go` — semantic cache key = HMAC(canonical_ast, secret)
- Commutativity: `x+y` ≡ `y+x`
- De Morgan: `¬(a∧b)` ≡ `¬a∨¬b`
- Alpha-equivalence: bound var renaming
- Associativity: flatten nested ∧/∨

---

## Phase 3: Fallback Gating (Go)

- `confidence.go` — 4-metric scorer:
  1. Parse coverage (tokens consumed / total)
  2. Type coherence (AST type-check passes)
  3. Semantic stability (axis consistency under perturbation)
  4. Complexity budget (nesting depth + var count)
- `proactive.go` — extended proactive_tokenize with confidence + safety gate result
- Safety gate: parallel LLM safety classifier (interface, pluggable)

---

## Phase 4: Hermes Integration (Pure Go Rewrite)

```
hermes/
├── main.go
├── runtime/          # Agent loop, turn handling (goroutines)
├── skills/           # Plugin system (Go plugin + interfaces)
├── tools/            # Tool executor, dispatch
├── compression/      # Context compressor (uses VRE semantic axis)
├── memory/           # Memory manager
├── credentials/      # Credential pool, vault
├── config/           # Config schema
└── vre/              # VRE embedded (pure Go)
    ├── gematria.go
    ├── normalize.go
    ├── cache.go
    ├── qminsky.go
    ├── ast.go
    ├── parse.go
    ├── eval.go
    ├── logic.go
    ├── bind.go
    ├── normalize_ast.go
    ├── confidence.go
    └── proactive.go
```

---

## Evaluation Matrix (Maintain All 4)

| Dimension | Python | Rust | Go | Lean 4 | Ruby |
|-----------|--------|------|-----|--------|------|
| **Correctness** | Reference | Verified | Primary | Proven | Independent |
| **Performance** | Baseline | Max | Target | N/A | Check |
| **Embeddability** | MCP/tools | cdylib | **Native** | N/A | N/A |
| **Proofs** | N/A | N/A | N/A | **Full** | N/A |
| **Validation** | N/A | Cross | Self | Meta | Cross |

**Decision trigger**: After Phase 1, compare Go vs Rust performance on real workloads. If Rust >2x faster on tokenization hot path, keep Rust cdylib option. Otherwise pure Go.

---

## Test Vectors (Locked)

File: `vre-test-suite/test_vectors.json` (13 cases)

| Test | Input | Expected Tokens | Cache Key (prefix10) | Dominant Axis |
|------|-------|-----------------|---------------------|---------------|
| hello_world | "hello world" | [8,5,30,30,60,0,23,60,90,30,4] | "8.5.30.30.60.0.23.60.90.30" | Stasis |
| quantum_fourier | "quantum Fourier transform" | 25 tokens | "80.21.1.50.200.21.40.0.6.60" | Stasis |
| phase_estimation | "phase estimation" | 16 tokens | "70.8.1.100.5.0.5.100.200.9" | Flux |
| quantum_teleportation | "quantum teleportation" | 21 tokens | "80.21.1.50.200.21.40.0.60.90" | Synthesis |
| ... | ... | ... | ... | ... |

All 4 implementations must match exactly.

---

## Timeline

| Week | Deliverable |
|------|-------------|
| 1 | Phase 0: All 4 languages pass 13 test vectors + P0 secure foundation |
| 2 | Phase 1: Go semantic layer (AST, parser, eval) + Lean proofs |
| 3 | Phase 2: Semantic equivalence (canonicalization, semantic cache) |
| 4 | Phase 3: Fallback gating (confidence, safety gate) |
| 5-6 | Phase 4: Pure Go Hermes rewrite with embedded VRE |

---

## Repo Structure

```
hermes-rewrite/
├── hermes/                 # Pure Go rewrite (Phase 4)
│   ├── main.go
│   ├── go.mod
│   └── ... (runtime, skills, tools, compression, memory, credentials, config, vre)
│
├── vre-python/             # photonic-vre (Phase 0 reference)
│   └── ... (existing)
│
├── vre-rust/               # vre-rust (Phase 0 + cdylib option)
│   ├── Cargo.toml
│   └── src/
│       ├── lib.rs
│       ├── gematria.rs
│       ├── normalize.rs
│       ├── cache.rs
│       ├── qminsky.rs
│       └── ast.rs (Phase 1)
│
├── vre-go/                 # **Primary for rewrite** (Phase 0-3)
│   ├── go.mod
│   └── vre/
│       ├── gematria.go
│       ├── normalize.go
│       ├── cache.go
│       ├── qminsky.go
│       ├── ast.go (Phase 1)
│       ├── parse.go (Phase 1)
│       ├── eval.go (Phase 1)
│       ├── logic.go (Phase 1)
│       ├── bind.go (Phase 1)
│       ├── normalize_ast.go (Phase 2)
│       ├── confidence.go (Phase 3)
│       └── proactive.go (Phase 3)
│
├── vre-lean/               # Formal proofs (Phase 1+)
│   ├── lakefile.toml
│   └── VRE/
│       ├── AST.lean
│       ├── Parser.lean
│       ├── Normalize.lean
│       └── Evaluator.lean
│
├── vre-ruby/               # Cross-validation (Phase 0)
│   └── lib/vre.rb
│
├── vre-test-suite/         # Shared test vectors
│   └── test_vectors.json
│
└── LANGUAGE_DECISION.md    # Why pure Go rewrite
```

---

## Success Criteria

1. **All 4 languages** pass identical 13 test vectors + P0 secure foundation
2. **Go implementation** passes semantic layer tests (negation, quantification, connectives, binding, conditionals)
3. **Lean 4 proofs** compile (AST well-formedness, parser soundness, normalization correctness)
4. **Semantic equivalence** works: `cache_key("x+y") == cache_key("y+x")`, De Morgan holds
5. **Confidence gating** routes low-confidence to LLM, safety gate blocks malicious
6. **Pure Go Hermes** runs agent loop with embedded VRE, single binary, native plugins