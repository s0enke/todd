# Go mutation tools for todd: stay on mutago, watch go-mutants

mutago is still the best fit for todd. As of November 2026, it is the only Go mutation tool that has all three of these:
- active maintenance;
- frequent releases (MIT licence);
- the scoping todd relies on: changed lines with `--git-diff-lines`, named functions with `--match`, and stable mutant IDs that `--run-mutant-id` can re-run.

Its weak spot is the part todd already does itself. Per-test selection and the measured timeout both switch off as soon as a custom `--exec` is used, and per-test selection only ever looks inside the mutant's own package. So pass 2 and Q71 must keep picking the tests and setting the timeouts themselves, which is the work #396 is doing now.

Two young tools have a design mutago lacks. **go-mutants** and **Gorgon** compile all mutants of a package into one test binary (mutant schemata), not one build per mutant, and both write per-mutant JSON. That's the speed lever todd's slow checks point to. Neither is mature enough to switch to: go-mutants is v0.1.x from August 2026 and calls itself not production-ready, and Gorgon has no tagged releases. Both are worth one run on the Q39 corpus.

Research date 2026-11-05. 25 claims verified with three votes each: 23 confirmed, 2 refuted. Notes: `research_notes/Go mutation tools for todd/verified_findings.md`.

## How the tools meet todd's requirements

| Requirement | mutago v2.10.40 | go-mutants v0.1.2 | Gorgon (no tags) | Gremlins v0.6.0 | Ooze v0.3.1 |
| --- | --- | --- | --- | --- | --- |
| 1. JSON with per-mutant id and outcome | yes: main report with stable `id`; agentic JSON covers escaped mutants only | yes: run-report-v1, plus a lossy Stryker-schema file | yes: id, status, operator, file:line:col, killed_by; ID stability between runs undocumented | partly | no, console only |
| 2. Changed lines / named functions | `--git-diff-lines` / `--match` (undocumented but works) | not verified | `-diff` (git ref or patch) / not verified | diff-only run (v0.5.0) | no |
| 3. One mutant against chosen tests | only through a custom `--exec`, which then runs one worker | switch a mutant on with `GO_MUTANTS_ACTIVE`; picks test binaries from coverage, but only with its default command | not verified | not verified | no: one fixed command for every mutant |
| 4. Timeout from measured test time, with a floor | `--timeout-coefficient`, ignored under `--exec`; no floor | not verified | not verified | not verified | no |
| 5. `go run pkg@version`, CGO off, amd64/arm64 | yes (todd runs it today) | not verified | not verified | not verified | no: it is a library |
| 6. Equivalent mutants by AST/type, not annotations | open (see caveats) | open | open | open | no |
| 7. Speed | one build per mutant | schemata: one `go test -c` per package | schemata: one `go test -c` per ≤500 mutants | one build per mutant | one build per mutant |
| Maturity | 10 releases from 18 to 26 Oct 2026 | 3 releases, all on 2026-08-28, one author | pseudo-versions only | 0.x, a release every 1–2 years | last commit 2026-08-19 |
| Q39 corpus | 10/12 | not run | 8/12, with false blocks | 8/12 | not run |

## mutago: what changed since the pin, and the gaps

- **The pin is three patch releases behind.** v2.10.40 came out on 2026-10-26; todd pins v2.10.37. v2.10.40 does two things that matter here:
  - It prints a warning when `--exec` turns off per-test selection or the adaptive timeout. v2.10.37 drops them silently.
  - It fixes coverage flags combined with a custom command.

  Q39's rule still applies: read the diff before upgrading.
- **Exit 3 on load or type errors (since v2.10.36).** mutago now stops when a target package doesn't load, instead of dropping mutants silently. That gives todd an exit-code signal, but 3 is mutago's catch-all tool error. A failed baseline, a failed `--coverage` run, multi-module targets and a missing `--run-mutant-id` exit 3 too, so the code alone doesn't name the cause.
- **Mutant IDs** survive edits that shift lines, which Q68's last-killer cache relies on. Identical mutations are numbered in source order, so inserting an identical line above one renumbers it (confirmed 2-1). Q68 already describes the occurrence index; this confirms it as a known edge case.
- **Per-test selection stays inside the package.** `--per-test` picks a mutant's covering tests from a per-test coverage map, but only among tests in the mutant's package (and subpackages with `--test-recursive`). todd's pass 2 meets tests across the project, wherever the coverage map says they ran the line. Even without `--exec`, mutago couldn't do that.
- **The timeout todd measures has no counterpart in mutago's `--exec` mode.** There, only the fixed `--exec-timeout` applies, with no floor. Q56's known gap (no +5 s floor) stays a gap in mutago, so todd's own `unitsLimit` (#396) is the right place for it.

