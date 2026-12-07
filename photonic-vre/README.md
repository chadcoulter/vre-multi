# Photonic VRE — Verification & Reasoning Engine

**Gematria tokenization and semantic analysis for quantum computing**

A standalone library for English gematria tokenization with mod-3 semantic axis classification, deterministic cache keys, and Q-Minsky parameter derivation.

## Features

- **English Gematria Mapping**: A=1..Z=26 with k=20, l=30, m=40, n=50, o=60, p=70, q=80, r=90, s=100, t=200, u=21, v=22, w=23, x=24, y=25, z=26
- **Mod-3 Semantic Axes**: `token % 3` → 0=Stasis, 1=Flux, 2=Synthesis
- **Deterministic Cache Keys**: Join raw tokens with `.` (e.g., `80.21.1.50.200...`)
- **Q-Minsky Parameter Derivation**: `k = tokens[0] % n_levels`, `m = tokens[1] % n_levels`
- **MCP Integration**: Optional Hermes MCP tool access for enhanced tokenization
- **Zero Dependencies**: Pure Python stdlib fallback

## Installation

```bash
pip install photonic-vre

# With MCP support (requires hermes-tools)
pip install photonic-vre[mcp]
```

## Quick Start

```python
from photonic_vre import VREGematriaInterface

vre = VREGematriaInterface(use_mcp=False)  # Use fallback

# Tokenize a concept
result = vre.tokenize("quantum Fourier transform")
print(f"Tokens: {result['tokens']}")
# [80, 21, 1, 50, 200, 21, 40, 0, 6, 60, 21, 90, 9, 5, 90, ...]

# Semantic axis classification
axis = vre.semantic_axis("quantum Fourier transform")
print(f"Dominant: {axis['dominant_axis_name']}")  # Stasis / Flux / Synthesis
print(f"Buckets: {axis['bucket_counts']}")
# {'stasis_count': 14, 'flux_count': 5, 'synthesis_count': 6}

# Deterministic cache key
cache_key = vre.cache_key("quantum Fourier transform")
print(f"Cache: {cache_key}")
# 80.21.1.50.200.21.40.0.6.60

# Q-Minsky parameters
params = vre.qminsky_params("phase estimation", n_levels=256)
print(f"k={params['k']}, m={params['m']}")
# k=6, m=8
```

## API Reference

### `VREGematriaInterface(use_mcp=True)`

Main interface class.

**Parameters:**
- `use_mcp`: Whether to use Hermes MCP tools (default: True, falls back to stdlib)

### `tokenize(text: str) -> Dict`

Tokenize text via gematria mapping.

**Returns:** `{"tokens": List[int], "reduced": List[int], "count": int}`

### `semantic_axis(text: str) -> Dict`

Compute mod-3 semantic axis classification.

**Returns:**
```python
{
    "text": str,
    "raw_tokens": List[int],
    "mod3_tokens": List[int],
    "bucket_counts": Dict[int, int],
    "dominant_axis": int,  # 0=Stasis, 1=Flux, 2=Synthesis
    "dominant_axis_name": str,
    "stasis_count": int,
    "flux_count": int,
    "synthesis_count": int
}
```

### `cache_key(text: str, prefix_length: int = 10) -> str`

Generate deterministic cache key from raw tokens.

### `qminsky_params(text: str, n_levels: int = 256) -> Dict`

Derive Q-Minsky register parameters.

**Returns:**
```python
{
    "text": str,
    "n_levels": int,
    "k": int,  # tokens[0] % n_levels
    "m": int,  # tokens[1] % n_levels
    "first_tokens": List[int]
}
```

### `proactive_tokenize(concept: str) -> Dict`

Full semantic analysis for reasoning steps.

## Gematria Mapping (Ground Truth)

```
A=1  B=2  C=3  D=4  E=5  F=6  G=7  H=8  I=9  J=10
K=20 L=30 M=40 N=50 O=60 P=70 Q=80 R=90 S=100
T=200 U=21 V=22 W=23 X=24 Y=25 Z=26
Space=0
```

## Mod-3 Semantic Axes

| Token % 3 | Axis | Meaning |
|-----------|------|---------|
| 0 | Stasis | Conserved, structural, invariant |
| 1 | Flux | Dynamic, evolving, gradient |
| 2 | Synthesis | Combinatorial, emergent, integrative |

## Requirements

- Python ≥ 3.10
- No required dependencies (stdlib only)
- Optional: `hermes-tools` for MCP support

## License

MIT License