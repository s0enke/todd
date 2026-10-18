# PoC: Python mutation tools vs. over-implementation

Same 14 scenarios as `poc/mutation` (TS). Verdict: any survived / "no tests" mutant = block.
Run: `python3 -m venv .venv && .venv/bin/pip install pytest==9.1.1 mutmut==3.8.0 cosmic-ray==8.7.0`,
then `.venv/bin/mutmut run && .venv/bin/python verdict_mutmut.py` and
`.venv/bin/cosmic-ray init cosmic-ray.toml session.sqlite && .venv/bin/cosmic-ray exec cosmic-ray.toml session.sqlite && .venv/bin/python verdict_cosmic.py`.

| scenario | want | mutmut 3.8.0 | cosmic-ray 8.7.0 | Stryker (TS) |
|---|---|---|---|---|
| s1 fake it | allow | allow | allow | allow |
| s2 logic, 1 example | block | **allow** | block (`+`->`*`, `**`) | **allow** |
| s3 triangulated | allow | allow | allow | allow |
| s4 extra branch | block | block | block | block |
| s5 logging | block | block | **allow** | block |
| s6 redundant check | allow | allow | **block** | **block** |
| s7 unused helper | block | block | block | block |
| s8 default param | block | block | **allow** (0 mutants) | block |
| s9 loop 0/1 only | block | block (`s += x` -> `s = x`) | **allow** | **allow** |
| s10 loop 0/1/many | allow | allow | allow | allow |
| s11 2 of 4 paths | block | block (`r += 1` -> `r = 1`) | **allow** | **allow** |
| s12 exhaustive Literal | allow | allow | **block** (`==` -> `>=`, `is`) | allow |
| s13 type guard | block | block | **allow** | block |
| s14 rewritten | allow | allow | **block** | allow |
| **match** | | **13/14** | 6/14 | 10/14 |
| **time (all)** | | **1.6 s** (56 mutants) | 34.8 s (148 mutants) | 25.9 s |

Notes
- mutmut's `+=` -> `=` mutator closes the loop (s9) and path (s11) gaps without an extra rule.
- s2 is covered by the fake-it rule (Q2) for both.
- mutmut reports per function, not per line; todd maps mutants to lines via `mutmut show`.
