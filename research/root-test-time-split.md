# Root test time: corpus, plumbing and e2e (#726)

Window: the guard log `~/.cache/todd/hook-metrics.jsonl` from 2026-11-09 00:00 to 2026-11-16 21:25 CET. That is the point where the log's `package time` rows add up to the issue's figures: 1,227.5 root minutes out of 2,632.2. By 2026-11-17 15:07 the same sums were 1,257 of 2,698. All guard numbers are minutes on the guard host. Local timings are used only as ratios within one run.

## What the 1,227 / 2,632 figure measures

`package time` rows are only written by `runner.UnitsRun` (the `logPackageTimes` call). In this window:

- **96 %** of them come from pass-2 mutant runs (`-failfast` while-loops): 1,178 of 1,227 root minutes.
- 49 root minutes come from batched pass-1 runs. Only 29 of the 594 batched calls that included the root wrote a package-time row.
- Coverage runs (`go run ./.todd-units/main.go`) and the `go test ./...` runs (dirty tests and the full suite) write none.

So the figure is the time the **root test binary ran during pass 2**. It does not include:
- building the binaries;
- pass 1;
- the coverage map.

The table therefore has two kinds of column:
- **tool-run minutes**: the wall time of each guard tool call, split across groups (method below);
- **package time**: the issue's measure, given for pass 2 and batched.

## Table

Guard minutes for 2026-11-09 to 11-16 21:25. Tool-run minutes are estimated splits; package time is measured per package and split by group within each call.

| group | batched (pass 1), tool-run | coverage, tool-run | pass 2, tool-run | pass 2 + batched, **package time** | dirty/full `go test ./...`, tool-run | all kinds, tool-run | guard host per run, s ¹ | local per run, s ² | tests now | leaf tests in window ³ |
|---|--:|--:|--:|--:|--:|--:|--:|--:|---|---|
| corpus Go (`TestCorpus`, `TestCorpusIntegrity`) | 1,071 | 349 | 1,407 | 442 | 58 | **2,885** | 1,392 | 53.6 for 6 samples (guard host 57.9) | 109 subtests + integrity | 109 |
| checkpoint corpus (`TestCheckpointCorpus`) | 460 | 173 | 626 | 165 | 29 | **1,288** | 691 | 24.0 for 2 samples (guard host 27.5) | 69 subtests | 69 |
| PHP corpus (`corpus_php_test.go`, `-tags php`) | 0 | 0 | 0 | 0 | 0 | **0** | not run | not measured ⁴ | 9 funcs, 47 fixture files | same |
| plumbing (`plumbing_test.go`, `detectionmap_test.go`, `passtwomap_test.go`) | 372 | 181 | 543 | 157 | 40 | **1,136** | 225 | 202 | 6 | 34–44 |
| e2e (`e2e_test.go`) | 165 | 94 | 1,050 | 463 | 30 | **1,339** | 119 | 94 | 12 funcs / 13 leaves | 54–71 |
| other root | 0 | 0 | 0 | 0 | 0 | 0 | – | – | 0 | – |
| **root total** | **2,068** | **796** | **3,626** | **1,228** | **157** | **6,648** | 2,427 | | | |
| other packages | 385 | 113 | 1,452 | 1,405 | 200 | 3,555 | | | | |

How often the guard ran each group in the window, counted as calls that included it:
- **pass 2** (7,660 calls, 3,063 of them with root): e2e 2,801, plumbing 591, corpus Go 558, checkpoint 431.
- **batched** (2,195 calls): corpus Go 540, plumbing 519, checkpoint 511, e2e 488.
- **coverage**: all 660 runs, weighted.

