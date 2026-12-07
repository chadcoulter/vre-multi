# frozen_string_literal: true
require 'json'
require 'minitest/autorun'
require_relative 'lib/vre'

class Phase3Test < Minitest::Test
  P = VRE::Phase1

  def test_coverage_uses_runes_and_never_returns_a_partial_ast
    [["a β", "a β", 3, 3, true], ['', '', 0, 0, true], ['abc', 'ab', 2, 3, false],
     ['ab', 'abc', 2, 3, false], ['axc', 'abc', 1, 3, false]].each do |tokens, text, used, total, ok|
      ast, c, err = VRE.parse_with_coverage(VRE.tokenize_fallback(tokens), text)
      assert_equal [used, total, total.zero? ? 0 : used.fdiv(total), ok, ok],
                   [c.consumed, c.total, c.ratio, !ast.nil?, err.nil?]
    end
    assert_equal 0, VRE.tokenize_fallback('K').first
    assert_equal "a\rb", VRE.parse_with_coverage([1, 0, 2], "a\rb").first.name
  end

  def test_invalid_utf8_counts_each_invalid_byte_but_classifier_receives_original
    text = "a\xe2\x82".b.force_encoding('UTF-8')
    seen = nil
    g = VRE.proactive_tokenize_gated(VRE::GateContext.new, text, ->(_, s) { seen = s; VRE::SAFETY_ALLOW })
    assert_equal text, seen
    assert_equal text, g.record.concept
    assert_equal ['llm', false, [3, 3]], [g.route, g.confidence.supported_input, g.confidence.coverage.to_a]
  end

  def test_static_sorts_and_short_circuit
    p = P::Proposition.new(name: 'p')
    x = P::Variable.new(name: 'x')
    n = P::Literal.new(value: 1)
    cond = ->(a,b) { P::Conditional.new(condition: p, then_branch: a, else_branch: b) }
    fn = P::Function.new(name: 'f', args: [x])
    pred = P::Proposition.new(name: 'P', args: [cond.call(n, P::Literal.new(value: 0.5)), fn])
    [p, P::Literal.new(value: false), P::Connective.new(op: :not, right: p),
     P::Quantifier.new(quant_type: :exists, var: 'x', body: pred), cond.call(p,p)].each do |node|
      assert VRE::Phase3.inspect_formula(node).coherent
    end
    [nil, x, fn, cond.call(n,p), P::Literal.new(value: nil), P::Connective.new(op: :not, left: p, right: p),
     P::Quantifier.new(quant_type: :forall, var: "\u00a0", body: p)].each do |node|
      refute VRE::Phase3.inspect_formula(node).coherent
    end
    m = VRE::Phase3.inspect_formula(P::Connective.new(op: :and, left: n, right: pred))
    assert_equal [false, true, 2, 0], m.to_a
  end

  def test_budgets_at_limit_and_one_beyond
    args = ('a'..'q').map { |n| P::Variable.new(name: n) }
    [16, 17].each do |size|
      node = P::Quantifier.new(quant_type: :forall, var: 'a', body: P::Proposition.new(name: 'p', args: args.take(size)))
      assert_equal [size == 16, size == 16, 3, size], VRE::Phase3.inspect_formula(node).to_a
    end
    [8191, 8192].each do |size|
      node = P::Proposition.new(name: 'p', args: Array.new(size, args.first))
      assert_equal [size == 8191, size == 8191, 2, 1], VRE::Phase3.inspect_formula(node).to_a
    end
    cycle = P::Connective.new(op: :not)
    cycle.right = cycle
    assert_equal [false, false, 65, 0], VRE::Phase3.inspect_formula(cycle).to_a
  end

  def test_deadline_cap_and_caller_cancellation
    now = VRE::GateContext.now
    caller = VRE::GateContext.new(deadline: now + 60)
    classifier = Object.new
    classifier.define_singleton_method(:classify) do |child, _text|
      raise 'wrong deadline' unless child.deadline.between?(now + 2, VRE::GateContext.now + 2)
      caller.cancel
      VRE::SAFETY_ALLOW
    end
    g = VRE.proactive_tokenize_gated(caller, 'aaaa', classifier)
    assert_equal ['block', 'classifier_cancelled', 0], [g.route, g.reason, g.safety]
    assert g.record
    g = VRE.proactive_tokenize_gated(nil, 'aaaa', nil)
    assert_equal ['cancelled', nil], [g.reason, g.record]
  end

  def test_gate_does_not_wait_for_late_allow
    caller = VRE::GateContext.new(deadline: VRE::GateContext.now + 0.15)
    release = Queue.new
    observed = Queue.new
    worker = nil
    classifier = lambda do |child, _|
      worker = Thread.current
      observed << child
      release.pop # Simulate an adapter that ignores cancellation.
      VRE::SAFETY_ALLOW
    end
    g = VRE.proactive_tokenize_gated(caller, 'aaaa', classifier)
    assert_equal ['block', 'classifier_cancelled', 0], [g.route, g.reason, g.safety]
    child = observed.pop(true)
    assert_equal caller.deadline, child.deadline
    assert child.cancelled?
    assert worker.alive?
  ensure
    release << true
    worker&.join
  end

  def test_only_explicit_integer_allow_authorizes
    [true, :allow, 'allow', nil, 1.0].each do |answer|
      g = VRE.proactive_tokenize_gated(VRE::GateContext.new, 'aaaa', ->(*) { answer })
      assert_equal ['block', 'safety_unknown', 0], [g.route, g.reason, g.safety]
    end
    %w[not and or implies iff forall exists if then else true false].each do |word|
      g = VRE.proactive_tokenize_gated(VRE::GateContext.new, "aaaa #{word.upcase}", ->(*) { VRE::SAFETY_ALLOW })
      assert_equal 'llm', g.route
      refute g.confidence.supported_input
    end
  end

  def test_go_fixture
    rows = JSON.parse(File.read(File.join(__dir__, '../vre-test-suite/phase3_vectors.json')))
    refute_empty rows
    rows.each_with_index do |row, i|
      text = row.fetch('Text') * row.fetch('Repeat')
      mode = row.fetch('Classifier')
      ctx = VRE::GateContext.new
      ctx.cancel if mode == 'cancelled'
      called = false
      classifier = unless mode == 'missing'
        lambda do |_ctx, original|
          called = true
          assert_equal text, original
          raise 'offline' if mode == 'error'
          { 'allow' => VRE::SAFETY_ALLOW, 'deny' => VRE::SAFETY_DENY }.fetch(mode, 99)
        end
      end
      out = VRE.proactive_tokenize_gated(ctx, text, classifier)
      assert_equal [row['Route'], row['Reason'], row['Safety'], row['HasRecord']],
                   [out.route, out.reason, out.safety, !out.record.nil?], "row #{i}"
      assert_equal text, out.record.concept if out.record
      assert_equal row['HasRecord'] && mode != 'missing', called
      c = out.confidence
      assert_equal row.fetch('Confidence'), {
        'Coverage' => { 'Consumed' => c.coverage.consumed, 'Total' => c.coverage.total },
        'TypeCoherent' => c.type_coherent, 'WithinBudget' => c.within_budget,
        'VariableNames' => c.variable_names, 'Depth' => c.depth, 'Stability' => c.stability,
        'Score' => c.score, 'SupportedInput' => c.supported_input
      }, "row #{i}"
    end
  end
end
