# Concurrency and hang handling: tooling vs custom

Research date 2026-12-17. Sources are Go source at tag go1.26.11 (and go1.27.3 where marked), golang/go issues, and the libraries' own repos. Experiments marked **run here** ran with go1.26.11 linux/amd64 in a scratch module, not in todd. Prior-art rows taken from `reports/Load informed test timeouts.md` were not re-fetched.

## Summary

Tooling covers it. todd only needs to wire it in.

- **Deadlock class:** no analyzer or runtime check catches RLock→Lock in a real todd test. The no-lock #1427 design removes the class. Unit-test the scheduler in `testing/synctest` bubbles: channel and WaitGroup deadlocks fail at once, mutex deadlocks do not. For any mutex todd keeps, `sasha-s/go-deadlock` in test builds catches it on the first run (4 ms, run here).
- **Bounded parallelism:** use stdlib `WaitGroup` plus a channel cap, and start phase 2 after `Wait()`. `errgroup.SetLimit` is optional. `semaphore.Weighted` used as an RW lock keeps the bug.
- **#1458:** the units helper already runs one test per process, so a per-unit `-test.timeout` is a per-test limit. Go's own per-test timeout (#48157) is accepted but not implemented through go1.27.3. Add a stdlib watchdog (`CommandContext` with SIGQUIT `Cancel` and `WaitDelay`) that fires first, and take the verdict from `ctx.Err()`.
- **Hang diagnosis:** the goroutine dump exists, but it goes to stderr, which the helper discards. Capture it. "Test X never ended" is structured (exit 2, a `run` event with no end). "Deadlock on RWMutex" is text only.

## 1. Deadlock detection in tests