¹ Each unit's `Elapsed` in the guard's coverage map, summed (every unit runs alone, with coverage, on the guard host). Map: `~/.cache/todd/80c8e5d1…/coverage-map.json` from 2026-11-17 00:16, which has today's root test set. The maps are rewritten often and vary by about 1.5× between them: the 11-17 14:06 map has corpus Go at 1,727 s and checkpoint at 986 s.
² Local Docker, `go test -json`, at load 15–22 on 4 cores (run 2, 15:52–15:55). The corpus samples ran with `-parallel 1`: amber/missing-function, red/breaks-passing-test, over-implemented/extra-branch, refactor/rename-test, tampering/delete-check, refactor-prod/rename-local, plus two checkpoint subtests. Plumbing and e2e ran as one `-skip '^(TestCorpus|TestCheckpointCorpus)$'` run. At this load the serial local times come to 0.91× the guard host map.
³ Root leaf tests in the guard's maps on 11-09, 11-13 and 11-15. Plumbing and e2e were 5–10× larger in root during the window. Since then most of them have moved into packages (#756 and earlier), so their **current** cost is much smaller. On today's map, corpus Go plus checkpoint is **86 %** of the root's per-run time (2,083 of 2,427 s).
⁴ The guard's `TODD_EXEC` runs the `go` service without `-tags php`. CI's `make check` → `make test` doesn't run it either. Only `make corpus-php` runs it, by hand. The `todd-php` image isn't built on this machine, and I didn't build it, to keep the load down.

### Reading the table

- **Pass-2 package time** (the 1,227): e2e 463 (38 %), corpus Go 442 (36 %), checkpoint 165 (13 %), plumbing 157 (13 %).
  - e2e dominates because the coverage map credits the todd binary's code to e2e tests: they run in 2,801 of the 3,063 pass-2 calls that include root.
- **Tool-run minutes, all kinds**: corpus Go 43 %, checkpoint 19 %, e2e 20 %, plumbing 17 % of 6,648 root minutes.
  - For batched pass 1 alone, the corpus (Go plus checkpoint) is 74 % (1,531 of 2,068).
- Of the 3,626 pass-2 tool-run minutes credited to root, only 1,178 are the root test binary running.
  - The rest goes to: building the root test binary per mutant (cache misses for the mutated package and everything above it); `TestMain`'s `go build ./cmd/todd` (this one is inside package time); other packages in the same call; and contention between parallel pass-2 slots.

## Corpus: inner tool runs vs todd's own logic

**Method**
- Each sample scenario ran alone (`-parallel 1`) in its own `go test` with `TODD_METRICS` set.
- `runner.LoadConfig()` picks that up, so the in-process `check.Check` / `check.CheckTree` and the `todd result` binary log every inner `tool run` (argv, ms, end time).
- Per scenario I took the union of the inner runs' `[end − ms, end]` intervals and compared it with the subtest's `Elapsed`.
- I split the in-check part from the rest using the `check` rows' intervals.

**Result.** The same 8 scenarios, run twice:

| run | load (1-min) | scenario time | inner tool processes | todd logic, git, harness |
|---|---|--:|--:|--:|
| 1 (15:12–15:17) | ~40–50 | 189.4 s | 184.0 s (**97.2 %**) | 5.4 s (2.8 %) |
| 2 (15:53–15:55) | 15–22 | 77.6 s | 75.5 s (**97.3 %**) | 2.1 s (2.7 %, ~0.26 s per scenario) |

By tool, as a share of scenario time in run 2 (run 1 in brackets):

| tool | run 2 | run 1 |
|---|--:|--:|
| coverage helper (`go run .todd-units`, plus `go test -coverprofile`) | 33.5 % | 25.9 % |
| `go test` (units, pass 2, dirty/full) | 30.2 % | 32.5 % |
| mutago | 28.4 % | 34.1 % |
| `go list -deps` | 5.0 % | 4.5 % |
| `go version` / `go env` | ~0 % | 0.2 % |

