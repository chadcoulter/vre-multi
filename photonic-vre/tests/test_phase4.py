import unittest


class RuntimeTests(unittest.TestCase):
    def test_inspect_fifo_and_denied_repeat(self):
        from photonic_vre.phase4 import Config, Runtime, Registry, SafetyVerdict
        calls = []
        def classifier(ctx, text):
            calls.append(text)
            return SafetyVerdict.DENY if len(calls) == 4 else SafetyVerdict.ALLOW
        registry = Registry()
        registry.register_inspect()
        rt = Runtime(Config(cache_limit=2), classifier, None, registry)
        inputs = ['aaaa', 'bbbb', 'aaaa', 'aaaa', 'cccc', 'aaaa']
        rows = [rt.turn(text) for text in inputs]
        self.assertEqual(calls, inputs)
        self.assertEqual(rows[0]['output'], '{"tokens":[1,1,1,1],"axis":1,"axis_name":"Flux"}')
        self.assertEqual([r['cache_hit'] for r in rows], [False, False, True, False, False, False])
        self.assertEqual(rows[3], dict(route='block', reason='safety_denied', output='', cache_hit=False))

    def test_cli_byte_boundaries_and_recovery(self):
        import os, json, subprocess, sys
        env = {k:v for k,v in os.environ.items() if not k.startswith('HERMES_GO_')}
        proc = subprocess.run([sys.executable, '-B', '-m', 'photonic_vre.phase4', '-tool=inspect'],
            input=b'\n'+b'a'*8192+b'\r\n'+('é'*4097).encode()+b'\n'+b'x'*50000+b'\nlast',
            env=env, capture_output=True, check=True)
        rows = [json.loads(line) for line in proc.stdout.splitlines()]
        self.assertEqual([r['reason'] for r in rows], ['classifier_missing']*2 + ['input_limit']*2 + ['classifier_missing'])
        self.assertEqual(set(rows[2]), {'reason', 'route'})
