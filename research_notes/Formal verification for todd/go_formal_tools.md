# Formal verification, symbolic execution and SMT-based analysis tools for Go (as of December 2026)

Scope: tools that could verify todd's own Go code, or check Go code an agent writes (prove a surviving mutant equivalent, prove a contract). Repo metadata (last push, licence, stars, archived flag) was read on 2026-12-16 from the GitHub REST API (`gh api repos/<owner>/<repo>`). For those facts the citation is the repo URL.

## Q1. Deductive verifiers for Go: Gobra, Goose/Perennial, others (subset, Go versions, case studies, effort per line)

### Takeaway
Gobra (ETH Zurich, Viper/Z3, MPL-2.0) is the only maintained, automated (SMT-backed) deductive verifier for real Go. It is active, with release v26.09 in October 2026. Its flagship case study is VerifiedSCION: 4.7k lines of Go, 13.4k lines of annotations (2.8 per line of code), about 2.5 person-years and about 3 hours of verification. In 2026 the same code base needed about 16.7k annotation lines (3.6 per line of code), and verification took about 45 minutes total, with 95% of functions verifying in under 2–9 s. Goose/Perennial (MIT) is an interactive-proof framework. **Contrary to the brief, Perennial's primary branch is now Lean 4 (on iris-lean), not Coq/Rocq.** Both tools are research-grade and costly per line, and neither fits a per-edit hook for arbitrary agent code.

