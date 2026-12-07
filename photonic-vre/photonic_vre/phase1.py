#!/usr/bin/env python3
# frozen_string_literal: true

# Phase 1: Semantic Layer - AST Types for Python VRE

from __future__ import annotations
from dataclasses import dataclass, field
from typing import Dict, List, Optional, Any, Set, Union
from enum import Enum
from copy import deepcopy


class NodeType(Enum):
    PROPOSITION = "proposition"
    VARIABLE = "variable"
    FUNCTION = "function"
    CONNECTIVE = "connective"
    QUANTIFIER = "quantifier"
    CONDITIONAL = "conditional"
    LITERAL = "literal"


class ConnectiveType(Enum):
    NOT = "not"
    AND = "and"
    OR = "or"
    IMPLIES = "implies"
    IFF = "iff"


class QuantifierType(Enum):
    FORALL = "forall"
    EXISTS = "exists"


@dataclass
class ASTNode:
    """Base class for all AST nodes"""
    def node_type(self) -> NodeType:
        raise NotImplementedError
    
    def variables(self) -> List[str]:
        raise NotImplementedError
    
    def __str__(self) -> str:
        raise NotImplementedError


@dataclass
class Proposition(ASTNode):
    name: str
    args: List[ASTNode] = field(default_factory=list)
    
    def node_type(self) -> NodeType:
        return NodeType.PROPOSITION
    
    def variables(self) -> List[str]:
        vars_set = set()
        for arg in self.args:
            vars_set.update(arg.variables())
        return list(vars_set)
    
    def __str__(self) -> str:
        if not self.args:
            return self.name
        args_str = ", ".join(str(a) for a in self.args)
        return f"{self.name}({args_str})"


@dataclass
class Variable(ASTNode):
    name: str
    
    def node_type(self) -> NodeType:
        return NodeType.VARIABLE
    
    def variables(self) -> List[str]:
        return [self.name]
    
    def __str__(self) -> str:
        return self.name


@dataclass
class Function(ASTNode):
    name: str
    args: List[ASTNode] = field(default_factory=list)
    
    def node_type(self) -> NodeType:
        return NodeType.FUNCTION
    
    def variables(self) -> List[str]:
        vars_set = set()
        for arg in self.args:
            vars_set.update(arg.variables())
        return list(vars_set)
    
    def __str__(self) -> str:
        args_str = ", ".join(str(a) for a in self.args)
        return f"{self.name}({args_str})"


@dataclass
class Connective(ASTNode):
    op: ConnectiveType
    left: Optional[ASTNode] = None
    right: Optional[ASTNode] = None
    
    def node_type(self) -> NodeType:
        return NodeType.CONNECTIVE
    
    def variables(self) -> List[str]:
        vars_set = set()
        if self.left:
            vars_set.update(self.left.variables())
        if self.right:
            vars_set.update(self.right.variables())
        return list(vars_set)
    
    def __str__(self) -> str:
        if self.op == ConnectiveType.NOT:
            return f"¬{self.right}"
        elif self.op == ConnectiveType.AND:
            return f"({self.left} ∧ {self.right})"
        elif self.op == ConnectiveType.OR:
            return f"({self.left} ∨ {self.right})"
        elif self.op == ConnectiveType.IMPLIES:
            return f"({self.left} → {self.right})"
        elif self.op == ConnectiveType.IFF:
            return f"({self.left} ↔ {self.right})"
        return ""


@dataclass
class Quantifier(ASTNode):
    quant_type: QuantifierType
    var: str
    body: ASTNode
    
    def node_type(self) -> NodeType:
        return NodeType.QUANTIFIER
    
    def variables(self) -> List[str]:
        vars_set = set(self.body.variables())
        vars_set.discard(self.var)
        return list(vars_set)
    
    def __str__(self) -> str:
        sym = "∀" if self.quant_type == QuantifierType.FORALL else "∃"
        return f"{sym}{self.var}.{self.body}"


