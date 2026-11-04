# Hang tests: put the hang inside the code, bound it twice

Mutation tools test their own hang handling by hanging inside the code under test, not in a wrapper. cargo-mutants uses a sleep-paced poll loop that never ends once its `should_stop -> false` mutant is active. StrykerJS uses a CPU-bound loop (`n--` → `n++`) caught by a hit counter. So the rewrite of `TestPass2HangingMutantStopsAtItsTestsTime` (a busy loop in the test binary instead of `sleep 600` in the exec prefix) follows the common pattern.

The tools keep these tests fast with short inner limits (2.9–8.1 s in cargo-mutants, 0.1 s in mutmut) or with no clock at all (Stryker's hit counter). cargo-mutants also puts a second, independent outer bound around each hang test, plus a bound inside the fixture, so a broken limit fails the test instead of hanging it. Its authors still call these timeouts brittle on slow CI.

In Go, `-test.timeout` is a `time.AfterFunc` alarm. When it fires, the binary dumps all goroutines and panics with `test timed out after <d>`. The binary exits 2 and `go test` exits 1, so **the exit code can't tell a runner timeout from a failing test**. Gremlins is the Go tool whose design fits todd. Its outer `context.WithTimeout` watchdog is the only source of a "timed out" verdict, decided from `ctx.Err()`, and `go test -timeout` is set 2 s later as a backstop that should never win. go-mutesting has no outer watchdog, so a hang counts as killed.

The second question, how tools treat mutants of timing code (sleep durations, deadlines, backoff) and fake clocks, produced no verified claims. It needs its own pass.

Research date 2026-11-04. Sources are primary (tool repos at their main branch, Go source) unless marked. It builds on `reports/Load informed test timeouts.md` and does not repeat it.

## How the tools fake a hang in their own tests

| Tool | Where the hang is | Kind | How the test stays bounded |
| --- | --- | --- | --- |
| cargo-mutants (HEAD 6c720ae) | fixture crate's code under test (`testdata/hang_when_mutated`) | poll loop with 100 ms sleeps, endless under the mutant | inner `--timeout 2.9` or `-t 8.1 --build-timeout=15.5`; outer assert_cmd `OUTER_TIMEOUT` = 60 s; inside the fixture, a 60 s self-panic or 600 × 1 s sleeps ([tests/main.rs, testdata](https://github.com/sourcefrog/cargo-mutants)) |
| StrykerJS (master) | the code under test (`timeout-on-infinite-loop.it.spec.ts`) | CPU-bound loop (mutant 20: `n--` → `n++`) | hit counter: the instrumented code throws "Hit count limit reached" at hitLimit = 10; mocha's own timeout is off ([spec](https://github.com/stryker-mutator/stryker-js/blob/master/packages/mocha-runner/test/integration/timeout-on-infinite-loop.it.spec.ts)) |
| mutmut (tests/workers/test_timeout.py, 2026-09) | a forked child process | `time.sleep(60)` | a 0.1 s registered timeout; polls `waitpid(WNOHANG)` every 0.1 s, for at most 5 s ([test_timeout.py](https://github.com/boxed/mutmut/blob/main/tests/workers/test_timeout.py)) |
| Gremlins (HEAD b48a4aa) | none | none | the executor tests check only the `-timeout` argument and the context deadline; no test reaches the `TimedOut` branch, and the process-group kill has no test |
| go-mutesting | none | none | one fixed `-timeout` (default 10 s) for every mutant; exit 1 = killed; `// TODO timeout here` in main.go |

cargo-mutants' main mutant-hang test is `#[ignore]`d because it can leak compiler processes. Its docs describe the typical hang as a mutated loop exit condition that never becomes true ([mutants.rs/timeouts](https://mutants.rs/timeouts.html)). todd's `for calc.Add(2, 3) != 5 {}` is that shape, except that the loop sits in the test and calls the mutated function.

## What `go test -timeout` does

- `testing.(*M).startAlarm` arms `time.AfterFunc(timeout, …)` in its own goroutine ([testing.go](https://go.dev/src/testing/testing.go)). When it fires, it writes profiles, sets `debug.SetTraceback("all")` and panics with `test timed out after <d>`, followed by `running tests:` (each running test with its elapsed time; added around Go 1.20).
- The timeout path never sets an exit code. The binary dies of the panic (exit 2), and `go test` reports FAIL and exits 1. Seen in [golang/go#41084](https://github.com/golang/go/issues/41084): `panic: test timed out after 10s … exit status 2 FAIL`. The default is 10 min; 0 turns it off. If the binary still hasn't exited at timeout + 1 min, cmd/go kills it ("Test killed with quit: ran too long"; from verifier notes, not a quoted source).
- **Inferred, not run:** the alarm fires the same way for a busy loop, a sleep and a blocked hang. The timer goroutine runs independently, a pending timer stops the "all goroutines are asleep" deadlock check, and since Go 1.14 async preemption lets it run while another goroutine spins in an empty `for {}`, also at GOMAXPROCS=1. The runtime's own `preempt.go` test program checks that `for {}` shape for GC. This doesn't hold with `GODEBUG=asyncpreemptoff=1` or on ports without signal preemption.

## Telling a runner timeout from a watchdog timeout

Gremlins ([executor.go](https://github.com/go-gremlins/gremlins/blob/main/internal/engine/executor.go), v0.6.0, main 2026-03-30):

- It wraps `go test` in `context.WithTimeout(testExecutionTime)` and runs it with `exec.CommandContext` and a process-group kill.
- It checks `errors.Is(ctx.Err(), context.DeadlineExceeded)` first: then the verdict is TimedOut. Otherwise exit 1 → Killed, 2 → NotViable, anything else → Lived.
- It never parses output. The code comment says go test "doesn't make it easy to distinguish failures from timeouts".
- The inner `-timeout` is set to `testExecutionTime + 2 s`, so the watchdog fires first. The deadline also covers compile time, so the real margin is larger. If the inner panic ever won, the mutant would count as Killed (inferred).

go-mutesting ([test-mutated-package.sh](https://github.com/avito-tech/go-mutesting/blob/master/scripts/exec/test-mutated-package.sh), avito-tech HEAD 9ce5f73, same as zimmski's) reads only the exit code: 0 survived, 1 killed, 2 skipped. A hang that panics on `-timeout` is therefore killed (inferred).

## What fits todd

todd already matches some of this, and parts of it are changing under #396 and #399.

- **The rewrite of the hang test is sound.** A busy loop inside the test binary exercises the runner's own `-timeout`, which is the stop that limits from the coverage map now set. A `sleep` in the exec prefix can only exercise the watchdog. Keep a separate test for a hang before the runner starts (the exec prefix, the build), because only the watchdog catches those.
- **Bound it twice, as cargo-mutants does.** The plumbing test already has an outer bound: the 90 s check against a 3 min test timeout. A bound inside the fixture would stop a broken limit from leaving an orphan behind: the loop gives up after, say, 60 s and fails.
- **todd uses both signals, and they disagree in kind.**
  - The watchdog sets `timedOut` from its own timer (`runWithin`): structured, the way Gremlins does it.
  - A runner timeout is recognised by the output prefix `panic: test timed out` (`internal/lang/golang/golang.go:54`). That is the Q49 debt already recorded in `research/00-decisions.md`.
  - The research found no structured replacement in Go's exit codes. Whether `go test -json` (test2json) marks a timeout panic in its own field is open.
- **Who should fire first.** Gremlins lets the watchdog fire first, so the runner never decides. Since #396, todd deliberately does the opposite: the runner's limit is shorter, so build time never counts against a mutant. That's a valid choice. It means todd depends on the text match above for most mutant timeouts, so replacing that match gets more important.
- **Load.** cargo-mutants' authors call short hang-test timeouts brittle on slow CI. With todd's tighter limits from #396, the hang test itself and pass 2 are both more exposed to #397.

## Open questions

1. Does `go test -json` emit a structured event or field for a `-timeout` panic, so todd could drop the Q49 text match?
2. Angle B, unanswered: how do tools and papers treat mutants of duration constants and timing arithmetic (`time.Sleep`, `context.WithTimeout`, backoff, tickers)? Are "slower but not hung" mutants counted as timeout kills? Do any tools recommend fake clocks or `testing/synctest`?
3. In a constrained container at GOMAXPROCS=1, does the alarm reliably fire for todd's empty-body loop within the budget? Untested here (a Docker run was denied).
4. How PIT, Stryker.NET, Infection and mull test their own timeout paths: not covered by verified sources.

## Caveats

- 25 claims were verified with three votes each: 23 confirmed, 2 refuted.
- Several verifiers found citation slips: the quotes came from sibling files in the same repo, for cargo-mutants (tests/main.rs) and Gremlins (executor_test.go). The content was confirmed, but those URLs point at the directory or a neighbouring file.
- Gremlins' default coefficient is 5 upstream and 3 in the singhnishant94 fork at v0.18.0, whose version numbers don't match upstream's.
- The exit codes (binary 2, go test 1) and the +1 min backstop come from verifier knowledge and one 2020 issue, not a fresh run.
