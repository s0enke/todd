# Which exact techniques cut the cost of running surviving mutants?

Deep-research run of 2026-11-07: 5 search angles, 19 sources, 25 claims checked by 3 adversarial votes each (24 confirmed, 1 refuted). Question: verdict-preserving ways to cut pass 2's cost, where each survivor reruns every test whose coverage reached its line (median 84, up to 285 tests, ~10 min per survivor). Pass-2 mutant runs took ~24 h of tool time on 2026-11-05..07 (`hook-metrics.jsonl`).

**Short answer:**

- **Test ordering cannot shorten a survivor's run.** A survivor must run every test that could still kill it. Only removing tests that provably *cannot* kill it helps.
- **State infection is the one exact filter that does this** (Just, Ernst, Fraser; Major; ISSTA 2014). One instrumented run of the *unmutated* program records, per test, whether the mutated expression would ever evaluate differently from the original. A test that never infects the state cannot kill the mutant, so skipping it leaves the verdict unchanged.
  - **Measured on Java**, over the same coverage-based baseline todd's pass 2 uses: infection alone −20 % to −26 % runtime; with propagation and partitioning −40 %; the pre-pass cost almost nothing.
  - **The saving lands on survivors:** 3–42 % of covered mutants were test-equivalent for *every* test, so they needed no run at all.
- **Fork-based execution is exact and faster, but not for Go.** Split-stream, AccMut (equivalence modulo states) and WinMut are lossless on C: AccMut 2.56x over split-stream and 8.95x over schemata, WinMut a further 5.57x. They need POSIX `fork` on single-threaded programs without external resources, and the Go runtime is multi-threaded.
- **Not covered by verified evidence:** compile-once schemata in Go tools, and whether any Go tool has any of this.

## Findings

- **Soundness.** "If test t does not infect the execution state of a mutated expression, the corresponding mutant is t-equivalent." Infection is necessary for a kill, and it is checked at every evaluation during the test, not only the first. ([ISSTA 2014](https://homes.cs.washington.edu/~mernst/pubs/state-infection-issta2014.pdf), [Dagstuhl 2013](https://arxiv.org/pdf/1303.2784), [slides](https://homes.cs.washington.edu/~mernst/pubs/state-infection-issta2014-slides.pdf); 3-0, 3-0, 2-1)
- **Three conditions for soundness:**
  1. The mutation provably does not change side effects ("We apply all the optimizations … only if it is statically provable that the mutation does not change side effects for any test"); otherwise every test counts as infecting.
  2. Purity is a heuristic in Major (`hashCode`, `toString`, known getters), not a real analysis.
  3. Tests are deterministic; the paper dropped flaky or time-dependent tests.
  Statement deletion and loop cases need their own conditions or run the test. (3-0; the claim that such mutants get *no* benefit was refuted 1-2, so coverage of non-expression operators is unsettled.)
- **Measured gains** (Java, Major, over coverage-only selection, which already included conditional mutation, prioritisation and stop-on-kill):
  - **Infection alone:** about −20 % (ISSTA 2014: 14 projects, ~540k mutants, 4 suites each); −26 % on average in Dagstuhl 2013 (9 projects, itext −11 % to jaxen −43 %).
  - **All three filters:** about −40 %, pre-pass included; the pre-pass was "several orders of magnitude smaller" than the analysis. (3-0)
- **Where it lands.** "Any unkilled mutant requires a disproportionate amount of time … since every test must be run on it." After all three filters only ~70 % of covered mutants still needed analysis. (3-0)
- **Propagation and partitioning.**
  - *Propagation* skips a test when the infected value does not change the enclosing top-level expression.
  - *Partitioning* groups mutants with identical infected values and runs one per group. It costs more, and pays off only after propagation. (3-0)
- **Not exact: infection plus subset selection.** Zhu, Panichella and Zaidman add Formal Concept Analysis selection: −83.93 % time at a 0.257 % precision loss. It fails todd's rule, so only the infection part is a candidate. ([PeerJ preprint](https://peerj.com/preprints/2632), 3-0, abstract only)
- **Fork-based, lossless.**
  - *Split-stream* forks at the first mutated statement.
  - *AccMut* groups the original and mutated statements by the state they produce, at every execution, forking one process per class. A theorem proves the results equal plain execution, and the equivalence is conservative. ([AccMut](https://arxiv.org/pdf/1702.06689), 3-0)
- **Fork-based speedups** (11 C programs, 337,122 mutants): AccMut 1 h 10 m, split-stream 2 h 59 m, schemata 10 h 28 m. ([AccMut](https://ar5iv.labs.arxiv.org/html/1702.06689), [slides](https://xiongyingfei.github.io/papers/ISSTA17-slides.pdf), 3-0)
- **WinMut** (ASE 2021): 5.57x geometric mean over AccMut (37.21 h vs 354.29 h; the abstract's 9.52x conflicts with the body). Most of the gain comes from running unaffected code natively (5.17x alone), not from merging more mutants (1.02x). ([paper](https://lsrcz.github.io/files/ASE21.pdf), 3-0)
- **Limits.** "So far we only consider single-threaded programs. … POSIX fork does not support multi-threaded programs." That rules out Go tests without new mechanisms; the Go conclusion is an inference made in verification. (medium, 3-0)

## What it could mean for todd (design ideas, not verified)

- **Infection pre-check in Go.** An overlay that wraps each pure mutated expression (operators, constants, comparisons) in a probe comparing the original and the mutated value, plus one coverage-style run per covering test (`-run` per test, or test2json-split output). Pass 2 then runs only the tests that infected.
- **Survivor runs already exist as data.** Measure on todd's own logs first: how many of today's persistent survivors (#442) are test-equivalent for every covering test (e.g. `0o755 → 0o756` *does* infect; `ev.Action == "output" &&` removed may never infect).
- **Operators to exclude:** statement removal, call mutations, anything with side effects. These keep running all covering tests.

## Caveats and open questions

- All measurements are Java (Major) or C (LLVM), 2013–2021; none on Go or mutago.
- **Go strains the assumptions:** goroutine scheduling, map order, time and randomness weaken determinism. Purity needs its own rule; restrict the pre-check to pure expression mutants.
- **Timeouts:** a timed-out survivor's verdict depends on wall time, so verdict equality for those needs its own argument.
- **Open:**
  - Which mutago v2.10.37 operators are side-effect-free expression mutations?
  - What does an instrumented run cost inside the Docker exec prefix?
  - Does any Go tool do schemata, compile-once runs or weak-mutation checks?
  - What share of todd's pass 2 is test-equivalent for every test?

Related: #402, #431, #442, #121 (schemata), `research/remt-regression-mutation-testing.md`, `research/one-pass-mutation-tools.md`.
