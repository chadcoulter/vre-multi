#!/usr/bin/env bash
# VRE Test Suite Runner - Runs Python, Rust, Go, and Ruby validators

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PYTHON_VALIDATOR="$SCRIPT_DIR/validate_python.py"
RUST_VALIDATOR_DIR="$SCRIPT_DIR/../photonic-vre-rust"
GO_VALIDATOR_DIR="$SCRIPT_DIR/../vre-go/cmd/validate"
RUBY_VALIDATOR_DIR="$SCRIPT_DIR/../vre-ruby/bin"

echo "============================================================"
echo "VRE Test Suite - Language Agnostic Validator (Python + Rust + Go + Ruby)"
echo "============================================================"
echo ""

# Run Python validator
echo "Running Python validator..."
cd "$SCRIPT_DIR"
if python3 validate_python.py; then
    PYTHON_RESULT="PASS"
else
    PYTHON_RESULT="FAIL"
fi

echo ""
echo "Running Rust validator..."
cd "$RUST_VALIDATOR_DIR"
if cargo run --example validate_rust 2>&1 | grep -q "Results: 43/43 tests passed"; then
    RUST_RESULT="PASS"
else
    RUST_RESULT="FAIL"
fi

echo ""
echo "Running Go validator..."
cd "$GO_VALIDATOR_DIR"
if go run main.go 2>&1 | grep -q "Results: 43/43 tests passed"; then
    GO_RESULT="PASS"
else
    GO_RESULT="FAIL"
fi

echo ""
echo "Running Ruby validator..."
cd "$RUBY_VALIDATOR_DIR"
if ruby validate.rb 2>&1 | grep -q "Results: 43/43 tests passed"; then
    RUBY_RESULT="PASS"
else
    RUBY_RESULT="FAIL"
fi

echo ""
echo "============================================================"
echo "Summary:"
echo "  Python: $PYTHON_RESULT"
echo "  Rust:   $RUST_RESULT"
echo "  Go:     $GO_RESULT"
echo "  Ruby:   $RUBY_RESULT"
echo "============================================================"

if [ "$PYTHON_RESULT" = "PASS" ] && [ "$RUST_RESULT" = "PASS" ] && [ "$GO_RESULT" = "PASS" ] && [ "$RUBY_RESULT" = "PASS" ]; then
    echo "✅ All validators passed - implementations are in parity"
    exit 0
else
    echo "❌ Some validators failed"
    exit 1
fi