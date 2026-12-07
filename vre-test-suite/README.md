# VRE conformance tests

Choose a test according to the claim you want to verify. Language agreement does not on its own establish a logical or security property.

| Fixtures or runner | Contract exercised |
| --- | --- |
| `test_vectors.json` | Shared text representation, token reductions, dominant axis, prefix keys, proactive records and Q-Minsky parameters. Axis ties resolve to the lowest axis index. |
| `phase0_edge_vectors.json` | Empty input, non-ASCII characters, combining marks, whitespace, embedded NUL and the prefix boundary. Set `VRE_TEST_VECTORS` to the absolute fixture path when running an individual validator. |
| `phase3_vectors.json` | Gate decisions, reasons and confidence measurements generated from the Go reference. Each port has its own consumer tests. |
| `check_phase4.py` | CLI outputs and outbound JSON, including fallback history, compared with Go using loopback providers. |
| `check_cli_edges.py` | Raw input boundaries, malformed UTF-8, EOF, and recovery on the next turn with providers disabled. |

Run the CLI checks from the repository root. See the [per-language validator commands and binding regressions](../skills/vre-multi-operations/references/semantic-edge-checks.md). Keep the locked baseline separate from edge fixtures. When adding a port, check individual fields and failure reasons rather than treating a successful process exit as evidence of parity.
