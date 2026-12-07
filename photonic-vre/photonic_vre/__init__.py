"""
VRE (Verification & Reasoning Engine) Gematria Interface
=========================================================

Provides gematria tokenization and semantic analysis via MCP tools
with a robust stdlib fallback implementation.

English Gematria Mapping (ground truth):
  A=1..Z=26 with k=20, l=30, m=40, n=50, o=60, p=70, q=80, r=90, s=100, t=200
  u=21, v=22, w=23, x=24, y=25, z=26, space=0

Mod-3 Semantic Axes:
  token % 3 → 0=Stasis, 1=Flux, 2=Synthesis
"""

import json
import math
import hashlib
import hmac
import unicodedata
from dataclasses import dataclass
from typing import Dict, List, Optional, Any, Tuple
from datetime import datetime
from collections import Counter

# Try to import hermes_tools for VRE MCP access
try:
    from hermes_tools import tool_call
    VRE_MCP_AVAILABLE = True
except ImportError:
    VRE_MCP_AVAILABLE = False

# ──────────────────────────────────────────────────────────────────────────────
# ENGLISH GEMATRIA MAPPING (Ground Truth)
# ──────────────────────────────────────────────────────────────────────────────

GEMATRIA_MAP = {
    'a': 1, 'b': 2, 'c': 3, 'd': 4, 'e': 5, 'f': 6, 'g': 7, 'h': 8, 'i': 9, 'j': 10,
    'k': 20, 'l': 30, 'm': 40, 'n': 50, 'o': 60, 'p': 70, 'q': 80, 'r': 90, 's': 100,
    't': 200, 'u': 21, 'v': 22, 'w': 23, 'x': 24, 'y': 25, 'z': 26,
    ' ': 0, '\n': 0, '\t': 0
}

MOD3_AXIS_NAMES = {
    0: "Stasis",
    1: "Flux", 
    2: "Synthesis"
}


# ──────────────────────────────────────────────────────────────────────────────
# P0 SECURE FOUNDATION
# ──────────────────────────────────────────────────────────────────────────────

def normalize_input(text: str) -> str:
    """
    Normalize input: NFC normalization + strip control chars (keep \\n, \\t).
    """
    # NFC normalization
    normalized = unicodedata.normalize('NFC', text)
    # Strip control characters except newline and tab
    result = []
    for ch in normalized:
        if ch == '\n' or ch == '\t':
            result.append(ch)
        elif not unicodedata.category(ch).startswith('C'):  # Not a control char
            result.append(ch)
    return ''.join(result)


def splitmix64(seed: int) -> int:
    """
    SplitMix64 pseudo-random number generator.
    Returns next 64-bit value in sequence.
    """
    z = (seed + 0x9e3779b97f4a7c15) & 0xFFFFFFFFFFFFFFFF
    z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9 & 0xFFFFFFFFFFFFFFFF
    z = (z ^ (z >> 27)) * 0x94d049bb133111eb & 0xFFFFFFFFFFFFFFFF
    z = z ^ (z >> 31)
    return z


def hmac_cache_key(tokens: List[int], secret: bytes) -> str:
    """
    Generate HMAC-BLAKE2b cache key from FULL token sequence.
    Returns hex-encoded HMAC.
    """
    # Serialize tokens as big-endian u32
    data = b''.join(t.to_bytes(4, 'big') for t in tokens)
    # HMAC-BLAKE2b
    mac = hmac.new(secret, data, hashlib.blake2b)
    return mac.hexdigest()


def qminsky_params_full(tokens: List[int], n_levels: int = 256) -> Tuple[int, int]:
    """
    Q-Minsky parameters using SplitMix64 over ALL tokens (not just first 2).
    k = first 32 bits of splitmix64(seed) % n_levels
    m = second 32 bits of splitmix64(seed) % n_levels
    where seed = sum of all tokens
    """
    if not tokens:
        return 0, 1 % n_levels
    
    # Seed from all tokens
    seed = sum(tokens) & 0xFFFFFFFFFFFFFFFF
    
    # First SplitMix64 output
    rng1 = splitmix64(seed)
    k = rng1 % n_levels
    
    # Second SplitMix64 output
    rng2 = splitmix64(seed + 1)
    m = rng2 % n_levels
    
    return k, m


