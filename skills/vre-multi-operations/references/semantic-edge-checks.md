# Early-phase semantic audit

Run from the VRE checkout. Use separate invocations and inspect each exit status and the validator's reported tally. Leave `VRE_TEST_VECTORS` unset for the locked baseline. For the edge pass set it to the absolute path `$PWD/vre-test-suite/phase0_edge_vectors.json` **before** changing directories; do not overwrite the locked vector file. Check the checkout contains the fixture and that the validators honor the override. Confirm an edge case name appears in the output, not just a green total.

| Port | Phase 0 validator (from repo root) | Phase 1 binding regression |
|---|---|---|
| Python | `(cd vre-test-suite && python3 -B validate_python.py)` | `(cd photonic-vre && python3 -B binding_edge_test.py)` |
| Go | `(cd vre-go/cmd/validate && go run .)` | `(cd vre-go && go test -count=1 -v ./pkg/vre -run '^TestBindingCapture$')` |
| Ruby | `(cd vre-ruby && ruby validate_phase0.rb)` | `(cd vre-ruby && ruby binding_edge_test.rb)` |
| Rust | `(cd photonic-vre-rust && cargo run --locked --example validate_rust)` | `(cd photonic-vre-rust && cargo test --locked --test phase1_binding)` |

**Phase 0: distinguish agreement from correctness.** Derive expected tokens from the specified ASCII map, not one port's output. Try `Kİ` (two unmapped code points → two zeros); whole-string Unicode lowercasing can introduce ASCII letters or expand one input character. Include combining marks, embedded NUL, whitespace, empty input and the cache-prefix boundary. Construct tied axis counts with the losing bucket encountered first: tie priority must not depend on dictionary insertion order. Assert token count, reduced buckets, dominant axis and downstream proactive results.

**Phase 1: test lexical scope, not printed variable names.** Substitute free `y` for `x` in `∀y. f(x,y)`. Require that the replacement remains free and the original bound occurrence still refers to its binder; do not assert a particular fresh spelling. Repeat under a shadowing binder and through function/proposition arguments. For overlapping simultaneous substitutions, check `compose(s1,s2).apply(t)` against `s1.apply(s2.apply(t))` and check that neither map was mutated. Run these alongside the original parser/evaluator suites, not instead of them.

**Phase 2: pair every positive equivalence check with a negative control.** Check both the equivalence predicate and cache-key relation with the same test secret. Alpha-renaming a bound variable should preserve equivalence; changing it into a free variable should not. Compare a proposition and a variable with the same display name, an atom and its negation, and two formulas differing only in the scope of a binder. Distinguish false matches (unsafe reuse) from missed matches (lost reuse). Keep failing controls visible until the affected port passes; matching display strings or passing the Phase 4 exact-input cache test does not resolve a Phase 2 identity failure.
