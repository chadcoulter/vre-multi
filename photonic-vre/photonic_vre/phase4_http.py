"""Direct, bounded HTTP adapters. Endpoints and credentials are deployment settings."""
import http.client
import ipaddress
import json
import os
import re
import socket
from threading import BoundedSemaphore, Event, Lock, Thread
from time import monotonic
from urllib.parse import quote, urlsplit

from .phase3 import SafetyVerdict, _SPACE
from .phase4 import Config, encode

_MAX_BODY = 1 << 20
_MAX_HEADERS = 32 << 10
_WORKERS = BoundedSemaphore(64)  # Bound even OS resolver calls that ignore timeouts.
_UNITS = {'ns': 1, 'us': 1000, 'µs': 1000, 'μs': 1000, 'ms': 10**6,
          's': 10**9, 'm': 60*10**9, 'h': 3600*10**9}
_DURATION = re.compile(r'([0-9]+(?:\.[0-9]*)?|\.[0-9]+)(ns|us|µs|μs|ms|s|m|h)')
_TOKEN = r"[!#$%&'*+.^_`|~0-9a-zA-Z-]+"
_MEDIA = re.compile(r'application/json(?:[ \t]*;[ \t]*('+_TOKEN+r')[ \t]*=[ \t]*(?:'+_TOKEN+
                    r'|"(?:[^"\\\r\n]|\\[^\r\n])*"))*[ \t]*;?', re.I)


def duration(raw):
    text = raw.removeprefix('+')
    pos = ns = 0
    while pos < len(text):
        match = _DURATION.match(text, pos)
        if not match:
            raise ValueError('invalid HERMES_GO_TIMEOUT')
        whole, _, frac = match[1].partition('.')
        # All units are integral nanoseconds; discard sub-nanosecond fractions.
        unit = _UNITS[match[2]]
        whole = whole.lstrip('0')
        if len(whole) > 12:
            raise ValueError('invalid HERMES_GO_TIMEOUT')
        digits = frac[:19]
        ns += int(whole or '0')*unit + int(digits or '0')*unit//10**len(digits)
        pos = match.end()
    if not 0 < ns <= 120*10**9:
        raise ValueError('invalid HERMES_GO_TIMEOUT')
    return ns / 10**9


def endpoint(raw):
    try:
        if re.search(r'[?#\\\x00-\x20\x7f]|%(?![0-9a-fA-F]{2})', raw):
            raise ValueError
        u = urlsplit(raw)
        if u.scheme not in ('http', 'https') or not u.hostname or u.username is not None:
            raise ValueError
        if u.scheme == 'http' and not ipaddress.ip_address(u.hostname).is_loopback:
            raise ValueError
        return u.scheme, u.hostname, u.port, quote(u.path or '/', safe="/%:@!$&'()*+,;=-._~")
    except ValueError:
        raise ValueError('invalid provider endpoint') from None


class _HeaderBudget:
    def __init__(self, fp):
        self.fp = fp
        self.remaining = _MAX_HEADERS

    def readline(self, size=-1):
        line = self.fp.readline(min(size if size >= 0 else self.remaining+1, self.remaining+1))
        self.remaining -= len(line)
        if self.remaining < 0:
            raise ValueError('response headers too large')
        return line


class _Response(http.client.HTTPResponse):
    def begin(self):
        fp = self.fp
        self.fp = _HeaderBudget(fp)
        try:
            super().begin()
        finally:
            self.fp = fp


def _single(body, field):
    def object_pairs(pairs):
        if len(pairs) != 1 or pairs[0][0] != field or type(pairs[0][1]) is not str:
            raise ValueError
        return dict(pairs)
    obj = json.loads(body.decode('utf-8'), object_pairs_hook=object_pairs)
    if type(obj) is not dict:
        raise ValueError
    # Go replaces isolated UTF-16 surrogates during JSON string decoding.
    return re.sub(r'[\ud800-\udfff]', '\ufffd', obj[field])


