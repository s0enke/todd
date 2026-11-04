# Modularity Review

**Scope**: the whole todd codebase (`cmd/todd`, `internal/*`, the root package's plumbing, e2e and corpus tests). It re-reads the eight candidates of the architecture review of the same day (`architecture-review-20261104-2015.html`) with the Balanced Coupling model.
**Date**: 2026-11-04

## Executive Summary

todd is a deterministic TDD guard. A Claude Code hook sends every edit to `internal/check`. `check` runs the affected tests, the coverage map and mutation testing through a language adapter behind the exec prefix, and `internal/judge` turns the results into a verdict. The production package graph is healthy. Every package depends on the shared model in `internal/lang`, only `cmd/todd` knows the concrete adapters, and `judge` holds no Go or PHP knowledge. Modularity needs attention in one place: knowledge that crosses the seam between `check` and the language adapters, and between todd's tests and both. The most important finding is that the run budget (runner timeout, watchdog, grace, deadline) is [functional coupling](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/) split across that seam. `check` assumes how the adapter's runner and the exec prefix behave, and nothing in the interface says so. It is the most [volatile](https://coupling.dev/posts/dimensions-of-coupling/volatility/) knowledge in the codebase, and it broke two edits today (#396). It also explains most of the guard's slowness. In one 74-min check, 62% of the tool time went to mutant runs whose limit came from a timing run that had itself timed out ([What explains the slowness](#what-explains-the-slowness)). Most of the architecture review's "Strong" candidates sit inside `check.go`. There, strength is high and distance is low, so by the [balance rule](https://coupling.dev/posts/core-concepts/balance/) they are cohesion work, not coupling problems.

Assumptions (the team is confirmed; the rest are not):
- One maintainer (confirmed), so there is no team boundary inside the codebase, and [distance](https://coupling.dev/posts/dimensions-of-coupling/distance/) comes from code structure alone. One repo, one binary. Parallel AI sessions are not a team boundary, but they act like contributors with little working memory.
- **[Core subdomain](https://coupling.dev/posts/dimensions-of-coupling/volatility/)**, the part that is todd's reason to exist and changes most: the verdict rules, the gates, mutation-based test strength and affected-test selection.
- **Supporting**, needed but not distinctive: the stores, shadow copies and the hook shim.
- **Generic**, solved problems: running and parsing `go test`, mutago, Codeception and Infection.
- Timeout policy is treated as core, because a timeout counts as *detected* and so decides verdicts.

## Coupling Overview

| Integration | [Strength](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/) | [Distance](https://coupling.dev/posts/dimensions-of-coupling/distance/) | [Volatility](https://coupling.dev/posts/dimensions-of-coupling/volatility/) | [Balanced?](https://coupling.dev/posts/core-concepts/balance/) |
| ----------- | ----------------------------------------------------------------------------------- | ----------------------------------------------------------------------- | --------------------------------------------------------------------------- | -------------------------------------------------------------- |
| `check` → language adapter + exec prefix: run budget | [Functional](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/), implicit | High (package seam, then a separate process behind the exec prefix) | High (core) | **No** |
| Plumbing tests → Go adapter's mutago argv | [Intrusive](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/) | High (root package tests → `internal/lang/golang`, through shell scripts) | High | **No** |
| `check`, `covcache`, adapters → "which package owns this file" | [Functional](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/), duplicated | Medium (two packages, two adapters) | High (more languages, PHP per-edit next) | **No** |
| `check` → language adapter: argv + report-file protocol | [Functional](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/) | Medium (package seam) | High | **No** |
| e2e / plumbing tests → catalogue verdicts | [Functional](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/), duplicated | High (Go tests ↔ YAML catalogue) | High | **No** |
| `check` → `covcache`: map-of-HEAD lifecycle | [Functional](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/) | Medium (package seam) | Medium | Partly (minor) |
| `judge`, `covcache`, `outcomes`, `cycle`, `parsing` → `lang` model | [Model](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/) | Medium | High | Yes: the model stays language-neutral |
| `check` → `outcomes` (`Run.Key`) | [Contract](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/) | Medium | Medium | Yes |
| `cmd/todd` → `check` (`Check` → `Verdict`) | [Contract](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/) | Medium | Medium | Yes |
| `cmd/todd` → `golang.Go` (type assertion, `main.go:76`) | [Model](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/) (concrete type) | Medium | Low until per-edit PHP (#276) | Tolerable |
| Inside `check.go`: `caught` / `timedLimit` / `unitsLimit`, pass 2 vs Q71 runners, `Config` | [Functional](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/) | Low (one file) | High | Yes ([high cohesion](https://coupling.dev/posts/core-concepts/balance/)), with a cognitive-load cost |

## Issue: The run budget is split across the language adapter seam

**Integration**: `internal/check` → language adapter (`internal/lang/golang`, `internal/lang/php`) → exec prefix
**Severity**: Critical

### Knowledge Leakage

A run has two stops. The test runner stops itself at the string `check` passes into `TestCommand`, `UnitsCommand` or `NamedTestsCommand`. The watchdog in `run` (`check.go:1477`) kills the process at `testTimeout` plus `watchdogGrace`, capped by the check's deadline. `check` relies on three facts the `lang.Language` interface never states:

- The runner obeys the string. Go writes it into `go test -timeout`; PHP ignores it (`php.go:78`, `84`, `106`: `func (p PHP) UnitsCommand(_ string, …)`).
- Time spent before the runner starts (building, the exec prefix, `docker compose run`) counts only against the watchdog.
- The string is a Go duration. `run` parses it with `time.ParseDuration`.

That is [connascence](https://coupling.dev/posts/related-topics/connascence/) of meaning and timing across a package seam and a process seam. The rule itself, "twice the measured run plus 10 s", is also written out three times: in `caught` (`check.go:1218`), `timedLimit` (`:472`) and `unitsLimit` (`:1375`). Each copy moves a different timeout. `caught` and `timedLimit` rewrite `testTimeout`, which moves both stops. `unitsLimit` sets only `unitTimeout`, which moves the runner.

### Complexity Impact

A developer changing a budget has to hold all of this at once:

- which of the two stops their derivation moves;
- whether the hang they care about happens inside the runner or before it;
- whether the language adapter enforces the string at all;
- how the grace and the deadline cap combine;
- that a stored outcome must never carry a timeout (Q74).

That is beyond 4±1 units of working memory. The outcome is learned only after the change, which is [complexity](https://coupling.dev/posts/core-concepts/complexity/) in the Cynefin sense. Today pass 2 moved to `unitsLimit`, and `TestPass2HangingMutantStopsAtItsTestsTime` failed. Its hang sits in the exec prefix (`sleep 600` before `exec "$@"`), and only the watchdog stops that kind of hang. Nothing in `unitsLimit` or `UnitsCommand` warned about it.

### Cascading Changes

- **#335 → #349 → #390 → #396 (two weeks):** each changed how pass 2 or Q71 derive limits. Each touched `check` and a plumbing test, and #396 also touched the Go units helper (`Unit.Elapsed`).
- **What comes next:** the research in `reports/Load informed test timeouts.md` (rerun a timed-out mutant to confirm it, record CPU time, cap parallelism) changes the same knowledge again.
- **PHP per-edit (#283–#287):** every PHP runner then needs its own way to honour a limit. Today that knowledge lives in `check`'s assumptions, not in the adapter.

### Recommended Improvement

Make the budget explicit on both sides of the seam:

1. **One run-budget module inside `check`** (the architecture review's candidate 1). It owns the factor, the constant, the grace, the deadline cap and the refusal past the deadline. Callers ask by purpose (plain run, a mutant on these units, mutation tool) and get a consistent pair of runner and watchdog limits. That keeps the [high cohesion](https://coupling.dev/posts/core-concepts/balance/) inside `check` and removes the three copies of the rule.
2. **A typed limit in the adapter's interface**, a `time.Duration` instead of a string. The interface's comment should say whether the runner enforces it. PHP's answer is "no", so `check` knows to rely on the watchdog. This turns implicit functional coupling into [contract coupling](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/) at the package seam.

Trade-off: one more small type in `lang`, plus an adapter method or field. That cost is worth it because this knowledge changes most and breaks loudest. Moving the budget to another package would only add [distance](https://coupling.dev/posts/dimensions-of-coupling/distance/); it should stay in `check`.

## Issue: Plumbing tests match the Go adapter's argv

**Integration**: root package tests (`plumbing_test.go`) → `internal/lang/golang` (mutago command lines)
**Severity**: Significant

### Knowledge Leakage

Eleven exec-prefix scripts in `plumbing_test.go` choose what to fake by matching the argv string the Go adapter builds. For example (`plumbing_test.go:185`):

```
case "$*" in *mutago*--match=*) exec sleep 60 ;; *mutago*--git-diff-lines*) ;; *mutago*) exec sleep 60 ;; esac
```

Other scripts grep the shadow copy's `calc.go` to tell whether a mutant is in place. The flag names, their order and whether a run uses diff mode are private details of `golang.Go.Mutation`, `DiffMutation` and `MutantList`, and of `cycle.diffing`. This is [intrusive coupling](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/): the adapter's authors can't see these consumers from the adapter's code.

### Complexity Impact

A refactor of the Go adapter's command line is a pure implementation change with green unit tests. Plumbing tests then fail, or worse keep passing for the wrong reason: a pattern no longer matches, the real tool runs, and the test still turns green. Telling the two apart means reading shell `case` patterns next to Go argv builders in another package.

### Cascading Changes

- **ADR 0010 (2026-11-03):** the switch to `--git-diff-lines` meant plumbing scripts had to learn a second pattern (`*mutago*--git-diff-lines*`).
- **A mutago upgrade or a flag rename** cascades into every script.
- **A second Go mutation tool, or Infection for PHP per-edit**, needs a new set of scripts.

These tests are also the slowest to run under the guard, so each cascade is expensive.

### Recommended Improvement

Lower the strength at the seam the tests use. Two options:

- **(a) An exec port with two [adapters](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/):** the real prefix runner, and an in-memory fake that answers by purpose ("mutation run of package X, changed lines only"). This is the architecture review's candidate 3, and with a fake it has two adapters, so the seam is real.
- **(b) A typed command identity** returned next to argv, which tests and the outcome cache key on instead of the argv string.

Keep one or two plumbing tests with a real prefix for the wiring. Trade-off: (a) changes the adapter interface (see the protocol issue below) and is the larger change; (b) is smaller but leaves the run protocol with the caller.

## Issue: "Which package owns this file" is decided in three places

**Integration**: `internal/check` (`weakened`, `ranTargets`) ↔ `internal/covcache` (`packageOf`, `newPackage`) ↔ language adapters
**Severity**: Significant

### Knowledge Leakage

The meaning of `lang.Unit.Package` and `CoverageMap.Packages` depends on the language:

- **Go:** an import path that maps to a directory.
- **PHP:** a test class that maps to a file (#285, #286).

Three callers reimplement the lookup:

- `weakened` matches the directory only (`check.go:808`: `dir == filepath.ToSlash(filepath.Dir(file))`).
- `ranTargets` matches the directory or the file (`check.go:1134`, the #285 fix).
- `covcache.packageOf` walks up the path and knows "a PHP test class" (`covcache.go:375`).

On top of that, `covcache.newPackage` computes a Go import path. This is [duplicated functional coupling](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/): one rule, three implementations, and the adapters that define the rule own none of them.

### Complexity Impact

A fix lands in the copy the developer happens to be looking at. #285 fixed `ranTargets` and left `weakened` with the directory rule, so a PHP checkpoint can still find the wrong test class or none there (a latent bug, found in this review). The outcome of a change to the rule can't be known without finding every copy.

### Cascading Changes

Every new language, and per-edit PHP (#283–#287), changes what "package" means. With three copies in two packages, each such change is a hunt plus a guarded edit in each place.

### Recommended Improvement

Let the language adapter answer "which package owns this file, and what is a new file's package". That is one method on `lang.Language`, which already has two adapters, so the seam is real. `check` and `covcache` call it and stop doing `path.Dir` arithmetic. Pair it with the architecture review's candidate 4 (one test-edit diff module in `check`), so that `weakened`, `ranTargets`, `covered` and `oldTestsKept` share one implementation. Trade-off: one more method on an already wide interface. That is acceptable, because the method replaces knowledge every caller needs anyway: [contract](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/) instead of duplicated functional coupling. Fix the latent `weakened` bug first, as its own red test.

## Issue: The language adapter hands out argv; `check` owns the run protocol

**Integration**: `internal/check` (+ `cycle.diffing`, `parsing.Wrap`) → `lang.Language`
**Severity**: Significant

### Knowledge Leakage

Most adapter methods return a command, not a result: `Mutation`, `MutantList`, `DiffMutation`, `Coverage` and `TestCommand` return argv and a report file name. Every caller then repeats the same protocol:

1. clear the report;
2. run behind the exec prefix;
3. read the report;
4. classify a tool failure;
5. pair the matching parser (`Parse` together with `UnitResults` on the same stdout, `ParseMutation` or `ParseSurvivors`).

`check.go:576-615`, `703-739`, `1037-1098` and `1254-1322` each do this. Three decorators exist only to swap which argv `Mutation` returns: `listing` (`check.go:1189`), `cycle.diffing` and `parsing.Wrap`. Because they embed `lang.Language`, they drop optional interfaces (`Vendored`, `Parser`, `Fingerprinter`), and `parsing.go:26-37` has to re-wrap `Vendored` by hand. The interface has 22 methods plus 4 optional interfaces, and `lang.go` changed 22 times since 2026-10-20.

### Complexity Impact

Using the adapter correctly means knowing:
- the pairing rules;
- the report-file lifecycle;
- which decorator is in play;
- which optional interfaces survive the wrapping.

None of that is in the method signatures. The [model](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/) the adapters share is small. What makes this functional coupling is the ordering they all depend on.

### Cascading Changes

Adding diff-mode mutation (ADR 0010) needed a new decorator and changes in `check`. Adding `Vendored` (#287) needed a special case in `parsing`. PHP per-edit means filling the methods PHP lacks and keeping every caller's protocol right for a second adapter.

### Recommended Improvement

Deepen the adapter so it runs and returns typed results through an exec port: a test run, a mutation run with a scope, and a coverage run. The adapter keeps its report files, formats and flags inside. It still hands out a stable command identity for `outcomes`. This is the architecture review's candidate 3, and it also removes the intrusive test coupling above. Trade-off: it is the largest change in this review and touches both adapters. Do it incrementally, one run kind at a time, starting with mutation. ADR 0010 already says Infection has the same flags.

## Issue: Hook and plumbing tests re-assert the catalogue's verdicts

**Integration**: `e2e_test.go`, `plumbing_test.go` → `testdata/corpus/catalogue.yaml` (expected verdicts) and `check.Check`
**Severity**: Significant

### Knowledge Leakage

ADR 0003 puts expected verdicts in the catalogue only. Yet the e2e hook tests assert specific verdicts and causes through the real pipeline: `refactor-breaks-tests`, red, `amber/panic`, and `TestTestEdit`'s test-weakened, red and amber cases (`e2e_test.go:207-370`). `hookPre` calls `check.Check` directly, so a hook test can't run without the real tools. `cmd/todd/main_test.go` has to force a deny with `TODD_DEADLINE=soon`. The plumbing helper `todd(…)` marshals the verdict to JSON, and 58 call sites unmarshal it back into `struct{ Verdict, Cause, Reason string }`. The same expectations live in two places ([duplicated functional coupling](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/)) at high [distance](https://coupling.dev/posts/dimensions-of-coupling/distance/): Go tests and YAML data.

### Complexity Impact

A rule change that updates the catalogue still fails e2e tests that pinned the old cause, so the developer edits verdicts in two formats. Because these tests run the whole pipeline, they are also the expensive end of [lifecycle coupling](https://coupling.dev/posts/dimensions-of-coupling/distance/): under the guard, changes to `check` re-run them.

### Cascading Changes

Every change to a cause or a gate (ADR 0008, 0009 and Q72 all renamed or merged causes) cascades into the catalogue and into the e2e assertions.

### Recommended Improvement

Have the hook take the check as a parameter (the architecture review's candidate 7). Hook tests then cover payload → file + content and verdict → hook JSON with a fake check, verdict cases stay in the corpus, and one or two smoke runs go through the binary. Have the `todd(…)` helper return `judge.Verdict`. With a fake, the hook's seam has two adapters, so it is real, not hypothetical. Trade-off: e2e loses some coverage of "real verdict through the real hook". The corpus and the smoke runs keep it, and the change matches the project rule "unit over scenario tests".

## What explains the slowness

These numbers come from the metrics log of the out-of-band check of a #376 cut, a test-only edit to `plumbing_test.go` (`m376-2.jsonl`, 2026-11-04 morning). The check took **74 min** of wall time and **504 min** of tool time across parallel runs. A second check (`m376-3.jsonl`, 56 min, deny `test-weakened`) shows the same pattern. All of it is pass-2 mutant runs. Two coupling findings above explain most of that time:

| Where the tool time went (m376-2) | Runs | Tool time | Share |
| --- | --- | --- | --- |
| Timing runs of 5 test sets (200–302 tests each) that **timed out at the plain 15 min** | 5 | 76 min | 15% |
| Mutant runs of those 5 sets, limit **≈ 31 min** (2 × the timed-out run + 10 s) | 9 | 239 min | 47% |
| Mutant runs that timed out at their derived limit (2m40s–2m44s, ~67 tests each) | 36 | 107 min | 21% |
| Everything else (mutago, the coverage map, other runs) | — | 82 min | 16% |

1. **The run budget ([Critical issue](#issue-the-run-budget-is-split-across-the-language-adapter-seam)).** `timedLimit` throws away whether its timing run timed out (`_, _, _ = unitsResult(...)`) and keeps only the elapsed time. A set too large to finish in 15 min under pass-2 load therefore gets a 31-min limit for every mutant. Matching runs by test set shows it: one 301-test set timed out at 924 s, and its four mutant runs then took 1811 s, 1811 s, 1814 s and 1239 s. That is **62% of the check's tool time from 5 sets**. Its root cause is the implicit budget knowledge this review flags: no single module holds both "how long did the baseline take" and "did it finish". #396 replaces the timing run with coverage-map times, which removes this path. The baseline then comes from the map's per-unit runs.
2. **The test surface ([verdict issue](#issue-hook-and-plumbing-tests-re-assert-the-catalogues-verdicts)), as [runtime coupling](https://coupling.dev/posts/dimensions-of-coupling/distance/).** The plumbing, e2e and corpus tests all run `check.Check` end to end, so a line on the pipeline's main path is covered by 200–300 of todd's slowest tests. Pass 2 runs every test that covered a mutant's line, so each such mutant costs one run of a 300-test set. Tests at deeper interfaces (the run budget, the mutant-run module, the adapter behind a fake exec port) would cover and detect the same mutants in seconds. Pass 2 runs the last detecting unit first (#230), so a fast detecting test also shortens every later check.
3. **Mutants that hang todd's own tests.** 36 runs used their whole 2m40s–2m44s limit. They are likely mutants of `check`'s own timing code: watchdog arithmetic, deadline caps, the slot channel. This is a hypothesis; the metrics log doesn't record which mutant each run held. Load-induced false timeouts are the other candidate (`reports/Load informed test timeouts.md`).

Not measured: whether `go test -failfast` and stopping the package loop at the first failing package would cut the detected runs. A mutant run only needs one failing unit, but the killer store needs the first failing one.

## How this reads the architecture review

- **Candidate 1, the run budget:** keep it, as one half of the Critical issue. The other half is the typed limit at the adapter seam.
- **Candidates 2 and 6, one mutant-run module and splitting `Config`:** strength is high and distance is low, inside one file, so the coupling is balanced. Do them for cognitive load (`check.go` is 1716 lines and parallel AI sessions read it with limited context), but they are not coupling problems. Don't split them into new packages: that adds distance and buys nothing.
- **Candidates 3 and 4, the adapter returning results and package ownership:** confirmed. Both sit at the busiest cross-package seam.
- **Candidate 5, the map-of-HEAD lifecycle:** minor. It is functional coupling across a package seam, but `covcache`'s protocol has been stable since ADR 0007.
- **Candidate 7, the hook taking the check:** confirmed, because of the duplicated verdicts.
- **Candidate 8, root and adapter selection:** tolerable until per-edit PHP (#276). Volatility is low today.

---

_This analysis was performed using the [Balanced Coupling](https://coupling.dev) model by [Vlad Khononov](https://vladikk.com)._