# ──────────────────────────────────────────────────────────────────────────────
# ENGLISH GEMATRIA MAPPING (Ground Truth)
# ──────────────────────────────────────────────────────────────────────────────

class VREGematriaInterface:
    """
    Interface to VRE gematria MCP tools.
    English gematria mapping: A=1..Z=26 (k=20,l=30,m=40,n=50,o=60,p=70,q=80,r=90,s=100,t=200,u=21,v=22,w=23,x=24,y=25,z=26)
    Mod-3 axes: token % 3 → 0=Stasis, 1=Flux, 2=Synthesis
    """

    def __init__(self, use_mcp: bool = True):
        self.use_mcp = use_mcp and VRE_MCP_AVAILABLE
        self._token_cache: Dict[str, Dict] = {}

    # ──────────────────────────────────────────────────────────────────────────
    # MCP Tool Wrappers
    # ──────────────────────────────────────────────────────────────────────────

    def _call_mcp(self, tool_name: str, arguments: Dict) -> Optional[Dict]:
        """Call an MCP tool with error handling."""
        if not self.use_mcp:
            return None
        try:
            result = tool_call(calls=[{
                "name": f"mcp__reasoning__{tool_name}",
                "arguments": arguments
            }])
            if result and result[0].get("ok", True):
                data = result[0].get("result", {})
                if isinstance(data, str):
                    data = json.loads(data)
                return data
        except Exception as e:
            print(f"VRE MCP {tool_name} failed: {e}")
        return None

    # ──────────────────────────────────────────────────────────────────────────
    # Tokenization (Core)
    # ──────────────────────────────────────────────────────────────────────────

    def tokenize(self, text: str) -> Dict:
        """
        Tokenize text via VRE MCP gematria_tokenize.
        Returns: {tokens: List[int], reduced: List[int], count: int}
        """
        if text in self._token_cache:
            return self._token_cache[text]

        mcp_result = self._call_mcp("gematria_tokenize", {"text": text})
        if mcp_result:
            self._token_cache[text] = mcp_result
            return mcp_result

        # Fallback
        return self._fallback_tokenize(text)

    def _fallback_tokenize(self, text: str) -> Dict:
        """English gematria fallback (A=1..Z=26 with k=20,l=30,m=40,n=50,o=60,p=70,q=80,r=90,s=100,t=200,u=21,v=22,w=23,x=24,y=25,z=26)"""
        tokens = []
        reduced = []
        for val in tokenize_fallback(text):
            tokens.append(val)
            reduced.append(val % 5)  # base-6 mod-5 buckets
        return {"tokens": tokens, "reduced": reduced, "count": len(tokens)}

    # ──────────────────────────────────────────────────────────────────────────
    # Transformer & Verification
    # ──────────────────────────────────────────────────────────────────────────

    def transform(self, text: str, num_heads: int = 4, num_layers: int = 2, embedding_dim: int = 64) -> Dict:
        """Full transformer via VRE MCP gematria_transform."""
        mcp_result = self._call_mcp("gematria_transform", {
            "text": text,
            "num_heads": num_heads,
            "num_layers": num_layers,
            "embedding_dim": embedding_dim
        })
        return mcp_result or {"error": "MCP not available", "text": text}

    def verify(self, text: str) -> Dict:
        """Bijective verification via VRE MCP gematria_verify (uses Hebrew fallback map)."""
        mcp_result = self._call_mcp("gematria_verify", {"text": text})
        return mcp_result or {"error": "MCP not available", "text": text}

    def math_solve(self, problem: str, domain: str) -> Dict:
        """Math oracle via VRE MCP math_solve (27 domains)."""
        mcp_result = self._call_mcp("math_solve", {"problem": problem, "domain": domain})
        return mcp_result or {"error": "MCP not available", "problem": problem, "domain": domain}

    # ──────────────────────────────────────────────────────────────────────────
    # Semantic Analysis
    # ──────────────────────────────────────────────────────────────────────────

    def semantic_axis(self, text: str) -> Dict:
        """
        Compute mod-3 semantic axis classification for a concept.
        Returns: dominant_axis (0=Stasis, 1=Flux, 2=Synthesis), bucket_counts, raw_tokens, mod3_tokens
        """
        token_result = self.tokenize(text)
        raw_tokens = token_result["tokens"]
        mod3 = [t % 3 for t in raw_tokens]

        counts = Counter(mod3)
        if counts:
            dominant = max(counts, key=lambda axis: (counts[axis], -axis))
        else:
            dominant = 0

        return {
            "text": text,
            "raw_tokens": raw_tokens,
            "mod3_tokens": mod3,
            "bucket_counts": dict(counts),
            "dominant_axis": dominant,
            "dominant_axis_name": MOD3_AXIS_NAMES[dominant],
            "stasis_count": counts.get(0, 0),
            "flux_count": counts.get(1, 0),
            "synthesis_count": counts.get(2, 0)
        }

    def cache_key(self, text: str, prefix_length: int = 10) -> str:
        """Generate deterministic cache key from raw tokens (join with '.')."""
        token_result = self.tokenize(text)
        raw = token_result["tokens"]
        prefix = raw[:prefix_length]
        return ".".join(str(t) for t in prefix)

    def qminsky_params(self, text: str, n_levels: int = 256) -> Dict:
        """
        Derive Q-Minsky parameters from gematria tokens.
        k = tokens[0] % n_levels (cinc increment)
        m = tokens[1] % n_levels (prep state)
        """
        token_result = self.tokenize(text)
        raw = token_result["tokens"]
        k = raw[0] % n_levels if raw else 0
        m = raw[1] % n_levels if len(raw) > 1 else 1
        return {
            "text": text,
            "n_levels": n_levels,
            "k": k,
            "m": m,
            "first_tokens": raw[:5]
        }

    def qminsky_params_full(self, text: str, n_levels: int = 256) -> Dict:
        """
        Q-Minsky parameters using SplitMix64 over ALL tokens (not just first 2).
        k = first 32 bits of splitmix64(seed) % n_levels
        m = second 32 bits of splitmix64(seed) % n_levels
        where seed = sum of all tokens
        """
        token_result = self.tokenize(text)
        raw = token_result["tokens"]
        k, m = qminsky_params_full(raw, n_levels)
        return {
            "text": text,
            "n_levels": n_levels,
            "k": k,
            "m": m,
            "first_tokens": raw[:5]
        }

    def normalize_input(self, text: str) -> str:
        """
        Normalize input: NFC normalization + strip control chars (keep \\n, \\t).
        """
        return normalize_input(text)

    def hmac_cache_key(self, text: str, secret: bytes) -> str:
        """
        Generate HMAC-BLAKE2b cache key from FULL token sequence.
        """
        token_result = self.tokenize(text)
        return hmac_cache_key(token_result["tokens"], secret)

    def proactive_tokenize(self, concept: str) -> Dict:
        """
        Proactive reasoning tokenization (required at each reasoning step).
        Returns full semantic analysis for caching and axis classification.
        """
        axis = self.semantic_axis(concept)
        cache_key = self.cache_key(concept)
        qm_params = self.qminsky_params(concept)

        return {
            "concept": concept,
            "timestamp": datetime.now().isoformat(),
            "semantic_axis": axis,
            "cache_key": cache_key,
            "qminsky_params": qm_params,
            "provenance": "VRE_MCP" if self.use_mcp else "FALLBACK"
        }

    # ──────────────────────────────────────────────────────────────────────────
    # Batch Operations
    # ──────────────────────────────────────────────────────────────────────────

    def batch_tokenize(self, texts: List[str]) -> List[Dict]:
        """Tokenize multiple texts efficiently."""
        return [self.tokenize(t) for t in texts]

    def batch_semantic_axis(self, texts: List[str]) -> List[Dict]:
        """Compute semantic axes for multiple texts."""
        return [self.semantic_axis(t) for t in texts]

    def batch_proactive_tokenize(self, concepts: List[str]) -> List[Dict]:
        """Proactive tokenize multiple concepts."""
        return [self.proactive_tokenize(c) for c in concepts]


