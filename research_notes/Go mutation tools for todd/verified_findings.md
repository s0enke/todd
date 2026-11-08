# Go mutation tools for todd: verified findings

Workflow run `wf_2c5b7fd6-04a`, 2026-11-05.
- Fetched: 6 search angles, 20 sources, 100 claims extracted, 25 verified with 3 adversarial votes each.
- Result: 23 confirmed, 2 refuted, merged into 10 findings.

Question: which Go mutation tools fit todd as of November 2026, and is mutago (pinned v2.10.37, chosen in Q39) still the right choice? The requirements are those in the report.

## Confirmed

**F0 [high, 3-0] mutago is maintained and releases often.**
- Licence MIT. It is the successor of the jonbaldie go-mutesting fork.
- Ten releases from v2.10.31 to v2.10.40 between 18 and 26 Oct 2026. v2.10.40 (2026-10-26) is the latest; todd pins v2.10.37.
- The jonbaldie README says the fork is superseded and will be made read-only. Its go.mod has no `// Deprecated:` and it is not archived yet.
- Bus factor not measured.
- Sources: https://github.com/quality-gates/mutago/releases, https://pkg.go.dev/github.com/jonbaldie/go-mutesting/v2

**F1 [high, 3-0] mutago scopes to changed lines and to named functions.**
- `--git-diff-lines` mutates changed lines against the merge-base of `--git-diff-base` (default origin/HEAD, falling back to master).
- `--match` works in v2.10.37 but is not in the README.
- todd already uses both (`internal/lang/golang/mutation.go:38`, `:53`; ADR 0010).
- Sources: https://quality-gates.github.io/mutago/ci/, https://quality-gates.github.io/mutago/, https://github.com/quality-gates/mutago

**F2 [medium, 3-0 / 3-0 / 2-1] mutago's JSON outputs and IDs.**
- `--logger-agentic-json` writes `mutago-agentic.json`, covering escaped mutants only: id, file, line, mutator, diff.
- `--run-mutant-id` re-runs one mutant. `--logger-summary-json` gives totals. JSON schemas are documented.
- Per the json-outputs page, the main report's per-mutant `id` is the same ID used by `--baseline` and `--run-mutant-id`.
- IDs survive line shifts but are numbered in source order among identical mutations. Inserting an identical line above one renumbers it (2-1).
- `--dry-run` counts mutants and doesn't list them; `--no-exec` writes mutant sources without a report.
- No claim that the format follows Stryker's schema.
- Sources: https://github.com/quality-gates/mutago, https://quality-gates.github.io/mutago/json-outputs/