@dataclass
class Conditional(ASTNode):
    condition: ASTNode
    then_branch: ASTNode
    else_branch: ASTNode
    
    def node_type(self) -> NodeType:
        return NodeType.CONDITIONAL
    
    def variables(self) -> List[str]:
        vars_set = set()
        vars_set.update(self.condition.variables())
        vars_set.update(self.then_branch.variables())
        vars_set.update(self.else_branch.variables())
        return list(vars_set)
    
    def __str__(self) -> str:
        return f"(if {self.condition} then {self.then_branch} else {self.else_branch})"


@dataclass
class Literal(ASTNode):
    value: Any
    
    def node_type(self) -> NodeType:
        return NodeType.LITERAL
    
    def variables(self) -> List[str]:
        return []
    
    def __str__(self) -> str:
        return str(self.value)


class Environment:
    """Variable environment for evaluation"""
    
    def __init__(self, parent: Optional[Environment] = None):
        self.bindings: Dict[str, Any] = {}
        self.parent = parent
    
    def get(self, name: str) -> Optional[Any]:
        if name in self.bindings:
            return self.bindings[name]
        if self.parent:
            return self.parent.get(name)
        return None
    
    def set(self, name: str, value: Any) -> None:
        self.bindings[name] = value
    
    def copy(self) -> Environment:
        new_env = Environment(self.parent)
        new_env.bindings = self.bindings.copy()
        return new_env
    
    def with_var(self, name: str, value: Any) -> Environment:
        new_env = self.copy()
        new_env.set(name, value)
        return new_env


# =============================================================================
# Parser
# =============================================================================

class Parser:
    def __init__(self, text: str, tokens: List[int]):
        self.text = text
        self.tokens = tokens
        self.pos = 0
    
    def parse(self) -> ASTNode:
        if not self.text.strip():
            return Literal("")
        
        words = self._split_words(self.text)
        if not words:
            return Literal("")
        if len(words) == 1:
            return Proposition(words[0])
        
        # Multiple words -> conjunction
        props = [Proposition(w) for w in words]
        result = props[0]
        for p in props[1:]:
            result = Connective(ConnectiveType.AND, result, p)
        return result
    
    def _split_words(self, text: str) -> List[str]:
        words = []
        current = ""
        for ch in text:
            if ch in " \t\n":
                if current:
                    words.append(current)
                    current = ""
            else:
                current += ch
        if current:
            words.append(current)
        return words


# =============================================================================
# Evaluator
# =============================================================================

def to_bool(value: Any) -> bool:
    if isinstance(value, bool):
        return value
    if isinstance(value, (int, float)):
        return value != 0
    if isinstance(value, str):
        return value not in ("", "false", "0", "False")
    if value is None:
        return False
    return bool(value)


class Evaluator:
    def __init__(self, env: Optional[Environment] = None):
        self.env = env or Environment()
    
    def eval(self, node: ASTNode) -> Any:
        if isinstance(node, Literal):
            return node.value
        
        if isinstance(node, Variable):
            val = self.env.get(node.name)
            if val is None:
                raise EvalError(f"Undefined variable: {node.name}")
            return val
        
        if isinstance(node, Proposition):
            args = [self.eval(arg) for arg in node.args]
            return str(node)
        
        if isinstance(node, Function):
            args = [self.eval(arg) for arg in node.args]
            return str(node)
        
        if isinstance(node, Connective):
            return self._eval_connective(node)
        
        if isinstance(node, Quantifier):
            return self._eval_quantifier(node)
        
        if isinstance(node, Conditional):
            return self._eval_conditional(node)
        
        raise EvalError(f"Unknown node type: {type(node)}")
    
    def _eval_connective(self, node: Connective) -> Any:
        if node.op == ConnectiveType.NOT:
            right = self.eval(node.right)
            return not to_bool(right)
        
        if node.op == ConnectiveType.AND:
            left = self.eval(node.left)
            if not to_bool(left):
                return False
            right = self.eval(node.right)
            return to_bool(right)
        
        if node.op == ConnectiveType.OR:
            left = self.eval(node.left)
            if to_bool(left):
                return True
            right = self.eval(node.right)
            return to_bool(right)
        
        if node.op == ConnectiveType.IMPLIES:
            left = self.eval(node.left)
            if not to_bool(left):
                return True
            right = self.eval(node.right)
            return to_bool(right)
        
        if node.op == ConnectiveType.IFF:
            left = self.eval(node.left)
            right = self.eval(node.right)
            return to_bool(left) == to_bool(right)
        
        raise EvalError(f"Unknown connective: {node.op}")
    
    def _eval_quantifier(self, node: Quantifier) -> Any:
        # Simple domain for evaluation
        domain = [True, False, 0, 1, 2, "a", "b", "c"]
        
        if node.quant_type == QuantifierType.FORALL:
            for val in domain:
                new_env = self.env.with_var(node.var, val)
                evaluator = Evaluator(new_env)
                result = evaluator.eval(node.body)
                if not to_bool(result):
                    return False
            return True
        
        if node.quant_type == QuantifierType.EXISTS:
            for val in domain:
                new_env = self.env.with_var(node.var, val)
                evaluator = Evaluator(new_env)
                result = evaluator.eval(node.body)
                if to_bool(result):
                    return True
            return False
        
        raise EvalError(f"Unknown quantifier: {node.quant_type}")
    
    def _eval_conditional(self, node: Conditional) -> Any:
        cond = self.eval(node.condition)
        if to_bool(cond):
            return self.eval(node.then_branch)
        return self.eval(node.else_branch)


