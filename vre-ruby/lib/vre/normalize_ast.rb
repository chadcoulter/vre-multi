# frozen_string_literal: true

require 'json'
require 'openssl'
require_relative 'phase1'

module VRE
  module Phase1
    module_function

    def map_children(node, &visit)
      case node
      when Proposition, Function
        node.class.new(name: node.name, args: Array(node.args).map(&visit))
      when Connective
        Connective.new(op: node.op, left: node.left && visit.call(node.left), right: node.right && visit.call(node.right))
      when Quantifier
        Quantifier.new(quant_type: node.quant_type, var: node.var, body: visit.call(node.body))
      when Conditional
        Conditional.new(condition: visit.call(node.condition), then_branch: visit.call(node.then_branch),
                        else_branch: visit.call(node.else_branch))
      else
        node
      end
    end

    def structure(node)
      case node
      when nil then nil
      when Proposition, Function then [node.node_type, node.name, Array(node.args).map { |a| structure(a) }]
      when Variable then [:variable, node.name]
      when Literal then [:literal, node.value]
      when Connective then [:connective, node.op, structure(node.left), structure(node.right)]
      when Quantifier then [:quantifier, node.quant_type, node.var, structure(node.body)]
      when Conditional then [:conditional, structure(node.condition), structure(node.then_branch), structure(node.else_branch)]
      else raise TypeError, "unexpected AST node: #{node.class}"
      end
    end

    def structural_key(node)
      JSON.generate(structure(node), max_nesting: false)
    end

    def push_negations_inward(node)
      if node.is_a?(Connective) && node.op == :not
        rewritten = negate(node)
        return push_negations_inward(rewritten) unless rewritten.equal?(node)
        return Literal.new(value: !is_literal_true(node.right)) if node.right.is_a?(Literal)
      end
      map_children(node) { |child| push_negations_inward(child) }
    end

    def collect_operands(node, op)
      return [] if node.nil?
      return [node] unless node.is_a?(Connective) && node.op == op
      collect_operands(node.left, op) + collect_operands(node.right, op)
    end

    def build_tree(operands, op)
      return Literal.new(value: op == :and) if operands.empty?
      operands.reverse_each.reduce { |tree, arg| Connective.new(op: op, left: arg, right: tree) }
    end

    def flatten_associative(node)
      if node.is_a?(Connective) && %i[and or].include?(node.op)
        return build_tree(collect_operands(node, node.op).map { |a| flatten_associative(a) }, node.op)
      end
      map_children(node) { |child| flatten_associative(child) }
    end

    def sort_commutative(node)
      if node.is_a?(Connective) && %i[and or].include?(node.op)
        args = collect_operands(node, node.op).map { |a| sort_commutative(a) }
        return build_tree(args.sort_by { |a| structural_key(a) }, node.op)
      end
      map_children(node) { |child| sort_commutative(child) }
    end

    class AlphaNormalizer
      def normalize(node)
        visit(node, {}, 0, node.variables.to_set)
      end

      private

      def visit(node, env, depth, free)
        case node
        when Quantifier
          depth += 1 while free.include?("v#{depth}")
          name = "v#{depth}"
          body = visit(node.body, env.merge(node.var => name), depth + 1, free)
          Quantifier.new(quant_type: node.quant_type, var: name, body: body)
        when Variable then Variable.new(name: env.fetch(node.name, node.name))
        else Phase1.map_children(node) { |child| visit(child, env, depth, free) }
        end
      end
    end

    def alpha_normalize(node)
      AlphaNormalizer.new.normalize(node)
    end

    def reduce_ast(node)
      node = map_children(node) { |child| reduce_ast(child) }
      return node unless node.is_a?(Connective)
      op, a, b = node.op, node.left, node.right
      if %i[and or].include?(op)
        identity = op == :and
        unique = {}
        collect_operands(node, op).each do |arg|
          if arg.is_a?(Literal)
            return Literal.new(value: !identity) if is_literal_true(arg) != identity
          else
            unique[structural_key(arg)] = arg
          end
        end
        return build_tree(unique.values_at(*unique.keys.sort), op)
      end
      return Literal.new(value: true) if op == :iff && structural_key(a) == structural_key(b)
      if %i[implies iff].include?(op)
        if b.is_a?(Literal)
          return Connective.new(op: :not, right: a) unless is_literal_true(b)
          return op == :implies ? Literal.new(value: true) : a
        end
        if a.is_a?(Literal)
          return b if is_literal_true(a)
          return op == :implies ? Literal.new(value: true) : Connective.new(op: :not, right: b)
        end
      end
      node
    end

    def canonicalize(node)
      # Folding can remove a free name or introduce a new negation.
      loop do
        result = reduce_ast(alpha_normalize(push_negations_inward(node)))
        return result if structural_key(result) == structural_key(node)
        node = result
      end
    end

    def equivalent(a, b)
      structural_key(canonicalize(a)) == structural_key(canonicalize(b))
    end

    def semantic_cache_key(node, secret)
      OpenSSL::HMAC.hexdigest('BLAKE2b512', secret, structural_key(canonicalize(node)))
    end

    # Convenience functions for common equivalences
    def commutative_equiv(a, b)
      equivalent(a, b)
    end

    module_function :commutative_equiv

    def demorgan_equiv(a, b)
      equivalent(a, b)
    end

    module_function :demorgan_equiv

    def associative_equiv(a, b)
      equivalent(a, b)
    end

    module_function :associative_equiv

    def alpha_equiv_equiv(a, b)
      equivalent(a, b)
    end

    module_function :alpha_equiv_equiv
  end
end