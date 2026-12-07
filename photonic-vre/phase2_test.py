#!/usr/bin/env python3
# frozen_string_literal: true

# Phase 2 tests for Python VRE - Semantic Equivalence

import sys
sys.path.insert(0, '/mnt/c/Users/ccoulter/Documents/GitHub/vre-multi/photonic-vre')

from photonic_vre.phase1 import (
    Proposition, Variable, Function, Connective, Quantifier, Conditional, Literal,
    ConnectiveType, QuantifierType, Environment, Evaluator,
    negate, simplify, to_nnf, equal, to_bool,
    Substitution, alpha_equiv, free_vars, substitute, rename,
    Parser, Evaluator, Variable, Proposition, Connective, ConnectiveType,
    Quantifier, QuantifierType, Conditional, Literal,
    negate, simplify, to_nnf, free_vars, substitute, rename, alpha_equiv,
    EvalError, to_bool
)

from photonic_vre.normalize_ast import (
    canonicalize, push_negations_inward, flatten_associative,
    sort_commutative, alpha_normalize, equivalent,
    semantic_cache_key, commutative_equiv, demorgan_equiv,
    associative_equiv, alpha_equiv_equiv
)


def test_canonicalize():
    # Test commutative: A ∧ B ≡ B ∧ A
    and_ab = Connective(ConnectiveType.AND, Proposition("A"), Proposition("B"))
    and_ba = Connective(ConnectiveType.AND, Proposition("B"), Proposition("A"))

    canon_ab = canonicalize(and_ab)
    canon_ba = canonicalize(and_ba)

    assert str(canon_ab) == str(canon_ba), f"Commutative failed: {canon_ab} != {canon_ba}"

    # Test commutative OR
    or_ab = Connective(ConnectiveType.OR, Proposition("A"), Proposition("B"))
    or_ba = Connective(ConnectiveType.OR, Proposition("B"), Proposition("A"))

    canon_or_ab = canonicalize(or_ab)
    canon_or_ba = canonicalize(or_ba)

    assert str(canon_or_ab) == str(canon_or_ba), f"Commutative OR failed: {canon_or_ab} != {canon_or_ba}"
    print("✓ test_canonicalize")


def test_flatten_associative():
    # (A ∧ B) ∧ C → A ∧ B ∧ C
    and_abc = Connective(
        ConnectiveType.AND,
        Connective(ConnectiveType.AND, Proposition("A"), Proposition("B")),
        Proposition("C")
    )

    flattened = flatten_associative(and_abc)
    # Should have all three at same level
    from photonic_vre.normalize_ast import collect_operands
    props = collect_operands(flattened, ConnectiveType.AND)
    assert len(props) == 3, f"Expected 3 operands, got {len(props)}: {flattened}"

    # (A ∨ B) ∨ C → A ∨ B ∨ C
    or_abc = Connective(
        ConnectiveType.OR,
        Connective(ConnectiveType.OR, Proposition("A"), Proposition("B")),
        Proposition("C")
    )

    flattened = flatten_associative(or_abc)
    props = collect_operands(flattened, ConnectiveType.OR)
    assert len(props) == 3, f"Expected 3 operands, got {len(props)}: {flattened}"
    print("✓ test_flatten_associative")


def test_sort_commutative():
    # B ∧ A should become A ∧ B after canonicalization
    and_ba = Connective(ConnectiveType.AND, Proposition("B"), Proposition("A"))
    canon = canonicalize(and_ba)

    # Should be sorted alphabetically: A ∧ B
    assert str(canon) == "(A ∧ B)", f"Expected (A ∧ B), got {canon}"
    print("✓ test_sort_commutative")


def test_alpha_normalize():
    # ∀x.P(x) should become ∀v0.P(v0)
    forall_x = Quantifier(
        QuantifierType.FORALL, "x",
        Proposition("P", [Variable("x")])
    )

    normalized = alpha_normalize(forall_x)
    if isinstance(normalized, Quantifier):
        assert normalized.var == "v0", f"Expected v0, got {normalized.var}"
        if isinstance(normalized.body, Proposition):
            if len(normalized.body.args) == 1:
                if isinstance(normalized.body.args[0], Variable):
                    assert normalized.body.args[0].name == "v0", f"Expected v0 in body, got {normalized.body.args[0].name}"

    # ∀y.P(y) should also become ∀v0.P(v0)
    forall_y = Quantifier(
        QuantifierType.FORALL, "y",
        Proposition("P", [Variable("y")])
    )

    normalized_y = alpha_normalize(forall_y)
    assert equivalent(normalized, normalized_y), "Alpha normalization failed for different bound vars"
    print("✓ test_alpha_normalize")


