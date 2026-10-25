# Academic prior art for mutation-gated TDD

Scope: papers, theses and research prototypes that enforce or check TDD step by step, especially with mutation testing used (a) as a minimality / over-implementation check or (b) to detect test weakening. This note adds to `reports/TDD conformance and agent guards.md` and `research/prior-art-2.md` and does not repeat them. Zorro, Besouro, TDD-Guide, TDDViz, Fucci 2017, TCR, cyber-dojo, Google diff mutation, TDD+M (one line only), the Auburn TPP thesis (one line only), ImpossibleBench and TDAD are already covered there.

Search log (web search over arXiv, ACM, IEEE, Springer, researchr and university repositories; I did not query the ACM DL or IEEE Xplore search UIs directly):
- "test-driven development mutation testing minimal implementation over-implementation each cycle"
- "detecting test weakening between versions mutation analysis LLM agent modifies tests"
- "Roman Mnich TDD+M"
- "pseudo-tested methods extreme mutation Descartes Niedermayr"
- "Transformation Priority Premise empirical study formalization … dissertation"
- "LLM agent test-driven development benchmark mutation score per step red green gating"
- "Madeyski impact of test-first programming on mutation score indicator"
- "regression mutation testing … Zhang ISSTA 2012"
- "Mathews Nagappan Test-Driven Development for Code Generation"
- "coding agents weaken assertions modify tests to pass detection"
- "triangulation test-driven development generalization empirical"
- "overfitting patch detection … mutation-based patch correctness"
- "enforce test-driven development tool blocks edits mutation analysis test-first automated tutor"
- "test-driven LLM code generation minimal implementation overfitting mutation"
- "Commit-Aware Mutation Testing"

## Q1: Do TDD conformance/process checkers block in real time, and do any use mutation testing?

### Takeaway
The search added no academic process checker beyond the ones in the earlier report. All of them classify after the fact, and the only one that blocks is TDD-Guide, which does so in a single wizard. None uses mutation testing. Two 2026 arXiv preprints about multi-agent LLM frameworks claim deterministic "FAIL gating" or "immutable tests". Neither mentions mutation testing, and both enforce minimality through prompts.

