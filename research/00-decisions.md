# todd – design decisions so far

todd: a Go CLI that enforces strict TDD on AI coding agents **deterministically** (no LLM judge).
Hooks ship as a Claude Code plugin that calls the CLI.

| # | Topic | Decision |
|---|-------|----------|
| - | Targets | PHP (PHPUnit/Pest + Infection), TS (Vitest/Jest + Stryker) |
| - | Dev env | Docker for building/testing todd itself |
| Q1 | Triangulation | Mutation testing + "fake it first" |
| Q2 | Fake it | First green of a **new function** must be `return <literal>` |
| Q3 | Seeing changes | PreToolUse gate + snapshot diff |
| Q4 | Test results | todd runs tests itself, parses JUnit XML |
| Q5 | When tests run | After every tool call that changed a code file |
| Q6 | Test vs prod files | Coverage + JUnit XML; path defaults as fallback |
| Q7 | Red step | 1 new or 1 changed test, must fail, max 1 assertion, max 1 data row; changed test may not lose assertions |
| Q8 | Violations | Layered: pre-deny Edit/Write (shadow copy), Bash allowlist, post snapshot diff + auto-revert, Stop check; protected config files |
| Q9 | todd's own tests | Kata step scenarios + cheat scenarios in CI; live Claude runs as manual benchmark |
| Q10 | Refactor | Prod refactor (tests frozen) and test refactor (prod frozen), separate steps |
| Q11 | Phase | Agent declares it (`todd phase red|green|refactor`) |
| Q12 | Cross-check | Declared phase must match diff; `todd revert [n]` to earlier verified snapshots |
| Q13 | Red | Real red only: an assertion failure in a test that ran. Errors (syntax, import, missing symbol, crash, interrupted, zero tests) are not red |
| Q14 | Scaffold | Allowed in red to reach an assertion failure. Scaffold = zero mutants (mutation tool in shadow copy, red test excluded), except a lone `return <literal>` or `throw` body. Green gate mutation-scans all prod lines since last green |
| - | Styles | Outside-in TDD (parked outer test, Q15 open) and walking skeleton (Q16 open) must be supported |
| - | Later | Characterisation tests mode |

See also: probity-history.md, tdd-guard-history.md
