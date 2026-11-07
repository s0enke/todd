# Can todd detect or avoid equivalent and redundant mutants soundly?

Deep-research run of 2026-11-07: 5 search angles, 22 sources, 25 claims checked by 3 adversarial votes each (24 confirmed, 1 refuted). Question: sound, automatic ways to detect or avoid equivalent and redundant mutants for mutago v2.10.37 in a guard where a survivor blocks the edit and there is no "accept" escape (Q18). Motivating cases: the ten persistent survivors of #442.

**Short answer:**

- **Trivial Compiler Equivalence (TCE) is the only technique that is both sound and cheap enough to run automatically.** Compile each mutant and compare its code with the original's. Byte-identical means equivalent: drop it. Identical to another mutant means duplicate: merge them.
  - **Published hit rates:** ~30 % of known equivalents in C, 54 % in Java (~5–7 % of all mutants), plus 5–21 % of mutants as duplicates.
  - **Cost:** one compile and a hash per mutant, before any test runs.
  - **Go needs** `-trimpath`, the same toolchain and flags, and a comparison that ignores line tables.
- **Subsumption shows big redundancy but is unsafe if learned from tests.** 15 dominator mutants covered all 145 killable ones in one example. A study that learned subsumption from test runs wrongly dropped mutants for 12 of 32 targets (effectiveness down to 76 %).
  - **The sound form is a fixed rule in the mutator:** for `a && b` the 4 replacements `false`, `a`, `b`, `a == b` subsume every other connector and unary-insertion mutation (`a != b`, `a`, `b`, `true` for `||`).
- **Solvers and symbolic methods are context, not components.** Infection constraints with Z3 prove equivalence one way only, with "unknown = killable" as the fallback, in one hand-built case study. Symbolic subsumption did poorly. Deductive verification is a human-in-the-loop tool.
- **Not covered:** Google's arid-node suppression, PIT/Stryker filters, and what mutago, gremlins, go-mutesting or ooze offer. Still open.

## Findings

