# todd plan

Design: `research/00-decisions.md`. Each milestone ends green in Docker (`make test`).
Scenario tests (kata steps + cheat cases, Q9) grow with every milestone: a scenario is a
sequence of (tree change, expected verdict).

| # | Milestone | Verify |
|---|-----------|--------|
| M0 | Go module, `make test` in golang container, CI | `make test` green locally and in CI |
| M1 | Core: tree snapshot + hash, diff before/after (files, lines), test vs prod classification (`*_test.go`) | unit tests on fixture trees |
| M2 | Go runner: `go test -json` -> per-test pass / fail / build error ("amber"); red = assertion failure only (Q13) | fixture packages: pass, fail, compile error, panic, zero tests |
| M3 | Hook entry `todd hook pre|post|stop`: Claude JSON in, empty (allow) or deny JSON out, fail closed (Q22). Rule: prod edit only if BEFORE tree is red. Edit/Write applied in a shadow copy | golden hook payloads |
| M4 | Test-step rules via `go/ast`: 1 new/changed test, 1 assertion, 1 table row, no lost assertions, no `t.Skip` (Q7, R4) | scenario tests |
| M5 | Mutation: go-mutesting on changed lines; fake-it for new funcs in green (Q2, Q30); scaffold = 0 mutants (Q14) | PoC scenarios s1-s14 as tests |
| M6 | R3 vs HEAD + checkpoints: next red, Stop/SubagentStop, `todd check` (pre-commit, CI); R1 green-at-once only for legacy lines; 3 blocked Stops -> human (Q33, Q35) | extract-class scenarios |
| M7 | Bypass: PostToolUse snapshot diff, revert, `bash_write_prefixes` (Q23) | cheat scenarios (sed -i, tee, git checkout) |
| M8 | Claude plugin (hooks.json, tdd-cycle subagent), debug JSONL log, `todd config`, auto-detect (Q28, Q29, Q34) | install plugin in a temp project, run a kata with Claude |
| M9 | **Dogfood**: todd guards its own repo | every later commit passes `todd check` |
| M10 | Linter gate (golangci-lint), `todd refactor` via gopls, deny hints (Q29, Q40) | scenarios |
| M11 | Python adapter: pytest JUnit, mutmut, rope, ruff, mypy (Q36) | PoC scenarios in Python |

Note: for Go, AST rules use the standard library `go/ast` instead of ast-grep (no extra
dependency, same determinism). ast-grep stays the plan for Python/PHP/TS.
