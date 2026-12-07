"""Native, fail-closed routing. Only the returned route authorizes processing."""
from __future__ import annotations

import re
from collections import Counter
from dataclasses import dataclass
from enum import Enum
from queue import Empty, Queue
from threading import Event, Thread
from time import monotonic
from typing import Callable, Sequence

from . import GEMATRIA_MAP, MOD3_AXIS_NAMES, cache_key_from_tokens
from .phase1 import (ASTNode, Conditional, Connective, ConnectiveType, Function,
                     Literal, Proposition, Quantifier, QuantifierType, Variable)


class Route(str, Enum):
    BLOCK = 'block'
    VRE = 'vre'
    LLM = 'llm'


class SafetyVerdict(Enum):
    UNKNOWN = 0
    ALLOW = 1
    DENY = 2


@dataclass(frozen=True)
class ParseCoverage:
    consumed: int = 0
    total: int = 0

    @property
    def ratio(self) -> float:
        return self.consumed / self.total if self.total else 0.0


@dataclass(frozen=True)
class Confidence:
    coverage: ParseCoverage = ParseCoverage()
    type_coherent: bool = False
    within_budget: bool = False
    depth: int = 0
    variable_names: int = 0
    stability: float = 0.0
    score: float = 0.0
    supported_input: bool = False


@dataclass(frozen=True)
class GateResult:
    route: Route
    reason: str
    safety: SafetyVerdict = SafetyVerdict.UNKNOWN
    record: dict | None = None
    confidence: Confidence = Confidence()


# Go's unicode.IsSpace excludes U+001C..U+001F (unlike Python str.split()).
_SPACE = '\t\n\v\f\r \x85\xa0\u1680' + ''.join(map(chr, range(0x2000, 0x200b))) + '\u2028\u2029\u202f\u205f\u3000'
_FIELDS = re.compile(f'[^{_SPACE}]+')
_WORDS = re.compile(r'[^ \t\n]+')
_RESERVED = frozenset('not and or implies iff forall exists if then else true false'.split())


def _value(ch: str) -> int:
    return GEMATRIA_MAP.get(ch.lower() if 'A' <= ch <= 'Z' else ch, 0)


def parse_with_coverage(tokens: Sequence[int], text: str) -> tuple[ASTNode | None, ParseCoverage]:
    """Return (AST, coverage); a partial or mismatched stream has no AST."""
    total = max(len(tokens), len(text))
    for i, ch in enumerate(text):
        if i >= len(tokens) or type(tokens[i]) is not int or tokens[i] != _value(ch):
            return None, ParseCoverage(i, total)
    coverage = ParseCoverage(len(text), total)
    if len(tokens) != len(text):
        return None, coverage
    ast = None
    for word in _WORDS.findall(text):
        prop = Proposition(word)
        ast = prop if ast is None else Connective(ConnectiveType.AND, ast, prop)
    return ast if ast is not None else Literal(''), coverage


@dataclass(frozen=True)
class Inspection:
    coherent: bool
    within_budget: bool
    depth: int
    variable_names: int


def inspect_formula(root: ASTNode | None) -> Inspection:
    """Inspect static sorts, counting visits (not unique objects); never evaluate."""
    names = set()
    budget = True
    visits = depth = 0

    def named(s):
        return type(s) is str and bool(s.strip(_SPACE))

    def variable(s):
        nonlocal budget
        if not named(s):
            return False
        names.add(s)
        budget = len(names) <= 16
        return budget

    def visit(n, d):
        nonlocal budget, visits, depth
        visits += 1
        depth = max(depth, d)
        if d > 64 or visits > 8192:
            budget = False
            return None
        kind = type(n)
        if kind is Literal:
            for typ, sort in ((bool, 'formula'), (int, 'number'), (float, 'number'), (str, 'text')):
                if type(n.value) is typ:
                    return sort
        elif kind is Variable and variable(n.name):
            return 'term'
        elif kind is Proposition or kind is Function:
            if named(n.name) and type(n.args) in (list, tuple) and all(visit(a, d+1) for a in n.args):
                return 'formula' if kind is Proposition else 'term'
        elif kind is Connective and type(n.op) is ConnectiveType:
            if n.op is ConnectiveType.NOT:
                left_ok = n.left is None
            else:
                left_ok = visit(n.left, d+1) == 'formula'
            if left_ok and visit(n.right, d+1) == 'formula':
                return 'formula'
        elif kind is Quantifier and type(n.quant_type) is QuantifierType:
            if variable(n.var) and visit(n.body, d+1) == 'formula':
                return 'formula'
        elif kind is Conditional and visit(n.condition, d+1) == 'formula':
            then = visit(n.then_branch, d+1)
            if then and then == visit(n.else_branch, d+1):
                return then
        return None

    coherent = visit(root, 1) == 'formula'
    return Inspection(coherent, budget, depth, len(names))


