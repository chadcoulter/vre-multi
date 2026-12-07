#!/usr/bin/env ruby
# frozen_string_literal: true

# VRE (Verification & Reasoning Engine) - Ruby Implementation
# Phase 1: Semantic Layer - AST Types, Parser, Evaluator, Logic, Binding

require 'ostruct'
require 'set'

module VRE
  module Phase1
    # AST Node Types
    module NodeType
      PROPOSITION = :proposition
      VARIABLE = :variable
      FUNCTION = :function
      CONNECTIVE = :connective
      QUANTIFIER = :quantifier
      CONDITIONAL = :conditional
      LITERAL = :literal
    end

    module ConnectiveType
      NOT = :not
      AND = :and
      OR = :or
      IMPLIES = :implies
      IFF = :iff
    end

    module QuantifierType
      FORALL = :forall
      EXISTS = :exists
    end

    # AST Node Classes
    class Proposition < Struct.new(:name, :args, keyword_init: true)
      def node_type; NodeType::PROPOSITION; end
      def variables
        (args || []).flat_map(&:variables).uniq
      end
      def to_s
        return name if args.nil? || args.empty?
        "#{name}(#{args.map(&:to_s).join(', ')})"
      end
    end

    class Variable < Struct.new(:name, keyword_init: true)
      def node_type; NodeType::VARIABLE; end
      def variables; [name]; end
      def to_s; name; end
    end

    class Function < Struct.new(:name, :args, keyword_init: true)
      def node_type; NodeType::FUNCTION; end
      def variables
        (args || []).flat_map(&:variables).uniq
      end
      def to_s
        return name if args.nil? || args.empty?
        "#{name}(#{args.map(&:to_s).join(', ')})"
      end
    end

    class Connective < Struct.new(:op, :left, :right, keyword_init: true)
      def node_type; NodeType::CONNECTIVE; end
      def variables
        vars = []
        vars.concat(left.variables) if left
        vars.concat(right.variables) if right
        vars.uniq
      end
      def to_s
        case op
        when ConnectiveType::NOT then "¬#{right}"
        when ConnectiveType::AND then "(#{left} ∧ #{right})"
        when ConnectiveType::OR then "(#{left} ∨ #{right})"
        when ConnectiveType::IMPLIES then "(#{left} → #{right})"
        when ConnectiveType::IFF then "(#{left} ↔ #{right})"
        end
      end
    end

    class Quantifier < Struct.new(:quant_type, :var, :body, keyword_init: true)
      def node_type; NodeType::QUANTIFIER; end
      def variables
        body.variables - [var]
      end
      def to_s
        sym = quant_type == QuantifierType::FORALL ? "∀" : "∃"
        "#{sym}#{var}.#{body}"
      end
    end

    class Conditional < Struct.new(:condition, :then_branch, :else_branch, keyword_init: true)
      def node_type; NodeType::CONDITIONAL; end
      def variables
        (condition.variables + then_branch.variables + else_branch.variables).uniq
      end
      def to_s
        "(if #{condition} then #{then_branch} else #{else_branch})"
      end
    end

    class Literal < Struct.new(:value, keyword_init: true)
      def node_type; NodeType::LITERAL; end
      def variables; []; end
      def to_s; value.to_s; end
    end

    # Environment for variable bindings
    class Environment
      attr_reader :bindings

      def initialize(parent = nil)
        @bindings = {}
        @parent = parent
      end

      def get(name)
        if @bindings.key?(name)
          @bindings[name]
        else
          @parent&.get(name)
        end
      end

      def set(name, value)
        @bindings[name] = value
      end

      def copy
        new_env = Environment.new(@parent)
        new_env.bindings = @bindings.dup
        new_env
      end

      def with_var(name, value)
        new_env = copy
        new_env.set(name, value)
        new_env
      end
    end

    # Parser
    class Parser
      attr_reader :text, :tokens, :pos

      def initialize(tokens, text)
        @tokens = tokens
        @text = text
        @pos = 0
      end

      def parse
        return Literal.new(value: nil) if text.strip.empty?

        words = split_words(text)
        return Literal.new(value: nil) if words.empty?
        return Proposition.new(name: words[0]) if words.length == 1

        props = words.map { |w| Proposition.new(name: w) }
        result = props.shift
        props.each { |p| result = Connective.new(op: ConnectiveType::AND, left: result, right: p) }
        result
      end

      def split_words(text)
        words = []
        current = ""
        text.each_char do |ch|
          if ch.match?(/\s/)
            words << current unless current.empty?
            current = ""
          else
            current += ch
          end
        end
        words << current unless current.empty?
        words
      end
    end

    # Evaluator
    def self.to_bool(value)
      case value
      when true, false then value
      when Integer then value != 0
      when Float then value != 0.0
      when String then !value.empty? && value != "false" && value != "0" && value != "False"
      when nil then false
      else !!value
      end
    end

    class EvalError < StandardError; end

    class Evaluator
      attr_reader :env

      def initialize(env = nil)
        @env = env || Environment.new
      end

      def eval(node)
        case node
        when Literal
          node.value
        when Variable
          val = @env.get(node.name)
          raise EvalError, "Undefined variable: #{node.name}" if val.nil?
          val
        when Proposition
          node.args.map { |a| eval(a) }
          node.to_s
        when Function
          node.args.map { |a| eval(a) }
          node.to_s
        when Connective
          eval_connective(node)
        when Quantifier
          eval_quantifier(node)
        when Conditional
          eval_conditional(node)
        when Literal
          node.value
        else
          raise EvalError, "Unknown node type: #{node.class}"
        end
      end

      private

      def eval_connective(node)
        case node.op
        when ConnectiveType::NOT
          !VRE::Phase1.to_bool(eval(node.right))
        when ConnectiveType::AND
          left = eval(node.left)
          return false unless VRE::Phase1.to_bool(left)
          right = eval(node.right)
          VRE::Phase1.to_bool(right)
        when ConnectiveType::OR
          left = eval(node.left)
          return true if VRE::Phase1.to_bool(left)
          right = eval(node.right)
          VRE::Phase1.to_bool(right)
        when ConnectiveType::IMPLIES
          left = eval(node.left)
          return true unless VRE::Phase1.to_bool(left)
          right = eval(node.right)
          VRE::Phase1.to_bool(right)
        when ConnectiveType::IFF
          left = eval(node.left)
          right = eval(node.right)
          VRE::Phase1.to_bool(left) == VRE::Phase1.to_bool(right)
        end
      end

      def eval_quantifier(node)
        domain = [true, false, 0, 1, 2, "a", "b", "c"]

        case node.quant_type
        when QuantifierType::FORALL
          domain.all? do |val|
            new_env = @env.with_var(node.var, val)
            Evaluator.new(new_env).eval(node.body)
          end
        when QuantifierType::EXISTS
          domain.any? do |val|
            new_env = @env.with_var(node.var, val)
            Evaluator.new(new_env).eval(node.body)
          end
        end
      end

      def eval_conditional(node)
        cond = eval(node.condition)
        VRE::Phase1.to_bool(cond) ? eval(node.then_branch) : eval(node.else_branch)
      end
    end

    class EvalError < StandardError; end

    # Logic Transformations
    def negate(node)
      case node
      when Connective
        if node.op == ConnectiveType::NOT
          inner = node.right
          # Double negation: ¬(¬P) = P
          return inner.right if inner.is_a?(Connective) && inner.op == ConnectiveType::NOT

          # ¬(A ∧ B) = ¬A ∨ ¬B
          return Connective.new(
            op: ConnectiveType::OR,
            left: Connective.new(op: ConnectiveType::NOT, left: nil, right: inner.left),
            right: Connective.new(op: ConnectiveType::NOT, left: nil, right: inner.right)
          ) if inner.is_a?(Connective) && inner.op == ConnectiveType::AND

          # ¬(A ∨ B) = ¬A ∧ ¬B
          return Connective.new(
            op: ConnectiveType::AND,
            left: Connective.new(op: ConnectiveType::NOT, left: nil, right: inner.left),
            right: Connective.new(op: ConnectiveType::NOT, left: nil, right: inner.right)
          ) if inner.is_a?(Connective) && inner.op == ConnectiveType::OR

          # ¬(A → B) = A ∧ ¬B
          return Connective.new(
            op: ConnectiveType::AND,
            left: inner.left,
            right: Connective.new(op: ConnectiveType::NOT, left: nil, right: inner.right)
          ) if inner.is_a?(Connective) && inner.op == ConnectiveType::IMPLIES

          # ¬(A ↔ B) = (A ∧ ¬B) ∨ (¬A ∧ B)
          return Connective.new(
            op: ConnectiveType::OR,
            left: Connective.new(
              op: ConnectiveType::AND,
              left: inner.left,
              right: Connective.new(op: ConnectiveType::NOT, left: nil, right: inner.right)
            ),
            right: Connective.new(
              op: ConnectiveType::AND,
              left: Connective.new(op: ConnectiveType::NOT, left: nil, right: inner.left),
              right: inner.right
            )
          ) if inner.is_a?(Connective) && inner.op == ConnectiveType::IFF

          # ¬(∀x.P) = ∃x.¬P
          return Quantifier.new(
            quant_type: QuantifierType::EXISTS,
            var: inner.var,
            body: Connective.new(op: ConnectiveType::NOT, left: nil, right: inner.body)
          ) if inner.is_a?(Quantifier) && inner.quant_type == QuantifierType::FORALL

          # ¬(∃x.P) = ∀x.¬P
          return Quantifier.new(
            quant_type: QuantifierType::FORALL,
            var: inner.var,
            body: Connective.new(op: ConnectiveType::NOT, left: nil, right: inner.body)
          ) if inner.is_a?(Quantifier) && inner.quant_type == QuantifierType::EXISTS

          # Already in NNF (negation on atom)
          node
        else
          Connective.new(op: ConnectiveType::NOT, left: nil, right: node)
        end

      # Handle Quantifier directly
      when Quantifier
        if node.quant_type == QuantifierType::FORALL
          return Quantifier.new(
            quant_type: QuantifierType::EXISTS,
            var: node.var,
            body: Connective.new(op: ConnectiveType::NOT, left: nil, right: node.body)
          )
        elsif node.quant_type == QuantifierType::EXISTS
          return Quantifier.new(
            quant_type: QuantifierType::FORALL,
            var: node.var,
            body: Connective.new(op: ConnectiveType::NOT, left: nil, right: node.body)
          )
        end
        node
      else
        Connective.new(op: ConnectiveType::NOT, left: nil, right: node)
      end
    end

    module_function :negate

    def is_literal_true(node)
      case node
      when Literal
        case node.value
        when true, false then node.value
        when Integer then node.value != 0
        when Float then node.value != 0.0
        when String then !node.value.empty? && node.value != "false" && node.value != "0" && node.value != "False"
        else false
        end
      else
        false
      end
    end

    module_function :is_literal_true

    def is_literal_false(node)
      case node
      when Literal then !to_bool(node.value)
      else false
      end
    end

    module_function :is_literal_false

    def simplify(node)
      case node
      when Connective
        case node.op
        when ConnectiveType::AND
          left_s = simplify(node.left)
          right_s = simplify(node.right)
          return left_s if is_literal_true(right_s)
          return Literal.new(value: false) if is_literal_false(right_s)
          return right_s if is_literal_true(left_s)
          return Literal.new(value: false) if is_literal_false(left_s)
          return left_s if left_s.to_s == right_s.to_s
          Connective.new(op: ConnectiveType::AND, left: left_s, right: right_s)

        when ConnectiveType::OR
          left_s = simplify(node.left)
          right_s = simplify(node.right)
          return left_s if is_literal_false(right_s)
          return Literal.new(value: true) if is_literal_true(right_s)
          return right_s if is_literal_false(left_s)
          return Literal.new(value: true) if is_literal_true(left_s)
          return left_s if left_s.to_s == right_s.to_s
          Connective.new(op: ConnectiveType::OR, left: left_s, right: right_s)

        when ConnectiveType::IMPLIES
          left_s = simplify(node.left)
          right_s = simplify(node.right)
          return Literal.new(value: true) if is_literal_true(right_s)
          return Connective.new(op: ConnectiveType::NOT, left: nil, right: left_s) if is_literal_false(right_s)
          return right_s if is_literal_true(left_s)
          return Literal.new(value: true) if is_literal_false(left_s)
          Connective.new(op: ConnectiveType::IMPLIES, left: left_s, right: right_s)

        when ConnectiveType::IFF
          left_s = simplify(node.left)
          right_s = simplify(node.right)
          return Literal.new(value: true) if left_s.to_s == right_s.to_s
          return right_s if is_literal_true(left_s)
          return left_s if is_literal_true(right_s)
          return Connective.new(op: ConnectiveType::NOT, left: nil, right: right_s) if is_literal_false(left_s)
          return Connective.new(op: ConnectiveType::NOT, left: nil, right: left_s) if is_literal_false(right_s)
          Connective.new(op: ConnectiveType::IFF, left: left_s, right: right_s)

        when ConnectiveType::NOT
          negate(simplify(node.right))

        end
      when Quantifier
        Quantifier.new(quant_type: node.quant_type, var: node.var, body: simplify(node.body))

      when Conditional
        Conditional.new(
          condition: simplify(node.condition),
          then_branch: simplify(node.then_branch),
          else_branch: simplify(node.else_branch)
        )

      else
        node
      end
    end

    module_function :simplify

    def to_nnf(node)
      negate(simplify(node))
    end

    module_function :to_nnf

    def equal(a, b)
      a.to_s == b.to_s
    end

    module_function :equal

    # Substitution
    class Substitution < Hash
      def apply(node)
        case node
        when Variable
          self[node.name] || node
        when Proposition
          Proposition.new(name: node.name, args: (node.args || []).map { |a| apply(a) })
        when Function
          Function.new(name: node.name, args: (node.args || []).map { |a| apply(a) })
        when Connective
          Connective.new(
            op: node.op,
            left: node.left ? apply(node.left) : nil,
            right: node.right ? apply(node.right) : nil
          )
        when Quantifier
          new_subst = dup
          binder, body = node.var, node.body
          new_subst.delete(binder)
          used = Phase1.free_vars(body)
          incoming = new_subst.select { |k,_| used.include?(k) }.values.flat_map { |v| Phase1.free_vars(v) }
          if incoming.include?(binder)
            fresh = binder + '_'
            fresh += '_' while used.include?(fresh) || incoming.include?(fresh) || new_subst.key?(fresh)
            body = Substitution[binder => Variable.new(name: fresh)].apply(body)
            binder = fresh
          end
          Quantifier.new(
            quant_type: node.quant_type,
            var: binder,
            body: new_subst.apply(body)
          )
        when Conditional
          Conditional.new(
            condition: apply(node.condition),
            then_branch: apply(node.then_branch),
            else_branch: apply(node.else_branch)
          )
        when Literal
          node
        else
          node
        end
      end

      def compose(other)
        result = dup
        other.each { |k, v| result[k] = apply(v) }
        result
      end
    end

    def alpha_equiv(a, b)
      # Proper alpha-equivalence: normalize bound variable names and compare
      normalize(a).to_s == normalize(b).to_s
    end

    def normalize(node, counter = {})
      case node
      when Variable
        # If this variable is bound, replace with normalized name
        counter[node.name] || node
      when Proposition
        Proposition.new(name: node.name, args: (node.args || []).map { |a| normalize(a, counter) })
      when Function
        Function.new(name: node.name, args: (node.args || []).map { |a| normalize(a, counter) })
      when Connective
        Connective.new(
          op: node.op,
          left: node.left ? normalize(node.left, counter) : nil,
          right: node.right ? normalize(node.right, counter) : nil
        )
      when Quantifier
        new_counter = counter.dup
        fresh = "_v#{new_counter.size}"
        new_counter[node.var] = Variable.new(name: fresh)
        Quantifier.new(
          quant_type: node.quant_type,
          var: fresh,
          body: normalize(node.body, new_counter)
        )
      when Conditional
        Conditional.new(
          condition: normalize(node.condition, counter),
          then_branch: normalize(node.then_branch, counter),
          else_branch: normalize(node.else_branch, counter)
        )
      when Literal
        node
      else
        node
      end
    end

    module_function :alpha_equiv, :normalize

    def collect_free_vars(node, bound, vars)
      case node
      when Variable
        vars << node.name unless bound.include?(node.name)
      when Proposition, Function
        (node.args || []).each { |a| collect_free_vars(a, bound, vars) }
      when Connective
        collect_free_vars(node.left, bound, vars) if node.left
        collect_free_vars(node.right, bound, vars) if node.right
      when Quantifier
        new_bound = bound.dup
        new_bound.add(node.var)
        collect_free_vars(node.body, new_bound, vars)
      when Conditional
        collect_free_vars(node.condition, bound, vars)
        collect_free_vars(node.then_branch, bound, vars)
        collect_free_vars(node.else_branch, bound, vars)
      when Literal
        # nothing
      end
    end

    def free_vars(node)
      vars = []
      bound = Set.new
      collect_free_vars(node, bound, vars)
      vars.uniq
    end

    module_function :free_vars, :collect_free_vars

    def substitute(node, var_name, replacement)
      Substitution[var_name => replacement].apply(node)
    end

    module_function :substitute

    def rename(node, old_name, new_name)
      return node if old_name == new_name
      Substitution[old_name => Variable.new(name: new_name)].apply(node)
    end

    module_function :rename

    def beta_reduce(node)
      node
    end

    module_function :beta_reduce

    def fresh_var_name
      @fresh_counter ||= 0
      @fresh_counter += 1
      "_v#{@fresh_counter}"
    end

    module_function :fresh_var_name
  end
end