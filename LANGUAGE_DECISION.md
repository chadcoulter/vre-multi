# Language Decision: Why Go for Hermes Rewrite

## Decision
**Go is the primary language for the Hermes rewrite.** Rust is used only for the VRE hot path (cdylib via cgo). Ruby is used only for cross-validation. Lean 4 is used only for compile-time proofs.

---

## Why Not Rust as Primary?

| Concern | Reality |
|---------|---------|
| **Plugin/skill system** | Rust's `dyn Trait` + dynamic loading (`libloading`) works but is verbose, unsafe-heavy, and lacks a stable plugin ABI. Every skill becomes a `cdylib` with manual symbol management. |
| **Async ecosystem** | Tokio is excellent but adds cognitive load. Hermes' turn/loop model maps naturally to goroutines, not `async fn` + executors. |
| **Team velocity** | Borrow checker fights dynamic patterns (late binding, runtime config, hot reload). Prototyping in Rust is 2-3x slower than Go. |
| **Compilation speed** | Rust clean builds are slow. Go builds in seconds. Iteration speed matters for a system this size. |
| **Runtime reflection** | Hermes relies on runtime type inspection, dynamic tool schemas, skill introspection. Rust has no reflection; requires manual `serde` + trait objects everywhere. |
| **Deployment** | Single binary (tie with Go), but cross-compilation is more complex. |

**Rust's role**: VRE cdylib only. Called via cgo from Go. Zero-copy token streams. No Rust in the main runtime.

---

## Why Not Ruby as Primary?

| Concern | Reality |
|---------|---------|
| **Performance** | MRI Ruby is 10-50x slower than Go for CPU-bound work (tokenization, compression, crypto). YJIT helps but not enough. |
| **Concurrency** | Thread model is heavy; no native goroutine equivalent. Async gems exist but aren't first-class. |
| **Deployment** | Requires runtime + gems. Not a single binary. Container images are larger. |
| **Type safety** | No static types (Sorbet/RBS are opt-in). Hermes' skill/plugin/tool contracts benefit from compile-time checking. |
| **Ecosystem** | LLM SDKs, gRPC, protobuf tooling are second-class vs Go. |
| **Team hiring** | Go talent pool is larger for systems/backend work. |

**Ruby's role**: Cross-validation only. Independent implementation of VRE pipeline to catch spec bugs.

---

## Why Go?

| Requirement | Go Fit |
|-------------|--------|
| **Plugin system** | `plugin` package + interfaces = native dynamic loading. Skills compile to `.so`, implement `Skill` interface, loaded at runtime. |
| **Concurrency** | Goroutines + channels = direct mapping to Hermes' turn loop, tool rounds, parallel skill execution. |
| **Single binary** | `go build` → one static binary. Cross-compilation: `GOOS=linux GOARCH=amd64 go build`. |
| **Build speed** | Seconds for full rebuild. Critical for iteration. |
| **Interfaces** | Implicit satisfaction = clean skill/plugin/tool contracts. No generics boilerplate for dynamic dispatch. |
| **Standard library** | HTTP, JSON, crypto, templates, testing — all first-class. No dependency hell. |
| **LLM SDKs** | OpenAI, Anthropic, Google, Ollama — all have maintained Go clients. |
| **cgo integration** | Direct calls to Rust cdylib. Zero-copy for `[]byte` token streams. |
| **Team velocity** | Simple language, fast onboarding, readable code. |
| **Observability** | pprof, expvar, OpenTelemetry — built-in or trivial. |

---

## Architecture Summary

```
┌─────────────────────────────────────────────────────────────┐
│                    Go Runtime (single binary)               │
├─────────────────────────────────────────────────────────────┤
│  • Agent loop, turn handling, context management            │
│  • Skill registry (plugin .so loader + interface)           │
│  • Tool executor, dispatch, guards                          │
│  • Context compression, memory, credentials                 │
│  • Config, logging, observability                           │
│  • cgo bindings → Rust VRE cdylib                           │
└─────────────────────────────────────────────────────────────┘
                              │ cgo
                              ▼
┌─────────────────────────────────────────────────────────────┐
│                    Rust VRE cdylib                          │
├─────────────────────────────────────────────────────────────┤
│  • gematria_tokenize()                                      │
│  • normalize_input()                                        │
│  • hmac_cache_key() / qminsky_params()                      │
│  • parse() / eval() / normalize_ast() / confidence()        │
│  • Exports C ABI only — no Rust runtime in Go binary        │
└─────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────┐
│                    Lean 4 (compile-time only)               │
├─────────────────────────────────────────────────────────────┤
│  • AST type definitions + well-formedness                   │
│  • Parser soundness proofs                                  │
│  • Normalization correctness (commutativity, De Morgan...)  │
│  • Evaluator type preservation                              │
│  • Compiles to NOTHING at runtime — proofs only             │
└─────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────┐
│              Go/Ruby Validation (CI only)                   │
├─────────────────────────────────────────────────────────────┤
│  • vre-go: validates Rust cdylib against spec               │
│  • vre-ruby: validates full pipeline against test vectors   │
│  • Run in CI — not deployed                                 │
└─────────────────────────────────────────────────────────────┘
```

---

## Migration Path from Python

1. **Go runtime skeleton** — agent loop, turn handling, skill registry
2. **Rust VRE cdylib** — port existing `photonic-vre` + extensions
3. **cgo bindings** — Go calls Rust for hot paths
4. **Port compression/memory/credentials** — Python → Go module by module
5. **Lean proofs** — write in parallel with Rust parser/evaluator
6. **Cut over** — run both, compare outputs, switch traffic
7. **Retire Python** — delete `hermes-agent` Python codebase

---

## Decision Finality

This is not up for debate per cycle. The rewrite proceeds in Go with Rust cdylib for VRE. Ruby/Lean stay in validation/proof roles. Any proposal to change primary language requires a new decision document with benchmarks proving >2x improvement on a real workload.