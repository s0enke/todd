# PoC: does mutation testing find over-implementation?

Run: `npm ci && npx stryker run stryker.notypes.json && node verdict.mjs`
(with TS checker: `stryker.types.json`). Verdict: any Survived/NoCoverage mutant = block.

Result (Stryker 9.0.1, Vitest 3.2.4): **10/14 match**, same with and without the TypeScript checker.

| scenario | want | got | note |
|---|---|---|---|
| s1 fake it | allow | allow | |
| s2 early logic, 1 example | block | **allow** | `+` only mutates to `-`; needs fake-it rule (Q2) |
| s3 triangulated | allow | allow | |
| s4 extra branch | block | block | |
| s5 logging | block | block | |
| s6 equivalent mutant | allow | **block** | `n > 0 ? xs[0] : undefined` is redundant code |
| s7 unused helper | block | block | NoCoverage |
| s8 default param | block | block | |
| s9 loop, tests for 0 and 1 items | block | **allow** | loop never runs twice; mutation can't see it |
| s10 loop, 0/1/many | allow | allow | |
| s11 two ifs, 2 of 4 paths tested | block | **allow** | branch-complete, path-incomplete |
| s12 exhaustive switch on union type | allow | allow | type forbids other values, no test needed |
| s13 runtime guard the type forbids | block | block | |
| s14 s6 rewritten as `xs[0]` | allow | allow | equivalent mutant gone |

TS checker: 14 of 61 mutants became CompileError (were Killed before). No verdict changed; it saves test runs.
