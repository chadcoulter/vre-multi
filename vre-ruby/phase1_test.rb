#!/usr/bin/env ruby
# frozen_string_literal: true

# Phase 1 tests for Ruby VRE

require 'minitest/autorun'
require_relative 'lib/vre'
require_relative 'lib/vre/phase1'

module VRE
  include Phase1
end

class Phase1Test < Minitest::Test
  include VRE
  include VRE::Phase1

  def to_bool(value)
    VRE::Phase1.to_bool(value)
  end

  def test_parse_simple
    parser = Parser.new([], "hello world")
    ast = parser.parse
    assert_equal "(hello ∧ world)", ast.to_s
  end

  def test_parse_proposition
    parser = Parser.new([], "works")
    ast = parser.parse
    assert_equal "works", ast.to_s
    assert_instance_of Proposition, ast
    assert_equal "works", ast.name
  end

  def test_negation
    # Double negation elimination: ¬(¬P) = P
    not_not = Connective.new(
      op: ConnectiveType::NOT,
      left: nil,
      right: Connective.new(
        op: ConnectiveType::NOT,
        left: nil,
        right: Proposition.new(name: "P")
      )
    )
    
    result = VRE::Phase1.negate(not_not)
    assert_instance_of Proposition, result
    assert_equal "P", result.name
  end

  def test_demorgan
    # ¬(A ∧ B) = ¬A ∨ ¬B
    and_node = Connective.new(
      op: ConnectiveType::AND,
      left: Proposition.new(name: "A"),
      right: Proposition.new(name: "B")
    )
    not_and = Connective.new(op: ConnectiveType::NOT, left: nil, right: and_node)
    
    result = VRE::Phase1.negate(not_and)
    
    assert_instance_of Connective, result
    assert_equal ConnectiveType::OR, result.op
    left_not = result.left
    right_not = result.right
    assert_instance_of Connective, left_not
    assert_equal ConnectiveType::NOT, left_not.op
    assert_instance_of Connective, right_not
    assert_equal ConnectiveType::NOT, right_not.op
  end

  def test_quantifier_negation
    # ¬(∀x.P(x)) = ∃x.¬P(x)
    forall = Quantifier.new(
      quant_type: QuantifierType::FORALL,
      var: "x",
      body: Proposition.new(name: "P")
    )
    not_forall = Connective.new(op: ConnectiveType::NOT, left: nil, right: forall)
    
    result = VRE::Phase1.negate(forall)
    assert_instance_of Quantifier, result
    assert_equal QuantifierType::EXISTS, result.quant_type
    not_body = result.body
    assert_instance_of Connective, not_body
    assert_equal ConnectiveType::NOT, not_body.op
  end

  def test_simplify
    # P ∧ true = P
    and_true = Connective.new(
      op: ConnectiveType::AND,
      left: Proposition.new(name: "P"),
      right: Literal.new(value: true)
    )
    result = VRE::Phase1.simplify(and_true)
    assert_instance_of Proposition, result
    assert_equal "P", result.name
    
    # P ∧ false = false
    and_false = Connective.new(
      op: ConnectiveType::AND,
      left: Proposition.new(name: "P"),
      right: Literal.new(value: false)
    )
    result = VRE::Phase1.simplify(and_false)
    assert_instance_of Literal, result
    assert_equal false, result.value
  end

  def test_substitution
    subst = Substitution["x" => Proposition.new(name: "P")]
    
    # Substitute x in variable
    v = Variable.new(name: "x")
    result = subst.apply(v)
    assert_instance_of Proposition, result
    assert_equal "P", result.name
    
    # Substitute x in connective
    and_node = Connective.new(
      op: ConnectiveType::AND,
      left: Variable.new(name: "x"),
      right: Proposition.new(name: "Q")
    )
    result = subst.apply(and_node)
    assert_instance_of Connective, result
    assert_instance_of Proposition, result.left
    assert_equal "P", result.left.name
  end

  def test_alpha_equiv
    # ∀x.P(x) ≡ ∀y.P(y)
    forall_x = Quantifier.new(
      quant_type: QuantifierType::FORALL,
      var: "x",
      body: Proposition.new(name: "P", args: [Variable.new(name: "x")])
    )
    forall_y = Quantifier.new(
      quant_type: QuantifierType::FORALL,
      var: "y",
      body: Proposition.new(name: "P", args: [Variable.new(name: "y")])
    )
    assert VRE::Phase1.alpha_equiv(forall_x, forall_y)
    
    # ∀x.P(x) ≢ ∀y.P(z)
    forall_z = Quantifier.new(
      quant_type: QuantifierType::FORALL,
      var: "y",
      body: Proposition.new(name: "P", args: [Variable.new(name: "z")])
    )
    refute VRE::Phase1.alpha_equiv(forall_x, forall_z)
  end

  def test_free_vars
    # Free vars in P(x) = {x}
    prop = Proposition.new(name: "P", args: [Variable.new(name: "x")])
    vars = VRE::Phase1.free_vars(prop)
    assert_equal ["x"], vars
    
    # Free vars in ∀x.P(x) = {}
    quant = Quantifier.new(
      quant_type: QuantifierType::FORALL,
      var: "x",
      body: Proposition.new(name: "P", args: [Variable.new(name: "x")])
    )
    vars = VRE::Phase1.free_vars(quant)
    assert_empty vars
    
    # Free vars in ∀x.P(y) = {y}
    quant = Quantifier.new(
      quant_type: QuantifierType::FORALL,
      var: "x",
      body: Proposition.new(name: "P", args: [Variable.new(name: "y")])
    )
    vars = VRE::Phase1.free_vars(quant)
    assert_equal ["y"], vars
  end

  def test_evaluator
    eval = Evaluator.new
    eval.env.set("x", true)
    eval.env.set("y", false)
    
    # Test variable
    v = Variable.new(name: "x")
    result = eval.eval(v)
    assert to_bool(result)
    
    # Test connective
    and_node = Connective.new(
      op: ConnectiveType::AND,
      left: Variable.new(name: "x"),
      right: Variable.new(name: "y")
    )
    result = eval.eval(and_node)
    assert_equal false, to_bool(result)
  end

  def test_parser
    parser = Parser.new([], "works")
    ast = parser.parse
    assert_equal "works", ast.to_s
    assert_instance_of Proposition, ast
    assert_equal "works", ast.name
  end
end