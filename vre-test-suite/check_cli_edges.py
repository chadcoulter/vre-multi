"""Phase 4 raw-stdin regression: literal fixtures, no configured providers."""
import json
import os
import subprocess
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
CASES = [(b"", []), (b"aaaa", ["classifier_missing"]), (b"\n\n", ["classifier_missing"]*2),
         (b"\xff\naaaa\n", ["invalid_encoding", "classifier_missing"]),
         ("β".encode()*4096+b"\r\n", ["classifier_missing"]),
         (b"x"*8193+b"\n", ["input_limit"]),
         (b"x"*32770+b"\na", ["input_limit", "classifier_missing"])]

def main():
    env = {k:v for k,v in os.environ.items() if not k.startswith("HERMES_GO_")}
    bad=[]
    for name,cmd,sub in [("Go",["go","run","."],"core"),("Ruby",["ruby","bin/hermes-vre"],"vre-ruby"),("Python",[sys.executable,"-B","-m","photonic_vre.phase4"],"photonic-vre"),("Rust",["cargo","run","--locked","--quiet","--bin","hermes-vre"],"photonic-vre-rust")]:
        for i,(data,want) in enumerate(CASES):
            proc=subprocess.run(cmd,input=data,cwd=ROOT/sub,env=env,capture_output=True,timeout=180)
            got=[json.loads(line) for line in proc.stdout.splitlines()]
            if proc.returncode or [r.get("reason") for r in got]!=want or any(r.get("route")!="block" or r.get("output") or r.get("cache_hit") for r in got):
                bad.append((name,i,proc.returncode,[r.get("reason") for r in got]))
    if bad: raise SystemExit(str(bad))
    print(f"{len(CASES)} byte-stream cases passed on each of four CLIs")
if __name__=="__main__":main()