class EvalError(Exception):
    pass


# =============================================================================
# Logic Transformations
# =============================================================================

def negate(node: ASTNode) -> ASTNode:
    """Apply De Morgan's laws to push negation inward"""
    if isinstance(node, Connective) and node.op == ConnectiveType.NOT:
        inner = node.right
        
        # Double negation: ¬(¬P) = P
        if isinstance(inner, Connective) and inner.op == ConnectiveType.NOT:
            return inner.right
        
        # ¬(A ∧ B) = ¬A ∨ ¬B
        if isinstance(inner, Connective) and inner.op == ConnectiveType.AND:
            return Connective(
                ConnectiveType.OR,
                Connective(ConnectiveType.NOT, None, inner.left),
                Connective(ConnectiveType.NOT, None, inner.right)
            )
        
        # ¬(A ∨ B) = ¬A ∧ ¬B
        if isinstance(inner, Connective) and inner.op == ConnectiveType.OR:
            return Connective(
                ConnectiveType.AND,
                Connective(ConnectiveType.NOT, None, inner.left),
                Connective(ConnectiveType.NOT, None, inner.right)
            )
        
        # ¬(A → B) = A ∧ ¬B
        if isinstance(inner, Connective) and inner.op == ConnectiveType.IMPLIES:
            return Connective(
                ConnectiveType.AND,
                inner.left,
                Connective(ConnectiveType.NOT, None, inner.right)
            )
        
        # ¬(A ↔ B) = (A ∧ ¬B) ∨ (¬A ∧ B)
        if isinstance(inner, Connective) and inner.op == ConnectiveType.IFF:
            return Connective(
                ConnectiveType.OR,
                Connective(
                    ConnectiveType.AND,
                    inner.left,
                    Connective(ConnectiveType.NOT, None, inner.right)
                ),
                Connective(
                    ConnectiveType.AND,
                    Connective(ConnectiveType.NOT, None, inner.left),
                    inner.right
                )
            )
        
        # ¬(∀x.P) = ∃x.¬P
        if isinstance(inner, Quantifier) and inner.quant_type == QuantifierType.FORALL:
            return Quantifier(
                QuantifierType.EXISTS,
                inner.var,
                Connective(ConnectiveType.NOT, None, inner.body)
            )
        
        # ¬(∃x.P) = ∀x.¬P
        if isinstance(inner, Quantifier) and inner.quant_type == QuantifierType.EXISTS:
            return Quantifier(
                QuantifierType.FORALL,
                inner.var,
                Connective(ConnectiveType.NOT, None, inner.body)
            )

        # Already in negation normal form (negation on atom)
        return node
    
    return Connective(ConnectiveType.NOT, None, node)


def is_literal_true(node: ASTNode) -> bool:
    if isinstance(node, Literal):
        return to_bool(node.value)
    return False


