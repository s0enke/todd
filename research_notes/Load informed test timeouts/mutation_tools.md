# Per-mutant timeouts in mutation testing tools: derivation, load, classification, confirmation

Research date: 2026-11-04. Versions checked (latest GitHub release at that date): StrykerJS v10.1.1 (2026-10-23), Stryker.NET 5.0.0 (2026-09-11), PIT 1.30.1 (2026-10-14), cargo-mutants v27.1.0 (2026-06-02), mutmut 3.8.0 (2026-09-12), cosmic-ray v8.3.8 (tag), Infection 0.35.9 (2026-11-02), Gremlins v0.6.0 (2025-12-06), mull 0.37.0 (2026-11-02). Source excerpts were read from each project's default branch through the GitHub API on the research date.

## Q1. Stryker (JS / .NET / Scala): timeoutMS, timeoutFactor, Timeout status, load issues

### Takeaway
StrykerJS limits each mutant run to `netTime * timeoutFactor (1.5) + timeoutMS (5000) + overhead`, where the times come from the dry run. It also has a deterministic second detector: a hit counter that reports Timeout once a mutant runs more than 100x as often as it did in the dry run. "Timeout" is its own status, but it counts as **detected** in the score. The docs tell users on a busy machine to raise `timeoutMS` by hand. Nothing scales the limit with concurrency. Stryker.NET maintainers call wall-clock timeouts "non-deterministic", and an open issue (Oct 2026) proposes porting the hit counter.