**F3 [high, 3-0] Per-test selection and the adaptive timeout are off under a custom `--exec`.**
- `--per-test` picks covering tests per mutant, but only from the mutant's own package (plus subpackages with `--test-recursive`).
- `--timeout-coefficient` derives the timeout from an uncached baseline run.
- With `--exec`, both are ignored and only the fixed `--exec-timeout` remains.
  - In v2.10.37 they are dropped silently (engine.go:538, :986, :1012).
  - v2.10.40 prints a warning (runner.go:36, :59-62, PR #344).
- `--exec` also forces one worker (`research/one-pass-mutation-tools.md`).
- v2.10.40 fixed coverage flags combined with custom commands.
- Sources: https://github.com/quality-gates/mutago, https://github.com/quality-gates/mutago/releases

**F4 [high, 3-0] Exit 3 on load or type errors, since v2.10.36.**
- mutago stops with exit 3 when a target package has load or type errors, instead of dropping mutants silently. The check also runs under `--dry-run` and `--no-exec`.
- Exit 3 is the catch-all tool-error code. It also covers a failed baseline pre-flight, a failed `--coverage` run, targets spanning several modules and a missing `--run-mutant-id`.
- Gate failures exit 4.
- Sources: https://github.com/quality-gates/mutago/releases, https://github.com/quality-gates/mutago

**F5 [high, 3-0] go-mutants (P4suta/go-mutants) uses mutant schemata.**
- It instruments every compilable mutant once into a throwaway snapshot of the module and compiles each package once with `go test -c`.
- One mutant is switched on per test process through `GO_MUTANTS_ACTIVE`.
- It profiles each test binary and runs a mutant only against binaries that reach its lines. Unreached mutants are reported "uncovered" (counted as survived) without a run.
- Selection works only with the default command or `go test <packages>`. Any other command turns it off and prints warning GOM7601.
- v0.1.0 to v0.1.2 were all published on 2026-08-28. It appears to have one author, its Releases page is empty, and the README says it is not production-ready.
- Source: https://pkg.go.dev/github.com/P4suta/go-mutants

**F6 [high, 3-0] go-mutants writes Stryker-schema output.**
- A native run-report-v1 JSON (`run --json`, checked with `report validate`), which the docs call "the authoritative ledger".
- A one-way, lossy Stryker mutation-testing-report-schema file at `reports/mutation/mutation.json`. The mapping:
  - killed → Killed
  - survived, including uncovered → Survived
  - timed_out → Timeout
  - inconclusive and not_run → Ignored
  - errored → RuntimeError
- It never emits NoCoverage, and CompileError comes only from rejected rows.
- Source: https://pkg.go.dev/github.com/P4suta/go-mutants

**F7 [high, 3-0] Gorgon (aclfe/gorgon) also uses schemata.**
- Each mutant sits behind `if activeMutantID == N`, and one `go test -c` serves a package, in chunks of up to 500 mutants.
- `-diff` takes a git ref or a patch file.
- Its JSON has a summary plus per-mutant id, status, operator, file, line, column and killed_by. It also writes textfile, html, junit and sarif, chosen through `outputs:` in gorgon.yml, not a flag.
- No tagged releases, only pseudo-versions (README says v0.6, May 2026).
- Compile failures count as kills by "(compiler)". Whether IDs stay the same between runs is not documented.
- todd's Oct 2026 corpus: 8/12 (Q39).
- Source: https://pkg.go.dev/github.com/aclfe/gorgon

**F8 [medium, 3-0 / 2-1] Gremlins is a weak fit for a pinned integration.**
- Still 0.x with no compatibility promise; only the current minor gets patches.
- Releases: v0.4.0 (Sep 2022), v0.5.0 (Dec 2023: diff-only run, type statistics), v0.6.0 (2025-12-06: `--output-statuses/-S`, `--exclude-files/-E`).
- main last moved 2026-03-30, adding mutation-diff output that hasn't been released.
- todd corpus: 8/12 (Q39).
- Source: https://github.com/go-gremlins/gremlins

**F9 [high, 3-0] Ooze doesn't fit.**
- It is a library you call from a build-tagged `mutation_test.go` (`ooze.Release(t)`), so there is no main package for `go run pkg@version`.
- It runs one fixed test command for every mutant, and filtering its subtests with `-run` panics.
- No per-mutant timeout, no diff or function scope, and no JSON (console and verbose reporters only).
- Latest tag v0.3.1; last commit 2026-08-19.
- Source: https://github.com/gtramontina/ooze

## Refuted (0-3)

These stay open rather than settled the other way:
- "mutago filters equivalent mutants only through user-supplied checksums, annotations and regexes, with no AST or type-based filtering." Refuted, so mutago may filter some mutants automatically, but what it does was not established.
- "avito-tech/go-mutesting has been inactive since late 2025." Refuted; its status is unknown.

## Not covered

- Requirement 6 (filtering equivalent mutants by AST or type information) for any tool.
- go-mutate, other go-mutesting forks, and research prototypes from 2024–2026. Seen in sources but not verified: sivchari/gomu, emoss08/assay, danicat/selene, jh125486/turango.
- Requirement 5 (`go run pkg@version`, CGO_ENABLED=0, linux amd64 and arm64) for go-mutants and Gorgon.
- Bus factor for every tool.
- No corpus run for go-mutants or Gorgon.
