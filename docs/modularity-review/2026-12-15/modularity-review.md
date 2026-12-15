# Modularity Review

**Scope**: the whole codebase on `origin/main` at a14fe001 (`cmd/`, every package under `internal/`). Follows the reviews of 2026-12-05, 12-06 and 12-07.
**Date**: 2026-12-15

## Executive Summary

todd is a deterministic TDD guard. For each edit an agent makes, it runs the affected tests, a coverage map and mutation testing through a language adapter, then allows or denies the edit.

The verdict and mutation-gating core (`check`, `refactor`, `added`, `mutation`, `covcache`, `base`) is the [core subdomain](https://coupling.dev/posts/dimensions-of-coupling/volatility/), and about 30 PRs touched it today. The 12-07 finding is mostly resolved: the pass-one plan now lives in `lang/golang/passoneplan`, and the adapter no longer imports `mutation`.

The pressure has moved to *which tests run a mutant*. Seven judging call sites each build their own test selection, in four different ways. When a selection silently fails, every test of the package runs against every mutant. Today that produced three 25–29-minute timeouts in a row: #1319, #1325 and #1328, with #1326 still open.

Most important finding: make test selection one explicit decision in `mutation`. Callers should hand it facts, not wrapped adapters, and a fallback should be a visible outcome, not a silent one.

## Coupling Overview

| Integration | [Strength](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/) | [Distance](https://coupling.dev/posts/dimensions-of-coupling/distance/) | [Volatility](https://coupling.dev/posts/dimensions-of-coupling/volatility/) | [Balanced?](https://coupling.dev/posts/core-concepts/balance/) |
| ----------- | ----------------------------------------------------------------------------------- | ----------------------------------------------------------------------- | --------------------------------------------------------------------------- | -------------------------------------------------------------- |
| Judging paths (`check/after`, `added/of`, `refactor` ×4) → `mutation` test selection (`TestsRunning`, `TestsRunningIn`, `RunningFuncUnits`, plain `l`) | [Functional](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/), implicit and duplicated | Medium (package seams) | High (core; 4 incidents today) | **No** (Issue 1) |
| `mutation.Set` → the selection carried inside a wrapped `lang.Language` (`picking`, `selectedRun`, `coveredRun`, `listingMutator`) | [Intrusive](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/) (reads private state back through type assertions) | Low (one package) | High | **No** (part of Issue 1) |
| `refactor`, `check`, `result`, `base/touched` → the last green's map vs its record (`base.Map` + `base.Load`, hash comparisons) | [Functional](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/), duplicated | Medium | High | **No** (Issue 2) |
| ~20 sites in `mutation`, `covcache`, `runner`, `refactor`, `added`, `check` → the `Test/sub` unit-name hierarchy | [Model](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/) knowledge applied by hand (`TopTest`, `strings.Cut`, `HasPrefix(name+"/")`) | Medium | Medium-high | **No** (Issue 3) |
| `check` → `added`, `base`, `refactor`, `result`, `weakened`, `testedit` | [Functional](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/) | Low (one module) | High | Yes: [high cohesion](https://coupling.dev/posts/core-concepts/balance/) |
| `mutation` ⇄ Go adapter, pass-one helper (`lang.PassOneMutant`, `passoneplan`) | [Contract](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/) | Medium (package, then process) | High | Yes, since 12-07's fix |
| `cmd/todd` → `check` (`Check` → `Verdict`) | [Contract](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/) | Medium | Low | Yes |

## Status of earlier findings

| Finding | Now (from source) |
| --- | --- |
| 12-07 Significant: pass-one helper couples `mutation` and the Go adapter both ways | Mostly resolved. The plan is in `lang/golang/passoneplan`, mutants go over as `lang.PassOneMutant`, and `lang/golang` doesn't import `mutation`. `mutation` still holds 7 private capability interfaces. |
| 12-07 Minor: capability interfaces grow one per Go-only feature | Still growing: 29 in `lang`, 7 in `mutation`. Four of the 7 exist only to read selection back out of a wrapped adapter (Issue 1). |
| 12-07 Minor: the coverage-run decision lives twice in `result` | Unchanged (`AfterGreen` and `coverageResult`). |
| 12-05 Significant: "which package owns this file" in three places | Unchanged. The Go-only rule `cov.Packages[p] == pkg` is now copied in `runsIn` and in `passOnePlan`, and only `runsIn` honours `lang.CrossTester`. |
| 12-05 Minor: an adapter may ignore its limit (PHP) | Unchanged (#358 open). |

<div class="issue">

## Issue: Test selection for a mutation run is rebuilt at every judging call site

**Integration**: `internal/check/after.go`, `internal/added/of.go`, `internal/refactor` (`testOnlyRefactor`, `passingMutatorOf` for removal steps and `TestLastGreen`, the `refactor.go:250` set run, `lastGreen`) → `internal/mutation` (`TestsRunning`, `TestsRunningIn`, `RunningFuncUnits`/`runningUnitsIn`, `Running`, `Selecting`) → `mutation.Set`'s type assertions
**Severity**: Critical

### Knowledge Leakage

The rule "a mutant of function F runs against the tests that ran F, plus the tests the map doesn't know, at the limit of their times" is core business logic. It isn't owned by one function:

- **Two implementations of "units that ran F".**
  - `TestsRunningIn` (`selection.go`) reads the map's `RanBy`, runs `ChangedFuncs` on the pkg's production files, names tests by `TopTest`, and times only the selected tests.
  - `RunningFuncUnits`/`unitRunsFuncs` (`mutation.go`) does the same with different code. It names tests by `HasPrefix(name+"/")` and times them through `runningUnitsIn`.
- **Each caller chooses the mechanism.**
  - `check/after` and `testOnlyRefactor` pass a map they loaded (`TestsRunningIn`).
  - `added/of` and `refactor.go:250` let the selector load its own map (`TestsRunning`, `cov, _ :=`, problem dropped).
  - Removal steps and `TestLastGreen` use `RunningFuncUnits` over passing units.
  - `lastGreen` still exists with plain `l`.
- **Selection is smuggled inside a `lang.Language`.**
  - `Selecting` → `running` wraps the adapter. `mutation.Set` then asks the wrapper for its state through private interfaces: `picking.resolve`, `selectedRun.SelectedRun`, `coveredRun.CoverageMap`, `listingMutator.Listing`.
  - Whether the per-mutant covering plan (#1094, #1261) applies depends on whether the caller's wrapper happened to set `cov`. Only `TestsRunningIn` sets it (`rr.cov = cov`), so removal and last-green runs never get #1261's per-mutant selection.
- **Fallback is silent.**
  - `TestsRunningIn` returns plain `l` on `!ran`, `limit == 0`, or a failed map.
  - `passingMutatorOf` returns `nil` on no units.
  - Plain `l` means `--todd-limit=0 --todd-run=`: every test of the package, timed whole. Nothing logs that the selection was lost.

That is [functional coupling](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/), duplicated across [package distance](https://coupling.dev/posts/dimensions-of-coupling/distance/). Inside `mutation` it is also [intrusive](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/): `Set` depends on the private fields of a wrapper built elsewhere.

### Complexity Impact

To know what a check will run, a reader has to know four things at once: which judging path the transition picks (`ofWith`'s cases), which selector that path builds, whether that selector's map load can fail silently, and whether the resulting wrapper carries `cov`.

Today's incidents show nobody could hold that in their head:
- **#1249 step 4 timed out because of the limit.** A test known only by its subtests fell back to the 900 s limit (#1320).
- **#1273 step 1 timed out three times, each on a different path.**
  - Removal steps had per-dir selection only (#1319).
  - `testOnlyRefactor`'s own map load failed silently (#1325).
  - The red-tree route went through `lastGreen` with plain `l` (#1328).
- **The same silent fallback is still open** in `added/of` and `refactor.go:250` (#1326).

Each fix was correct and local, and each revealed the next path. That is the signature of [complexity](https://coupling.dev/posts/core-concepts/complexity/): the outcome of a change can't be predicted from the code in front of you.

### Cascading Changes

- **A new judging path** (a new `ofWith` case or transition) must again pick a selector. It inherits the plain-`l` default unless its author knows the history above.
- **A change to the selection rule** must be made twice and kept equal: subtests (#1320/#1322), packages (`CrossTester`), map staleness (#1324's "edited since the map" gap). Today #1320's subtest timing landed only in `runningUnitsIn`. `TestsRunningIn` times by `TopTest`, which already happens to agree.
- **A change to pass one's helper plan** (#1094) only takes effect where a wrapper carries `cov`.

### Recommended Improvement

Make selection one deep module in `mutation`, with an explicit [contract](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/):

- **One input type.** Callers supply facts, not mechanism: the map they hold, the units that pass after the edit, the edited tests, and the timeout. For example `mutation.Selection{Map, Passing, Edited, Timeout}`.
- **One function.** It yields, per package and function set, the tests, the limit, the per-mutant covering plan and a reason. It also yields an explicit `Whole{Reason}` when it can't select safely.
- **Delete the duplicate.** `TestsRunning`, `RunningFuncUnits` and `passingMutatorOf` become thin adapters, then go. `TestsRunningIn`'s body becomes the one rule.
- **Selection becomes a value.** `Set` takes it as a parameter, not as a wrapped `lang.Language`. The four private assertion interfaces go.
- **A fallback is an outcome.** `Whole{Reason}` is logged as a `selection` metrics line. A test pins that no judging path reaches a mutation run with plain `l` unless a reason is recorded.

Trade-off: a wide signature change across `refactor`, `added` and `check`. Do it expand–contract: add `Selection` beside the selectors, move the seven call sites one per step, then delete. The [distance](https://coupling.dev/posts/dimensions-of-coupling/distance/) stays the same, but the shared knowledge drops from a rule to a data contract. That is the [balanced](https://coupling.dev/posts/core-concepts/balance/) shape for a volatile area at package distance.

</div>

<div class="issue">

## Issue: Every consumer checks the last green's map against its record itself

**Integration**: `internal/base` (`Load` → `Record`, `Map` → raw `covcache.Cache`; `TestEdited` moves the record but not the map) → `internal/refactor/lastgreen.go` (`lastGreenMap`), `internal/refactor/refactor.go` (`unchangedSince`), `internal/check/removal.go`, `internal/base/touched.go`
**Severity**: Significant

### Knowledge Leakage

`base` owns an invariant: an allowed green production gate moves the record *and* the map, but a green test edit moves only the record (`TestEdited`: "an older map … only finds more stale units"). It doesn't own the consequence. Each consumer compares `m.Tree.Files`/`m.Tree.Tests` hashes against the record or `since` with its own rule:

- **`unchangedSince`** (#1187): only production files the record lists must match, plus a per-test shape check for tests the current edit changes.
- **`lastGreenMap`** (#1315, #1317): production files the map ran must match, plus a per-test shape check for every test file whose hash differs. Its known gap is a test file new since the map (#1318).
- **`check/removal.go`** (#1297): one file's hash, to explain why the removal route wasn't taken.
- **`base/touched.go`:** its own hash walk.

The "is this map still the record's?" rule is [functional](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/) knowledge spread across three packages, while the invariant it depends on lives in a fourth.

### Complexity Impact

Each consumer was written against the invariant as its author understood it at the time. `lastGreenMap` predates the test-edit record move and checked test files too. That produced the false `todd-error` that blocked #1249 (#1315), and fixing it opened a fail-open gap that roborev caught before merge. The two shape checks are similar but not equal. A reader can't tell from either one which differences are intended.

### Cascading Changes

- **A change to when the record or map moves** (e.g. #1252's branch-aware last green) must be re-checked in every consumer.
- **A new consumer** (#1318's new-file check, any future route that judges against the last green) writes a fifth comparison.

### Recommended Improvement

Let `base` answer the question it owns. Add one query, e.g. `base.MapAtRecord(l, root) (cov, stale Stale, problem)`:
- It returns the map with the production files moved through deletions, as `lastGreenMap` does now.
- It names the tests whose shape the map lacks: changed since the map, or new.
- It states the known gaps in one doc comment.

`lastGreenMap`, `unchangedSince` and the removal hint call it, and keep only their own policy (deny vs. explain). This reduces [strength](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/) from duplicated functional rules to a [model](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/) query, without moving any package. Small: three callers, one new function. #1318 is the natural first user.

</div>

<div class="issue">

## Issue: The `Test/sub` unit-name hierarchy is parsed by hand in about 20 places

**Integration**: `lang.Unit.Test` / `lang.UnitID[1]` → `internal/mutation` (`selection.go`, `mutation.go` ×3, `passoneplan.go`, `declarations.go`), `internal/covcache` (×4), `internal/runner` (`dirty.go`, `run.go`), `internal/refactor` (×2), `internal/added`, `internal/check/testedit.go`
**Severity**: Significant

### Knowledge Leakage

That a unit named `A/b` is part of test `A` is Go's `go test` naming (test2json). It reaches core as a bare string. Core applies it in three idioms:
- `lang.TopTest(u.Test)`;
- `strings.Cut(u.Test, "/")` (`passoneplan.go`);
- `u.Test == name || strings.HasPrefix(u.Test, name+"/")` (`runningUnitsIn`, `RunningFuncUnits`, `runner/dirty.go`, `runner/run.go`, `covcache.go:729`).

This is [model coupling](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/) whose rule isn't in the model: `lang` exports `TopTest` and nothing for "is unit u this test or under it".

### Complexity Impact

Each site decides for itself whether a parent counts its subtests, whether a subtest counts as its parent, and whether `/` or `"/"`-plus-prefix is the test. Today's and yesterday's bugs are all this rule applied differently:
- **#1279:** a broken subtest wasn't attributed to its top-level test.
- **#1283/#1306:** `TopTest` at every split.
- **#1320:** a test known only by its subtests counted as untimed.
- **#1322:** a test that couldn't tell `test_a/x` from `test_ab`.

### Cascading Changes

- **Data-set naming:** any change to how the Go adapter names units (#1290/#1309 already changed the `-run` side) needs a sweep of these sites.
- **A second adapter with hierarchy:** PHP data providers (`Class::test with data set #n`) would need a second convention added at each site, or would quietly not match.

### Recommended Improvement

Put the rule in the model. Add methods on `lang.UnitID` / `lang.Unit`: `Top()`, `Under(test string) bool` (the test itself or a subtest of it), and `Parent()`. Let an adapter override the separator through a small `lang` capability only if a second adapter ever needs it. Move the ~20 sites to the methods one package at a time (gopls can't do it mechanically, so these are guarded edits), then make `TopTest` a wrapper or remove it. The strength stays [model](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/), but the rule becomes explicit and single-sourced, which the [balance rule](https://coupling.dev/posts/core-concepts/balance/) asks for at this distance and volatility.

</div>

## Suggested order

1. **Issue 1** (#1330) first, expand–contract. It sits on the path where checks are slowest. After #1326, the next missed path will be another 29-minute timeout. Its first step can be #1326 itself, done as "log the fallback": make `Whole{Reason}` visible before refactoring the selectors.
2. **Issue 3** (#1332) next. Most of its sites are inside the selection code Issue 1 touches anyway.
3. **Issue 2** (#1331) with #1318.

---

_This analysis was performed using the [Balanced Coupling](https://coupling.dev) model by [Vlad Khononov](https://vladikk.com)._
