# Fake-clock spike: internal/runner's tests off the real clock (#1081)

**Question.** Most of internal/runner's suite time is waiting on the real
clock. Can the tests fire their limits through the existing seam
(`Exec.After`, #817) instead, without losing what they pin?

**Answer.** Yes. The package's run drops from 19.8 s to 4.4 s (4.5×) with
test-only changes, and the hand mutants each moved test pinned still fail.
The remaining 3.4 s are the three pipe-grace tests. Their wait is
`graces()`'s fixed `kill + 1 s`, which only a production change can shorten.

## Setup

- Remote Docker host, `todd-shadow-ro` container (golang:1.26-bookworm, Go
  1.26.10, repo mounted read-only, the trees copied to tmpfs).
- `go test -json -count=1 ./internal/runner`, two runs per tree, main at
  95a27a9 against main plus `fake-clock-spike/runner-tests.patch`.
- Script: `fake-clock-spike/run.sh`.

## Changes (tests only)

| test | before | change | after |
|---|---|---|---|
| TestNamedResultTimeoutAndStartFailure | 11.03 s: TestTimeout 1 s + watchdogGrace 10 s | `c.After` fires once the named run noted `slow_a` (`afterFileHas`) | <0.1 s |
| TestRunTestsKilledAtTimeoutIsTimeout | 1.01 s: `Until` = now + 1 s | `c.After = fireNow` | <0.1 s |
| TestCoverageMapTimedOutIsProblem | 0.51 s: `Until` = now + 500 ms | `c.After = fireNow` | <0.1 s |
| TestAllTestsRunAlone, TestConfirmRunsAlone | 1.02 s each: a fixed 1 s wait to see the run did not finish | `waitsForAlone`: done until a writer waits on `Alone` (`TryRLock` fails then) | 0.01 s |
| TestRunWatcherNeedsNoPath | 1.01 s: `/bin/sleep 1` | `/bin/sleep 0.2` | 0.21 s |
| TestRunWithinReturnsPastAHeldPipe (2), TestRunWithinReturnsOnceThePipesClose | 1.13 s each: pipe grace = kill grace + 1 s | not changed (production `graces()`) | 1.13 s |

## Results

| tree | package wall | sum of test times | tests | failed |
|---|---|---|---|---|
| main, run 1 | 19.81 s | 21.40 s | 161 | 0 |
| main, run 2 | 19.76 s | 21.32 s | 161 | 0 |
| spike, run 1 | 4.42 s | 5.82 s | 161 | 0 |
| spike, run 2 | 4.44 s | 5.85 s | 161 | 0 |

Hand mutants, run against both trees:

| mutant | main | spike |
|---|---|---|
| `Alone.Lock()` and `defer Alone.Unlock()` removed (run.go, all three sites) | TestAllTestsRunAlone, TestConfirmRunsAlone fail | the same fail |
| a limit-fired run returns `timedOut` false (exec.go) | the three timeout tests fail, after 0.5–11 s | the same fail, in 0.01 s |

## Notes

- `waitsForAlone` is event-driven: Go's `RWMutex.TryRLock` fails while a
  writer waits. A run that skips `Alone.Lock` finishes first and fails the
  test, as before, without a fixed one-second window.
- `fireNow` fires every limit in the call. That is safe only where the call
  runs one command; `afterFileHas` waits for the slow command's own marker
  where a call runs more than one (NamedResult runs its fingerprint first).
- Pass one pays the suite time per surviving mutant, and the mutant limit
  (Q84, 2× + 10 s) shrinks with it. The guard host's pass-one preamble measured
  40 s for this package under load. Today's limit there is 90 s, and about
  2 × 9 + 10 = 28 s is expected after the change (not measured).
- To go further, make the pipe grace's extra second shorter (#940, #996)
  for tests: an `Exec` field next to `KillGrace`, pinned by TestGraces.
  That saves another 3.4 s.
- CLAUDE.md's fakes rule: the new helpers live in their own file; the moved
  tests change their own bodies only.
