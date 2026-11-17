# Which logic only the scenarios check (#727)

Question: which mutants on lines the corpus (root `TestCorpus`, `TestCheckpointCorpus`) covers survive every non-corpus test that covers them?

## Answer

All 2367 corpus-covered Go mutants were run (every package; the PHP corpus was not, see caveats). Tree: 42a6126 (origin/main f86e078 plus the tidy-first move of `Load`/`Save` into `covcache/mapset.go`).

| outcome | mutants |
|---|---|
| killed by a non-corpus test of an internal/cmd package (11 of them by a confirmed hang) | 2190 |
| survived those, killed by a root non-corpus test (plumbing) | 1 |
| **killed only by the corpus** | **1** |
| killed by nothing, corpus included | 3 |
| does not compile (mostly array-length mutants such as `[2]string` -> `[3]string`) | 172 |

**Logic only the scenarios check, so it needs a unit test before a scenario leaves the guard:**

1. `internal/check` `testsSinceBase`, `internal/check/check.go:89`, numbers/incrementer: the worktree file mode `0o644` -> `0o645`. Killed by a `TestCheckpointCorpus` `/end` step in both runs, by a different step each time (run 1: `TestCheckpointCorpus/go/refactor/move-test/end`, run 2: `TestCheckpointCorpus/go/refactor/remove-e2e-after-untangling/end`). `move-test` passes unmutated. Its only non-corpus cover is `check.TestCheckTreeTestOnlyChange`. I did not work out why a world-execute bit on the base worktree's test copy changes the checkpoint verdict. A unit test should pin the mode the next file's check sees.

**Close to that line (not corpus-only, listed so the slicing ticket has them):**

- `internal/check` `judgeAfter`, `internal/check/after.go:15`, branch/if (`return o.Verdict` removed): the `check` package's own tests miss it, and the root plumbing test `TestProdEditWhileAmber` catches it. That isn't a corpus test, but it is a scenario-like root test. If plumbing tests ever move off the guard as well, this one needs a unit test in `check`.

**Killed by nothing (the corpus doesn't catch these either, so they don't block moving scenarios; listed for completeness):**

- `internal/lang/golang` `Go.ParseBuildDeps`, `units.go:191`, loop/break (`continue` -> `break` when a package is skipped). This looks like a real gap: a run would stop at the first skipped package, in random map order. Neither `TestParseBuildDeps` nor 10 corpus units catch it.
- `internal/lang/golang` `Go.NonTests`, `coverage.go:74`, `g.End() <= fn.End()` -> `<`. Probably equivalent: a comment group can't end exactly at a function's end.
- `internal/check` `testsSinceBase`, `check.go:89`, `0o644` -> `0o643`. Probably equivalent: the mode of a throwaway worktree file with no user-execute bit.

**Side finding on the prior data:** the guard's `killers.json` (union over all todd worktree caches) records a root unit as the last pass-2 first catcher for 214 of these mutants: 116 corpus and 98 other root units. Today 213 of them are killed by their own package's tests, and the 214th is `after.go:15` above. "Root first" in pass 2 almost never means "root only" on today's tree.

Per-package and per-function tables follow. Columns are explained under the counts line.

Counts over all corpus-covered mutants: total 2367, noncorpus 2190, noncorpus-root 1, corpusonly 1, nothing 3, capped 0, invalid 172, pending 0, notrun 0, error 0

Columns: **noncorpus** = killed by a non-corpus test of an internal/cmd package (stage 1); **noncorpus-root** = survived those, killed by a root non-corpus test (plumbing/e2e, stage 2); **corpusonly** = survived every non-corpus test that covers the line, killed by a corpus unit; **nothing** = survived every covering test incl. the corpus; **capped** = survived non-corpus tests, corpus run hit the time cap (undecided); **invalid** = mutant does not compile; **pending** = survived stage 1, stage 2/3 not run in the time box; **notrun** = not run in the time box.

## Per package