# ──────────────────────────────────────────────────────────────────────────────
# DATA CLASSES FOR SEMANTIC ANALYSIS
# ──────────────────────────────────────────────────────────────────────────────

@dataclass
class SemanticAnalysis:
    """Structured semantic analysis result."""
    concept: str
    raw_tokens: List[int]
    mod3_tokens: List[int]
    dominant_axis: int
    dominant_axis_name: str
    bucket_counts: Dict[int, int]
    cache_key: str
    qminsky_params: Dict
    timestamp: str
    provenance: str

    @classmethod
    def from_proactive(cls, proactive: Dict) -> "SemanticAnalysis":
        axis = proactive["semantic_axis"]
        return cls(
            concept=proactive["concept"],
            raw_tokens=axis["raw_tokens"],
            mod3_tokens=axis["mod3_tokens"],
            dominant_axis=axis["dominant_axis"],
            dominant_axis_name=axis["dominant_axis_name"],
            bucket_counts=axis["bucket_counts"],
            cache_key=proactive["cache_key"],
            qminsky_params=proactive["qminsky_params"],
            timestamp=proactive["timestamp"],
            provenance=proactive["provenance"]
        )


# ──────────────────────────────────────────────────────────────────────────────
# UTILITY FUNCTIONS
# ──────────────────────────────────────────────────────────────────────────────

