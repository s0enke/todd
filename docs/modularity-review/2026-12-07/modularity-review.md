# Modularity Review

**Scope**: the whole codebase on `origin/main` at 388c0e2 (`cmd/`, every package under `internal/`), with PR #1120 (#1071) read as it stands. Follows the reviews of 2026-12-05 and 2026-12-06.
**Date**: 2026-12-07

## Executive Summary

todd is a deterministic TDD guard. For each edit an agent makes, it runs the affected tests, a coverage map and mutation testing through a language adapter, and allows or denies the edit. The verdict and mutation-gating core (`judge`, `check`, `mutation`, `covcache`) is the [core subdomain](https://coupling.dev/posts/dimensions-of-coupling/volatility/) and changes daily.

The package structure is mostly [balanced](https://coupling.dev/posts/core-concepts/balance/). `check`'s verdict packages are cohesive, and the `lang` model stays language-neutral.

The pressure point has moved. In the week since 12-06, the pass-one helper landed as a second path beside the wrapper. It reaches the Go adapter through a growing set of Go-only capability interfaces in `mutation`, and the adapter reaches back into `mutation` for the plan type it alone uses. That two-way [functional coupling](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/) sits in the most volatile area, with #1118 and #1119 about to change it again.

Most important finding: move the pass-one plan and its capability into the adapter seam as one [contract](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/) before #1118, not after.

## Coupling Overview

| Integration | [Strength](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/) | [Distance](https://coupling.dev/posts/dimensions-of-coupling/distance/) | [Volatility](https://coupling.dev/posts/dimensions-of-coupling/volatility/) | [Balanced?](https://coupling.dev/posts/core-concepts/balance/) |
| ----------- | ----------------------------------------------------------------------------------- | ----------------------------------------------------------------------- | --------------------------------------------------------------------------- | -------------------------------------------------------------- |
| `mutation` ⇄ Go adapter, the pass-one helper path (4 private capability interfaces one way; `mutation.Plan` the other way; the plan's JSON schema a third time in the helper) | [Functional](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/), bidirectional | Medium (package seam, then a container process) | High (core; #1118, #1119, #1093 next) | **No** (Issue 1) |
| `mutation` → Go adapter, the wrapper path (argv edits, `Preparer`, `Resolver`, shell program) | [Functional](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/), partly [intrusive](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/) | High | High today; goes away with #1093 | **No**, but scheduled for removal (12-05, Critical) |
| Core → `lang` capability interfaces (25 in `lang`, 8 more private in `mutation`, 2 in `covcache`) | [Model](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/) | Medium | High | Partly (Issue 2) |
| `result.AfterGreen` ↔ `result.coverageResult` (the coverage-run decision: timeout, failed build, #277 fallback, `settle`) | [Functional](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/), duplicated | Low (one package) | High | Co-located, but duplicated (Issue 3) |
| `check` → `added`, `base`, `refactor`, `result`, `weakened`, `testedit` | [Functional](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/) | Low (one module) | High | Yes: [high cohesion](https://coupling.dev/posts/core-concepts/balance/) |
| `judge`, `covcache`, `outcomes`, `cycle` → `lang` model (`Unit`, `Mutant`, `CoverageMap`) | [Model](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/) | Medium | High | Yes: language-neutral |
| Pass-one planner → mutago's listing and diffs | [Model](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/) | High (third-party tool, pinned) | Low ([generic](https://coupling.dev/posts/dimensions-of-coupling/volatility/)) | Yes: tolerable while pinned |
| `cmd/todd` → `check` (`Check` → `Verdict`) | [Contract](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/) | Medium | Low | Yes |

## Status of earlier findings

| Finding | Now (from source) |
| --- | --- |
| 12-05 Critical: pass one is a shell program steered by argv edits | Still there, but now the path being replaced. The helper path runs beside it behind `TODD_PASS_ONE`; #1093 removes the wrapper path. |
| 12-05 Significant: "which package owns this file" in three places | Unchanged; #358 is still open. |
| 12-05 Minor: an adapter may ignore its limit (PHP) | Unchanged. |
| 12-06 Significant: the report's meanings are mutago's quirks, copied into the helper | Holds. The helper keeps listing entries as raw JSON and writes mutago's lowercase keys so `Resolve` can edit them in place. The helper path still runs the wrapper-era `resolved` on its report. |
| 12-06 Significant: covering tests would put the line model into the helper | Avoided. #1102 has core pick tests and limits and hand them over in the plan (Q114 (3)). |
| 12-06 Minor: "Alone" split over three places | Partly resolved: the helper reruns timed-out mutants itself (#1092). The wrapper path keeps the old split until #1093. |

<div class="issue">

## Issue: The pass-one helper path couples `mutation` and the Go adapter in both directions

**Integration**: `internal/mutation` (`passOner`, `passOneRerunner`, `passOneFingerprinter`, `passOneSelector`, `PlanEntry`/`Plan`) ⇄ `internal/lang/golang` (`passOne`, `PassOne`, `WithSelection`) ⇄ the embedded helper (its own `mutant` struct)
**Severity**: Significant

### Knowledge Leakage

Core knows the helper exists, and the adapter knows core's plan type (from source).
- **Core → adapter.** `mutation` declares four private interfaces that only the Go adapter implements, each added for one feature in the past week: #1090, #1092, #1099, #1102. `Set` asserts them one by one, and it still calls `l.(lang.Preparer).Prepare` to get `t0` for the helper.
- **Adapter → core.** `lang/golang` imports `internal/mutation` for one thing: `mutation.Plan`, the plan's JSON shape. Nothing in core calls `Plan` except the adapter (and tests).
- **Third copy.** The helper is stdlib-only and can't import either side, so it declares the same schema again (`n`, `mutant`, `tests`, `limit_ms`). Today the copies agree only because someone kept them in sync. Core's `tests` has `omitempty` and the helper's doesn't, which is harmless only because absent and empty decode the same.

This is [functional coupling](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/) in both directions across a package seam and a process seam. Core encodes *when* the helper runs, and the adapter encodes *what* core hands it.

### Complexity Impact

A change to pass one now spans three places that must agree:
- `Set`'s helper branch, with its order of assertions: `PassOne`, then `WithSelection`, then `Report`, then `PassOneReruns`, then `resolved`, then `Parse`, then the store key with the fingerprint;
- the adapter's `passOne` mutator, with `MutationFiles` writing the plan, listing and overlays;
- the helper's `main`.

Following one pass-one run means holding all three, plus the wrapper branch in the same function, at once. That's more than the 4±1 units working memory affords, which is why #1102 needed nine PRs' worth of commits across `cycle`, `golang` and `mutation`.

### Cascading Changes

#1118 and #1119 will each add knowledge on this path:
- **#1118:** the one build, the whole-package fallback and new metrics lines. Core must at least log them, so the pattern so far suggests another interface or another field.
- **#1119:** the type-check and which mutants it took out (detected, not in the report).
- **#1093:** deleting the wrapper path touches the same `Set` function again.

Each of these is a change in the [core subdomain](https://coupling.dev/posts/dimensions-of-coupling/volatility/) that, in the current shape, edits core, adapter and helper together.

### Recommended Improvement

Make the helper path one [contract](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/) at the adapter seam, in a prefactor before #1118:
- **One capability.** A single `lang` capability (e.g. `PassOner`) whose one method takes core's decisions as plain data: mutants, tests per mutant, limit, plus the files to mutate. It returns the report bytes and a small stats value (reruns, fallbacks, type-check removals). Core stops asserting four interfaces and stops calling `Preparer` for the helper.
- **Plan in the adapter.** Move `PlanEntry`/`Plan` from `mutation` into `lang/golang`, the only user, so `lang/golang` no longer imports `mutation`.
- **Pin the third copy.** Pin the helper's copy of the schema with a round-trip test in the adapter's package: core's plan, encoded, decoded by the helper's type. This is where [distance](https://coupling.dev/posts/dimensions-of-coupling/distance/) can't be reduced, because the helper must stay stdlib-only, so the shared knowledge has to be explicit and tested.

Trade-off: one more prefactor PR before #1118, and a stats value instead of ad-hoc log calls. It pays back on #1118, #1119 and #1093, which then change the adapter and the helper only.

</div>

<div class="issue">

## Issue: Capability interfaces grow one per Go-only feature

**Integration**: core packages (`mutation`, `cycle`, `runner`, `testedit`, `check`, `parsing`, `refactor`, `result`) → `internal/lang` optional interfaces
**Severity**: Minor

### Knowledge Leakage

From source:
- **How many.** `lang` declares 25 interfaces, `mutation` 8 more privately, `covcache` 2. Core asks for them with type assertions in 11 packages. `mutation` alone asserts `Resolver` 3×, `Preparer` 2× and `TestsMutator` 2×.
- **Who implements them.** Many have exactly one implementer: `Partitioner`, `Planner`, `Preparer`, `Resolver`, the pass-one interfaces, `Standing`, `Flipper`. Each assertion is a branch in core that only Go takes. PHP and the toy adapter take the other branch, so the root tests (toy, Q100) never exercise it.

This is [model coupling](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/) to an adapter's abilities, not to a language-neutral concept.

### Complexity Impact

Whether a check runs a code path depends on which interfaces the active adapter happens to implement. A reader of `mutation.Set` has to know that only Go is a `Partitioner`, a `Preparer` and a `passOner` to tell which branch a real check takes.

### Cascading Changes

Volatility is real but mostly temporary. Q114 drops `Partitioner` and `Preparer` with the wrapper path, and #1093 retires the pass-one interfaces that Issue 1 folds into one. Today, though, a feature such as #1102 adds an interface, a wrapper type to hide it and an assertion site.

### Recommended Improvement

No separate project. Let Issue 1's single capability absorb the four pass-one interfaces, and let #1093 delete `Partitioner`, `Preparer` and `Planner` with the wrapper path. After that, review the remaining single-implementer interfaces. Where an interface exists only so core can branch for Go, consider moving the branch into the adapter behind a neutral method.

Trade-off: fewer, wider interfaces. That's acceptable at one module with one maintainer, where [distance](https://coupling.dev/posts/dimensions-of-coupling/distance/) is low.

</div>

<div class="issue">

## Issue: The coverage-run decision lives twice in `result`

**Integration**: `result.AfterGreen` ↔ `result.coverageResult` (and `settle`, shared since #1120)
**Severity**: Minor

### Knowledge Leakage

Both functions turn one coverage run into a result with the same four-way decision (from source, #1120 head):
- the run timed out;
- the run failed;
- none of the affected units ran, so all tests run (#277);
- otherwise `settle`.

Each has its own copy of the first three branches, with small differences:
- `AfterGreen` reruns the units plainly only to tell a build failure apart;
- the #277 branch now sets `s.Units` in `AfterGreen` but returns `results` in `coverageResult`;
- the `same` matching rule is shared.

This is duplicated [functional coupling](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/): two copies of one business rule.

### Complexity Impact

#1071 shows the cost:
- **Five commits.** Broadening `same` changed which branch each copy took, so the fix needed a prefactor (`settle`), a fix in `AfterGreen`, a fix in `settle`, the change itself and a review fix.
- **A subtle state bug.** One copy had stopped filling `s.Units` in the #277 branch, so a red run could not name its failed tests or judge a removal.

### Cascading Changes

Any change to how a coverage run is judged, such as timeouts, build failures or the #277 fallback, has to be made twice, and the copies already differ.

### Recommended Improvement

Finish what `settle` started. One function turns a coverage run into `(result, cause, units, problem)` for every branch, and `AfterGreen` and `coverageResult` both call it. Each keeps only its own preamble: `AfterGreen`'s dirty run and `coverageResult`'s caller contract.

The copies are already in one package, so this costs no [distance](https://coupling.dev/posts/dimensions-of-coupling/distance/). It's a refactor step under the guard, with gopls now available (`docker compose run --rm refactor`).

Trade-off: the shared function needs a flag or a small options value for `AfterGreen`'s build-failure rerun, a slightly wider signature in exchange for one rule.

</div>

---

_This analysis was performed using the [Balanced Coupling](https://coupling.dev) model by [Vlad Khononov](https://vladikk.com)._