class _Endpoint:
    def __init__(self, url, raw, timeout):
        self.address = endpoint(url)
        self.timeout = timeout
        self._tokens = raw.split(',') if raw else ()
        if any(not re.fullmatch(r'[A-Za-z0-9._~+/\-]+=*', s) for s in self._tokens):
            raise ValueError('invalid bearer credential pool')
        self._cursor = 0
        self._lock = Lock()

    def post(self, ctx, payload, field):
        deadline = min(ctx.deadline, monotonic()+self.timeout)
        def expired():
            return monotonic() >= deadline or ctx.cancelled()
        if expired():
            raise TimeoutError
        data = encode(payload).encode()
        headers = {'Content-Type': 'application/json', 'Accept': 'application/json'}
        if self._tokens:
            with self._lock:
                headers['Authorization'] = 'Bearer '+self._tokens[self._cursor]
                self._cursor = (self._cursor+1) % len(self._tokens)
        scheme, host, port, path = self.address
        constructor = http.client.HTTPSConnection if scheme == 'https' else http.client.HTTPConnection
        done = Event()
        sock = result = None

        def request():
            nonlocal result, sock
            conn = None
            try:
                if expired():
                    return
                conn = constructor(host, port, timeout=min(5, max(.001, deadline-monotonic())))
                conn.response_class = _Response
                conn.connect()
                sock = conn.sock  # Keep a handle after HTTP/1.0 getresponse detaches it.
                if expired():
                    return
                sock.settimeout(max(.001, deadline-monotonic()))
                conn.request('POST', path, data, headers)
                with conn.getresponse() as response:
                    media = response.headers.get_all('Content-Type', [])
                    if (response.status != 200 or len(media) != 1 or not _MEDIA.fullmatch(media[0].strip())
                            or response.length is not None and response.length > _MAX_BODY):
                        return
                    length = response.length
                    body = response.read(_MAX_BODY+1)
                    if len(body) > _MAX_BODY or length is not None and length != len(body):
                        return
                    result = _single(body, field)
            except (OSError, ValueError, RecursionError, http.client.HTTPException):
                pass  # No remote messages, URLs, or credentials in diagnostics.
            finally:
                if conn is not None:
                    conn.close()
                _WORKERS.release()
                done.set()

        if not _WORKERS.acquire(blocking=False):
            raise ValueError('provider busy')
        try:
            Thread(target=request, daemon=True).start()
        except RuntimeError:
            _WORKERS.release()
            raise ValueError('provider unavailable') from None
        while not expired():
            if done.wait(min(.02, max(0, deadline-monotonic()))):
                break
        if expired():
            if sock is not None:
                try:
                    sock.shutdown(socket.SHUT_RDWR)
                except OSError:
                    pass
            raise TimeoutError
        if result is None:
            raise ValueError('invalid provider response')
        return result

    def classify(self, ctx, text):
        verdict = self.post(ctx, {'input': text}, 'verdict')
        if verdict == 'allow':
            return SafetyVerdict.ALLOW
        if verdict == 'deny':
            return SafetyVerdict.DENY
        raise ValueError('invalid provider response')

    def respond(self, ctx, history, text):
        value = self.post(ctx, {'input': text, 'history': history}, 'output')
        if not value.strip(_SPACE):
            raise ValueError('invalid provider response')
        return value


def from_env(env=None):
    env = os.environ if env is None else env
    def get(name, default=''):
        return env.get('HERMES_GO_'+name, default)
    def limit(key, default):
        raw = get(key, str(default))
        if re.fullmatch(r'\+?[0-9]+', raw):
            digits = raw.lstrip('+0')
            if 0 < len(digits) <= 5 and int(digits) <= 65536:
                return int(digits)
        raise ValueError('invalid HERMES_GO_'+key)
    cfg = Config(limit('HISTORY_LIMIT', 64), limit('CONTEXT_LIMIT', 16), limit('CACHE_LIMIT', 256),
                 get('SAFETY_URL'), get('REASONING_URL'), duration(get('TIMEOUT', '10s')))
    def make(url, pool):
        return _Endpoint(url, get(pool), cfg.timeout) if url else None
    safety = make(cfg.safety_url, 'SAFETY_TOKENS')
    reasoning = make(cfg.reasoning_url, 'REASONING_TOKENS')
    return cfg, safety.classify if safety else None, reasoning.respond if reasoning else None
