"""Native VRE session and JSON-lines CLI. See docs/runtime.md in the repository."""
from __future__ import annotations

from collections import OrderedDict, deque
from dataclasses import dataclass
import json
import re
from threading import Event, Lock
from time import monotonic

from . import MOD3_AXIS_NAMES
from .phase3 import GateContext, Route, SafetyVerdict, _value, proactive_tokenize_gated


@dataclass(frozen=True)
class Config:
    history_limit: int = 64
    context_limit: int = 16
    cache_limit: int = 256
    safety_url: str = ''
    reasoning_url: str = ''
    timeout: float = 10.0


def encode(obj):
    # Go encoding/json uses compact UTF-8 and HTML-safe escaping.
    return json.dumps(obj, ensure_ascii=False, separators=(',', ':')).translate(
        {c: '\\u%04x' % c for c in (38, 60, 62, 0x2028, 0x2029)})


def _inspect(ctx, text):
    if ctx.cancelled() or len(text.encode()) > 8192:
        raise ValueError('inspect unavailable')
    tokens = [_value(c) for c in text]
    counts = [0, 0, 0]
    for t in tokens:
        counts[t % 3] += 1
    axis = counts.index(max(counts))
    return encode(dict(tokens=tokens, axis=axis, axis_name=MOD3_AXIS_NAMES[axis]))


class Registry:
    """Explicit trusted callables only; tool names never resolve imports or commands."""
    def __init__(self):
        self._entries = {}
        self._lock = Lock()

    def _add(self, name, fn, builtin):
        if not re.fullmatch(r'[a-z][a-z0-9_-]{0,63}', name) or not callable(fn):
            raise ValueError('invalid tool')
        with self._lock:
            if name in self._entries:
                old, trusted = self._entries[name]
                if old is not fn or trusted != builtin:
                    raise ValueError('tool already registered')
            self._entries[name] = (fn, builtin)

    def register(self, name, fn):
        self._add(name, fn, False)

    def register_inspect(self):
        self._add('inspect', _inspect, True)

    def lookup(self, name):
        with self._lock:
            return self._entries[name]


def select_history(history, axis, limit):
    n = min(len(history), max(0, limit))
    matches = min(n, sum(m['axis'] == axis for m in history))
    remaining = {True: matches, False: n - matches}
    chosen = []
    for m in reversed(history):
        match = m['axis'] == axis
        if remaining[match]:
            chosen.append(m.copy())
            remaining[match] -= 1
            if len(chosen) == n:
                break
    return chosen[::-1]


def blocked(reason):
    return dict(route='block', reason=reason, output='', cache_hit=False)


class Runtime:
    def __init__(self, config, classifier=None, provider=None, registry=None):
        self.cfg = config
        self.classifier = classifier
        self.provider = provider
        self.registry = registry
        self._active = Lock()
        self._history = deque(maxlen=config.history_limit)
        self._cache = OrderedDict()

    def turn(self, text, tool='inspect', *, deadline=None, cancel=None):
        gate = proactive_tokenize_gated(text, self.classifier, deadline=deadline, cancel=cancel)
        ctx = GateContext(float('inf') if deadline is None else deadline, cancel, Event())
        if ctx.cancelled():
            return blocked('cancelled')
        if gate.route is Route.BLOCK:
            return blocked(gate.reason)
        if (gate.route not in (Route.VRE, Route.LLM) or gate.safety is not SafetyVerdict.ALLOW
                or gate.record is None):
            return blocked('invalid_gate')
        while not ctx.cancelled():
            if self._active.acquire(timeout=min(.02, max(0, ctx.deadline - monotonic()))):
                break
        else:
            return blocked('cancelled')
        try:
            if ctx.cancelled():
                return blocked('cancelled')
            axis = gate.record['semantic_axis']['dominant_axis']
            cacheable = hit = False
            try:
                if gate.route is Route.VRE:
                    if self.registry is None:
                        return blocked('registry_missing')
                    name = tool or 'inspect'
                    fn, builtin = self.registry.lookup(name)
                    cacheable = builtin and name == 'inspect' and self.cfg.cache_limit > 0
                    hit = cacheable and text in self._cache
                    if hit:
                        out = self._cache[text]
                    else:
                        child = GateContext(min(ctx.deadline, monotonic()+5), cancel, Event())
                        try:
                            out = fn(child, text)
                            if child.cancelled():
                                raise TimeoutError()
                        finally:
                            child._done.set()
                else:
                    if self.provider is None:
                        return blocked('provider_missing')
                    history = select_history(self._history, axis, self.cfg.context_limit)
                    out = self.provider(ctx, history, text)
                if not isinstance(out, str):
                    raise ValueError('invalid adapter output')
            except Exception:
                if ctx.cancelled():
                    return blocked('cancelled')
                return blocked('provider_error' if gate.route is Route.LLM else 'tool_error')
            if ctx.cancelled():
                return blocked('cancelled')
            if cacheable and not hit:
                if len(self._cache) == self.cfg.cache_limit:
                    self._cache.popitem(last=False)
                self._cache[text] = out
            self._history.append(dict(input=text, output=out, axis=axis))
            return dict(route=gate.route.value, reason=gate.reason, output=out, cache_hit=hit)
        finally:
            ctx._done.set()
            self._active.release()


def main():
    import argparse
    import sys
    from .phase4_http import from_env
    args = argparse.ArgumentParser(description=__doc__)
    args.add_argument('-tool', '--tool', default='inspect')
    tool = args.parse_args().tool
    try:
        cfg, classifier, provider = from_env()
    except ValueError:
        args.exit(2, 'invalid runtime configuration\n')
    registry = Registry()
    registry.register_inspect()
    runtime = Runtime(cfg, classifier, provider, registry)
    stream = sys.stdin.buffer
    while line := stream.readline(8195):
        if len(line) == 8195 and not line.endswith(b'\n'):
            while (part := stream.readline(8195)) and not part.endswith(b'\n'):
                pass
        if line.endswith(b'\n'):
            line = line[:-1].removesuffix(b'\r')
        if len(line) > 8192:
            result = {'route': 'block', 'reason': 'input_limit'}
        else:
            try:
                text = line.decode('utf-8')
            except UnicodeDecodeError:
                result = blocked('invalid_encoding')
            else:
                result = runtime.turn(text, tool)
        print(encode(result), flush=True)


if __name__ == '__main__':
    main()
