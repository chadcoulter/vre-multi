#!/usr/bin/env python3
"""Photonic VRE Package Acceptance Gate."""

import subprocess
import sys
import tempfile
from pathlib import Path

ROOT = Path(__file__).resolve().parent
FAILURES: list[str] = []


def lastline(p: subprocess.CompletedProcess) -> str:
    text = (p.stderr or p.stdout or "").strip()
    lines = text.splitlines()
    return lines[-1] if lines else ""


def check(name: str, ok: bool, detail: str = "") -> None:
    if ok:
        print(f"  PASS  {name}")
    else:
        print(f"  FAIL  {name}" + (f"  [{detail}]" if detail else ""))
        FAILURES.append(name)


def run(args, timeout: int = 60) -> subprocess.CompletedProcess:
    return subprocess.run(
        [sys.executable, *[str(a) for a in args]],
        cwd=str(ROOT),
        capture_output=True,
        text=True,
        timeout=timeout,
    )


def compile_all() -> int:
    files = [p for p in ROOT.rglob("*.py") if "__pycache__" not in p.parts]
    bad = []
    for p in files:
        try:
            compile(p.read_text(encoding="utf-8", errors="replace"), str(p), "exec")
        except Exception as e:
            bad.append((str(p.relative_to(ROOT)), repr(e)))
    check(f"compile all Python ({len(files)} files)", not bad, str(bad[:3]))
    return len(files)


def main() -> int:
    print(f"VRE package smoke test from: {ROOT}")
    print("-" * 72)
    compile_all()

    # Test imports
    try:
        from photonic_vre import VREGematriaInterface, GEMATRIA_MAP, MOD3_AXIS_NAMES
        from photonic_vre import tokenize_fallback, mod3_axis, dominant_axis, cache_key_from_tokens
        check("package imports", True)
    except Exception as e:
        check("package imports", False, repr(e))

    # Test VRE functionality
    try:
        vre = VREGematriaInterface(use_mcp=False)

        # Tokenize
        result = vre.tokenize("quantum Fourier transform")
        check("VRE tokenize", len(result["tokens"]) == 25)

        # Semantic axis
        axis = vre.semantic_axis("quantum Fourier transform")
        check("VRE semantic_axis", axis["dominant_axis_name"] in ("Stasis", "Flux", "Synthesis"))

        # Cache key
        cache_key = vre.cache_key("quantum Fourier transform")
        check("VRE cache_key", cache_key == "80.21.1.50.200.21.40.0.6.60")

        # Q-Minsky params
        params = vre.qminsky_params("phase estimation", n_levels=256)
        check("VRE qminsky_params", params["k"] == 70 and params["m"] == 8)

        # Proactive tokenize
        proactive = vre.proactive_tokenize("quantum teleportation")
        check("VRE proactive_tokenize", "semantic_axis" in proactive)

        # Batch operations
        batch = vre.batch_tokenize(["hello", "world"])
        check("VRE batch_tokenize", len(batch) == 2)

        # Utility functions
        tokens = tokenize_fallback("hello")
        check("tokenize_fallback", len(tokens) == 5)

        mod3 = mod3_axis([1, 2, 3, 4, 5])
        check("mod3_axis", mod3 == [1, 2, 0, 1, 2])

        dom, name = dominant_axis([1, 2, 3, 4, 5])
        check("dominant_axis", dom in (0, 1, 2) and name in ("Stasis", "Flux", "Synthesis"))

        cache = cache_key_from_tokens([1, 2, 3, 4, 5])
        check("cache_key_from_tokens", cache == "1.2.3.4.5")

        # Constants
        check("GEMATRIA_MAP exists", "a" in GEMATRIA_MAP and GEMATRIA_MAP["a"] == 1)
        check("MOD3_AXIS_NAMES", MOD3_AXIS_NAMES == {0: "Stasis", 1: "Flux", 2: "Synthesis"})

    except Exception as e:
        check("VRE functionality", False, repr(e))

    print("-" * 72)
    if FAILURES:
        print(f"VRE PACKAGE SMOKE: {len(FAILURES)} CHECK(S) FAILED")
        for name in FAILURES:
            print("  -", name)
        return 1
    print("VRE PACKAGE SMOKE: ALL CHECKS PASSED")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())