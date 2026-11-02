# Which key lets a cached mutant outcome survive a commit without going stale? (#329 Q2)

#329 caches each mutant's outcome (mutant M run against units U: caught / not caught) so a killed check can resume. Q2 asks which key to use: one that is never stale, while as many outcomes as possible survive a new commit. The Go case: tests run as compiled test binaries, some start children (`go run ./cmd/x`, a `TestMain` that builds `./cmd/todd`), some read another package's testdata.

This note adds what [test-result-cache.md](test-result-cache.md) and [mutation-result-cache.md](mutation-result-cache.md) did not cover. Those notes already cover PIT, StrykerJS, Stryker.NET, mutmut, cargo-mutants, ReMT, Ekstazi, testmon, TIA, Bazel/Gradle/Nx and BuildXL. Method: a deep-research run on 2026-11-02 with fan-out searches, fetched sources, and three adversarial votes per claim (a claim is dropped if 2 of 3 refute it). Confidence and votes are given per finding.

**Short answer:**

- **No published key meets both goals for Go tests that start children.** Only one recipe is never stale, from regression test selection (RTS) research: key each result on the content of every input the run touched, across its whole process tree. RTSLinux shows such a key still skips about 74% of tests per commit.
- **Every cheaper key is unsafe by its own documentation:**
  - Go's test cache sees only files the test process itself opens, inside the module root. Upstream won't fix this.
  - A package closure misses binaries the test builds and runs, and inputs that aren't code.
  - PIT history and Cachia/Bajada incremental mutation testing are explicit approximations.
- **ReMT (ISSTA 2012) is the only mutation-specific scheme with a correctness argument.** It keys each mutant×test pair on the run's coverage plus static reachability of the change. It models code changes only.
- **No verified way exists to trace a static Go binary's process tree unprivileged in Docker** (2025–2026).

**Decision taken from this (2026-11-02):** tracing across processes and services is descoped to #341. For now a run that reaches code outside its test binary falls back to a full run, with no reuse. The key itself stays open in the #329 grill until the [key-replay PoC](../poc/329-q71-cache/) reports.

## Candidate keys

### (1) Whole tree: every file, plus toolchain and command

Exact: any change anywhere misses. In PoC #329 it kept no outcome across a commit (0 of 30). It survives a kill and a retry, and A → B → A. This is the fallback the synthesis recommends wherever a key can't be shown to be complete.

### (2) Package closure: `go list -deps -test`, own testdata, go.mod/go.sum

PoC #329: 71% of package×commit pairs kept their key. It is unsafe beyond the child-binary gap (medium confidence, votes 3-0 and 2-1):

