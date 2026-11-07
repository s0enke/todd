# How should todd share CPU between nested go test runs?

Deep-research run of 2026-11-07: 5 search angles, 21 sources, 25 claims checked by 3 adversarial votes each (19 confirmed, 6 refuted). Question: runner and scheduling ideas for todd's nested Go test runs on a shared 12-core Docker host (a VM, no CPU quota), where pass 2 runs up to 12 mutant `go test` processes at once. Measured 2026-11-07: load ~13 on 12 cores; 26 per-mutant runs timed out in two days (`hook-metrics.jsonl`). Rule: only speed and timeout stability may change, never verdicts.

**Short answer:**

- **Three uncoordinated limits stack.** todd runs up to 12 mutants at once. Each `go test` runs up to `-p` programs (builds *and* test binaries). Each binary runs up to `-parallel` `t.Parallel` tests. All three default to GOMAXPROCS = 12.
- **Go 1.25's container-aware GOMAXPROCS doesn't help here.** It lowers the default only to a cgroup CPU *quota*, and the host's VM has none.
- **cmd/go can't join a shared job pool.** Its jobserver request, [golang/go#36868](https://golang.org/issue/36868), has been open since 2020. So only todd can enforce a total.
- **Design that fits:**
  1. Split a fixed budget across mutants explicitly: pass `-p`, `-parallel` and/or `GOMAXPROCS` per mutant run so that mutants × per-run parallelism ≈ cores.
  2. Share the budget across todd sessions and CI with slots the kernel frees when a process dies: flock'd slot files, or tokens the *parent* todd takes and returns around each child. Never tokens held by processes that may be killed. Slots only cap how many runs todd starts, so (2) needs (1).
  3. Take the timeout baseline under the same concurrency the mutants run at, as R's mutator does: max(1.5 × slowest of `cores` concurrent baseline runs, 5 s). Keep todd's rerun-alone-on-timeout as the backstop.
- **No published speed-ups** for any of these. Bazel/Buck2/Gradle scheduling, mutation-tool worker pools, AIMD limiters and PSI throttling yielded no verified claim.

## Findings

- **The knobs multiply** (3-0, 5 claims):
  - `-p` is "the number of programs, such as build commands or test binaries, that can be run in parallel. The default is GOMAXPROCS".
  - "`-parallel` only applies within a single test binary."
  - Separate `go test` invocations add a third, uncoordinated factor. The worst case is 12 × 12 × 12. Real demand is lower: each binary is bounded by its own GOMAXPROCS, and only `t.Parallel` tests fan out. ([cmd/go](https://pkg.go.dev/cmd/go), [go-testflag](https://manpages.debian.org/unstable/golang-go/go-testflag.7.en.html), [test.go](https://go.googlesource.com/go/+/1c55f579be28c2e959bdfbe7688cba06556dff4b/src/cmd/go/internal/test/test.go))
- **Container-aware GOMAXPROCS** (3-0): "GOMAXPROCS will default to the CPU limit if it is less than the core count", only "if GOMAXPROCS is otherwise unspecified". The default is the minimum of CPU count, affinity mask and cgroup limit; shares and requests do not lower it. ([blog](https://go.googlesource.com/website/+show/33b532a2f57ccceaeaf826d86ca10b069ce5cd9e/_content/blog/container-aware-gomaxprocs.md), [runtime](https://pkg.go.dev/runtime))
- **No jobserver in cmd/go** (3-0): "The driving build system cannot safely start multiple Go builds without overloading the system, and it cannot detect when a Go build is doing very little work." Still open on 2026-11-07, as are the related #52387 and #48497.
- **The jobserver protocol** (3-0, 5 claims): a pipe or fifo pre-loaded with one byte per slot. Read a byte to take an extra slot, write the same byte back to release it. Every process has one implicit slot that is never written back, so `-jN` means N−1 tokens. make 4.4+ defaults to `--jobserver-auth=fifo:PATH`. LLVM and Rust's `jobserver` crate (Cargo) implement it. ([GNU make](https://www.gnu.org/software/make/manual/html_node/POSIX-Jobserver.html), [docs.rs/jobserver](https://docs.rs/jobserver), [LLVM](https://llvm.org/docs/doxygen/Jobserver_8h_source.html))
- **Tokens leak when the holder is killed** (3-0): "This crate makes no attempt to release tokens back to a jobserver on abnormal exit." That matters for todd, which kills mutants on timeout and would share the pool across sessions. The remedies (the parent holds the token around the child, as make does; or flock'd slot files the kernel releases; or a supervising server, #434) are verifier inferences. ([docs.rs/jobslot](https://docs.rs/jobslot))
- **Every go test timeout is wall-clock** (3-0): `-timeout` panics inside the test binary. cmd/go kills it at timeout + max(1 m, timeout/10). Neither is a CPU-time budget, so load from CI or other guards trips todd's per-mutant limits, which come from an uncontended baseline.
- **Contended baselines** (medium, 3-0): R's mutator runs the suite once alone, then `cores` copies at once, and takes the slowest: "the timeout must account for contention … max(contended_baseline * 1.5, 5s) … self-calibrates". One tool's docs, no measurements. ([mutator vignette](https://cran.r-project.org/web/packages/mutator/vignettes/configuration.html))

## For todd: next steps (inference)

1. **Measure before building.** On the real corpus, compare splits of 12 cores in pass 2: many mutants at `-p 1`, GOMAXPROCS 1–2, versus fewer mutants with more parallelism each. Record wall time and timeout rate.
2. **Pass the per-run budget explicitly** through the argv todd builds (`-p`, `-parallel`) or the environment (`GOMAXPROCS`, which cmd/go's `-p` default and the test binaries inherit).
3. **Contended baseline in pass 2:** time the unmutated run with as many copies as mutant slots.
4. **Cross-session pool:** it must live where runs start, on the guard host or a volume shared by the containers, behind the rsync + `docker compose run` prefix. Pipe file descriptors do not survive that path. A single queue server (#434) may be the more robust home.

## Caveats and open questions

- **Refuted:**
  - "explicit GOMAXPROCS capping is dependable" (0-3, in the context of golang/go#81180, unresolved): check before relying on GOMAXPROCS alone rather than `-p`/`-parallel`.
  - "unrelated processes can open make's fifo, so one machine-wide pool works" (1-2).
  - "the jobserver is a cross-process semaphore with RAII release" (0-3, twice).
  - "an uncontended baseline fires on nearly every mutant" (0-3, overstated).
- **Not verified:** flock semantics on the VM's bind mounts across containers and host; CPU-time budgets through `docker compose run` (the test binary is not todd's child; rusage would have to come from cgroup stats); load-adaptive throttling (AIMD on wall-time inflation, PSI in the VM) without a feedback loop on outcomes.
- **Scope:** Go behaviour checked is 1.25–1.27.

Related: #413, #434, #396, #335, `research/test-speed-hints.md`, `docs/modularity-review/2026-11-04/`.