def is_literal_false(node: ASTNode) -> bool:
    if isinstance(node, Literal):
        return not to_bool(node.value)
    return False


def simplify(node: ASTNode) -> ASTNode:
    if isinstance(node, Connective):
        if node.op == ConnectiveType.AND:
            if is_literal_true(node.right):
                return node.left
            if is_literal_false(node.right):
                return Literal(False)
            if is_literal_true(node.left):
                return node.right
            if is_literal_false(node.left):
                return Literal(False)
            if str(node.left) == str(node.right):
                return node.left
            return Connective(
                ConnectiveType.AND,
                simplify(node.left),
                simplify(node.right)
            )
        
        if node.op == ConnectiveType.OR:
            if is_literal_false(node.right):
                return node.left
            if is_literal_true(node.right):
                return Literal(True)
            if is_literal_false(node.left):
                return node.right
            if is_literal_true(node.left):
                return Literal(True)
            if str(node.left) == str(node.right):
                return node.left
            return Connective(
                ConnectiveType.OR,
                simplify(node.left),
                simplify(node.right)
            )
        
        if node.op == ConnectiveType.IMPLIES:
            if is_literal_true(node.right):
                return Literal(True)
            if is_literal_false(node.right):
                return Connective(ConnectiveType.NOT, None, node.left)
            if is_literal_true(node.left):
                return node.right
            if is_literal_false(node.left):
                return Literal(True)
            return Connective(
                ConnectiveType.IMPLIES,
                simplify(node.left),
                simplify(node.right)
            )
        
        if node.op == ConnectiveType.IFF:
            if str(node.left) == str(node.right):
                return Literal(True)
            if is_literal_true(node.left):
                return node.right
            if is_literal_true(node.right):
                return node.left
            if is_literal_false(node.left):
                return Connective(ConnectiveType.NOT, None, node.right)
            if is_literal_false(node.right):
                return Connective(ConnectiveType.NOT, None, node.left)
            return Connective(
                ConnectiveType.IFF,
                simplify(node.left),
                simplify(node.right)
            )
        
        if node.op == ConnectiveType.NOT:
            return negate(simplify(node.right))
        
        return node
    
    if isinstance(node, Quantifier):
        return Quantifier(node.quant_type, node.var, simplify(node.body))
    
    if isinstance(node, Conditional):
        return Conditional(
            simplify(node.condition),
            simplify(node.then_branch),
            simplify(node.else_branch)
        )
    
    return node


def to_nnf(node: ASTNode) -> ASTNode:
    """Convert to Negation Normal Form"""
    return negate(simplify(node))


def equal(a: ASTNode, b: ASTNode) -> bool:
    return str(a) == str(b)


# =============================================================================
# Binding/Substitution
# =============================================================================

class Substitution(dict):
    """Variable substitution mapping"""
    
    def apply(self, node: ASTNode) -> ASTNode:
        if isinstance(node, Variable):
            return self.get(node.name, node)
        
        if isinstance(node, Proposition):
            return Proposition(node.name, [self.apply(arg) for arg in node.args])
        
        if isinstance(node, Function):
            return Function(node.name, [self.apply(arg) for arg in node.args])
        
        if isinstance(node, Connective):
            new_left = self.apply(node.left) if node.left else None
            new_right = self.apply(node.right) if node.right else None
            return Connective(node.op, new_left, new_right)
        
        if isinstance(node, Quantifier):
            # Don't substitute bound variable
            new_subst = {k: v for k, v in self.items() if k != node.var}
            new_subst = Substitution(new_subst)
            binder, body = node.var, node.body
            used = set(free_vars(body))
            incoming = {v for k, term in new_subst.items() if k in used for v in free_vars(term)}
            if binder in incoming:
                fresh = binder + "_"
                while fresh in used or fresh in incoming or fresh in new_subst:
                    fresh += "_"
                body = Substitution({binder: Variable(fresh)}).apply(body)
                binder = fresh
            return Quantifier(node.quant_type, binder, new_subst.apply(body))
        
        if isinstance(node, Conditional):
            return Conditional(
                self.apply(node.condition),
                self.apply(node.then_branch),
                self.apply(node.else_branch)
            )
        
        if isinstance(node, Literal):
            return node
        
        return node
    
    def compose(self, other: Substitution) -> Substitution:
        result = Substitution()
        for k, v in self.items():
            result[k] = v
        for k, v in other.items():
            result[k] = self.apply(v)
        return result


