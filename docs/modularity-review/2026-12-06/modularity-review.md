# Modularity Review

**Scope**: the proposed pass-one architecture of #121 (mutant schemata: one build per package, a queue of workers, a stdlib-only `.todd-schemata` helper run through `TODD_EXEC`), measured against today's code on `origin/main` (f8d313a): `internal/mutation`, `internal/lang` (the mutation interfaces), `internal/lang/golang/mutation.go`, `internal/runner` (`Alone`), `internal/outcomes`, `internal/covcache`, and the prototype in `research/mutant-schemata-spike/`. Decisions so far: Q1 (grilling 2026-12-06): #121 is the target; the helper sits behind the adapter seam and writes mutago's report shape.
**Date**: 2026-12-06

## Executive Summary

todd is a deterministic TDD guard: for each edit an AI agent makes, it runs tests, a coverage map and mutation testing through a language adapter, and allows or denies the edit. Pass one, the mutation run of the changed code, takes 61 % of the guard's time on the guard host (parts 37 %, reruns alone 19 %, preamble 5 %; 173 checks since 2026-12-01). The 2026-12-05 review rated its seam Critical: a shell program in the Go adapter that `internal/mutation` steers by editing its argv. The #121 proposal is **a net improvement in [modularity](https://coupling.dev/posts/core-concepts/modularity/)**. It replaces functional and partly intrusive coupling across that seam with one argv and one report, a [contract](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/). The most important finding: **two pieces of knowledge would still cross the new seam implicitly.** One is the report's unwritten meanings: "errored with a diff" means unconfirmed. The other is the coverage map's line model, if the helper picks covering tests itself (slice 3). Both are cheap to make explicit now, and expensive once the helper, a separate stdlib-only program in another module, carries copies of them.

## Coupling Overview

