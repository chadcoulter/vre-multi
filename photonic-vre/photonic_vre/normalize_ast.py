"""Phase 2: canonical ASTs and structural cache identity."""
import hashlib
import hmac
import json

from .phase1 import (
    ASTNode, Proposition, Variable, Function, Connective, Quantifier, Conditional,
    Literal, ConnectiveType as Op, negate, to_bool,
)


def _children(node, visit):
    if isinstance(node, (Proposition, Function)):
        return type(node)(node.name, [visit(arg) for arg in node.args])
    if isinstance(node, Connective):
        return Connective(node.op, visit(node.left) if node.left else None,
                          visit(node.right) if node.right else None)
    if isinstance(node, Quantifier):
        return Quantifier(node.quant_type, node.var, visit(node.body))
    if isinstance(node, Conditional):
        return Conditional(visit(node.condition), visit(node.then_branch), visit(node.else_branch))
    return node


def _structure(node):
    if node is None:
        return None
    tag = node.node_type().value
    if isinstance(node, (Proposition, Function)):
        return [tag, node.name, [_structure(a) for a in node.args]]
    if isinstance(node, Variable):
        return [tag, node.name]
    if isinstance(node, Literal):
        return [tag, node.value]
    if isinstance(node, Quantifier):
        return [tag, node.quant_type.value, node.var, _structure(node.body)]
    if isinstance(node, Connective):
        return [tag, node.op.value, _structure(node.left), _structure(node.right)]
    if isinstance(node, Conditional):
        return [tag, _structure(node.condition), _structure(node.then_branch), _structure(node.else_branch)]
    raise TypeError(type(node))


def _key(node):
    return json.dumps(_structure(node), ensure_ascii=False, separators=(",", ":"), sort_keys=True)


def push_negations_inward(node):
    if isinstance(node, Connective) and node.op == Op.NOT:
        rewritten = negate(node)
        if rewritten is not node:
            return push_negations_inward(rewritten)
        if isinstance(node.right, Literal):
            return Literal(not to_bool(node.right.value))
    return _children(node, push_negations_inward)


def collect_operands(node, op):
    if isinstance(node, Connective) and node.op == op:
        return collect_operands(node.left, op) + collect_operands(node.right, op)
    return [] if node is None else [node]


def build_tree(operands, op):
    if not operands:
        return Literal(op == Op.AND)
    tree = operands[-1]
    for arg in reversed(operands[:-1]):
        tree = Connective(op, arg, tree)
    return tree


def flatten_associative(node):
    if isinstance(node, Connective) and node.op in (Op.AND, Op.OR):
        return build_tree([flatten_associative(a) for a in collect_operands(node, node.op)], node.op)
    return _children(node, flatten_associative)


def sort_commutative(node):
    if isinstance(node, Connective) and node.op in (Op.AND, Op.OR):
        args = map(sort_commutative, collect_operands(node, node.op))
        return build_tree(sorted(args, key=_key), node.op)
    return _children(node, sort_commutative)


class AlphaNormalizer:
    def normalize(self, node):
        free = set(node.variables())

        def visit(n, env, depth):
            if isinstance(n, Quantifier):
                while f"v{depth}" in free:
                    depth += 1
                name = f"v{depth}"
                return Quantifier(n.quant_type, name, visit(n.body, {**env, n.var: name}, depth + 1))
            if isinstance(n, Variable):
                return Variable(env.get(n.name, n.name))
            return _children(n, lambda child: visit(child, env, depth))

        return visit(node, {}, 0)


def alpha_normalize(node):
    return AlphaNormalizer().normalize(node)


def _reduce(node):
    node = _children(node, _reduce)
    if not isinstance(node, Connective):
        return node
    op, a, b = node.op, node.left, node.right
    if op in (Op.AND, Op.OR):
        identity = op == Op.AND
        unique = {}
        for arg in collect_operands(node, op):
            if isinstance(arg, Literal):
                if to_bool(arg.value) != identity:
                    return Literal(not identity)
            else:
                unique[_key(arg)] = arg
        return build_tree([unique[k] for k in sorted(unique)], op)
    if op == Op.IFF and _key(a) == _key(b):
        return Literal(True)
    if op in (Op.IMPLIES, Op.IFF):
        if isinstance(b, Literal):
            if not to_bool(b.value):
                return Connective(Op.NOT, None, a)
            return Literal(True) if op == Op.IMPLIES else a
        if isinstance(a, Literal):
            if to_bool(a.value):
                return b
            return Literal(True) if op == Op.IMPLIES else Connective(Op.NOT, None, b)
    return node


def canonicalize(node):
    # Folding can remove a free name or introduce a new negation.
    while True:
        result = _reduce(alpha_normalize(push_negations_inward(node)))
        if _key(result) == _key(node):
            return result
        node = result


def equivalent(a, b):
    return _key(canonicalize(a)) == _key(canonicalize(b))


def semantic_cache_key(node, secret):
    return hmac.new(secret, _key(canonicalize(node)).encode(), hashlib.blake2b).hexdigest()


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