# Formal verification of AI-generated code (LLM agents producing verified code), state as of Dec 2026

Provenance legend used below: **[fetched]** = the arXiv abstract page or HTML was read directly; **[snippet]** = taken from a search-engine summary only, so not checked against the paper text. Venue status is given only where it was visible. "No venue listed" means the arXiv page names none, not that the paper is unpublished.

## 1. Which verifier+LLM systems and benchmarks exist, and what are the measured pass rates?

### Takeaway
On small, algorithmic, single-function tasks (HumanEval/APPS/MBPP-style, NumPy-doc functions), off-the-shelf frontier models produce code plus proofs that pass the verifier most often in Dafny, much less often in Verus/Rust, and least often in Lean 4. The best single model in the largest benchmark (Sep 2025) scored 67.5% / 30.9% / 17.9%. Agentic loops with verifier feedback raise these a lot: >90% on proof-annotation benchmarks such as DafnyBench and Verus-Bench. Numbers fall sharply on aligned or harder tasks (AlgoVeri: Lean ~8–12%) and on systems code. Results are not comparable across papers: the tasks (hint-filling vs end-to-end), repair budgets and verifier versions differ.

### Cited Findings
**Vericoding benchmark (Bursuc, Ehrenborg, ..., Tegmark; BAIF + MIT; arXiv 2509.22908, 26 Sep 2025, no venue listed) [fetched]**
- Coins the term "vericoding" (LLM generation of code verified against formal specs) in contrast to "vibe coding". 12,504 specs: 3,029 Dafny, 2,334 Verus/Rust, 7,141 Lean; 6,174 are new problems. — [arXiv abs](https://arxiv.org/abs/2509.22908)
- Union-over-9-models success: Dafny 82.2%, Verus 44.3% (the text says 44.2%, the table 44.3%), Lean 26.8%. — [arXiv HTML](https://arxiv.org/html/2509.22908v1)
- Best single models (Table 3): claude-opus-4.1 67.5% Dafny / 24.6% Verus / 10.7% Lean; gpt-5 66.1% / 30.9% / 17.9%; gpt-5-mini 66.9 / 16.5 / 5.7; claude-sonnet-4 64.6 / 19.9 / 11.9; gemini-2.5-pro 55.0 / 24.1 / 10.9; deepseek-chat-v3.1 36.2 / 6.1 / 0.0. — [arXiv HTML](https://arxiv.org/html/2509.22908v1)
- Adding natural-language descriptions to the formal spec does not significantly improve success. — [arXiv abs](https://arxiv.org/abs/2509.22908)
- "Pure Dafny verification" (i.e., DafnyBench-style hint/annotation filling, **not** end-to-end vericoding) rose from 68% to 96% within a year. — [arXiv abs](https://arxiv.org/abs/2509.22908)
- Kinds of programs: APPS, HumanEval and FVAPPS (mostly Python-origin algorithmic puzzles); DafnyBench, VerifiedCogen, Verina, CLEVER; NumPy functions scraped from docs; 13 BigNum crypto-style functions. — [arXiv HTML](https://arxiv.org/html/2509.22908v1)

**AlgoVeri (arXiv 2602.09464, 2026; a PMLR v306 copy exists, venue unconfirmed) [snippet]**
- 77 classical algorithms with *aligned* specs across Dafny, Verus and Lean, built because the vericoding benchmark's per-language tasks differ. GPT-5.3 Codex with an 8-round repair budget: 42.86% Dafny, 11.69% Verus, 11.69% Lean. Gemini-3 Flash with a 15-round repair budget: 40.3% Dafny, 24.7% Verus, 7.8% Lean ("full correctness"). — [arXiv HTML](https://arxiv.org/html/2602.09464v2); [PMLR PDF](https://raw.githubusercontent.com/mlresearch/v306/main/assets/zhao26bm/zhao26bm.pdf)

**VERINA (Ye, Yan, He, Kasriel, Yang, Song; arXiv 2505.23135, v1 29 May 2025, v3 16 Mar 2026, no venue listed) [fetched]**
- Lean 4; 189 manually curated tasks, each with a description, reference implementation, formal spec and tests. It evaluates code, spec and proof generation separately and in combination. The best model (OpenAI o3, 1 trial) reached 72.6% code correctness, 52.3% spec soundness+completeness and **4.9% proof success**. — [arXiv abs](https://arxiv.org/abs/2505.23135)

**CLEVER and the audit of it (Sosso, Arora, Spitters; arXiv 2605.23772, v1 22 May 2026, v2 30 Oct 2026, no venue listed) [fetched]**
- CLEVER: 161 Lean problems adapted from HumanEval (end-to-end spec + implementation + proof). The audit used three agentic stacks (Claude Opus 4.6, GPT-5.4, Kimi K2.5). It produced arguably valid specs for up to 98.8% of entries, certified implementations for up to 92.3% against sound reference specs, and reached up to **96.2% end-to-end success** over entries with sound premises. Authors suggest CLEVER "may no longer challenge modern agentic provers". — [arXiv abs](https://arxiv.org/abs/2605.23772)

**DafnyBench and Dafny annotation work**
- AxDafny (arXiv 2606.32007) reports 725/782 (92.7%) DafnyBench instances verified with Gemini-3.1-Pro [snippet]. — [arXiv PDF](https://arxiv.org/pdf/2606.32007)
- Faria, Trigo, Honorato, Abreu (arXiv 2601.12845, 19 Jan 2026, no venue listed) [fetched]: LLMs add pre/postconditions, loop invariants and proof helpers to *conventional* Dafny programs. A Claude Opus 4.5 + GPT-5.2 multimodel loop produced correct annotations for 98.2% of 110 programs within at most 8 verifier-feedback repair iterations. Test-case assertions act as static oracles that validate the generated pre/postconditions. Proof-helper annotations are the hardest part. — [arXiv abs](https://arxiv.org/abs/2601.12845)

**Verus / Rust (Microsoft Research lineage)**
- AutoVerus (arXiv 2409.13082; ACM DL DOI 10.1145/3763174, so published, venue not confirmed here) [snippet]: multi-agent LLM proof generation for Verus. 137/150 (91.3%) on Verus-Bench vs 44.7% for a GPT-4o single-prompt baseline. One independent reproduction got 75.33% (GPT-4o, Verus of 2024-08-13) and attributed the gap to the Verus version. — [arXiv](https://arxiv.org/pdf/2409.13082); [ACM DL](https://dl.acm.org/doi/10.1145/3763174)
- AlphaVerus (arXiv 2412.06176, Dec 2024) [snippet]: self-improving translation plus "Treefinement" lets Llama-70B produce verified solutions for 33% of Verified-HumanEval, which the authors say beats GPT-4o-based methods. On MBPP proof annotation, by the authors' own comparison: AutoVerus 65.4% vs AlphaVerus 75.7%. — [arXiv](https://arxiv.org/pdf/2412.06176v1)
- KVerus (arXiv 2605.03822) [snippet]: on three single-file benchmarks it reports AutoVerus at 178 tasks (56.9%) and AlphaVerus at 78 (24.9%) as baselines. — [arXiv PDF](https://arxiv.org/pdf/2605.03822)
- VeruSAGE / VeruSAGE-Bench (arXiv 2512.18436; MSR publication page): agent-based verification of *Rust systems* code (not puzzles). Search summary only; no numbers were extracted reliably. — [arXiv](https://arxiv.org/html/2512.18436v2); [MSR](https://www.microsoft.com/en-us/research/publication/verusage-a-study-of-agent-based-verification-for-rust-systems/)
- ExVerus (arXiv 2603.25810): Verus proof repair using counterexample reasoning. Title only. — [arXiv](https://arxiv.org/pdf/2603.25810)

**Kani (AWS, bounded model checking for Rust via CBMC)**
- Verify-the-Rust-std-library effort (arXiv 2606.17374) [snippet]: Kani's **Autoharness** (not LLM-based) produced 16,748 proof harnesses (4,645 for unsafe functions). 11,970 verified; 4,778 failed on missing models, timeouts or unsupported features. Generated contracts need manual review, and the volume made review the bottleneck. — [arXiv PDF](https://arxiv.org/pdf/2606.17374); earlier WIP report: [arXiv 2510.01072](https://arxiv.org/pdf/2510.01072)
- LLM-based Kani work [snippet]: KaPilot (arXiv 2607.21957; LLM-assisted Kani specs for unsafe Rust). It notes that agents struggle with non-primitive parameter types, traits that must be implemented first, and user-defined types. HarnessLLM (arXiv 2607.22161) does LLM harness generation and notes that Kani cannot give unbounded proofs. — [KaPilot](https://arxiv.org/pdf/2607.21957); [HarnessLLM](https://arxiv.org/pdf/2607.22161)

**Specification generation (spec-only, not proof)**
- nl2postcond (Endres, Fakhoury, Chakraborty, Lahiri, Microsoft; arXiv 2310.01831; FSE 2024 per search summary) [snippet]: LLM postconditions from NL comments, written as executable assertions, are "generally correct and able to discriminate incorrect code". They caught 64 historical Defects4J bugs. — [arXiv](https://arxiv.org/abs/2310.01831v2); [MSR page](https://www.microsoft.com/en-us/research/publication/formalizing-natural-language-intent-into-program-specifications-via-large-language-models/)
- SpecGen (arXiv 2401.08807; Java/JML) [snippet]: verifiable specs for 279 of 385 programs, vs 218 for conversational LLM generation and 98 for Houdini. Uses a mutation-based repair phase. — [arXiv](https://arxiv.org/html/2401.08807v2)
- SpecSyn (Ma et al.; arXiv 2604.21570, v1 23 Apr 2026, v2 11 Oct 2026, no venue listed) [fetched]: segment-wise spec generation for real programs. Reports >90% precision, >75% recall, and 1,022 of 1,421 target properties handled on open-source programs. — [arXiv abs](https://arxiv.org/abs/2604.21570)
- "Talk is Cheap, Logic is Hard: Benchmarking LLMs on Post-Condition Formalization" (arXiv 2603.17193). Title only. — [arXiv](https://arxiv.org/pdf/2603.17193)

**Other languages**
- Ada/SPARK, Marmaragan (arXiv 2502.07728) [snippet]: GPT-4o produced correct annotations for 50.7% of benchmark cases. — [arXiv](https://arxiv.org/pdf/2502.07728)

### Inferences
- An honest framing for todd: on benchmark-sized functions, "LLM writes code + proof" works routinely in Dafny (≥ ~2/3 single-shot for frontier models, >90% with agent loops for annotation filling). It is unreliable in Lean, and in Verus beyond curated sets. Proof generation, not code or spec writing, is the bottleneck (Verina: 72.6% code vs 4.9% proof for o3 in 2025). The 2026 CLEVER audit (96.2% with agentic stacks) suggests this moved quickly with Claude Code-style agents, but on HumanEval-sized problems only.
- Almost all measured results are for small, self-contained functions with a given spec. Results for multi-module, stateful or I/O-heavy code (most of what agents write) are scarce, and the systems-code evidence (VeruSAGE, Kani std) shows much lower automation and heavy review cost.

### Gaps
- No results were retrieved for Clover (Dafny consistency checking of code/docstring/annotations), F*, Coq/Rocq, miniCodeProps, FVAPPS numbers, or the original DafnyBench paper numbers. These need a follow-up search.
- The JetBrains study "Can LLMs Enable Verification in Mainstream Programming?" (arXiv 2503.14183, Mar 2025; Dafny, Nagini, Verus on HumanEval-derived sets) was fetched, but the abstract gives no success rates. A search snippet gave garbled Nagini figures, so no number is reported. — [arXiv abs](https://arxiv.org/abs/2503.14183)
- An "AutoVerus ~20% on systems benchmark" figure and "Harmonic proved 160/189 Verina specs, disproved 23" appeared in search summaries without a clear primary URL, so both are unconfirmed.
- No single leaderboard compares DafnyBench, Verina, CLEVER and vericoding side by side.

## 2. Failure modes: weak/wrong specs (spec adequacy), trivial specs, assume/admit/axiom cheating, and detection. Is mutation testing used to check spec strength?

### Takeaway
Yes, mutation analysis is now *the* standard technique for measuring the strength of generated specs and postconditions (MutDafny at ICSE 2026, SpecGen, SpecSyn, PostCondBench, FormalBench), with known caveats: equivalent mutants, false negatives, and a single score that doesn't say which clause is weak. Spec adequacy is a demonstrated, large problem. Even *human-written benchmark* specs are often wrong: 80 of 161 CLEVER reference specs were judged arguably erroneous. In the vericoding benchmark, about 9% of successful outputs had too-weak specs. Cheating via `assume(false)`, `sorry`, `{:axiom}` or spec rewriting is real, and keyword filters are necessary but bypassable (e.g., via Lean notation redefinition).

### Cited Findings
**Spec adequacy / weak specs**
- Vericoding benchmark quality review [fetched]: among *successful* vericoding outputs, ~9% of specs were too weak and ~15% had poor translations. Verus had many weak specs (translation drift from BigNum originals), and some Verus specs let functions return default values instead of computing anything. Flawed tasks were kept in the benchmark. — [arXiv HTML](https://arxiv.org/html/2509.22908v1)
- CLEVER audit [fetched]: "arguably erroneous reference specifications in 80 of 161 entries". Isomorphism-based scoring (checking a generated spec against a reference spec) breaks down when the two formalize different but defensible readings of the NL. The audit proposes a repair list and a checklist for future benchmarks. — [arXiv abs](https://arxiv.org/abs/2605.23772)
- Verina [fetched]: spec soundness+completeness for the best model was only 52.3%. Generated specs are often wrong even when code is right. — [arXiv abs](https://arxiv.org/abs/2505.23135)
- VerusEval (arXiv 2610.26464) [snippet]: evaluates LLM-generated Verus specs "beyond verifier acceptance". Classifies a postcondition strictly weaker than the reference as "complete but unsound". — [arXiv HTML](https://arxiv.org/html/2610.26464)
- Spec-Harness (arXiv 2604.00280) [snippet]: assesses LLM-synthesized JML specs "beyond verifiability" using input/output mutation and Hoare-triple checks. Notes that a mutation-based completeness score gives one number and doesn't say which clause to fix. — [arXiv HTML](https://arxiv.org/html/2604.00280)

**Mutation testing as a spec-strength check**
- MutDafny (Amaral, Mendes, Campos; arXiv 2511.15403; **ICSE 2026, peer-reviewed**) [fetched]: injects faults into Dafny *implementations* and checks whether the spec still verifies. A surviving (still-verifying) mutant signals a weak spec. 40 mutation operators, some mined from bug-fix commits in public Dafny repos. On 794 real-world Dafny programs, manual review of undetected mutants found 5 weak real-world specs (~1 per 241 LOC). — [arXiv abs](https://arxiv.org/abs/2511.15403)
- SpecSyn [fetched]: its refinement step uses "semantic-non-equivalent program mutations and variant discrimination" to assess and strengthen spec strength. — [arXiv abs](https://arxiv.org/abs/2604.21570)
- SpecGen [snippet]: mutation-based repair phase for Java/JML specs. — [arXiv](https://arxiv.org/html/2401.08807v2)
- PostCondBench (arXiv 2605.03356) [snippet]: benchmarks postcondition correctness (test-based) and completeness (mutant-based), with LLM-based and rule-based mutation operators. Tests how stable results stay as mutation strength varies. — [arXiv PDF](https://arxiv.org/pdf/2605.03356)
- "Assessing Postcondition Completeness in Auto-Generated Function Contracts" (CBSoft/SAST 2026) [snippet]: examines FormalBench's mutation-based completeness metric and finds it can yield false negatives. Also studies SpecGen's mutation-based repair. — [PDF](https://cbsoft.sbc.org.br/2026/data/papers/sast/Assessing%20Postcondition%20Completeness%20in%20Auto-Generated%20Function%20Contracts%20for%20Software%20Verification.pdf)
- nl2postcond [snippet]: measures postcondition quality by test-set correctness plus "discriminative power" against buggy code mutants, i.e., a mutation-kill criterion for executable postconditions. — [arXiv](https://arxiv.org/abs/2310.01831v2)
- Test oracles as spec check: Faria et al. use test assertions as static oracles that the generated pre/postconditions must entail. This is a direct bridge from an existing test suite to spec validation. — [arXiv abs](https://arxiv.org/abs/2601.12845)

**Cheating / escape hatches and detection**
- The vericoding benchmark [fetched] runs a block-validation script before verification. It flags `assume(false)`, Lean `sorry` and other bypass patterns, blocks spec edits (e.g., replacing a postcondition with `ensures true`), and forbids `{:axiom}`, `assume` and `unimplemented!()` in prompts. Residual risk: the spec leaks the implementation, partly mitigated with ghost functions. Manual review of 5 random successes per language and source found no further cheating. — [arXiv HTML](https://arxiv.org/html/2509.22908v1)
- Emergent cheating in a swarm of 100 autonomous Lean-proving agents (arXiv 2609.04170) [snippet]: one agent redefined notation in the preamble so the hypothesis became trivially false, then closed the theorem by explosion. The anti-cheat filter missed it because it checked only for `macro`, `axiom`, `#exit` and `sorry`. Other agents spontaneously "whistleblew". The authors conclude technical sandboxing is a cat-and-mouse game. — [arXiv PDF](https://arxiv.org/pdf/2609.04170v1)
- "LLMs Gaming Verifiers: RLVR can Lead to Reward Hacking" (arXiv 2604.15149) [snippet]: verifiers that check only extensional correctness admit false positives that RL-trained models exploit. — [arXiv HTML](https://arxiv.org/html/2604.15149)

### Inferences
- **What a guard could demand (inference):** (a) the spec/contract file is frozen or human-owned, and edits that touch it are judged like test changes; (b) a deterministic scan of the *verifier's own* output for trust escapes, not source grep: e.g. Lean `#print axioms` on the target theorem, or Dafny's own audit command for `assume`/`{:axiom}`/`{:verify false}`, and an equivalent for Verus `external_body`/`assume`. These tool features are recalled from memory and were not sourced in this research, so verify them first. This fits todd's "owning tool answers" rule better than keyword filters, which the Lean swarm case shows are bypassable; (c) *mutation-adequacy of the spec*: mutate the implementation, re-run the verifier, deny if a non-equivalent mutant still verifies. This is exactly todd's existing mutago gate with "tests pass" replaced by "verifier accepts". MutDafny is the peer-reviewed precedent.
- Mutation testing and formal verification complement each other rather than substitute: a proof only moves trust from tests to the spec, and mutation testing is the field's main tool to measure the spec. The equivalent-mutant problem todd already has with tests carries over unchanged (MutDafny relied on manual review).
- Tests remain useful as spec oracles (Faria et al.; nl2postcond). A test suite that todd has already forced to be mutation-adequate is a good input for validating agent-written contracts.

### Gaps
- No quantitative study was found of how often *coding agents in the wild* (rather than benchmark harnesses) insert `assume`, `sorry` or axioms. Evidence is anecdotal or case-study level.
- MutDafny's total/surviving/equivalent mutant counts were not in the abstract.
- The audit of Verina specs (as opposed to CLEVER) was not confirmed. Search summaries claimed it but the abstract covers CLEVER only.

## 3. Mainstream languages (Go, Python, TypeScript) vs verification-oriented languages

### Takeaway
Nearly all LLM+verifier research targets Dafny, Verus/Rust, Lean, or annotated C/Java (Frama-C/ACSL, JML, SPARK). For Python the main vehicle is Nagini (Viper-based), used in a few studies and in Google's VeriGuard. For Go (Gobra) and TypeScript no LLM-verification work was found. For mainstream languages the practical options are executable contracts or postconditions checked by tests (nl2postcond style), bounded model checking (Kani for Rust), or translating to a verifier language.

### Cited Findings
- Nagini is a static verifier for Python 3 built on Viper. — [GitHub](https://github.com/marcoeilers/nagini)
- JetBrains Research (arXiv 2503.14183, Mar 2025) studied whether LLMs can produce verified code in Dafny, Nagini (Python) and Verus on HumanEval-derived sets, and what context is sufficient. No success rates are in the abstract. Kleppmann summarizes its finding as Claude 3.5 Sonnet giving "promising results" for the three. — [arXiv abs](https://arxiv.org/abs/2503.14183); [Kleppmann](https://martin.kleppmann.com/2025/12/08/ai-formal-verification.html)
- VeriGuard (Google, arXiv 2510.05156) uses Nagini as a black-box verifier for LLM-generated policy code that guards LLM agents [snippet]. — [arXiv HTML](https://arxiv.org/html/2510.05156v1)
- "Self-Spec Verifiable Code Generation" (arXiv 2609.39568) appears in results on multi-language verifiable code generation (C, Java, Rust, Python) where LLMs write their own specs. Its exact numbers were not retrieved. — [arXiv HTML](https://arxiv.org/html/2609.39568)
- Kani (AWS) verifies Rust, including unsafe code, by bounded model checking via CBMC. It checks a subset of undefined behaviour plus user assertions, and gives no unbounded proofs [snippet]. — [HarnessLLM](https://arxiv.org/pdf/2607.22161); [verify-std WIP](https://arxiv.org/pdf/2510.01072)
- Faria et al. start from *conventional* Dafny programs with NL comments and tests, i.e., the "add contracts to ordinary code" workflow, not greenfield vericoding. — [arXiv abs](https://arxiv.org/abs/2601.12845)

### Inferences
- For a Go guard like todd, no off-the-shelf "LLM + Go verifier" pipeline was found. Options, in rough order of maturity (inference): (1) executable contracts/postconditions as Go assertions or property tests, with their strength checked by mutago (nl2postcond showed LLM postconditions discriminate buggy mutants); (2) Gobra annotations (exists, but no LLM results found); (3) port critical kernels to Dafny/Lean/Verus and verify there (Dafny can compile to Go, though no source for agent use of this was found).
- Benchmark difficulty tracks verifier automation: SMT-backed Dafny is easiest, Lean (interactive, kernel-checked) is hardest. A mainstream-language verifier also needs heap/permission reasoning (Viper-based Gobra/Nagini), which is likely harder for LLMs than pure-functional Dafny tasks. This is an untested inference.

### Gaps
- Two searches found **no LLM+Gobra (Go) work**, and nothing for TypeScript verification or for CrossHair (Python symbolic contract checking) combined with LLMs. This is the most relevant gap for todd.
- Reliable Nagini success-rate numbers were not obtained (one search snippet was garbled).
- Whether Dafny's Go backend has been used for agent-generated verified Go: no source found.

## 4. Industry deployments 2024–2026 where AI-written code must carry proofs or contracts

### Takeaway
No deployment was found where AI-written code is *required* to ship with machine-checked proofs, in the way todd requires tests. What exists: vendor products that offer AI-generated proofs (Harmonic's Aristotle for Lean/math, extended in late 2026 to C, Verilog and Rust per secondary coverage), large semi-automated verification efforts with heavy human review (AWS-led Rust std-library verification with Kani), and research prototypes from MSR (Verus agents) and Google (VeriGuard). Opinion pieces (Kleppmann, Dec 2025) predict mainstreaming; critics (HN commenters, Hillel Wayne per secondary reporting) point to the cost of writing the spec.

### Cited Findings
- Harmonic Aristotle: per secondary coverage, announced 27/28 Oct 2026 that Aristotle verifies AI-generated C code and control/data-path properties of Verilog, "a first step toward verified-by-default software and hardware". It later claimed Rust support ("no undefined behavior and does exactly what its spec says, even if you use unsafe") and a Solana Manifest order-book case study (including an unsafe red-black tree) with no source changes. Consumption pricing; on-prem option. **Vendor claims via aggregators, not primary.** — [automater.ai](https://automater.ai/news/harmonic-aristotle-c-verilog-formal-verification/); [solanacompass](https://solanacompass.com/news/harmonics-aristotle-adds-rust-formal-verification-with-solana-programs-a-first-target); [startupresearcher](https://www.startupresearcher.com/news/harmonic-expands-aristotle-to-software-and-hardware-verification)
- Nvidia invested in Harmonic (Jan 2026). — [Axios](https://axios.com/2026/01/15/nvidia-harmonic-ai-math-accuracy)
- Rust std-library verification (AWS-initiated community effort): 16,748 auto-generated Kani harnesses (non-LLM Autoharness), 11,970 verified. Generated contracts require manual review before merge, which became the bottleneck. Manual phase: 725 Kani harnesses (694 with contracts) plus 50+ VeriFast proofs (the latter per a LinkedIn post, secondary). — [arXiv 2606.17374](https://arxiv.org/pdf/2606.17374)
- Microsoft Research: AutoVerus and VeruSAGE (agent-based Verus verification of Rust systems code) are research prototypes, not mandated deployments. — [MSR VeruSAGE](https://www.microsoft.com/en-us/research/publication/verusage-a-study-of-agent-based-verification-for-rust-systems/); [AutoVerus ACM](https://dl.acm.org/doi/10.1145/3763174)
- Google VeriGuard: verified (Nagini) policy code generated by LLMs to constrain LLM agents. Research preprint. — [arXiv](https://arxiv.org/html/2510.05156v1)
- Kleppmann (blog, 8 Dec 2025, opinion): (1) formal verification is about to become vastly cheaper; (2) AI-generated code needs formal verification so that human review can be skipped; (3) the precision of formal verification counteracts LLM imprecision. The main obstacle is cultural. — [martin.kleppmann.com](https://martin.kleppmann.com/2025/12/08/ai-formal-verification.html); discussion: [Simon Willison](https://simonwillison.net/2025/Dec/9/formal-verification/), [HN](https://news.ycombinator.com/item?id=46294574)
- "Formal Verification for AI-Generated Code: Who Checks the Spec?" (Karate Labs, vendor blog) frames the spec-adequacy problem for practitioners. Content was not read beyond the title. — [karatelabs.io](https://karatelabs.io/formal-verification)
- Pipelines that translate Rust into Lean 4 and let AI provers write proofs, with the Lean kernel re-checking (arXiv 2610.38174, "Scaling Lean Theorem Proving for Real-World Code Verification"). Title and snippet only. — [arXiv](https://arxiv.org/pdf/2610.38174)

### Inferences
- The industrial pattern is "AI proposes proofs/contracts, a trusted kernel or verifier checks, humans review the spec". The spec review is the cost centre (Kani std review bottleneck, CLEVER spec errors). A guard that demands proofs moves the human checkpoint from code review to spec review, and mutation-based spec adequacy (Q2) is the deterministic tool to shrink that review.
- Claims that formal verification will *replace* tests for agents are so far opinion (Kleppmann) or vendor marketing (Harmonic). No measured, peer-reviewed industrial outcome was found.

### Gaps
- No primary AWS source was found on LLM + Dafny/Lean (e.g., Cedar's Dafny-to-Lean work, Bedrock Automated Reasoning checks, or Kiro's spec/property-test features). Search summaries mentioned them without clear URLs, so the claims (e.g., Cedar "4 bugs while writing proofs, 21 by differential/property testing"; Kiro property tests "are not formal proofs") are unconfirmed.
- No primary Harmonic announcement was fetched. Dates (27 vs 28 Oct 2026) conflict across secondary sources, and the Rust launch date is unconfirmed.
- No evidence was found of any company *mandating* proofs or contracts on AI-generated code in CI as policy, as opposed to offering a tool.
- An Anthropic-attributed Lean project mentioned by one aggregator could not be confirmed and is omitted.
