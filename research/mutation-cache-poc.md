# Mutation cache PoC: which rule may skip or reorder a mutant's run? (#207)

#207 wanted to cache "mutant M was caught by test U" across checks, because the over-implementation gate re-runs every mutant changed since HEAD at each edit, and `check.go`'s mutants meet the slow root scenario tests (the gate needed `TODD_MUTATION_TIMEOUT=9m`). The PoC compares rules on real trees with todd's own code: the units helper builds the coverage map, mutago lists the mutants (`--exec=true`, see [one-pass-poc.md](one-pass-poc.md)), `covcache.Stale` and `lang.Shape` judge staleness, `judge.ApplyDiff` applies each mutant, `Go.UnitsCommand` runs each unit. The truth is a real run of the mutant against the units covering it.

**Short answer:** reuse a stored result only with three staleness rules, and it still saves little on real commits. **Trying the last killer first** saves most of the runs and can never be wrong. Q68 picks it.

The code is on the branch `poc/207-mutation-cache` (`poc/mutation-cache/`): `run.sh` + `main.go` (fixture), `replay.sh` + `replay/main.go` (real commits). Runs: 2026-10-26, through `TODD_EXEC` on the shared host (12 cores).

## Rules compared

| rule | reuses | when |
|---|---|---|
| ours | "caught by U" (a red test failure only) | the mutant's function body is the same and `covcache.Stale` does not list U |
| ours + fix 1 | same | staleness from the coverage of U's run *with the mutant in place* |
| ours + fix 1 + deps | same | also stale: U's test binary links a package with a change the map cannot see (outside function bodies, or a non-Go file in its dir), by `go list -deps -test` |
| + Go.Tests | same | a test-file edit makes only the changed tests stale, not the whole package, when nothing but tests changed (`Go.Tests`, `Go.NonTests`) |
| StrykerJS | caught and not caught | one killing test's source unchanged and still covering; others: no covering test new or changed |
| PIT | caught and not caught | the mutated file unchanged; kill: a killing test unchanged and still covering; survivor: covering tests unchanged |
| mutmut | caught and not caught | the function's body unchanged |
| exact | caught and not caught | every file of the tree unchanged |
| last killer first | nothing | runs the previous killer first; if it stays green, the rest as today |

Tool rules follow [mutation-result-cache.md](mutation-result-cache.md), modelled on Go.

## Fixture: 18 scenarios (measured)

A module with packages `calc`, `p`, `q`, `r`, a command `cmd/neg` that a test starts with `go run`, and two copies of a dependency for a `replace` upgrade. Each function has one test that alone catches its mutants. 1082 mutant checks:

| rule | mutant runs | lets bug through | false block |
|---|---|---|---|
| no cache | 1082 | 0 | 0 |
| ours | 677 | 8 | 0 |
| ours + fix 1 + deps | 733 | **0** | 0 |
| StrykerJS, PIT, mutmut (first 11 scenarios, 311 checks) | 41 / 90 / 35 | 14 / 12 / 16 | 2 / 1 / 3 |

Where a rule was wrong:
- **11, the mutant opens a path:** with the mutant, TestS runs `fallback`, which the unmutated run never did; `fallback` then changes. Plain ours reuses wrongly; fix 1 (coverage of the mutated run) sees it. Predicted by ReMT's condition 2.
- **12-15, a change in another package the test never runs code of:** a const inlined into `q.Clamp`, a var literal read by `q.Retries`, an embedded file of `p`, `p/testdata` read by `q`'s test. `covcache.Stale` misses all four; the deps rule catches them (15 only because `q` imports `p`: a test reading another package's testdata without importing it stays a gap). The same gap applies to #194's affected-test selection.
- **4-9, one test blinded through a helper, testdata, const or child:** the tool rules check only the killing test's own source, never what it runs.
- **9, 10, an old "not caught" reused:** the tool rules block a correct edit; ours never caches survivors.
- **8, child process:** `go run` inside the module is covered (the units helper passes `GOFLAGS=-cover` and `GOCOVERDIR`), so ours was right. Children it cannot see: [cross-process-coverage.md](cross-process-coverage.md).
- **17, dependency upgrade:** `go.mod` is a file in no package dir, so the map is rebuilt: right, but expensive.

## Replay: 8 real commits (measured)

The #194 branch from `89ce342` to `f94fb69`, each commit one edit, the cycle start `89ce342`. Mutants: those in functions changed since the cycle start (functions, not lines: the real gate keeps only changed lines, so it sees fewer survivors), 12 per tree, sampled by hash so the same mutants recur. Pass 1 runs the mutant's own package (mutago's pass); only its survivors reach pass 2, one covering unit at a time in map order until one is not green. 243 units in todd's map. 64 minutes.

| rule (pass 2) | unit runs | saved | wrong |
|---|---|---|---|
| no cache | 1517 | – | 0 |
| **last killer first** | **408** | **73%** | 0 (never reuses) |
| ours | 1177 | 22% | 0 |
| ours + fix 1 + deps | 1302 | 14% | 0 |
| ours + fix 1 + deps + Go.Tests | 1095 | 28% | 0 |
| exact | 1517 | 0% | 0 |

- Pass 1 caught 43 of 96 mutants. Of pass 2's 53, 18 were not caught; they cost 108 unit runs in total (few units cover them).
- Caught mutants whose killer comes late in map order cost 1409 of the 1517 runs. Last killer first cuts them to about 300.
- Reuse saves little because almost every commit edits `scenario_test.go` (the whole root package goes stale), `check.go` is a hub most scenario tests run, and one commit changed `lang.Shape`, which every test binary links (the deps rule then marks all stale, correctly).
- The baseline understates todd today: pass 2 runs **all** covering units of a mutant in one run (`unitsResult`), not one at a time until a kill. So last killer first gains more than measured.
- Fail fast (#185): in this mutant order the deny was decided only near the end (for example after 103 of 105 runs). Survivors are cheap, so running the mutants with the fewest covering units first would decide a deny early.

## What this means for todd

- #207 slice 1: last killer first (Q68). It needs the failing units of a run from the structured test events, the same per-unit seam #219 needs.
- Reuse only if a measurement later asks for it, and then with fix 1, the deps rule and per-test staleness.
- `covcache`: a test-file edit could make only its changed tests stale (`Go.Tests`), which helps the coverage map on every test edit.
- #194: a change to an embedded or testdata file of package `p` does not select `q`'s tests that depend on it (scenarios 14, 15).