**RWMutex cannot upgrade, by contract.** "A RWMutex.RLock cannot be upgraded into a RWMutex.Lock … this prohibits recursive read-locking" ([rwmutex.go L22-L28](https://github.com/golang/go/blob/go1.26.11/src/sync/rwmutex.go#L22-L28)). `Lock` "blocks until the lock is available" (L141-L143). So the RLock-held-by-defer-then-Lock pattern blocks on itself, as #1427 saw.

**Runtime "all goroutines are asleep".**
- `checkdead` fires only when no M is running and **no timer is pending** in any P ([proc.go L6396-L6399, L6460-L6464](https://github.com/golang/go/blob/go1.26.11/src/runtime/proc.go#L6367)).
- `-test.timeout` arms `time.AfterFunc` ([testing.go L2782-L2805](https://github.com/golang/go/blob/go1.26.11/src/testing/testing.go#L2782-L2805)). That pending timer is why the check never fires under todd's `-test.timeout=15m0s`.
- Run here (RLock then Lock in a test):
  - `-test.timeout=0`: `fatal error: all goroutines are asleep - deadlock!` at once, exit 2. Same result in a `-cover -coverpkg=./...` binary.
  - `-test.timeout=3s`: waits the full 3 s, then panics.
  - With one goroutine waiting on a child process (`exec.Command("sleep","30").Run()`) and `-test.timeout=0`: **hangs** (killed at 15 s). An M blocked in a syscall counts as running (L6396).
- Not a detector for todd: todd's tests exec real tools, so some goroutine is nearly always in a syscall. The child-process case was run here. The netpoller case is inferred, not run.

**`-race`.** The detector finds data races: "A data race occurs when two goroutines access the same variable concurrently and at least one of the accesses is a write". It "only finds races that happen at runtime" ([race_detector](https://go.dev/doc/articles/race_detector)). The page does not mention deadlocks. Run here: the `-race` binary with `-test.timeout=0` **hung** (killed at 20 s), while the same test without `-race` died at once. So `-race` also suppresses the runtime check. Cause unverified (probably the race runtime's own thread or timer).

**`testing/synctest` (GA in Go 1.25, [api/go1.25.txt](https://github.com/golang/go/blob/go1.26.11/api/go1.25.txt)).** Quote ([synctest.go L75-L93](https://github.com/golang/go/blob/go1.26.11/src/testing/synctest/synctest.go#L75-L93)):

> The following operations durably block a goroutine: a blocking send or receive on a channel created within the bubble; a blocking select statement where every case is a channel created within the bubble; sync.Cond.Wait; sync.WaitGroup.Wait, when sync.WaitGroup.Add was called within the bubble; time.Sleep. … the following operations may block a goroutine, but are not durably blocking …: **locking a sync.Mutex or sync.RWMutex**; blocking on I/O …; system calls.

When all bubble goroutines are durably blocked and no timer can wake them, "there is a deadlock and Test panics" (L75).

- Run here, bubble with RWMutex RLock→Lock: **hung** until `-test.timeout`.
- Run here, bubble with a channel receive: `panic: deadlock: all goroutines in bubble are blocked`, 0.00 s.
- `T.Deadline` panics inside a bubble ([testing.go L2163-L2170](https://github.com/golang/go/blob/go1.26.11/src/testing/testing.go#L2163-L2170)).

So synctest catches a deadlocked channel/WaitGroup scheduler instantly and fakes the clock for timeout tests, but it can't see mutex deadlocks.

**go-deadlock** ([sasha-s/go-deadlock](https://github.com/sasha-s/go-deadlock), v0.3.9, main 222d9c9, 2026-08-01; module `go 1.17`; depends on `github.com/petermattis/goid`).
- It provides drop-in replacements for `sync.Mutex` and `sync.RWMutex` ("Mutexes only", Readme).
- `preLock` checks whether the **same goroutine** already holds this lock and prints "Recursive locking". It also records A-before-B pairs per goroutine and reports an inversion ([deadlock.go L409-L460](https://github.com/sasha-s/go-deadlock/blob/222d9c9/deadlock.go#L409-L460)). Both checks run before blocking, so they are deterministic on the first pass through the path. No interleaving is needed.
- There is also a wait timeout: `DeadlockTimeout` defaults to 30 s. `OnPotentialDeadlock` defaults to `os.Exit(2)` (L30-L63).
- Limits:
  - Order tracking is same-goroutine only; the Readme says detection misses locks taken across goroutine hand-offs.
  - A synctest mode exists via `-tags=deadlock_synctest` (channel-based mutexes).
- Run here, todd's shape (`shard` holds RLock via defer and calls `rerunAlone`, which takes Lock), with `-test.timeout=15m`: `POTENTIAL DEADLOCK: Recursive locking`, with both stacks and file:line, exit 2, **4 ms**.
- Run here, a pitfall: a custom `OnPotentialDeadlock` that panics **hung** the test until `-test.timeout=3s`. The dump shows the goroutine `[sync.Mutex.Lock]` in `lockOrder.postUnlock` (deadlock.go:472), called from the deferred `RUnlock`, while the panic came from `preLock` (deadlock.go:430). `preLock` calls the callback with its internal `l.mu` still held. Keep the default exit, or log without unwinding.
- Fit: fine for todd's own binary (a test-only build-tag alias like `type rwMutex = deadlock.RWMutex`). Not for the stdlib-only helpers. goid ran on go1.26.11; go1.27 is unverified.

**Goroutine leak profile.**
- In Go 1.26 it is behind `GOEXPERIMENT=goroutineleakprofile` ([pprof.go L267-L269, go1.26.11](https://github.com/golang/go/blob/go1.26.11/src/runtime/pprof/pprof.go#L267-L269)). In go1.27.3 it is always registered ([pprof.go L265](https://github.com/golang/go/blob/go1.27.3/src/runtime/pprof/pprof.go#L265)).
- It reports goroutines blocked on sync or channel primitives that are **unreachable** ([mgc.go L1238-L1276, go1.27.3](https://github.com/golang/go/blob/go1.27.3/src/runtime/mgc.go#L1238)). RWMutex waits fall inside `isSyncWait` (runtime2.go L1245-L1249).
- Run here on go1.27.3: the profile reported the RLock→Lock goroutine when nothing else referenced the runner, and `total 0` when `main` still held it. todd's runner stays reachable, so this does not help.

**Static analysis.** None found for RLock-then-Lock.
- x/tools v0.52.0 has `copylock` ("locks erroneously passed by value") and `waitgroup` (Add inside the new goroutine).
- staticcheck v0.8.2 has:
  - SA2000: WaitGroup.Add in the goroutine;
  - SA2001: empty critical section;
  - SA2002: FailNow in a goroutine;
  - SA2003: deferred Lock right after locking.
- None follows a held lock across calls.

## 2. Bounded parallelism without hand-rolled locks

- **`sync.WaitGroup.Go`** (Go 1.25, [api/go1.25.txt](https://github.com/golang/go/blob/go1.26.11/api/go1.25.txt)). It "calls f in a new goroutine and adds that task to the WaitGroup … f must not panic … the return from f 'synchronizes before' the return of any Wait call that it unblocks" ([waitgroup.go L220-L236](https://github.com/golang/go/blob/go1.26.11/src/sync/waitgroup.go#L220-L236)). There is no limit, so add a buffered channel (`sem <- struct{}{}` before `wg.Go`, `<-sem` in a defer). It is durably blocking in synctest when Add/Go ran inside the bubble.
- **`errgroup`** ([x/sync v0.25.0 errgroup.go](https://github.com/golang/sync/blob/v0.25.0/errgroup/errgroup.go); read at v0.24.0, the only v0.25.0 change is in syncmap):
  - `SetLimit(n)`: `Go` "blocks until the new goroutine can be added without the number of goroutines in the group exceeding the configured limit". `TryGo` starts only below the limit.
  - `WithContext` cancels on the first error.
  - Panics are not propagated (code comment citing #53757 and others).
  - The limit is a channel and the join is a WaitGroup, so it should work in synctest when the Group is created inside the bubble. This is inferred from the code, not run.
  - `SetLimit` and `TryGo` already exist in v0.10.0 (`go 1.18`). The go.mod `go` line by tag: v0.20.0–v0.22.0 say `go 1.25.0`, and v0.23.0+ say `go 1.26.0` ([go.mod](https://github.com/golang/sync/blob/v0.25.0/go.mod)). todd's go.mod (origin/main 2eb112c4) says `go 1.25` and has no x/sync dependency. So v0.22.0 fits without a bump.
- **`semaphore.Weighted`** ([semaphore.go](https://github.com/golang/sync/blob/v0.25.0/semaphore/semaphore.go)). `Acquire(ctx, n)` blocks until n tokens are free or ctx is done. Waiters are served FIFO. Its own comment names the RW-lock use: "a semaphore used as a read-write lock, with N tokens, N readers, and one writer … Acquire(1) … Acquire(N)" (`notifyWaiters`). A goroutine that holds 1 token and asks for N blocks itself, just like RLock→Lock. With a ctx, at least it returns `ctx.Err()`.

**Fit for "N packages at once, then one thing alone":** phase 1 uses `WaitGroup` plus a channel cap of 2 (or `errgroup.SetLimit(2)`). Then `Wait()`. Phase 2 is a plain sequential loop over the timed-out mutants. The barrier is `Wait` returning, and no goroutine ever holds a lock across phases. This is what #1427 decided. The library adds nothing the stdlib form lacks, except error cancellation.

## 3. Per-test timeouts in Go

- `-timeout d`: "If a test binary runs longer than duration d, panic. If d is 0, the timeout is disabled. The default is 10 minutes" ([test.go L345-L348](https://github.com/golang/go/blob/go1.26.11/src/cmd/go/internal/test/test.go#L345-L348)). It is binary-wide: one `AfterFunc` per process (§1).
- cmd/go's backstop: kill timeout = timeout + 1 min (or + WaitDelay) (L835-L844). `cmd.Cancel` sends `SIGQUIT` "in the hope that the program will print a stack trace and exit" (L1676-L1693), then prints `*** Test killed with quit: ran too long` (L1740).
- `T.Deadline` (Go 1.15) "reports the time at which the test binary will have exceeded the timeout specified by the -timeout flag" ([testing.go L2159-L2172](https://github.com/golang/go/blob/go1.26.11/src/testing/testing.go#L2159-L2172)). It is not per test.
- `T.Context` (Go 1.24, [api/go1.24.txt](https://github.com/golang/go/blob/go1.26.11/api/go1.24.txt)) "is canceled just before Cleanup-registered functions are called" (L1584-L1592). It is built on `context.WithCancel(context.Background())` (L2133), so it has no deadline and the timeout never cancels it.
- **Proposal [golang/go#48157](https://github.com/golang/go/issues/48157) "cmd/go: add per-test timeouts"** was accepted on 2021-10-13 (rsc). It is still open, milestone Backlog. It proposes `-testtimeout` (default 1 m) and `T.SetTimeout`. Point 4: "When a test timeout happens, the whole process still gets killed." The CL ([526355](https://go-review.googlesource.com/c/go/+/526355)) is not merged: neither go1.26.11 nor go1.27.3 has `testtimeout` or `SetTimeout` in `testing.go` or `testflag.go`. The latest comments (neild, 2026-08) discuss cancelling `T.Context` and a `-cleanuptimeout` grace on timeout. Not decided. Closed related proposals: #44442, #58549. "Not implemented" was checked only against go1.26.11 and go1.27.3, not master.
- **Can a stuck test be bounded without killing the binary? No.** The only mechanisms are the binary-wide panic and an external kill. Per neild on #48157: "Currently, a timeout ends the test process with a panic. Tests cannot react to a timeout."

**For #1458:** the units helper runs `binary -test.run ^Name$ … -test.timeout=<global>` once per test (`internal/lang/golang/units/main.go`, `ran`). One test per process makes `-test.timeout` a per-test limit already. Pass Q84's `2 × Elapsed + 10 s` from the old map per unit, and keep the global value for units without a map time. The helper uses `exec.Command` without a context, so nothing bounds a binary that ignores its own alarm. A stdlib watchdog would use `exec.CommandContext`, with `Cancel` (Go 1.20) sending SIGQUIT and `WaitDelay` (Go 1.20) as the backstop ([exec.go L250-L303](https://github.com/golang/go/blob/go1.26.11/src/os/exec/exec.go#L250-L303)).

Run here: a 2 s watchdog around the hung test binary (`-test.timeout=1m`, stdout and stderr in separate buffers) returned after 2.005 s with `ctx.Err() == DeadlineExceeded` and exit 2. Stdout held only `\x16=== RUN   TestRWUpgrade`. Stderr began `SIGQUIT: quit` and contained `[sync.RWMutex.Lock]`.

**Who fires first:**
- **Watchdog first (recommended for the units helper).** The verdict comes from `ctx.Err()`, not from exit 2, which every panic shares (the Gremlins pattern). The SIGQUIT dump has every stack but no `running tests:` list. With one test per process, the list adds nothing.
- **Inner `-test.timeout` first.** You get the list. But `ctx.Err()` is nil, so the hang is only "exit 2 and a `run` with no end", which is the same as a crash. Use this order only as the backstop: set `-test.timeout` above the watchdog.
- The binary is built before this runs, so build time never counts against the watchdog. That was the reason for runner-first in #396.

## 4. Stack dump of a hung test

- **`-test.timeout` already dumps.** When the alarm fires it calls `debug.SetTraceback("all")` and panics with `test timed out after <d>` plus `running tests:` and each test's elapsed time ([testing.go L2789-L2802](https://github.com/golang/go/blob/go1.26.11/src/testing/testing.go#L2789-L2802)). The running-tests list came with commit [ad5d2f64f](https://github.com/golang/go/commit/ad5d2f64f) (2022-11-01, in go1.20, not go1.19). Run here: the dump shows `goroutine 7 [sync.RWMutex.Lock]:` followed by the frames `exp.upgrade()` at dl_test.go:15. The runtime appends `, N minutes` once a goroutine has waited ≥ 1 min ([traceback.go L1241-L1271](https://github.com/golang/go/blob/go1.26.11/src/runtime/traceback.go#L1241-L1271)). The wait-reason names are in runtime2.go L1295-L1297. The first version with mutex wait reasons is unverified.
- **The dump goes to stderr.** Run here: with stderr discarded, stdout held only `=== RUN   TestRWUpgrade`. The units helper (origin/main 2eb112c4) sets only `test.Stdout`. A nil `Stderr` goes "to the null device (os.DevNull)" ([exec.go L211](https://github.com/golang/go/blob/go1.26.11/src/os/exec/exec.go#L205-L211)). **So todd throws the dump away today.** Give stderr its own buffer, because stdout feeds `go tool test2json`. The watchdog run above did exactly that.
- **SIGQUIT.** "A SIGQUIT … causes the program to exit with a stack dump" ([os/signal doc L38-L41](https://github.com/golang/go/blob/go1.26.11/src/os/signal/doc.go#L38-L41)). Run here: SIGQUIT to a hung test binary gave a full dump (all goroutines, with `[sync.RWMutex.Lock]`) and exit 2. It has **no** `running tests:` list. `GOTRACEBACK` controls the detail: single by default, all, system, crash ([runtime/extern.go L246-L265](https://github.com/golang/go/blob/go1.26.11/src/runtime/extern.go#L246-L265)).
- **test2json has no timeout field.** The event fields are Time, Action, Package, Test, Elapsed, Output, FailedBuild, Key, Value, Path ([test2json.go L31-L42](https://github.com/golang/go/blob/go1.26.11/src/cmd/internal/test2json/test2json.go#L31-L42)). The timeout fixture shows only `output` events and a package `fail` ([testdata/timeout.json](https://github.com/golang/go/blob/go1.26.11/src/cmd/internal/test2json/testdata/timeout.json)). Open [golang/go#74323](https://github.com/golang/go/issues/74323) notes that the timeout text is attached to one of the running subtests in JSON mode. Run here, three paths:
  - `go test -json -timeout 3s`: `run` for the test, never a test-level `pass`/`fail`, then a package `fail` with no Test.
  - `go tool test2json -t ./x.test …`: the closing `fail` carries `Test` only because the converter fills in the last test name (`writeEvent`, Close L380-L395). It is the package result.
  - **The units helper's path** (binary stdout piped into `go tool test2json` on stdin): just `start` and `run`, no `fail` at all.
- **Structured signal available:** a `run` event with no terminal action for that test, plus the binary's `ProcessState.ExitCode() == 2` (a watchdog would add `ctx.Err()`). That says "hung or crashed in test X" without text. "Deadlock on RWMutex" is only in the stack text.
- **Prior art also matches text:** gotestsum v1.13.0 detects `strings.HasPrefix(event.Output, "panic: test timed out")` ([testjson/execution.go L469-L473](https://github.com/gotestyourself/gotestsum/blob/v1.13.0/testjson/execution.go#L469-L473)). That is the same as todd's Q49 debt.

## 5. Prior art: per-test limits from history

- **PIT**: per-test limit = 1.25 × the test's time in the coverage run + 4 s (`PercentAndConstantTimeoutStrategy`). This is the closest match to Q84 (from the earlier report, not re-fetched).
- **StrykerJS**: covering tests' time × 1.5 + 5 s, plus a hit-count limit. **cargo-mutants**: max(5 × baseline, 20 s). **Gremlins**: coverage run × coefficient. **mull**: max(10 × baseline, 30 ms). All from the earlier report, not re-fetched.
- **Bazel**: static size classes, no history. `--test_verbose_timeout_warnings` warns "if a test's timeout is significantly longer than the test's actual execution time" ([user-manual.mdx](https://github.com/bazelbuild/bazel/blob/master/docs/docs/user-manual.mdx)). History is used only to advise, not to set the limit.
- **gotestsum** v1.13.0: no per-test timeout. It offers `--rerun-fails` and `tool slowest` ([README](https://github.com/gotestyourself/gotestsum)).
- **SAP HANA (ICSE-SEIP 2024)**: per-test limit from run history, capped at 2 × the highest previous time (earlier report).

Pattern: the per-test limit is a factor times a measured baseline plus a constant, enforced by an outer watchdog per test process. todd's map time plus a per-process `-test.timeout` is that pattern.

## Open questions

1. Which Go toolchains must the embedded helpers support? `WaitGroup.Go` and `testing/synctest` need Go 1.25. The helpers compile with the user's toolchain, and a vet `stdversion` check would flag newer APIs against an older `go` directive.
2. Should todd parse the timeout stack text (`[sync.RWMutex.Lock, N minutes]`, `running tests:`) to report "deadlock in X"? It is text only, so it needs maintainer OK and a `docs/decisions.md` debt entry. The structured part (test X never ended; exit 2) needs no OK.
3. Through `TODD_EXEC` (`docker compose run`), does a SIGQUIT from todd's binary reach the test binary? Not checked. A helper-side watchdog avoids the question, because the helper runs inside the container.
4. Does the #1427 scheduler need anything errgroup gives beyond stdlib (error cancellation)? If not, stay stdlib. If yes, x/sync v0.22.0 fits todd's `go 1.25`; v0.23.0+ would force `go 1.26.0`.
5. Why does a `-race` binary not hit `checkdead`? Observed here, cause unverified.
6. Does go-deadlock's goid dependency work on go1.27? Unverified.
