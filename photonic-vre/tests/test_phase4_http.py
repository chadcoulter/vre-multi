import json
import threading
import time
import unittest
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

from photonic_vre.phase3 import GateContext, SafetyVerdict


class ProviderTests(unittest.TestCase):
    def setUp(self):
        from photonic_vre.phase4_http import from_env
        self.calls = []
        self.reply = (200, 'application/json; charset=UTF-8', b'{"verdict":"allow"}')
        fixture = self
        class Handler(BaseHTTPRequestHandler):
            def log_message(self, *args): pass
            def do_POST(self):
                fixture.calls.append((self.path, self.headers.get('Authorization'),
                                      json.loads(self.rfile.read(int(self.headers['Content-Length'])))))
                code, mime, raw = fixture.reply
                self.send_response(code)
                self.send_header('Content-Type', mime)
                self.send_header('Location', '/redirect-target')
                self.end_headers()
                try:
                    if raw is None:
                        for byte in b'{"verdict":"allow"}':
                            self.wfile.write(bytes([byte])); time.sleep(.02)
                    else:
                        self.wfile.write(raw)
                except OSError: pass
        srv = ThreadingHTTPServer(('127.0.0.1', 0), Handler)
        threading.Thread(target=srv.serve_forever, kwargs={'poll_interval': .01}, daemon=True).start()
        self.addCleanup(srv.server_close); self.addCleanup(srv.shutdown)
        url = f'http://127.0.0.1:{srv.server_port}'
        self.cfg, self.cl, self.provider = from_env(dict(HERMES_GO_SAFETY_URL=url+'/s',
            HERMES_GO_REASONING_URL=url+'/r', HERMES_GO_SAFETY_TOKENS='aa,bb',
            HERMES_GO_REASONING_TOKENS='cc', HERMES_GO_TIMEOUT='0.1s50ms'))
        self.ctx = GateContext(time.monotonic()+10, None, threading.Event())

    def test_wire_rotation_and_history(self):
        for _ in range(2): self.assertIs(self.cl(self.ctx, 'a'), SafetyVerdict.ALLOW)
        self.reply = (200, 'application/json', b'{"output":" ok "}')
        history = [dict(input='a',output='old',axis=1)]
        self.assertEqual(self.provider(self.ctx, history, 'b'), ' ok ')
        self.assertEqual(self.calls, [('/s', 'Bearer aa', {'input':'a'}),
            ('/s', 'Bearer bb', {'input':'a'}), ('/r', 'Bearer cc', {'input':'b','history':history})])

    def test_malformed_and_redirect(self):
        for raw in [b'{"verdict":"allow","verdict":"allow"}', b'{"Verdict":"allow"}',
                    b'{"verdict":"allow","extra":0}', b'{"verdict":"allow"}{}',
                    b'{"verdict":"ALLOW"}', b'[["verdict","allow"]]', b'{"verdict":"\xff"}',
                    b' '*(1<<20)+b'{"verdict":"allow"}']:
            self.reply = (200, 'application/json', raw)
            with self.assertRaises(ValueError): self.cl(self.ctx, 'bad')
        for code, mime in [(200,'text/plain'), (200, 'application/json;bad'), (307,'application/json')]:
            self.reply = (code, mime, b'{"verdict":"allow"}')
            with self.assertRaises(ValueError): self.cl(self.ctx,'bad')
        self.assertFalse(any(c[0]=='/redirect-target' for c in self.calls))
        self.reply = (200,'application/json', b'{"output":"  "}')
        with self.assertRaises(ValueError): self.provider(self.ctx, [], 'x')

    def test_absolute_timeout_over_drip_response(self):
        self.reply = (200, 'application/json', None)
        start = time.monotonic()
        with self.assertRaises(TimeoutError): self.cl(self.ctx, 'slow')
        self.assertLess(time.monotonic()-start, .35)
