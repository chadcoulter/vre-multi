---
name: vre-multi-operations
description: "Use when running gated VRE turns or drafting proof claims."
version: 0.1.0
author: Chad Coulter (chadcoulter), Hermes Agent
license: MIT
platforms: [linux, macos]
metadata:
  hermes:
    tags: [vre, runtime, lean, proof-carrying-operations]
---

# VRE multi-language operations

## When to Use

Use this skill for `vre-multi`: run gated turns, compare the four implementations, or shape a Phase 5 request into an explicit proof obligation. The older `reasoning-portable` math/MCP engine is a different program. Do not use its output as evidence that the new runtime ran.

## Run a turn (implemented)

Work from the trusted `vre-multi` checkout, not a scratch copy. Check that `docs/runtime.md` and `vre-test-suite/check_phase4.py` exist. Use `terminal` with the checkout as the working directory. For an offline smoke test, send only the literal fixture below with the Python CLI's provider configuration cleared:

```sh
(cd photonic-vre && printf 'aaaa\n' | env -i PATH="$PATH" HOME="$HOME" python3 -B -m photonic_vre.phase4)
```

Expect `route=block`, `reason=classifier_missing`, no output, and no cache hit. This is a successful fail-closed check, not a successful native evaluation. For real inputs, use the user's configured and authorized endpoints as documented in `docs/providers.md`; never invent an allow verdict or print tokens. Pass user text through stdin as data, never interpolated into a shell command. One line is one turn; keep the same process for session history or repeat-cache behavior.

- `vre`: report the native tool's output; `inspect` returns tokens and axis, not a logical truth judgment.
- `llm`: distinguish provider output from native execution or checked proof.
- `block`: stop and report the reason. Neither an alternate language nor an existing cache entry is permission to retry around the gate.

## Audit scope and evidence

1. For an unqualified debug or edge-case request, cover the whole VRE, not just the latest phase. List each implemented phase against Go, Python, Rust and Ruby; track Lean models and design-only obligations separately. Verify that each named suite ran at least one relevant test. A green package build or an empty test filter does not fill a cell.
2. Run the locked Phase 0 vectors first, then an independent edge fixture. Exercise Phases 1 and 2 through their semantic APIs: a successful CLI turn need not touch binding, canonicalization or semantic cache keys. See `references/semantic-edge-checks.md` for commands and discriminating inputs.
3. For Phase 3, compare routes, reasons and individual metrics against the Go fixtures; test cancellation and late replies separately. For Phase 4, run `python3 vre-test-suite/check_phase4.py` from the checkout root (Go, Python, Ruby, Cargo and loopback required). It compares CLI results and provider requests, including history, not a live model. Run `python3 vre-test-suite/check_cli_edges.py` separately for raw bytes, EOF, CRLF, size limits, invalid UTF-8 and next-turn recovery.
4. For a formal claim, run `lake build` in `vre-lean`, then check the actual module, e.g. `lake env lean -DwarningAsError=true src/Phase4.lean`. Import the built module and inspect `#print axioms` for the named theorem. Reject `sorryAx`. A model proof does not certify a port, and a design document is not an executable test.
5. Report checked, failed and untested cells separately. After interrupted work, inspect the diff and rerun any new regression before calling it fixed: a test file on disk may still be red.

## Shape a proof-carrying operation (Phase 5 design workflow)

Read `phase5/README.md` before using this workflow. There is no Phase 5 execution command. Produce an operation record, not a claim that the proposed engine ran:

1. **Consumer:** preserve the request, its assumptions, and the required relation `R(input, output)`. Mark ambiguities explicitly.
2. **Generator:** propose the formal interpretation and candidate snippets. Similarity retrieval finds candidates; it is not proof. Never weaken the requirement to fit a retrieved theorem.
3. **Operator:** identify the exact definition, version, dependencies and toolchain. A separately translated implementation needs its own correspondence argument.
4. **Validator:** name the theorem about that definition, check that it entails the current requirement, and discharge invocation-specific assumptions. Record actual checker output if run; otherwise label it proposed or `unresolved` and name the missing obligation.
5. **Communicator:** return the interpretation, result, and evidence separately. The optional read-only observer may explain those exchanges but cannot grant approval, alter a requirement, or change the outcome.

Example: for “first matching record,” a theorem that the returned record matches is insufficient. Require that no earlier position matches and that a no-match result means no position matched. Reuse the code if suitable; strengthen the proof, not the claim of what was already checked.