### Cited Findings
- Hasanli, Siddeeq, Khanal, Kotilainen, Mikkonen, Abrahamsson, "TDD Governance for Multi-Agent Code Generation via Prompt Engineering" (arXiv, Apr 2026). It claims "engine-level FAIL gating" that blocks "code generation before failing tests exist", and says "All file mutations are performed exclusively by the orchestration engine after validation". It also admits that "Manifesto-derived constraints are primarily enforced at the prompt level, with only partial runtime verification." Minimality is "reinforced by prompt-level scope restrictions and engine rejection of no-op or unrelated changes", and the paper defines no minimality metric. There is no mutation testing and no check that red is an assertion failure rather than an error. Test edits are forbidden only during refactoring. — [arXiv 2604.26615](https://arxiv.org/html/2604.26615v1)
- Hartman, "Consort: A Spec-First Agent Framework for Enforced, Test-Driven Development on Live Database Branches" (arXiv, Sep 2026, single author, not peer reviewed). It has a "deterministic orchestrator", "immutable tests" and "controls the agent runs inside but cannot bypass". A search summary says an in-cycle attempt to delete or weaken a test "is caught and flagged" against a locked test list. The abstract mentions no mutation testing and no minimality check. I read only the abstract, so the detection mechanism (hash, lock or diff) is unverified. — [arXiv 2609.09671](https://arxiv.org/abs/2609.09671)
- Hammond, *Risk/Reward Analysis of Test-Driven Development*, Auburn PhD dissertation, 2019. It measures TDD conformance on Fucci's granularity, uniformity and sequencing dimensions, using an analysis tool run over a cumulative series of student homework, and "incorporates elements of the TPP" (Transformation Priority Premise). This is post-hoc analysis, not blocking. I saw only the abstract via search, so whether the tool checks TPP transformations automatically is unverified. — [Auburn ETD](https://etd.auburn.edu/handle/10415/6890)

### Inferences
- In academic tools, "deterministic TDD enforcement for agents" (2026) means a phase state machine plus a test lock. None of them checks *what* the green code does beyond the test outcome.

### Gaps
- I could not read the full texts of Consort or Hammond. Neither abstract mentions mutation testing, but that is not proof of absence.
- I found no academic "TDD Dashboard" or Hackystat follow-up with mutation testing. The search was not exhaustive over XP or Agile conference proceedings.

## Q2: Mutation testing applied to TDD (minimality, triangulation, mutation score per cycle)

### Takeaway
Mutation testing in TDD research is used in two ways: to *measure* test-suite quality as an outcome (Madeyski 2010, many TDD experiments, Böckeler 2026), or as a *human practice step* that makes developers write stronger tests (Roman & Mnich 2020, TDD+M). I found no paper that uses surviving mutants on the *changed production lines of a red→green step* as evidence of over-implementation, and none that formalises fake-it or triangulation as a mutation criterion. The closest technical relatives come from outside TDD: pseudo-tested methods / extreme mutation (code that can be deleted without any test failing), commit-aware mutation (mutants restricted to a change), and patch-overfitting detection in program repair.

### Cited Findings
- **Roman & Mnich, "Test-driven development with mutation testing – an experimental study", Software Quality Journal 29 (2021, online 2020).** TDD+M is a hybrid of the TDD process and mutation testing. In an experiment with 22 students in 8 groups (4 TDD+M, 4 TDD), TDD+M tests run on the TDD groups' code reached 53.3% vs 33.5% statement coverage and 64.9% vs 37.5% mutation coverage, and found more post-release defects. The authors conclude it helps developers "provide better, stronger tests". The direction is *add tests to kill mutants*, done by humans. Nothing found indicates a tool that blocks edits or a rule that code must be reduced. I could not fetch the full text (the Springer redirect required login and the open-access PDF at UJ did not render), so where in the cycle mutation runs is unverified. — [Springer DOI](https://link.springer.com/article/10.1007/s11219-020-09534-x); [UJ repository record](https://ruj.uj.edu.pl/xmlui/handle/item/272256)
- **Madeyski, "The impact of test-first programming on branch coverage and mutation score indicator of unit tests: An experiment", IST 52(2), 2010, pp. 169–184.** Here mutation score is an *outcome measure* comparing test-first with test-last. It is not a per-step check. I did not retrieve the result numbers. — [bib entry](https://madeyski.e-informatyka.pl/download/Madeyski10c.bib)
- **Böckeler, "TDD inside the agent loop – theater or actual value?" (martinfowler.com, Thoughtworks; practitioner experiment, not peer reviewed; date not stated on page).** TDD was enforced by prompts only. Agents "over-implement ahead of the current test so the next one passes without ever going red", "sometimes skip confirming the red step", and minimal-implementation instructions did not stop overshooting because agents "had the full requirement available". Mutation testing (77–93%) was used only as an *after-the-fact* quality metric and showed no TDD advantage. This is direct evidence that the over-implementation todd gates on really happens with agents. — [martinfowler.com](https://martinfowler.com/articles/exploring-gen-ai/tdd-in-the-agent-loop.html)
- **Niedermayr, Jürgens, Wagner, "Will My Tests Tell Me If I Break This Code?", CSED '16 (ACM 2016).** Pseudo-tested methods are methods "covered by tests, but tested in a way such that faults would not be detected", found with extreme mutation (deleting the method body). This is the closest *non-TDD* formal analogue of todd's over-implementation verdict: code executed by tests whose behaviour no test pins down. It is applied after the fact, per method and project-wide. — [arXiv 1611.07163](https://arxiv.org/abs/1611.07163)
- **Vera-Pérez, Monperrus, Baudry: Descartes (PITest engine) and "A Comprehensive Study of Pseudo-tested Methods" (EMSE 2018).** Pseudo-tested methods exist in all subjects studied, and a follow-up reports a median of 10.1% of mutated methods. Both are tooling and measurement, with no gating. — [Descartes arXiv 1811.03045](https://ar5iv.arxiv.org/html/1811.03045); [study arXiv 1807.05030](https://arxiv.org/pdf/1807.05030); [EMSE](https://link.springer.com/doi/10.1007/s10664-018-9653-2)
- **Ma, Laurent, Ojdanić, Chekam, Ventresque, Papadakis, "Commit-Aware Mutation Testing", ICSME 2020; EMSE 2022 extension "On the use of commit-relevant mutants"; MuDelta, ICSE 2021.** These define *commit-relevant mutants* that affect the changed behaviour of a commit. Correlation with the traditional mutation score is weak (0.15–0.4). This is the academic basis for todd's "mutants on changed lines" scope, but it is used to assess tests for a commit, not to judge whether a step is minimal or to block. — [Lero](https://lero.ie/node/7353); [EMSE 2022](https://link.springer.com/article/10.1007/s10664-022-10138-1); [ORBilu](https://orbilu.uni.lu/handle/10993/44125)
- **Patch-overfitting detection in automated program repair** (DiffTGen, ISSTA 2017; Xiong et al., ICSE 2018; Opad, FSE 2017) addresses the inverse problem: a patch that passes the tests but is *more special* than intended. A 2026 benchmark found random selection beat six detectors in 71–96% of cases. These works generate new tests or inputs. They do not gate a TDD step. — [ISSTA 2017](https://conf.researchr.org/details/issta-2017/issta-2017-research/29/Identifying-Test-Suite-Overfitted-Patches-through-Test-Case-Generation); [arXiv 1706.09120](https://arxiv.org/pdf/1706.09120); [Opad PDF](https://www.cs.purdue.edu/homes/lintan/publications/opad-fse17.pdf); [arXiv 2603.11262](https://arxiv.org/pdf/2603.11262)
- **Triangulation / fake-it / TPP:** I found no peer-reviewed formalisation or empirical study. The hits were practitioner blogs (e.g., triangulation as "two assertions" that force generality) and Martin's TPP. — [Pavlutin blog](https://dmitripavlutin.com/triangulation-test-driven-development/)

### Inferences
- todd's over-implementation rule can be described academically as: "every commit-relevant mutant (Ma et al. 2020) of a red→green production step must be killed, i.e. the step introduces no pseudo-tested behaviour (Niedermayr 2016) at statement or mutant granularity." Both ingredients exist in the literature. Using them as a *per-TDD-step admissibility gate* does not appear in anything I found.
- TDD+M points the opposite way from todd: surviving mutants mean *write more tests*. todd adds a second reading (*the green step wrote more than the red test demanded*) and enforces it at the moment of the edit.

### Gaps
- I could not read Roman & Mnich's full text. If TDD+M runs mutation only on the changed code right after green, it is closer than I can confirm. It is a human-practice experiment in any case.
- Madeyski 2010 result numbers were not retrieved (irrelevant to novelty).
- I did not check Edwards and Web-CAT student test-grading work (mutation / all-pairs grading of student tests). It is likely post-hoc grading, not step gating.

## Q3: Detecting test weakening by comparing mutation results between test versions

### Takeaway
Mutation-result reuse *across program versions* is well studied (Regression Mutation Testing, ISSTA 2012, plus patents that classify mutants as unchanged/changed/new/removed between versions). Its goal is speed, not detecting weakening. LLM test-update work (MuMuTestUp 2026) uses surviving mutants to *strengthen* updated tests and notes that weak assertions lower mutation scores. I found no academic work that rejects a test edit because the new tests stop killing a mutant the old tests killed. Agent-era frameworks detect test tampering with locks or immutability, not with mutation comparison.

### Cited Findings
- **Zhang, Marinov, Zhang, Khurshid, "Regression Mutation Testing", ISSTA 2012 (ReMT).** It incrementally computes mutation results for a new version from the old version's results, using static analysis to decide which results can be reused safely. The motivation is cost. — [PDF](https://userweb.cs.txstate.edu/~rp31/papersSSE/regrMuteTest.pdf); [Zhang dissertation 2014](https://repositories.lib.utexas.edu/bitstream/2152/25055/1/ZHANG-DISSERTATION-2014.pdf)
- **Patents US8468503 / US9342645, "Method for testing a computer program".** They classify mutants across two versions and use the results for regression test selection. This is the mechanical precursor of a mutant-set diff, used for test selection rather than as a weakening verdict. — [Google Patents US9342645](https://patents.google.com/patent/US9342645)
- **MuMuTestUp, "Mutation-based Multi-Agent Test Case Update" (arXiv 2605.19265, 2026).** An agent reads surviving mutants and writes instructions to add or tighten assertions after code changes. The related work notes that prior approaches "generate weak assertions so the updated test cases can be successfully executed". This repairs weak tests. It does not block a weakening edit. — [arXiv 2605.19265](https://arxiv.org/pdf/2605.19265)
- **SWE-ABS (arXiv 2603.00520, 2026).** It uses equivalent mutants of gold patches to strengthen benchmark tests and expose inflated success rates. This is a benchmark audit, not a per-edit gate. — [arXiv 2603.00520](https://arxiv.org/pdf/2603.00520)
- **Consort (2026)** relies on "immutable tests". Weakening is prevented by locking, not detected by mutation comparison. — [arXiv 2609.09671](https://arxiv.org/abs/2609.09671)
- **Hora & Robbes, "Are Coding Agents Generating Over-Mocked Tests?", MSR 2026.** 36% of agent commits add mocks vs 26% of non-agent commits. This is measurement only and is related to test weakening, which it does not detect. — [arXiv 2602.00409](https://arxiv.org/abs/2602.00409)

### Inferences
- todd's green→green test-edit rule, "killed(old tests) ⊆ killed(new tests)", is the monotonicity check that the regression-mutation machinery makes cheap. I found no paper that states it as an acceptance criterion for test refactoring or test edits. It is the strongest novelty candidate among todd's parts.
- There is a nearby idea I did not verify: test-refactoring correctness checks that compare mutation scores before and after a refactoring of test code. I know of no specific paper. Treat this as a gap, not a finding.

### Gaps
- I did not find or verify any "test refactoring preserves mutation score" study (e.g., in the test-smell refactoring literature). A targeted search ("test refactoring" + "mutation score" + "behaviour preservation") is the next step.
- I did not verify Pinto et al., "Understanding myths and realities of test-suite evolution" (FSE 2012), for any mutation-based treatment of test deletion.

## Q4: LLM/agent TDD research 2023–2026: does any gate the agent with mutation testing per step?

### Takeaway
No. LLM TDD papers either give tests to the model up front (Mathews & Nagappan, TGen), use mutation score as an evaluation metric (TDD-Agent, TDAD-spec, Böckeler), or use mutants to *generate* tests (Meta ACH, MuTAP, adversarial test-vs-mutant agents). None runs mutation analysis on an agent's production edit and rejects the edit.

### Cited Findings
- **Mathews & Nagappan, "Test-Driven Development for Code Generation" (arXiv 2402.13521, Feb/Jun 2024; ASE 2024 as "Test-Driven Development and LLM-based Code Generation").** The TGen framework: giving GPT-4 or Llama 3 the tests together with the problem consistently raises success on MBPP and HumanEval. It has no step gating and no mutation testing. — [arXiv](https://arxiv.org/abs/2402.13521v2); [ASE 2024](https://conf.researchr.org/details/ase-2024/ase-2024-research/127/Test-Driven-Development-and-LLM-based-Code-Generation)
- **TDD-Agent: Test-Driven Reasoning for Code Generation (arXiv 2608.16742, 2026).** It evaluates generated tests with MutPy (20 mutants per problem of the *ground-truth* implementation). Mutation is an evaluation metric only. — [arXiv 2608.16742](https://arxiv.org/pdf/2608.16742)
- **Test-Driven AI Agent Definition (TDAD-spec, arXiv 2603.08806).** It reports mutation scores (86–100%) as a metric for compiled agents, plus a hidden-test split against specification gaming. Not a per-edit gate. — [arXiv 2603.08806](https://arxiv.org/html/2603.08806v1)
- **Meta ACH, "Mutation-Guided LLM-based Test Generation at Meta" (arXiv 2501.12862, 2025).** Mutants guide test generation, and an LLM-as-judge acts as the equivalent-mutant detector. This is the inverse direction: tests are generated to kill mutants. — [arXiv 2501.12862](https://arxiv.org/pdf/2501.12862)
- **MuTAP / mutation-guided LLM test generation; "Test vs Mutant" adversarial agents (arXiv 2602.08146).** Surviving mutants are fed back to improve tests. — [arXiv 2602.08146](https://arxiv.org/html/2602.08146); [arXiv 2506.02954](https://arxiv.org/pdf/2506.02954)
- **"TDD Governance for Multi-Agent Code Generation" (2026)** gates on a failing test, but enforces minimality through prompts. No mutation testing. — [arXiv 2604.26615](https://arxiv.org/html/2604.26615v1)

### Inferences
- On the agent side, mutation testing is now commonly used as a *metric* or *test generator*. The "mutation as admissibility check on an implementation step" direction has not appeared in the arXiv literature I could find, as of Oct 2026.

### Gaps
- TDD-Bench (Ahmed et al., a test-*generation* benchmark) was not re-fetched in this round. It is about generating fail-to-pass tests, not gating, so it is unlikely to change the conclusion.
- Practitioner tools with mutation gates (red-green-mode, agent-guard) are covered in the earlier report and are not academic.

## Q5: Does any work combine everything (per-edit gating + mutation-based over-implementation + mutation-based test-weakening)?

### Takeaway
I found none. After 15 query families across arXiv, ACM, IEEE, Springer and university repositories, no paper, thesis or research prototype does even two of the three mutation-related parts together with real-time per-edit gating. The claim "no one tried that before" holds for the *combination* as far as this search reached. Each part has clear precedents, though, and todd should cite them rather than claim each piece as new.

### Cited Findings
Closest work per part:

| todd part | Closest academic work | What it covers | What it lacks |
|---|---|---|---|
| Per-edit blocking of TDD violations | TDD-Guide (2008, prior report); Hasanli et al. 2026 ([arXiv 2604.26615](https://arxiv.org/html/2604.26615v1)); Consort 2026 ([arXiv 2609.09671](https://arxiv.org/abs/2609.09671)) | phase gating on a failing test; test lock | no mutation; no assertion-vs-error red (Hasanli); minimality only through prompts |
| Mutation inside the TDD cycle | Roman & Mnich 2020 ([Springer](https://link.springer.com/article/10.1007/s11219-020-09534-x)) | human practice, mutants drive extra tests | no tool, no blocking, no minimality reading |
| Over-implementation = surviving mutants on changed prod lines | Pseudo-tested methods ([arXiv 1611.07163](https://arxiv.org/abs/1611.07163)); commit-aware mutation ([Lero](https://lero.ie/node/7353)) | untested-but-executed code; mutants scoped to a change | post-hoc, not tied to a red→green step, no gate |
| Test-weakening = loss of killed mutants between test versions | Regression Mutation Testing ([ISSTA 2012](https://userweb.cs.txstate.edu/~rp31/papersSSE/regrMuteTest.pdf)); MuMuTestUp ([arXiv 2605.19265](https://arxiv.org/pdf/2605.19265)) | mutant results across versions; mutants strengthen updated tests | goal is speed or repair; no "must not lose kills" verdict |
| Agent over-implementation as a real problem | Böckeler ([martinfowler.com](https://martinfowler.com/articles/exploring-gen-ai/tdd-in-the-agent-loop.html)) | agents implement ahead of the test; prompts don't stop it | practitioner experiment, prompt-only, mutation only as metric |

### Inferences
- The defensible novelty statement: *"Using mutation analysis as an online admissibility check on individual TDD transitions: survivors on the changed production lines reject a red→green step as over-implemented, and loss of previously killed mutants rejects a green→green test edit as weakening. To our knowledge this has not been proposed."* Back it with the citations above as the closest work.
- The formal-methods parallels in prior-art-2.md (vacuity checking, mutation-based coverage in model checking) remain the closest *conceptual* precedent. The academic SE literature has the ingredients (pseudo-tested methods, commit-relevant mutants, regression mutation testing) but never assembles them into a TDD gate.

### Gaps
- Not searched: XP/Agile conference proceedings directly (e.g., XP 2005–2015 workshops), the Mutation workshop proceedings index, and Google Scholar forward citations of Roman & Mnich and Niedermayr 2016. A forward-citation pass on those two papers is the most likely way to disprove the novelty claim.
- Paywalled full texts (Roman & Mnich, Madeyski 2010) were not read. Their summaries do not suggest gating.
