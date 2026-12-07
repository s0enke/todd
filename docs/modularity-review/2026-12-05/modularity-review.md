# Modularity Review

**Scope**: the whole todd codebase on `origin/main` at `23e3026`: `cmd/todd`, `internal/*`, and the root and contract tests. It follows up the review of 2026-11-04.
**Date**: 2026-12-05

## Executive Summary

todd is a deterministic TDD guard. A Claude Code hook sends each edit to `internal/check`. The check runs the affected tests, a coverage map and mutation testing through a language adapter, and `internal/judge` turns the results into a verdict.

Since 2026-11-04 the codebase has improved in three places:
- `check` went from 1716 lines to 656. Its logic moved into six packages: `added`, `base`, `refactor`, `result`, `weakened` and `testedit`. Of the 145 PRs that touched `check` or one of them, 36 touched two or more.
- Only three argv fakes remain (November had eleven).
- The e2e tests shrank and run on the toy adapter.

Modularity needs attention at one seam: the mutation run, between `internal/mutation` and the Go adapter. The most important finding is November's "adapter hands out argv" issue, moved and grown. A pass-one run is a 45-line shell program inside the Go adapter. `mutation` and `cycle` steer it by editing its argv, and six wrapper types hide the adapter's abilities from the code that needs them. This is [functional and partly intrusive coupling](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/) across a package, language and process boundary, in the most [volatile](https://coupling.dev/posts/dimensions-of-coupling/volatility/) code of the past week. In the last week, four PRs of pass-one speed work changed both sides: #973 (issue #754), #976 (#974), #982 and #983 (#980). #1042 is next.

Assumptions (not confirmed by the maintainer):
- One maintainer, one repo, one binary. The parallel AI sessions are contributors with little working memory, not teams. [Distance](https://coupling.dev/posts/dimensions-of-coupling/distance/) therefore comes from code structure, language boundaries and process boundaries only.
- **[Core subdomain](https://coupling.dev/posts/dimensions-of-coupling/volatility/)**: the verdict rules (`judge` and the verdict packages), mutation strategy and pass-one speed (`mutation`, `cycle`), and the coverage cache (`covcache`).
- **Supporting**: `runner` (exec, shadow copies), `outcomes`, the hook.
- **Generic**: mutago, `go test`, Infection and Codeception. The tools are stable, but todd's shell wrapper around mutago changes weekly, so it counts as core.

## Coupling Overview

| Integration | [Strength](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/) | [Distance](https://coupling.dev/posts/dimensions-of-coupling/distance/) | [Volatility](https://coupling.dev/posts/dimensions-of-coupling/volatility/) | [Balanced?](https://coupling.dev/posts/core-concepts/balance/) |
| ----------- | ----------------------------------------------------------------------------------- | ----------------------------------------------------------------------- | --------------------------------------------------------------------------- | -------------------------------------------------------------- |
| `mutation` → Go adapter's mutation run (argv edits, wrappers, the shell program) | [Functional](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/), partly [intrusive](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/) | High (package seam, Go → sh, a container process) | High (core) | **No** |
| `check`'s verdict packages, `covcache` → "which package owns this file" | [Functional](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/), duplicated | Medium (three packages) | Medium (PHP per-edit) | **No** (unchanged since Nov) |
| `runner` → adapters: the limit a command must keep | [Contract](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/) in the types, [functional](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/) in practice | Medium | Medium | Partly (minor) |
| `check` → `added`, `base`, `refactor`, `result`, `weakened`, `testedit` | [Functional](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/) | Low (one module; 36 of the 145 PRs that touched `check` or one of them touched two or more) | High | Yes: [high cohesion](https://coupling.dev/posts/core-concepts/balance/). The split keeps the guard's mutants per package few (Q87) |
| Golang's argv helpers among themselves (`matching`, `skipping`, `withMode`, `Rerun`, `Prepare`) | [Intrusive](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/) | Low (one file, one package) | High | Yes: positional argv edits are fine inside one package |
| `judge`, `covcache`, `outcomes`, `cycle` → `lang` model | [Model](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/) | Medium | High | Yes: the model stays language-neutral |
| `cmd/todd` → `check` (`Check` → `Verdict`) | [Contract](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/) | Medium | Low | Yes |
| Root / e2e tests → the binary (hook, CLI, `todd result`, Q65) | [Contract](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/) | High (a process) | Low | Yes: what November flagged is resolved |
| Contract tests → mutago argv (`case "$*" in *mutago*`, 3 tests) | [Intrusive](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/) | Medium | Medium | Tolerable: three left, from November's eleven |

## Status of the 2026-11-04 findings

| November issue | Now |
| --- | --- |
| Run budget split across the adapter seam (Critical) | Mostly fixed. Limits are `time.Duration` and `limit func([]Unit)` (Q84), and `runner/limit.go` holds one rule since #521. Two things are left: PHP still ignores the limit (below), and the rule got a second copy in shell in #754 (Issue 1). |
| Plumbing tests match the Go adapter's argv | Mostly fixed. Three contract tests still match `*mutago*`. |
| "Which package owns this file", three copies | Unchanged. The latent PHP bug in `weakened` is still open (#358). |
| The adapter hands out argv, the caller owns the protocol | Moved from `check` to `mutation` and grew. This is Issue 1. |
| Hook and plumbing tests re-assert the catalogue's verdicts | Largely resolved. The root holds 23 test functions, and they run on the toy adapter, so they're fast. `e2e_commands_test.go` still asserts four causes (`refactor-breaks-tests`, `over-implemented`, `test-weakened`, `red`), and the hook still calls `check.Check` directly (`cmd/todd/main.go:111`). Volatility is low now, so this is tolerable. |

## Issue: The pass-one mutation run is a shell program steered by argv edits from other packages

**Integration**: `internal/mutation` (and `cycle`, `runner`, `outcomes`) → `internal/lang/golang`'s `mutagoRun`
**Severity**: Critical

### Knowledge Leakage

Go's pass-one run is `mutagoRun` (`golang/mutation.go:46-92`), a shell program embedded as a Go string. It times the unmutated tests and derives each mutant's limit. It self-checks, writes `.todd-preamble.json`, writes a per-mutant wrapper `.todd-exec.sh` with an exit-code protocol (0 killed, 1 escaped, 2 does not build, 4 timed out), and finally `exec`s mutago. Callers outside the package shape it only by building and editing its argv:

- **Composition order lives in `mutation`.** `resolved` builds a rerun as `prepared(r.Rerun(argv, id))` (`mutation.go:278`). `Rerun` turns `--todd-limit=0` into `--todd-limit=alone`, and `prepared` then turns `alone` into the preamble's number. In the other order, `prepared` writes the shard's limit first and `Rerun` finds nothing to turn: a rerun would silently get the shard's limit instead of the alone limit (Q77). This is [connascence](https://coupling.dev/posts/related-topics/connascence/) of execution order across a package seam, and nothing in `lang.Resolver` or `lang.Preparer` states it.
- **The argv doubles as the store key.** `outcomes.Run.Key` hashes the argv that `Command` returns. To give each part its own key, `mutation.Set` appends `"part i/n deal 2"`, a string the tool never sees (`mutation.go:134`).
- **"The package dir is the last argument"** is a convention of `matching`, `skipping` and `Rerun`. It must survive `runner.BaseRepo`, which wraps the argv from `cycle.diffing` in another `sh -c`.
- **Six wrapper types embed `lang.Language`:** `cycle.diffing`, `mutation.selecting`, `mutation.rerunning`, `mutation.running`, `mutation.listing` and `parsing.parsing`. Each hides every optional interface of the adapter it wraps. So `mutation.Set` takes both the raw adapter `l` (to ask for `Resolver`, `Partitioner`, `Preparer`) and the wrapped `mutator` (for argv). It also checks for one wrapper by type (`mutator.(listing)`). The code works around the hiding in five places:
  - `mutation.go:228`: "a wrapper hides it";
  - `mutation.go:356`: "it hides l's optional interfaces, so pass 2 runs l";
  - `selection.go:75`;
  - `cycle/diffing.go:46`: `crossDiffing`, added with #492 so that a diff run keeps PHP's cross-package tests;
  - `parsing.selecting`, which assumes "a vendored TestsMutator is a CrossTester too, as PHP is".
- **The Q71 rule is written twice.** #521 (2026-11-11) unified "twice the expected time + 10 s" in `runner/limit.go`. 19 days later #754 wrote it again in shell for the alone limit: `alone=$(( ns * 2 / 1000000000 + 11 ))`.

### Complexity Impact

A change to pass one has to keep these in mind together:
- the shell program's modes (`--todd-prepare`, `--todd-checked`, limit 0 / alone / n);
- which argv edits run, and in which order;
- which wrapper is in play and what it hides;
- what the store key sees;
- which limit rule applies, in Go or in shell.

That is beyond 4±1 units of working memory, and the shell side has no type checker. The outcome is learned only from a check that runs slow or wrong, which is [complexity](https://coupling.dev/posts/core-concepts/complexity/) in the Cynefin sense.

#1042 shows it concretely. A function-scoped run can't use parts (`Set`: `if listed || funcs != nil { parted = false }`), so one large function becomes a single serial shard. On `internal/runner`, `runWithin`'s shard ran 456–685 s while the other shards ran 10–81 s. The fix needs one more argv composition (`--match` with `--blacklist`) and one more store-key marker.

### Cascading Changes

- **Since 2026-11-04:** 11 of the 48 PRs that touched `mutation` also touched the Go adapter. Five of the 11 came in the last week, and four of those were pass-one speed work:
  - #973 (issue #754, rerun alone);
  - #976 (#974, the preamble);
  - #982 and #983 (#980, parts).

  Each added a hook (`Resolver`, `Preparer`, `Partitioner`), an argv edit in `golang`, and the matching call order in `mutation.Set`.
- **`lang/lang.go`:** 38 commits since 2026-11-04.
- **Next:** #1042 (parts for function shards), plus whatever comes of measuring build vs test time per mutant. Both change the same three places again.
- **PHP:** the adapter implements none of `Resolver`, `Preparer` or `Partitioner` (a grep of method sets), so each pass-one feature is Go-only until someone writes it again in Infection's terms.

### Recommended Improvement

Replace argv-as-protocol with a typed run plan that the adapter renders once:

1. **Add a `lang.MutationRun` value**, with fields for the dir, functions, tests, limit kind (timed / given / alone), part k of n, mutant ID, diff base and prepared limits. `mutation` and `cycle` set fields instead of editing argv or wrapping the adapter. `diffing`, `selecting` and `rerunning` become field setters, so nothing hides `Resolver`, `Preparer` or `Partitioner`, and `Set` needs one adapter, not two.
2. **The adapter turns a plan into argv in one function** (`Go.Render(plan)`). The order of `Rerun`, `prepared` and `Part` becomes a fact inside `golang`, which keeps the positional edits but at low [distance](https://coupling.dev/posts/dimensions-of-coupling/distance/), where the table above calls them balanced.
3. **`outcomes` keys on the plan**, not the argv, and the `"part i/n deal 2"` marker goes.
4. **Pass the Q71 factor and constant into the shell** from `runner/limit.go` (e.g. `--todd-factor=2 --todd-add=10s`), so the rule has one source.

This lowers the strength at the package seam from [functional](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/) to [contract coupling](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/). The high strength stays inside `golang`, where [high cohesion](https://coupling.dev/posts/core-concepts/balance/) is cheap.

Trade-off: it is the largest refactor in this review, on the busiest seam, and the store keys change once (a one-time cache miss). Do it in steps, after #1042. #1042 (in progress) takes the small path, one more argv composition, because its gain is measured and close. Its tests then pin the behaviour the plan must keep. Start with `Rerun` and `Prepare`, whose order is the least visible coupling. Then move parts, and the wrappers last. Don't move the shell program out of `golang`: that would add distance and buy nothing.

## Issue: "Which package owns this file" is still decided in three places

**Integration**: `internal/weakened` (`weakened.go:71`) ↔ `internal/testedit` (`EditedTests`, `testedit.go:136`) ↔ `internal/covcache` (`packageOf`, `newPackage`)
**Severity**: Significant

### Knowledge Leakage

`lang.CoverageMap.Packages` maps a package to its dir, and the meaning of both sides depends on the language. For Go, the key is an import path and the value a directory. For PHP, the key is a test class and the value its file (#286). Three callers turn a file into its package, each in its own way:

- `weakened` matches the directory only: `dir == filepath.ToSlash(filepath.Dir(file))`.
- `testedit.EditedTests` matches the directory or the file ("a PHP class maps to its file").
- `covcache.packageOf` walks up the path. `covcache.newPackage` builds a Go import path from the module path.

In other places "package" means a directory with no lookup at all, by design: the keys of `cycle.Target` (`scope.go:55`), `refactor.go:77` and `mutation/selection.go:52`. So the word `pkg` names an import path in some functions and a dir in others. That is connascence of meaning, with the same rule written three times as [duplicated functional coupling](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/).

### Complexity Impact

A fix lands in the copy the developer is looking at. #285 fixed the lookup in what is now `testedit` and left `weakened` with the dir-only rule. #358 (open) is the resulting PHP bug: a PHP test edit that ends red finds no test class. A reader of any function with a `pkg` parameter has to check which of the two meanings it takes.

### Cascading Changes

Since November the three copies only moved packages (#158, #569); the rule itself didn't change, because PHP per-edit work hasn't reached them. That is why this issue stays Significant, not Critical. The next PHP test-edit feature, or a third adapter, changes all three copies.

### Recommended Improvement

As in November, give the rule one owner. That should be a method on the adapter: `PackageOf(map, file) (pkg string, ok bool)`. There are three adapters, so the seam is real. Fix #358 first as its own red test, then route `weakened`, `testedit` and `covcache` through the method. Rename `pkg` parameters that hold a directory to `dir`; that is a pure rename (gopls). Trade-off: one more method on a wide interface. It replaces knowledge every caller needs anyway, so it is [contract coupling](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/) instead of three copies.

## Issue: An adapter may ignore the limit its commands are given

**Integration**: `internal/runner` → `lang.Language.TestCommand` / `UnitsCommand` / `NamedTestsCommand` (PHP)
**Severity**: Minor

### Knowledge Leakage

The interface says `TestCommand` "runs all tests of a project … within limit (Q84)". PHP drops the limit on all three commands (`php/limit.go:15`, `:21`, `:31`: `func (p PHP) UnitsCommand(_ func([]lang.Unit) time.Duration, …)`). `runner` relies on its watchdog for PHP without saying so. The types are now a [contract](https://coupling.dev/posts/dimensions-of-coupling/integration-strength/), but whether the runner enforces the limit is still implicit knowledge.

### Complexity Impact

A change to the runner-side limit of a units run (`UnitTimeout`, Q84) behaves differently per language. The difference shows only under a PHP hang.

### Cascading Changes

Low today. PHP's units runs are short and the watchdog catches the rest. It becomes real when PHP gets per-edit pass one (Issue 1's Go-only features).

### Recommended Improvement

Accept the imbalance for now: volatility is low. Make it explicit cheaply. Add one sentence to the interface ("an adapter may ignore limit; the watchdog then bounds the run") and a test in `php` that pins that PHP ignores it. Revisit when Issue 1's plan gets a PHP renderer.

---

_This analysis was performed using the [Balanced Coupling](https://coupling.dev) model by [Vlad Khononov](https://vladikk.com)._
