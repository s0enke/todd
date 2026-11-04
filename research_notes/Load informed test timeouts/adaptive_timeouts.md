# Adaptive, load-aware timeouts outside mutation testing (test runners, build systems, CI, distributed systems)

Scope: general techniques for telling "hung" from "slow because the machine is busy". Context: todd stops a mutant run at 2x a once-measured unmutated run + 10 s, many runs go in parallel in Docker on one shared host, and a timeout counts as "detected", so load flips verdicts.

## 1. CPU-time vs wall-clock limits: what each detects, and combining them

### Takeaway
A CPU-time limit ignores time the process spends waiting for a CPU, so machine load does not trip it. It catches busy-loop hangs (the usual mutant hang: a flipped loop condition) but never fires for a process that is blocked (sleep, deadlock, waiting on I/O or a channel). The proven pattern, used by competitive-programming sandboxes, is a tight CPU-time limit as the main limit plus a much looser wall-clock limit as a backstop for sleeping or blocked programs.

### Cited Findings
- `RLIMIT_CPU` (setrlimit): "When the process reaches the soft limit, it is sent a SIGXCPU signal." The signal can be caught. If the process keeps using CPU it gets SIGXCPU once per second until the hard limit, then SIGKILL. — [getrlimit(2) man page](https://man7.org/linux/man-pages/man2/getrlimit.2.html)
- The isolate sandbox (used for programming contests) has two separate limits:
  - `--time` measures CPU time: "Time in which the OS assigns the processor to other tasks is not counted."
  - `--wall-time`: the clock "does not stop when the program has lost the CPU or when it is waiting for an external event."
  - The docs recommend `--time` as the main limit and setting "`--wall-time` to a much higher value as a precaution against sleeping programs."
  - `--extra-time` lets a program run a little past the limit so its real time can be reported.
  - The meta file records both `time` (CPU) and `time-wall`, plus `status` TO (timed out) and `killed`.
  — [isolate(1)](https://www.ucw.cz/isolate/isolate.1.html)
- cgroup v2 `cpu.stat` always reports `usage_usec`, `user_usec` and `system_usec` for all processes in the cgroup "(including those in descendant cgroups)". With the cpu controller enabled it also reports `nr_periods`, `nr_throttled` and `throttled_usec`. `cgroup.kill` (write "1") SIGKILLs the whole cgroup tree. `cgroup.freeze` stops a subtree. — [Linux cgroup v2 admin guide](https://docs.kernel.org/admin-guide/cgroup-v2.html)
- Go exposes a finished child's CPU time through `(*os.ProcessState).UserTime()`, `SystemTime()` and `SysUsage()`. — [pkg.go.dev/os](https://pkg.go.dev/os#ProcessState.SysUsage) (the page was truncated, so only the signatures were confirmed; see Gaps)

### Inferences
- How the hang types map to limits:
  - A busy loop (infinite `for` caused by a mutated condition) burns CPU at about 1 core. Its CPU time grows at the same rate whether or not the host is loaded, so a CPU-time limit derived from the unmutated run's CPU time separates "hung" from "slow" without depending on load.
  - Blocked hangs (deadlock, `time.Sleep` with a mutated duration, waiting on a channel, `select{}`) use almost no CPU. A CPU limit never fires, so a wall-clock backstop is still required.
  - Under load, a blocked hang still only ends at the wall limit, but that limit can be generous (isolate's "much higher value") because it is the rare path.
- Combined rule, in the style of isolate: kill at CPU > k_cpu x baseline_cpu (busy hang) OR wall > generous limit (blocked hang).
  - Only the first rule is sensitive to the baseline.
  - The second rule is where load still matters, but with a large multiplier it rarely misfires.
- Caveats for a Go test binary:
  - Go's GC and runtime threads add CPU time that scales with GOMAXPROCS and allocation. A parallel test package can use several cores, so its CPU time exceeds its wall time.
  - The baseline should therefore be CPU time measured the same way (whole process tree), not wall time.
  - `RLIMIT_CPU` is per process. If todd runs `go test` (the `go` command plus a child test binary), the limit would have to be set on the test binary, or the CPU time read from the cgroup / `RUSAGE_CHILDREN` and enforced by polling.
- Measuring options:
  - Poll `cpu.stat usage_usec` of a per-run cgroup, or of the container, since Docker creates a cgroup per container. This is deterministic, structured kernel data, which fits todd's "no string heuristics" rule.
  - Poll `/proc/<pid>/stat` utime+stime for the process tree.
  - Use rusage after the run (`ProcessState.SysUsage`). This gives a post-hoc classification but no live kill.
- Post-hoc classification is useful even without a live CPU kill. When a run hits the wall timeout, compare its CPU time to the baseline:
  - CPU about equal to wall x 1 core and well above the baseline CPU means a genuine busy hang.
  - Low CPU but long wall means either a blocked hang or starvation. Separate these by looking at CPU pressure (Q2) or by rerunning (Q4).

### Gaps
- I could not confirm from the truncated pkg.go.dev page whether `SysUsage` returns `*syscall.Rusage` on Unix and whether it includes grandchildren. Standard POSIX wait4 semantics include the child's waited-for descendants, but I did not verify this against a primary source here.
- I found no test runner (Go, nextest, pytest, Bazel) that offers a CPU-time test timeout. All the runners I looked at use wall clock. CPU-time limits appear in judge sandboxes (isolate), not test runners.
- The CPU-time accuracy of Docker Desktop on macOS: containers run inside a Linux VM, so cgroup CPU accounting is per-VM-vCPU time. Not verified.

## 2. Scaling timeouts by load (load average, job count, PSI) and what test runners actually do

### Takeaway
None of the mainstream test runners scale timeouts automatically by load. Bazel, Go, pytest-timeout and nextest all use static wall-clock limits that the user chooses or overrides. Their docs say to make limits generous: they are for catching hangs, not timing. The kernel does provide a precise load signal: PSI `cpu.pressure`, system-wide or per cgroup. It reports the share of time runnable tasks waited for a CPU, which can be used to stretch a timeout or to discount stalled time.

### Cited Findings
- **Bazel: static size classes.**
  - Timeout labels are short 60 s, moderate 300 s, long 900 s and eternal 3600 s.
  - `size` implies a timeout (small→short, medium→moderate, large→long, enormous→eternal).
  - `--test_timeout` overrides the limit, and it is suggested for manual runs under known slow conditions.
  - `--test_verbose_timeout_warnings` flags tests whose timeout is too big. The guidance is to "set timeouts as tight as possible without causing flakiness".
  - Tests are guaranteed ≥1 CPU core, and the `cpu:n` tag raises the reservation.
  - The runner "must not report a test as passing after sending a signal to the test process".
  — [Bazel Test Encyclopedia](https://bazel.build/reference/test-encyclopedia)
- Bazel `--test_timeout` takes either one value or "four comma-separated values... specifying individual timeouts for short, moderate, long and eternal tests". `--local_resources` accepts host-relative expressions such as `cpu=HOST_CPUS-1` and `memory=HOST_RAM*.5`. — [Bazel user manual](https://bazel.build/docs/user-manual)
- Practitioners found `--test_verbose_timeout_warnings` reporting cached results incorrectly and removed it. — [gerrit-ci-scripts commit](https://gerrit.googlesource.com/gerrit-ci-scripts/+/b49b8332937956a5bd1eabc2e1a615dafbe41bb4%5E%21/)
- **Go test.**
  - `-timeout`: "If a test binary runs longer than duration d, panic... The default is 10 minutes."
  - `-cpu` sets the GOMAXPROCS list, `-parallel` caps parallel t.Parallel tests, and `-p` sets package-level parallelism.
  - "A cached test result is treated as executing in no time at all... reused regardless of -timeout setting".
  — [cmd/go test flags](https://pkg.go.dev/cmd/go/internal/test)
- **pytest-timeout.**
  - On timeout it dumps all threads' stacks.
  - The docs warn that it is for hangs and deadlocks, not "precise timings or performance regressions".
  - It has no load awareness.
  — [pytest-timeout on PyPI](https://pypi.org/project/pytest-timeout/)
- **cargo-nextest.**
  - `slow-timeout = { period = "30s", terminate-after = 4 }` marks a test SLOW at each period and kills it after N periods.
  - On kill it sends SIGTERM to the process group, waits a grace period (default 10 s), then SIGKILL.
  - `on-timeout = "pass"` (0.9.115) can record a timeout as a pass, intended for fuzz tests.
  - Per-test overrides go through filters, and `global-timeout` caps the whole run.
  - The docs describe no load-based or history-based adaptation.
  — [nextest slow tests](https://nexte.st/docs/features/slow-tests/)
- **Linux PSI.**
  - `/proc/pressure/cpu`, `memory` and `io` each have lines like `some avg10=0.00 avg60=0.00 avg300=0.00 total=0`.
  - "some" is the share of time at least one task is stalled on the resource.
  - `total` is cumulative stall time in µs.
  - Every cgroup v2 directory has `cpu.pressure` in the same format.
  - Triggers (`some 150000 1000000`) can be polled. The window is 500 ms–10 s, and unprivileged users must use multiples of 2 s.
  — [kernel PSI docs](https://docs.kernel.org/accounting/psi.html)

### Inferences
- Three ways to turn a load signal into a timeout:
  - **(a) Scale up front.** Set the limit to base x f(load), for example f = 1 + parallel_jobs/cores, or use the 1-minute loadavg divided by cores. This is cheap but coarse, and loadavg lags (exponential average, 1/5/15 min).
  - **(b) Discount stalled time (preferable).** Read the run's own cgroup `cpu.pressure` `total` (µs) at start and while polling. "Effective wall" = wall − Δ(some-stall total). The limit then applies to time the run could actually have been running. This is close to measuring CPU time but still counts blocked/sleep time, so it also covers blocked hangs. It uses only structured kernel counters.
  - **(c) Pause the clock while system PSI is above a threshold.** A PSI trigger could notify the supervisor.
- A static, generous multiplier (Bazel/Go style) is the industry default. todd's 2x+10 s is much tighter than anything in mainstream test runners, which is why load flips verdicts. The runners above choose generous limits because a false timeout fails the build.
- On Docker Desktop for Mac, loadavg and PSI inside the container describe the Linux VM, not macOS. They do capture contention among todd's own parallel containers, the main self-inflicted source, but they miss host-side contention such as other host apps stealing VM vCPU time. This is not verified; see Gaps.

### Gaps
- I could not verify whether Docker Desktop's LinuxKit kernel has `CONFIG_PSI` enabled, or whether `/proc/pressure` is visible inside containers by default.
- Bazel's `--local_test_jobs` and `--test_timeout_filters` were not in the fetched pages. The Bazel docs I fetched describe no load-scaling of timeouts.
- I did not research Buck2, Gradle or JUnit timeout semantics (time budget). As far as I know they too offer static per-test timeouts (JUnit 5 `@Timeout`, Gradle `Test.timeout`), but this is unverified.

## 3. Adaptive timeouts from history (percentiles, TCP RTO, hedging, adaptive concurrency)

### Takeaway
The canonical adaptive timeout is TCP's RTO: a smoothed mean plus 4x the smoothed deviation, with a floor, and doubling on expiry. GNU parallel applies the same idea to batch jobs with `--timeout N%` (a percentage of the median runtime of successful jobs). History-based percentile limits (p90/p95/p99 of past durations) are the norm for hedging and concurrency control in RPC systems. None of the test runners surveyed (nextest, Go, pytest-timeout, Bazel) does this natively.

### Cited Findings
- **TCP RTO (RFC 6298).**
  - First sample: SRTT←R, RTTVAR←R/2, RTO←SRTT+max(G, K·RTTVAR) with K=4.
  - Updates use alpha=1/8 and beta=1/4.
  - Initial RTO is 1 s, and the RTO SHOULD be rounded up to a 1 s minimum.
  - On expiry "RTO ← RTO * 2" (backoff).
  - Karn's algorithm: never take samples from retransmitted segments, because they are ambiguous.
  — [RFC 6298](https://www.rfc-editor.org/rfc/rfc6298)
- **GNU parallel `--timeout`.** "If duration is followed by a % then the timeout will dynamically be computed as a percentage of the median average runtime of successful jobs. Only values > 100% will make sense." Jobs are killed per `--term-seq` (default `TERM,200,TERM,100,TERM,50,KILL,25`). — [GNU parallel manual](https://www.gnu.org/software/parallel/parallel.html)
- **gRPC hedging (A6).**
  - Fixed `hedgingDelay` and `maxAttempts`.
  - A token-bucket retry throttle: −1 token per failure and +`tokenRatio` per success. Retries and hedges are blocked when tokens ≤ maxTokens/2.
  - The hedging delay is not adaptive. Only server pushback changes it.
  — [gRPC proposal A6](https://github.com/grpc/proposal/blob/master/A6-client-retries.md)
- **Envoy adaptive concurrency (gradient controller).**
  - It periodically pins concurrency to `min_concurrency` to measure an ideal minRTT under low load. It then samples a percentile RTT (e.g. p90) per window.
  - `gradient = (minRTT + B) / sampleRTT` with `B = minRTT * buffer_pct`, and `limit_new = gradient * limit_old + headroom`, where headroom is about √limit.
  - Jitter staggers the minRTT measurements across hosts.
  — [Envoy adaptive concurrency filter](https://www.envoyproxy.io/docs/envoy/latest/configuration/http/http_filters/adaptive_concurrency_filter)
- "The Tail at Scale" (Dean & Barroso) says tail-tolerant techniques give fault tolerance at "low additional overheads". The fetched abstract had no hedging numbers, and the CACM full text returned 403. — [Google Research](https://research.google/pubs/the-tail-at-scale/)

### Inferences
- How the RFC 6298 pattern maps to todd:
  - Collect per-test (or per-package) durations from the unmutated/coverage run, ideally several samples.
  - Set limit = mean + 4·dev, with a floor (like RTO's 1 s minimum, or todd's +10 s).
  - Double the limit and retry on timeout (RTO backoff), so a single timeout never becomes a verdict directly.
  - Karn's rule translates to: don't feed timed-out or killed runs back into the baseline.
- With a single unmutated sample there is no variance estimate. That is the core weakness of "2x one measurement". Taking 3–5 baseline samples, or taking them under the same parallelism as the mutant runs, gives a real dev term.
- Envoy's minRTT idea transfers directly. Measure the baseline under low concurrency to get the "ideal" duration. Compare it with samples under current concurrency to obtain a live "load inflation factor" (sampleRTT/minRTT), then multiply the mutant timeout by it. Unmutated reruns, or the finished runs of other surviving mutants of the same tests, can serve as samples.
- GNU parallel's `--timeout 200%` of the median of successful jobs is the closest off-the-shelf analogue to todd. Basing it on the median of *recently completed runs* rather than one upfront measurement makes it track load automatically.

### Gaps
- I could not fetch the "Tail at Scale" full text (CACM 403), so the specific numbers (hedge after p95 latency, the p99.9 reduction) are not verified here.
- I did not find primary documentation of Buildkite, Datadog or other CI "test analytics" products deriving timeouts from duration history. As far as I found, they report p50/p95 durations but do not enforce them as limits (unverified).
- I did not find evidence that nextest or Bazel use historical durations for timeouts. Bazel uses history only for warnings about oversized timeouts.

## 4. Confirm-before-classify: rerun on timeout/failure, flaky quarantine

### Takeaway
Retrying failures and labelling pass-on-retry as "flaky" is standard: Bazel `--flaky_test_attempts`, nextest `--retries` with FLAKY status and `--flaky-result fail`, GNU parallel `--retries`, and Meta CI. Meta goes further and fits a Bayesian per-test flakiness probability (PFS) from ordinary retry results. For timeouts specifically, the RTO pattern says to retry with a doubled limit. Rerunning with less contention (alone, or at lower parallelism) is a natural extension, but I found no runner that does it automatically.

### Cited Findings
- `--flaky_test_attempts` is "the maximum number of times a test should be attempted if it fails for any reason". `--runs_per_test` repeats tests. — [Bazel user manual](https://bazel.build/docs/user-manual)
- Bazel CI uses `--flaky_test_attempts=3`. A pass on retry is reported as FLAKY, and the pipeline can be made to fail on flaky results. — [bazel continuous-integration commit](https://bazel.googlesource.com/continuous-integration/+/02e07223ff30c80ca89641293a69580cd58a1546%5E%21)
- **nextest retries.**
  - `--retries N` gives N+1 attempts. A pass on retry is shown as `FLAKY 2/3` and by default counts as success.
  - Backoff can be fixed or exponential with `max-delay`, and `jitter` is available.
  - `--flaky-result fail` (0.9.131) treats pass-on-retry as failure.
  - Retries can be overridden per test via filters.
  - The docs don't say whether retries run in isolation.
  — [nextest retries](https://nexte.st/docs/features/retries/)
- GNU parallel `--retries n`: "If a job fails, retry it on another computer on which it has not failed." It also has `--load` (only start jobs if load < max), `--memfree` and `--noswap` admission controls. — [GNU parallel manual](https://www.gnu.org/software/parallel/parallel.html)
- **Meta PFS.**
  - PFS is the probability a test fails in a "good" state (code and world state that would pass on retry).
  - It is fitted in Stan by Bayesian inference from normal CI results (a failing attempt is retried) with no extra runs.
  - The output is a posterior, where a wide posterior means more data is needed.
  - Rising scores create tickets. Tests that deteriorate are quarantined, i.e. made "ineligible for change-based testing".
  - Unit-test frameworks sit well below 1% flakiness, and some E2E frameworks reach about 10%.
  - The post does not discuss timeouts or resource contention.
  — [Meta Engineering, "Probabilistic Flakiness" (2020)](https://engineering.fb.com/2020/12/10/developer-tools/probabilistic-flakiness/)
- **Google flakiness by test size.**
  - Over one week, 0.5% of small, 1.6% of medium and 14% of large tests were flaky.
  - Flakiness correlated with binary size (r²=0.82) and RAM used (r²=0.76).
  — ["Where do our flaky tests come from?", Google Testing Blog 2017](https://testing.googleblog.com/2017/04/) (via search snippet; full post not fetched)
- About 84% of observed pass→fail transitions involved a flaky test. — [Google Testing Blog 2016, John Micco](https://testing.googleblog.com/2016/05/flaky-tests-at-google-and-how-we.html) (stat from search snippet; the fetched page lacked the post body)
- Google comment replies on that post: "Our rerun mechanism is only used for tests that are marked as flaky or when users specifically request it." — [same post](https://testing.googleblog.com/2016/05/flaky-tests-at-google-and-how-we.html)

### Inferences
- What a confirm-on-timeout rerun for todd would look like:
  - When a mutant times out, don't record "detected (timeout)" immediately.
  - Queue a confirm run with a larger limit (2x, as in the RTO backoff) and/or at reduced parallelism (alone or with few siblings).
  - If it finishes and the tests pass, the mutant survived, and the original was a false timeout. If it times out again, the hang is confirmed. If it fails a test, it is detected by failure.
- The cost is bounded. Only timed-out mutants are rerun, and true hangs pay one extra limit duration.
- Combining with CPU accounting (Q1) can skip most confirms. A timed-out run whose CPU time is far above the baseline CPU is a confirmed busy hang. Only low-CPU timeouts (blocked or starved) need a confirm run.
- Meta's asymmetry ("a passing test indicates the absence of regression") maps onto mutants: one completed passing run proves "survived", while a timeout is weak evidence. Requiring confirmation for the weak outcome only is consistent with that.

### Gaps
- I found no published test runner that automatically reruns a *timed-out* test in isolation or at lower parallelism. Retries in Bazel and nextest are generic "on failure" retries with the same limit.
- The full Google 2016/2017 posts were not retrieved, so their statistics come from search snippets.

## 5. Limiting concurrency to avoid self-inflicted load

### Takeaway
Build tools gate job *starts* rather than stretching timeouts:
- make `-l` and GNU parallel `--load` use load average or running processes.
- GNU parallel `--memfree` and `--noswap` add memory gates.
- Bazel uses resource reservations: `cpu:n` and `--local_resources=cpu=HOST_CPUS-1`.
- Envoy adapts the concurrency limit from latency inflation against a low-load baseline.

Capping parallelism at about the number of cores, or adapting it, removes most self-inflicted slowdown, which is the dominant cause in todd's setup.

### Cited Findings
- GNU make `-l`: "when make goes to start up a job, and it already has at least one job running, it checks the current load average". If the load is not below the limit, it waits "until the load average goes below that limit, or until all the other jobs finish." — [GNU make manual, Parallel Execution](https://www.gnu.org/software/make/manual/html_node/Parallel.html)
- GNU parallel `--load max-load`: "Do not start new jobs on a given computer unless the number of running processes on the computer is less than max-load." Also `--memfree` ("If less than size bytes are free, no more jobs will be started") and `--noswap` (no new jobs while there is both swap-in and swap-out activity). — [GNU parallel manual](https://www.gnu.org/software/parallel/parallel.html)
- Bazel reserves ≥1 core per test, with `cpu:n` to raise it, and caps local resources via `--local_resources=cpu=HOST_CPUS-1` and similar. — [Bazel Test Encyclopedia](https://bazel.build/reference/test-encyclopedia); [Bazel user manual](https://bazel.build/docs/user-manual)
- Go: `-p` (package-level parallelism) and `-parallel` (in-package t.Parallel cap) bound concurrency. `-cpu` sets GOMAXPROCS. — [cmd/go test flags](https://pkg.go.dev/cmd/go/internal/test)
- Envoy adaptive concurrency uses `limit_new = gradient*limit_old + headroom`, with the gradient derived from latency inflation over the minRTT baseline. — [Envoy docs](https://www.envoyproxy.io/docs/envoy/latest/configuration/http/http_filters/adaptive_concurrency_filter)
- gRPC throttles retries with a token bucket, so retries cannot amplify overload. — [gRPC A6](https://github.com/grpc/proposal/blob/master/A6-client-retries.md)

### Inferences
- The cleanest fix for todd is to account for each mutant run's own parallelism.
  - A Go test binary already uses GOMAXPROCS = all cores, and `go test` runs packages in parallel (`-p`). N such runs in parallel oversubscribe the VM by about N times.
  - Options: a job-slot cap of cores / per-run CPU need, setting GOMAXPROCS per run to cores/N (Bazel-style CPU reservation), or both.
- Measuring the baseline under the same concurrency as the mutant runs makes "2x baseline" meaningful again: the baseline already contains the contention.
- Adaptive admission in the style of Envoy or GNU parallel `--load`:
  - Start new mutant runs only while cgroup/system CPU PSI `some avg10` is below a threshold, or while recent unmutated-equivalent runs are within x% of the low-load baseline.
  - This keeps the system in the regime where the fixed timeout is valid.
- Retry/confirm runs (Q4) should be throttled, like gRPC's token bucket, so that a wave of load-induced timeouts doesn't trigger a wave of reruns that worsens the load.

### Gaps
- I did not verify GNU make's Linux-specific behaviour. (I recall that newer versions read the runnable-process count from `/proc/loadavg` instead of the 1-minute average, but the manual page fetched does not say so.)
- I found no data on how much oversubscription Docker Desktop on Apple Silicon tolerates before wall times inflate, so todd would need to measure it.