- RTS keyed only on code ignores inputs that aren't code, such as configuration files and databases, and those can change behaviour ([Nanda, Orso, Harrold et al., ICST 2011](https://research.ibm.com/publications/regression-testing-in-the-presence-of-non-code-changes)).
- ProST (AST 2022) traces syscalls with kernel probes and collects on average 89% more files per test than language-level techniques ([mediatum](https://mediatum.ub.tum.de/doc/1657217/document.pdf)). That counts files, not stale outcomes, and was checked only against the abstract.
- For Go this means: testdata of other packages, files outside testdata, and the package graph of anything `go run` or `TestMain` builds.

### (3) Go's test cache model: testID → `-test.testlogfile` → hashes of opened files and env

Unsafe for todd's setup by design, and the gap is accepted upstream (high confidence, six claims merged, all 3-0):

- **Only the test process itself counts.** Only files that process opens or stats reach the key, and only inside the module root (commit 4a2d3d0, Go 1.14; `errFileNotInRoot` on current master).
- **Children's inputs never reach the key.** Two documented stale results:
  - [golang/go#53053](https://golang.org/issue/53053): testdata read through `exec.Command("bash", "-c", "cat file")`. Closed as not planned in March 2025.
  - [#32285](https://golang.org/issue/32285): a cached pass of `cmd/vet` under `GO111MODULE=off`, where `-count=1` fails. The env dependency came only through a spawned `go`.
- **Maintainers' statements.** On [#29111](https://golang.org/issue/29111) and the others: "we can't tell exactly what environment variables a test accesses through subprocesses". bcmills: "the Go test process must touch all of the data that should be used as a cache input". They rejected turning the cache off for tests that start children, as too costly. [#60057](https://github.com/golang/go/issues/60057) is still open (Backlog, NeedsDecision).
- **The only fix is manual.** `testenv.GoToolPath` reads every variable in cmd/go's `knownEnv`, which helps only standard-library tests.

### (4) Reuse across changed trees, per mutant × test (ReMT style)

[ReMT](https://userweb.cs.txstate.edu/~rp31/papersSSE/regrMuteTest.pdf) reuses a pair's killed / not-killed result only under two conditions (medium confidence, 3-0):

1. The test's dynamic coverage shows no changed CFG edge before the test first reaches the mutated statement.
2. A static CFL-reachability analysis shows no changed edge can be reached after it.

It is the closest published model of the Q68 PoC's rules (coverage of the mutated run, linked packages, per-test staleness): those saved 14–28% with 0 wrong ([mutation-cache-poc.md](mutation-cache-poc.md)). Limits: it is Java- and CFG-based and models code changes only, with nothing on testdata, env or children, and its safety rests on the static analysis being sound.

Approximations that are not safe:
- **Cachia et al. 2013 and Bajada et al. 2015 incremental mutation testing** (medium, 3-0, [IWPSE 2015](https://cs.unibg.it/esecfse_proceedings/fsews15iwpse/p73-bajada.pdf)). Soundness rests on "independent testability". A method-level diff breaks it, since unchanged methods call changed ones or share globals. The 2015 fix adds callers up to depth d from a static call graph, and still misses dispatch resolved at runtime and data-flow coupling. The authors call it a better approximation, never a safe one.
- **PIT history** (medium, 3-0, [docs](https://pitest.org/quickstart/incremental_analysis/)). Its own documentation says the assumption is "currently unproven" and that every reuse optimisation except killer-first ordering "introduce[s] a degree of potential error".

### (5) Tracing the process tree (BuildXL, tup, Rattle, RTSLinux)

This is what makes (4)'s dependency set complete (high confidence, 3-0):

- **Ekstazi's thesis:** "unsafe if tests execute unmanaged code or access network … does not collect dependencies outside of a JVM process" ([Gligoric PhD, §3.2.4](https://users.ece.utexas.edu/~gligoric/papers/Gligoric15PhD.pdf)).
- **RTSLinux** (ESEC/FSE 2017, [abstract](https://users.ece.utexas.edu/~gligoric/papers/abstracts/CelikETAL17RTSLinux.txt)) wraps fork/open-style syscalls, rebuilds the process tree and checksums every file any descendant touches.
  - **Hit rate** (medium, 3-0): over 420 revisions of 21 Java projects, it skipped 74.17% of tests and saved 52.83% of end-to-end time.
  - **Limits:** a kernel module and kernel changes (kernels 3.13–4.4), so it needs privileges. No network or distributed tests. Daemons outside the tree are missed. Java/Maven only.

## How often fine-grained keys hit in practice

A replay of Bazel builds over the last 100 commits of 70 projects gave median action-cache hit rates of 8.42% for short builds, 66.96% for medium and 77.15% for long ones ([arXiv 2405.00796](https://arxiv.org/abs/2405.00796); medium, 3-0). Small codebases reuse little, because a change of the same size touches a larger share of them. These keys are per compile action, finer than a package closure, and say nothing about tests. They are consistent with PoC #329's 71%.

## What this means for todd

- Don't use (3), and don't use plain (2) as a key that must never be stale.
- A complete dependency set for the mutated run would be the test binary's closure, plus the closures of binaries the test builds or runs, plus files opened anywhere in the process tree, plus env, toolchain and command. Where that can't be shown complete, run again or use (1). This is the synthesis's inference; no source recommends this combination for Go.
- In todd the coverage map already sees Go children built with `-cover` that inherit `GOCOVERDIR` (#118). Non-Go children and services leave no trace there, and Go's test log records a child only as an `open` of its executable. Those are the cases #341 covers.

## Gaps

- **No verified evidence for two sub-questions:**
  - a tool that keys mutation outcomes on the mutated run's own coverage or dependency closure (beyond ReMT and PIT);
  - unprivileged eBPF or ptrace tracing for Go tests in Docker. The ProST claim about static binaries and children was refuted 1-2.
- **Nothing survived on** Lingming Zhang's later work, HyRTS, Go-specific RTS or predictive reuse. The predictive kill-matrix F1 claim was refuted.
- **Refuted and not used:** the Ekstazi 16.99% figure as a standalone claim, and PIT's "survived" rule as comparable to (4).
- **Thin sourcing.** Most mutation-specific findings rest on one primary source each. RTSLinux and Ekstazi are Java and 2015–2017. The Bazel numbers cover compiling only.
- **Open questions:**
  - Can Go binary coverage give ReMT-style coverage per pair for child processes?
  - How many of todd's outcomes would a ReMT key with process-tree dependencies keep?
