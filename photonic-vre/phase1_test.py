#!/usr/bin/env python3
# frozen_string_literal: true

# Phase 1 tests for Python VRE

import sys
sys.path.insert(0, '/home/ccoulter/.hermes/cache/scratch/photonic-vre')

from photonic_vre.phase1 import (
    Proposition, Variable, Function, Connective, Quantifier, Conditional, Literal,
    ConnectiveType, QuantifierType, Environment, Evaluator,
    negate, simplify, to_nnf, equal, to_nnf,
    Substitution, alpha_equiv, free_vars, substitute, rename,
    Parser, Evaluator, Variable, Proposition, Connective, ConnectiveType,
    Quantifier, QuantifierType, Conditional, Literal,
    negate, simplify, to_nnf, free_vars, substitute, rename, alpha_equiv,
    EvalError, to_bool
)


def test_parse_simple():
    parser = Parser("hello world", [])
    ast = parser.parse()
    assert str(ast) == "(hello ∧ world)"
    print("✓ test_parse_simple")


def test_parse_proposition():
    parser = Parser("works", [])
    ast = parser.parse()
    assert str(ast) == "works"
    assert isinstance(ast, Proposition)
    assert ast.name == "works"
    print("✓ test_parse_proposition")


def test_negation():
    # Double negation elimination
    not_not = Connective(ConnectiveType.NOT, None, 
        Connective(ConnectiveType.NOT, None, Proposition("P")))
    result = negate(not_not)
    assert isinstance(result, Proposition)
    assert result.name == "P"
    print("✓ test_negation")


def test_demorgan():
    # ¬(A ∧ B) = ¬A ∨ ¬B
    and_node = Connective(ConnectiveType.AND, Proposition("A"), Proposition("B"))
    not_and = Connective(ConnectiveType.NOT, None, and_node)
    result = negate(not_and)
    
    assert isinstance(result, Connective)
    assert result.op == ConnectiveType.OR
    left_not = result.left
    right_not = result.right
    assert isinstance(left_not, Connective) and left_not.op == ConnectiveType.NOT
    assert isinstance(right_not, Connective) and right_not.op == ConnectiveType.NOT
    print("✓ test_demorgan")


def test_quantifier_negation():
    # ¬(∀x.P(x)) = ∃x.¬P(x)
    forall = Quantifier(QuantifierType.FORALL, "x", Proposition("P"))
    not_forall = Connective(ConnectiveType.NOT, None, forall)
    result = negate(not_forall)
    
    assert isinstance(result, Quantifier)
    assert result.quant_type == QuantifierType.EXISTS
    not_body = result.body
    assert isinstance(not_body, Connective)
    assert not_body.op == ConnectiveType.NOT
    print("✓ test_quantifier_negation")


def test_simplify():
    # P ∧ true = P
    and_true = Connective(ConnectiveType.AND, Proposition("P"), Literal(True))
    result = simplify(and_true)
    assert isinstance(result, Proposition)
    assert result.name == "P"
    
    # P ∧ false = false
    and_false = Connective(ConnectiveType.AND, Proposition("P"), Literal(False))
    result = simplify(and_false)
    assert isinstance(result, Literal)
    assert result.value is False
    print("✓ test_simplify")


def test_substitution():
    subst = Substitution({"x": Proposition("P")})
    
    # Substitute x in variable
    v = Variable("x")
    result = subst.apply(v)
    assert isinstance(result, Proposition)
    assert result.name == "P"
    
    # Substitute in connective
    and_node = Connective(ConnectiveType.AND, Variable("x"), Proposition("Q"))
    result = subst.apply(and_node)
    assert isinstance(result, Connective)
    assert isinstance(result.left, Proposition)
    assert result.left.name == "P"
    print("✓ test_substitution")


def test_alpha_equiv():
    # ∀x.P(x) ≡ ∀y.P(y)
    forall_x = Quantifier(QuantifierType.FORALL, "x", 
        Proposition("P", [Variable("x")]))
    forall_y = Quantifier(QuantifierType.FORALL, "y", 
        Proposition("P", [Variable("y")]))
    assert alpha_equiv(forall_x, forall_y)
    
    # ∀x.P(x) ≢ ∀y.P(z)
    forall_z = Quantifier(QuantifierType.FORALL, "y", 
        Proposition("P", [Variable("z")]))
    assert not alpha_equiv(forall_x, forall_z)
    print("✓ test_alpha_equiv")


def test_free_vars():
    # Free vars in P(x) = {x}
    prop = Proposition("P", [Variable("x")])
    vars = free_vars(prop)
    assert vars == ["x"]
    
    # Free vars in ∀x.P(x) = {}
    quant = Quantifier(QuantifierType.FORALL, "x", 
        Proposition("P", [Variable("x")]))
    vars = free_vars(quant)
    assert vars == []
    
    # Free vars in ∀x.P(y) = {y}
    quant = Quantifier(QuantifierType.FORALL, "x", 
        Proposition("P", [Variable("y")]))
    vars = free_vars(quant)
    assert vars == ["y"]
    print("✓ test_free_vars")


def test_evaluator():
    eval = Evaluator()
    eval.env.set("x", True)
    eval.env.set("y", False)
    
    # Test variable
    v = Variable("x")
    result = eval.eval(v)
    assert to_bool(result) is True
    
    # Test connective
    and_node = Connective(ConnectiveType.AND, Variable("x"), Variable("y"))
    result = eval.eval(and_node)
    assert to_bool(result) is False
    print("✓ test_evaluator")


def test_parser():
    parser = Parser("works", [])
    ast = parser.parse()
    assert str(ast) == "works"
    assert isinstance(ast, Proposition)
    print("✓ test_parser")


def run_all_tests():
    test_parse_simple()
    test_parse_proposition()
    test_negation()
    test_demorgan()
    test_quantifier_negation()
    test_simplify()
    test_substitution()
    test_alpha_equiv()
    test_free_vars()
    test_evaluator()
    test_parser()
    print("\n✅ All Phase 1 Python tests passed!")


if __name__ == "__main__":
    run_all_tests()