| package | total | noncorpus | noncorpus-root | corpusonly | nothing | capped | invalid | pending | notrun | error |
|---|---|---|---|---|---|---|---|---|---|---|
| internal/lang/golang | 546 | 517 | 0 | 0 | 2 | 0 | 27 | 0 | 0 | 0 |
| internal/covcache | 415 | 366 | 0 | 0 | 0 | 0 | 49 | 0 | 0 | 0 |
| internal/mutation | 208 | 179 | 0 | 0 | 0 | 0 | 29 | 0 | 0 | 0 |
| internal/runner | 196 | 178 | 0 | 0 | 0 | 0 | 18 | 0 | 0 | 0 |
| internal/judge | 169 | 149 | 0 | 0 | 0 | 0 | 20 | 0 | 0 | 0 |
| internal/cycle | 136 | 136 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/result | 113 | 110 | 0 | 0 | 0 | 0 | 3 | 0 | 0 | 0 |
| internal/refactor | 100 | 98 | 0 | 0 | 0 | 0 | 2 | 0 | 0 | 0 |
| internal/weakened | 97 | 92 | 0 | 0 | 0 | 0 | 5 | 0 | 0 | 0 |
| internal/check | 96 | 93 | 1 | 1 | 1 | 0 | 0 | 0 | 0 | 0 |
| internal/outcomes | 92 | 76 | 0 | 0 | 0 | 0 | 16 | 0 | 0 | 0 |
| internal/testedit | 92 | 92 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/base | 48 | 47 | 0 | 0 | 0 | 0 | 1 | 0 | 0 | 0 |
| internal/added | 18 | 16 | 0 | 0 | 0 | 0 | 2 | 0 | 0 | 0 |
| internal/lost | 18 | 18 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| cmd/todd | 17 | 17 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/lang | 3 | 3 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/toddignore | 3 | 3 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |

## Killed only by the corpus (each needs a unit test)

| package | function | file:line | mutator | change | corpus unit that kills it |
|---|---|---|---|---|---|
| internal/check | testsSinceBase | internal/check/check.go:89 | numbers/incrementer | `_ = os.WriteFile(filepath.Join(base, f), []byte(tests[f]), 0o644) / _ = os.WriteFile(filepath.Join(base, f), []byte(tests[f]), 0o645)` | TestCheckpointCorpus/go/refactor/remove-e2e-after-untangling/end |

## Killed by nothing (no covering test, corpus included, catches it)

| package | function | file:line | mutator | change | note |
|---|---|---|---|---|---|
| internal/check | testsSinceBase | internal/check/check.go:89 | numbers/decrementer | `_ = os.WriteFile(filepath.Join(base, f), []byte(tests[f]), 0o644) / _ = os.WriteFile(filepath.Join(base, f), []byte(tests[f]), 0o643)` |  |
| internal/lang/golang | Go.NonTests | internal/lang/golang/coverage.go:74 | expression/comparison | `inTest = inTest \|\| (start <= g.Pos() && g.End() <= fn.End()) / inTest = inTest \|\| (start <= g.Pos() && g.End() < fn.End())` |  |
| internal/lang/golang | Go.ParseBuildDeps | internal/lang/golang/units.go:191 | loop/break | `if len(p.Match) == 0 \|\| p.ForTest != "" { / continue / } / out[name] = append([]string{name}, p.Deps...) / if len(p.Match) == 0 \|\| p.ForTest != "" { / break` |  |

## Survived non-corpus tests; corpus run hit the time cap (undecided)

None.

## Survived package tests, killed by a root non-corpus test (plumbing/e2e; not corpus-only, listed for completeness)

| package | function | file:line | mutator | change | note |
|---|---|---|---|---|---|
| internal/check | judgeAfter | internal/check/after.go:15 | branch/if | `return o.Verdict / } / _ = o.Verdict / }` | TestProdEditWhileAmber (guard first catcher: TestProdEditDeniedWhileAllTestsPass) |

## Survived package tests; root/corpus stage not reached in the time box

None.

## Per package and function