- **TCE hit rates** (3-0):
  - **ICSE 2015, 18 C subjects:** found 301 of 990 hand-identified equivalents (30 %), from 9 % to 100 % per subject. Unoptimised builds found 10 %, `-O`/`-O2`/`-O3` 29–30 %. On 6 large C programs it flagged 7.4 % of all mutants. ([ICSE 2015](https://orbilu.uni.lu/bitstream/10993/20289/1/ICSE15.pdf))
  - **TSE 2018:** 7.4 % of all mutants for C, 5.7 % for Java. Soot found 54 % of a 196-equivalent Java benchmark; plain javac found 0. ([TSE 2018](https://orbilu.uni.lu/bitstream/10993/31623/1/07882714.pdf))
  - **Clang -O3:** 5.1–6.3 %. ([Hariri et al. 2019](https://mir.cs.illinois.edu/marinov/publications/HaririETAL19SourceVsIRMutation.pdf))
- **Duplicates** (3-0): 21 % of all C mutants (5.4 % Java), 12.9–13.9 % on LLVM. Mart's in-memory TCE removed ~45 % as equivalent or duplicate, self-reported, with finer operators. ([Mart](https://orbilu.uni.lu/bitstream/10993/39780/1/main.pdf))
- **Soundness and cost** (3-0): "Since the technique is conservative, all identified equivalent mutants can safely be discarded." It holds for the compiler and flags actually used. "It is a compile command combined with a comparison of binaries." A different binary proves nothing: TCE gives a lower bound only.
- **Go** (medium, 3-0): `.gopclntab` embeds the build path, fixed by `-trimpath` in Go 1.13 ([golang/go#16860](https://golang.org/issue/16860)). A Go TCE must build the original and each mutant with `-trimpath`, the same toolchain and flags (or from the same directory via `-overlay`). It should compare code with line and position tables ignored, or shifted lines hide equivalents. The position-table point is an inference.
- **Dominator mutants** (medium, 3-0): a test set that kills all dominators kills every killable mutant. On muJava `cal()`, 15 dominators covered all 145 killable out of 173 (28 equivalent). This holds only for the true subsumption graph, built by hand with a solver. ([Kurtz, Ammann, Offutt](https://mutation-workshop.github.io/2015/Kurtz%20Static%20Subsumption.pdf))
- **Empirical subsumption is unsound** (medium, 3-0 / 2-1): MuJava-M cut mutants by 64 % but dropped non-subsumed mutants for 12 of 32 targets. "Inherently empirical … cannot guarantee." Relations break when a mutated statement runs more than once (loops). ([Guimarães et al. ICST 2020](https://www.cin.ufpe.br/~damorim/publications/guimaraes-etal-icst2020.pdf))
- **Sufficient sets at design time** (medium, 3-0): for a single logical connector, the 4 replacements above each change exactly one truth-table row and subsume the rest. This is a proven property; it holds for one connector with independent operands and no side effects in short-circuiting. It bears on mutago's `expression/logical`, `conditional/negated` and `expression/remove`. ([Just, Kapfhammer, Schweiggert 2012](https://www.cs.allegheny.edu/sites/gkapfham/research/papers/Just2012a/))
- **Infection plus solver** (low, 3-0): an unsatisfiable infection constraint on every path proves equivalence; unknown or unbuildable (loops) counts as killable. In the triangle program, Z3 proved 8 of 9 true equivalents; the ninth was equivalent through non-propagation, which local constraints cannot see. ([Dagstuhl 2013](https://arxiv.org/pdf/1303.2784))
- **Symbolic and deductive** (medium, 3-0): static subsumption on `cal()` scored 0.29 (dominator recall 0.20), "subject to errors due to unsound analysis or use of heuristics". Deductive verification explains equivalence for test engineers. ([Demeyer & Hähnle, Mutation 2025](https://conf.researchr.org/details/icst-2025/mutation-2025-papers/1/Equivalent-Mutants-Deductive-Verification-to-the-Rescue))

## Against the #442 survivors (inference, not tested)

| survivor | TCE? |
|---|---|
| `filepath.ToSlash` removed (Linux) | plausible: `ToSlash` returns its argument when the separator is `/` and inlines |
| `0o755 → 0o756 / 0o754` | no: the constant changes, and the mode can be observed, so a test can kill it |
| `ev.Action == "output" &&` removed | no: the code differs; equivalent only by a domain fact (only output events carry `Output`) |
| `err != nil \|\|` before `json.Unmarshal` | no: the code differs; equivalent by a library fact |
| ignored `filepath.Rel` error | no: the code differs |

So TCE would catch few of today's persistent survivors. Those need a test (mode bits) or a rewrite that removes the mutant (#442). TCE's value is the steady 5–7 % equivalents and 5–21 % duplicates across all mutants.

## What fits todd

1. TCE at generation time, sound and deterministic: drop byte-identical mutants, merge duplicates so one survivor blocks once. Measure first on todd's own code: the share of mutago mutants identical under `go build -trimpath` with positions ignored, per mutator.
2. Sufficient-set rules in the mutators: an upstream mutago change, or todd's own filter of the report.
3. Later, maybe: solver proofs over Go SSA with "unknown = killable".
4. Never: empirical subsumption or LLM verdicts as filters.

## Caveats and open questions

- All TCE numbers are for C, C++ or Java. The Go compiler has no `-O` levels and keeps position tables, so Go hit rates may differ either way.
- The 30 % and 54 % rates come from small benchmark subjects. Mart's 45 % is self-reported. The `cal()` evidence is workshop slides. The deductive paper was checked through its abstract only.
- **Refuted (1-2):** "mutants no test kills give an upper bound": survivors cannot be used to estimate equivalence.
- **Open:**
  - Per-function disassembly or SSA comparison vs whole binaries.
  - What arid-node, PIT and Stryker rules suppress, and which can be stated soundly over Go AST and types (permission literals, log calls, `fmt.Errorf` wrapping)?
  - Whether mutago, gremlins, go-mutesting or ooze already offer TCE, duplicate merging or AST ignore rules.

Related: #442, Q18, Q73, #109, `poc/symbolic`, `research/exact-pruning-survivors.md`.