def test_equivalent():
    # Commutative equivalence
    and_ab = Connective(ConnectiveType.AND, Proposition("A"), Proposition("B"))
    and_ba = Connective(ConnectiveType.AND, Proposition("B"), Proposition("A"))

    assert equivalent(and_ab, and_ba), "Expected commutative equivalence"

    # De Morgan equivalence
    not_and = Connective(ConnectiveType.NOT, None, Connective(ConnectiveType.AND, Proposition("A"), Proposition("B")))
    or_not = Connective(ConnectiveType.OR,
        Connective(ConnectiveType.NOT, None, Proposition("A")),
        Connective(ConnectiveType.NOT, None, Proposition("B"))
    )

    assert equivalent(not_and, or_not), "Expected De Morgan equivalence"

    # Associative equivalence
    and_abc = Connective(
        ConnectiveType.AND,
        Proposition("A"),
        Connective(ConnectiveType.AND, Proposition("B"), Proposition("C"))
    )
    and_bca = Connective(
        ConnectiveType.AND,
        Connective(ConnectiveType.AND, Proposition("A"), Proposition("B")),
        Proposition("C")
    )

    assert equivalent(and_abc, and_bca), "Expected associative equivalence"

    # Alpha equivalence
    forall_x = Quantifier(QuantifierType.FORALL, "x", Proposition("P", [Variable("x")]))
    forall_y = Quantifier(QuantifierType.FORALL, "y", Proposition("P", [Variable("y")]))

    assert equivalent(forall_x, forall_y), "Expected alpha equivalence"
    print("✓ test_equivalent")


def test_semantic_cache_key():
    secret = b"test-secret"

    # Commutative should have same cache key
    and_ab = Connective(ConnectiveType.AND, Proposition("A"), Proposition("B"))
    and_ba = Connective(ConnectiveType.AND, Proposition("B"), Proposition("A"))

    key_ab = semantic_cache_key(and_ab, secret)
    key_ba = semantic_cache_key(and_ba, secret)

    assert key_ab == key_ba, f"Expected same cache key for commutative: {key_ab} != {key_ba}"

    # Alpha equivalent should have same cache key
    forall_x = Quantifier(QuantifierType.FORALL, "x", Proposition("P", [Variable("x")]))
    forall_y = Quantifier(QuantifierType.FORALL, "y", Proposition("P", [Variable("y")]))

    key_x = semantic_cache_key(forall_x, secret)
    key_y = semantic_cache_key(forall_y, secret)

    assert key_x == key_y, f"Expected same cache key for alpha-equivalent: {key_x} != {key_y}"
    print("✓ test_semantic_cache_key")


def test_convenience_equivs():
    and_ab = Connective(ConnectiveType.AND, Proposition("A"), Proposition("B"))
    and_ba = Connective(ConnectiveType.AND, Proposition("B"), Proposition("A"))

    assert commutative_equiv(and_ab, and_ba), "CommutativeEquiv failed"

    assert demorgan_equiv(
        Connective(ConnectiveType.NOT, None, Connective(ConnectiveType.AND, Proposition("A"), Proposition("B"))),
        Connective(ConnectiveType.OR,
            Connective(ConnectiveType.NOT, None, Proposition("A")),
            Connective(ConnectiveType.NOT, None, Proposition("B"))
        )
    ), "DeMorganEquiv failed"

    assert associative_equiv(
        Connective(ConnectiveType.AND, Proposition("A"), Connective(ConnectiveType.AND, Proposition("B"), Proposition("C"))),
        Connective(ConnectiveType.AND, Connective(ConnectiveType.AND, Proposition("A"), Proposition("B")), Proposition("C"))
    ), "AssociativeEquiv failed"

    forall_x = Quantifier(QuantifierType.FORALL, "x", Proposition("P", [Variable("x")]))
    forall_y = Quantifier(QuantifierType.FORALL, "y", Proposition("P", [Variable("y")]))

    assert alpha_equiv_equiv(forall_x, forall_y), "AlphaEquiv failed"
    print("✓ test_convenience_equivs")


def run_all_tests():
    test_canonicalize()
    test_flatten_associative()
    test_sort_commutative()
    test_alpha_normalize()
    test_equivalent()
    test_semantic_cache_key()
    test_convenience_equivs()
    print("\n✅ All Phase 2 Python tests passed!")


if __name__ == "__main__":
    run_all_tests()