def tokenize_fallback(text: str) -> List[int]:
    """Quick standalone fallback tokenization."""
    return [GEMATRIA_MAP.get(ch.lower(), 0) if ch.isascii() else 0 for ch in text]

def mod3_axis(tokens: List[int]) -> List[int]:
    """Compute mod-3 axis for token list."""
    return [t % 3 for t in tokens]

def dominant_axis(tokens: List[int]) -> Tuple[int, str]:
    """Get dominant mod-3 axis from tokens."""
    mod3 = [t % 3 for t in tokens]
    counts = Counter(mod3)
    if counts:
        dom = max(counts, key=lambda axis: (counts[axis], -axis))
        return dom, MOD3_AXIS_NAMES[dom]
    return 0, "Stasis"

def cache_key_from_tokens(tokens: List[int], prefix_length: int = 10) -> str:
    """Generate cache key from token list."""
    return ".".join(str(t) for t in tokens[:prefix_length])


# ──────────────────────────────────────────────────────────────────────────────
# EXPORTS
# ──────────────────────────────────────────────────────────────────────────────

from .phase3 import (Confidence, GateContext, GateResult, Inspection, ParseCoverage,
                     Route, SafetyClassifier, SafetyVerdict, inspect_formula,
                     parse_with_coverage, proactive_tokenize_gated)

__all__ = [
    "Confidence", "GateContext", "GateResult", "Inspection", "ParseCoverage",
    "Route", "SafetyClassifier", "SafetyVerdict", "inspect_formula",
    "parse_with_coverage", "proactive_tokenize_gated",
    "VREGematriaInterface",
    "GEMATRIA_MAP",
    "MOD3_AXIS_NAMES",
    "SemanticAnalysis",
    "tokenize_fallback",
    "mod3_axis", 
    "dominant_axis",
    "cache_key_from_tokens",
    "normalize_input",
    "hmac_cache_key",
    "qminsky_params_full",
    "splitmix64",
]