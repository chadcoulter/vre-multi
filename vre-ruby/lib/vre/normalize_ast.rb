#!/usr/bin/env ruby
# frozen_string_literal: true

# Phase 2: Semantic Equivalence - Canonicalization for Ruby VRE

require_relative 'phase1'

module VRE
  module Phase1
    # Canonicalize applies all canonicalization rules to produce a canonical form
    def canonicalize(node)
      # 1. Push negations inward (to NNF) if needed
      node = push_negations_inward(node)

      # 2. Flatten nested associative connectives (AND/OR)
      node = flatten_associative(node)

      # 3. Sort commutative connectives (AND/OR) for deterministic ordering
      node = sort_commutative(node)

      # 4. Apply alpha-equivalence normalization (rename bound vars)
      node = alpha_normalize(node)

      # 5. Simplify
      node = simplify(node)

      node
    end

    module_function :canonicalize

    # PushNegationsInward pushes negations inward (to NNF) without adding negations
    def push_negations_inward(node)
      case node
      when Connective
        if node.op == ConnectiveType::NOT
          # This is a negation - apply De Morgan
          negate(node)
        else
          # Recursively process children
          new_left = push_negations_inward(node.left) if node.left
          new_right = push_negations_inward(node.right) if node.right
          Connective.new(op: node.op, left: new_left, right: new_right)
        end

      when Quantifier
        Quantifier.new(
          quant_type: node.quant_type,
          var: node.var,
          body: push_negations_inward(node.body)
        )

      when Conditional
        Conditional.new(
          condition: push_negations_inward(node.condition),
          then_branch: push_negations_inward(node.then_branch),
          else_branch: push_negations_inward(node.else_branch)
        )

      when Proposition, Function
        new_args = (node.args || []).map { |arg| push_negations_inward(arg) }
        if node.is_a?(Proposition)
          Proposition.new(name: node.name, args: new_args)
        else
          Function.new(name: node.name, args: new_args)
        end

      else
        node
      end
    end

    module_function :push_negations_inward

    # FlattenAssociative flattens nested AND/OR connectives
    # (A ∧ B) ∧ C  →  A ∧ B ∧ C
    # (A ∨ B) ∨ C  →  A ∨ B ∨ C
    def flatten_associative(node)
      case node
      when Connective
        if node.op == ConnectiveType::AND || node.op == ConnectiveType::OR
          operands = collect_operands(node, node.op)
          # Recursively flatten each operand
          flattened = operands.map { |op| flatten_associative(op) }
          # Rebuild as right-associative tree
          build_tree(flattened, node.op)
        else
          # Recursively process children
          new_left = flatten_associative(node.left) if node.left
          new_right = flatten_associative(node.right) if node.right
          Connective.new(op: node.op, left: new_left, right: new_right)
        end

      when Quantifier
        Quantifier.new(
          quant_type: node.quant_type,
          var: node.var,
          body: flatten_associative(node.body)
        )

      when Conditional
        Conditional.new(
          condition: flatten_associative(node.condition),
          then_branch: flatten_associative(node.then_branch),
          else_branch: flatten_associative(node.else_branch)
        )

      when Proposition, Function
        new_args = (node.args || []).map { |arg| flatten_associative(arg) }
        if node.is_a?(Proposition)
          Proposition.new(name: node.name, args: new_args)
        else
          Function.new(name: node.name, args: new_args)
        end

      else
        node
      end
    end

    module_function :flatten_associative

    # Collect operands of the same connective type recursively
    def collect_operands(node, op)
      result = []
      case node
      when Connective
        if node.op == op
          result.concat(collect_operands(node.left, op))
          result.concat(collect_operands(node.right, op)) if node.right
        else
          result << node
        end
      else
        result << node
      end
      result
    end

    module_function :collect_operands

    # Build a right-associative tree from operands
    def build_tree(operands, op)
      return Literal.new(value: true) if operands.empty?
      return operands.first if operands.length == 1

      # Right-associative: A ∧ (B ∧ C)
      Connective.new(
        op: op,
        left: operands.first,
        right: build_tree(operands[1..], op)
      )
    end

    module_function :build_tree

    # SortCommutative sorts operands of commutative connectives (AND, OR)
    def sort_commutative(node)
      case node
      when Connective
        if node.op == ConnectiveType::AND || node.op == ConnectiveType::OR
          operands = collect_operands(node, node.op)
          # Sort by string representation for deterministic order
          operands.sort_by!(&:to_s)
          build_tree(operands, node.op)
        else
          new_left = sort_commutative(node.left) if node.left
          new_right = sort_commutative(node.right) if node.right
          Connective.new(op: node.op, left: new_left, right: new_right)
        end

      when Quantifier
        Quantifier.new(
          quant_type: node.quant_type,
          var: node.var,
          body: sort_commutative(node.body)
        )

      when Conditional
        Conditional.new(
          condition: sort_commutative(node.condition),
          then_branch: sort_commutative(node.then_branch),
          else_branch: sort_commutative(node.else_branch)
        )

      when Proposition, Function
        new_args = (node.args || []).map { |arg| sort_commutative(arg) }
        if node.is_a?(Proposition)
          Proposition.new(name: node.name, args: new_args)
        else
          Function.new(name: node.name, args: new_args)
        end

      else
        node
      end
    end

    module_function :sort_commutative

    # AlphaNormalize renames bound variables to canonical names (v0, v1, v2...)
    def alpha_normalize(node)
      normalizer = AlphaNormalizer.new
      normalizer.normalize(node)
    end

    module_function :alpha_normalize

    class AlphaNormalizer
      def initialize
        @var_counter = 0
        @var_map = {}
      end

      def normalize(node)
        case node
        when Variable
          if @var_map.key?(node.name)
            Variable.new(name: @var_map[node.name])
          else
            node
          end

        when Proposition
          new_args = (node.args || []).map { |arg| normalize(arg) }
          Proposition.new(name: node.name, args: new_args)

        when Function
          new_args = (node.args || []).map { |arg| normalize(arg) }
          Function.new(name: node.name, args: new_args)

        when Connective
          Connective.new(
            op: node.op,
            left: node.left ? normalize(node.left) : nil,
            right: node.right ? normalize(node.right) : nil
          )

        when Quantifier
          # Assign canonical name to bound variable
          canonical = "v#{@var_counter}"
          @var_counter += 1
          old_map = @var_map.dup
          @var_map[node.var] = canonical

          body = normalize(node.body)
          @var_map = old_map
          Quantifier.new(
            quant_type: node.quant_type,
            var: canonical,
            body: body
          )

        when Conditional
          Conditional.new(
            condition: normalize(node.condition),
            then_branch: normalize(node.then_branch),
            else_branch: normalize(node.else_branch)
          )

        when Proposition, Function
          new_args = (node.args || []).map { |arg| normalize(arg) }
          if node.is_a?(Proposition)
            Proposition.new(name: node.name, args: new_args)
          else
            Function.new(name: node.name, args: new_args)
          end

        else
          node
        end
      end
    end

    module_function :alpha_normalize

    # Equivalent checks if two AST nodes are semantically equivalent
    def equivalent(a, b)
      canonicalize(a).to_s == canonicalize(b).to_s
    end

    module_function :equivalent

    # SemanticCacheKey generates a semantic cache key from an AST node
    def semantic_cache_key(node, secret)
      require 'openssl'
      canonical = canonicalize(node)
      serialized = canonical.to_s
      OpenSSL::HMAC.hexdigest('BLAKE2b512', secret, serialized)
    end

    module_function :semantic_cache_key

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