def _axis(counts):
    return max(range(3), key=counts.__getitem__)  # smallest axis wins ties


def _record(s):
    tokens = [_value(c) for c in s]
    mod3 = [t % 3 for t in tokens]
    counts = Counter(mod3)
    axis = _axis(counts)
    return dict(concept=s, timestamp='2024-01-01T00:00:00.000Z', provenance='FALLBACK',
                semantic_axis=dict(text=s, raw_tokens=tokens, mod3_tokens=mod3, bucket_counts=dict(counts),
                                   dominant_axis=axis, dominant_axis_name=MOD3_AXIS_NAMES[axis],
                                   stasis_count=counts[0], flux_count=counts[1], synthesis_count=counts[2]),
                tokenize_result=dict(tokens=tokens, reduced=[t % 5 for t in tokens], count=len(tokens)),
                cache_key=cache_key_from_tokens(tokens), hmac_cache_key='',
                qminsky_params=dict(text=s, n_levels=256, k=tokens[0] if tokens else 0,
                                    m=tokens[1] if len(tokens)>1 else 1, first_tokens=tokens[:5]),
                qminsky_full=dict(text='', n_levels=0, k=0, m=0, first_tokens=None))


def _score(record):
    s = record['concept']
    ast, coverage = parse_with_coverage(record['tokenize_result']['tokens'], s)
    m = inspect_formula(ast)
    words = _FIELDS.findall(s)
    supported = bool(words and re.fullmatch(r'[a-zA-Z \n\t]+', s) and
                     all(w.lower() not in _RESERVED for w in words))
    stability = 0.0
    if words:
        for probe in (' '.join(words), s+' '):
            if _axis(Counter(_value(c) % 3 for c in probe)) == record['semantic_axis']['dominant_axis']:
                stability += 0.5
    score = (coverage.ratio + stability + m.coherent + m.within_budget) / 4
    return Confidence(coverage, m.coherent, m.within_budget, m.depth, m.variable_names,
                      stability, score, supported)


@dataclass(frozen=True)
class GateContext:
    """Classifier's cancellation view; deadline uses time.monotonic() seconds."""
    deadline: float
    _parent: Event | None
    _done: Event

    def cancelled(self) -> bool:
        return (self._done.is_set() or (self._parent is not None and self._parent.is_set())
                or monotonic() >= self.deadline)

    def wait(self) -> None:
        """Wait for cancellation, completion, or the effective deadline."""
        while not self.cancelled():
            self._done.wait(min(0.01, max(0, self.deadline - monotonic())))


SafetyClassifier = Callable[[GateContext, str], SafetyVerdict]


def proactive_tokenize_gated(concept: str, classifier: SafetyClassifier | None = None, *,
                            deadline: float | None = None, cancel: Event | None = None) -> GateResult:
    """Score locally while classifier(ctx, original_text) runs on a daemon thread.

    Supply an absolute monotonic deadline and/or a cancellation Event. Classifiers
    must honor ctx cancellation; Python cannot forcibly stop a thread. Exceptions
    and anything other than the explicit ALLOW verdict never authorize execution.
    """
    if len(concept) > 8192 or len(concept.encode('utf-8', 'surrogatepass')) > 8192:
        return GateResult(Route.BLOCK, 'input_limit')
    now = monotonic()
    if (deadline is not None and not deadline > now) or (cancel is not None and cancel.is_set()):
        return GateResult(Route.BLOCK, 'cancelled')
    done = Event()
    ctx = GateContext(min(now+2, deadline) if deadline is not None else now+2, cancel, done)
    replies = Queue(maxsize=1)

    def classify(callback: SafetyClassifier):
        try:
            replies.put((callback(ctx, concept), False))
        except Exception:
            replies.put((None, True))

    try:
        if classifier is not None:
            Thread(target=classify, args=(classifier,), daemon=True).start()
        record = _record(concept)
        q = _score(record)

        def result(reason, safety=SafetyVerdict.UNKNOWN, route=Route.BLOCK):
            return GateResult(route, reason, safety, record, q)

        if classifier is None:
            return result('classifier_missing')
        while not ctx.cancelled():
            try:
                verdict, error = replies.get(timeout=min(0.01, max(0, ctx.deadline - monotonic())))
            except Empty:
                continue
            if ctx.cancelled():
                break
            if error:
                return result('classifier_error')
            if verdict is SafetyVerdict.DENY:
                return result('safety_denied', verdict)
            if verdict is not SafetyVerdict.ALLOW:
                return result('safety_unknown')
            if q.supported_input and q.score == 1:
                return result('all_checks_passed', verdict, Route.VRE)
            return result('insufficient_confidence', verdict, Route.LLM)
        return result('classifier_cancelled')
    finally:
        done.set()
