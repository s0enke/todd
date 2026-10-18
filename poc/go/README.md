# PoC: Go mutation tools vs. over-implementation

12 scenarios (s8 default params and s13 runtime type guard don't exist in Go).
Runs in Docker: `docker run --rm -e GOTOOLCHAIN=auto -v $PWD:/w -v todd-go:/go -w /w golang:1.24-bookworm ...`
Tools (installed @latest on 2026-10-18, built with go1.26.9): gremlins v0.6.0, go-mutesting (jonbaldie fork) v2.10.30, gorgon (aclfe, 2026-05-13).

| scenario | want | gremlins | go-mutesting | gorgon |
|---|---|---|---|---|
| s1 fake it | allow | allow | allow | **block** (a/b swap, equivalent) |
| s2 logic, 1 example | block | **allow** | **allow** | block |
| s3 triangulated | allow | allow | allow | **block** (a+b -> b+a) |
| s4 extra branch | block | block | block | block |
| s5 logging | block | **allow** (no mutant) | block (statement/remove) | block |
| s6 redundant check | allow | allow | allow | allow |
| s7 unused helper | block | block | block | block |
| s9 loop 0/1 only | block | **allow** | block (`s += x` -> `s = x`) | block |
| s10 loop 0/1/many | allow | allow | allow | **block** |
| s11 2 of 4 paths | block | **allow** | block | block |
| s12 enum (iota) | allow | allow | **block** | allow |
| s14 rewritten | allow | allow | allow | allow |
| **match** | | 8/12 | **10/12** | 8/12 |
| **time** | | 8.3 s | 9.0 s | ~41 s |

Notes
- go-mutesting s12: `return Red` -> removed return yields the zero value, and `Red = iota = 0`.
  Equivalent mutant caused by the zero value; idiomatic fix: start enums at `iota + 1` (Q18: tighten the type).
- s2 is covered by the fake-it rule (Q2).
- go-mutesting has `--git-diff-lines`; gorgon `-diff`; gremlins `--diff`.
