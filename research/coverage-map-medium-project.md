# A per-test coverage map on a medium project

#118 slice 2 builds a map from each top-level test ("unit") to the lines it ran, so that the over-implemented gate's second pass runs only the tests that executed a surviving mutant's line, not the whole suite. Until now it was measured only on todd itself (112 units, map 35.6 s against a 40.8 s suite). This note measures the slice-2 helper (`internal/lang/golang/units/main.go`, uncommitted draft on top of 488c693) on a medium open-source module, and adds a subprocess check on a second one.

**Short answer:** yes, it pays off from the second survivor on. On prometheus/client_golang the map costs 34.8–36.1 s in a fresh shadow copy. That is 1.4–1.5× the 22.5–25.1 s full suite, and 27.2–27.7 s with `-trimpath`. A selected run then takes a median 0.45 s instead of 23.6 s (median speed-up 52×, but 4.7× at the slow 10 % and 1.0× for code reached from package init). With a mean saving of 21 s per survivor, the break-even is 2 survivors. Five hand mutants failed exactly the same top-level tests under selection as under the full suite, and so did two more on hcl that only a child process reaches. Nothing was missed. Four things break or waste time:
1. The helper **overwrites `GOFLAGS`**. On a project whose `TestMain` runs `go build` inside Docker, the child build fails and the unit maps to *nothing*. The helper reports success anyway.
2. **Coverage depends on the run.** A `select` branch and a map-order-dependent `Swap` were covered in some map runs and not in others.
3. **`-test.list` also lists benchmarks**: 54 of 278 units, which run nothing but package init.
4. **No `-trimpath`** on `go test -c`, so every shadow path rebuilds cold and adds 43 MB to the Go build cache (#138).

## Subject and setup

- **Main subject: [prometheus/client_golang](https://github.com/prometheus/client_golang/tree/cc3d26c3366ab1f0f272301d0119bdb3585d8d05) at `cc3d26c3`** (main, 2026-10-21). 45,359 lines of Go, 22,344 of them in tests. 15 packages with tests in the root module (`exp/` and the tutorials are separate modules, so `./...` leaves them out). 278 units (204 `Test`, 20 `Example`, 54 `Benchmark`). The suite takes about 24 s, almost all of it the `prometheus` package (the other packages finish in ≤ 1.2 s). Its tests use `httptest` on localhost only, with no external services, so no package was skipped. It has **no** test that runs a subprocess.
- **Subprocess check: [hashicorp/hcl](https://github.com/hashicorp/hcl/tree/4a347c448ee961e556dde0fad522a996e04c00c0) v2 at `4a347c44`** (2026-10-19). 69,017 lines of Go, 21 packages. `specsuite`'s `TestMain` runs `go build` on `cmd/hcldec` and `cmd/hclspecsuite`, and `TestSpec` runs them ([spec_test.go L18-L60, L94-L103](https://github.com/hashicorp/hcl/blob/4a347c448ee961e556dde0fad522a996e04c00c0/specsuite/spec_test.go#L18-L103)). Its full suite is only 3.35 s (measured, warm cache), too fast to be the main subject.
- Rejected: hcl as the main subject (3.35 s suite); cobra, toml and viper (small, fast suites by reputation, not measured); go-git (large, needs a `git` binary and fixtures). The candidates were judged by line count and one suite run.
- Environment: `golang:1.26` (go1.26.10) in Docker, 4 cores. The module cache lives in the `todd-go` volume and a separate `GOCACHE=/go/covmap-cache`, so that cache growth is mine alone. `GOFLAGS=-buildvcs=false` as in the task. Every run worked on a container-local copy (`cp -a /w <path>`), the stand-in for a shadow copy. Each timed run waited until no container other than the unrelated `ytdl-sub` was running (`idle.sh`). All numbers below were taken that way, so none is contended. One earlier run (32.6 s suite) overlapped another agent's container and is discarded.
- Scripts (in `/tmp/claude-1000/-home-user-projects-todd/26aa5aa8-f01b-46a4-ab5c-4800f8fe4c55/scratchpad/covmap-poc/`, a session scratchpad, so it may be gone): `dock.sh` (docker wrapper), `t.sh` (wall time with `date +%s%N`), `idle.sh`, `suite.sh`, `map.sh` (copy, helper in `.todd-units/main.go`, temp-dir peak polled every 0.5 s with `du`, `du` of `GOCACHE` before/after), `analyze.py`, `select.sh`, `mutate.py`, `mut.sh`, `cmp.py`, `stats.py`, `covprof.sh`, `spec1.sh`, `phase1-3.sh`. The helper variants are in `helper/`: `orig` (byte copy, sha256 `0098d865…`); `timed` (adds phase timers, per-unit `Secs`/`Exit` and `UNITS_PAR`); `fixed` (timed, plus keeping the inherited `GOFLAGS`); `trim` (fixed, plus `-trimpath`). Small results are in `results/` (`*.txt`, `*.tsv`, gzipped maps).

## Measurements

### Full suite vs map build

| What (client_golang) | Runs (wall) | Command |
|---|---|---|
| Full suite | 24.9, 24.0, 25.1 s | `suite.sh`: `go test -count=1 ./...` after one warm-up |
| Full suite with `-cover` | 24.8, 25.8, 24.2 s | `suite.sh -cover` |
| Full suite, adapter flags | 22.5, 24.2, 23.6 s | `select.sh`: `go test -json -trimpath -count=1 -timeout 10m ./...` |
| Full suite, `-coverpkg=./... -coverprofile` | 26.2 s | `phase2.sh` |
| Map, helper as is, **fresh path** (the shadow-copy case) | 34.8, 36.1 s | `map.sh orig … /tmp/{a,b}/proj` |
| Map, timed helper, same path again | 32.4 (first, cold), 27.9, 27.5 s | `map.sh timed run{1,2,3}` |
| Map with `-trimpath`, fresh paths | 32.7 (first ever), 27.7, 27.4 s | `map.sh trim … /tmp/{c,d,e}/proj` |

`-cover` costs nothing measurable here: plain and `-cover` runs overlap. Phase split of a warm map run (timed helper, `PHASES` line on stderr):

| Phase | Warm | Cold | Notes |
|---|---|---|---|
| `go list` + 15× `go test -c -cover -coverpkg=./...` (sequential) | 7.3–7.5 s | 11.8–12.6 s | `-test.list` total 0.1 s |
| 278 units run, `NumCPU`=4 in parallel, each followed by `go tool covdata textfmt` | 19.7–20.4 s | same | The slowest unit is 10.5 s (`TestSummaryVecConcurrency`). |
| of which `covdata` | 37–41 s CPU summed (21.5 s at parallelism 1) | | about 77 ms per call alone. A median unit's test takes 6 ms. |
| Temp dir peak (`/tmp/todd-units-*`) | 229 MB | | 15 instrumented test binaries plus 278 coverdirs |
| `GOCACHE` growth | +0 at the same path; **+43.4 MB at every new path** (two runs, exactly the same) | +40 MB on the first run | With `-trimpath`: +45.8 MB once, then +2.8 MB per new path |

Why every new path is cold: without `-trimpath`, `buildActionID` hashes `dir <p.Dir>` into the action ID ([exec.go L295-L300, go1.26.10](https://github.com/golang/go/blob/go1.26.10/src/cmd/go/internal/work/exec.go#L295-L300)). So each shadow copy compiles the instrumented packages again and stores them under new keys. The cache trims entries only after 5 days unused, checking once a day ([cache.go L337-L349](https://github.com/golang/go/blob/go1.26.10/src/cmd/go/internal/cache/cache.go#L337-L349)), which matches #138's growth. The remaining +2.8 MB with `-trimpath` is probably the `go run` build of the helper itself at a new path (inference, untested).

### Distribution (map run 2; runs 1 and 3 in `analyze-run*.txt`)

| Measure | Value |
|---|---|
| Units | 278 in 15 packages (204 Test, 20 Example, 54 Benchmark); 0 non-zero exits, 0 timeouts (timeout `10m`) |
| Statement lines (from the `-coverpkg=./...` profile) | 7,874; full suite covers 6,047; union of units 6,045–6,047 |
| Covered by the full suite but no unit | 0 in run 2; `registry.go:561-562` in runs 1 and 3 (see Misses) |
| Units per covered line (non-test files) | min 1, median 4, p90 169, max 246 |
| Sum of unit test time | 40.0 s at parallelism 4 (24.5 s at 1); the top 3 concurrency tests are 25 s of it |

The p90 of 169 and the max of 246 come from code that package init reaches. All 54 benchmark pseudo-units, which run no test function, cover the same 181 blocks in package `prometheus`. A line in one of those blocks selects every unit of the package.

### Selection payoff

20 covered lines in non-test files were sampled with `random.seed(118)` (`map-run2-sample.tsv`). Each ran twice with the command `UnitsCommand` builds (`go test -json -trimpath -count=1 -timeout 10m -run '^(A|B|…)$' <pkgs>`, units.go L35-L46 in the slice-2 draft). The full suite with the same flags took a median 23,615 ms (`select.sh`, `stats.py`):

| | Selected run |
|---|---|
| Median | 454 ms (**52×**) |
| Mean | 2,661 ms (8.9×) |
| p90 | 10,998 ms (2.1×) |
| Max | 23,349 ms (1.0×, `go_collector.go:34`, 245 units) |
| Per line (units → ms) | 8→218, 2→224, 1→224, 1→377, 1→394, 2→412, 7→422, 12→424, 1→442, 8→450, 7→458, 1→476, 1→490, 19→568, 35→914, 60→2536, 2→4822, 2→5016, 16→10998, 245→23349 |

Time depends on *which* tests are selected, not on how many: 2 units took 4.8 s (`TestNativeHistogramConcurrency`), 60 units took 2.5 s. Below 1 s, the run is mostly `go test` start-up and linking.

**Break-even** (inference from these numbers): map cost M against a saving S per survivor gives N > M/S. M is 35.5 s as is (27.5 s with `-trimpath`) and S is mean full minus mean selected, 23.6 − 2.7 = 20.9 s. That puts N at 1.7 (1.3), so **2 survivors**. The worst case, a survivor in init-reached code, saves nothing. This leaves out todd running second passes in parallel (#118), where 4 parallel full suites would slow each other more than 4 small selections do; not measured.

### Correctness spot check

Each mutant ran in a copy, once with the full suite and once with the run-2 selection, both with adapter flags and `-timeout 3m`. Failures were read from `go test -json` events (`Action=="fail"`, top-level `Test`), not from text (`mut.sh`, `cmp.py`):

| Mutant | Line, change | Units selected (runs 1/2/3) | Full suite fails | Selection fails | Selected / full (first build of the mutant included) |
|---|---|---|---|---|---|
| M1 | `histogram.go:1644` `return math.MaxFloat64` → `return 0` | 1/1/1 | `TestGetLe` | `TestGetLe` | 2.0 / 25.9 s |
| M2 | `api/prometheus/v1/api.go:650` `epBuildinfo` → `epRuntimeinfo` | 1/1/1 | `TestAPIs` | `TestAPIs` | 0.9 / 21.6 s |
| M3 | `summary.go:547` swap → no-op | 5/7/7 | `TestGoCollectorGC` | `TestGoCollectorGC` | 2.4 / 24.8 s |
| M4 | `go_collector_latest.go:438` `+ tinyAllocs` → `-` | 8/8/9 | `TestMemStatsEquivalence` | same | 2.5 / 23.2 s |
| M5 | `registry.go:970` drop `h.Write(separatorByteSlice)` | 60/60/60 | none (survives) | none | 5.4 / 24.0 s |
| M6 | `registry.go:561` `umc = nil` → `_ = umc` | **0**/1/**0** | none (survives) | none (run 2) | 1.9 / 24.0 s |
| H1 (hcl) | `cmd/hcldec/spec.go:210` `!= nil` → `== nil` | 1 (`TestSpec`, fixed helper) | `TestSpec` | `TestSpec` | 1.0 / 8.0 s |
| H2 (hcl) | `hclparse/parser.go:73` `err != nil` → `err == nil` | 1 | `TestSpec` | `TestSpec` | 1.0 / 2.1 s |

In each of the 8 maps of client_golang, the killing test of M1–M4 was in the selected set (checked by script). H1 and H2 are lines that **only** the child processes run: `TestSpec` is the only unit that covers 916 lines, in `cmd/hcldec`, `cmd/hclspecsuite` and `hclparse`. So the helper's `GOFLAGS=-cover` + `GOCOVERDIR` path works for binaries built in `TestMain`, once the GOFLAGS bug below is fixed.

## Misses and what breaks

No mutant was missed. These are the ways the map went wrong or would go wrong:

1. **`GOFLAGS` replaced: a unit silently maps to nothing (measured, hcl).** `ran` sets `test.Env = append(os.Environ(), "GOFLAGS=-cover", …)`, and the later entry wins, so the inherited `GOFLAGS=-buildvcs=false` is gone. `TestMain`'s `go build` then fails in the container with `error obtaining VCS status: exit status 128` (git refuses the copy's ownership, the same problem as [shadow-copy-with-git.md §6](shadow-copy-with-git.md)). `TestSpec` exits 1 after 0.2 s, and `covdata` prints `warning: no applicable files found` but **exits 0**. The helper reported success with `Ran: null` (`spec1.sh`, `map-hcl.err`). With `GOFLAGS="$GOFLAGS -cover"` the unit passes and covers 1,115 blocks (`map-hcl-fixed.json`). Two lessons: keep inherited `GOFLAGS`, and don't trust a unit that exited non-zero while mapping. The helper already has `Exit` in hand. Its own comment says the result "does not matter here", but for coverage it does.
2. **Coverage depends on the run (measured).** `registry.go:561-562` (`umc = nil; break`), in the `umc` branch of the inner `select` in `Gather`, was covered in 1 of 3 map runs (by `TestGatherDoesNotLeakGoroutines`). With map 1 or 3, M6 gets 0 units. `summary.go:547` (`quantSort.Swap`) was covered by 5–7 units, and which ones changed from run to run (`ExampleNewConstSummary`, `TestNewConstSummaryWithCreatedTimestamp`, …). The cause is in the code: `summary.go:727` ranges over a map, whose order Go randomises, and `sort.Sort` at L735 calls `Swap` only when that order is wrong. Concurrency tests (`TestGoCollectorConcurrency`) also differ between two runs of the same binary (`covprof.sh`). The safe side holds here: a missing unit gives a survivor that gets rechecked before a deny ([#118 design](https://github.com/s0enke/todd/issues/118)). It costs time and, at worst, a false block, never a false allow.
3. **Benchmarks as units (measured).** `-test.list` prints tests, then benchmarks, fuzz targets and examples ([testing.go L2509-L2534, go1.26.10](https://github.com/golang/go/blob/go1.26.10/src/testing/testing.go#L2509-L2534)). Benchmarks run only under `-test.bench` ([benchmark.go L693](https://github.com/golang/go/blob/go1.26.10/src/testing/benchmark.go#L693)). So the 54 `Benchmark*` units run package init and nothing else. That costs 54 process starts and 54 `covdata` calls (≈ 4 s CPU, inference from 77 ms per call), and it inflates the unit lists of init-reached lines. Under `UnitsCommand` they are harmless, because `-run` matches no benchmark. Fuzz targets run their seed corpus under `-run` and should stay (per `go help testflag`; not tested here).
4. **Granularity is the coverage block, not the line.** `histogram.go:1643` is a comment, yet it is "covered" because the block spans it. mutago reports `.go` lines, but in hcl the profile names `hclsyntax/scan_tokens.rl` and `scan_string_lit.rl` (`//line` directives in generated Ragel output). A mutant in `scan_tokens.go` matches no map entry (inference from the map; no such mutant was tried).
5. **Init-reached code selects everything (measured).** 18 of 54 non-test files in client_golang contain blocks that ≥ 90 % of the unit-seconds touch (`registry.go`, `value.go`, `process_collector*.go`, `internal/go_runtime_metrics.go`, …). A survivor there saves nothing. This is correct, not a flaw (microRTS found the same; see `reports/Distributed coverage across stacks.md`).

None of client_golang's tests uses `TestMain`, embedded files (`Embedded` is empty) or a subprocess, so those risks were tested only through hcl (`TestMain` + subprocess, works after the fix).

## Scaling

- **Units dominate, not packages.** Build time grows with packages: 15 sequential `go test -c` calls, each linking all of `./...` instrumented, 7.3 s warm. Run time grows with units times (process start + 77 ms `covdata`), plus the slowest test. At 278 units the fixed cost per unit (~80 ms) is already 22 s of CPU.
- **CPU-bound** (measured, `UNITS_PAR`): parallelism 1 gives 53.9 s, 2 gives 34.9 s, 4 gives 27.5–27.9 s and 8 gives 32.0 s. Summed unit time grows with parallelism (24.5, 26.7, 40.0, 62.0 s), and so does summed `covdata` time (21.5, 25.4, 41, 84 s). Units compete for the 4 cores: client_golang's concurrency tests use all of `GOMAXPROCS` themselves. `NumCPU` is the right cap, and more is worse. The disk-backed overlay `/tmp` played no measurable part (229 MB written).
- **`covdata` could mostly go (measured, with one limit).** With `-test.coverprofile` the test binary writes the text profile itself. On 11 units of `prometheus/internal` that took 49 ms against 765 ms, and on 60 units of `prometheus` 21.7 s against 24.7 s. The covered-block sets were identical except for one concurrency test. **But it drops the coverage of child processes**: hcl's `TestSpec` gave 0 blocks against 1,115. `ProcessCoverTestDir` keeps only pods whose meta-data hash is the test binary's own ("just in case there are multiple instrumented executables in play", [testsupport.go L82-L95, go1.26.10](https://github.com/golang/go/blob/go1.26.10/src/internal/coverage/cfile/testsupport.go#L82-L95)). A safe split is `-test.coverprofile` when the coverdir holds a single `covmeta.*` file, and `covdata` when it holds more (the files are counted, not parsed). Untested.
- **Building in parallel.** The 15 `go test -c` calls run one after another. `go test -c -o <dir>/ ./...` builds several test binaries in one go command (Go 1.21+; untested here), which would run the build phase in parallel.
- **Slice 3: a cache keyed by covered-file hashes** (report recommendation 6), estimated from map run 2 with `stats.py`. After a one-file edit, only the units whose `Ran` touches that file need remapping. For 34 of 54 non-test files that is under 10 % of unit-seconds (median 0 %, a handful of units). For the 18 init-reached files it is ≥ 99 %. So slice 3 saves most of the 20 s run phase for most edits and nothing for edits in core files. The build phase (7.3 s warm) stays either way, because with `-coverpkg=./...` every test binary links every package and must be rebuilt after any edit. Line numbers shift after an edit, so entries for the edited file are stale anyway (inference). With `-trimpath` that rebuild is warm except for the changed package.

## Recommendations for todd

1. **Keep inherited `GOFLAGS`** in `ran` (`GOFLAGS=<inherited> -cover`). Treat a unit that exits non-zero, or whose coverdir holds no pod, as *unmapped*. Its package's lines then select all tests (the run-everything fallback; recommendation 4 of the coverage report). Use the exit code, which is a structured source, not covdata's warning text.
2. **Add `-trimpath` to `go test -c`.** Measured: a fresh shadow path goes from 34.8–36.1 s to 27.4–27.7 s, and cache growth per map from +43 MB to +2.8 MB. `UnitsCommand` already passes `-trimpath`. Coverage file names are import paths either way (the map was unchanged).
3. **List only units `-run` can run.** Take `Test*`, `Example*` and `Fuzz*` from the AST of `TestGoFiles`/`XTestGoFiles` (`go list` already gives the files), or apply Go's own prefix rule to `-test.list`. Not benchmarks.
4. **A line no unit covers runs the full suite**, never "no tests". Union coverage alone isn't enough to decide that, because coverage depends on the run (M6). An empty selection is exactly where the map can be wrong.
5. **Timeouts**: none hit at `10m`. Set the per-unit timeout from the full-suite timeout, since one unit is never slower than its package. A unit that times out is unmapped (rule 1). Whether a timed-out binary still writes counters is an open question.
6. **Parallelism**: keep `NumCPU`. Run the build phase in parallel before raising unit parallelism. Next win: `-test.coverprofile` for units without child processes (−70 ms per unit).
7. **When to build the map**: only after the first pass leaves ≥ 2 survivors, or when the map from slice 3 is already fresh. At 1 survivor the full suite is cheaper (23.6 s against 27.5–36 s).
8. **#138**: the map adds nothing to the cache at a known path with `-trimpath`. The unbounded growth comes from fresh paths and mutant builds. An explicit `go clean -cache` or a size cap is still needed for mutants.

## Open questions

- How do 4 parallel second passes compare, full suite against selection, on a CPU-bound suite like this one? Not measured.
- Does a unit killed by `-test.timeout` write coverage counters? `covdata` would then see a partial pod.
- `.rl`/`//line` files: map them back to the generated `.go` file (the profile only has the directive's file) or fall back to the full suite for that package?
- `go test -c -o dir/ ./...`: speed-up and behaviour when two packages share a name.
- How often should the map be refreshed in full (the Datadog/TIA "periodic full run"), given coverage that depends on the run?