| package | function | total | noncorpus | noncorpus-root | corpusonly | nothing | capped | invalid | pending | notrun | error |
|---|---|---|---|---|---|---|---|---|---|---|---|
| cmd/todd | languageAt | 2 | 2 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| cmd/todd | main | 15 | 15 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/added | Kills | 6 | 6 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/added | Of | 7 | 5 | 0 | 0 | 0 | 0 | 2 | 0 | 0 | 0 |
| internal/added | Units | 5 | 5 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/base | Map | 1 | 1 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/base | Next | 17 | 16 | 0 | 0 | 0 | 0 | 1 | 0 | 0 | 0 |
| internal/base | Record.Changed | 4 | 4 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/base | Recorded | 3 | 3 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/base | Since | 1 | 1 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/base | TestEdited | 1 | 1 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/base | deps | 4 | 4 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/base | listed | 4 | 4 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/base | moved | 7 | 7 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/base | sameProduction | 6 | 6 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/check | Check | 4 | 4 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/check | CheckTree | 13 | 13 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/check | Result | 8 | 8 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/check | baseGreen | 3 | 3 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/check | baseState | 8 | 8 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/check | checkEdit | 8 | 8 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/check | checkRed | 2 | 2 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/check | checkTest | 16 | 16 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/check | copyIgnored | 3 | 3 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/check | headMap | 3 | 3 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/check | judgeAfter | 11 | 10 | 1 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/check | testResult | 1 | 1 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/check | testsSinceBase | 8 | 6 | 0 | 1 | 1 | 0 | 0 | 0 | 0 | 0 |
| internal/check | transition | 4 | 4 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/check | worktree | 4 | 4 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/covcache | Affected | 25 | 25 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/covcache | Covering | 5 | 5 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/covcache | Fallback | 3 | 3 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/covcache | FirstFailed | 12 | 2 | 0 | 0 | 0 | 0 | 10 | 0 | 0 | 0 |
| internal/covcache | Forget | 9 | 9 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/covcache | Gone | 9 | 3 | 0 | 0 | 0 | 0 | 6 | 0 | 0 | 0 |
| internal/covcache | Green | 5 | 5 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/covcache | ImportsChanged | 8 | 8 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/covcache | LoadKillers | 7 | 1 | 0 | 0 | 0 | 0 | 6 | 0 | 0 | 0 |
| internal/covcache | Merge | 15 | 9 | 0 | 0 | 0 | 0 | 6 | 0 | 0 | 0 |
| internal/covcache | Moved | 19 | 19 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/covcache | PlanFor | 25 | 21 | 0 | 0 | 0 | 0 | 4 | 0 | 0 | 0 |
| internal/covcache | RanBy | 15 | 15 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/covcache | Reaching | 12 | 12 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/covcache | Read | 3 | 3 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/covcache | SaveKillers | 2 | 0 | 0 | 0 | 0 | 0 | 2 | 0 | 0 | 0 |
| internal/covcache | Scan | 26 | 26 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/covcache | Stale | 27 | 18 | 0 | 0 | 0 | 0 | 9 | 0 | 0 | 0 |
| internal/covcache | Unrun | 10 | 10 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/covcache | Write | 7 | 7 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/covcache | addedOnly | 38 | 38 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/covcache | changes | 62 | 56 | 0 | 0 | 0 | 0 | 6 | 0 | 0 | 0 |
| internal/covcache | file | 1 | 1 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/covcache | imported | 3 | 3 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/covcache | importsNew | 7 | 7 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/covcache | importsOf | 1 | 1 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/covcache | kept | 1 | 1 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/covcache | linked | 9 | 9 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/covcache | outsideWhole | 7 | 7 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/covcache | packageOf | 4 | 4 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/covcache | ranAny | 12 | 12 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/covcache | ranIn | 1 | 1 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/covcache | ranLine | 12 | 12 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/covcache | removedOnly | 12 | 12 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/covcache | withoutImports | 1 | 1 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/cycle | ChangedLines | 14 | 14 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/cycle | ChangedProduction | 1 | 1 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/cycle | ChangedSince | 6 | 6 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/cycle | CodeClean | 8 | 8 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/cycle | CodeUnchangedBy | 2 | 2 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/cycle | CodeUnchangedSince | 14 | 14 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/cycle | Diffing | 4 | 4 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/cycle | Heads | 5 | 5 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/cycle | KnownBase | 2 | 2 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/cycle | Rev.Changed | 5 | 5 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/cycle | Rev.File | 1 | 1 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/cycle | SameCode | 13 | 13 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/cycle | Scope.Changed | 5 | 5 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/cycle | ScopeOf | 22 | 22 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/cycle | Unbuilt | 1 | 1 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/cycle | Unrun | 2 | 2 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/cycle | codeLines | 20 | 20 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/cycle | diffLines | 4 | 4 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/cycle | hunkLines | 7 | 7 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/judge | AddedTests | 5 | 5 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/judge | Allowed | 5 | 5 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/judge | ApplyDiff | 50 | 48 | 0 | 0 | 0 | 0 | 2 | 0 | 0 | 0 |
| internal/judge | OverImplemented | 4 | 4 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/judge | Problem | 2 | 2 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/judge | Refactor | 4 | 4 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/judge | RefactorTests | 8 | 8 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/judge | Reran | 12 | 4 | 0 | 0 | 0 | 0 | 8 | 0 | 0 | 0 |
| internal/judge | RerunBefore | 9 | 6 | 0 | 0 | 0 | 0 | 3 | 0 | 0 | 0 |
| internal/judge | Settle | 4 | 4 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/judge | Transition | 17 | 17 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/judge | Unrun | 1 | 1 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/judge | breaksPassing | 24 | 21 | 0 | 0 | 0 | 0 | 3 | 0 | 0 | 0 |
| internal/judge | listed | 7 | 7 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/judge | noRed | 5 | 4 | 0 | 0 | 0 | 0 | 1 | 0 | 0 | 0 |
| internal/judge | testEdit | 12 | 9 | 0 | 0 | 0 | 0 | 3 | 0 | 0 | 0 |
| internal/lang | Result.String | 3 | 3 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/lang/golang | Go.ChangedFuncs | 19 | 18 | 0 | 0 | 0 | 0 | 1 | 0 | 0 | 0 |
| internal/lang/golang | Go.Classify | 2 | 2 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/lang/golang | Go.Covered | 37 | 37 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/lang/golang | Go.Decls | 64 | 57 | 0 | 0 | 0 | 0 | 7 | 0 | 0 | 0 |
| internal/lang/golang | Go.FirstFailureCommand | 3 | 3 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/lang/golang | Go.Mentions | 19 | 19 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/lang/golang | Go.NonTests | 24 | 21 | 0 | 0 | 1 | 0 | 2 | 0 | 0 | 0 |
| internal/lang/golang | Go.Parse | 21 | 21 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/lang/golang | Go.ParseBuildDeps | 11 | 10 | 0 | 0 | 1 | 0 | 0 | 0 | 0 | 0 |
| internal/lang/golang | Go.ParseDeps | 16 | 16 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/lang/golang | Go.ParseMutation | 1 | 1 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/lang/golang | Go.ParseSurvivors | 1 | 1 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/lang/golang | Go.Shape | 33 | 33 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/lang/golang | Go.StatementLines | 36 | 35 | 0 | 0 | 0 | 0 | 1 | 0 | 0 | 0 |
| internal/lang/golang | Go.TestFileEdit | 35 | 33 | 0 | 0 | 0 | 0 | 2 | 0 | 0 | 0 |
| internal/lang/golang | Go.TestIDs | 10 | 10 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/lang/golang | Go.Tests | 8 | 8 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/lang/golang | Go.TestsDiffMutation | 1 | 1 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/lang/golang | Go.Unbuilt | 7 | 7 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/lang/golang | Go.UnitResults | 2 | 0 | 0 | 0 | 0 | 0 | 2 | 0 | 0 | 0 |
| internal/lang/golang | Go.Units | 4 | 4 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/lang/golang | Go.UnitsCommand | 15 | 15 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/lang/golang | addition | 26 | 25 | 0 | 0 | 0 | 0 | 1 | 0 | 0 | 0 |
| internal/lang/golang | code | 8 | 7 | 0 | 0 | 0 | 0 | 1 | 0 | 0 | 0 |
| internal/lang/golang | declared | 2 | 2 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/lang/golang | declares | 15 | 15 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/lang/golang | directed | 5 | 5 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/lang/golang | directive | 1 | 1 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/lang/golang | events | 4 | 4 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/lang/golang | funcKey | 1 | 1 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/lang/golang | helper | 11 | 11 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/lang/golang | imports | 2 | 2 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/lang/golang | isTest | 8 | 8 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/lang/golang | isUnitKey | 6 | 6 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/lang/golang | levelPattern | 5 | 5 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/lang/golang | listPackages | 4 | 4 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/lang/golang | method | 3 | 3 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/lang/golang | mutagoArgv | 3 | 3 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/lang/golang | mutants | 1 | 1 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/lang/golang | nonTestParts | 13 | 13 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/lang/golang | packageTimes | 13 | 12 | 0 | 0 | 0 | 0 | 1 | 0 | 0 | 0 |
| internal/lang/golang | preamble | 14 | 14 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/lang/golang | predeclared | 1 | 1 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/lang/golang | receiver | 3 | 3 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/lang/golang | recvType | 2 | 2 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/lang/golang | typesOf | 3 | 3 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/lang/golang | unitResults | 23 | 14 | 0 | 0 | 0 | 0 | 9 | 0 | 0 | 0 |
| internal/lost | Confirmed | 12 | 12 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/lost | Rerun | 6 | 6 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/mutation | AtStatement | 2 | 2 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/mutation | Caught | 22 | 18 | 0 | 0 | 0 | 0 | 4 | 0 | 0 | 0 |
| internal/mutation | Confirming | 1 | 1 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/mutation | DetectedBy | 3 | 1 | 0 | 0 | 0 | 0 | 2 | 0 | 0 | 0 |
| internal/mutation | DetectedIn | 24 | 20 | 0 | 0 | 0 | 0 | 4 | 0 | 0 | 0 |
| internal/mutation | MutantResult | 9 | 7 | 0 | 0 | 0 | 0 | 2 | 0 | 0 | 0 |
| internal/mutation | Parse | 2 | 2 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/mutation | PassOne | 5 | 5 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/mutation | PassOneMapped | 14 | 14 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/mutation | PassTwo | 1 | 1 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/mutation | Report | 6 | 6 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/mutation | Set | 5 | 5 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/mutation | SurvivorsWith | 1 | 1 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/mutation | TestsRunningIn | 25 | 24 | 0 | 0 | 0 | 0 | 1 | 0 | 0 | 0 |
| internal/mutation | UnitOf | 5 | 2 | 0 | 0 | 0 | 0 | 3 | 0 | 0 | 0 |
| internal/mutation | byFunction | 14 | 14 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/mutation | caught | 5 | 5 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/mutation | detectedIn | 30 | 19 | 0 | 0 | 0 | 0 | 11 | 0 | 0 | 0 |
| internal/mutation | mappedPackage | 16 | 16 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/mutation | packageTestIDs | 9 | 9 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/mutation | runMutant | 5 | 3 | 0 | 0 | 0 | 0 | 2 | 0 | 0 | 0 |
| internal/mutation | testIDs | 1 | 1 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/mutation | unitIDs | 3 | 3 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/outcomes | Check.Get | 2 | 2 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/outcomes | Check.Production | 4 | 4 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/outcomes | Check.Put | 3 | 3 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/outcomes | Check.PutReport | 3 | 3 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/outcomes | Check.Report | 2 | 2 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/outcomes | Check.key | 3 | 1 | 0 | 0 | 0 | 0 | 2 | 0 | 0 | 0 |
| internal/outcomes | Dir | 1 | 1 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/outcomes | Open | 1 | 1 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/outcomes | Run.Key | 16 | 12 | 0 | 0 | 0 | 0 | 4 | 0 | 0 | 0 |
| internal/outcomes | Scan | 6 | 6 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/outcomes | Start | 11 | 11 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/outcomes | Store.Get | 11 | 7 | 0 | 0 | 0 | 0 | 4 | 0 | 0 | 0 |
| internal/outcomes | Store.Put | 21 | 19 | 0 | 0 | 0 | 0 | 2 | 0 | 0 | 0 |
| internal/outcomes | Store.PutReport | 4 | 2 | 0 | 0 | 0 | 0 | 2 | 0 | 0 | 0 |
| internal/outcomes | Store.Report | 4 | 2 | 0 | 0 | 0 | 0 | 2 | 0 | 0 | 0 |
| internal/refactor | Of | 58 | 58 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/refactor | namedResult | 3 | 3 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/refactor | packageTests | 10 | 10 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/refactor | rerunLost | 1 | 1 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/refactor | testOnlyRefactor | 28 | 26 | 0 | 0 | 0 | 0 | 2 | 0 | 0 | 0 |
| internal/result | AfterGreen | 22 | 22 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/result | Before | 8 | 8 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/result | DirtyTests | 2 | 2 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/result | State | 46 | 43 | 0 | 0 | 0 | 0 | 3 | 0 | 0 | 0 |
| internal/result | TestOnly | 5 | 5 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/result | affectedUnits | 3 | 3 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/result | helpersRun | 13 | 13 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/result | packageDeps | 3 | 3 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/result | same | 5 | 5 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/result | splitDeps | 6 | 6 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/runner | Config.Rerun | 6 | 2 | 0 | 0 | 0 | 0 | 4 | 0 | 0 | 0 |
| internal/runner | Config.duration | 3 | 3 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/runner | Config.unitsLimit | 3 | 3 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/runner | ConfigFrom | 15 | 15 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/runner | CopyTree | 14 | 14 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/runner | CoverageMap | 1 | 1 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/runner | CoverageRun | 25 | 25 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/runner | Exec.LogLine | 5 | 5 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/runner | Exec.Run | 1 | 1 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/runner | Exec.RunWithin | 22 | 22 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/runner | Exec.logRun | 1 | 1 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/runner | ForEdit | 4 | 4 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/runner | Limit | 7 | 7 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/runner | OutcomeCache.Start | 4 | 4 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/runner | Parallel | 6 | 6 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/runner | RerunTimeout | 8 | 4 | 0 | 0 | 0 | 0 | 4 | 0 | 0 | 0 |
| internal/runner | RunTests | 4 | 4 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/runner | ShadowCopy | 3 | 3 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/runner | ShadowWith | 9 | 9 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/runner | Tests | 1 | 1 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/runner | UnitsCommand | 3 | 3 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/runner | UnitsLimit | 8 | 8 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/runner | UnitsOutcome | 3 | 1 | 0 | 0 | 0 | 0 | 2 | 0 | 0 | 0 |
| internal/runner | UnitsResult | 3 | 1 | 0 | 0 | 0 | 0 | 2 | 0 | 0 | 0 |
| internal/runner | UnitsRun | 8 | 6 | 0 | 0 | 0 | 0 | 2 | 0 | 0 | 0 |
| internal/runner | WithRoot | 1 | 1 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/runner | WriteFiles | 6 | 6 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/runner | logPackageTimes | 14 | 14 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/runner | once | 7 | 3 | 0 | 0 | 0 | 0 | 4 | 0 | 0 | 0 |
| internal/runner | shellQuote | 1 | 1 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/testedit | AddedTargets | 7 | 7 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/testedit | AddsTests | 4 | 4 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/testedit | Changes | 2 | 2 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/testedit | Covered | 32 | 32 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/testedit | EditedTests | 14 | 14 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/testedit | OldTestsKept | 7 | 7 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/testedit | OnlyAdds | 12 | 12 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/testedit | RanTargets | 5 | 5 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/testedit | Reached | 9 | 9 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/toddignore | Listed | 3 | 3 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| internal/weakened | Of | 97 | 92 | 0 | 0 | 0 | 0 | 5 | 0 | 0 | 0 |