def alpha_equiv(a: ASTNode, b: ASTNode) -> bool:
    return _alpha_equiv(a, b, {}, {})


def _alpha_equiv(a: ASTNode, b: ASTNode, sub_a: dict, sub_b: dict) -> bool:
    if a is None and b is None:
        return True
    if a is None or b is None:
        return False
    
    # Apply substitutions
    a = Substitution(sub_a).apply(a)
    b = Substitution(sub_b).apply(b)
    
    if type(a) != type(b):
        return False
    
    if isinstance(a, Variable):
        return canonical_name(a.name, sub_a) == canonical_name(b.name, sub_b)
    
    if isinstance(a, Proposition):
        if a.name != b.name or len(a.args) != len(b.args):
            return False
        return all(_alpha_equiv(x, y, sub_a, sub_b) for x, y in zip(a.args, b.args))
    
    if isinstance(a, Function):
        if a.name != b.name or len(a.args) != len(b.args):
            return False
        return all(_alpha_equiv(x, y, sub_a, sub_b) for x, y in zip(a.args, b.args))
    
    if isinstance(a, Connective):
        return (a.op == b.op and
                _alpha_equiv(a.left, b.left, sub_a, sub_b) and
                _alpha_equiv(a.right, b.right, sub_a, sub_b))
    
    if isinstance(a, Quantifier):
        if a.quant_type != b.quant_type:
            return False
        fresh = f"_v{len(sub_a)}"
        new_sub_a = Substitution({**sub_a, a.var: Variable(f"_{fresh}")})
        new_sub_b = Substitution({**sub_b, b.var: Variable(f"_{fresh}")})
        return _alpha_equiv(a.body, b.body, new_sub_a, new_sub_b)
    
    if isinstance(a, Conditional):
        return (_alpha_equiv(a.condition, b.condition, sub_a, sub_b) and
                _alpha_equiv(a.then_branch, b.then_branch, sub_a, sub_b) and
                _alpha_equiv(a.else_branch, b.else_branch, sub_a, sub_b))
    
    if isinstance(a, Literal) and isinstance(b, Literal):
        return a.value == b.value
    
    return False


def canonical_name(name: str, sub: dict) -> str:
    while name in sub:
        if isinstance(sub[name], Variable):
            name = sub[name].name
        else:
            break
    return name


def free_vars(node: ASTNode) -> List[str]:
    vars_list = []
    _collect_free_vars(node, set(), vars_list)
    return list(dict.fromkeys(vars_list))  # unique preserving order


def _collect_free_vars(node: ASTNode, bound: Set[str], vars_list: List[str]) -> None:
    if isinstance(node, Variable):
        if node.name not in bound:
            vars_list.append(node.name)
    
    elif isinstance(node, (Proposition, Function)):
        for arg in node.args:
            _collect_free_vars(arg, bound, vars_list)
    
    elif isinstance(node, Connective):
        if node.left:
            _collect_free_vars(node.left, bound, vars_list)
        if node.right:
            _collect_free_vars(node.right, bound, vars_list)
    
    elif isinstance(node, Quantifier):
        new_bound = bound | {node.var}
        _collect_free_vars(node.body, new_bound, vars_list)
    
    elif isinstance(node, Conditional):
        _collect_free_vars(node.condition, bound, vars_list)
        _collect_free_vars(node.then_branch, bound, vars_list)
        _collect_free_vars(node.else_branch, bound, vars_list)


def substitute(node: ASTNode, var_name: str, replacement: ASTNode) -> ASTNode:
    return Substitution({var_name: replacement}).apply(node)


def rename(node: ASTNode, old_name: str, new_name: str) -> ASTNode:
    if old_name == new_name:
        return node
    return Substitution({old_name: Variable(new_name)}).apply(node)