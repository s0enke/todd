# Performance: would a Rust rewrite make todd faster?

Scope: todd is a Go CLI started once per Edit/Write by a Claude Code hook. It spends almost all of its wall time waiting on child processes (`go test -json`, mutago, Infection), started through `docker exec` / `docker compose run`. The measured slow check took 74 min of wall time, nearly all of it in child test and mutant runs. This note covers performance only.

## 1. Startup cost of Go vs Rust binaries (runtime init, GC) for a short-lived hook process

### Takeaway
Hello-world binaries in Go and Rust both start in well under 1 ms on x86, and the gap between them is a fraction of a millisecond either way. The Go runtime's init and GC add nothing you could measure in a process that then runs for seconds to minutes.

### Cited Findings
- bdrung/startup-time, **2018, older source**: each hello world was run 1000 times through a small C launcher, pinned to one core (`taskset -c 0`). Results on an Intel i5-2400S: C 0.26 ms, **Go 0.41 ms (go1.8.3/1.9.3)**, **Rust 0.51 ms (rustc 1.21/1.22)**, Bash 0.71 ms, Python3 25.84 ms, Java 54.55 ms. On a Raspberry Pi 3: Go 4.10 ms, Rust 4.42 ms. — [bdrung/startup-time](https://github.com/bdrung/startup-time)
- A similar community benchmark (version and date not verified) lists Rust 0.64 ms, Go 0.88 ms and C 0.38 ms. The two sources disagree on which language is faster, and both gaps are under 0.5 ms. — [chocolateboy/startup-time](https://www.github.com/chocolateboy/startup-time)
- One hyperfine run on a 2019 MacBook Pro measured a compiled Go hello world at about 40.5 ms and `go run` at about 285.7 ms. That is much higher than the Linux numbers above. macOS process startup and the measuring method probably explain it. It shows that the OS and the harness dominate such numbers, not the language. — [timsneath/time](https://github.com/timsneath/time)
- Since Go 1.16, `GODEBUG=inittrace=1` prints the time and allocations of each package's init. The commit's example output shows `init runtime @0.059 ms, 0.026 ms clock, 0 bytes, 0 allocs`, so runtime init takes tens of microseconds. — [Go commit 7c58ef7](https://go.googlesource.com/go/+/7c58ef732efd9bf0d0882bb95371ce1909924a75); [golang/go#41378](https://github.com/golang/go/issues/41378)
- A 2023 write-up on fast Go startup says slow init in Go programs usually comes from loading assets (images, text and config files) in init, not from the runtime. — [eblog.fly.dev "startfast"](https://hn.jakechampion.name/reader/https://eblog.fly.dev/startfast.html)
- Go GC: "the Go GC has a minimum total heap size of 4 MiB, so if the GOGC-set target is ever below that, it gets rounded up." — [Go GC guide](https://go.dev/doc/gc-guide)

### Inferences
- The start difference per hook call, about 0.1–0.5 ms, is roughly 10⁻⁷ of a 74-minute check. Even across thousands of hook calls a day it adds up to seconds.
- A process that holds a few MiB of heap triggers few or no GC cycles before it exits, because of the 4 MiB minimum. Startup GC cost in Go is effectively zero.
- todd is started via a Claude Code hook. The parent's own spawn and pipe setup, and any `docker exec` that follows, sit on the same latency path and almost certainly cost more than the language runtime's init. That is an inference; see Gaps.

### Gaps
- I found no recent (2024–2026) rigorous hyperfine comparison of Go and Rust hello worlds on the same Linux machine. The best data is from 2018. Go's runtime has grown since then; the inittrace example suggests runtime init is still tens of µs, but I have no newer end-to-end number.
- I found no published measurement of `docker exec` or `docker compose run` startup latency in this pass. Measuring it on the maintainer's machine (`hyperfine 'docker exec <c> true'`) would put the language startup difference in context.

## 2. Process spawning and pipe I/O: Rust std::process vs Go os/exec

### Takeaway
On Linux, both Go (since 1.9) and Rust (on glibc ≥ 2.24) spawn children with a vfork-style clone (`CLONE_VM|CLONE_VFORK`). That avoids fork's page-table copy, which grows with heap size. Both languages pay the same kernel cost per spawn, roughly 100 µs on a laptop. I found no head-to-head benchmark, and there is no mechanism that would make Rust faster here.

### Cited Findings
- Go issue 5838 reported that `os/exec` from a Go process with a very large virtual memory footprint failed or slowed because of fork. It proposed CLONE_VFORK, and the discussion found that CLONE_VM must be set alongside it. — [golang/go#5838](https://golang.org/issue/5838)
- Go 1.9 switched Linux spawning to `CLONE_VFORK|CLONE_VM` (secondary accounts). Later work extended the vfork path to arm64, ppc64x and s390x (2019), then to the remaining Linux platforms (2021). — [golang/go#31936](https://golang.org/issue/31936); secondary: [besthub.dev on ForkLock and Go 1.9](https://www.besthub.dev/articles/why-go-1-8-s-forklock-can-hang-goroutines-and-how-go-1-9-solves-it-b9e8dc24a328)
- Rust std on Linux (Kobzol, Jan 2024): with glibc ≥ 2.24, Rust uses `posix_spawnp`, which issues `clone3(CLONE_VM|CLONE_VFORK)`. With older glibc or complex spawn options, it falls back to `fork`+`exec` plus a socketpair. — [Kobzol, "Process spawning performance in Rust"](https://kobzol.github.io/rust/2024/01/28/process-spawning-performance-in-rust.html)
- Kobzol's numbers: 10,000 spawns took "a little bit under a second" on a laptop (about 100 µs each, glibc 2.35, kernel 5.15). 25,000 spawns took about 20 s on an HPC cluster (glibc 2.17, kernel 3.10, about 800 µs each). On the fork path, 10,000 spawns took 5 s with 1 GiB allocated in the parent and 25 s with 5 GiB. Growing the environment from 50 to 250 variables made spawning about 50% slower. — [Kobzol 2024](https://kobzol.github.io/rust/2024/01/28/process-spawning-performance-in-rust.html)
- Rust issue #87764 describes slow `Command::spawn` with about 4 GiB allocated on older glibc, caused by falling back to `fork`. The same issue notes that Go has avoided fork since 1.9. — [rust-lang/rust#87764](https://github.com/rust-lang/rust/issues/87764)
- Indirect comparison: in a spawn-per-request HTTP server benchmark, Go reached 5,227 req/s and Rust (tokio) 5,466 req/s, about 4% apart. The test covers the whole server, not spawning in isolation. — [Val Town, "Why is spawning a new process in Node so slow?"](https://blog.val.town/node-spawn-performance)
- Go 1.23 made `os.Process` use a pidfd on Linux (kernel ≥ 5.4) to avoid PID-reuse mistargeting. This is a correctness change, "fully transparent to a user". I found no performance claim tied to it. — [Go website commit documenting pidfd for 1.23](https://source-hub.etos-pro.ru/go/website/commit/31640b1e1a07f4147fadb742696538171912244a); [os/pidfd_linux.go](https://go.googlesource.com/go.git/+/refs/heads/release-branch.go1.23/src/os/pidfd_linux.go)

### Inferences
- todd's heap is small, so even the old fork path would cost little. On Go ≥ 1.9 the heap-size problem does not apply at all.
- todd starts tens to hundreds of children per check, not tens of thousands. At about 100 µs per spawn on the host, spawning costs milliseconds per check. Docker's own work for each `docker exec` (talking to the daemon, setting up the container process) is far larger and does not depend on the language, though I found no source to quantify it.
- Pipe I/O for `go test -json` output is bounded by how fast the child writes, not by how fast the reader reads. Both languages read pipes through the same `read(2)` syscalls.

### Gaps
- I found no published benchmark of Rust `std::process::Command` against Go `os/exec` on the same machine.
- I found no measurement of `docker exec` overhead per call.

## 3. Does garbage collection matter for a seconds-to-minutes, low-memory, mostly-waiting process?

### Takeaway
No. Go's GC cost scales with the live heap and runs mostly concurrently, with brief pauses. A process holding a few MiB while it blocks on child pipes does almost no GC work. The famous GC complaints, Discord being the main one, concern long-running services with huge live heaps and a tail-latency target, which is a different regime from todd's.

### Cited Findings
- Go GC cost model: "a fixed cost per cycle, and a marginal cost that scales proportionally with the size of the live heap." The Go GC "is not fully stop-the-world and does most of its work concurrently". Pause length is not proportional to heap size and is "more strongly proportional to GOMAXPROCS". The minimum heap target is 4 MiB. — [Go GC guide](https://go.dev/doc/gc-guide)
- Discord Read States (**Feb 2020, older source**; Go 1.9.2): latency spikes roughly every 2 minutes, because Go forced a GC at least every 2 minutes and each cycle had to scan an LRU cache holding tens of millions of entries. Tuning GC percent did not help. The Rust rewrite had "no latency spikes" and beat Go "on every single performance metric". The service handled hundreds of thousands of cache updates per second. — [Discord blog](https://discord.com/blog/why-discord-is-switching-from-go-to-rust)
- Buck2 (Meta) lists the lack of GC pauses as a Rust benefit when compared with Java-based Buck1, and better Java profiling tools as a tradeoff. — [InfoWorld](https://infoworld.com/article/2338301/meta-open-sources-significantly-faster-build-system.html); [Buck2 docs, "Why Buck2"](https://buck2.build/docs/about/why/)

### Inferences
- Discord's problem had three parts: a large, pointer-heavy live heap, the forced 2-minute GC cycle, and a microsecond-level latency target. todd has none of the three. Its 74-minute run is mostly time blocked in `wait`/`read`, and any GC cycle in it would cost microseconds to milliseconds, or about 10⁻⁹ of the wall time.
- If GC ever showed up in a profile, `GOGC`/`GOMEMLIMIT` tuning, or simply allocating less, would be the cheaper fix than switching language.

### Gaps
- I have not profiled todd. A `GODEBUG=gctrace=1` run of one real check would give the actual number of GC cycles and their pause times.

## 4. JSON parsing (go test -json events) and file hashing: Go vs Rust at todd's sizes

### Takeaway
serde_json parses into structs at about 550–710 MB/s on a 2015 laptop CPU. Go's stdlib `encoding/json` v1 decoded at about 105–117 MB/s in a 2021 benchmark, and v2 (experimental in Go 1.25) unmarshals 2.7–10× faster than v1. At todd's sizes (thousands of events, a few MB), the whole parse takes tens of milliseconds in either language. Hashing throughput comes from CPU SHA instructions, which Go's stdlib and Rust crates both use.

### Cited Findings
- serde_json 1.0.72 on an Intel i7-6600U (2015 laptop CPU), measured around Dec 2021 (older source). DOM parse 300–420 MB/s; struct parse **580 (canada), 710 (citm_catalog), 550 (twitter) MB/s**; struct stringify 310–1060 MB/s. — [serde-rs/json-benchmark](https://github.com/serde-rs/json-benchmark)
- Go `encoding/json` stdlib (Go 1.17.1, Intel i9-9880H, about 2021; older source), 13 KB "medium" document: decode generic **104.90 MB/s**, decode into struct **116.97 MB/s**, encode generic 122.60 MB/s. The faster third-party Go library Sonic measured 195–400 MB/s on the same document. — [bytedance/sonic README](https://github.com/bytedance/sonic)
- Go team blog (2025-09-09) on `encoding/json/v2` (experimental in Go 1.25, enabled with `GOEXPERIMENT=jsonv2`): "The `Unmarshal` performance of `v2` is significantly faster than `v1`, with benchmarks demonstrating improvements of up to 10x". Marshal is "roughly at parity". — [Go blog: jsonv2-exp](https://go.googlesource.com/website/+show/master/_content/blog/jsonv2-exp.md)
- jsonbench (AMD Ryzen 9 9950X, Go 1.23.5): v2 unmarshal of concrete types is **2.7× to 10.2× faster** than v1, and still up to 2.8× slower than Sonic. Results are normalised; there are no absolute MB/s. — [go-json-experiment/jsonbench](https://github.com/go-json-experiment/jsonbench)
- SHA-256: a 2022 Go code review added a SHA-NI path to `crypto/sha256` on amd64, about 3.5× faster (2765 → 786 ns/op; input size not given). The third-party Go library minio/sha256-simd reports about 1,975 MB/s with SHA extensions on a Ryzen 7 2700X, against 514 MB/s with AVX2. — [golang-codereviews: crypto/sha256 add sha-ni](https://groups.google.com/g/golang-codereviews/c/IxOPJk6HkQw); [minio/sha256-simd](https://www.Github.com/minio/sha256-simd)

### Inferences
- Rough sums, not measured on todd. Assume 10 MB of `go test -json` output per check. Go v1 at about 110 MB/s takes about 90 ms, serde_json at about 600 MB/s about 17 ms, and Go v2 roughly in between or close to serde. The best case for Rust saves well under 0.1 s against a 74-minute run, about 0.002%.
- Hashing a few thousand source files (tens of MB) at about 2 GB/s with SHA-NI takes tens of milliseconds in either language. The file reads (page cache or disk) cost about the same in both.
- `go test -json` events reach todd at the speed the child produces them, so parse speed only matters if it is slower than that, which at about 100 MB/s or more it is not.
- todd's hashing lives in `internal/covcache`, `internal/parsing`, `internal/outcomes`, `internal/lang/golang/shape.go` and `internal/lang/php/mutation.go` (these files import hash packages). I did not check which algorithm each one uses.

### Gaps
- None of the Go and Rust JSON numbers come from the same machine and corpus, so the about 5× gap is indicative only.
- I found no absolute MB/s figure for Go v2. The jsonbench charts are unit-less.

## 5. Amdahl's law and real orchestrator migrations (Turborepo, Buck2, Discord)

### Takeaway
Amdahl's law sets the ceiling. If a fraction *p* of wall time is todd's own computation, an infinitely fast rewrite gives at most 1/(1−p) overall speedup. For todd, *p* is well below 1%. The real migrations that reported numbers either gained little (Turborepo: "slight") or got their gains from redesign (Buck2: a single incremental graph, more parallelism, remote execution), not from the language.

### Cited Findings
- Turborepo's Go→Rust port: about 70k lines of Go in 15 months, finished with Turborepo 1.11 (Feb 2024). The Vercel post presents it as "groundwork for better performance, improved stability, and powerful new features" and gives **no before/after benchmarks**. The motives it gives include stability and type-system correctness, and that "mixing asynchronous, multi-threaded code across languages wasn't going to be viable". — [Vercel, "Finishing Turborepo's migration from Go to Rust"](https://vercel.com/blog/finishing-turborepos-migration-from-go-to-rust)
- The Turborepo 1.11 release post (per search snippet, not fetched in full) reports only "a slight performance improvement" for some use cases, "even without doing much performance tuning in our code yet". — [Turborepo 1.11](https://turborepo.dev/blog/turbo-1-11-0)
- A GitNation talk on the port (per search summary, not verified in full) says the interim Rust shim and the Rust-Go-Rust "sandwich" cost some performance, and the full Rust version gave only a slight gain. — [GitNation, "Porting Turborepo to Rust"](https://gitnation.com/contents/porting-turborepo-to-rust)
- Buck2 (Apr 2023): Meta says builds run about 2× faster than with Buck1 in its internal measurements. It credits the speedup to architecture: a single incremental dependency graph that invalidates only the affected pieces where Buck1 threw graphs away, no separate build phases, rules in Starlark kept out of the core, more parallelism, remote execution and virtual file systems. — [Meta Engineering, Buck2](https://engineering.fb.com/2023/04/06/open-source/buck2-open-source-large-scale-build-system/); [InfoWorld](https://infoworld.com/article/2338301/meta-open-sources-significantly-faster-build-system.html); [Buck2 docs](https://buck2.build/docs/about/why/)
- An essay on slow software applies Amdahl's law to I/O waits: if waits are half of a request, a rewrite caps out at about 2×. Its tiktoken counterexample credits the speedup mainly to removing a regex dependency, not to Rust. This is a secondary blog of modest authority. — [braindetox.kr, "Slow Software and Language Choice: Design Comes First"](https://braindetox.kr/en/posts/software_slow_bad_design_not_language.html)
- Discord's Read States gain (section 3) came from removing GC scans of a huge live heap in a long-running service. That is CPU and memory work inside the process itself, not waiting on children. — [Discord blog (2020)](https://discord.com/blog/why-discord-is-switching-from-go-to-rust)

### Inferences
- Worked example for todd, assuming a generous **10 s** of in-process work (JSON, AST walks, hashing, spawning) in the 74-minute (4,440 s) check: p ≈ 0.23%. An infinitely fast rewrite would bring the check to about 4,430 s. A realistic 2–5× speedup of that part saves 5–8 s, about 0.1–0.2%. A more realistic estimate of 1 s of in-process work makes the saving well under a second.
- Turborepo is the closest real case: a Go orchestrator ported to Rust whose expensive work (running tasks) happens in children. Its maintainers did not claim a meaningful speedup from the language. Buck2's 2× came with a redesign.

### Gaps
- I found no published before/after wall-time numbers for Turborepo's port.
- I found no case study of a test runner or mutation-testing orchestrator that changed language and published timings.

## 6. Where a faster todd would come from instead (brief contrast)

### Takeaway
The 74 minutes sit in child test and mutant runs, timing runs and timeouts. The levers that matter cut those runs or make them cheaper, in any language.

### Cited Findings
- Buck2's speedup came mainly from incremental invalidation (rebuilding only the affected parts of the graph) and parallelism, both features of the design. — [Meta Engineering, Buck2](https://engineering.fb.com/2023/04/06/open-source/buck2-open-source-large-scale-build-system/)
- Turborepo restores cached task outputs "in milliseconds" by content-hashing inputs, avoiding the child run entirely. — [Vercel blog](https://vercel.com/blog/finishing-turborepos-migration-from-go-to-rust)

### Inferences
- Levers for todd, all independent of language:
  - Run fewer children: run only the tests that cover changed functions (already partly done through the coverage map); run mutants only on changed code; stop at the first surviving mutant when the verdict is already decided.
  - Cache more: key the results of tests and mutants by content hash, so unchanged inputs skip the run entirely.
  - Cut timeout waste: use tighter, measured per-test timeouts for mutants instead of fixed ones.
  - Cut container overhead: reuse a running container with `docker exec` rather than starting one per run with `docker compose run`.
  - Run in parallel: run mutants and test sets concurrently where the project allows it.
- Any one of these can cut minutes from a 74-minute check, against the sub-second gains a language change could bring.

### Gaps
- I did not measure todd's own split between in-process time and time spent waiting on children. The 74-minute breakdown comes from the maintainer's description. A single check with timestamps around each child run would turn the Amdahl estimate into a measured number.
