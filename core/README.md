# Phase 4: pure-Go Hermes turn runtime

Build in `core` with `CGO_ENABLED=0 go build -o build/hermes-go .`. The binary embeds the sibling `vre-go` module at compile time. Send one plain-text turn per stdin line; each stdout line is a JSON decision. Without configuration, `printf 'aaaa\n' | ./build/hermes-go` returns `block` with reason `classifier_missing`.

Configure trusted safety and optional reasoning endpoints using the protocol in `provider/README.md`. Every turn, including an exact repeat, needs fresh safety approval before native execution, cache access, or model fallback. `-tool` selects the native tool; the linked `inspect` tool is the default. Register additional trusted compiled Go tools through the skill interface. No dynamic libraries, shell execution or provider secrets are needed to run the test suite. History, cache and credentials are process-local; there is no persistent vault or session recovery. This is the Phase 4 integration runtime, not a replacement for every feature of the installed Hermes application.

Verify with `go test -race -count=1 ./...` and `go vet ./...`. `TestPhase4CLIRoutes` uses loopback HTTP fixtures for a native turn, a cache hit, a denied repeat and a fallback with history.