## The two schemata tools

**go-mutants** (github.com/P4suta/go-mutants)
- **How it builds:** it writes every compilable mutant into a throwaway snapshot of the module, compiles each package once with `go test -c`, and switches one mutant on per test process through `GO_MUTANTS_ACTIVE`.
- **Test selection:** it profiles each test binary and runs a mutant only against binaries that reach its lines. A mutant no test reaches is reported "uncovered" (counted as survived) without a run.
- **Limits:** selection works only with its default command or `go test <packages>`. Any other command turns it off and prints warning GOM7601.
- **Reports:** a native JSON report, which its docs call the authoritative one, plus a lossy Stryker-schema file. The Stryker file never emits NoCoverage, and inconclusive mutants become Ignored.
- **What it could mean for todd (inference, not verified):** if test binaries from other packages are built from the same snapshot, todd could run any test it picks with `GO_MUTANTS_ACTIVE=N`, one compile per package and no rebuild per mutant. That is exactly todd's pass-2 shape. A spike would settle it.

**Gorgon** (github.com/aclfe/gorgon)
- **How it builds:** each mutant sits behind `if activeMutantID == N`, and one `go test -c` serves a package in chunks of up to 500 mutants.
- **Scoping:** `-diff` takes a git ref or a patch file.
- **Reports:** JSON with `killed_by`, plus junit, sarif, html and textfile, chosen only through gorgon.yml.
- **Concerns:**
  - A compile failure counts as a kill by "(compiler)". todd treats a mutant that doesn't compile as skipped (Q39), so it would have to undo that mapping.
  - Whether IDs stay the same between runs is not documented.
  - Q39 measured 8/12 with false blocks in October 2026.

## The rest

- **Gremlins:** 0.x with no compatibility promise, and releases in Sep 2022, Dec 2023 and Dec 2025. Unreleased work sits on main (last commit 2026-03-30). Too slow-moving to pin and track.
- **Ooze:** ruled out. It is a library called from a build-tagged test file, so there is nothing for `go run pkg@version`. It runs one fixed command for every mutant and has no JSON, no diff scope and no per-mutant timeout.
- **avito-tech/go-mutesting (the original):** status unknown. A claim that it went inactive in late 2025 was refuted 0-3, but nothing replaced it. Q39 still lists it as not evaluated.
- **Not verified:** sivchari/gomu, emoss08/assay, danicat/selene and jh125486/turango appeared in sources but produced no checked claims.

## What to do

1. **Keep mutago.** Upgrade to v2.10.40 after reading the diff, for the `--exec` warnings and the coverage-flag fix. todd's Docker-only setup and `CGO_ENABLED=0` already work with it.
2. **Keep pass 2 and its timeouts in todd.** mutago's per-test selection can't reach other packages and doesn't run under `--exec`, so todd's coverage-map selection and `unitsLimit` aren't duplicating mutago. They fill a gap it has.
3. **Spike go-mutants on the Q39 corpus.** Check whether it can run one mutant against tests in other packages and list mutants without running them, whether it runs through `go run …@v0.1.2` with `CGO_ENABLED=0` on arm64, and what it scores against mutago's 10/12. If schemata work for todd's pass 2, they attack the rebuild-per-mutant cost that dominates long checks.
4. **Possible upstream requests to mutago** (needs your OK, since it is an external write): a per-mutant test list and a timeout floor that work alongside a custom command, or a per-test map that reaches other packages. Its maintainers ship several releases a week.

## Caveats

- Most evidence comes from each tool's own docs and READMEs. Only mutago's and Ooze's behaviour was checked against their source code.
- **Requirement 6 is unanswered for every tool:** whether any of them filters equivalent mutants from AST or type information, so that an agent can't game it with annotations. A claim that mutago uses only annotations, checksums and regexes was refuted 0-3. So mutago may filter some mutants automatically, but what it does was not established. Q73's GOMAXPROCS line and #323 (annotations an agent can add) stay as they are.
- Bus factor was not measured. go-mutants and Gorgon look like one-author projects.
- mutago ships several releases a week, so these facts age fast.

## Open questions

1. Can go-mutants or Gorgon list mutants without running them, run one mutant by stable ID against tests from other packages, scope to changed lines and named functions, and run through `go run pkg@version` with `CGO_ENABLED=0` on arm64?
2. What equivalent-mutant filtering does mutago do on its own? Do go-mutants or Gorgon filter from AST or type information?
3. Does mutago's main JSON report record every mutant's outcome (killed, survived, timeout, not compiled) under the same stable ID? todd reads report.json today, so this mostly confirms what it already relies on.
4. Would mutago accept a feature for chosen tests per mutant with a measured timeout floor without `--exec`?
