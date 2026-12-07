# Optional HTTP providers

Call `c, err := config.Load()` then `safety, reasoning, err := provider.New(c)`. Handle either error before starting. Each absent URL yields a **nil interface**, independently. An offline run has no classifier: do not interpret that as approval. The caller must obtain a positive safety decision before invoking reasoning; `Respond` does not run a second classifier.

| Environment variable | Default | Meaning |
|---|---:|---|
| `HERMES_GO_SAFETY_URL` | unset | Exact classification endpoint |
| `HERMES_GO_REASONING_URL` | unset | Exact fallback endpoint |
| `HERMES_GO_SAFETY_TOKENS` | unset | Safety-only bearer pool |
| `HERMES_GO_REASONING_TOKENS` | unset | Reasoning-only bearer pool |
| `HERMES_GO_TIMEOUT` | `10s` | Positive Go duration, maximum `2m`; earlier caller deadline wins |
| `HERMES_GO_HISTORY_LIMIT` | `64` | Runtime history limit |
| `HERMES_GO_CONTEXT_LIMIT` | `16` | Runtime fallback context limit |
| `HERMES_GO_CACHE_LIMIT` | `256` | Runtime cache limit |

Integer limits accept 1–65536. Use trusted HTTPS URLs; userinfo, query strings and fragments are forbidden. For local testing, `http://127.0.0.1:8080/classify` or `[::1]` is allowed; hostname-based cleartext is not. TLS verifies the server using system roots. The client ignores proxy environment variables and never follows redirects.

If authentication is needed, inject tokens from the deployment's secret manager into the environment. Each pool is a comma-separated list of bearer tokens without whitespace. Each request uses the next token in its endpoint’s pool (round-robin); no in-request retries or credential failover. Unset/empty means no Authorization header. Rotation within a pool is concurrency-safe. Recreate adapters after changing the environment; restart the process for deployment-level secret changes. No secret storage on disk and no request, response, endpoint, or credential logging by the adapters.

## JSON protocol

Send `POST` to the configured URL, with `Content-Type: application/json`, `Accept: application/json` and, if configured, `Authorization: Bearer <token>`.

**Safety:** `{"input":"question"}` → `{"verdict":"allow"}` or `{"verdict":"deny"}`. Only the exact lowercase `allow` permits processing. On failure the classifier returns `SafetyUnknown` and an error, never permission.

**Reasoning:** `{"input":"follow-up","history":[{"input":"previous question","output":"previous answer","axis":3}]}` → `{"output":"answer"}`. History retains caller-supplied order, uses integer axes (0–255), and is `[]` on the first turn. The current input is separate. Empty or whitespace-only output is an error.

Responses must be HTTP 200 with media type `application/json`, at most 1 MiB, and one UTF-8 JSON object with exactly the indicated case-sensitive string field. Unknown or duplicate fields, trailing values, invalid verdicts, and failed requests are errors. Server error bodies are not surfaced.
