# todd – design decisions so far

todd: a Go CLI that enforces strict TDD **deterministically** (no LLM judge). First harness: AI coding agents; IDEs (#35), git hooks and CI later.
Hooks ship as a Claude Code plugin that calls the CLI.

| # | Topic | Decision |
|---|-------|----------|
| - | Targets | Go first, then Python (pytest + mutmut, mypy/pyright, ruff); later PHP (PHPUnit/Pest + Infection), TS (Vitest/Jest + Stryker) |
| - | Dev env | Docker for building/testing todd itself |
| Q1 | Triangulation | Mutation testing ("fake it first" dropped, see Q2) |
| Q2 | Fake it | ~~First green of a new function must be `return <literal>`~~ dropped 2026-10-19 (#6 closed): mutation is the gate, Obvious Implementation is allowed. Hardcoding test values: open rule R6 (independent oracle) |
| Q3 | Seeing changes | PreToolUse gate + snapshot diff |
| Q4 | Test results | todd runs tests itself, parses JUnit XML (default; Go parses `go test -json`, Q44) |
| Q5 | When tests run | After every tool call that changed a code file |
| Q6 | Test vs prod files | Coverage + JUnit XML; path defaults as fallback |
| Q7 | Red step | 1 new or 1 changed test, must fail, max 1 assertion, max 1 data row; changed test may not lose assertions |
| Q8 | Violations | Layered: pre-deny Edit/Write (shadow copy), post snapshot diff + auto-revert to the pre-call snapshot, Stop check; protected config files |
| Q9 | todd's own tests | Kata step scenarios + cheat scenarios in CI; live Claude runs as manual benchmark |
| Q10 | Refactor | Prod refactor (tests frozen) and test refactor (prod frozen), separate steps |
| Q11 | Phase | ~~Agent declares it~~ superseded by Q24: phase inferred from before-tree result + diff |
| Q12 | Cross-check / revert | ~~declared phase + `todd revert`~~ superseded by Q24: no declaration; undo = git or edit back |
| Q13 | Red | Real red only: an assertion failure in a test that ran. Errors (syntax, import, missing symbol, crash, interrupted, zero tests) are not red (amber). A test expecting an error/exception/panic that does not happen fails on its own check: red. Unscaffolded amber may unlock scaffolding (#41) |
| Q14 | Scaffold | Allowed in red to reach an assertion failure. Scaffold = zero mutants (mutation tool in shadow copy, red test excluded), except a lone `return <literal>` or `throw` body. Green gate mutation-scans all prod lines since last green |
| Q17 | Core rules | R1 test change ends red (assertion) or green-at-once with test-only diff + kills >= 1 mutant in lines UNCHANGED vs git HEAD (legacy only); R2 scaffold = zero mutants (except lone return-literal/throw); R3 green gate: prod lines changed vs git HEAD covered, 0 survivors (when: see Q33); R4 tests never lose assertions, no skip/only; R5 max 1 outer test may stay red, marked by path (e.g. tests/acceptance/**). Covers inner TDD, outside-in, walking skeleton, characterisation of legacy code. No legacy-debt baseline for now |
| Q18 | Surviving/equivalent mutants | Agent must fix: sharpen test, tighten type (mutant -> CompileError via TS checker / PHPStan), or refactor first. No `todd accept` (PoC: rewrite removed the only equivalent mutant; revisit if benchmarks show unfixable cases) |
| Q19 | Loops | A new/changed loop must run >= 2 times in at least one test (per-test coverage counters), else block "loop not demanded by a test". No path coverage |
| Q20 | Human-only | Everything human-only lives in `todd.yaml` (on/off, rules, exceptions), write-protected for the agent; human edits it in the editor. Stuck agent: undo via git or hand over to human |
| Q21 | Time targets | Tests after each change < 5 s (affected test file), mutation on red->green < 30 s (changed lines). Targets only, never block on time. Measured: vitest 1 file 1.7 s, stryker 1 file 11.9 s (+TS checker 17.6 s) |
| - | Red evidence | todd runs tests itself in PostToolUse, PreToolUse prod edit allowed only if the BEFORE tree is RED (assertion); results cached by tree hash |
| Q22 | todd failures | Fail closed: DENY with an actionable message; off switch for now `/plugin disable todd@todd` (plugin users) or `disableAllHooks` (Q42, Q48), later `enabled: false` in todd.yaml |
| Q23 | Bash & other tools | No Bash allowlist or parser (command filtering = Claude Code permissions). File-system based: after every tool call, snapshot diff of code files. A code change made by a non-write tool (Bash, MCP...) = bypass -> revert + "use Edit/Write"; exceptions = command prefixes in todd.yaml (e.g. formatters) |
| - | Principle | Core checks must not depend on the harness: they work on file-system snapshots only. Harness adapters (Claude plugin, later Codex/Copilot, git hook/CI) add triggers, pre-checks and bypass attribution |
| Q25 | First trigger | Claude Code plugin first. Core stays harness-agnostic: `todd check <dir> <file>` with the new content on stdin, one file per call; the Claude hook is a shim around it (#61). Whole-tree `todd check <before> <after>` deferred until git hooks, CI or watch need it; later: `todd watch` (fsnotify), git gate (pre-commit/CI), maybe promotion model or FUSE |
| Q24 | State | Stateless: every check = f(before tree, after tree). Only a deletable test-result cache keyed by tree hash, and a per-call snapshot (PreToolUse -> PostToolUse) for bypass detection. Concurrent sessions need no locks |
| Q26 | Logging / "arid" code | No arid exceptions: logging etc. is mutated like any code and needs a test (unlike Google's arid nodes) |
| Q27 | Mutants per line | All mutants on changed lines (deterministic; no sampling) |
| Q30 | Fake-it scope | Fake-it (Q2) only when the BEFORE tree is red; new functions in refactor (extract method/class) are fine |
| Q31 | Test + prod in one refactor | Agent: micro steps only (expand/contract, one side per step). Refactoring tools (e.g. Rector, Phpactor, ts-morph scripts) may change both in one step: allowed via `bash_write_prefixes`, checked green -> green + R3 |
| Q33 | When R3 runs | Not per tool call. Checkpoints: start of each new red (test edit while tree is green), Stop/SubagentStop, git pre-commit, CI. Mid-cycle multi-file steps (extract class) work; unused leftovers caught at the next checkpoint |
| Q35 | Stuck on R3 | Stop blocked with fix hint; after 3 blocked Stops in a row, allow stop with "R3 still failing, human needed". Counter lives in the deletable cache (losing it only means extra blocks). Pre-commit/CI still reject |
| Q34 | Subagents | Stop and SubagentStop treated the same; plugin ships an optional "tdd-cycle" subagent. Parallel subagents only with worktrees |
| Q29 | V1 extras | Debug JSONL log + linter gate: at the start of the next red (same checkpoint as R3), block while the auto-detected linter (PHPStan / PHP-CS-Fixer / ESLint) reports new issues in lines changed vs HEAD |
| Q36 | Python mutation tool | mutmut 3.8 (PoC: 13/14 scenarios, 1.6 s) over cosmic-ray (6/14, 34.8 s). See poc/python/README.md |
| Q37 | Loop rule for Python | Not needed: mutmut's `+=` -> `=` mutator catches loops run < 2 times (s9). Q19 stays for TS/PHP later |
| Q38 | Language order | **Go first** (todd builds todd as early as possible), then Python. Go mutation tool decided by PoC (poc/go) |
| Q28 | Config | Auto-detect everything (pyproject.toml/composer.json/package.json/go.mod -> runner, mutation tool, type checker, linter, test/outer paths, protected files). `todd.yaml` optional, overrides only (enabled, bash_write_prefixes, ...). `todd config` prints what was detected |
| - | Dev env | Docker available (user in docker group); build/test todd in golang/python containers |
| Q39 | Go mutation tool | go-mutesting (jonbaldie fork, `--git-diff-lines`): 10/12, 9.0 s. gremlins 8/12, gorgon 8/12 + false blocks. See poc/go/README.md |
| Q40 | Refactoring tools | todd wraps deterministic tools: `todd refactor rename|extract-method|extract-variable|inline|move-method|extract-file` (Go: gopls; Python: rope). Tool-made changes may touch test + prod together. On deny, diff-based hints suggest the matching `todd refactor` op (rename, extract, move patterns) or micro steps |
| Q41 | Exec prefix | Docker / docker compose are first class: one prefix (`TODD_EXEC`, e.g. `docker compose run --rm -T go`) in front of every command todd runs (tests, later mutation, coverage, linters). Run via `/bin/sh -c` from the project root; tools get root-relative paths, so the container's working dir must be the project root. Optional host/container path mapping comes with the first tool that reports absolute paths |
| Q42 | Config source | Env vars now (`TODD_EXEC`, `TODD_TEST_TIMEOUT`), read in one place into one config object; `todd.yaml` plugs in behind it with Q28 (incl. write protection, Q20) |
| Q43 | Language adapter | Built-in interface, one package per language (classify file, manifest, test command, parse result). No runtime plugins |
| Q44 | Go test output | `go test -json` on stdout (no JUnit, no file path through the container). Test2json framing: printed `--- FAIL:` / fake JSON lines stay plain output, cannot forge red |
| Q45 | Project root / gating | Nearest manifest (`go.mod`) above the edited file, never the session cwd. Only production code is gated; test files pass (rules later); other files and files outside any project pass through |
| Q46 | Hung test command | Watchdog: own process group, SIGTERM at test timeout + 10 s, SIGKILL 3 s later, deny "amber (timeout)". Stays below the 600 s hook timeout. A killed `docker compose run` client can leave its container running |
| Q47 | Test command failed | Non-zero exit with empty stdout = no tests ran: deny "test command failed (exit N): <stderr tail>" with a TODD_EXEC/Docker hint |
| Q48 | Dogfood | The todd repo uses project hooks in committed `.claude/settings.json` (identical to the plugin's hooks.json, checked by a test; no marketplace, so changes apply live) with `TODD_EXEC=docker compose -p todd-shadow run --rm -T go` (fixed project name: shadow copies share one network, #59). Off switch for maintainers: `disableAllHooks` in settings.local.json. Guard = binary from `main` (`make install` after each merge). False blocks -> issue labelled `false-block` |
| Q49 | Deterministic sources | Golden rule: grep/regex/string matching on tool output is the last resort. Prefer exit codes, structured output, error codes, AST/type info. Text matching only with the maintainer's OK, recorded as debt. Debt today: Go adapter detects panic/timeout via `panic: ` output prefixes |
| Q50 | Unscaffolded | A kind of amber: the tests are amber only because production code does not fit the test yet (declaration missing or with another signature, missing method, missing in-module package). Test edits ending unscaffolded are allowed; while unscaffolded, production edits are scaffold steps that must end red or still unscaffolded, never green. All other amber keeps blocking (#41) |
| Q51 | Unscaffolded detection | Stdlib-only Go helper embedded in todd, written into the shadow copy and run with `go run` through the exec prefix, only after a failed test build (`FailedBuild` in `go test -json`). Per type error: the identifier at the error position, in a test file, that a scope lookup cannot resolve = missing declaration. Parse errors = syntax error, rest = type error. No compiler message text (#43) |
| Q52 | Test edits | Checked in a shadow copy of the project root (Edit, Write, MultiEdit; old string missing / not unique = deny). Allowed only if the tests end red or unscaffolded (Q50). Green -> green test edits stay denied until #12 (no refactor loophole) |
| Q53 | Scenario corpus | One language-neutral catalogue of scenarios (steps with verdict, cause, result after, optional pending ticket) and per language YAML base trees, fixtures and opt-outs under `testdata/corpus`; a Go test runs each scenario in a temp git repo through `todd check` and `todd result`, in parallel, filterable by language/family/scenario (`make corpus RUN=...`). Pending step: mismatch passes, match fails; the tree follows the expected verdict. YAML is test-only. ADRs [0001](../docs/adr/0001-corpus-is-data.md), [0002](../docs/adr/0002-cause-codes-lead-deny-reasons.md), [0003](../docs/adr/0003-verdicts-only-in-the-catalogue.md) (#48, #52) |
| Q54 | Cause codes | Every deny reason starts with a cause code, then `: ` and the prose; tests and tools compare the code exactly, never the prose. Fixed, language-neutral list: `green` (prod edit, no failing test), `test-passes` (test edit ends green), `scaffold-passes` (scaffold on an unscaffolded tree ends green, #44), `amber/panic`, `amber/timeout`, `amber/zero-tests`, `amber/syntax-error`, `amber/type-error`, `amber/compile-error` (build failure not analysed), `edit-not-applicable` (old string missing / not unique), `todd-error` (hook input, toolchain, exec prefix). Adapters return the amber part as a code. Extended as rules arrive (#50) |
| Q55 | Scaffold edits | A production edit on an unscaffolded tree is a scaffold: applied in a shadow copy, allowed (cause `unscaffolded`) if the tests end red or still unscaffolded, denied `scaffold-passes` if green, denied `amber/<cause>` if plain amber. Production edits are now always judged in a shadow copy with the amber analysis, and the Claude shim passes production content on (#44) |
| - | Static analysis | Switch `static_analysis: on|off` (Stryker typescript-checker, Infection --static-analysis-tool=phpstan) |
| - | PoC | poc/mutation: 10/14 scenarios; gaps: 1-example logic (s2, covered by fake-it), loops 0/1 (s9), paths (s11) |

See also: probity-history.md, tdd-guard-history.md
