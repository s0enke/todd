# Tracing the files a test's process tree reads, in Docker (#404)

Question (2026-11-15, #404): which tools and libraries can record the files a test's **whole process tree** reads, cheaply enough to key stored test outcomes on them, inside Linux Docker containers (locally and through a Docker VM on a remote host), for Go and PHP? The concept and prior art (Ekstazi, STARTS, RTSLinux, BuildXL, tup, testmon, Bazel/Gradle/Nx) are in [test-result-cache.md](test-result-cache.md), [mutation-cache-key.md](mutation-cache-key.md), [cross-process-coverage.md](cross-process-coverage.md) and [papers-test-selection-full-text.md](papers-test-selection-full-text.md); not repeated here.

Method: a local spike on todd's own tests (measured), then a deep-research run (5 search angles, 19 sources fetched, 94 claims, the top 25 put to a 3-vote adversarial check: 22 confirmed, 3 refuted).

## Spike on todd (measured, 2026-11-15)

- **Child processes are everywhere:** every root test starts children (`TestMain` runs `go build ./cmd/todd` in every root test process); so do 146 of 338 non-root tests (git, sh, go, mutago, the built test binaries; `/bin/sh` and the test binaries by absolute path, so PATH shims miss them).
- **Go's test log as the key** (`-test.testlogfile`, the test process only): ~0 of 522 repeat minutes in pass 2 since 2026-11-12 would have hit. The repeat cost sits in tests that start children; the child-free tests run in milliseconds.
- **`strace -f` covering children:** ~40 % of the repeat wall time (~65 % of the go test process time) would hit, all in non-root packages. Root never: every root test depends on the whole `cmd/todd` build, and the repeats coincided with root test edits. (Estimated from `hook-metrics.jsonl`, the edited files between runs and the import graph.)
- **strace in Docker:** works under Docker's default seccomp without `--cap-add SYS_PTRACE` (Docker 29.9.2, kernel 6.12; not tried on the guard host). Overhead 2–4x on tests that run go builds, +11 % on `sh` fakes, 3x on a 17 ms package.
- **What children read:** in both traced samples, no project file beyond `go build` compiling the module. `go build` opens every source of the packages it builds, even warm. Most traffic is outside the tree (GOROOT ~48k events, GOCACHE ~30k, temp fixtures): a key must leave those out or it never hits.
- One test (`added/TestOfRunsAddedTestsAlone`) fails under strace and passes without it.

Scripts and raw output were in a scratch dir (not kept in the repo).

## Short answer (research)

1. **ptrace narrowed by a seccomp filter** (`strace -f --seccomp-bpf -e trace=%file,%process`, or a Go tracer on u-root `pkg/strace` with a filter we add). No extra privileges, works in Docker's default profile, no BTF. Only the chosen syscalls stop, but file syscalls are exactly the frequent ones in a build, so the published 2x gain over plain ptrace is a best case.
2. **seccomp user notification** (`libseccomp-golang`, cgo, libseccomp ≥ 2.5, Linux ≥ 5.5 for log-and-continue). About the same cost per event as filtered ptrace (one round trip to the tracer per chosen syscall), with the same path race.
3. **eBPF** (Tracee, Tetragon, Inspektor Gadget, or a small cilium/ebpf / libbpfgo tracer). Likely the cheapest per event, but needs kernel BTF and `--privileged` or extra capabilities, and no source gives overhead numbers. In a Docker VM only with a recent VM kernel.

None of the sources measured file-syscall tracing of `go build`. The PHP half and most of the soundness half produced no verified claims.

## Findings

- **Filtered ptrace** (high, 3-0). A cBPF seccomp filter returns `SECCOMP_RET_TRACE` only for the chosen syscalls and `SECCOMP_RET_ALLOW` for the rest, so the rest cause no stop. strace's own benchmark: a kernel build traced only for `connect` took 24m54s with plain `strace -f`, 12m48s with `--seccomp-bpf`, 12m27s untraced. `connect` is rare there; `openat`, `stat` and `getdents` are not, and each still stops on entry and exit. Gaps for a key: `--seccomp-bpf` works only with `-f`; if the filter can't be installed, strace silently stops on every syscall; a call another filter rejects first (Docker's `ERRNO`) is never seen, which is harmless since it read nothing; it turns on `--kill-on-exit`. ([strace post](https://pchaigno.github.io/strace/2019/10/02/introducing-strace-seccomp-bpf.html), [vite-task PR 575](https://github.com/voidzero-dev/vite-task/pull/575))
- **u-root `pkg/strace`** (high, 3-0). Pure Go; follows forks, clones, vforks and execs; hands each syscall entry and exit, signal, exit and new child to a callback while the tracee is stopped. Its default `Trace()` stops on every syscall; the `secComp=true` mode of `New()` only resumes on seccomp events and installs **no** filter, so todd would add its own. Caveats: the loop waits on any child (`wait4(-1)`) and skips unknown pids, so a child whose first stop arrives before the parent's fork event might hang (from reading the code; no issue reported); one trace per process, and the caller must have no other children; amd64, arm64, riscv64 only; pkg.go.dev marks it "not in the latest version of its module". ([pkg.go.dev](https://pkg.go.dev/github.com/u-root/u-root/pkg/strace))
- **seccomp user notification** (high, 3-0/2-1). `SECCOMP_USER_NOTIF_FLAG_CONTINUE` (Linux 5.5+) lets the syscall run unchanged. The thread blocks in the kernel until the tracer answers; a notification carries only the thread id, syscall number and raw arguments, so a path is read from `/proc/<tid>/mem`. The man page warns of a time-of-check/time-of-use race (another thread rewrites the path buffer), which would put the wrong file in a key: rare, but possible in multithreaded Go programs and compilers. vite-task's CI saw filtered ptrace 11–20 % slower than user notification on its workloads. ([libseccomp-golang](https://pkg.go.dev/github.com/seccomp/libseccomp-golang), [seccomp_unotify(2)](https://man7.org/linux/man-pages/man2/seccomp_unotify.2.html))
- **eBPF tools need privileges** (high, 3-0; Tetragon 2-1). Tracee: `/sys/kernel/btf/vmlinux`, `CAP_BPF`+`CAP_PERFMON` (or `CAP_SYS_ADMIN`) plus `CAP_SYS_RESOURCE`, `CAP_SYS_PTRACE`, `CAP_SYSLOG`; Docker's default profile allows `bpf()` only with `CAP_BPF` or `CAP_SYS_ADMIN`. Inspektor Gadget's `ig` runs without Kubernetes but its container example uses `--privileged --pid=host -v /:/host`. Tetragon needs BTF and documents only root or `--privileged`. ([Tracee](https://aquasecurity.github.io/tracee/dev/docs/install/prerequisites), [Inspektor Gadget](https://github.com/inspektor-gadget/inspektor-gadget), [Tetragon FAQ](https://tetragon.cilium.io/docs/faq/))
- **eBPF in a Docker VM** (high, 3-0). Older Docker Desktop VMs had no BTF (Tetragon fails on 5.15.49-linuxkit); Docker Engine 24.0.6 with kernel 6.4.16-linuxkit works. Check each release with `docker run --rm alpine ls /sys/kernel/btf/vmlinux`. ptrace and seccomp need no BTF.
- **Per-syscall costs** (medium, 3-0). A strace-style ptrace intercept: ~20 µs per syscall (including decoding and printing); in-process interception by syscall user dispatch: 0.5–2 µs (Endokernel, arXiv 2021, LMBench). The verifier's notes put a seccomp-triggered ptrace round trip at ~6 µs and a user-notification round trip at ~4 µs (not checked on their own). ([Endokernel](https://arxiv.org/pdf/2108.03705))
- **A file tracer's real overhead can be large** (medium, 3-0). vite-task's seccomp+ptrace tracer, single CI runs: +938 % on a syscall-dense `access` micro-benchmark, +200 % on `launch`, against +49–59 % for its LD_PRELOAD path (which misses Go's raw syscalls). The PR was closed unmerged.
- **gVisor's Systrap** (medium, 3-0). Trapping syscalls in-process (seccomp → SIGSYS → handler, shared memory) beats `PTRACE_SYSEMU` on a getpid loop; default since mid-2023. An upper bound on what in-process interception saves; nothing shows runsc as a file-access logger for todd. ([gVisor blog](https://gvisor.dev/blog/2023/04/28/systrap-release/))

## What fits todd

- **First candidate:** filtered ptrace, recorded once per test while the coverage map is built (it already runs each test alone), not on every mutant run. A trace's cost then lands only on map builds; mutant runs look the key up.
- **Measure before building:** count the `openat`, `newfstatat`, `getdents64` and `execve` calls of the slow tests. That decides whether filtering beats the spike's 2–4x by much.
- **The key:** hash the project files the trace touched, plus directory listings (`getdents64`) by their content; leave out GOROOT, GOCACHE, the module cache, `/proc`, `/dev` and temp dirs.
- **Scope:** non-root packages first (all the hits); root keeps the whole-tree key, since every root test builds `cmd/todd`.
- **Alternative to tracing:** Go's test log plus a rule that child processes read nothing in the project except the go build of the module, checked now and then with a trace. That rule is a soundness assumption: the maintainer's decision.

## Caveats and open questions

- **Not covered by any verified claim:** fanotify; cilium/ebpf and libbpfgo specifics; runsc as a logger; BuildXL's Linux sandbox; Reverie, Hermit, rr; GitHub Actions runner kernels and BTF; all soundness details (directory listings, lookups of missing files, mmap reads, `openat2`/io_uring blind spots, the exclusion list, how BuildXL, RTSLinux and rattle hash traced files); **all of PHP** (stream wrappers, `get_included_files`, `auto_prepend_file`, Xdebug, PCOV, Infection, PHPUnit's result cache).
- Overhead numbers come from micro-benchmarks, one kernel build tracing only `connect`, one preprint and single CI runs.
- **Refuted:** that u-root's `secComp` flag installs a working filter (0-3); that vite-task left user notification for its per-syscall round trip (0-3); that strace overhead on file-heavy work explains the spike's 2–4x (1-2).
- **Open:** syscall counts of todd's slow tests; the exclusion and normalisation list; whether Docker's default profile still blocks io_uring and whether any tool in todd's stack reads through `openat2`, io_uring or mmap; for PHP, whether a PHP-level hook suffices or the OS tracer is needed.

Related: #404, #417, #446, #448.
