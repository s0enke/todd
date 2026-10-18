# PoC: does mutation testing find over-implementation?

Run: `npm ci && npx stryker run && node verdict.mjs`
Verdict per scenario: any Survived/NoCoverage mutant = block.

Result (Stryker 9.0.1, Vitest 3.2.4): 6/8 match.

| scenario | want | got | note |
|---|---|---|---|
| s1 fake it | allow | allow | |
| s2 early logic, 1 example | block | **allow** | Stryker mutates `+` only to `-`; `2-2=0` is killed. Needs the fake-it rule (Q2) |
| s3 triangulated | allow | allow | |
| s4 extra branch | block | block | |
| s5 logging | block | block | |
| s6 equivalent mutant | allow | **block** | `n > 0` -> `n >= 0` and `true` are equivalent (false block, Q18) |
| s7 unused helper | block | block | NoCoverage |
| s8 default param | block | block | |
