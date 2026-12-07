"""Native parity tests; no classifier service or Go toolchain required."""
import json
from pathlib import Path
import unittest
from time import monotonic
from unittest.mock import patch
from photonic_vre.phase1 import (Conditional, Connective, ConnectiveType as C, Function,
                                 Literal, Proposition, Quantifier, QuantifierType as Q, Variable)
from threading import Event

import photonic_vre as vre


class GateTests(unittest.TestCase):
    def test_coverage(self):
        for text, tokens, used, total, ok in [('', [], 0, 0, True), ('a β', [1, 0, 0], 3, 3, True),
                ('ab', [1, 2, 3], 2, 3, False), ('abc', [1, 2], 2, 3, False),
                ('abc', [1, 24, 3], 1, 3, False), ('Kİ', [0, 0], 2, 2, True)]:
            ast, coverage = vre.parse_with_coverage(tokens, text)
            self.assertEqual((ast is not None, coverage.consumed, coverage.total, coverage.ratio),
                             (ok, used, total, used/total if total else 0))

    def test_sorts(self):
        p, x = Proposition('p'), Variable('x')
        for ast, ok in [(p, True), (Literal(True), True), (x, False), (None, False),
                (Connective(C.NOT, right=p), True), (Connective(C.NOT, p, p), False),
                (Connective(C.AND, Literal(1), p), False), (Conditional(p, Literal(2), p), False),
                (Conditional(p, p, Literal(False)), True), (Conditional(x, p, p), False),
                (Quantifier(Q.EXISTS, 'x', Proposition('P', [x, Function('f', [Literal('a')])])), True),
                (Quantifier(Q.FORALL, ' ', p), False), (Function('f', []), False)]:
            self.assertEqual(vre.inspect_formula(ast).coherent, ok)

    def test_budget_and_short_circuit(self):
        p = Proposition('p')
        cyc = Connective(C.NOT)
        cyc.right = cyc
        for n, expected in [(8191, True), (8192, False)]:
            m = vre.inspect_formula(Proposition('many', [p]*n))
            self.assertEqual((m.within_budget, m.coherent, m.depth), (expected, expected, 2))
        for n, expected in [(16, True), (17, False)]:
            m = vre.inspect_formula(Quantifier(Q.FORALL, '0', Proposition('p', [Variable(str(i)) for i in range(n)])))
            self.assertEqual((m.variable_names, m.within_budget, m.coherent), (n, expected, expected))
        m = vre.inspect_formula(cyc)
        self.assertEqual((m.within_budget, m.depth), (False, 65))
        m = vre.inspect_formula(Proposition('p', [Literal(None), cyc]))
        self.assertEqual((m.coherent, m.within_budget, m.depth), (False, True, 2))

    def test_only_explicit_allow(self):
        for fake in [True, 1, 'allow', None, object()]:
            result = vre.proactive_tokenize_gated('aaaa', lambda ctx, s: fake)
            self.assertEqual((result.route, result.reason), (vre.Route.BLOCK, 'safety_unknown'))

    def test_preflight_skips_record_and_classifier(self):
        with patch('photonic_vre.phase3._record', side_effect=AssertionError):
            for text, reason in [('a', 'cancelled'), ('β'*4097, 'input_limit')]:
                r = vre.proactive_tokenize_gated(text, lambda *_: self.fail(), deadline=monotonic()-1)
                self.assertEqual((r.record, r.reason), (None, reason))

    def test_deadline_blocks_late_allow(self):
        seen = []
        finished = Event()
        def classifier(ctx, s):
            seen.append(ctx.deadline)
            ctx.wait()
            finished.set()
            return vre.SafetyVerdict.ALLOW
        for delay in (0.1, 60):
            before = monotonic()
            deadline = before + delay
            finished.clear()
            r = vre.proactive_tokenize_gated('aaaa', classifier, deadline=deadline)
            self.assertTrue(finished.wait(1))
            self.assertEqual((r.route, r.reason, r.safety, r.record is not None),
                             (vre.Route.BLOCK, 'classifier_cancelled', vre.SafetyVerdict.UNKNOWN, True))
            if delay < 2:
                self.assertEqual(seen[-1], deadline)
            else:
                self.assertAlmostEqual(seen[-1]-before, 2, delta=0.1)

    def test_external_cancellation_while_classifier_running(self):
        cancel = Event()
        release = Event()
        def classifier(ctx, s):
            cancel.set()
            release.wait(3)  # non-cooperative; the gate must not join this worker
            return vre.SafetyVerdict.ALLOW
        start = monotonic()
        try:
            r = vre.proactive_tokenize_gated('aaaa', classifier, cancel=cancel)
            self.assertEqual((r.route, r.reason), (vre.Route.BLOCK, 'classifier_cancelled'))
            self.assertLess(monotonic()-start, 1)
        finally:
            release.set()

    def test_go_vectors(self):
        path = Path(__file__).resolve().parents[2] / 'vre-test-suite/phase3_vectors.json'
        rows = json.loads(path.read_text(encoding='utf8'))
        self.assertTrue(rows)
        for row in rows:
            mode = row['Classifier']
            text = row['Text'] * row['Repeat']
            with self.subTest(text=row['Text'], repeat=row['Repeat'], classifier=mode):
                seen = []
                def classify(ctx, original):
                    seen.append(original)
                    if mode == 'error':
                        raise RuntimeError('offline')
                    return {'allow': vre.SafetyVerdict.ALLOW, 'deny': vre.SafetyVerdict.DENY,
                            'unknown': vre.SafetyVerdict.UNKNOWN}[mode]
                cancel = Event()
                if mode == 'cancelled':
                    cancel.set()
                r = vre.proactive_tokenize_gated(text, None if mode == 'missing' else classify,
                                                cancel=cancel)
                self.assertEqual((r.route.value, r.reason, r.safety.value, r.record is not None),
                                 (row['Route'], row['Reason'], row['Safety'], row['HasRecord']))
                self.assertEqual(seen, [text] if row['HasRecord'] and mode != 'missing' else [])
                if r.record is not None:
                    self.assertEqual(r.record['concept'], text)
                q = r.confidence
                self.assertEqual(dict(Coverage=dict(Consumed=q.coverage.consumed, Total=q.coverage.total),
                                      TypeCoherent=q.type_coherent, WithinBudget=q.within_budget,
                                      Depth=q.depth, VariableNames=q.variable_names, Stability=q.stability,
                                      Score=q.score, SupportedInput=q.supported_input), row['Confidence'])
