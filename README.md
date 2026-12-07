# Hermes Rewrite

**Primary**: Go (runtime, skills, tools, compression, memory)
**Hot Path**: Rust cdylib via cgo (VRE: gematria, HMAC, Q-Minsky, parser, evaluator)
**Proofs**: Lean 4 (compile-time only: AST, parser, normalization, evaluator)
**Validation**: Go + Ruby (CI only, independent implementations)

## Structure

```
hermes-rewrite/
├── core/                 # Go runtime
│   ├── go.mod
│   ├── main.go
│   ├── runtime/          # Agent loop, turn handling
│   ├── skills/           # Plugin system (Go plugin + interfaces)
│   ├── tools/            # Tool executor, dispatch
│   ├── compression/      # Context compressor
│   ├── memory/           # Memory manager
│   ├── credentials/      # Credential pool, vault
│   └── config/           # Config schema
│
├── vre/                  # Rust cdylib (cgo)
│   ├── Cargo.toml
│   ├── src/
│   │   ├── lib.rs
│   │   ├── gematria.rs
│   │   ├── normalize.rs
│   │   ├── cache.rs
│   │   ├── ast.rs
│   │   ├── parse.rs
│   │   ├── eval.rs
│   │   ├── normalize_ast.rs
│   │   └── confidence.rs
│   └── include/vre.h     # C ABI header
│
├── proofs/               # Lean 4 (compile-time only)
│   ├── lakefile.toml
│   └── Hermes/
│       ├── AST.lean
│       ├── Parser.lean
│       ├── Normalize.lean
│       └── Evaluator.lean
│
├── validation/           # CI only
│   ├── go/               # vre-go
│   └── ruby/             # vre-ruby
│
└── bindings/
    └── go_vre.go         # cgo bindings
```

## Quick Start

```bash
# Build Rust VRE cdylib
cd vre && cargo build --release

# Build Go runtime (links Rust cdylib via cgo)
cd core && go build -o hermes .

# Run Lean proofs
cd proofs && lake build

# Run validation
cd validation/go && go test ./...
cd validation/ruby && ruby test/runner.rb
```

## Language Decision

See [LANGUAGE_DECISION.md](LANGUAGE_DECISION.md) for why Go over Rust/Ruby.