## Method

- **Tree.** Scratch copy by `git archive 42a6126` (HEAD of branch `763-map-set`: origin/main `f86e078` plus the tidy-first move of `Load`/`Save` into `internal/covcache/mapset.go`). The guard's saved coverage map (`~/.cache/todd/<sha256 of the repo path>/coverage-map.json`, 1212 units, written 14:37) hashes exactly that tree, so it was used as is; no map was rebuilt. Line numbers in `internal/covcache/covcache.go`/`mapset.go` are those of 42a6126, every other file is identical to origin/main.
- **Corpus units.** Root-package units whose top-level test is `TestCorpus` or `TestCheckpointCorpus` (177 units). The PHP corpus (`-tags php`) is not in the map and was **not run** (see caveats).
- **Mutants.** mutago v2.10.37 with todd's config from `internal/lang/golang/mutation.go` (the 15 mutators, `skip_without_test: false`, `skip_with_build_tags: false`, GOMAXPROCS ignore line), listed with `--exec=true` per package (3022 mutants), kept when the mutant's start line lies in a block a corpus unit ran: **2367 mutants** in 18 packages. Every one of them also has non-corpus coverage in its own package.
- **Stage 1 (non-corpus, own and other internal packages).** Per mutant: apply mutago's diff, `go test -trimpath -c` the package of each covering non-corpus unit (own package first), run the binary with `-test.run '^(covering top-level tests)$' -test.failfast -test.count=1`, cheapest tests first (a batch up to 3 s of map time, then the rest). Exit 0 = survived, else killed; a run over 60 s + 6x the map time is killed by `timeout` (exit 124) and counted as **killed (timeout)**, as mutago counts a timeout as a kill. A diff that doesn't compile is **invalid**. Top-level tests are run whole when a covering unit is a subtest (superset, still non-corpus).
- **Stage 2 (root non-corpus).** Stage-1 survivors with root non-corpus coverage (plumbing/e2e/`TestResult` etc.): same, with the root test binary.
- **Stage 3 (corpus).** Survivors of stages 1+2 run against their covering corpus units only, in one `go tool test2json` run of the root test binary (`-test.parallel=4 -test.failfast`); the killer is the failing leaf subtest from the test2json `fail` events. If the guard's `killers.json` (union over all todd worktree caches) names a corpus unit as this mutant's last killer, that unit runs alone first. Cap: 600 s per mutant (**capped** = undecided).
- **Order.** Mutants whose guard first catcher (`killers.json`) was a root unit (corpus or not) first, since those are the pass-2 candidates; then package by package in order of corpus-covered lines (lang/golang, covcache, mutation, runner, judge, cycle, result, refactor, weakened, check, outcomes, testedit, base, added, lost, cmd/todd, lang, toddignore); a fifth worker took the list from the tail end.
- **Runtime.** Local Docker only (`sg docker -c`, the repo's `compose.yaml` `go` service, golang:1.26-bookworm, todd-go volume, `todd.slice`) on a 4-core host. Up to 15:50 3-5 worker containers ran at once and the host load was 40-63 (mostly these containers, plus other jobs); after that, at the coordinator's request, 2 workers. **No time in `results.jsonl` (`wall`, `secs`) is comparable** with guard or CI times, or with each other across that switch: they were taken under that load. They only served the per-mutant limits.
- **Baseline.** `go test -count=1 ./internal/... ./cmd/...` on the unmutated copy in the same container setup: all green, so a stage-1 failure is the mutant, not the environment. Sample corpus units passed unmutated too.

## Caveats

- **PHP corpus not covered.** The map has no `-tags php` units; lines only the PHP corpus covers (mostly `internal/lang/php`) and kills only it makes are not in this list.
- **Timeouts count as kills** (as in mutago). 11 stage-1 kills were timeouts (limit 60 s + 6x the map time; the tests themselves take well under a second). All 11 were rerun at 16:15 at host load ~1-4 and timed out again, i.e. hangs, like the guard's Q77 confirmation: mentions.go:48, :53 (x2); shape.go:146, :152; units.go:143; covcache.go:607; runner/exec.go:63; runner/run.go:163, :392, :396. They count as `noncorpus`.
- **Flaky kills**: the ~2000 stage-1 failures are not confirmed by a rerun. A chance failure would hide a corpus-only mutant, never invent one. The one corpus kill was rerun: killed again (by a different `/end` checkpoint step, out of the same 19 covering units), and `TestCheckpointCorpus/go/refactor/move-test` passes unmutated.
- **Equivalent mutants** land under "killed by nothing"; they need no unit test, just a look.
- **Coverage is by line (block) and start line**: a multi-line mutant is attributed to its start line, as todd does.
- **killers.json is history, not evidence**: of the 214 mutants it lists with a root first catcher, today's own-package tests kill 213 (likely unit tests added since; the record keeps only the last pass-2 killer and is never cleaned up). It only set the order.
- Files: `results.jsonl` (one line per mutant and stage), `mutants.json` (mutant diffs and covering unit indexes into the map), `harness.py`, `report.py` in this folder.