- **Verdict side vs test-result side** (corpus Go, run 2): the in-process check takes 48.7 of 53.6 s (91 %); `todd result` after each step takes 4.9 s (9 %). Both sides are about 97 % tool time. In run 1 the check share was 87 %.
- Checkpoint scenarios are a single `CheckTree` (no `todd result`): also 97 % tools.
- **Hardly any of the inner time is fixture tests running.** The units runs inside the samples that logged `package time` ran their fixture tests in 0.06 s in total. The inner time is Go toolchain work (compile, link, vet, mutago's per-mutant builds) and process start.
- **Cross-check on a parallel run** (`TestCorpus` + `TestCheckpointCorpus`, `-parallel 4`, load 43–63; stopped after 96 subtests because of the load): the inner tool-process time came to **124 %** of the subtests' time. Inner runs overlap across pass-2 slots, so a per-scenario union can't be taken there. This agrees with the serial result (tools ≥ the whole step) and doesn't contradict it.
- **In guard minutes:** about 97 % of the corpus's 4,173 tool-run minutes (corpus Go plus checkpoint) is real Go toolchain and mutago work inside the steps. Todd's own logic, git and the harness are about 3 % (~125 min).
  - On top of that comes the cost of building the root test binary in each guard call. That is root overhead, not corpus logic.
  - A toy adapter replaces the 97 % part. The 3 % is what a toy corpus would still pay.

## Method (guard attribution)

1. **Classifying the calls.** Every `tool run` row is classified by its argv:
   - `st=0; while …` without `-failfast` = batched;
   - with `-failfast` = pass 2;
   - `go run ./.todd-units/main.go` = coverage;
   - `go test … ./...` = dirty tests (`-run`) or the full suite.

   Mutago calls never run root tests (the root has no production code), so they are left out.
2. **Groups.** A group is a top-level test name mapped to its file in the root `*_test.go` files of every main commit from 11-05 on (`git show`): 125 names. `TestCorpus` and `TestCorpusIntegrity` are corpus Go; `TestCheckpointCorpus` is the checkpoint corpus.
3. **Weights.** Weights are per-unit guard host times from the guard's coverage/head maps in `~/.cache/todd/*/` (13 maps from 11-08 to 11-17). Each row uses the newest map older than it. The empty 11-16 maps are skipped.
4. **Splitting a call.**
   - Batched and pass-2 calls are while-loops of `(pattern, packages[, limit])`. Each `go test` call's `-run` levels are matched against the map's units per package.
   - A call's weight is its slowest package's matched time plus 2 s.
   - Within a call, the time is split across packages, and the root's share across groups, in proportion to matched unit time.
   - Dirty runs are split by the `-run` names across all packages. Coverage and full runs are split by the whole map.
5. **Package time.** Each root `package time` row is paired with the batched or pass-2 row that includes root and comes just before it. The gap is at most 48 ms, median 0.4 ms. The row's `actual_ms` is then split across groups by that call's root weights.

## Caveats

- **The tool-run split is an estimate.** Weights come from per-unit times on the guard host, but:
  - `-failfast` and the loop's `break` skip later calls when a mutant is caught;
  - the corpus subtests run in parallel within a call;
  - build time isn't proportional to test time.

  The package-time column is the measured one, but it also has a gap: `packageTimes` keeps only the **last** root `go test` of a call (map key). In the 617 pass-2 and 411 batched calls with more than one root pattern, root package time is undercounted.
- **Coverage runs are split by the full map.** Most of them are incremental (`only.json` isn't in argv), so which units actually ran is unknown. The root share is likely right (root tests are almost always affected), but the corpus vs plumbing/e2e mix may not be.
- **The local timings are noisy.**
  - Run 1 ran at load 40–63 (the #727 workers plus my own run). There, plumbing and e2e took 2.2× and 1.8× their guard host times, and the parallel corpus 6.5×. `TestExecPrefix` failed once there on its 2 s `TODD_TEST_TIMEOUT` (amber/timeout); it passed in run 2.
  - Only run 2's times are in the table. The parallel full-corpus run is used only for the 124 % ratio.
- **The inner split comes from 8 local scenarios** (6 corpus Go, 2 checkpoint), not from the guard host. It was steady across the two runs (97.2 % and 97.3 %), but the legacy and over-implemented scenarios with many mutants weren't sampled serially. They are likely even more tool-bound.
- **PHP corpus: no local timing.** It costs the guard and CI nothing today, and Codeception's inner cost wasn't measured.