### Cited Findings
- Formula: `timeoutForTestRunMs = netTimeMs * timeoutFactor + timeoutMS + overheadMs`. "Both `netTimeMs` and `overheadMs` are calculated during the initial test run" — [StrykerJS config docs](https://stryker-mutator.io/docs/stryker-js/configuration/)
- `timeoutMS` defaults to 5000. Docs: "Use it, if you run Stryker on a busy machine and you need to wait longer". `timeoutFactor` defaults to 1.5: "Tweak this if you notice that mutants are prone to creating slower code, but not infinite loops." — [StrykerJS config docs](https://stryker-mutator.io/docs/stryker-js/configuration/)
- `concurrency` defaults to `cpuCoreCount <= 4 ? cpuCoreCount : cpuCoreCount - 1`. The docs say nothing about how concurrency affects timeouts — [StrykerJS config docs](https://stryker-mutator.io/docs/stryker-js/configuration/)
- Source (v10.x) `mutant-test-planner.ts`: `const timeout = timeoutFactor * netTime + timeoutMS + this.timeOverheadMS;` and `hitLimit = hitCount === undefined ? undefined : hitCount * HIT_LIMIT_FACTOR` with `HIT_LIMIT_FACTOR = 100`. The comment calls this "intentionally a high value to prevent false positives", citing property-testing libraries that rerun failing scenarios to shrink a counterexample. `netTime` is the summed dry-run time of the tests that cover the mutant (`calculateTotalTime(tests)`), or the time of all tests when coverage is not per test — [stryker-js mutant-test-planner.ts](https://github.com/stryker-mutator/stryker-js/blob/master/packages/core/src/mutants/mutant-test-planner.ts)
- If the hit count passes the limit, the runner returns `status: DryRunStatus.Timeout, reason: "Hit limit reached (${hitCount}/${hitLimit})"`. A hang can therefore end as Timeout without waiting for the wall clock — [stryker-js run-result-helpers.ts](https://github.com/stryker-mutator/stryker-js/blob/master/packages/api/src/test-runner/run-result-helpers.ts)
- The Timeout state means "The running of tests with this mutant active resulted in a timeout… It is counted as 'detected'." Detected = killed + timeout, and mutation score = detected / valid × 100. Runtime and compile errors are "Invalid" and left out of the score — [mutation-testing-elements: mutant states and metrics](https://stryker-mutator.io/docs/mutation-testing-elements/mutant-states-and-metrics/)
- Stryker.NET #3904 (open, 2026-10-10), "Use hitcounter to measure timeouts": "We use time duration to measure if a mutant should be marked as a timeout. This is non-deterministic since resources can differ between device and runs. The number of timeout results changes on each run. Also it takes a lot of time to wait for the timeout to happen." It proposes the StrykerJS hit counter. Maintainer dupdob: "It looks like a good option to provide, but it will impair performance… it may have severe impact for some high count loops" — [stryker-net #3904](https://github.com/stryker-mutator/stryker-net/issues/3904)
- Stryker.NET #3915 (open): with the MTP runner, "mutated code runs much slower because IsActive contends on the mutant-id view, so mutants time out". Here the instrumentation overhead itself caused spurious timeouts — [stryker-net #3915](https://github.com/stryker-mutator/stryker-net/issues/3915)
- Stryker.NET #3956 (open, 2026-10-30), MTP: "every test gets the suite-average duration, so per-mutant timeouts ignore slow tests". The baseline the timeout is built on was wrong — [stryker-net #3956](https://github.com/stryker-mutator/stryker-net/issues/3956)
- Stryker.NET #1099 (open since 2020) proposes detecting obvious timeouts statically. The maintainer objected that this runs into the halting problem and preferred not generating mutants such as `for` incrementor changes that predictably hang — [stryker-net #1099](https://github.com/stryker-mutator/stryker-net/issues/1099)
- Stryker.NET #3667 (open) asks for a way to disable mutants that time out, because "Timeouts take a long time to be detected and take a large portion of the total runtime" — [stryker-net #3667](https://github.com/stryker-mutator/stryker-net/issues/3667)
- StrykerJS #5284 (open): "Re-using vitest runner with concurrency causes test flakyness", reported as a lower mutation score with `concurrency: 2` and `timeoutMS: 60000` — [stryker-js #5284](https://github.com/stryker-mutator/stryker-js/issues/5284)

### Inferences
- In StrykerJS, the hit counter is the load-independent mechanism. It counts work (executions of the mutated code), not time, so CPU contention cannot trigger it. Wall time stays as the backstop, padded by a generous 5 s constant.
- A counter-based detector suits todd's equivalent-mutant problem. An equivalent mutant runs the same paths as the original, so its hit count matches the dry run and it can never trip a hit limit. Only the wall-clock path can misreport it under load.

### Gaps
- I did not verify Stryker.NET's exact timeout formula or its defaults in current source.
- I did not research Stryker4s (Scala) timeout handling.
- No Stryker variant reruns a timed-out mutant to confirm the result. I found no such feature in the docs or issues I read.

## Q2. PIT (Java): timeoutConstant, timeoutFactor, TIMED_OUT, slow machines/threads

### Takeaway
PIT limits each test, not each mutant: `round(normalDuration * 1.25) + 4000 ms`, where `normalDuration` is that test's time in the unmutated coverage run. TIMED_OUT is a separate status but `isDetected() == true`. The FAQ admits that external load can turn a mutant into a timeout on one run and killed or survived on another. A 2022 issue, "Mutations falsely killed by TIMED_OUT under high system CPU load", was closed without a core fix. The maintainer pointed to a plugin hook for adjusting timeouts and said the "much more robust fix" would be counting probe hits instead of measuring time.

### Cited Findings
- Defaults: `timeoutFactor` 1.25 ("A factor to apply to the normal runtime of a test when considering if it is stuck in an infinite loop"). `timeoutConstant` 4000 ms ("Constant amount of additional time … (after the application of the timeoutFactor)"). `threads` defaults to 1 — [PIT Maven quickstart](https://pitest.org/quickstart/maven/)
- Source: `PercentAndConstantTimeoutStrategy.getAllowedTime(normalDuration) = Math.round(normalDuration * percent) + constant`, with `DEFAULT_FACTOR = 1.25f` and `DEFAULT_CONSTANT = 4000` — [PercentAndConstantTimeoutStrategy.java](https://github.com/hcoles/pitest/blob/master/pitest/src/main/java/org/pitest/mutationtest/build/PercentAndConstantTimeoutStrategy.java)
- The limit applies per test unit. `MutationTimeoutDecorator` wraps each test, computes `maxTime = timeOutStrategy.getAllowedTime(this.executionTime)`, and runs a sleeper future that fires the timeout side effect — [MutationTimeoutDecorator.java](https://github.com/hcoles/pitest/blob/master/pitest/src/main/java/org/pitest/mutationtest/execute/MutationTimeoutDecorator.java)
- `DetectionStatus.TIMED_OUT(true)`, Javadoc: "A test took a long time to run when mutation was present, might indicate an that the mutation caused an infinite loop but we don't know for sure." MEMORY_ERROR and RUN_ERROR are also `detected=true`, and an exit code of TIMEOUT maps to TIMED_OUT — [DetectionStatus.java](https://github.com/hcoles/pitest/blob/master/pitest/src/main/java/org/pitest/mutationtest/DetectionStatus.java)
- FAQ: timeouts come from either "A mutation that causes an infinite loop" or "PIT thinking an infinite loop has occurred, but being wrong". Timings "can be affected by external factors (other processes on the machine etc)", so "a mutant may be detected as timed out on one run, but killed or surviving on another". The suggested fix is to raise `timeoutConst` to "a large value" — [PIT FAQ](https://pitest.org/faq/)
- PIT #1083 (opened 2022, closed 2025-06-01), "Mutations falsely killed by TIMED_OUT under high system CPU load". In Gradle parallel builds, Gradle workers plus PIT minions starve each other, and a `<`→`<=` loop mutant times out. The reporter proposed a timeout that grows with system load. Maintainer hcoles: this "should now be possible as a plugin, using the recently introduced `org.pitest.mutationtest.config.ConfigurationUpdater` extension point… I'm reluctant to include it within the main codebase… At some point I hope to introduce a much more robust fix for these issues, but switching to a system based on number of probe hits rather than timings." — [pitest #1083](https://github.com/hcoles/pitest/issues/1083)
- PIT #1377 (closed 2025-01): the baseline `executionTime` leaves out JVM startup, static initializers, constructors and `@BeforeEach`, which made up "around 90% of the wall time" in the reporter's suite. hcoles: "The inaccuracy of the timing is a known issue… Timeout detection is inaccurate and may require a large timeout constant to be configured for some projects." — [pitest #1377](https://github.com/hcoles/pitest/issues/1377)
- PIT #674 (open): a mutant is reported TIMED_OUT even though an earlier test had already failed (killed) it, because later tests still run and hang — [pitest #674](https://github.com/hcoles/pitest/issues/674)
- PIT #1072 (open, 2022): "Lot of random errors — Minion exited abnormally due to … TIMEOUT_ERROR". Raising the timeout constant did not help — [pitest #1072](https://github.com/hcoles/pitest/issues/1072)

### Inferences
- PIT's formula is the closest to todd's (factor × measured time + constant). Its default constant of 4 s is smaller than todd's 10 s, and its factor of 1.25 is smaller than todd's 2. Even so, the FAQ and #1083 accept that load produces false TIMED_OUT verdicts. Neither the default formula nor the maintainer's fix takes load into account.
- The maintainer's preferred long-term fix (probe hits) matches StrykerJS's hit limit. Two independent maintainers reached the same answer: count work, not time.

### Gaps
- Whether anyone published the ConfigurationUpdater load-scaling plugin: I found none.
- Whether a PIT release has shipped probe-hit-based timeouts: nothing found as of 1.30.1.

## Q3. cargo-mutants (Rust): auto timeout, --timeout-multiplier, reporting, load/jobs

### Takeaway
The test timeout defaults to 5× the baseline test time, with a minimum of 20 s. Build timeouts are off by default because build times vary. Timeouts are their own outcome: listed in `timeout.txt`, **not** counted as caught, and they make the whole run exit with code 3. This is the only major tool that does not count timeouts as detected by default. Its docs say outright that parallel jobs cause "spurious timeouts" and recommend a conservative `-j` and a manual `--timeout`. There is no rerun and no scaling by jobs.

### Cited Findings
- "The default test timeout is 5 times the baseline test time, with a minimum of 20 seconds." The minimum can be overridden with `--minimum-test-timeout` or `CARGO_MUTANTS_MINIMUM_TEST_TIMEOUT`. `--timeout` sets an explicit value. `--timeout-multiplier` "only has an effect if the baseline is not skipped and if `--timeout` is not specified". `--build-timeout` and `--build-timeout-multiplier` are off by default because build times vary and enabling them risks flaky results. With `--baseline=skip` and no explicit timeout, the test timeout is 300 s — [cargo-mutants book: Hangs and timeouts](https://mutants.rs/timeouts.html)
- Parallelism: "Because tests may be slower with high parallelism, or may exhibit more variability in execution time, you may see some spurious timeouts, and you may need to set --timeout manually to allow enough safety margin." Also: "set the number of jobs very conservatively, starting at -j2 or -j3" and "setting -j proportionally to the number of cores is unlikely to work out well" — [cargo-mutants book: Parallelism](https://mutants.rs/parallelism.html)
- Exit codes: "**3**: Some tests timed out: possibly the mutations caused an infinite loop, or the timeout is too low." 0 means every viable mutant was caught, and 2 means some were missed — [cargo-mutants exit-codes.md](https://github.com/sourcefrog/cargo-mutants/blob/main/book/src/exit-codes.md)
- `mutants.out` contains `caught.txt`, `missed.txt`, `timeout.txt` and `unviable.txt`, each "listing mutants with the corresponding outcome" — [cargo-mutants book: mutants.out](https://mutants.rs/mutants-out.html)
- Example summary line: "2 mutants tested: 1 caught, 1 timeouts" (so timeouts are a separate count). In #76, cargo-mutants' own CI tests flaked with timeouts, which the maintainer attributed to "CI machines are over-committed and sometimes slow down". The fix was a higher time limit and separate workspaces — [cargo-mutants #76](https://github.com/sourcefrog/cargo-mutants/issues/76)
- #545 (open, 2025–2026) asks for a flag to count timeouts as caught. Maintainer sourcefrog proposed `--accept=timeout`, which would change only the exit code. He noted that because cargo keeps running after one test fails, "even if you have one test that catches the mutation, other tests can be caused to hang". A community patch against v27.1.0 has been posted but not merged — [cargo-mutants #545](https://github.com/sourcefrog/cargo-mutants/issues/545)
- Discussion #490 (2025-01): the maintainer calls timeout results "somewhat inconclusive". His suggestions are excluding the mutant, accepting the timeout, or adding `debug_assert` progress checks so that hangs fail fast: "I'm still looking for better answers here." #499 (open) tracks adding timeout guidance to the docs — [cargo-mutants discussion #490](https://github.com/sourcefrog/cargo-mutants/discussions/490), [#499](https://github.com/sourcefrog/cargo-mutants/issues/499)

### Inferences
- cargo-mutants handles ambiguity by refusing to give a timeout a verdict: it is a third outcome, the run "fails" with its own exit code, and a human decides. For a TDD guard this means "inconclusive, don't block on it" instead of "detected".
- Its default margin (5× the baseline, at least 20 s) is much wider than todd's 2× + 10 s. Even so, its docs expect spurious timeouts with `-j` > 1.

### Gaps
- I did not check whether cargo-mutants records the baseline time per test or per mutant (it times the whole baseline `cargo test`) in current source.

## Q4. mutmut, cosmic-ray, Infection, Go tools (go-mutesting, Gremlins), Major, mull

### Takeaway
Most tools derive the timeout as a multiplier on a baseline wall time plus or floored by a constant. Most count a timeout as killed or detected (mutmut, cosmic-ray, Infection by default, mull, Major/Dredd convention). Gremlins and cargo-mutants keep it out of the score. **mutmut is the only tool found that uses CPU time:** RLIMIT_CPU at 2× the wall budget, plus a wall-clock SIGXCPU at the budget. Users have filed issues about load and parallelism against mutmut (#545, open) and Infection (#3592, Docker Desktop on a 12-core guard host, nearly identical to todd's setup). Infection's response was to cap default threads at 80% of the cores.

### Cited Findings
**mutmut (3.8.0)**
- Defaults: `timeout_multiplier=15.0`, `timeout_constant=1.0`. README: "Currently calculated as (duration_of_original_tests + timeout_constant) * timeout_multiplier seconds" — [mutmut configuration.py](https://github.com/boxed/mutmut/blob/main/src/mutmut/configuration.py), [README](https://github.com/boxed/mutmut/blob/main/README.rst)
- `estimated_time_of_tests` = sum of the recorded baseline durations of the tests covering that mutant's function. `cpu_time_limit_s = ceil((estimated_time_of_tests + timeout_constant) * timeout_multiplier * 2)` — [mutmut __main__.py](https://github.com/boxed/mutmut/blob/main/src/mutmut/__main__.py)
- Worker: `resource.setrlimit(resource.RLIMIT_CPU, (limit, limit + 1))` (SIGXCPU at the soft limit, SIGKILL one second later), plus a wall-clock checker thread that sends SIGXCPU at `(estimated_time + timeout_constant) * timeout_multiplier`. In fork-server mode, the code comment reads: "Wall-clock timeout is shorter than the CPU limit: multi-threaded code can burn N*wall CPU seconds across N cores, so half the CPU limit is a reasonable wall bound." — [mutmut workers/isolation.py](https://github.com/boxed/mutmut/blob/main/src/mutmut/workers/isolation.py), [workers/timeout.py](https://github.com/boxed/mutmut/blob/main/src/mutmut/workers/timeout.py)
- Classification: exit codes 24/-24/152 (SIGXCPU) and 36 map to "timeout" ⏰. Score in the JSON export = `(killed + timeout) / (total - skipped) * 100`, so a timeout counts as detected — [mutmut stats.py](https://github.com/boxed/mutmut/blob/main/src/mutmut/stats.py), [__main__.py](https://github.com/boxed/mutmut/blob/main/src/mutmut/__main__.py)
- Changing the timeout config invalidates only cached timeout verdicts: "Timeout config only reclassifies timeouts; keep every other verdict." — [mutmut __main__.py](https://github.com/boxed/mutmut/blob/main/src/mutmut/__main__.py)
- mutmut #545 (open, 2026-07-31), "Per-mutant timeout budget is parallelism-blind — full-core runs convert contention into spurious timeout verdicts". On a 6-core DB-bound Django suite, default parallelism gave **616 ⏰** "at ~1 s per 'timeout'". With `--max-children 2`, the same tree gave 708 killed / 24 survived / 366 ⏰. "So the same code and tests score wildly differently depending only on child count — and nothing warns about it." Suggested fixes: (1) scale the deadline by the number of concurrent children; (2) re-measure the baseline at the configured parallelism; (3) make the multiplier and constant configurable; (4) document it. The report also notes that cached ⏰ verdicts replay across runs with different parallelism — [mutmut #545](https://github.com/boxed/mutmut/issues/545)
- Related mutmut bugs that produced spurious timeouts: #518 (closed 2026-05) "timeout_checker uses outer-loop mutant_name for the est-lookup, causing spurious 15s timeouts"; #544 (closed) baseline recorded teardown time, "starving the per-mutant timeout budget"; #578 (closed) async tests recorded as timeouts — [mutmut #518](https://github.com/boxed/mutmut/issues/518), [#544](https://github.com/boxed/mutmut/issues/544), [#578](https://github.com/boxed/mutmut/issues/578)

**cosmic-ray (v8.3.8)**
- An absolute `timeout` in seconds from config, with no baseline. The concepts doc says a timed-out mutant is "marked incompetent", but the code returns `(TestOutcome.KILLED, "timeout")` on `subprocess.TimeoutExpired`, and the docstring says "Tests which time out are considered 'killed' as well." The docs and the code disagree, and the code counts timeouts as killed — [cosmic-ray concepts.rst](https://github.com/sixty-north/cosmic-ray/blob/master/docs/source/concepts.rst), [testing.py](https://github.com/sixty-north/cosmic-ray/blob/master/src/cosmic_ray/testing.py)

**Infection (PHP, 0.35.9)**
- `timeout` is an absolute whole-seconds limit per mutant process ("Make sure to set it to higher value than your tests are executed in seconds to avoid false-positives"). The sample config uses 10. `timeoutsAsEscaped` "treats timed-out mutants as escaped in MSI calculation, giving an honest picture of test quality". `maxTimeouts` fails the build above N timeouts — [Infection usage docs](https://infection.github.io/guide/usage.html)
- Source: MSI `coveredTotal = killed + error`, plus `timedOut` unless `timeoutsAsEscaped`. So by default timeouts count as detected — [Infection src/Metrics/Calculator.php](https://github.com/infection/infection/blob/master/src/Metrics/Calculator.php)
- Infection #3592 (open, 2026-09-28), "Suspicious timeout count": "Executing infection multiple times with paralellism (`--threads=max` =11 threads) results in various counts of timeouts, from 1 to 12." The reporter ran Docker Desktop on a Mac M3 Pro with all 12 cores given to Docker. It happened only with PHPStan enabled plus a high thread count, and Docker made the run about 3× slower. Maintainer sanmai: "If you don't account for this and launch Infection in a very constrained sandbox environment, anything could go wrong." Maintainer theofidry: "Both Paratest and PHPStan also empirically found that just picking the maximum of cores is not always translating to faster runs… we could instead take for example 80% of the CPU", and he would like to "see if there is information infection could pick to determine that the timeout is suspicious." The suggested workaround is `--threads=auto` (0.35.8) — [infection #3592](https://github.com/infection/infection/issues/3592)
- PR #3668 (merged 2026-10-14): `--threads=auto` = 80% of the CPU cores, now the default. `max` is restored as an opt-in. Motivation: "we observed issues when using the maximum of threads" — [infection PR #3668](https://github.com/infection/infection/pull/3668)
- PR #3713 (merged 2026-10-29) fixed false timeouts caused by the runner's own load. `checkTimeout()` was called before `isRunning()`, so "when the runner spent longer than the timeout between two polls (generating the mutations of a large file), every process still listed as running was marked as timed out, also those that had ended long before". The bug had been present "since its very first release". Issue #3712 showed PHPUnit runs of 10–15 ms that had already failed being reported as timeouts — [infection PR #3713](https://github.com/infection/infection/pull/3713), [#3712](https://github.com/infection/infection/issues/3712)
- Infection #1145 (open since 2020), "Track different sorts of timeouts differently". Type A: "tests are just too long, and CI machine is busy, so a test can naturally time out… A user can hardly do anything about these". Type B: genuine infinite loops, "actual test defects". In 2026 a maintainer said static-analysis timeouts should be treated differently from test timeouts — [infection #1145](https://github.com/infection/infection/issues/1145)
- Infection #3016 (open, 2026), "Smarter timeouts", proposes a Stryker-style factor-plus-constant timeout in place of the absolute one — [infection #3016](https://github.com/infection/infection/issues/3016)

**Gremlins (Go, v0.6.0)**
- `DefaultTimeoutCoefficient = 5`. Timeout = `max(coverage_elapsed, 1s) * coefficient`, where the baseline is the coverage run of the **whole** suite. Enforcement is a Go `context.WithTimeout` around `go test`, which gets `-timeout (2s + limit)` "to be sure it's gremlins that catches the test timeout". `ctx.Err() == DeadlineExceeded` → `TimedOut` — [gremlins internal/engine/executor.go](https://github.com/go-gremlins/gremlins/blob/main/internal/engine/executor.go)
- Scoring: test efficacy = `killed / (killed + lived)`, so TIMED OUT is excluded from both numerator and denominator (neither detected nor survived) — [gremlins report.go](https://github.com/go-gremlins/gremlins/blob/main/internal/report/report.go), [Gremlins unleash docs](https://gremlins.dev/latest/usage/commands/unleash/)
- `--workers` defaults to all CPU cores (half in integration mode). The docs say nothing about how workers affect timeouts — [Gremlins unleash docs](https://gremlins.dev/latest/usage/commands/unleash/)
- Gremlins #267 (open): "Everything times out when running twice in a row". Root cause found by a commenter: the baseline coverage run hit **Go's test cache**, so "timeout will become very low"; the mutant runs are uncached and blow through it. The workaround is to clear the test cache — [gremlins #267](https://github.com/go-gremlins/gremlins/issues/267)
- #144 (closed 2025-12, partially fixed in #260) and #261 (open): a whole-suite baseline gives per-package runs far too long a timeout. #261 proposes per-package adaptive timeouts that cache the measured time with a 2× safety margin — [gremlins #144](https://github.com/go-gremlins/gremlins/issues/144), [#261](https://github.com/go-gremlins/gremlins/issues/261)

**go-mutesting (avito-tech fork / zimmski original)**
- A fixed `--exec-timeout` of 10 s by default, passed as `go test -timeout 10s`. There is no baseline. A Go test timeout panics with a non-zero exit code, which the exec script and `main.go` treat like any test failure (killed). There is no separate timeout status. The original has `// TODO timeout here` for custom exec commands — [avito-tech go-mutesting options.go](https://github.com/avito-tech/go-mutesting/blob/master/internal/models/options.go), [main.go](https://github.com/avito-tech/go-mutesting/blob/master/cmd/go-mutesting/main.go), [zimmski test-mutated-package.sh](https://github.com/zimmski/go-mutesting/blob/master/scripts/exec/test-mutated-package.sh)

**mull (C/C++, 0.37.0)**
- `mutant_timeout = max(baseline.running_time * 10, minimum_timeout)`, where `minimum_timeout` defaults to 30 (ms), measured from one baseline run of the test program. The configured `--timeout` applies only to the warm-up and baseline runs — [mull rust/mull-tools/mull-runner.rs](https://github.com/mull-project/mull/blob/main/rust/mull-tools/mull-runner.rs). The maintainer described the same 10× rule in 2020: "the subsequent runs against mutants are then capped by the execution time of the original test multiplied by 10" — [mull #776](https://github.com/mull-project/mull/issues/776)
- `ExecutionStatus::Timedout` is a distinct status. The IDE reporter counts every status except Passed and NotCovered as killed, so a timeout is **killed** in the score — [mull ide_reporter.rs](https://github.com/mull-project/mull/blob/main/rust/mull-reporters/src/ide_reporter.rs), [execution_status.rs](https://github.com/mull-project/mull/blob/main/rust/mull-state/src/execution_status.rs)

**Major (Java)**
- Defects4J runs Major's mutation analysis with `timeoutFactor="16"` on its JUnit Ant task — [defects4j.build.xml](https://github.com/rjust/defects4j/blob/master/framework/projects/defects4j.build.xml)

### Inferences
- mutmut's CPU-time limit is the only mechanism found that resists CPU contention. A process that is starved of CPU accumulates no CPU time. But mutmut also enforces a wall-clock limit at half the CPU budget, and #545 shows that load still produces spurious ⏰. The wall clock binds first under contention, especially when tests wait on a shared database (I/O, not CPU).
- Infection #3592 reproduces todd's setup almost exactly: Docker in a VM, 12 cores, max threads, timeout counts flipping between runs. The maintainers' answer was fewer workers (80% of cores), not smarter timeouts.
- Gremlins #267 is a direct warning for a Go tool: if the baseline timing run hits Go's test cache, the timeout collapses. todd should make sure its unmutated timing run is not a cached `go test` result (for example with `-count=1`).

### Gaps
- I found no primary-source docs for Major's own timeout formula, or for whether its kill log separates timeouts from failures. I only found the Defects4J factor.
- "mutago" (Go): I found no tool by that name, so it is not covered.
- I did not verify what mutmut's "suspicious" status means in 3.x.

## Q5. Does any tool rerun a timed-out mutant, use CPU time, or scale by worker count/load average?

### Takeaway
**No tool I examined reruns a timed-out mutant to confirm a hang (alone, or with a larger limit).** None scales the timeout by worker count or system load average either. Requests for both exist (PIT #1083 load-scaling, mutmut #545 scale-by-children or re-measure at the configured parallelism) and neither has been implemented. The load-robust mechanisms in practice are: (a) CPU-time limits (mutmut RLIMIT_CPU); (b) execution counters instead of clocks (StrykerJS hit limit; planned by the PIT maintainer; proposed for Stryker.NET); (c) generous margins (cargo-mutants 5× with a 20 s floor, mutmut 15× + 1 s, mull 10×, Defects4J/Major 16×); (d) fewer workers (Infection 80% default, cargo-mutants "-j2 or -j3"); (e) not counting timeouts as detected (cargo-mutants, Gremlins; Infection `timeoutsAsEscaped`).

### Cited Findings
#### Comparison table
| Tool (version) | Limit derivation | Load/parallel-aware? | Timeout status & score effect | Rerun to confirm? |
|---|---|---|---|---|
| StrykerJS (10.1.1) | `netTime×1.5 + 5000 ms + overhead` (dry run, covering tests) + hit limit = dry-run hits×100 | No scaling. Docs say to raise timeoutMS "on a busy machine". Hit limit is load-independent | `Timeout`, counts as **detected** | No |
| Stryker.NET (5.0.0) | time-based (formula not verified) | No. #3904 calls it "non-deterministic" and proposes a hit counter | `Timeout`, detected | No |
| PIT (1.30.1) | per test: `round(t×1.25) + 4000 ms` | No. #1083 (load) closed: "plugin" + future "probe hits" | `TIMED_OUT`, `isDetected=true` | No |
| cargo-mutants (27.1.0) | `max(5×baseline, 20 s)`, `--timeout-multiplier`, `--minimum-test-timeout` | No. Docs warn of "spurious timeouts" with -j | `timeout`, **separate**, not caught, exit 3 | No |
| mutmut (3.8.0) | wall `(t_cover + 1)×15`; CPU rlimit = 2× that | Partly (CPU time). #545 open: "parallelism-blind" | ⏰, counts as detected in score | No (config change re-runs only ⏰) |
| cosmic-ray (8.3.8) | absolute `timeout` (s) | No | KILLED (docs say "incompetent") | No |
| Infection (0.35.9) | absolute `timeout` (s), default 10 in example | No. Default threads now 80% of cores | Timed Out, counts as detected unless `timeoutsAsEscaped` | No |
| Gremlins (0.6.0) | `max(coverage run, 1 s) × 5` (whole suite) | No | TIMED OUT, excluded from efficacy | No |
| go-mutesting | fixed 10 s `go test -timeout` | No | indistinguishable from killed | No |
| mull (0.37.0) | `max(baseline×10, 30 ms)` | No | Timedout, counted as killed | No |
| Major/Defects4J | `timeoutFactor=16` | No | not verified | not verified |

- Sources for each row are cited in Q1–Q4 above.
- Hit-limit rationale (StrykerJS): factor 100 is "intentionally a high value to prevent false positives" — [stryker-js mutant-test-planner.ts](https://github.com/stryker-mutator/stryker-js/blob/master/packages/core/src/mutants/mutant-test-planner.ts)
- PIT maintainer on the robust fix: "switching to a system based on number of probe hits rather than timings" — [pitest #1083](https://github.com/hcoles/pitest/issues/1083)
- mutmut #545 suggestions: "Scale the deadline by the number of concurrent children (estimate × children is a cheap upper bound for a shared-resource suite)" and "Re-measure the baseline estimate AT the configured parallelism before scoring" — [mutmut #545](https://github.com/boxed/mutmut/issues/545)

### Inferences
- Rerunning only the timed-out mutants alone (serially, on a quiet machine) with a larger limit is cheap, because timeouts are usually a small fraction of mutants. It directly separates Infection's "type A" (load) timeouts from "type B" (real hang) ones. It would be novel relative to these tools, not an established practice. (This is my inference; no tool does it.)
- For todd, the evidence-backed options in order of how directly the tools support them are:
  1. Classify a timeout as its own inconclusive outcome rather than "detected" (cargo-mutants, Gremlins, Infection opt-in).
  2. Widen the margin (every other tool uses ≥5× or a ≥4–20 s constant; todd's 2× is the tightest found).
  3. Use CPU time (mutmut).
  4. Use a deterministic counter (StrykerJS).
  5. Cap parallelism below the core count (Infection, cargo-mutants).
  6. Scale by concurrency or re-measure the baseline under load (proposed in mutmut #545 and PIT #1083, never shipped).
  7. Confirm by rerunning alone (not found in any tool).
- todd measures its baseline once on an idle machine and then runs mutants in parallel. That is exactly the situation mutmut #545 and PIT #1083 describe: a single-run estimate applied to contended runs.

### Gaps
- I found no tool that uses load average (`/proc/loadavg`, `getloadavg`) at all.
- I found no measurement of how much CPU-time limits reduce spurious timeouts compared with wall time in a mutation testing setting.

## Q6. Academic work on timeouts, infinite-loop mutants, and equivalent mutants killed by timeouts

### Takeaway
The literature treats timeouts mostly as an engineering detail. The common convention is "a timed-out mutant is considered killed". Papers acknowledge that it is undecidable whether a slow mutant is truly hanging. The key empirical paper on nondeterminism (Shi, Bell, Marinov, ISSTA 2019) measured how much flaky outcomes move PIT mutation scores, but it **excluded** timed-out mutants from its analysis. I found no study that quantifies load-induced false timeouts or equivalent mutants killed by timeouts.

### Cited Findings
- Vercammen, Demeyer, Borg, Pettersson, Hedin, "Mutation Testing Optimisations using the Clang Front-end": "Some injected mutants cause the test to go into an infinite loop… This is often done using a time out… A mutant which causes such a time-out is considered killed." And: "Mutants that are timed out can be considered as killed, as they would also time out in a continuous integration test." — [arXiv:2210.17215](https://arxiv.org/pdf/2210.17215)
- Shi, Bell, Marinov, "Mitigating the Effects of Flaky Tests on Mutation Testing" (ISSTA 2019). In the search summary, mutation scores varied by about 5 percentage points between runs. In the full text, about 4% of mutants and 9% of mutant-test executions had an "unknown" status. They classify mutants as killed, survived, or "errored (e.g., timeout due to an infinite loop)". Their remedy is reruns plus isolation for nondeterministically covered tests, and it "largely eliminated" unknown mutants. But: "We do not consider mutants where PIT reports an error (e.g. timeout or out-of-memory) as PIT's architecture does not allow us to capture any telemetry from mutation executions that entirely crash the JVM." — [PDF via NSF PAR](https://par.nsf.gov/servlets/purl/10104340), [ISSTA 2019 page](https://conf.researchr.org/details/issta-2019/issta-2019-Technical-Papers/9/Mitigating-the-Effects-of-Flaky-Tests-on-Mutation-Testing)
- A Prolog mutation-testing paper (search-snippet level, not read in full) defines the timeout as a constant plus twice the original runtime. It labels mutants that exceed it as "timeouts", separate from killed, and notes "it is undecidable whether an actual infinite loop was encountered or the mutant just runs significantly longer." — [arXiv:1808.07725](https://arxiv.org/pdf/1808.07725)
- Stryker.NET maintainer on predicting hangs statically: "You are dealing with the halting problem… there may be conditional exits" — [stryker-net #1099](https://github.com/stryker-mutator/stryker-net/issues/1099)

### Inferences
- Counting a timeout as "killed" rests on the claim that "they would also time out in CI". That holds only if the timeout reflects the mutant and not the measuring environment. Under todd's parallel load the premise fails, which is why equivalent mutants get "detected".
- The Shi et al. approach (rerun to resolve uncertainty, mark mutants that stay uncertain as "unknown" instead of guessing) is the closest academic precedent for confirm-by-rerun. It was applied to coverage flakiness, not timeouts.

### Gaps
- I found no paper that measures false-positive timeouts caused by machine load or parallel execution, or the rate of equivalent mutants "killed" by timeout.
- I did not find peer-reviewed work comparing CPU-time and wall-time limits, or hit counters and wall time, for mutant hang detection.
- I did not read the Prolog paper (arXiv:1808.07725) in full. Its claims above come from a search summary.