| Integration | [Strength](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/) | [Distance](https://coupling.dev/posts/dimensions-of-coupling/distance/) | [Volatility](https://coupling.dev/posts/dimensions-of-coupling/volatility/) | [Balanced?](https://coupling.dev/posts/core-concepts/balance/) |
| ----------- | ----------------------------------------------------------------------------------- | ----------------------------------------------------------------------- | --------------------------------------------------------------------------- | -------------------------------------------------------------- |
| `mutation` → Go adapter's run, **today** (argv edits, `Partitioner`, `Preparer`, `Planner`, `Resolver`, the shell program) | [Functional](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/), partly [intrusive](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/) | High (package seam, Go → sh, container) | High (core) | **No** (2026-12-05, Critical) |
| `mutation` → Go adapter's run, **#121** (one argv, one report.json) | [Contract](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/) | High (package seam, container process) | High | **Yes** |
| Helper's report → core's parsers (`read`, `ParseUnconfirmed`, `Resolve`): mutago's shape *and its meanings* | [Model](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/), with implicit [functional](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/) rules | High (another module, stdlib-only copy, container) | High | **No** (Issue 1) |
| Pass-one helper → coverage map's line model (slice 3, if the helper selects covering tests) | [Functional](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/) (standing lines, `case` lines, "no line → all tests") | High | High | **No** (Issue 2) |
| Rerun alone (Q77): lock in `runner`, loop in `mutation.resolved`, argv in the adapter, or inside the helper (Q2) | [Functional](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/) | Medium (three packages, or the helper) | Medium | Partly (Issue 3) |
| Helper's planner → mutago's listing and diffs | [Model](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/) (report fields, unified diff of Go source) | High (third-party tool, pinned) | Low ([generic](https://coupling.dev/posts/dimensions-of-coupling/volatility/), pinned v2.10.37, Q39) | Yes: tolerable, low volatility |
| `outcomes` store key → argv (`"part i/n deal 2"` today) | [Intrusive](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/) today; [contract](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/) with one argv per package | Medium | Medium | Yes with #121 (the hack goes with the parts) |
| `lang` interfaces used by core (`Partitioner`, `Preparer`, `Planner`, `Resolver`): Go-only abilities | [Model](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/) | Medium | High | Improves: #121 drops `Partitioner` and `Preparer` |

## What the proposal fixes

The 2026-12-05 Critical issue had three parts. #121 removes each by construction (from source and the spike):

| 2026-12-05 finding | #121 |
| --- | --- |
| Composition order across the seam: `prepared(Rerun(argv, id))` (connascence of execution order) | `Preparer` and the preamble go: limits come from map times (#1075), and `TODD_MUTANT=0` is the self-check. `Planned` keeps only `Mutant` |
| The argv doubles as the store key; `"part i/n deal 2"` is appended for the key only | One call per package: the key is that call's argv and files |
| "The package dir is the last argument", and six wrappers that hide optional interfaces | The helper takes its inputs as files in the shadow copy (precedent: `.todd-units/only.json`, `.todd-skip`). Fewer optional interfaces to hide |

The remaining issues are about what the new contract must state.

## Issue: The report's meanings are mutago's quirks, copied into a stdlib-only helper

**Integration**: `.todd-schemata` helper → `internal/lang/golang` parsers (`read`, `ParseUnconfirmed`, `Resolve`) and `internal/mutation` (`resolved`, `Parse`)
**Severity**: Significant

### Knowledge Leakage

Q1 keeps mutago's report shape so that a mutago-only runner can replace the helper later (a two-way door). But the shape carries rules that live only in the parsers and in Q101 and Q109. None of them are in the shape itself:
- **"Errored with a diff" means unconfirmed, and reruns.** mutago gives a mutant its diff before it runs the wrapper.
- **"Errored without a diff" means a tool error**, which fails closed (Q101, #809).
- **Skipped** means it doesn't compile, and isn't read.
- **Exit codes 0, 1, 2 and 4** mean killed, escaped, no build and timed out (Q109, amended by #1079: ≥ 128 counts as 4).

The helper can't import todd's packages, because it is `go run` in the user's module, stdlib only, like `.todd-units`. So it must re-create these rules by hand. That is [functional coupling](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/) disguised as a [model](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/), across a module and process boundary: high [distance](https://coupling.dev/posts/dimensions-of-coupling/distance/).

### Complexity Impact

A reader of the helper sees "write an Errored entry with a Diff". The reason (Q109's unconfirmed, Q77's rerun) is three packages and two decision rows away. A helper that leaves out the diff on a timeout turns an unconfirmed mutant into a tool error, which denies the check. A helper that folds a timeout into Killed would be a silent false allow (#410). Both mistakes compile, and both pass a test that only checks the JSON shape.

### Cascading Changes

- **#1079 widened exit 4 today.** Under #121 the same change touches the helper's classifier and the parser's reading of it.
- **Q2's answer moves rules around.** If reruns move into the helper, "unconfirmed" stops crossing the seam at all.
- **Upgrading mutago (#494)** can change the report shape the helper copies.

### Recommended Improvement

- **Write the report contract down where the parser lives.** A doc comment on the Go adapter's report type should list the four outcome lists and the diff rule.
- **Pin it with one contract test.** The test feeds the helper's real output, from one fixture per outcome, to `read`, `ParseUnconfirmed` and `Resolve`. That turns implicit functional coupling into an explicit [contract](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/).
- **If Q2 puts the reruns inside the helper:** it reports final verdicts only (Killed or Escaped, Errored only for a tool error). The "unconfirmed" meaning then never crosses the seam. Go then drops `Resolver` and `Planner`.
- **Trade-off:** the helper then owns Q77's "second timeout = detected" rule. That moves a core rule into the adapter: the rule stays language-neutral, but each adapter re-implements it. Today only Go has a `Resolver`, so that's tolerable.

## Issue: Covering tests (slice 3) would put the coverage map's line model into the helper

**Integration**: `.todd-schemata` helper → `internal/covcache` (line → units, standing lines #852, `case` lines, "no line → the package's tests")
**Severity**: Significant

### Knowledge Leakage

Slice 3 runs each mutant against only its covering tests. The listing happens inside the helper. So to pick tests per mutant, the helper would need the coverage map's knowledge, and that knowledge is a moving target:
- standing lines for declarations, consts and vars (#852, #1055);
- the measured `case`-line gap, where the block that ends on a case line credits the wrong tests (spike, covcache line 320);
- the fallback to every test when a line is in no block.

Shipping this as data the helper interprets is [functional coupling](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/) at high distance in a [core](https://coupling.dev/posts/dimensions-of-coupling/volatility/), highly volatile area: `covcache` changed in 8 commits in the last two weeks.

### Complexity Impact

A fix to covering lines would have to land twice: once in `covcache` for pass two and affected runs, and once in the helper's copy. A gap in one copy only shows up as a survivor in one pass and not the other: a false block or a false allow, depending on the direction.

### Cascading Changes

The `case`-line fix, the next standing-line rule (#1055), and a map format change (#967 made maps toolchain-stale) would each touch `covcache` and the helper.

### Recommended Improvement

**Keep the listing in core, and give the helper a run plan, not a model.**
1. `mutation.List` already exists: it's the listing call with no tests, which `Partitioner` uses today. It stays one call.
2. Core maps each listed mutant to its units and limit through `covcache`, as pass two does.
3. Core writes `{id → tests, limit}` into the shadow copy. This is #400's typed run plan, as data.
4. The helper only executes it: switch N on, run these tests, stop at this limit.

This keeps the line model in `covcache` and leaves a [contract](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/) of plain data at the seam. Trade-off: one more container call per package for the listing, measured at 0.2–1 s on the guard host. That's cheap next to the 6.2 s median preamble it replaces.

## Issue: "Alone" is split over three places, and Q2 can move it into a fourth

**Integration**: `runner.Alone` (the lock) → `mutation.resolved` (the loop, the argv per mutant) → `golang.Rerun`/`Planned` (the argv) → or the helper (Q2 option B)
**Severity**: Minor

### Knowledge Leakage

Q77's rule is "a timed-out run reruns alone, and a second timeout counts as detected". Its parts live in three places:
- the lock, in `runner`;
- the loop, in `mutation.resolved`;
- the rerun argv (`--todd-limit=alone`, `--run-mutant-id`), in the Go adapter.

From source: pass one's parts run without `Alone.RLock` (`mutation.go:174`). Pass two and Q71 take it (`mutation.go:600`). In the current check flow nothing appears to run beside pass one's reruns (inferred, not traced end to end), so the lock is uncontended there. In practice, "alone" for pass one means "after the parts ended". The helper can give that guarantee inside its own call.

### Complexity Impact

Option B (reruns in the helper, spiked: the same 6 hang ids on a 4-core box, and W's one rerun on the guard host) is equivalent today. It would silently weaken if a future change ran pass one beside Q71 or pass two (for example #434, one queue for all sessions). Nothing in the code would say so.

### Cascading Changes

A move to concurrent passes would have to know that the helper's "alone" means only "alone in this call".

### Recommended Improvement

- **Accept B (low volatility of the concurrency model), but state the condition.** Write the condition in a doc comment and in Q77's amendment: pass one runs nothing else beside it in the process.
- **If passes ever run side by side,** the helper's call for the reruns takes `Alone.Lock`: a second, short call (option C).
- **Trade-off:** one more call only when there are unconfirmed mutants. On the guard host 12 % of mutants are unconfirmed, and the median run has none.

## Issue: The planner reads mutago's diffs; tolerable while pinned

**Integration**: helper planner → mutago v2.10.37 (listing fields; unified diffs of Go source)
**Severity**: Minor

### Knowledge Leakage

The planner rebuilds each switch from mutago's diff. It applies the diff, parses both files, and switches the deepest node pair that differs. That is [model coupling](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/) to mutago's report and diff format. It is deliberately not functional: no mutator is re-implemented, and all 15 mutators were covered in the spike.

### Complexity Impact

Low. The coupling is to a printed Go diff, not to mutago's internals.

### Cascading Changes

A mutago upgrade (#494) or new mutators (#125, #243) could change what the listing reports. Mutants that a switch can't hold fall back to their own build. Those that don't compile alone are skipped, as mutago skips them (56/56, 67/67, 13, 67 and 7 matched).

### Recommended Improvement

None needed beyond slice 1's plan: one fixture per mutator, plus the test that a switched mutant's verdict equals its own build's. Together these act as the upgrade gate for #494. [Volatility](https://coupling.dev/posts/dimensions-of-coupling/volatility/) is low (generic, pinned), so the [balance rule](https://coupling.dev/posts/core-concepts/balance/) holds despite the distance.

---

_This analysis was performed using the [Balanced Coupling](https://coupling.dev) model by [Vlad Khononov](https://vladikk.com)._
