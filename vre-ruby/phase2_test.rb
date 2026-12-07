#!/usr/bin/env ruby
# frozen_string_literal: true

# Phase 2 tests for Ruby VRE - Semantic Equivalence

require 'minitest/autorun'
require_relative 'lib/vre'
require_relative 'lib/vre/phase1'
require_relative 'lib/vre/normalize_ast'

class Phase2Test < Minitest::Test
  include VRE
  include VRE::Phase1

  def p(n) = Proposition.new(name: n)
  def v(n) = Variable.new(name: n)
  def q(n,b) = Quantifier.new(quant_type: :forall, var: n, body: b)
  def pair(a,b) = Function.new(name: "pair", args: [a,b])
  def neg(a) = Connective.new(op: :not, right: a)
  def both(a,b) = Connective.new(op: :and, left: a, right: b)
  def either(a,b) = Connective.new(op: :or, left: a, right: b)

  def test_phase2_identity
    [
      ["capture", q("x",v("v0")), q("x",v("x")), false],
      ["scope", pair(q("x",v("x")),v("x")), pair(q("x",v("x")),v("v0")), false],
      ["same display", p("A"), v("A"), false],
      ["nested collision", both(p("A"),v("A")), p("A"), false],
      ["atomic negation", neg(p("A")), p("A"), false],
      ["triple negation", neg(neg(neg(p("A")))), neg(p("A")), true],
      ['mixed nested sort', both(either(p('A'),p('B')),p('Z')), both(p('Z'),either(p('B'),p('A'))), true],
      ['flat duplicates', both(p('A'),both(p('A'),p('B'))), both(p('B'),p('A')), true],
      ['quantified duplicates', both(q('x',v('x')),q('y',v('y'))), q('z',v('z')), true],
      ['bound arg', q('v0',pair(v('v0'),v('w'))), q('z',pair(v('z'),v('w'))), true],
      ['shadowing', q('x',q('x',v('x'))), q('a',q('b',v('a'))), false],
      ['boolean literal', neg(Literal.new(value: true)), Literal.new(value: false), true],
      ['boolean identity', both(p('A'),Literal.new(value: true)), p('A'), true],
      ['typed literal', Literal.new(value: '1'), Literal.new(value: 1), false],
      ["case sensitive", p("A"), p("a"), false],
      ["alpha positive", q("x",v("x")), q("y",v("y")), true],
      ["deep De Morgan", neg(both(p("A"),both(p("B"),p("C")))), either(neg(p("A")),either(neg(p("B")),neg(p("C")))), true],
      ["idempotent", both(p("A"),p("A")), p("A"), true],
    ].each do |name,a,b,want|
      ca, cb = canonicalize(a), canonicalize(b)
      assert_equal ca, canonicalize(ca), name
      assert_equal want, ca == cb, name
      assert_equal want, equivalent(a,b), name
      assert_equal want, semantic_cache_key(a,"key") == semantic_cache_key(b,"key"), name
    end
  end

  def test_canonicalize
    # Test commutative: A ∧ B ≡ B ∧ A
    and_ab = Connective.new(op: ConnectiveType::AND, left: Proposition.new(name: "A"), right: Proposition.new(name: "B"))
    and_ba = Connective.new(op: ConnectiveType::AND, left: Proposition.new(name: "B"), right: Proposition.new(name: "A"))

    canon_ab = VRE::Phase1.canonicalize(and_ab)
    canon_ba = VRE::Phase1.canonicalize(and_ba)

    assert_equal canon_ab.to_s, canon_ba.to_s

    # Test commutative OR
    or_ab = Connective.new(op: ConnectiveType::OR, left: Proposition.new(name: "A"), right: Proposition.new(name: "B"))
    or_ba = Connective.new(op: ConnectiveType::OR, left: Proposition.new(name: "B"), right: Proposition.new(name: "A"))

    canon_or_ab = VRE::Phase1.canonicalize(or_ab)
    canon_or_ba = VRE::Phase1.canonicalize(or_ba)

    assert_equal canon_or_ab.to_s, canon_or_ba.to_s
  end

  def test_flatten_associative
    # (A ∧ B) ∧ C → A ∧ B ∧ C
    and_abc = Connective.new(
      op: ConnectiveType::AND,
      left: Connective.new(op: ConnectiveType::AND, left: Proposition.new(name: "A"), right: Proposition.new(name: "B")),
      right: Proposition.new(name: "C")
    )

    flattened = VRE::Phase1.flatten_associative(and_abc)
    props = VRE::Phase1.collect_operands(flattened, ConnectiveType::AND)
    assert_equal 3, props.length

    # (A ∨ B) ∨ C → A ∨ B ∨ C
    or_abc = Connective.new(
      op: ConnectiveType::OR,
      left: Connective.new(op: ConnectiveType::OR, left: Proposition.new(name: "A"), right: Proposition.new(name: "B")),
      right: Proposition.new(name: "C")
    )

    flattened = VRE::Phase1.flatten_associative(or_abc)
    props = VRE::Phase1.collect_operands(flattened, ConnectiveType::OR)
    assert_equal 3, props.length
  end

  def test_sort_commutative
    # B ∧ A should become A ∧ B after canonicalization
    and_ba = Connective.new(op: ConnectiveType::AND, left: Proposition.new(name: "B"), right: Proposition.new(name: "A"))
    canon = VRE::Phase1.canonicalize(and_ba)

    assert_equal "(A ∧ B)", canon.to_s
  end

  def test_alpha_normalize
    # ∀x.P(x) should become ∀v0.P(v0)
    forall_x = Quantifier.new(
      quant_type: QuantifierType::FORALL,
      var: "x",
      body: Proposition.new(name: "P", args: [Variable.new(name: "x")])
    )

    normalized = VRE::Phase1.alpha_normalize(forall_x)
    if normalized.is_a?(Quantifier)
      assert_equal "v0", normalized.var
      if normalized.body.is_a?(Proposition)
        if normalized.body.args.length == 1
          if normalized.body.args[0].is_a?(Variable)
            assert_equal "v0", normalized.body.args[0].name
          end
        end
      end
    end

    # ∀y.P(y) should also become ∀v0.P(v0)
    forall_y = Quantifier.new(
      quant_type: QuantifierType::FORALL,
      var: "y",
      body: Proposition.new(name: "P", args: [Variable.new(name: "y")])
    )

    normalized_y = VRE::Phase1.alpha_normalize(forall_y)
    assert VRE::Phase1.equivalent(normalized, normalized_y)
  end

  def test_equivalent
    # Commutative equivalence
    and_ab = Connective.new(op: ConnectiveType::AND, left: Proposition.new(name: "A"), right: Proposition.new(name: "B"))
    and_ba = Connective.new(op: ConnectiveType::AND, left: Proposition.new(name: "B"), right: Proposition.new(name: "A"))

    assert VRE::Phase1.equivalent(and_ab, and_ba)

    # De Morgan equivalence
    not_and = Connective.new(
      op: ConnectiveType::NOT,
      left: nil,
      right: Connective.new(op: ConnectiveType::AND, left: Proposition.new(name: "A"), right: Proposition.new(name: "B"))
    )
    or_not = Connective.new(
      op: ConnectiveType::OR,
      left: Connective.new(op: ConnectiveType::NOT, left: nil, right: Proposition.new(name: "A")),
      right: Connective.new(op: ConnectiveType::NOT, left: nil, right: Proposition.new(name: "B"))
    )

    assert VRE::Phase1.equivalent(not_and, or_not)

    # Associative equivalence
    and_abc = Connective.new(
      op: ConnectiveType::AND,
      left: Proposition.new(name: "A"),
      right: Connective.new(op: ConnectiveType::AND, left: Proposition.new(name: "B"), right: Proposition.new(name: "C"))
    )
    and_bca = Connective.new(
      op: ConnectiveType::AND,
      left: Connective.new(op: ConnectiveType::AND, left: Proposition.new(name: "A"), right: Proposition.new(name: "B")),
      right: Proposition.new(name: "C")
    )

    assert VRE::Phase1.equivalent(and_abc, and_bca)

    # Alpha equivalence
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

    assert VRE::Phase1.equivalent(forall_x, forall_y)
  end

  def test_semantic_cache_key
    secret = "test-secret".b

    # Commutative should have same cache key
    and_ab = Connective.new(op: ConnectiveType::AND, left: Proposition.new(name: "A"), right: Proposition.new(name: "B"))
    and_ba = Connective.new(op: ConnectiveType::AND, left: Proposition.new(name: "B"), right: Proposition.new(name: "A"))

    key_ab = VRE::Phase1.semantic_cache_key(and_ab, secret)
    key_ba = VRE::Phase1.semantic_cache_key(and_ba, secret)

    assert_equal key_ab, key_ba

    # Alpha equivalent should have same cache key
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

    key_x = VRE::Phase1.semantic_cache_key(forall_x, secret)
    key_y = VRE::Phase1.semantic_cache_key(forall_y, secret)

    assert_equal key_x, key_y
  end

  def test_convenience_equivs
    and_ab = Connective.new(op: ConnectiveType::AND, left: Proposition.new(name: "A"), right: Proposition.new(name: "B"))
    and_ba = Connective.new(op: ConnectiveType::AND, left: Proposition.new(name: "B"), right: Proposition.new(name: "A"))

    assert VRE::Phase1.commutative_equiv(and_ab, and_ba)

    assert VRE::Phase1.demorgan_equiv(
      Connective.new(op: ConnectiveType::NOT, left: nil, right: Connective.new(op: ConnectiveType::AND, left: Proposition.new(name: "A"), right: Proposition.new(name: "B"))),
      Connective.new(
        op: ConnectiveType::OR,
        left: Connective.new(op: ConnectiveType::NOT, left: nil, right: Proposition.new(name: "A")),
        right: Connective.new(op: ConnectiveType::NOT, left: nil, right: Proposition.new(name: "B"))
      )
    )

    assert VRE::Phase1.associative_equiv(
      Connective.new(op: ConnectiveType::AND, left: Proposition.new(name: "A"), right: Connective.new(op: ConnectiveType::AND, left: Proposition.new(name: "B"), right: Proposition.new(name: "C"))),
      Connective.new(op: ConnectiveType::AND, left: Connective.new(op: ConnectiveType::AND, left: Proposition.new(name: "A"), right: Proposition.new(name: "B")), right: Proposition.new(name: "C"))
    )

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

    assert VRE::Phase1.alpha_equiv_equiv(forall_x, forall_y)
  end
end