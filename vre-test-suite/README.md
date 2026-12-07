# VRE Test Suite - Language Agnostic Validator

This test suite validates the VRE (Verification & Reasoning Engine) gematria tokenization implementation across multiple languages (Python, Rust, Go, Ruby) to ensure parity.

## Structure

```
vre-test-suite/
├── test_vectors.json          # Canonical test vectors (source of truth)
├── validate_python.py         # Python validator
├── validate_rust.rs           # Rust validator (example in photonic-vre-rust)
├── run_validators.sh          # Runs all four validators
└── README.md                  # This file

../photonic-vre/               # Python implementation
../photonic-vre-rust/          # Rust implementation  
../vre-go/                     # Go implementation
    ├── pkg/vre/vre.go         # Core VRE package
    ├── cmd/validate/main.go   # Go validator
    └── cmd/debug/main.go      # Debug output example
../vre-ruby/                   # Ruby implementation
    ├── lib/vre.rb             # Core VRE library
    ├── bin/validate.rb        # Ruby validator
    └── bin/debug.rb           # Debug output example
```

## Test Vectors

The `test_vectors.json` file contains the canonical test cases that all implementations must pass. It includes:

- **Gematria mapping**: The official English gematria values (A=1..Z=26 with k=20, l=30, m=40, n=50, o=60, p=70, q=80, r=90, s=100, t=200, u=21, v=22, w=23, x=24, y=25, z=26, space=0)
- **Mod-3 axes**: Stasis (0), Flux (1), Synthesis (2)
- **Test cases**: 10 tokenization test cases covering various inputs
- **Q-Minsky params tests**: 3 test cases for register parameter derivation

## Running Validators

### Python
```bash
cd vre-test-suite
python3 validate_python.py
```

### Rust
```bash
cd photonic-vre-rust
cargo run --example validate_rust
```

### Go
```bash
cd vre-go/cmd/validate
go run main.go
```

### Ruby
```bash
cd vre-ruby/bin
ruby validate.rb
```

### All Four
```bash
cd vre-test-suite
./run_validators.sh
```

## Test Coverage

| Test | Description |
|------|-------------|
| `hello_world` | Basic tokenization with space |
| `quantum_fourier_transform` | Multi-word technical phrase |
| `phase_estimation` | Flux-dominant axis |
| `quantum_teleportation` | Synthesis-dominant axis |
| `empty_string` | Edge case |
| `spaces_only` | Only whitespace |
| `single_char_a` | Single character (Flux) |
| `single_char_t` | Single character (Synthesis) |
| `uppercase_handling` | Case insensitivity |
| `mixed_case_with_punctuation` | Real-world input with punctuation |

Each test validates:
- ✅ Raw tokens (gematria values)
- ✅ Reduced tokens (mod-5 buckets)
- ✅ Mod-3 semantic axis classification
- ✅ Dominant axis with deterministic tie-breaking (Stasis > Flux > Synthesis)
- ✅ Cache key generation (dot-joined prefix)
- ✅ Proactive tokenization structure
- ✅ Q-Minsky register parameters (k, m)

## Implementation Comparison

| Feature | Python | Rust | Go | Ruby |
|---------|--------|------|-----|------|
| **Gematria mapping** | dict with `ch.lower()` lookup | `phf::Map` + `lazy_static` HashMap | map[rune]uint32 with case folding | Hash with `ch.downcase` lookup |
| **Mod-5 reduction** | `val % 5` | `(val % 5) as u8` | `uint8(val % 5)` | `val % 5` |
| **Mod-3 axis** | `val % 3` | `(val % 3) as u8` | `uint8(val % 3)` | `val % 3` |
| **Dominant axis tie-break** | Stasis > Flux > Synthesis | Same: `(count, 2 - axis)` max key | Same priority loop | Same priority loop |
| **Cache key** | `'.'.join(str(t) for t in tokens[:10])` | Same logic | Same logic | `tokens.first(10).map(&:to_s).join('.')` |
| **Proactive tokenization** | Returns dict with timestamp, provenance="FALLBACK" | Returns `ProactiveTokenization` struct | Returns `ProactiveTokenization` struct | Returns `ProactiveTokenization` struct |

## Adding New Languages

To add a new language implementation:

1. Create a validator that reads `test_vectors.json`
2. Implement the VRE interface for your language
3. Run the validator against the test vectors
4. All 43 test assertions must pass

## Deterministic Tie-Breaking

When multiple axes have the same count, the dominant axis is chosen with priority:
1. **Stasis (0)** - highest priority
2. **Flux (1)** - middle priority  
3. **Synthesis (2)** - lowest priority

This ensures consistent behavior across all implementations.

## Test Results

```
✅ Python: 43/43 tests passed
✅ Rust:   43/43 tests passed 
✅ Go:     43/43 tests passed
✅ Ruby:   43/43 tests passed
```

All four implementations produce byte-for-byte identical output for all test cases.