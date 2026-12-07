# VRE 0.1 — Verification & Reasoning Engine

VRE is a host-independent reasoning library and turn runtime implemented in Go, Python, Rust, and Ruby. Its symbolic layer answers a concrete question: **do these expressions have the same structure after the supported logical rewrites?** Its runtime answers a different question: **may this input be processed locally, sent to a reasoning provider, or not processed at all?** Logical equivalence, confidence, and permission are separate decisions.

## Try the symbolic engine

From the repository root, run this example with Python 3.10 or later. It uses the local package directly; no model, credentials, or network connection is needed.

```sh
(cd photonic-vre && python3 -B - <<'PY'
from photonic_vre.phase1 import Proposition, Connective, ConnectiveType
from photonic_vre.normalize_ast import equivalent

a, b = Proposition("A"), Proposition("B")
ab = Connective(ConnectiveType.AND, a, b)
ba = Connective(ConnectiveType.AND, b, a)
print(equivalent(ab, ba), equivalent(ab, a))
PY
)
```

Output: `True False`. Reordering a conjunction does not change its canonical form. Dropping one of its operands does. Neither result says whether `A` or `B` is true. This API works on a typed abstract syntax tree (AST); the turn CLI is not a natural-language-to-logic compiler.

## What the engine introduces

| Layer | Mechanism | What it is for |
| --- | --- | --- |
| Text representation | An English gematria mapping assigns integers to characters. Modulo-5 reduction produces a smaller token stream; modulo-3 bucket counts select an axis called *Stasis*, *Flux*, or *Synthesis*. | Gives implementations reproducible features for inspection and routing. An axis is a signal, not evidence that a statement is true. |
| Q-Minsky parameters | The engine derives register parameters from tokens and a level count. | Supplies deterministic inputs for downstream computation; generating parameters is not running a quantum simulation. |
| Symbolic identity | Typed nodes represent variables, predicates, connectives, and quantifiers. Canonicalization handles supported rewrites such as conjunction reordering, De Morgan transformations, and renaming bound variables without capturing free ones. | Lets a caller compare formulas and derive keyed semantic cache identifiers without relying on display text. It is not a decision procedure for arbitrary logical equivalence. |
| Gated execution | Parse coverage, type coherence, axis stability, and a complexity budget determine whether VRE can handle a turn. A separate safety classifier must explicitly allow either execution path. | `vre` dispatches a trusted local tool; `llm` delegates to the configured reasoning provider; `block` permits neither. A missing classifier blocks by design. |
| Verification | Shared fixtures exercise the implementations; Lean 4 checks reference models of normalization, routing, and session state. | Runtime comparisons catch implementation drift. Lean establishes properties of the stated models, not of every line in the four ports. |

There are two different caches to keep straight. A **semantic key** identifies a canonical formula within an implementation; regenerate persisted keys made before the typed-identity change. The **turn cache** holds successful built-in `inspect` results for exact input within a session. A fresh safety decision is required even on a cache hit. See [turn runtime usage](docs/runtime.md) and the [provider protocol](docs/providers.md) to run that layer.

## Repository map

| Path | Contents |
| --- | --- |
| [`vre-go/`](vre-go/) | Native Go engine: tokenization, AST, binding, equivalence, cache keys, and the [confidence and safety gate](docs/runtime.md). |
| [`core/`](core/) | Go turn runtime. Imports the Go engine directly and adds tool dispatch, session memory, context selection, and provider adapters. |
| [`photonic-vre/`](photonic-vre/) | Python package and tests. `photonic_vre.phase1` defines the AST; `normalize_ast` exposes formula comparison; `phase4` is the turn CLI. |
| [`photonic-vre-rust/`](photonic-vre-rust/) | Rust crate, native turn binary, examples, and regression tests. |
| [`vre-ruby/`](vre-ruby/) | Ruby library, turn CLI, validators, and tests. |
| [`vre-lean/`](vre-lean/) | Lean definitions, model proofs, and fixture checks. |
| [`vre-test-suite/`](vre-test-suite/) | Shared language-independent vectors, validators, and cross-runtime CLI checks. |
| [`skills/vre-multi-operations/`](skills/vre-multi-operations/SKILL.md) | Operator guide: running the engines, auditing edge cases, and interpreting proof claims. |
| [`bindings/`](bindings/) | Legacy C ABI binding source; not needed by the native Go runtime or the example above. |
| [`phase5/`](phase5/README.md) | Design proposal for proof-carrying operations: retrieve candidate operators, validate their exact obligations with Lean, and optionally observe the exchange. Not a shipped execution path. |

## Verify a checkout

Run from the repository root. Choose the check for the claim you want to make:

```sh
(cd photonic-vre && python3 -B phase2_test.py)   # symbolic equivalence regressions
(cd vre-lean && lake build)                     # compile the reference models and proofs
python3 vre-test-suite/check_phase4.py          # compare all four CLIs and their provider requests
```

The parity check needs Go, Python, Ruby, Cargo, and loopback networking. It starts local fixture providers; it does not require live-model credentials. For tokenizer, substitution, cache-identity, and raw-input edge cases, follow the [whole-engine audit guide](skills/vre-multi-operations/references/semantic-edge-checks.md).
