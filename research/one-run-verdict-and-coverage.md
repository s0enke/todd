# One run for the verdict and the coverage map (#548)

A production edit runs the affected tests twice: once for the verdict (`go test -json`, batched by package), and again, unit by unit with coverage, when `checkRed` rebuilds the edited tree's map for the unrun-statement check (`runner.UnitsMap(l, c, root, files)`, #260). On 2026-11-12 an edit to `internal/runner/run.go` spent 306 s on the first run and 268 s on the second, mostly on the same corpus units; an edit to `internal/mutation/mutation.go` spent 211 s and 201 s. This note asks whether one run can serve both, and what could make its verdict differ.

Already settled elsewhere, so only linked here:
- why each unit runs in its own process, and why one process can't attribute coverage per test: [per-test-coverage-go.md](per-test-coverage-go.md)
- how coverage follows a unit into the binaries it starts: [cross-process-coverage.md](cross-process-coverage.md), [coverage-map-medium-project.md](coverage-map-medium-project.md)

**Short answer:** Yes, in principle. The units helper already runs each unit as its own process with its own `GOCOVERDIR`, so its run of the affected units has a pass/fail result per unit as well as their coverage. Nothing in Go forces a second run. The documented ways a coverage build changed a test's outcome were fixed in Go 1.20. What is left is timing (a coverage build is slower) and the difference between one process per unit and `go test`'s batched run of a package. Neither has a published measurement for this case, so #548 needs a spike: the corpus verdicts with `after` taken from the units run, against today's, plus the wall time of both.

## 1. Can coverage change a test's outcome?

- **Init order (fixed in 1.20).** Coverage instrumentation changed the order of package variable initialization, so a test passed under `go test` and failed under `go test -cover` ([golang/go#56293](https://golang.org/issue/56293)). It is fixed, and cmd/go keeps the regression script [cover_var_init_order.txt](https://golang.org/src/cmd/go/testdata/script/cover_var_init_order.txt).
- **Forced imports under `-coverpkg` (fixed in 1.20).** Before 1.20, cmd/go made every test binary import every package named in `-coverpkg`, so their initializers (main's too) ran in the directory of the package under test. A `template.Must` on a relative path panicked under `go test -coverpkg=./... ./...` and passed per package ([golang/go#23910](https://golang.org/issue/23910)). The redesign removed the forced import. Its own regression ([#58770](https://github.com/golang/go/issues/58770): packages without tests missing from `-coverpkg` percentages) was fixed without bringing it back.
- **Optimisation.** The one reported `-gcflags=-m` difference under `-cover` ([#56475](https://golang.org/issue/56475)) was a `//line` pragma dropping columns, with the same inlining decisions; fixed for 1.20. Counter statements add nodes to function bodies and could in principle push a function over the inlining budget; no source showed it either way.
- **Not established:** that no other way remains. A claim that `-coverpkg` still runs other packages' `init` after 1.20 ([#36541](https://github.com/golang/go/issues/36541), reported on 1.13.6) was refuted 1–2 and 0–3 in verification, which disproves the source, not the possibility.
- **todd's own cases.** #166 (tests that pass normally fail under the map build) and #204 (`internal/check` tests passed the map's `GOFLAGS=-cover` on to the tools, two data sets always failed in the map) are the ones seen here. Both are closed; the spike is what shows whether any remain.

## 2. Child binaries

`go test -cover` drops counter files from child binaries whose meta hash differs from the test binary's; on purpose, still open ([golang/go#60182](https://github.com/golang/go/issues/60182)). It also overrides a user `GOCOVERDIR` with its own temporary dir ([golang/go#66225](https://golang.org/issue/66225)). Neither affects the units helper: it runs the test binary with `-test.gocoverdir=<dir>` and `GOCOVERDIR=<dir>` and reads the whole dir with `go tool covdata textfmt` itself ([units/main.go](../internal/lang/golang/units/main.go)), so children's counters are kept. What matters for the verdict is the other direction: children inherit `GOFLAGS=… -cover`, which is #204's cause.

## 3. Cost of a coverage build

- **Modes.** `set` and `count` are cheap; `atomic` is "significantly more expensive" ([go.dev/blog/cover](https://go.dev/blog/cover)) and the default under `-race`. No primary source publishes per-mode numbers. A claim of "about 3%" for `set` mode was refuted 1–2.
- **The only measurement found** is a worst case, gnovm, where `-coverpkg` instruments an interpreter's hot loop: 1.24× from instrumentation alone (`TestStdlibs/sort` 22.1 s → 27.5 s), 1.55× for the full coverage CI configuration (424.9 s vs 273.4 s on 4 cores), plus an unmeasured instrumented rebuild ([gnolang/gno#5815](https://github.com/gnolang/gno/pull/5815)).
- **For todd** the per-unit limits of these runs already come from the map's own times (Q84, #396), so a verdict taken from the units run would be timed against coverage-build times, not plain ones.

## 4. One process per unit vs a batched run

The verdict run batches a package's tests into one `go test`; the units run starts one process per unit, at most one per CPU. Two differences follow:
- **Order-dependent tests** pass batched and fail alone, or the other way round. Q62 already accepts this gap for the map and pass 2; taking the verdict from the units run would extend it to `after`.
- **Wall time.** No source compares one per-unit coverage run with a batched plain run plus a per-unit coverage run. On 2026-11-12 the units run of nearly the same corpus units (268 s) took less than the batched run (306 s), but the two sets weren't identical. The spike measures it.

## 5. In-process per-test coverage: not needed

Datadog's dd-trace-go gets the verdict and per-test coverage from one process: it writes a coverprofile snapshot before and after each test and subtracts them per block, with `count` or `atomic` mode, and turns `t.Parallel` off per covered test by setting the parent's private `barrier` field through reflection ([testing.go](https://github.com/DataDog/dd-trace-go/blob/main/internal/civisibility/integrations/gotesting/testing.go), [test_coverage.go](https://github.com/DataDog/dd-trace-go/blob/main/internal/civisibility/integrations/gotesting/coverage/test_coverage.go)). The public `runtime/coverage` API (`WriteCounters`, `WriteCountersDir`, `ClearCounters`) returns an error unless the binary is built with `-covermode=atomic` ([pkg.go.dev/runtime/coverage](https://pkg.go.dev/runtime/coverage)); the Go 1.20 design doc lists clearing counters per test as future work that would require serial tests ([51430 design doc](https://go.googlesource.com/proposal/+show/refs/heads/master/design/51430-revamp-code-coverage.md)). todd already has a process per unit, so none of that is needed for #548. Details: [per-test-coverage-go.md](per-test-coverage-go.md).

## For the spike

1. Take `after` from the units helper's run of the affected units (per-unit `Failed`, and the parsed result), no separate `go test`.
2. Corpus: every verdict equal to today's? Any unit whose result differs between the batched run and the units run is the finding, with its cause.
3. Wall time on the guard host for the two checks above (`run.go`, `mutation.go`): today's two runs against the one.

## Method

Deep-research workflow, 2026-11-12: 5 search angles, 22 sources fetched, 106 claims extracted, 25 verified with three adversarial votes each (20 confirmed, 5 refuted). Sub-question "how do Bazel, Launchable, Teamscale, Ekstazi, STARTS, gotestsum collect per-test coverage in the same run" got answers for Datadog only. Checks against local source used Go 1.24.
