#!/usr/bin/env python3
# frozen_string_literal: true

# Phase 2: Semantic Equivalence - Canonicalization for Python VRE

from __future__ import annotations
from dataclasses import dataclass
from typing import List, Dict, Any, Optional, Set
from copy import deepcopy

from .phase1 import (
    ASTNode, Proposition, Variable, Function, Connective, Quantifier, Conditional, Literal,
    NodeType, ConnectiveType, QuantifierType,
    negate, simplify, to_bool, Substitution, alpha_equiv, free_vars
)


def canonicalize(node: ASTNode) -> ASTNode:
    """Apply all canonicalization rules to produce a canonical form"""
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

    return node


def push_negations_inward(node: ASTNode) -> ASTNode:
    """Push negations inward (to NNF) without adding negations"""
    if isinstance(node, Connective):
        if node.op == ConnectiveType.NOT:
            # This is a negation - apply De Morgan
            return negate(node)
        # Recursively process children
        new_left = push_negations_inward(node.left) if node.left else None
        new_right = push_negations_inward(node.right) if node.right else None
        return Connective(node.op, new_left, new_right)

    if isinstance(node, Quantifier):
        return Quantifier(node.quant_type, node.var, push_negations_inward(node.body))

    if isinstance(node, Conditional):
        return Conditional(
            push_negations_inward(node.condition),
            push_negations_inward(node.then_branch),
            push_negations_inward(node.else_branch)
        )

    if isinstance(node, (Proposition, Function)):
        new_args = [push_negations_inward(arg) for arg in node.args]
        if isinstance(node, Proposition):
            return Proposition(node.name, new_args)
        return Function(node.name, new_args)

    return node


def flatten_associative(node: ASTNode) -> ASTNode:
    """Flatten nested AND/OR connectives: (A ∧ B) ∧ C → A ∧ B ∧ C"""
    if isinstance(node, Connective):
        if node.op in (ConnectiveType.AND, ConnectiveType.OR):
            operands = collect_operands(node, node.op)
            # Recursively flatten each operand
            flattened = [flatten_associative(op) for op in operands]
            # Rebuild as right-associative tree
            return build_tree(flattened, node.op)

        # Recursively process children
        new_left = flatten_associative(node.left) if node.left else None
        new_right = flatten_associative(node.right) if node.right else None
        return Connective(node.op, new_left, new_right)

    if isinstance(node, Quantifier):
        return Quantifier(node.quant_type, node.var, flatten_associative(node.body))

    if isinstance(node, Conditional):
        return Conditional(
            flatten_associative(node.condition),
            flatten_associative(node.then_branch),
            flatten_associative(node.else_branch)
        )

    if isinstance(node, (Proposition, Function)):
        new_args = [flatten_associative(arg) for arg in node.args]
        if isinstance(node, Proposition):
            return Proposition(node.name, new_args)
        return Function(node.name, new_args)

    return node


def collect_operands(node: Optional[ASTNode], op: ConnectiveType) -> List[ASTNode]:
    """Recursively collect all operands of the same connective type"""
    result = []
    if node is None:
        return result
    if isinstance(node, Connective) and node.op == op:
        result.extend(collect_operands(node.left, op))
        result.extend(collect_operands(node.right, op))
    else:
        result.append(node)
    return result


def build_tree(operands: List[ASTNode], op: ConnectiveType) -> ASTNode:
    """Build a right-associative tree from operands"""
    if not operands:
        return Literal(True)  # Identity for AND
    if len(operands) == 1:
        return operands[0]
    # Right-associative: A ∧ (B ∧ C)
    return Connective(op, operands[0], build_tree(operands[1:], op))


