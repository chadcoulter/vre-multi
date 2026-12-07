# VRE for Python

`photonic_vre` provides a local text representation, symbolic expressions, and a gated turn runtime. From this package directory, Python 3.10+ can import the engine without installing a host application. To select local tokenization explicitly:

```python
from photonic_vre import VREGematriaInterface

engine = VREGematriaInterface(use_mcp=False)
print(engine.tokenize("Ab")['tokens'])  # [1, 2]
```

Use `semantic_axis(text)` for the mod-3 bucket distribution, `cache_key(text)` for the legacy token-prefix key, and `qminsky_params(text, n_levels)` for register parameters. The prefix key is not unique and is not the typed formula cache key. For formulas, import AST constructors from `photonic_vre.phase1` and `equivalent` from `photonic_vre.normalize_ast`.

See the [symbolic example and repository guide](../README.md), [runtime integration](../docs/runtime.md), and [provider protocol](../docs/providers.md).
