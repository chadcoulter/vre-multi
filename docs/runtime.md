# Integrating the VRE turn runtime

Use the library directly for tokenization or symbolic operations. Use the turn runtime when an application needs an authorization decision before invoking a native tool or a reasoning service. The host owns the classifier and reasoning endpoints. VRE has been vetted on Hermes; it does not require that host, its account, or its tooling.

## Start a session

From the repository root, choose one implementation. Each reads one UTF-8 input per line and writes one JSON result per line. Reuse the process to retain session history. Use `-tool NAME` to select a registered native tool; the default is `inspect`.

```sh
(cd core && go run .)
(cd photonic-vre && python3 -m photonic_vre.phase4)
(cd vre-ruby && ruby bin/hermes-vre)
(cd photonic-vre-rust && cargo run --locked --bin hermes-vre)
```

The Ruby and Rust executable names and the `HERMES_GO_*` configuration prefix are compatibility identifiers. They work from an ordinary shell. With no safety endpoint, a turn returns `block` with reason `classifier_missing`; this is expected, not a request to bypass the gate.

## Routing contract

| Route | Meaning |
| --- | --- |
| `vre` | Safety explicitly allowed the input, the input is supported, and all confidence checks passed. Dispatch the native tool. |
| `llm` | Safety explicitly allowed the input, but the native route cannot handle it confidently. Send it to the configured reasoning provider with bounded history. |
| `block` | Return no tool or model output. Denials, missing or late classifier replies, errors, and unknown verdicts are not approvals. Treat unrecognized routes as blocked. |

The runtime rejects inputs over 8,192 bytes before classification. Confidence averages parse coverage, static type coherence, axis agreement across two whitespace perturbations, and compliance with the complexity budget (depth 64, 16 distinct variable or binder names, 8,192 node visits). Native word input is limited to ASCII letters and space, tab or newline separators, excluding reserved logical words. A full score indicates eligibility for native processing, not the truth of a sentence. The classifier runs alongside scoring with a two-second cap or an earlier caller deadline.

The Go library entry point is `vre.ProactiveTokenizeGated`; `ProactiveTokenize` alone produces diagnostics, not permission. Only the built-in `inspect` tool can use the session's exact-input cache. A repeat still needs a new safety decision. Successful history is bounded and process-local; it is not a persistent vault. See the [provider protocol](providers.md) for the wire format, limits, credentials and error handling.
