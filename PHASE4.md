# Running the native Phase 4 turn runtimes

Each command reads one UTF-8 turn per line and emits one JSON routing result per line. From the repository root, choose one:

    (cd core && go run .)
    (cd photonic-vre && python3 -m photonic_vre.phase4)
    (cd vre-ruby && ruby bin/hermes-vre)
    (cd photonic-vre-rust && cargo run --locked --bin hermes-vre)

All four use the `HERMES_GO_*` configuration and the JSON provider protocol documented in `core/provider/README.md`. Without a safety endpoint the default result is `block` / `classifier_missing`. Each CLI accepts `-tool NAME`; only the trusted built-in `inspect` is cacheable. Cache and successful-turn history are local to one running session. Nothing installs or replaces Hermes Agent.

Run `python3 vre-test-suite/check_phase4.py` from the root to compare all four CLIs against the same loopback providers. Use `--rust-bin /absolute/path/to/hermes-vre` for an already-built Rust binary. The check compares every turn and outbound JSON request, including history and denied repeats; it does not require provider credentials.