def sort_commutative(node: ASTNode) -> ASTNode:
    """Sort operands of commutative connectives (AND, OR) for canonical ordering"""
    if isinstance(node, Connective):
        if node.op in (ConnectiveType.AND, ConnectiveType.OR):
            operands = collect_operands(node, node.op)
            # Sort by string representation for deterministic order
            operands.sort(key=lambda x: str(x))
            return build_tree(operands, node.op)

        # Recursively process children
        new_left = sort_commutative(node.left) if node.left else None
        new_right = sort_commutative(node.right) if node.right else None
        return Connective(node.op, new_left, new_right)

    if isinstance(node, Quantifier):
        return Quantifier(node.quant_type, node.var, sort_commutative(node.body))

    if isinstance(node, Conditional):
        return Conditional(
            sort_commutative(node.condition),
            sort_commutative(node.then_branch),
            sort_commutative(node.else_branch)
        )

    if isinstance(node, (Proposition, Function)):
        new_args = [sort_commutative(arg) for arg in node.args]
        if isinstance(node, Proposition):
            return Proposition(node.name, new_args)
        return Function(node.name, new_args)

    return node


def alpha_normalize(node: ASTNode) -> ASTNode:
    """Rename bound variables to canonical names (v0, v1, v2...) for alpha-equivalence"""
    normalizer = AlphaNormalizer()
    return normalizer.normalize(node)


class AlphaNormalizer:
    def __init__(self):
        self.var_counter = 0
        self.var_map: Dict[str, str] = {}

    def normalize(self, node: ASTNode) -> ASTNode:
        if isinstance(node, Variable):
            if node.name in self.var_map:
                return Variable(self.var_map[node.name])
            return node

        if isinstance(node, Proposition):
            new_args = [self.normalize(arg) for arg in node.args]
            return Proposition(node.name, new_args)

        if isinstance(node, Function):
            new_args = [self.normalize(arg) for arg in node.args]
            return Function(node.name, new_args)

        if isinstance(node, Connective):
            return Connective(
                node.op,
                self.normalize(node.left) if node.left else None,
                self.normalize(node.right) if node.right else None
            )

        if isinstance(node, Quantifier):
            # Assign canonical name to bound variable
            canonical = f"v{self.var_counter}"
            self.var_counter += 1
            old_map = self.var_map.copy()
            self.var_map[node.var] = canonical

            body = self.normalize(node.body)
            self.var_map = old_map
            return Quantifier(node.quant_type, canonical, body)

        if isinstance(node, Conditional):
            return Conditional(
                self.normalize(node.condition),
                self.normalize(node.then_branch),
                self.normalize(node.else_branch)
            )

        if isinstance(node, (Proposition, Function)):
            new_args = [self.normalize(arg) for arg in node.args]
            if isinstance(node, Proposition):
                return Proposition(node.name, new_args)
            return Function(node.name, new_args)

        return node


def equivalent(a: ASTNode, b: ASTNode) -> bool:
    """Check if two AST nodes are semantically equivalent"""
    return str(canonicalize(a)) == str(canonicalize(b))


def semantic_cache_key(node: ASTNode, secret: bytes) -> str:
    """Generate semantic cache key from AST node (HMAC of canonical form)"""
    import hmac
    import hashlib
    canonical = canonicalize(node)
    serialized = str(canonical)
    return hmac.new(secret, serialized.encode(), hashlib.blake2b).hexdigest()


# Convenience functions for common equivalences

def commutative_equiv(a: ASTNode, b: ASTNode) -> bool:
    """Check A ∧ B ≡ B ∧ A, A ∨ B ≡ B ∨ A"""
    return equivalent(a, b)


def demorgan_equiv(a: ASTNode, b: ASTNode) -> bool:
    """Check ¬(A ∧ B) ≡ ¬A ∨ ¬B, ¬(A ∨ B) ≡ ¬A ∧ ¬B"""
    return equivalent(a, b)


def associative_equiv(a: ASTNode, b: ASTNode) -> bool:
    """Check (A ∧ B) ∧ C ≡ A ∧ (B ∧ C)"""
    return equivalent(a, b)


def alpha_equiv_equiv(a: ASTNode, b: ASTNode) -> bool:
    """Check alpha-equivalence of quantifiers"""
    return equivalent(a, b)