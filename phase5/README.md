# Proof-carrying operations (proposal)

**Status: design proposal.** Phase 5 builds on the [gated turn runtime](../docs/runtime.md). It proposes a way to translate an ordinary-language request into a formal obligation, find or generate an operator, and explain why that operator is fit for this use. There is no Phase 5 CLI or validator yet.

## Build the equation

An operation has five roles: `{generator, operator, consumer, validator, communicator}`. These are roles, not five permanent services or a prescribed execution order. For input `x`, assumptions `A`, and operator `f`, the proposed obligation is `∀ x, A(x) → R(x, f(x))`. A consumer supplies the requirement behind `R`; a generator proposes its formal meaning. A valid proof of the wrong interpretation does not satisfy the consumer.

| Role | Responsibility |
| --- | --- |
| Generator | Translate the request into a proposed formula and explicit assumptions. Retrieve, compose, or generate candidate snippets and proofs without weakening the obligation. |
| Operator | Perform the transformation. The theorem must refer to this exact definition. A composite operator has its own obligation. |
| Consumer | Specify what result is needed and under what conditions it can be used. A downstream operation can itself be the consumer. |
| Validator | Have Lean check the theorem against the required obligation and the exact operator. Check the assumptions for this invocation; report `unresolved` when evidence is missing. |
| Communicator | Deliver requirements, proposed interpretations, results, corrections, and open obligations between roles. Preserve the distinction between an inference and a checked claim. |

## Retrieve by meaning; reuse by proof

A vector index is a proposed discovery aid for prior interpretations, corrections, and implementation code. Similarity ranks candidates; it does not authorize execution or establish correctness. The implementation cache binds the exact snippet, formal obligation, theorem and proof, dependency versions, and Lean toolchain. Reuse requires a checked theorem that implies the *current* obligation under the current assumptions. A changed definition or dependency calls for revalidation. Reject placeholder proofs and unapproved axiom dependencies. Start with Lean-defined operators; a separately translated runtime snippet does not inherit the proof without a correspondence argument. Phase 3 safety authorization remains independent, including on a cache hit.

## Wrapper and optional observer

The operation works without an observer. A wrapper may inject a read-only observer for one invocation, with parent and child IDs for composed operations. Its explainer receives the source phrases, proposed formula, assumptions, artifact identity, validation result, and remaining obligations, subject to disclosure policy. It cannot supply approval, rewrite the requirement, or turn an unresolved outcome into a success. A correction goes through the communicator as a new requirement. Observer failure must not change the decision or expose otherwise withheld data.

## First demonstration: “return the first matching record”

For an ordered input list, a successful result must identify a matching position **and** establish that no earlier position matches. A no-match result must establish that no position matches. A retrieved snippet proved to return *some* match has not yet met that contract. Keep its proof, report the missing firstness obligation, and try to strengthen the theorem about the existing snippet before generating replacement code.

Acceptance for this milestone:

- A weaker “any match” artifact is not accepted for “first match”; the explainer identifies the missing guarantee.
- Lean checks the strengthened theorem for the exact operator, including the no-match case. A second compatible request reuses that artifact without regenerating it.
- Missing assumptions remain `unresolved`; a denied invocation cannot use a cached proof as permission to execute.
- The same invocation with no observer, a recording observer, or a failing observer has the same validation and authorization outcomes.
