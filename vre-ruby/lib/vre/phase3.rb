# frozen_string_literal: true
require_relative 'phase1'

module VRE
  SAFETY_UNKNOWN = 0
  SAFETY_ALLOW = 1
  SAFETY_DENY = 2
  GateResult = Struct.new(:record, :confidence, :safety, :route, :reason, keyword_init: true)
  ParseCoverage = Struct.new(:consumed, :total) do
    def ratio
      total.zero? ? 0.0 : consumed.fdiv(total)
    end
  end
  Confidence = Struct.new(:coverage, :type_coherent, :within_budget, :depth, :variable_names,
                          :stability, :score, :supported_input)

  # deadline is an absolute Process::CLOCK_MONOTONIC time in seconds.
  class GateContext
    attr_reader :deadline

    def self.now
      Process.clock_gettime(Process::CLOCK_MONOTONIC)
    end

    def initialize(deadline: nil, parent: nil)
      @deadline = [deadline, parent&.deadline].compact.min
      @parent = parent
      @mutex = Mutex.new
      @cancelled = false
    end

    def cancel
      @mutex.synchronize { @cancelled = true }
    end

    def cancelled?
      @mutex.synchronize { @cancelled } || (@deadline && GateContext.now >= @deadline) || !!@parent&.cancelled?
    end
  end

  module Phase3
    extend self
    include Phase1
    RESERVED = %w[not and or implies iff forall exists if then else true false].freeze
    Inspection = Struct.new(:coherent, :budget, :depth, :variables)

    # Go ranges over UTF-8 bytes, consuming one byte for each invalid rune.
    def rune_text(text)
      utf8 = text.encoding == Encoding::UTF_8 ? text : text.dup.force_encoding(Encoding::UTF_8)
      utf8.valid_encoding? ? utf8 : utf8.scrub { |bad| "\uFFFD" * bad.bytesize }
    end

    # Returns [AST or nil, coverage, error message or nil]. Only the three
    # Go scanWords separators split atoms; folding for stability is Unicode.
    def parse_with_coverage(tokens, text)
      text = rune_text(text)
      tokens ||= []
      c = ParseCoverage.new(0, [text.length, tokens.length].max)
      text.each_char do |ch|
        return [nil, c, 'token stream does not match source'] unless tokens[c.consumed] == VRE.gematria_value(ch)
        c.consumed += 1
      end
      return [nil, c, 'trailing tokens'] unless c.consumed == tokens.length
      ast = nil
      text.scan(/[^ \t\n]+/) do |name|
        prop = Proposition.new(name: name)
        ast = ast ? Connective.new(op: :and, left: ast, right: prop) : prop
      end
      [ast || Literal.new(value: ''), c, nil]
    end

    class Inspector
      include Phase1
      def initialize
        @result = Inspection.new(false, true, 0, 0)
        @names = {}
        @visits = 0
      end

      def inspect_formula(root)
        @result.coherent = visit(root, 1) == :formula
        @result
      end

      private

      def named?(name)
        name.is_a?(String) && name.match?(/[^[:space:]]/)
      end

      def variable?(name)
        return false unless named?(name)
        @names[name] = true
        @result.variables = @names.size
        @result.budget = @names.size <= 16
      end

      def visit(n, depth)
        @visits += 1
        @result.depth = [@result.depth, depth].max
        if depth > 64 || @visits > 8192
          @result.budget = false
          return nil
        end
        case n
        when Literal
          case n.value
          when TrueClass, FalseClass then :formula
          when Integer, Float then :number
          when String then :text
          end
        when Variable then :term if variable?(n.name)
        when Proposition, Function
          return unless named?(n.name) && (n.args.nil? || (n.args.is_a?(Array) && n.args.all? { |a| visit(a, depth + 1) }))
          n.is_a?(Proposition) ? :formula : :term
        when Connective
          case n.op
          when :not
            :formula if n.left.nil? && visit(n.right, depth + 1) == :formula
          when :and, :or, :implies, :iff
            :formula if visit(n.left, depth + 1) == :formula && visit(n.right, depth + 1) == :formula
          end
        when Quantifier
          :formula if %i[forall exists].include?(n.quant_type) && variable?(n.var) && visit(n.body, depth + 1) == :formula
        when Conditional
          return unless visit(n.condition, depth + 1) == :formula
          branch = visit(n.then_branch, depth + 1)
          branch if branch && visit(n.else_branch, depth + 1) == branch
        end
      end
    end

    def inspect_formula(ast)
      Inspector.new.inspect_formula(ast)
    end

    def route_result(out, worker, child)
      return 'classifier_missing' unless worker
      until child.cancelled?
        remaining = [child.deadline - GateContext.now, 0].max
        break if worker.join([remaining, 0.01].min)
      end
      return 'classifier_cancelled' if child.cancelled?
      status, verdict = worker.value
      return 'classifier_error' unless status == :ok
      if SAFETY_DENY.eql?(verdict)
        out.safety = SAFETY_DENY
        return 'safety_denied'
      end
      return 'safety_unknown' unless SAFETY_ALLOW.eql?(verdict)
      out.safety = SAFETY_ALLOW
      if out.confidence.supported_input && out.confidence.score == 1.0
        out.route = 'vre'
        'all_checks_passed'
      else
        out.route = 'llm'
        'insufficient_confidence'
      end
    end

    def score_record(record)
      text = rune_text(record.concept)
      ast, cov, err = parse_with_coverage(record.tokenize_result.tokens, text)
      m = inspect_formula(ast)
      words = text.scan(/[^[:space:]]+/)
      supported = text.match?(/\A[a-zA-Z \t\n]+\z/) && !words.empty? && words.none? { |w| RESERVED.include?(w.downcase) }
      stable = if words.empty?
                 0.0
               else
                 [words.join(' '), text + ' '].count do |probe|
                   VRE.dominant_axis(VRE.tokenize_fallback(probe)).first == record.semantic_axis.dominant_axis
                 end * 0.5
               end
      coherent = err.nil? && m.coherent
      score = (cov.ratio + stable + (coherent ? 1 : 0) + (m.budget ? 1 : 0)) / 4.0
      Confidence.new(cov, coherent, m.budget, m.depth, m.variables, stable, score, supported)
    end
  end

  def self.parse_with_coverage(tokens, text)
    Phase3.parse_with_coverage(tokens, text)
  end

  # Classifier implements classify(child_context, original_text) or call(...).
  # Return an explicit integer SAFETY_ALLOW/DENY, or raise on failure. Adapters
  # must honor cancellation; an uncooperative adapter cannot authorize a route.
  def self.proactive_tokenize_gated(ctx, concept, classifier = nil)
    out = GateResult.new(route: 'block', safety: SAFETY_UNKNOWN,
                         confidence: Confidence.new(ParseCoverage.new(0, 0), false, false, 0, 0, 0.0, 0.0, false))
    concept = String.new(concept).freeze # Share an immutable snapshot with the classifier.
    if concept.bytesize > 8192 || !ctx || ctx.cancelled?
      out.reason = concept.bytesize > 8192 ? 'input_limit' : 'cancelled'
      return out
    end
    child = GateContext.new(deadline: GateContext.now + 2, parent: ctx)
    unless classifier.nil?
      worker = Thread.new do
        begin
          verdict = classifier.respond_to?(:classify) ? classifier.classify(child, concept) : classifier.call(child, concept)
          [:ok, verdict]
        rescue StandardError
          [:error, nil]
        end
      end
    end
    out.record = proactive_tokenize(Phase3.rune_text(concept))
    out.record.concept = out.record.semantic_axis.text = out.record.qminsky_params.text = concept
    out.confidence = Phase3.score_record(out.record)
    out.reason = Phase3.route_result(out, worker, child)
    out
  ensure
    child&.cancel
  end
end
