"""Compare live JSONL CLIs against Go, including their HTTP effects (loopback only)."""
import argparse
import json
import os
from pathlib import Path
import subprocess
import threading
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

ROOT = Path(__file__).resolve().parents[1]
TURNS = ["aaaa", "aaaa", "aaaa", "a", "bbbb", "cccc", "aaaa", "x" * 8193, "a or b", "error", "last"]

def exercise(command, cwd):
    requests = []
    class Handler(BaseHTTPRequestHandler):
        def log_message(self, format: str, *args: object) -> None: pass
        def do_POST(self):
            body = json.loads(self.rfile.read(int(self.headers['Content-Length'])))
            requests.append((self.path, body))
            if self.path == '/reason':
                reply = {'output': 'fixture response'}
            elif self.path == '/safety':
                reply = {'verdict': 'deny' if len(requests) == 3 else 'allow'}
                if body['input'] == 'error': reply = {'verdict': 'allow', 'unexpected': True}
            else:
                self.send_error(404); return
            raw = json.dumps(reply).encode(); self.send_response(200)
            self.send_header('Content-Type','application/json'); self.send_header('Content-Length',str(len(raw)))
            self.end_headers(); self.wfile.write(raw)
    with ThreadingHTTPServer(('127.0.0.1',0), Handler) as server:
        t = threading.Thread(target=server.serve_forever, daemon=True); t.start()
        url = f'http://127.0.0.1:{server.server_port}'
        env = {k:v for k,v in os.environ.items() if not k.startswith('HERMES_GO_')}
        env.update(HERMES_GO_SAFETY_URL=url+'/safety', HERMES_GO_REASONING_URL=url+'/reason', HERMES_GO_CACHE_LIMIT='2', HERMES_GO_HISTORY_LIMIT='3', HERMES_GO_CONTEXT_LIMIT='2')
        try:
            output = subprocess.run(command, cwd=cwd, env=env, input='\n'.join(TURNS)+'\n', capture_output=True, text=True, check=True, timeout=90).stdout
        finally:
            server.shutdown(); t.join()
    return [json.loads(line) for line in output.splitlines()], requests

def main():
    ap = argparse.ArgumentParser(); ap.add_argument('--rust-bin',type=Path); ap.add_argument('--go-only',action='store_true'); args = ap.parse_args()
    expected = exercise(['go','run','.'], ROOT/'core'); rows, reqs = expected
    assert len(rows)==len(TURNS) and rows[1]['cache_hit'] and rows[2]['reason']=='safety_denied' and rows[3]['route']=='llm' and not rows[6]['cache_hit'] and rows[7]['reason']=='input_limit' and rows[9]['reason']=='classifier_error'
    assert [b['input'] for path,b in reqs if path=='/safety']==[v for v in TURNS if len(v.encode())<=8192]
    print(f'Go: {len(rows)} turns, {len(reqs)} provider requests')
    if args.go_only: return
    import sys
    variants = [('Python',[sys.executable,'-B','-m','photonic_vre.phase4'],'photonic-vre'),('Ruby',['ruby','bin/hermes-vre'],'vre-ruby'),('Rust',[str(args.rust_bin.resolve())] if args.rust_bin else ['cargo','run','--quiet','--locked','--bin','hermes-vre'],'photonic-vre-rust')]
    for name,cmd,cwd in variants:
        actual = exercise(cmd,ROOT/cwd)
        for kind,got,want in zip(('turn','HTTP request'),actual,expected):
            assert len(got)==len(want),(name,kind,len(got),len(want))
            for i,(a,b) in enumerate(zip(got,want)):
                assert a==b,(name,kind,i,a,b)
        print(f'{name}: matched Go turns and request bodies, including history')

if __name__=='__main__': main()