### Cited Findings
**Gobra**
- Repo viperproject/gobra: "an automated, modular verifier for Go programs, based on the Viper verification infrastructure". 268 stars, last push 2026-12-15, not archived. — [viperproject/gobra](https://github.com/viperproject/gobra)
- Recent releases: v26.09 (2026-10-13), v26.02 (2026-03-01), v25.09 (2025-09-25), plus v25.09-overflow-alpha (2025-09-28). Gobra uses a calendar-versioned release twice a year. — [Gobra releases](https://github.com/viperproject/gobra/releases)
- The v26.09 release notes list, among others: an unbounded integer type, `atomic` methods and invariants, configuration via JSON, an API to cancel a running verification, an assert-timeout option for the Silicon backend, slice-to-sequence conversion, fixes to append/copy incompleteness, an upgrade to Z3 4.16.0, Viper's August 2026 release, and "add initial AGENTS.md". — [Gobra v26.09 release](https://github.com/viperproject/gobra/releases)
- Licence: README badge "MPL 2.0". "Most Gobra sources are licensed under the Mozilla Public License Version 2.0. The LICENSE lists the exceptions." It runs on the JVM (Java 64-bit, "tested with version 11 and 15") and needs a Z3 executable (`Z3_EXE`) and Boogie. It is invoked as `java -jar -Xss128m gobra.jar -i file`. — [Gobra README](https://github.com/viperproject/gobra)
- What it proves: memory safety, crash safety, data-race freedom and user-provided specifications, based on separation logic, over a large subset of Go. — [Gobra CAV 2021 paper (Springer)](https://link.springer.com/chapter/10.1007/978-3-030-81685-8_17); [SLEBoK proverb entry](https://slebok.github.io/proverb/gobra.html)

**VerifiedSCION (Gobra's main real-world case study)**
- Paper: "Protocols to Code: Formal Verification of a Next-Generation Internet Router", by Pereira, Klenze, Giampietro, Limbeck, Spiliopoulos, Wolf, Eilers, Sprenger, Basin, Müller and Perrig. arXiv 2405.06074, v1 dated 9 May 2024. — [arXiv 2405.06074](https://arxiv.org/abs/2405.06074)
- The paper's own figures, read directly from the v1 HTML:
  - Size: 4,700 lines of Go (excluding comments, blank lines and third-party libraries); 13,400 lines of annotations and specifications (900 of them the I/O spec); 2,400 lines of trusted library specs. That is 2.8 annotation lines per line of code.
  - Coverage: 332 functions fully verified across 12 packages. Another 12 rely on unproved lemmas, 12 are verified except some error paths, and 3 are only partially verified "due to Gobra performance".
  - Time and effort: Gobra takes about 3 hours on a commodity laptop. Annotation and verification took about 2.5 person-years, plus about 2–3 person-years for the Isabelle/HOL protocol work.
  - Bugs: 13 previously unknown implementation issues (missing bounds checks, a nil dereference, data races, functional and I/O bugs), and 5 protocol attacks.
  - Go-subset friction: one interface/delegation type declaration was unsupported and had to be rewritten, some range loops were rewritten as for loops, and compound expressions were split. "Outline statements" were introduced to verify large functions in parts.
  - [arXiv 2405.06074v1 HTML](https://arxiv.org/html/2405.06074v1)
- Venue: a search summary says an ETH research-collection record lists it as a 2025 ACM conference paper. Not confirmed (see Gaps). — [ETH research collection](https://www.research-collection.ethz.ch/server/api/core/bitstreams/2d3ebaf9-b7e1-416c-bb8b-308c90fb8803/content)
- Follow-up preprint: "Making Separation Logic Verification Scale: Strategies and Lessons from a Large-Scale Case Study" by Pereira, Eilers, Wolf and Müller, arXiv 2612.07538 (4 Dec 2026). Lessons: shrink the SMT context (slicing, outline statements, opaque functions, isorecursive predicates). The symbolic-execution engine's configuration (path joining, heap algorithm) "often determine[s] whether a function verifies in reasonable time". — [arXiv 2612.07538](https://arxiv.org/abs/2612.07538)
- 2026 figures from the arXiv 2612.07538v1 HTML full text. The spec ratio grew from 2.8 to 3.6, while total time fell from about 3 h to about 45 min, through the performance work the paper describes.
  - Size: about 4,700 lines of Go, about 16,700 lines of specs and annotations (about 3.6 per line of code), plus about 2,600 lines of trusted library specs. 345 functions across 12 packages.
  - Total time: about **45 minutes sequential** on a 2022 MacBook Pro (M2 Max, 64 GB).
  - Per function: **95% of pure functions verify in under 2 s and 95% of impure functions in under 9 s**. The slowest are `closureCall_Run` at 849 s and `process` at 770 s.
  - Versions: Gobra 26.02, Viper 26.02, Z3 4.8.7. Only "three small local code changes" were needed to work around tool limitations.
  - [arXiv 2612.07538v1 HTML](https://arxiv.org/html/2612.07538v1)
- An older talk gives 13,400 annotation lines, a ratio of about 2.8, for 4,700 LOC. — [Müller, IFIP WG 2.3 slides](https://ifipwg23.github.io/assets/meetings/meeting-068/Mueller_SecureRouting.pdf)

**Goose / Perennial (MIT PDOS)**
- goose-lang/goose is archived (last push 2026-04-07, MIT licence). Its README says: "Development for this repository has moved to https://github.com/mit-pdos/perennial." Its legacy description reads "Goose is a subset of Go equipped with a semantics in Coq… The translator and semantics are trusted." — [goose-lang/goose](https://github.com/goose-lang/goose)
- mit-pdos/perennial: default branch `lean`, last push 2026-12-16, 282 stars. Its README reads: "Perennial's goose framework and program proofs, in Lean 4 on top of iris-lean. This branch (`lean`) is the primary branch. It covers Go programs translated by goose, with a crash semantics and crash adequacy theorem but no crash program logic." The layout is one Hoare-triple spec file and one proof file per Go function. — [mit-pdos/perennial README](https://github.com/mit-pdos/perennial)
- The `lean` branch pins `lean-toolchain` to `leanprover/lean4:v4.37.0`, and its root `go.mod` declares `go 1.26.0`. The translator lives in `goose/`. Its README says Goose "translates a subset of Go into GooseLang… emitting Lean 4 modules", with "special support for Go's types, slices, maps, channels", and type parameters of generic declarations become Lean binders (so generics are supported to some degree). — [perennial lean tree](https://github.com/mit-pdos/perennial/tree/lean); [goose/README.md](https://github.com/mit-pdos/perennial/blob/lean/goose/README.md)
- Other branches remain: `master` (last commit 2026-10-25, a merge from uoft-systems-verification) and `coq/tested` (last commit 2025-12-03). The Rocq version is therefore still around but no longer primary. — [perennial branches](https://github.com/mit-pdos/perennial/branches)
- Active proof work is still landing, for example a commit on 2026-12-16: "strings.Fields proved: the false axiom retired". — [perennial commits](https://github.com/mit-pdos/perennial/commits/lean)
- Licence: GitHub reports "NOASSERTION". The licence text was not read. The tree has `LICENSE` and `LICENSE-go`. — [mit-pdos/perennial](https://github.com/mit-pdos/perennial)

### Inferences
- Gobra's cost is about 2.8–3.6 annotation lines per line of code, with 45 minutes to 3 hours of verification for about 5k LOC. Per function, though, 95% verify in under 2–9 s, so modular per-function re-verification of an *already specified* function would fit a hook budget. Writing the spec is the cost. That suits verifying small, stable cores of todd, for example a pure decision function in the guard. It does not suit agent-written code edited every few minutes. Per-function modular verification is the only plausible hook granularity, and only if specs already exist.
- Perennial is interactive theorem proving: each function needs a hand-written Lean proof. It is not an automated check. For todd it is a research curiosity unless someone wants machine-checked proofs of a tiny kernel.
- Both tools need Java/Z3 or Lean toolchains. Under todd's Docker-first rule they would run as containers. Gobra's JVM start-up alone adds seconds per call.

### Gaps
- Which Go language version and features Gobra's front end accepts: generics, range-over-func (Go 1.23) and so on. The README does not state it, and a GitHub search of the repo's issues and PRs for "generics" returned nothing. That is not evidence of absence.
- The venue of "Protocols to Code" (possibly ACM CCS 2025, unconfirmed).
- Neither VerifiedSCION paper states a Go language version.
- No other maintained deductive Go verifier was found. A dedicated search for others (e.g. Dafny-to-Go is the reverse direction, Viper-only front ends) was not done.

## Q2. Symbolic execution / bounded model checking for Go; SSA + SMT

### Takeaway
No production-grade source-level symbolic executor or bounded model checker for Go exists. The working tools are binary-level research tools. The most relevant is Zorya (Ledger Donjon, Apache-2.0, SAC '26), a concolic engine over Ghidra P-Code with Z3 that targets panics. The source-level option is a hand-built pipeline from `golang.org/x/tools/go/ssa` to an SMT solver. One tiny experimental repo does this, and the Go Z3 bindings are stale.

### Cited Findings
- Zorya: concolic execution of Go binaries, lifted to Ghidra P-Code. A Rust engine uses Z3's Optimize solver, with "panic-gated exploration" (symbolic reasoning only on branches that can reach panic functions). — [arXiv 2512.10799 (Zorya)](https://arxiv.org/html/2512.10799)
- Zorya's limits:
  - Inputs: single-threaded, non-interactive binaries with DWARF info. Slices are bounded to length and capacity 0–64 and strings to 256 bytes.
  - Soundness: the authors call it "boundedly complete", not sound.
  - Toolchain: evaluated on TinyGo v0.33.0 and Ghidra 11.1.4.
  - Results: found all 5 vulnerabilities in its benchmark, where other tools found at most 2. Panic gating gave 1.8–3.9x speedups. On one program, main-mode analysis took more than 7200 s and function mode 83.1 s.
  - Venue and date: authors from Telecom Paris and Ledger Donjon; arXiv December 2025, accepted at SAC '26.
  - [arXiv 2512.10799](https://arxiv.org/html/2512.10799)
- Follow-up: "From TinyGo to gc Compiler: Extending Zorya's Concolic Framework to Real-World Go Binaries" (arXiv 2605.03492). A search summary says it reports that KLEE, angr and Radius2 often fail on gc-compiled binaries, BINSEC and SymQEMU offer partial support, and the Go runtime causes path explosion before user code is reached. — [arXiv 2605.03492](https://arxiv.org/pdf/2605.03492) (search summary; not fetched)
- Ledger-Donjon/zorya: Apache-2.0, 57 stars, last push 2026-12-10. — [Ledger-Donjon/zorya](https://github.com/Ledger-Donjon/zorya)
- BreakOnCrash/go-symbolic-execution: "Go white-box symbolic execution: Convert IR (SSA) to SMT constraints, and then use z3 to reason". It says it was built with Claude Sonnet 4. It has 1 star, no licence, and its last push was 2025-07-29. — [BreakOnCrash/go-symbolic-execution](https://github.com/BreakOnCrash/go-symbolic-execution)
- Z3 bindings for Go are stale: aclements/go-z3 (BSD-3) last pushed 2022-08-09; mitchellh/go-z3 (MIT) is archived, last pushed 2022-07-16. — [aclements/go-z3](https://github.com/aclements/go-z3); [mitchellh/go-z3](https://github.com/mitchellh/go-z3)
- ESBMC (SMT-based bounded model checker, active, last push 2026-12-16): its README lists front ends for C/C++/CUDA (Clang), Java/Kotlin (Jimple), Python, Solidity and PLC ladder logic. No Go front end is listed. — [esbmc/esbmc](https://github.com/esbmc/esbmc); [ESBMC survey, arXiv 2605.26169](https://arxiv.org/html/2605.26169v2)
- CBMC (diffblue/cbmc) is active (last push 2026-12-15). No Go front end was found in this research. — [diffblue/cbmc](https://github.com/diffblue/cbmc)

### Inferences
- For todd's equivalent-mutant use case, the realistic path is the one todd's PoC already took. Translate the small changed expression or function (via go/ast or go/types, or go/ssa) into SMT bit-vector terms with Go's fixed-width semantics, and call z3 or cvc5 as a subprocess (SMT-LIB2 over stdin) rather than through cgo bindings. That avoids the stale bindings and fits the Docker-exec model.
- Binary-level tools (Zorya) hunt panics. They are not equivalence checkers, and their minute-scale runtimes on whole programs exceed a per-edit budget.

### Gaps
- Whether any Go front end for CBMC or ESBMC exists in forks or papers: no evidence found, and not searched in depth.
- `pmorjan/gosym` returned 404. Repos for other named candidates ("gosym", "go-symbolic") were not located. KLEE-on-gollvm or TinyGo-to-LLVM attempts were not verified beyond the Zorya follow-up's summary.
- Maintained Go SMT bindings other than the two above: a GitHub repo search returned nothing, which is not proof none exist. Bitwuzla and cvc5 Go bindings were not checked.

## Q3. Equivalent-mutant detection (SMT/TCE) for Go; how other tools do it

### Takeaway
One Go mutation tool implements TCE: gomutants, whose `--detect-equivalent` flag compares the gc assembly (`-gcflags=-S`) of a surviving mutant with the original's. It is new (created April 2026, 21 stars). No published SMT-based equivalent-mutant detection for Go was found. In C and Java, TCE (Papadakis et al.) compares compiled binaries and catches only a fraction of equivalent mutants (a search snippet says "as many as 30%"). Mull mutates at LLVM IR level and filters "junk" mutants via the Clang AST.

### Cited Findings
- gomutants (MIT, created 2026-04-04, last push 2026-12-16, 21 stars):
  - Its README describes opt-in compiler-proven equivalent mutants (`--detect-equivalent`) that "never inflate efficacy or poison the cache". Mutations are applied via `go test -overlay`.
  - It has per-test coverage routing and `--changed-since <ref>`.
  - The README describes it as "fast enough to run on every edit". It ships a Claude Code plugin.
  - [gomutants/gomutants](https://github.com/gomutants/gomutants)
- A search summary describes `--detect-equivalent` as recompiling each survivor with `-gcflags=-S` and marking it equivalent when the assembly matches. It calls the check one-sided and sound: any real code difference changes the hash, so a killable mutant is never marked equivalent. This is the tool's own claim. — [gomutants](https://github.com/gomutants/gomutants); [vbp1/gomutants fork](https://github.com/vbp1/gomutants)
- TCE origin: "Trivial Compiler Equivalence: A Large Scale Empirical Study of a Simple, Fast and Effective Equivalent Mutant Detection Technique" by Papadakis, Jia, Harman and Le Traon, ICSE 2015. It declares mutants equivalent or duplicate when their compiled machine code is identical. A search snippet credits TCE with detecting "as many as 30%" of equivalent mutants. — [ICSE 2015 PDF (UCL)](https://discovery.ucl.ac.uk/1499169/1/Jia_Trivial_Compiler_mutation-testing-papadakis-icse15.pdf) (snippet-level)
- Extended version: Kintis, Papadakis, Jia, Malevris, Le Traon and Harman, "Detecting Trivial Mutant Equivalences via Compiler Optimisations", IEEE TSE 44(4):308–333, 2018. — [TSE 2018 (UCL eprint)](https://discovery.ucl.ac.uk/id/eprint/1573723/7/Jia_07882714.pdf); [IEEE CSDL](https://www.computer.org/csdl/journal/ts/2018/04/07882714/13rRUxBa5ty)
- A 2026 paper (NSEV, neuro-symbolic equivalent-mutant detection) notes that TCE is incomplete for semantic equivalences not exposed by compiler optimisations. — [NSEV, ScienceDirect 2026](https://www.sciencedirect.com/science/article/pii/S2590005626002626)
- A 2025 review describes "Generate & Validate" approaches that use symbolic execution, SMT solvers and EvoSuite to identify equivalent mutants (Java). — [RCIS 2025 review](https://rodin.uca.es/bitstream/handle/10498/37666/_RCIS2025__AAV__Springer__A_comprehensive_review_on_Equivalent_Mutant_detection_using_Machine_Learning.pdf?sequence=1)
- Mull (C/C++, Apache-2.0, active, last push 2026-12-14) mutates at LLVM bitcode level. It uses Clang AST information to filter invalid ("junk") mutations that don't trace back to source. — [Mull docs: How Mull works](https://mull.readthedocs.io/en/0.19.0/HowMullWorks.html); [Mull it over, arXiv 1908.01540](https://arxiv.org/pdf/1908.01540); [mull-project/mull](https://github.com/mull-project/mull)
- PIT (hcoles/pitest, Apache-2.0, last push 2026-12-14) is active. Its approach to equivalent mutants was not researched here. — [hcoles/pitest](https://github.com/hcoles/pitest)
- Other Go mutation tools are active: go-gremlins/gremlins (Apache-2.0, last push 2026-12-16) and avito-tech/go-mutesting (MIT, last push 2026-10-02). The original zimmski/go-mutesting was last pushed 2024-07-04. — [gremlins](https://github.com/go-gremlins/gremlins); [avito-tech/go-mutesting](https://github.com/avito-tech/go-mutesting); [zimmski/go-mutesting](https://github.com/zimmski/go-mutesting)

### Inferences
- TCE via `go build -gcflags=-S` (or object-file hashing) is the cheapest equivalence check for Go: one extra compile per survivor, seconds. It is sound for "equivalent" verdicts, assuming the compiler is deterministic. It fits todd's "the owning tool answers" rule, because the compiler decides rather than a hand-written rule. It catches only what gc's optimiser canonicalises. Gc optimises less aggressively than gcc -O3 or LLVM, so the yield may be lower than in the C studies; this is unmeasured.
- SMT is the next tier for small pure expressions, such as `a >= b` versus `a > b` under a path condition, or arithmetic boundary mutants. The original and the mutant are encoded as fixed-width bit-vector terms and `orig != mutant` is checked for unsat. The hard parts are the hand-encoding of Go semantics (overflow wraparound, int size, division by zero panics, string and slice ops), which conflicts with todd's rule against hand-written copies of tool rules. Restricting it to integer and boolean expressions keeps that copy small.

### Gaps
- Exact TCE percentages from the ICSE 2015 and TSE 2018 papers (the PDFs could not be extracted). Only the snippet's "as many as 30%" is sourced.
- How PIT, Stryker or cargo-mutants handle equivalent mutants, and whether Mull's IR-level mutation silently skips equivalent IR (only a third-party registry claims so).
- Any measurement of TCE yield on Go (gc) code.

## Q4. Lightweight options: fuzzing, property-based testing, sound-ish static analysers

### Takeaway
The lightweight options are mature. Native Go fuzzing has been in the toolchain since Go 1.18. rapid (MPL-2.0) is the maintained property-based testing (PBT) library. gopter (MIT) is older and its last tagged release appears to date from 2020, though the repo was pushed in 2026. NilAway (Uber, Apache-2.0) is fast, but by its own README it reports false positives and is not sound. govulncheck (golang/vuln) is active. None of these gives proofs; they are cheap evidence.

### Cited Findings
- Go native fuzzing:
  - Introduced in Go 1.18. Fuzz arguments are limited to `string`, `[]byte`, the sized int and uint types, `float32`/`float64` and `bool`.
  - Runs are bounded with `-fuzztime` (default indefinite), and each target execution has a 1 s timeout.
  - `-fuzz` must match a single fuzz test, and other tests run first. Coverage guidance requires amd64 or arm64.
  - [go.dev: Go Fuzzing](https://go.dev/doc/security/fuzz/)
- flyingmutant/rapid: "a modern Go property-based testing library", MPL-2.0, 949 stars, last push 2026-09-04, latest release v1.3.0 (2026-04-30). — [flyingmutant/rapid](https://github.com/flyingmutant/rapid); [rapid releases](https://github.com/flyingmutant/rapid/releases)
- leanovate/gopter: "GOlang Property TestER", MIT, 640 stars, last push 2026-04-20. Its latest GitHub release is v0.2.8 (2020-06-15), and its latest tag is v0.2.11. — [leanovate/gopter](https://github.com/leanovate/gopter); [gopter tags](https://github.com/leanovate/gopter/tags)
- NilAway has no GitHub releases or tags (it is consumed at a pseudo-version). Zorya's latest tag is v0.0.5. — [uber-go/nilaway](https://github.com/uber-go/nilaway); [zorya tags](https://github.com/Ledger-Donjon/zorya/tags)
- dvyukov/go-fuzz (pre-native fuzzer) was last pushed 2024-09-24. google/gofuzz is archived (last push 2022-11-07). — [dvyukov/go-fuzz](https://github.com/dvyukov/go-fuzz); [google/gofuzz](https://github.com/google/gofuzz)
- NilAway README:
  - Status: "currently under active development: false positives and breaking changes can happen". "NilAway, in its current form, can report false positives."
  - Claims: "fully-automated" (no annotations, via an inference engine) and "less than 5% build-time overhead" in Uber's measurements. It tracks nil flows within and across packages.
  - Repo: Apache-2.0, 3,953 stars, last push 2026-12-13.
  - [uber-go/nilaway](https://github.com/uber-go/nilaway)
- golang/vuln (govulncheck): BSD-3-Clause, last push 2026-12-10. — [golang/vuln](https://github.com/golang/vuln)

### Inferences
- In todd's setting, PBT with rapid and short fuzz runs (`-fuzztime=10s`) can "kill" survivors that example tests miss. They are also a cheap pre-filter before calling something "equivalent": if a fuzzer distinguishes original from mutant, it is not equivalent. That is differential testing, which can disprove equivalence but never prove it.
- NilAway is unsound and incomplete by its own description. It is a linter, not a verifier.

### Gaps
- govulncheck's call-graph precision and soundness claims were not researched.

## Q5. What could run in a per-edit hook (seconds to a few minutes)?

### Takeaway
Within a per-edit budget, the plausible options are:
1. TCE (recompile the mutant and compare assembly): seconds, sound for "equivalent", and already implemented for Go in gomutants.
2. Small custom SMT queries over integer and boolean mutants, with Z3 or cvc5 as a subprocess: milliseconds to seconds per query.
3. Short fuzz or PBT runs: a budget you choose.
4. NilAway or vet-style analysers: seconds, but unsound.

Gobra fits only for pre-specified, small functions. Perennial and Zorya-style whole-binary symbolic execution do not fit.

### Cited Findings
- Gobra on the 4.7k-LOC VerifiedSCION router: about 3 hours total on a laptop in 2024, with 3 functions only partially verified due to performance. — [arXiv 2405.06074v1](https://arxiv.org/html/2405.06074v1)
- By 2026 (Gobra 26.02) this was about 45 minutes sequential. 95% of pure functions verify in under 2 s and 95% of impure functions in under 9 s, with outliers at 770–849 s. — [arXiv 2612.07538v1](https://arxiv.org/html/2612.07538v1)
- Gobra v26.09 added a Silicon assert-timeout option and an API to cancel a running verification, which helps budgeted use. — [Gobra releases](https://github.com/viperproject/gobra/releases)
- Zorya: about 1 s for simple cases in BINSEC comparisons, 83.1 s for one program in function mode, and over 7200 s in main mode. — [arXiv 2512.10799](https://arxiv.org/html/2512.10799)
- NilAway: under 5% build-time overhead (its own claim). — [uber-go/nilaway](https://github.com/uber-go/nilaway)
- gomutants positions itself as "fast enough to run on every edit", with `--detect-equivalent` as an opt-in. — [gomutants/gomutants](https://github.com/gomutants/gomutants)

### Inferences
- A tiered equivalent-mutant check for todd's hook:
  1. TCE via gc assembly comparison. This is the deterministic answer from the owning tool (the compiler).
  2. A bounded fuzz or differential run to quickly refute equivalence.
  3. A bit-vector SMT query for integer and boolean expression mutants only, with a hard timeout. A timeout returns "unknown", never "equivalent".
- Proving that agent code meets contracts per edit is not practical with today's Go tools. Gobra needs hand-written separation-logic specs at about 3 lines per line of code, plus JVM, Z3 and minute-scale verification per non-trivial function. It might work for a few hand-picked todd kernels verified in CI rather than in the hook.

### Gaps
- Gobra's per-function times (95% under 2–9 s) come from an expert-tuned code base. Times for freshly written agent specs are unmeasured, and JVM start-up per call is unmeasured.
- No measured timings for an SSA-to-SMT equivalence query on Go mutants were found in the literature.
