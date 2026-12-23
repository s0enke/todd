# Sleeping mutants: shorten the test's wait; an idle cut has a precedent only in contest judges

A **sleeping mutant** makes a test wait, so its run uses almost no CPU: a blocked channel or lock, a longer sleep, a removed "done" signal. No mutation tool we read measures idleness, and none cuts an idle run early. The tools' answers are shorter waits or fake time in the tests, a stored verdict for a confirmed timeout, a retry phase, and skip annotations. go-mutants names the blocked mutant as its own class and leaves it to the wall clock, twice.

An idle cut does have a precedent outside mutation testing. The contest runner contester/runlib calls a run idle when its CPU counter stands still for 6 samples of 250 ms **and** the wall time is past the limit. CI systems use a no-output timer for the same purpose. Fuzzers and test runners are wall-only.

For todd's own case (#1826) a spike showed that the limit rule was not the cause. The mutant removes `close(done)` in `runWithin`; the first test of the package then waits for its own limit of 5 minutes, and Go's deadlock detector ends the binary after 313 s. A short test limit brings that to 15 s. An idle cut at the plain limit would save about 43 s of 313 s for this mutant, since the cut run still needs its rerun alone (Q77).

Research date 2026-12-23. It builds on `reports/Load informed test timeouts.md` and `reports/Hang tests and timing mutants.md` and does not repeat them.

Marks: **[S]** = from source (the code, doc or paper at the URL was read). **[I]** = inferred. **[U]** = from a search summary or forum only. Tool source was read from shallow clones at the commit in each URL. Research agents read the sources. Four claims were fetched again on 2026-12-23 and hold: runlib's idle rule and its sampling interval, go-mutants ADR 0013 on blocked mutants, the three Gremlins quotes, and Google's arid nodes for sleep, deadline and wait statements. One wording stays unchecked: the sentence "Clocks are usually faked in tests" was seen only in a summary of the paper's appendix.

## Spike: the mutant of #1826

Run on the host with Go 1.25, in a scratch copy of be567cd4, with `close(done)` removed from `runWithin` in `internal/runner/exec.go` (mutant `426f04affce88020820fd40232be4b45`). Nothing was run inside the container. All rows are measured.

| Run of the `internal/runner` test binary | Wall | End |
|---|---|---|
| Unmutated, all tests | 8.5 s | 222 tests pass |
| Mutant, as the pass-one helper runs it (`-test.failfast`, no `-test.timeout`) | 313,138 ms | exit 2, `fatal error: all goroutines are asleep - deadlock!`, in `TestAllTestsRunAlone` |
| Mutant, same run with `TODD_TEST_TIMEOUT=2s` | 15.0 s | exit 2, same error, same test |
| Unmutated, with `TODD_TEST_TIMEOUT=2s` | 8.3 s | pass |
| Mutant, `TestRunStopsWhenDone` alone | 2.2 s | exit 1, the test fails |
| Mutant, all tests with `-test.timeout=14m` | 840 s | the alarm; the run stays in `TestAllTestsRunAlone` |

- The ticket logged `wallMs` 313,148 for this mutant; the run above took 313,138 ms.
- Each of the 148 top-level tests alone against the mutant, with a limit of 90 s: 69 pass, 33 end with the deadlock error, 1 fails, 45 still run at 90 s.
- From source: `TestAllTestsRunAlone` is the first test in source order and takes its config from `LoadConfig()`, so its run has the default test limit of 5 minutes. The run's limit is that plus `watchdogGrace` (10 s); then `stop()` waits `killGrace` (3 s) and blocks in `<-done`. 300 s + 10 s + 3 s = 313 s. After that no timer is pending, and the deadlock detector fires.
- From source: the pass-one helper passes no `-test.timeout`, runs with `-test.failfast`, and gets only the exit code of a run, not the name of the failing test. The wall limit in the queue is 4 times the plain limit (Q130): 4 × 135 s = 540 s here. The run never reached it.
- From source: the outcome store's key holds every file of the run's tree (Q74), so each edit in the package runs the mutant again.
- From source: `runWithin` starts each command in its own process group (`Setpgid`). The commands that the runner's tests start are thus outside the test binary's group, and a CPU sum over that group (Part 2, section 5) would not count them.
- Inferred: an idle cut at the plain limit costs 135 s in the queue plus 135 s for the rerun alone (Q77, #1741), 270 s against 313 s.
- Inferred: a "last detecting test first" order (Q68, pass two) would not help in pass one here. The test that detects this mutant in the helper's run is the slow one itself.

## Decisions (2026-12-23)

- #1826 fixes the test: `TestAllTestsRunAlone` gets a short test limit. The 4x rule (Q130) does not change. No idle cut. (Tech lead.)
- No general mechanism for sleeping mutants for now: no idle cut, no fastest-test-first order in pass one, no hint. The idle cut is looked at again only when a progress line shows a run that reaches its 4x limit with near-zero CPU. It then needs a spike in the container first: see "Not shown by any run here" at the end. (Maintainer.)

## Part 1: mutation tools and papers

### Short answers

1. **No tool tells an idle hang from a busy hang by measurement.** No tool cuts
   an idle run early. One tool (go-mutants) names the blocked mutant as its own
   class, and says it must stay on the wall clock.
2. **Prevention exists for busy loops and for time values, not for release
   statements.** No tool excludes `close(ch)`, `wg.Done()`, `mu.Unlock()` or
   `cancel()`. Concurrency papers generate exactly these mutants on purpose.
3. **Most tools with a cache keep a timeout verdict.** Two Go tools set a
   condition: go-mutants stores only a timeout confirmed by a second run;
   Gremlins stores no timeout at all.
4. **Retry phases exist; early cut-offs are per test.** Gremlins, go-mutants and
   Dextool rerun timed-out mutants in a later phase. PIT ends a mutant's run at
   its first timed-out test.
5. **Guidance is "skip it".** cargo-mutants and Stryker.NET tell users to skip
   a mutant that always times out. Only Google names fake clocks.
6. **Papers bound blocked mutants by a timeout or by a model checker.** No
   Go-specific concurrency mutation paper was found.

### Q1. Idle hang vs busy hang vs slow run

Every clone was searched for `rusage`, CPU time, `RLIMIT_CPU`, idle, deadlock,
thread dump and `/proc/*/stat`. This is a keyword search, not a proof.

| Tool | What it does | Mark |
|---|---|---|
| go-mutants | Counts loop iterations in instrumented code. A loop that runs past `max(floor, baseline count x factor)` is a proven non-return, with no wait. The ADR lists what the counter cannot see: "a mutant that blocks rather than spins — a channel, a mutex, a socket — which executes no iterations at all". For those "the budget and the second measurement are exactly what they were". So a blocked mutant costs the full budget twice. | [S] [ADR 0013](https://github.com/P4suta/go-mutants/blob/caaaf5a85008c70c67a191f8b28b540518f173b9/docs/adr/0013-a-mutant-that-does-not-return-is-decided-by-work.md) |
| mutmut | Only tool with a CPU limit. `RLIMIT_CPU` = 2 x wall limit. Comment: "Wall-clock timeout is shorter than the CPU limit: multi-threaded code can burn N*wall CPU seconds across N cores". Idle and busy both end as exit code 36, "timeout". | [S] [isolation.py](https://github.com/boxed/mutmut/blob/fbbe6560b886dd6e83f9ac963a00ee84a6a06972/src/mutmut/workers/isolation.py) |
| Gremlins | Polls the memory (RSS) of the run's whole process group a few times a second. No CPU or idle check. It tells `RUN TIMED OUT` (the test binary's own `-timeout` panic, found by text `panic: test timed out after `) from `TIMED OUT` (outer deadline). | [S] [memlimit.go](https://github.com/go-gremlins/gremlins/blob/de4b35d7732996ed3b64ff0be76c54bdf02faeda/internal/engine/memlimit.go), [unleash docs](https://github.com/go-gremlins/gremlins/blob/de4b35d7732996ed3b64ff0be76c54bdf02faeda/docs/docs/usage/commands/unleash/index.md) |
| Infection | Tells "too slow for the budget" from "hang" by arithmetic, not by measurement. If a mutant timed out and its tests' nominal time already reaches the configured timeout, the status is `SKIPPED`: "If only some tests fit the budget, a timeout does not establish an infinite loop." | [S] [TestSuiteMutantDetectionStatusResolver.php](https://github.com/infection/infection/blob/511aeba766ec43ed4b395785eedcff37d6459c06/src/Mutant/TestSuiteMutantDetectionStatusResolver.php) |
| PIT, StrykerJS, Stryker.NET, Stryker4s, cosmic-ray, cargo-mutants, mull, go-mutesting (zimmski, avito, jonbaldie), mutago, ooze, Mutant, Dextool, universalmutator, Mutahunter, Gorgon | Wall clock only. No hit for an idle or blocked check. | [S] for the search, [I] for "none exists" |
| Google (Petrović et al.) | The paper does not say how a timed-out mutant is judged. | [S] [arXiv 2102.11378](https://arxiv.org/html/2102.11378v2) |
| Meta ACH | The paper has no text on timeouts, sleeps or hangs. | [S] [arXiv 2501.12862](https://arxiv.org/html/2501.12862) |
| Major | Not read. A survey says PIT and Major report timed-out mutants as their own class. | [S] for the survey only: Amalfitano et al., "How do Java mutation tools differ?" (CACM 2022) |

Simple wall-clock details, for completeness [S]: universalmutator has a fixed
`--timeout` of 30 s ([analyze.py](https://github.com/agroce/universalmutator/blob/fec4223b30f9e26b9e0497d43375fbd5c1ecd5bf/universalmutator/analyze.py)).
Mutahunter runs the tests with `timeout=30` ([runner.py](https://github.com/codeintegrity-ai/mutahunter/blob/97221a1aedca8a8e92bf67843903af26cacab5b7/src/mutahunter/core/runner.py)).
Gorgon adds a 2 s margin over its timeout ([executor.go](https://github.com/aclfe/gorgon/blob/a31d40605c1c63a6beb48a41fc2f15e6969ce41e/internal/core/executor.go)).
ooze has no timeout of its own.

### Q2. Prevention

| Tool | What it avoids | Covers sleeping mutants? | Mark |
|---|---|---|---|
| Google | Time code is an "arid node", never mutated: "Statements invoking sleep-like functionality, setting deadlines, or waiting for services to become ready ... are considered arid". Time, logging and flags gave "the highest mutant productivity gains". Reason: "Clocks are usually faked in tests ... it therefore rarely makes sense to mutate time expressions when used in a deadline-context". Matched by exact symbols and types on the AST. | Time values: yes. Release statements: no rule found. | [S] [arXiv 2102.11378](https://arxiv.org/html/2102.11378v2), Sec. III-B2 and Appendix A-A4 |
| PIT | Static filters drop mutants that would make an infinite loop (`InfiniteForLoopFilter`, `InfiniteIteratorLoopFilter`, a filter for `for` increments). | No. Busy loops only. | [S] [InfiniteLoopFilter.java](https://github.com/hcoles/pitest/blob/e53a45024d9a98ab102d376d4924b3cbeeb16235/pitest-entry/src/main/java/org/pitest/mutationtest/build/intercept/timeout/InfiniteLoopFilter.java) |
| go-mutants | Proves some loop mutants `unbounded` before any run. Refuses the rule `loop-condition-to-true` everywhere: "the one edit whose every instance would cost a whole per-mutant timeout — twice". It does delete call statements (`delete-call-statement`), with no exclusion for release calls. | No. | [S] [operators.md](https://github.com/P4suta/go-mutants/blob/caaaf5a85008c70c67a191f8b28b540518f173b9/docs/operators.md) |
| mutago | `statement/remove` removes any expression statement, so `close(done)`, `wg.Done()`, `mu.Unlock()` and `cancel()` are all removed. `defer f()` is not an expression statement and is not removed. One guard against a sure block: `select/default-remove` skips a `select` whose only clause is `default`: "Removing the only clause produces an empty select{} that blocks forever." | One shape only (empty `select`). | [S] [remove.go](https://github.com/quality-gates/mutago/blob/f7d9960e1c717c38d3060cd69e2ba446f71e41f1/mutator/statement/remove.go), [default_remove.go](https://github.com/quality-gates/mutago/blob/f7d9960e1c717c38d3060cd69e2ba446f71e41f1/mutator/select/default_remove.go) |
| go-mutesting (avito) | Same statement removal. Opt-outs: `// mutator-disable-next-line`, `// mutator-disable-func`, a regex annotation, an MD5 blacklist file. | No rule. Manual skip only. | [S] [remove.go](https://github.com/avito-tech/go-mutesting/blob/9ce5f731e32140feacf391dc683ff8bd32c3aa41/mutator/statement/remove.go) |
| go-mutesting (jonbaldie fork) | Adds `statement/defer-remove` (`defer f()` becomes `f()`, aimed at "mutex unlocks and file closes") and `concurrency/goroutine-remove`. Its changelog records the same empty-`select` fix: "preventing an empty `select {}` mutant that blocks until timeout". | No. It adds operators that can block. | [S] [mutators.md](https://github.com/jonbaldie/go-mutesting/blob/1808787811739a4002aac6001149a98295c3af30/docs/mutators.md), [CHANGELOG.md](https://github.com/jonbaldie/go-mutesting/blob/1808787811739a4002aac6001149a98295c3af30/CHANGELOG.md) |
| Gremlins | Has no statement removal, so it cannot remove `close(done)`. `--exclude-calls` skips mutants inside the arguments of named calls. The docs aim it at logging. A user could name `time.Sleep` or `context.WithTimeout`. `//nomutant:` skips single places. | Possible for time arguments, by user config. | [S] [unleash docs](https://github.com/go-gremlins/gremlins/blob/de4b35d7732996ed3b64ff0be76c54bdf02faeda/docs/docs/usage/commands/unleash/index.md), [nomutant-directive.md](https://github.com/go-gremlins/gremlins/blob/de4b35d7732996ed3b64ff0be76c54bdf02faeda/docs/docs/usage/nomutant-directive.md) |
| ooze | No statement removal. `cancelnil` passes nil to a cancel-cause function. | No rule. | [S] [ooze](https://github.com/gtramontina/ooze/tree/87c15dcb180492ba96f30278efc0146dd248f09b) |
| cargo-mutants | `skip_calls`, default `with_capacity`. `#[mutants::skip]` per function. | Manual. | [S] [skip_calls.md](https://github.com/sourcefrog/cargo-mutants/blob/a7a932249b050727a9b38b39ec747474d2e28371/book/src/skip_calls.md) |
| Infection | Rule for mutator authors: never produce infinite loops. | Busy loops only. | [S] [AGENTS.md](https://github.com/infection/infection/blob/511aeba766ec43ed4b395785eedcff37d6459c06/AGENTS.md) |
| StrykerJS, Mutant | `ignoreStatic`, `// Stryker disable`, `mutation.ignore_patterns`. | Manual. | [S] [StrykerJS configuration.md](https://github.com/stryker-mutator/stryker-js/blob/1ac168c7e76901e1ef7b0b8afc8e31e3e53b4e9c/docs/configuration.md), [Mutant configuration.md](https://github.com/mbj/mutant/blob/13ebe6091ca1a72f9251ee8f358d07129de650f5/docs/configuration.md) |

Finding: **no tool has a mutator rule or a default exclusion for release
statements** (`close`, `Done`, `Unlock`, `cancel`). The only automatic
exclusion that touches timing is Google's, and it covers time values and
wait calls, not release statements.

### Q3. Memory of a timed-out mutant

| Tool | Stores a timeout? | What invalidates it | Mark |
|---|---|---|---|
| go-mutants | Only a **confirmed** timeout (timed out, retried alone, timed out again). "Killed, survived, and **confirmed** timed-out are the only outcomes stored." Inconclusive results are never stored: "a cache that froze a disagreement would make a flake permanent." | Each entry records the time bound of its run. A stored timeout is reused only "when this run's bound is no larger than the one it already blew". | [S] [configuration.md](https://github.com/P4suta/go-mutants/blob/caaaf5a85008c70c67a191f8b28b540518f173b9/docs/configuration.md), [architecture.md](https://github.com/P4suta/go-mutants/blob/caaaf5a85008c70c67a191f8b28b540518f173b9/docs/architecture.md) |
| Gremlins | **No, on purpose.** "A verdict is kept only from a test binary that completed its log." Only `LIVED` and `KILLED` are stored, and `KILLED` only under `--confirm-kills`, since "a `KILLED` could come from one flaky failure". | Not applicable. | [S] [cache.go](https://github.com/go-gremlins/gremlins/blob/de4b35d7732996ed3b64ff0be76c54bdf02faeda/internal/cache/cache.go), [unleash docs](https://github.com/go-gremlins/gremlins/blob/de4b35d7732996ed3b64ff0be76c54bdf02faeda/docs/docs/usage/commands/unleash/index.md) |
| PIT | Yes. "If an infinite loop was detected in the last run, and the class has not changed it can be assumed that this mutation still results in an infinite loop." | A change of the class. | [S] [incremental analysis docs](https://pitest.org/quickstart/incremental_analysis/). The code moved to a plugin (README, #1455) and was not read. |
| mutmut | Yes, as exit code 36. | "Timeout config only reclassifies timeouts; keep every other verdict." A change of the timeout settings resets exactly the timeout verdicts. | [S] [__main__.py](https://github.com/boxed/mutmut/blob/fbbe6560b886dd6e83f9ac963a00ee84a6a06972/src/mutmut/__main__.py) |
| StrykerJS | Yes. Any non-killed status is reused unless a covering test was added or the mutant's code changed. `--force` reruns. | Added test, changed mutant code. Other changes are not seen (docs, "Limitations"). | [S] for the code, [I] that this path covers Timeout: [incremental-differ.ts](https://github.com/stryker-mutator/stryker-js/blob/1ac168c7e76901e1ef7b0b8afc8e31e3e53b4e9c/packages/core/src/mutants/incremental-differ.ts), [incremental.md](https://github.com/stryker-mutator/stryker-js/blob/1ac168c7e76901e1ef7b0b8afc8e31e3e53b4e9c/docs/incremental.md) |
| Stryker.NET | Yes. The baseline status is copied to the matching mutant. | Changed source of the mutant. | [S] for the code, [I] for Timeout: [BaselineMutantFilter.cs](https://github.com/stryker-mutator/stryker-net/blob/ac517c8697567efc40ec928fa7af1fd53a39730d/src/Stryker.Core/Stryker.Core/MutantFilters/BaselineMutantFilter.cs) |
| Dextool | Yes, in SQLite. But a timeout is first re-tested with a longer limit (see Q4). | Database rules, not read in full. | [S] [basis.md](https://github.com/joakim-brannstrom/dextool/blob/32bdcad647838121160862b61c852f7a8c26f35c/plugin/mutate/doc/design/test_mutant/basis.md) |
| cosmic-ray | Yes. Results stay in the session database; `exec` runs only pending items. | A new `init`. | [S] [cosmic-ray](https://github.com/sixty-north/cosmic-ray/tree/be11371def3d7c9509ebead581cf04ee5dd044e6) |
| cargo-mutants | No. `--iterate` skips only caught and unviable mutants (`caught.txt`, `unviable.txt`, `previously_caught.txt`). Timeouts run again. | Not applicable. | [S] [output.rs](https://github.com/sourcefrog/cargo-mutants/blob/a7a932249b050727a9b38b39ec747474d2e28371/src/output.rs). Whether this is on purpose is not stated. |
| mull | Cache option: "When a program changes, its killed mutants stay killed and the others run again." | A changed program reruns all but the killed. | [S] [mull-runner options](https://github.com/mull-project/mull/blob/dc8f32a3aa940189d3a683939a68aea54e9e41de/docs/command-line/generated/mull-runner-cli-options.rst) |
| Infection, Stryker4s, Mutant, ooze, go-mutesting, mutago, universalmutator, Mutahunter | No cache of timeout verdicts found. | | [I] keyword search only |

Two camps. Camp one keeps a timeout like any other verdict (PIT, mutmut,
Stryker, cosmic-ray, Dextool). Camp two treats one timeout as weak evidence
(Gremlins: never stored; go-mutants: stored only when confirmed, and tied to
the bound).

### Q4. Ordering and budget

| Tool | Mechanism | Mark |
|---|---|---|
| Gremlins | `--retry-timed-out`: "once every other mutant is done, Gremlins runs each `TIMED OUT` or `RUN TIMED OUT` mutant once more, one at a time". The first run's floor drops from 60 s to 10 s; the retry keeps 60 s. "A mutant that really hangs times out twice, so each one costs a second timeout." Why the 60 s floor exists: "a mutant in a fast suite can still wait on a fixed delay, such as a `time.After`, before a test fails it." | [S] [unleash docs](https://github.com/go-gremlins/gremlins/blob/de4b35d7732996ed3b64ff0be76c54bdf02faeda/docs/docs/usage/commands/unleash/index.md), [executor.go](https://github.com/go-gremlins/gremlins/blob/de4b35d7732996ed3b64ff0be76c54bdf02faeda/internal/engine/executor.go) |
| go-mutants | "every timed-out mutant is held back and retried **serially** after the queue drains, with nothing else running. Two in a row are a confirmed detection; a retry that finishes — pass or fail — is `inconclusive`". The supervisor kills the process tree at the timeout. The test binary gets `-test.timeout` at twice that, and `-test.failfast`. | [S] [architecture.md](https://github.com/P4suta/go-mutants/blob/caaaf5a85008c70c67a191f8b28b540518f173b9/docs/architecture.md), [library.md](https://github.com/P4suta/go-mutants/blob/caaaf5a85008c70c67a191f8b28b540518f173b9/docs/library.md) |
| Dextool | Timed-out mutants go to a worklist and are re-tested with a growing timeout "until the pool of mutants tagged as *timeout* stop being reduced". Hard cap: `MaxTimeoutIterations = 2`, because "there are so many timeout that it would feel like the tool just end up in an infinite loop". | [S] [basis.md](https://github.com/joakim-brannstrom/dextool/blob/32bdcad647838121160862b61c852f7a8c26f35c/plugin/mutate/doc/design/test_mutant/basis.md), [timeout.d](https://github.com/joakim-brannstrom/dextool/blob/32bdcad647838121160862b61c852f7a8c26f35c/plugin/mutate/source/dextool/plugin/mutate/backend/test_mutant/timeout.d) |
| PIT | The timeout is per test. The first timed-out test ends the minion with `ExitCode.TIMEOUT`. The mutant's other tests do not run. PIT also runs the previous killing test first when it has history. | [S] [MutationTimeoutDecorator.java](https://github.com/hcoles/pitest/blob/e53a45024d9a98ab102d376d4924b3cbeeb16235/pitest/src/main/java/org/pitest/mutationtest/execute/MutationTimeoutDecorator.java), [TimeOutSystemExitSideEffect.java](https://github.com/hcoles/pitest/blob/e53a45024d9a98ab102d376d4924b3cbeeb16235/pitest/src/main/java/org/pitest/mutationtest/execute/TimeOutSystemExitSideEffect.java) |
| StrykerJS | Bails after the first failing test by default (`disableBail` turns it off). | [S] [configuration.md](https://github.com/stryker-mutator/stryker-js/blob/1ac168c7e76901e1ef7b0b8afc8e31e3e53b4e9c/docs/configuration.md) |
| Infection | `--max-timeouts` is a gate checked after the run, not an early stop. The per-mutant timeout is `min(5 s + 5 x nominal test time, configured timeout)`. Tests run fastest first. | [S] [MaxTimeoutsChecker.php](https://github.com/infection/infection/blob/511aeba766ec43ed4b395785eedcff37d6459c06/src/Metrics/MaxTimeoutsChecker.php), [MutantProcessContainerFactory.php](https://github.com/infection/infection/blob/511aeba766ec43ed4b395785eedcff37d6459c06/src/Process/Factory/MutantProcessContainerFactory.php) |

Not found in any tool: "give up after N timeouts in a run", or "run
previously timed-out mutants last with a smaller budget". The retry phases
above give the second run an equal or larger budget, never a smaller one.

A related thesis (Krogh and Würtz, Aalborg 2026, "Kill Them Faster") sets
timeouts from the runtimes of earlier test runs, for C++ in CI. Only its
abstract was read: [project page](https://projekter.aau.dk/kill-them-faster-speeding-up-mutation-testing-through-dynamic-timeouts-and-adaptive-test-execution-o-6c7ba85c.html).

### Q5. User guidance

| Source | Quote | Mark |
|---|---|---|
| cargo-mutants | "In general you will want to skip functions which cause a hang when mutated, either by marking them with an attribute or in the configuration file." | [S] [timeouts](https://mutants.rs/timeouts.html) |
| Stryker.NET | Reason to ignore a mutation: "The mutation always causes a timeout, ignoring it will speed up Stryker in future runs". And: "Only decrease the additional timeout if you are certain that the mutations are endless loops." | [S] [ignore-mutations.md](https://github.com/stryker-mutator/stryker-net/blob/ac517c8697567efc40ec928fa7af1fd53a39730d/docs/ignore-mutations.md), [configuration.md](https://github.com/stryker-mutator/stryker-net/blob/ac517c8697567efc40ec928fa7af1fd53a39730d/docs/configuration.md) |
| StrykerJS, Stryker4s | `timeoutFactor`: "Tweak this if you notice that mutants are prone to creating slower code, but not infinite loops." | [S] [configuration.md](https://github.com/stryker-mutator/stryker-js/blob/1ac168c7e76901e1ef7b0b8afc8e31e3e53b4e9c/docs/configuration.md) |
| Gremlins | Keep a floor for fixed delays (quote in Q4). `--timeout-min` "raises the floor for suites that need more time". | [S] unleash docs, as above |
| Google | Tests "tend to use fake clocks"; a mutant of a network timeout "likely survives the test suite but is also very likely to be unproductive". | [S] [arXiv 2102.11378](https://arxiv.org/html/2102.11378v2) |
| PIT users list | If timed-out mutants do not look like infinite loops, raise the timeout constant. | [I] web search summary only, page not read |

No tool's docs recommend `testing/synctest`. The Go docs are relevant though
[S] ([testing/synctest](https://pkg.go.dev/testing/synctest)): in a bubble,
"Time in a bubble only advances when every goroutine in the bubble is durably
blocked", and when no goroutine can ever unblock, "there is a deadlock and Test
panics". So a test in a bubble fails at once on a removed `close(done)`,
without waiting. Limits: a mutex lock, I/O and system calls are "not durably
blocking". A test that waits for a real subprocess (`cmd.Wait()`) is outside
this help [I].

### Q6. Papers

| Paper | What it says about blocked mutants | Mark |
|---|---|---|
| ConMAn operators (Bradbury, Cordy, Dingel) | The operators create sleeping mutants on purpose: MXT (change the time argument of `wait`, `sleep`, `join`, `await`), RTXC (remove `wait`, `join`, `sleep`, `notify`, `notifyAll`), RCXC (remove calls on locks, semaphores, latches, barriers), RNA, RJS (join to sleep), RFU (remove `finally` around unlock). The wiki does not say how blocked mutants are bounded. | [S] [ConMAn wiki](https://github.com/seer-lab/ConMAn/wiki), read via a page summary. The 2006 operator paper itself was not read. |
| MuTMuT (Gligoric, Jagannath, Marinov, ICST 2010) | Runs mutants inside the JPF model checker. "JPF can easily detect deadlocks (no transition enabled) and recover from them". The paper names the usual alternative: a separate JVM or thread per mutant "with an appropriate timeout". Cost is bounded by bounding schedules (CHESS, 2 preemptions), not by time. Test mutants included "removed notify". | [S] paper PDF, Sec. IV-V |
| Comutation (Gligoric, Zhang, Pereira, Pokam, ISSTA 2013) | New operators RTS and MTS (remove or move thread start) "can cause the program to deadlock if the affected thread is supposed to send a signal to the other thread(s)". Cost is cut by selecting operators, not by a deadlock rule. The paper gives no timeout rule for blocked mutants. | [S] [project page](https://mir.cs.illinois.edu/comutation), paper PDF Sec. 3.1 |
| Laurent, Wall, Ventresque (Mutation 2020), "On the impact of timeouts and JVM crashes in Pitest" | A timeout ends the minion, so PIT's test-by-mutant matrix is incomplete. They find "no indication that particular mutation operator or test systematically leads to JVM crashes". | [S] abstract only: [conference page](https://conf.researchr.org/details/mutation-2020/mutation-2020-papers/3/On-the-impact-of-timeouts-and-JVM-crashes-in-Pitest) |
| Go-specific | No paper on Go concurrency mutation operators was found. Go work found is on detection and scheduling (GFuzz, GOAT, GoPie), not mutation. | [I] two web searches |

Summary: the papers treat "the mutant deadlocks" as a valid kill. They bound
the cost with a plain timeout per mutant, or they run in a model checker that
sees a deadlock as a state with no enabled transition. The second is the same
idea as `testing/synctest`.

### Open question 2 of the report "Hang tests and timing mutants"

*How are mutants of duration constants and timing arithmetic treated?*

- **Suppressed** at Google: time values, deadlines, backoff and wait calls are
  arid nodes [S].
- **Generated on purpose** in concurrency research: ConMAn's MXT [S].
- **No special rule** in any open-source tool read here. A mutated duration is
  an ordinary number mutant [S for the Go tools, I for the rest].

*Is a "slower but not hung" mutant a timeout kill?*

- Yes in tools with one timeout and no second look (PIT, Stryker, mutmut,
  cargo-mutants; see the earlier reports).
- Stryker's docs name the case and answer with a larger `timeoutFactor` [S].
- Infection marks it `SKIPPED` when the tests could not fit the budget [S].
- go-mutants marks it `inconclusive` when the retry finishes [S].
- Dextool re-tests it with a longer limit, twice at most [S].

*Fake clocks or synctest?* Only the Google paper names fake clocks, as the
reason not to mutate time code. No tool recommends `testing/synctest` [S for
the search of the docs].

### Could not verify

- PIT's history code: it moved to a plugin. Only the docs page was read.
- Major: docs not read.
- Google's and Meta's internal handling of timeouts: the papers are silent.
- Issue trackers were searched only through web search. No issue about a
  sleep-type timeout was found. This is weak evidence of absence.
- The 2006 ConMAn operator paper, the full Laurent et al. paper and one SBES
  paper (download failed) were not read.
- Which Gremlins release has the cache, `--retry-timed-out` and
  `--timeout-min`: unknown. They are on `main` at commit `de4b35d`.
- StrykerJS and Stryker.NET reuse of a Timeout status: read from the general
  code path, not from a test of that case.
- "No cache" for the tools in the last row of Q3, and "no idle check" in Q1:
  keyword searches of the source, not full reads.

### What fits todd

The case (see the spike above): removing `close(done)` after `cmd.Wait()` makes
the first test of the package wait for its own limit of 5 minutes at about 0 CPU.
313 s wall, 26 ms CPU, on each check that edits the package.

Ranked by precedent, strongest first.

| Rank | Option | Precedent | Against |
|---|---|---|---|
| 1 | **(b) Shorten the tests' own waits**, with fake time where it applies. | Google: tests use fake clocks, which is why time mutants are cheap or pointless there. Gremlins names the cause exactly: a mutant "can still wait on a fixed delay, such as a `time.After`, before a test fails it". Go's `synctest` turns a blocked bubble into an instant failure. | `synctest` does not cover a real subprocess wait. A short real limit is then the only form. This fixes known tests, not the class. |
| 2 | **(c) Store a confirmed hang's verdict.** | PIT, mutmut, StrykerJS, Stryker.NET, cosmic-ray and Dextool keep timeouts. go-mutants gives the safest rule: store only a timeout confirmed by a second run, and reuse it only when the new bound is not larger than the one it blew. mutmut resets timeouts when the timeout settings change. | Gremlins stores no timeout, since a timeout is not a verdict from a completed test binary. cargo-mutants reruns timeouts. The key must cover the mutant, the tests and the limit. The first check after any change still pays the full wait. |
| 3 | **(d) Skip or exclude per site.** | The standard user advice: cargo-mutants ("skip functions which cause a hang"), Stryker.NET ("always causes a timeout, ignoring it will speed up"). Annotations exist in mutago, go-mutesting and Gremlins. | A skip hides a real mutant: the test does catch it, only slowly. A general rule for release statements has no precedent. ConMAn and Comutation generate these mutants on purpose. Google's exclusion covers time values, not `close`. |
| 4 | **(a) Cut a run at the plain wall limit when its process group used about 0 CPU.** | **None.** No tool measures idleness. Nearest relatives: mutmut ties a CPU limit to a wall limit; Gremlins polls a process group's memory during the run; go-mutants names the blocked class and leaves it to the clock, twice. | It is new ground. An idle run is not proven stuck: a test may wait on a timer, on I/O, or on a child outside the group. The argument for it is todd's own [I]: the 4x wall factor pays for machine load, and a run that used no CPU was not slowed by load. |

Two more precedents [I for the fit to todd]:

- **Stop at the first failed or timed-out test.** PIT ends the mutant's run at
  the first timed-out test. StrykerJS bails by default. go-mutants passes
  `-test.failfast`. todd's pass one already runs `-test.failfast` (from
  source), and the spike's run ended in its first test.
- **A second, bounded look instead of a longer first wait.** Gremlins and
  go-mutants use a short first limit and retry alone later. This fits todd's
  pass one / pass two split. It does not remove the cost of a true sleeper;
  it moves it.

Reading of the evidence: (b) and (c) have the most support and do not hide a
mutant. (d) is common but is a per-site opt-out. (a) would be todd's own
invention; if chosen, it needs a spike and its own tests, since no tool shows
that "0 CPU" is a safe signal.

## Part 2: systems outside mutation testing

### Short answer

- An "idle cut" has direct precedents. The closest is contester/runlib (a runexe for Codeforces-style verdicts): **no CPU progress for 6 samples of 250 ms AND wall time above the time limit** gives "idleness limit exceeded". This is the same shape as the proposal: the cut only applies after the plain limit has passed.
- Two more families exist: a **load ratio below a threshold for a period** (Spawner: below 5 % for the idle limit; IBM LSF: CPU time / run time below a threshold) and a **no-output timer** (Travis, CircleCI, Buildbot, Swarming, Jenkins, syzkaller).
- No fuzzer and no test runner in the list uses CPU against wall. All are wall-only.
- No Go runtime means tells from outside that a test binary only waits on a timer or a child. The deadlock check is off as soon as one timer is pending or one thread sits in a syscall.
- To read the live CPU of one run inside a shared container, the workable source is `/proc/<pid>/stat` summed over the run's process group (`utime + stime + cutime + cstime`). A host check confirmed that this sees a running child, a reaped child and a zombie. It misses a child that left the group. `rusage`, the leader's CPU clock, pidfd, taskstats and a per-run child cgroup do not fit.

### 1. Contest judges and sandboxes

| System | Rule | What is counted | Mark |
|---|---|---|---|
| contester/runlib (`runexe`) | `noTimeUsedCount >= 6 && WallTime > TimeLimit`, sampled every `TimeQuantum = time.Second / 4`. The count resets when user+kernel time changes at all. | Linux: cgroup v1 `cpuacct.usage` of a per-run cgroup. Windows: Job Object `TotalUserTime + TotalKernelTime`, all processes in the job. | [S] |
| ultmaster/runexe (Unix port of Mirzayanov's runexe for Polygon) | `passedTimeMillis > 2 * p.timeLimit` gives `IDLENESS_EXCEEDED`. No CPU sampling at all. | Wall only. CPU comes from `wait4` rusage at exit. | [S] |
| klenin/Spawner (CATS judge) | Load ratio below `-lr` (default 5 %) for longer than `-y` (idle time limit). | Windows: user time of the whole Job Object, smoothed `0.95*old + 0.05*new`, sampled every >10 ms. Linux: `utime` of the single process from `/proc/<pid>/stat`, windows of >= 0.2 s, kill if the max of the last 20 ratios is below the limit. | [S] |
| Yandex.Contest | Verdict IL: "The program did not respond to system requests for too long and did not perform any actions." | Not documented. | [S] |
| Codeforces | Verdict exists. The invoker is closed. | Not documented. | [U] |
| CMS | `wallclock_timeout = 2 * time_limit + 1`. Own message for the wall case. No idle rule. | Wall. | [S] |
| DOMjudge runguard | Separate `--walltime` and `--cputime`. CPU read from cgroup v2 `cpu.stat` after the run. No idle rule. | cgroup. | [S] |
| nsjail | `--time_limit` (wall, default 600 s), `--rlimit_cpu`. No idle rule. | Wall, rlimit. | [S] |
| go-judge | `cpuLimit` and `clockLimit` only. | Wall, cgroup. | [S] |
| TIOJ, omegaUp, Kattis | Wall limit as a multiple of the CPU limit. | Wall. | [U] |
| IBM LSF (batch scheduler, not a judge) | `JOB_IDLE` = threshold 0.0 to 1.0 on "CPU time/runtime". Checked every 1 minute. Action: call `eadmin` (a notice, not a kill). | Job CPU time, cumulative since start. | [S] for rule and period |

Details, all [S]:

- runlib code: `subprocess/subprocess.go` in https://github.com/contester/runlib. Lines read: `if ttLastNew == r.lastTimeUsed { r.noTimeUsedCount++ } else { r.noTimeUsedCount = 0 }` and `if sub.CheckIdleness && (r.noTimeUsedCount >= 6) && (result.WallTime > sub.TimeLimit) { result.SuccessCode |= EF_INACTIVE }`.
- runlib states the reason in `SPECIFICATION.md`: "Idleness detection requires both no CPU progress for 6+ quanta AND wall time exceeding the time limit. This prevents false positives from legitimate I/O waits that complete within the time limit."
- runlib maps both `EF_INACTIVE` and `EF_WALL_TIME_LIMIT_HIT` to `IDLENESS_LIMIT_EXCEEDED`. The flag `--no-idleness-check` turns the rule off.
- runlib on Linux creates a cgroup `<cpuacct>/<name>` per run and reads `cpuacct.usage` (`linux/cgroup.go`). So it counts the whole tree of the run. It needs a writable cgroup tree.
- ultmaster/runexe: https://github.com/ultmaster/runexe `Process.cpp`, function `isIdle`. The comment at the verdict says "Process hangs or something like it".
- Spawner: https://github.com/klenin/Spawner, `libspawner/src/win32/securerunner.cpp` and `libspawner/src/posix/securerunner.cpp`. The old readme: "-y <idle-limit>: idleness limit, terminate process if it did not load processor for at least <req-load> for <idleness-limit>". The Linux path skips the first 5 clock ticks (`TICK_THRESHOLD 5`) and does not count a suspended process.
- Yandex: https://contest.yandex.com/docs/en/errors. It names the usual cause: "The program may be waiting for console input that should not occur, or `flush()` was not used."
- CMS: https://github.com/cms-dev/cms/blob/main/cms/grading/steps/evaluation.py
- DOMjudge: https://github.com/DOMjudge/domjudge/blob/main/judge/runguard.cc
- LSF: https://www.ibm.com/docs/en/SSWRJV_10.1.0/lsf_admin/job_exception_lsf.html. Quotes: "The value should be a number between 0.0 and 1.0 representing CPU time/runtime." "By default, LSF checks for idle jobs every 1 minute." Example value `JOB_IDLE = 0.10`.
- LSF [U]: `DETECT_IDLE_JOB_AFTER` default 20 minutes (https://www.ibm.com/support/pages/node/633029). A user request says the factor is cumulative, so it falls slowly after a job stops (https://ibm-data-and-ai.ideas.ibm.com/ideas/SPCLSF-I-1838).

Three rule shapes come out of this:

1. **Zero progress in a short window, armed only after the limit** (runlib).
2. **Load ratio below a threshold for a period** (Spawner in a sliding window, LSF cumulative).
3. **Wall multiple with an "idle" label** (ultmaster/runexe, CMS). This is what todd has today with 4x.

### 2. CI systems and test runners

| System | Signal | Rule | Mark |
|---|---|---|---|
| Travis CI | Output | Killed after 10 minutes without log output. `travis_wait` prints a line every minute to defeat it. | [S] https://docs.travis-ci.com/user/common-build-problems/ |
| CircleCI | Output | `no_output_timeout`: "Elapsed time the command can run without output." Default 10 minutes. | [S] https://circleci.com/docs/reference/configuration-reference/ |
| Buildbot | Output | `timeout`: "If the command fails to produce any output for this many seconds, it is assumed to be locked up and will be killed." Default 1200 s. `maxTime` (total) is off by default. | [S] https://docs.buildbot.net/current/manual/configuration/steps/shell_command.html |
| LUCI Swarming | Output | "I/O timeout: the maximum allowed time between output to stdout or stderr." Also a hard timeout. | [S] https://chromium.googlesource.com/infra/luci/luci-py.git/+/HEAD/appengine/swarming/doc/User-Guide.md |
| Jenkins build-timeout plugin | Output | `NoActivityTimeOutStrategy` resets on each log write. `LikelyStuckTimeOutStrategy` = 10x the estimated duration, fallback 24 hours. | [S] https://github.com/jenkinsci/build-timeout-plugin |
| TeamCity | Output plus estimate | Hanging: run time "significantly exceeds estimated average run time and the build did not send any messages since the estimation exceeded". No numbers on the page. It flags, it does not kill. | [S] https://www.jetbrains.com/help/teamcity/build-state.html |
| GitHub Actions | Wall | `timeout-minutes`: "The maximum number of minutes to let a job run before GitHub automatically cancels it. Default: 360". No no-output rule on the page. | [S] https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-syntax |
| GitLab CI | Wall | Job timeout, `RUNNER_SCRIPT_TIMEOUT`, `RUNNER_AFTER_SCRIPT_TIMEOUT` (default 5 minutes). No no-output rule on the page. | [S] https://docs.gitlab.com/ci/runners/configure_runners/ |
| Buildkite | Wall | `timeout_in_minutes`: "The maximum number of minutes a job created from this step is allowed to run." No no-output rule on the page. | [S] https://buildkite.com/docs/pipelines/configure/step-types/command-step |
| Maven Surefire | Wall plus ping | `forkedProcessTimeoutInSeconds` (wall). `forkedProcessExitTimeoutInSeconds` default 30. Parent ping every 30 seconds. | [S] https://maven.apache.org/surefire/maven-surefire-plugin/test-mojo.html |
| Jest | Handles | `--detectOpenHandles` uses `async_hooks`. It reports what keeps the process alive. It does not cut. | [S] https://jestjs.io/docs/cli |
| nextest | Wall | Leak timeout default 100 ms after the test exits, waits for inherited stdout/stderr. | [S] https://nexte.st/docs/features/leaky-tests/ |
| `go test` | Wall | `testKillTimeout = testTimeout + 1*time.Minute`. Sends the trace signal first. `testWaitDelay` default 5 s for output after exit. Messages "*** Test killed with %v: ran too long (%v)." and "*** Test I/O incomplete %v after exiting." | [S] https://github.com/golang/go/blob/master/src/cmd/go/internal/test/test.go |

Findings:

- The CI family uses **output as the activity signal**, never CPU. Output is a weak signal for a test binary: a Go test prints nothing between test starts unless `-v` or the JSON stream is on. [I]
- Bazel, pytest-timeout and Gradle were not looked at again. The earlier report covers the first two. Gradle: not checked.
- The `go test` +1 minute kill, which the earlier report left unquoted, is now read from source.

### 3. Fuzzers and test generators

| Tool | Rule | Mark |
|---|---|---|
| AFL++ | Wall. `EXEC_TIMEOUT 1000` ms upper bound. Auto value from calibration: average > 50 ms times 2, > 10 ms times 3, else times 5, at least the slowest run, rounded up to 20 ms. The timeout is a `poll()` on the forkserver pipe. A hang is run again with the hang timeout to confirm it. | [S] https://github.com/AFLplusplus/AFLplusplus (`include/config.h`, `src/afl-fuzz-stats.c`, `src/afl-forkserver.c`, `src/afl-fuzz-bitmap.c`) |
| libFuzzer | Wall. `setitimer(ITIMER_REAL)`; the alarm compares `system_clock::now() - UnitStartTime` with `-timeout`. | [S] https://github.com/llvm/llvm-project (`compiler-rt/lib/fuzzer/FuzzerLoop.cpp`, `FuzzerUtilPosix.cpp`) |
| honggfuzz | Wall. `--timeout` default 1 s. `--tmout_sigvtalrm` only changes the signal sent. | [S] https://github.com/google/honggfuzz (`cmdline.c`, `subproc.c`) |
| Go native fuzzing | Wall. Worker must answer within `workerTimeoutDuration = 1 * time.Second` after a stop. Each fuzz call arms `time.AfterFunc(60*time.Second, func() { panic("deadlocked!") })`. | [S] https://github.com/golang/go/blob/master/src/internal/fuzz/worker.go |
| syzkaller | Output. "no output from test machine" when nothing was executed or printed for `NoOutput`, default 5 minutes. The source comment says it was 3 minutes and was raised because of flakes (slow net namespace teardown, gVisor watchdog). | [S] https://github.com/google/syzkaller (`vm/vm.go`, `sys/targets/targets.go`) |
| Hypothesis | Wall minus own overhead. `runtime = finish - start - in_drawtime - in_stateful - in_gctime` on `time.perf_counter()`. Default deadline 200 ms. Non-final runs get the deadline times 1.25. The check is off when threads overlap. | [S] https://github.com/HypothesisWorks/hypothesis (`hypothesis/src/hypothesis/core.py`, `_settings.py`) |
| Randoop | Wall. With `--usethreads`: `runnerThread.join(call_timeout_millis)`, default 5000 ms, then `Thread.stop()`. | [S] https://github.com/randoop/randoop (`src/main/java/randoop/util/ReflectionExecutor.java`) |
| EvoSuite | Work counter. `LoopCounter` throws when one loop passes `maxNumberOfIterationsPerLoop`. | [S] https://github.com/EvoSuite/evosuite (`runtime/.../LoopCounter.java`) |

Findings:

- **None separates a blocked target from a slow one by CPU.** All are wall-only, or count work (EvoSuite), or watch output (syzkaller).
- Two ideas carry over. AFL++ confirms a hang with a second run before it records it. Hypothesis subtracts time it knows is not the test's (GC, data generation) from the wall time.

### 4. Go runtime

| Means | What it detects | Why it does not answer "only waiting on a timer or child" | Mark |
|---|---|---|---|
| `runtime.checkdead` ("all goroutines are asleep - deadlock!") | No M is running and no timer is pending. | Returns early if any M is not idle: `run := mcount() - sched.nmidle - sched.nmidlelocked - sched.nmsys; if run > run0 { return }`. A thread in a syscall (`wait4`, `read`) or in cgo is not idle. Then: `for _, pp := range allp { if len(pp.timers.heap) > 0 { return } }`. The `-test.timeout` alarm is a pending timer, so a test binary run with a test timeout does not report this. Run without one, it does: the spike's run ended with this error once its last timer had fired. | [S] https://github.com/golang/go/blob/master/src/runtime/proc.go |
| `testing/synctest` (Go 1.25) | Inside a bubble: all goroutines durably blocked and no timer left gives a deadlock panic. The fake clock jumps, so a sleep costs no wall time. | Opt-in per test. Not durably blocking: "locking a sync.Mutex or sync.RWMutex", "blocking on I/O, such as reading from a network socket", "system calls". The doc says: "Avoid interacting with external processes." | [S] https://github.com/golang/go/blob/master/src/testing/synctest/synctest.go |
| `goroutineleak` profile (Go 1.26, `GOEXPERIMENT=goroutineleakprofile`) | Goroutines blocked on a primitive that the GC proves unreachable. | A sleep, a pending timer or a process wait is reachable, so it is not a leak. Needs code in the binary to read the profile. | [S] https://go.dev/doc/go1.26 |
| `runtime/metrics` (Go 1.26) | `/sched/goroutines/{not-in-go,runnable,running,waiting}:goroutines`, approximate counts. | In-process only. "waiting" does not say on what. | [S] https://github.com/golang/go/blob/master/src/runtime/metrics/doc.go |
| uber-go/goleak | Extra goroutines after the tests end. Retries up to 20 times. | Runs after the tests. A hung test never gets there. | [S] https://github.com/uber-go/goleak |
| sasha-s/go-deadlock | A lock held or waited for longer than `DeadlockTimeout` (30 s), and lock-order cycles. | Needs the code to use its mutex types. | [S] https://github.com/sasha-s/go-deadlock |

Findings:

- From **outside**, the Go runtime gives no structured "I am only waiting" signal. The only outside view is the goroutine dump on the trace signal, which `go test` sends before its kill. That is message text. [I]
- From **inside**, a watcher goroutine could sample `runtime/metrics` (runnable + running = 0, waiting > 0). That means code in every test binary, and the watcher needs its own timer. [I]
- The earlier report marked "a pending timer stops the deadlock check" as inferred. It is now read from `checkdead`.
- The netpoll path (`findRunnable` blocks an M in `netpoll`) was read but not run. That pipes and sockets also keep an M busy is [I].

### 5. Linux: live CPU of a process group or tree

| Source | Covers | Works without waiting | Fits a run that shares a container | Mark |
|---|---|---|---|---|
| `/proc/<pid>/stat` fields 14-17 | `utime`, `stime`: all threads of the process, also dead threads. `cutime`, `cstime`: "this process's waited-for children". | Yes | Yes, summed over the group | [S] https://man7.org/linux/man-pages/man5/proc_pid_stat.5.html and `fs/proc/array.c` (`thread_group_cputime_adjusted`) |
| `/proc/<pid>/task/<tid>/schedstat` | Per thread: CPU time in ns, time waiting on a run queue in ns, number of time slices. | Yes | Yes, but only live threads | [S] https://github.com/torvalds/linux/blob/master/Documentation/scheduler/sched-stats.rst |
| `getrusage(RUSAGE_CHILDREN)`, `wait4` rusage | "all children of the calling process that have terminated and been waited for", and their waited-for descendants. | No | No | [S] https://man7.org/linux/man-pages/man2/getrusage.2.html |
| `clock_getcpuclockid(pid)` + `clock_gettime` | One process, ns resolution. | Yes | Leader only, no children | [S] https://man7.org/linux/man-pages/man3/clock_getcpuclockid.3.html |
| cgroup v2 `cpu.stat` | `usage_usec`, `user_usec`, `system_usec` for all processes in the cgroup and its descendants. Exists without the cpu controller. | Yes | Only as one value per container | [S] https://github.com/torvalds/linux/blob/master/Documentation/admin-guide/cgroup-v2.rst |
| Per-run child cgroup | Exact tree CPU. | Yes | Needs a writable cgroupfs | [S] see below |
| taskstats | Per task. `TASKSTATS_CMD_GET` has `GENL_ADMIN_PERM`. | Yes | No, needs `CAP_NET_ADMIN` | [S] `kernel/taskstats.c` |
| pidfd `PIDFD_GET_INFO` | pid, creds, cgroup id, exit and coredump fields. No CPU time. | n/a | No | [S] `include/uapi/linux/pidfd.h` |
| `/proc/<tid>/children` | Child list. Reliable "only if all of the child processes are stopped or frozen". | Yes | Not needed, the pgrp field is enough | [S] https://man7.org/linux/man-pages/man5/proc_tid_children.5.html |
| PSI `cpu.pressure` | Stall time of the cgroup or the system. | Yes | Per container or system only | [S] `Documentation/accounting/psi.rst` |

Docker facts:

- The default mount of `/sys/fs/cgroup` in a container is read-only: `Options: []string{"ro", "nosuid", "noexec", "nodev"}`. [S] https://github.com/moby/moby/blob/master/daemon/pkg/oci/defaults.go
- The flag is cleared for a privileged container, or with a `WritableCgroups` setting, or with user namespace remapping. [S] https://github.com/moby/moby/blob/master/daemon/oci_linux.go. The CLI name of that setting was not checked.
- "The default cgroup namespace mode (docker run --cgroupns) is private on v2, host on v1." [S] https://docs.docker.com/engine/containers/runmetrics/
- So an unprivileged container can read its own `cpu.stat`, but cannot create a child cgroup per run. [I], not run in a container.
- `/proc` in a container is the same procfs, limited to the container's PID namespace. Reading `/proc/<pid>/stat` of the helper's own children needs no capability. [I], not run in a container.
- Docker Desktop (LinuxKit VM): containers run on a Linux kernel in the VM, so `/proc` behaves the same. [I]. Which cgroup version the VM uses was not verified.

Host check 1, process group sum (CLK_TCK = 100, kernel 6.12). A script starts `sh -c ...` in its own process group and reads `/proc` for all processes whose pgrp field equals the group id:

| Case | Group sum from `/proc` | Leader CPU clock | Parent `RUSAGE_CHILDREN` after kill and wait |
|---|---|---|---|
| Pure sleep | 0 ms at 0.5, 1.5, 2.5 s. States `SS`. | 1 ms | 0 ms |
| Child busy 1 s, then reaped by the leader | 480, 970, 970 ms | 1 ms | 970 ms |
| Background child busy 1 s, never waited for (zombie) | 470, 950, 950 ms. States `SZ`. | 2 ms | +0 ms (the 950 ms are lost) |
| Busy grandchild still running | 440, 1320, 2210 ms. States `RS`. | 1 ms | +0 ms (lost) |
| Child left the group with `setsid`, busy 3 s | 0, 0, 0 ms | 1 ms | +0 ms (lost) |

What the check shows:

- The group sum sees live children, reaped children (through the parent's `cutime`) and zombies. `rusage` after the fact lost the CPU in three of five cases.
- The leader's CPU clock covers the leader only.
- **A child that leaves the process group is invisible.** The sum read 0 while 3 s of CPU were burnt.

Host check 2, states and threads: a process whose main thread waits while a second thread burns CPU.

- `/proc/<pid>/stat` showed **state `S`** and 149 ticks of CPU. The state field is the main thread's state only. The CPU fields cover all threads.
- `/proc/<pid>/task/<tid>/stat` showed `S` for the main thread and `R` for the worker.
- `/proc/<pid>/schedstat` is also the main thread only (15 ms against 1465 ms for the worker thread).

Process state as an "all sleeping" signal:

- States: `R` running or runnable, `S` interruptible sleep, `D` uninterruptible (usually disk I/O), `Z` zombie, `T`/`t` stopped, `I` idle. [S] man page above.
- It must be read per thread (`task/*/stat`). A Go binary's main thread sleeps in a futex most of the time. [S] for the per-thread fact (host check 2), [I] for Go.
- It is one instant. A busy run that polls with short sleeps shows `S` on most samples. A sample is not atomic across processes.
- It adds one thing CPU time cannot: **`R` with no CPU progress means starved, `D` means waiting for the disk, `S` means sleeping.** The run-queue wait time in `schedstat` measures starvation directly, in ns. [I] as a rule; the fields are [S].

Limits of the `/proc` sum, all [I] unless marked:

- Resolution is one clock tick (10 ms at CLK_TCK = 100). [S] host check.
- A child that exits while its parent is gone is reaped by PID 1 or a subreaper. Its CPU then leaves the sum, so the total can go down between two reads.
- A child in another process group or session is not counted. [S] host check.
- The read is a scan of `/proc`. Its cost grows with the number of processes in the container.

### 6. Known false positives of "zero CPU = hung"

| Case | Where seen | How the system deals with it | Mark |
|---|---|---|---|
| Legit wait on I/O that ends within the limit | runlib | The idle rule is armed only when wall > time limit. | [S] |
| Interactive run waits on a peer; output not flushed | Yandex IL, Codeforces | Documented as the user's error. | [S] Yandex, [U] Codeforces |
| A toolchain that idles while it starts (compiler, JVM) | Codeforces Kotlin compile reported as idleness | None documented. | [U] |
| Start-up before the first CPU tick | Spawner Linux | Skips the first 5 ticks. | [S] |
| A suspended (stopped) process | Spawner Windows | Idle time is not counted while suspended. | [S] |
| CPU counted for one process only, children do the work | Spawner Linux (single pid) | None. runlib and Spawner on Windows count the whole job or cgroup. | [S] |
| Silent long command | Travis, CircleCI | `travis_wait`, raise `no_output_timeout`. Travis warns that this hides real hangs. | [S] |
| Slow teardown in the kernel, watchdog in a sandbox | syzkaller | Raised the no-output limit from 3 to 5 minutes. | [S] |
| Stop-the-world pause read as "peer is gone" | Surefire process checker | Documented: "slow GCs may pause the timers and pretend that the parent process of the forked JVM does not exist". | [S] |
| Cumulative ratio reacts slowly | LSF | Waits 20 minutes before the first report. | [U] |
| Work happens outside the measured set: a database or daemon in another container, the Docker daemon, the network, a file lock held by another run | No system in this list documents it | See below. | [I] |
| Run is starved or frozen, not sleeping (`docker pause`, cgroup freezer, hard CPU quota, disk wait) | No system documents it | See below. | [I] |

On the last two rows, by inference:

- A measure on the run's process group cannot see work done for the run elsewhere. The run then looks idle while it makes progress. No judge has this case, because a judged program has no peers. runlib's answer still applies: only judge after the plain limit, so a wait that ends in time is never cut.
- A lock held by another run is a wait that grows with load. That is the case the 4x wall limit exists for. Zero CPU does not tell it apart from a sleep. The thread state does not either: a `flock` wait is `S`.
- A starved run still gets a share of the CPU and has threads in `R`. A frozen run has neither CPU nor `R` threads, but then the helper is frozen too if it runs in the same container.

### What could not be verified

- The exact Codeforces / Polygon invoker rule. The invoker is closed. The two open ports disagree: runlib uses CPU progress, ultmaster/runexe uses wall > 2x.
- ejudge, acm.timus (page timed out), PCMS2, testlib "run", HackerRank, LeetCode: nothing found or not reachable.
- TIOJ, omegaUp, Kattis wall rules: search summaries only.
- LSF `DETECT_IDLE_JOB_AFTER` default and the "cumulative" weakness: search summaries only.
- TeamCity thresholds: the doc gives none. Forum numbers were not used.
- Gradle: not checked.
- Anything inside a Docker container: nothing was run in one. All in-container statements are inferred from moby source and kernel docs.
- Docker Desktop's cgroup version: not found.
- How `utime`/`stime` are rounded (`kernel/sched/cputime.c` was not read). The host check showed 10 ms steps.
- CPU use of an idle Go test binary per minute: not measured on its own. The ticket logged 26 ms in 313 s for the mutant's run.

### What fits todd

Facts from the repo that shape this (`internal/lang/golang/passone/main.go`): many test binaries run in parallel inside one container; each has its own process group (`Setpgid: true`); the CPU limit is `ulimit -t` through `sh -c ... exec`; CPU is read after exit from `ProcessState.UserTime() + SystemTime()`.

#### Strongest precedents for an idle cut

1. **runlib**: idle = CPU counter unchanged for 6 x 250 ms **and** wall > time limit. Same structure as the proposal: the plain limit must pass first, then zero progress decides. Its stated reason is the false positive todd would fear: a legit wait that ends within the limit.
2. **Spawner**: idle = load below 5 % for the idle limit. A ratio instead of exact zero, so timer ticks and runtime noise do not reset it.
3. **LSF `JOB_IDLE`**: CPU time / run time below a threshold, and only after a minimum run time. It only notifies. Its cumulative ratio is the documented weak spot.
4. **No-output timers** (CI, syzkaller) are the same idea with a weaker signal. They do not fit a test binary that prints little.

No fuzzer or test runner does this. todd would be first in its class, but not first overall.

#### Safest way to measure a run's CPU

- **Sum `utime + stime + cutime + cstime` from `/proc/<pid>/stat` over all processes whose pgrp field is the run's group id.** The kernel computes each value. The group id is the one the helper already kills with. The host check showed it covers running children, reaped children and zombies.
- Do not use: `rusage` (only after wait, lost CPU in 3 of 5 cases), the leader's CPU clock (no children), the container's `cpu.stat` (all runs in one number), a per-run child cgroup (cgroupfs is read-only without `--privileged` or the writable-cgroups setting), taskstats (needs `CAP_NET_ADMIN`), pidfd (no CPU field).
- A per-run cgroup is what runlib and DOMjudge use and is the exact measure. It becomes an option only if the container gets a writable cgroup tree. That is a change to how todd starts containers.
- This parses a kernel text file by field position. It is the kernel's documented format, not message text. The `comm` field can hold spaces and brackets, so split after the last `)`.

#### What "~0" should mean

- Not exact zero over the whole run. The case in hand used 26 ms in 313 s. Start-up of the binary alone costs ticks.
- Two shapes have precedent:
  - **Delta in a window** (runlib): no new tick between two reads some seconds apart, taken at or after the plain limit. Exact zero works here, because a sleeping process adds no ticks. It also catches "compute, then deadlock". It cuts a run that waits on something outside the group during that window.
  - **Ratio since start** (LSF, Spawner): CPU / wall below a threshold at the plain limit. 26 ms / 313 s is 0.008 %. A run starved by N-fold overload still gets about 1/N of a core, so a threshold far below 1/N (for example 1 %) keeps starved runs out. It misses "compute, then deadlock"; those wait 4x as today.
- The ratio at the plain limit is the more careful first step: one read, no window, and it can only cut runs that did almost nothing in the whole plain limit. [I]

#### Guards against the known false positives

- **Arm the rule only at the plain wall limit** (runlib). A wait that ends in time is never judged.
- **Starved is not sleeping.** At the cut, read the thread states of the group (`/proc/<pid>/task/*/stat`): any thread in `R` or `D` means "waiting for CPU or disk", so keep the 4x limit. All `S` supports the cut. The run-queue wait in `schedstat` gives the same answer as a number. One sample is an instant; the CPU ratio stays the main signal. [I]
- **A child outside the group** (`setsid`, own `Setpgid`) is not measured. A test that starts such a child and waits for it reads as idle. The cut then turns a slow pass into a timeout. Under the 4x rule the same run is also judged by wall alone, so the idle cut is the stricter one here.
- **Work outside the container** (database, daemon, Docker) is not measured either. Same effect.
- **A lock held by another run** reads as sleep. If runs of one check can block each other on a file lock, the idle cut will cut the waiter early. This is the case to rule out before the rule ships.
- AFL++'s answer to doubt is a second run to confirm a hang. For todd a second run costs one more plain limit per sleeper. The cut saves three plain limits (4x down to 1x), so two remain as the gain. [I]

#### Not shown by any run here

- That the `/proc` sum works unchanged inside todd's container and under Docker Desktop.
- The CPU an idle Go test binary uses per minute, and so the margin of a 1 % threshold.
- The cost of the `/proc` scan with many parallel runs.

A spike in the real container would settle all three.
