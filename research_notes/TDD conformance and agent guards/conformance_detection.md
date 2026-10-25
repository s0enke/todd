# Academic prior art: detecting TDD process conformance from developer activity

Scope: how research tools (Zorro, Besouro, TDD-Guide, TDDViz, Wege, GitHub mining) detected and classified TDD conformance, the exact rules, how accurate they were, what they got wrong, and which of them enforce rather than only measure. Written for todd (deterministic TDD enforcement for AI agents; see research/00-decisions.md Q7, Q10, Q13, Q14, Q24).

Primary-source note: the Besouro/Zorro Jess rule files were read directly from GitHub (`brunopedroso/besouro`, last commit 2014-03-09). The Pedroso 2011 thesis, Mishali 2008 (TDD-Guide), and Fucci 2014 PDFs were downloaded and text-extracted. The Kou/Johnson/Erdogmus 2010 Zorro journal paper and Kou's 2007 dissertation were behind a paywall or Cloudflare. Their numbers come from abstracts and from secondary citations (Fucci 2014, Pedroso 2011).

## 1. Zorro (Kou, Johnson, Erdogmus; Hackystat): events, episode splitting, classification rules, accuracy

### Takeaway
Zorro splits the IDE event stream into **episodes bounded by fully green test runs**. A Jess rule engine then classifies each episode by the order of events (test creation, compile error, failing test, production edit) plus static metrics (method, statement and assertion deltas, byte size). Conformance is the **share of time spent in conformant episodes**. Validated accuracy was 89% (university pilot) and 85% (industry), measured against video and developer review.

### Cited findings
- Publications: Kou & Johnson, "Automated Recognition of Low-Level Process: A Pilot Validation Study of Zorro for Test-Driven Development", *Software Process Change* (SPW/ProSim) **2006**. It reports Zorro recognized test-driven design episodes correctly "89% of the time" — [Springer Professional](https://www.springerprofessional.de/en/automated-recognition-of-low-level-process-a-pilot-validation-st/1196820); [dblp](https://dblp1.uni-trier.de/rec/conf/ispw/KouJ06.html)
- Journal version: Kou, Johnson, Erdogmus, "Operational definition and automated inference of test-driven development with Zorro", *Automated Software Engineering* 17 (published online 2009, issue 2010). Its framing: differing interpretations of TDD, and no way to check compliance, may explain mixed TDD study results — [DOI](https://doi.org/10.1007/s10515-009-0058-8); [datalearner listing](https://datalearner.com:8443/academic/journal-papers/0928-8910/volumes-and-issues/17/paper-detail/15283)
- Origin: a UH tech report (Kou 2005, "Studying Micro-Processes in Software Development Stream", ICS2005-07-02). It describes the parent framework SDSA (Software Development Stream Analysis): the stream is split into episodes by **tokenizers**, and a **rule engine** then classifies them — [UH ScholarSpace](https://scholarspace.manoa.hawaii.edu/items/7a154a21-c76d-4aac-90ef-d8853f582293/full). Kou's 2007 PhD dissertation is "Automated Inference of Software Development Behaviors: Design, Implementation and Validation of Zorro for TDD" (title only; full text not retrieved) — [search result summary / mathgenealogy](https://www.mathgenealogy.com/id.php?id=151449)
- Events and categories as summarised by Fucci et al. **2014**: Zorro uses heuristics to identify **22 event types** (e.g. adding a class, compiling, running the suite) grouped into **8 coarse classes**. Each episode sequence is marked TDD-compliant or not by a rule-based system. Validation compared the automated result with manual analysis of **video recordings**: **89%** of episodes correct in the first (university) run and **85%** in the second (industrial) run — [Fucci, Turhan, Oivo, ESEM 2014, PDF](https://bura.brunel.ac.uk/bitstream/2438/14622/1/FullText.pdf)
- Episode boundary: "every time the programmer runs the test suite and it fully passes, the activity sequence is 'broken' into an episode". An episode is therefore the sequence of activities between two fully green test runs. Rules run on the **Jess** engine and use event order plus IDE metrics (lines changed, method count, statement count, etc.) — [Pedroso 2011 thesis §3.4, PDF](https://repositorio.unb.br/bitstream/10482/9855/1/2011_BrunoSouzaCostaPedroso.pdf)
- Zorro's 8 episode categories (Pedroso, Table 3.1) — [Pedroso 2011](https://repositorio.unb.br/bitstream/10482/9855/1/2011_BrunoSouzaCostaPedroso.pdf):
  - **test-first**: a test is written, then the functionality, with or without failing test runs in between
  - **test-last**: production code first, then its test
  - **refactoring**: test or production code is modified without adding tests or assertions, and the tests stay green
  - **test-addition**: a test is added that passes immediately, with no code change
  - **regression**: the suite is run with no code change
  - **production**: production code gains functionality with no test written first
  - **long**: a very long episode with no test runs
  - **unknown**: none of the above
- Validation design: (a) a pilot in which the researcher classified episodes manually; (b) a student case study in which programmers reviewed their own episodes after the task; (c) screen recordings used to re-classify episodes. "Programmers agreed with the classifications in 89% of the episodes" — [Pedroso 2011 §3.4](https://repositorio.unb.br/bitstream/10482/9855/1/2011_BrunoSouzaCostaPedroso.pdf)
- **Exact Zorro classifier rules** (Jess, `EpisodeClassifier.clp`, authored by Hongbing Kou, svn id dated 2005-11-10, shipped in Besouro). Building blocks:
  - `there-is-test-creation`: a test class or method was ADDed, or a test edit has `assertionChange > 0`, in a file that later had a passing UnitTestAction
  - `test-compilation-error-then-production`: a compile error in the test file is followed by a production edit in another file, and then the test passes
  - `unittest-then-production`: a failing unit test is followed by a production edit, and then the same test passes

  Test-first comes in 4 types. Type 1 is test creation, then compile error then production, then failing test then production. Type 2 has no failure. Type 3 has no compile error. Type 4 is test creation followed by a production edit, with neither a compile error nor a failure. Refactoring types:
  - 1A: test edit only, no test creation
  - 1B: IDE refactor action on test only
  - 2A: production edit with `methodChange < 0` or `statementChange <= 0`, no test edit
  - 2B: IDE refactor on production
  - 3: production and test edits, no test creation

  Test-last: a production edit precedes test creation. Test-addition: test creation with no production edit, passing at once (type 1) or failing then passing (type 2). Regression: no edits, all-green (type 1), or a preceding failure or compile error (type 2). Production types:
  - 1: `methodChange = 0`, `statementChange > 0` (the source comments "likely to be a refactoring but we classify it as production")
  - 2: `methodChange > 0`, `byteChange <= 100`
  - 3: `methodChange > 0`, `byteChange > 100`

  — [besouro/EpisodeClassifier.clp on GitHub](https://github.com/brunopedroso/besouro/tree/master/src/besouro/classification/besouro); [repo](https://github.com/brunopedroso/besouro)
- **Zorro conformance ("one-way/two-way" context heuristic)**:
  - test-first is always conformant; test-last and long are never conformant
  - refactoring, test-addition, regression and production subtypes 1 and 2 are conformant **only if they are adjacent to a conformant episode** (`OneWayTDDHeuristicAlgorithm.clp`: index i+1 follows a conformant episode i). This propagates recursively
  - Conformance = **% of time** spent in conformant episodes

  — [zorro/OneWayTDDHeuristicAlgorithm.clp](https://github.com/brunopedroso/besouro/tree/master/src/besouro/classification/zorro); [Pedroso 2011 §3.4, §4.1](https://repositorio.unb.br/bitstream/10482/9855/1/2011_BrunoSouzaCostaPedroso.pdf)
- Zorro's limitations as reported by its authors (cited in Pedroso): **test runs while other code has compile errors** (Eclipse allows this) confuse the classifier. Small refactorings at the end of a test-first cycle where the developer **doesn't re-run tests** are also mis-recognised — [Pedroso 2011 §5.2.4](https://repositorio.unb.br/bitstream/10482/9855/1/2011_BrunoSouzaCostaPedroso.pdf)
- Kou's work cites Wege's version-history approach as limited "since programmers don't commit at the necessary granularity" — [Pedroso 2011 §4.2](https://repositorio.unb.br/bitstream/10482/9855/1/2011_BrunoSouzaCostaPedroso.pdf)

### Inferences
- Zorro's core unit — **an episode ends at each all-green run, and it is classified by the order of events since the previous green** — maps directly onto todd's stateless f(before, after) model. The test-first chain "test creation → compile error or failing test → production edit → green" is the same shape as todd's red → green. The difference: Zorro counted a compile error as a valid "red", and todd Q13 deliberately does not.
- Zorro's metrics are pure static deltas (method count, statement count, assertion count, bytes). todd's R4 ("tests never lose assertions") and Q7 ("max 1 assertion") use the same assertion-delta signal, with known pitfalls (see §5).

### Gaps
- Full text of the 2010 ASE journal paper and the 2007 dissertation not retrieved (paywall / Cloudflare). Exact video-validation sample sizes and the per-category confusion matrix are unconfirmed.
- The "22 events / 8 classes" figure comes from Fucci 2014's summary, not the primary paper.

## 2. Besouro (Pedroso 2011; Becker, Pedroso, Pimenta, Jacobi): rules, metric, differences from Zorro, false positives/negatives

### Takeaway
Besouro is Zorro repackaged as a standalone Eclipse plugin with the same events, metrics and classifier. The change is in conformance: it **drops Zorro's context-adjacency heuristic** (refactoring, test-addition and regression are always conformant; production is never conformant). It keeps all ambiguous classifications instead of picking the first. It records every step in a local git repo. Its study found **16% of episodes ambiguous** (estimated ~8% error), mostly **production vs refactoring**. Before/after **coverage delta** separated those two correctly in 90% of 50 cases.

### Cited findings
- Thesis: Bruno de Souza Costa Pedroso, "Besouro: Aprimorando a Aferição Automática da Conformidade das Atividades de Desenvolvimento com TDD", MSc, Universidade de Brasília, **2011**; supervisor Ricardo Pezzuol Jacobi, co-supervisor Marcelo Pimenta. The abstract says one of two proposed rule improvements could make the system ~8% more precise — [Pedroso 2011](https://repositorio.unb.br/bitstream/10482/9855/1/2011_BrunoSouzaCostaPedroso.pdf). The later journal paper, Becker, Pedroso, Pimenta, Jacobi, "Besouro: A framework for exploring compliance rules in automatic TDD behavior assessment" (IST 2015), was **not retrieved**; it is attributed only via citing work — [Fucci et al. 2016 thesis-style citation in Brunel repo](https://bura.brunel.ac.uk/bitstream/2438/14828/3/Fulltext.pdf)
- Events captured are the same as Zorro's: file open/close, file edits, Java structure changes (adding or removing methods, classes, fields), **compile errors**, and **test runs**. Dropped from Zorro: edits to non-source files, editor switches, VCS commits, debug launches. Metrics: file name and size in bytes, class name, test-vs-production class (by class or method name or annotations), method count, test-method count, **assertion count**, statement count — [Pedroso 2011 §4.2](https://repositorio.unb.br/bitstream/10482/9855/1/2011_BrunoSouzaCostaPedroso.pdf)
- Besouro conformance rules (`BesouroTDDConformance.clp`, authors Kou & Pedroso). Conformant: test-first ("Tests were written before production code"), refactoring ("Changed design without changing behaviour"), test-addition, regression. Not conformant: test-last, production, unknown — [besouro/BesouroTDDConformance.clp](https://github.com/brunopedroso/besouro/tree/master/src/besouro/classification/besouro)
- Rationale against Zorro's context heuristic: in Pedroso's Figure 4.1 example (equal-length episodes), Zorro yields 20% conformance where Besouro's reading gives 80%. Zorro's heuristic aims to tell test-first from test-last, while Besouro measures conformance to one technique — [Pedroso 2011 §4.1](https://repositorio.unb.br/bitstream/10482/9855/1/2011_BrunoSouzaCostaPedroso.pdf)
- Besouro persists every episode's code to a local **git repo via JGit**, enabling post-hoc analyses such as coverage diffs — [Pedroso 2011 §4.2](https://repositorio.unb.br/bitstream/10482/9855/1/2011_BrunoSouzaCostaPedroso.pdf)
- Validation:
  - Phase 1: the author ran 10 katas (153 episodes, ~3.5 h) and recorded **27 disagreements**
  - Phase 2: a pilot with 10 coding-dojo TDD practitioners; 12 katas, **211 episodes**, ~10.5 h; **36 active disagreements**, which is ~22% of 164 analysed episodes
  - Developers flagged disagreements live in an Eclipse view. A third "random" classification was shown to avoid priming them

  — [Pedroso 2011 §5.1–5.2](https://repositorio.unb.br/bitstream/10482/9855/1/2011_BrunoSouzaCostaPedroso.pdf)
- Result on the conformance re-interpretation: **not statistically conclusive**. The two systems disagreed on only 19 of 118 context-sensitive episodes, and 15 of those were production. All 13 production episodes were judged non-conformant by programmers — [Pedroso 2011 §5.2.1](https://repositorio.unb.br/bitstream/10482/9855/1/2011_BrunoSouzaCostaPedroso.pdf)
- Ambiguity (the source of the "~8%" claim): **69% of 211 episodes received more than one classification**. In **35 (16%)** of them the categories differed, and Zorro silently took the first. Assuming 50/50 luck, the expected error is about **8%**. Breakdown of the ambiguous episodes:
  - 22 production vs refactoring (10% of all episodes)
  - 9 test-first vs test-last
  - 3 refactoring vs regression
  - 1 test-first vs production

  Ambiguity grows with episode length: one ~30-min first episode produced **9270 classifications** — [Pedroso 2011 §5.2.2](https://repositorio.unb.br/bitstream/10482/9855/1/2011_BrunoSouzaCostaPedroso.pdf)
- **Coverage delta as a production/refactoring discriminator**: 50 episodes were re-labelled from programmer corrections and the researcher's diff review. In **45/50 (90%)** of them, refactorings kept or raised coverage and productions lowered it. Mean block coverage change was +0.23% (SD 3.7%) for refactoring and −12.5% (SD 10.5%) for production. Done post hoc with EMMA on git snapshots — [Pedroso 2011 §5.2.3](https://repositorio.unb.br/bitstream/10482/9855/1/2011_BrunoSouzaCostaPedroso.pdf)
- In the Fucci et al. "dissection" study (see §4), Besouro's categories are given as: test-first (test creation → compile error or failure → code edit → pass), test-last, test-addition, production (code edit increasing methods or statements → pass), refactoring (test edit with ±100-byte size change, or code edit decreasing methods or statements → pass, or both test and code edits → pass), and unknown. A cycle is "delimited by the successful execution of a regression test suite (the green bar in JUnit)". The paper reports **no accuracy figure** of its own — [Fucci et al., arXiv 1611.05994 / TSE 2017](https://ar5iv.arxiv.org/html/1611.05994)
- Fucci, Turhan, Oivo **2014** define CONF = #TDD-conformant episodes / #episodes × 100 (episode count, *not* time). They state that Besouro "is able to recognize process conformance to TDD up to 97% of the cases". The 97% figure has no supporting citation in the extracted text and conflicts with Zorro's 85–89% validation and Pedroso's ~22% disagreement rate — [Fucci 2014 PDF](https://bura.brunel.ac.uk/bitstream/2438/14622/1/FullText.pdf)

### Inferences
- The single biggest error source in event-order classification is **production vs refactoring**, because both are prod-only edits followed by green. Pedroso's fix (coverage delta between snapshots) is a weaker cousin of todd's mutation-based R3 green gate and Q14 "scaffold = zero mutants". This is published evidence that a semantic check beats static method/statement counts for this distinction.
- Rule engines that emit multiple matches and pick one arbitrarily are a determinism hazard. todd should make its classification a total, ordered function with exactly one verdict per transition.

### Gaps
- The Becker et al. 2015 IST paper was not read, so it is unknown whether its rules or validation differ from the 2011 thesis.
- No independent accuracy study of Besouro against video was found. The "97%" claim is unverified.

## 3. Other tools: Hackystat/TestFirstGauge, TDD-Guide, Wege, TDDViz, GitHub mining, newer work

### Takeaway
Before Zorro, tools measured TDD with ratios and timings (TestFirstGauge, Madeyski's active/passive time). Wege (2004) mined version history. TDD-Guide (2008) could **enforce**. TDDViz (2016) inferred red/green/refactor phases from code + test changes with F = 87% on 2601 cyber-dojo sessions. Borle et al. (2017/18) classified GitHub repos by test-vs-source commit order. No 2018–2026 IDE-log conformance detector of Zorro/Besouro's depth was found.

### Cited findings
- **Wang & Erdogmus** (2004) built a tool that mines Hackystat data for TDD-typical patterns: test-LOC to production-LOC ratio, testing vs production effort, timestamps. **Madeyski & Szała** inferred conformance from the passive/active time ratio of development events — [Fucci 2014 §2.2](https://bura.brunel.ac.uk/bitstream/2438/14622/1/FullText.pdf). (The name "TestFirstGauge" for Wang & Erdogmus's tool was not confirmed in any retrieved source.)
- **Wege** (2004, Univ. Tübingen dissertation, "Automated support for process assessment in TDD") analysed past source changes from the repository to reveal TDD process violations. He proposed **process compliance indices** to focus manual assessment — [Tübingen repository](https://publikationen.uni-tuebingen.de/xmlui/handle/10900/48651)
- **Müller & Höfer**: stored every code version, computed diffs, and applied **first-order predicates** to detect violations of "only write production code to fix a failing test". They instrumented code to find which tests cover which methods, and stressed that refactoring vs untested production change is the hard distinction — [Pedroso 2011 §3.3](https://repositorio.unb.br/bitstream/10482/9855/1/2011_BrunoSouzaCostaPedroso.pdf)
- **TDD-Guide** (Mishali, Dubinsky, Katz, XP **2008**; Eclipse + AspectJ, rule-based "AOPS" framework). Rules are of kind *on-track* (positive feedback) or *deviation* (can force the developer back or warn). Core rule `NeverWriteCodeWithoutFailingTest`: triggered on codeCreation or codeModification when `numOfFailingTests == 0 && numOfBrokenTests == 0`, where "broken" means the test doesn't compile. Other rules: `ChallengeExistingCode`, `HaveOneActiveTest`, `MakeExistingCodePass` — [Mishali et al. 2008 PDF](https://csaws.cs.technion.ac.il/~omishali/material/xp08.pdf)
- **CI/test history**: mhagger/git-test runs tests on every commit and records pass/fail as git notes. This is a building block, not a TDD classifier — [GitHub](https://github.com/mhagger/git-test)
- **TDDViz** (Hilton, Nelson, McDonald, McDonald, Metoyer, Dig; XP **2016**, LNBIP): "a novel automatic inferencer that identifies the phases that make up the TDD process solely based on code and test changes". Evaluated on **2601 TDD sessions**, it reached **F-measure 87%**; a controlled experiment had 35 participants — [OpenAlex abstract](https://api.openalex.org/works/doi:10.1007/978-3-319-33515-5_5); [Springer](https://link.springer.com/chapter/10.1007%2F978-3-319-33515-5_5). The sessions came from cyber-dojo (per search summary; not confirmed from full text). cyber-dojo labels each test run red/amber/green, where amber = does not compile/run — [Jon Jagger slides](https://www.slideshare.net/JonJagger/atlantec-tdd-lessons)
- **Borle et al.** (EMSE **2017/2018**; ICSE 2018 journal-first): used Boa on **256,572** Java GitHub repos (Sept 2015 snapshot). **9,537** were classified as using TDD on a "TDD spectrum", based on testing-framework imports and the order and relation of test vs source files in commits. They found "very few significant differences" vs controls — [ICSE 2018 page](https://conf.researchr.org/details/icse-2018/icse-2018-Journal-first-papers/10/Analyzing-The-Effects-of-Test-Driven-Development-In-GitHub); [PeerJ preprint](https://peerj.com/preprints/1920v2); [NWIT summary](https://neverworkintheory.org/2021/09/16/analyzing-the-effects-of-tdd-in-github.html)
- **Newer agent-related work**: TDAD (arXiv 2603.17973, **2026**) reports that adding TDD *procedural instructions* alone to AI coding agents increased regressions, while supplying targeted test context helped. It is about prompting, not conformance detection — [arXiv](https://arxiv.org/abs/2603.17973). Mathews & Nagappan (arXiv 2402.13521, 2024) study TDD-style test-provided code generation — [arXiv](https://arxiv.org/pdf/2402.13521)
- Other examples:
  - Romano et al. (ethnographically-informed study, **2016/2017**) observed that developers build a mental model of the code first and then write tests, write "quick-and-dirty" production code to pass tests, and skip refactoring — [search summary / Brunel](https://bura.brunel.ac.uk/bitstream/2438/14621/1/FullText.pdf)
  - Baldassarre et al., JSS **2021**: a 6-month retainment cohort, n=30 — [arXiv 2105.03312](https://arxiv.org/abs/2105.03312)

### Inferences
- TDDViz shows that phases can be inferred from code and test **snapshots plus test outcomes** alone, without IDE event hooks, at roughly Zorro-level accuracy. This supports todd's harness-agnostic, snapshot-based design (Q24/Q25).
- No deterministic, snapshot-based TDD *gate* with published accuracy exists in the academic literature found. todd's niche (enforcement + mutation semantics) appears unoccupied academically.

### Gaps
- No full text was retrieved for TDDViz, so its exact phase rules and its handling of amber (compile errors) are unknown.
- No 2018–2026 paper on "TDD process mining" from IDE logs was found in the searches (limited search budget). Absence of evidence, not evidence of absence.
- No source confirmed a "TDD-Dashboard" or "Jester-like" conformance tool. Jester is a mutation tool, not a conformance detector.

## 4. Fucci et al. "A dissection of the TDD process" and related replications: what actually matters

### Takeaway
On 82 task-level data points from 39 professionals, **granularity (short cycles) and uniformity (steady cycles)** were associated with better quality and productivity. **Sequencing (test-first share) had no important effect**, and the refactoring share was *negatively* associated. Related replications found weak or no conformance→outcome links.

### Cited findings
- Fucci, Erdogmus, Turhan, Oivo, Juristo, "A Dissection of the Test-Driven Development Process: Does It Really Matter to Test-First or to Test-Last?", IEEE TSE (2016 online / **2017**), ICSE'17 journal-first. Data were collected with Besouro in Eclipse — [arXiv 1611.05994](https://arxiv.org/pdf/1611.05994); [ar5iv HTML](https://ar5iv.arxiv.org/html/1611.05994)
- Metrics, computed over Besouro cycles:
  - GRA = median cycle duration in minutes
  - UNI = median absolute deviation of cycle durations from GRA
  - SEQ = % test-first cycles
  - REF = % refactoring cycles

  The paper notes SEQ "does not capture the full nature of TDD" — [ar5iv](https://ar5iv.arxiv.org/html/1611.05994)
- Data: 99 data points, 82 after cleaning; 39 professionals at 2 companies; 3 tasks — [ar5iv](https://ar5iv.arxiv.org/html/1611.05994)
- Final regression models (SEQ and its interactions were dropped from both):
  - QLTY: GRA β=−.34 (p=.04), UNI β=−.43 (p=.09), REF β=−.25 (p=.03); adj. R²=.12
  - PROD: GRA β=−.003 (p=.11), UNI β=−.003 (p=.08), REF β=−.003 (p=.02); adj. R²=.10

  Negative β on GRA/UNI means shorter, steadier cycles are better. Note the PROD table reports F(2,78) despite listing 3 predictors (an internal inconsistency) — [ar5iv](https://ar5iv.arxiv.org/html/1611.05994)
- Stated tool and measurement limits: REF "may not reliably measure the construct" because it cannot tell useful refactoring from **floss refactoring**, which mixes in new production code. "Pure refactoring cycles are difficult to detect accurately **without before-and-after code coverage comparison**", which Besouro did not do — [ar5iv](https://ar5iv.arxiv.org/html/1611.05994)
- Interpretation: the benefits may come from fine-grained, steady steps (focus/flow) rather than from test-first ordering itself — [Morning Paper summary](https://blog.acolyer.org/2017/06/13/a-dissection-of-the-test-driven-development-process-does-it-really-matter-to-test-first-or-test-last/); [arXiv](https://arxiv.org/pdf/1611.05994)
- Fucci, Turhan, Oivo, "Impact of process conformance on the effects of TDD", ESEM **2014**: n=22 students, Bowling kata. Neither quality (p=.21), productivity (p=.80), number of tests (p=.39) nor coverage (p=.09) could be regressed from Besouro conformance. Uses an 85% cut-off for high vs low conformance — [PDF](https://bura.brunel.ac.uk/bitstream/2438/14622/1/FullText.pdf)
- Fucci & Turhan's close external replication of Erdogmus et al.: they "observed a correlation between process conformance and quality, but not productivity" — [Brunel repository, thesis citing it](https://bura.brunel.ac.uk/handle/2438/14828)
- Fucci et al., "An External Replication on the Effects of TDD Using a Multi-site Blind Analysis Approach", ESEM **2016** (Best Paper): 21 graduate students, crossover design. No significant TDD vs test-last difference in testing effort (p=.27), quality (p=.82) or productivity (p=.83); there was an order effect — [Brunel handle](https://bura.brunel.ac.uk/handle/2438/13448); [NWIT](https://neverworkintheory.org/2016/10/05/test-driven-development.html)

### Inferences
- For todd, the evidence says that **small, uniform steps** matter more than proving strict test-first order. todd's Q7 (1 test, 1 assertion per red) and its micro-step refactor rules (Q10, Q31) enforce granularity directly, which is the dimension the evidence favours. Logging cycle duration (Q29 JSONL) would let todd report GRA/UNI-style metrics cheaply.
- The REF finding is confounded by floss refactoring that Besouro could not detect. todd's separation of prod-refactor and test-refactor with tests frozen (Q10), plus mutation checks, is exactly the instrument these authors said was missing.

### Gaps
- The dissection's participants were professionals but the tasks were artificial, and the results are correlational (n=82).

## 5. What these tools got wrong: ambiguous episodes, refactoring detection, test-run timing, compile errors vs assertion failures

### Takeaway
The recurring failure modes are:
- arbitrary resolution of multiple rule matches
- production/refactoring confusion based on static size counts
- treating a **partial or single-test green run** as an episode boundary
- **compile errors counted as "red"**
- assertion counting defeated by helper methods
- tiny edits ignored by size thresholds
- commented-out or disabled tests making a red go "green"

### Cited findings
- **Multiple and arbitrary classifications**: 69% of episodes matched more than one rule, 16% with different categories; Zorro picked the first. Longer episodes produced more ambiguity — [Pedroso 2011 §5.2.2](https://repositorio.unb.br/bitstream/10482/9855/1/2011_BrunoSouzaCostaPedroso.pdf)
- **Production vs refactoring**: the most frequent ambiguity (10% of all episodes). The Production-1 rule's own source comment admits that `methodChange=0, statementChange>0` is "likely to be a refactoring but we classify it as production" — [Pedroso 2011](https://repositorio.unb.br/bitstream/10482/9855/1/2011_BrunoSouzaCostaPedroso.pdf); [EpisodeClassifier.clp](https://github.com/brunopedroso/besouro/tree/master/src/besouro/classification/besouro)
- **Running a single test**: Eclipse/JUnit let you run one test method. A green result splits an episode even while other tests are still red. This invalidated 2 production episodes; the proposed fix is to count tests so that only a full-suite 100% pass ends an episode — [Pedroso 2011 §5.2.4](https://repositorio.unb.br/bitstream/10482/9855/1/2011_BrunoSouzaCostaPedroso.pdf)
- **Commenting out a red test** to refactor first (a common evolutionary-design move) made the suite green. The episode was then mis-classified as test-edit + pass, instead of refactoring — [Pedroso 2011 §5.2.4](https://repositorio.unb.br/bitstream/10482/9855/1/2011_BrunoSouzaCostaPedroso.pdf)
- **Extracted assertion helpers**: rules use a static assertion-count delta. Moving assertions into a reused helper method miscounts, so a dynamic (instrumented) measure is needed — [Pedroso 2011 §5.2.4](https://repositorio.unb.br/bitstream/10482/9855/1/2011_BrunoSouzaCostaPedroso.pdf)
- **Insignificant-change threshold**: Zorro ignores very small edits. A one-character operator fix that flips several tests, or a one-line refactor, gets dropped, and the episode is classified as regression. The suggested fix: compare compiled output (or git) instead of a size threshold — [Pedroso 2011 §5.2.4](https://repositorio.unb.br/bitstream/10482/9855/1/2011_BrunoSouzaCostaPedroso.pdf)
- **Compile errors as red**:
  - Zorro/Besouro test-first types 1 and 2 accept a **test compilation error → production edit** as the red step (`TestCompilationError-then-Production`). Type 4 accepts test creation → production edit with no observed failure at all
  - Regression-2 lumps "failing tests **or** compilation error" together
  - Test runs alongside unrelated compile errors confuse the classifier

  — [EpisodeClassifier.clp](https://github.com/brunopedroso/besouro/tree/master/src/besouro/classification/besouro); [Pedroso 2011 §5.2.4](https://repositorio.unb.br/bitstream/10482/9855/1/2011_BrunoSouzaCostaPedroso.pdf)
- **TDD-Guide on compile errors**: v1 allowed moving to code when a test was merely *broken* (not compiling), assuming the developer would add the missing declaration and re-run. Participants instead kept coding without running JUnit. v2 therefore **required a test execution before each move to code**, and added a warning that "the JUnit bar is red due to a compilation error and not because of a failing test". Even then, developers usually did not re-run after creating declarations and "continued to code in that state, without knowing for sure that the test fails" — [Mishali et al. 2008 §3.1, §4](https://csaws.cs.technion.ac.il/~omishali/material/xp08.pdf)
- **TDD-Guide on multiple failing tests**: `HaveOneActiveTest` false-positived when a code change to fix one failing test broke others. The authors proposed flagging only when coding *starts* with several failing tests — [Mishali et al. 2008 §4](https://csaws.cs.technion.ac.il/~omishali/material/xp08.pdf)
- **TDD-Guide on refactoring**: two cases of "Code – DeviationMessage – Code" (coding with no failing test) "can be also explained as a refactoring activity". The no-failing-test rule cannot tell refactoring from untested change — [Mishali et al. 2008 §3.2.1](https://csaws.cs.technion.ac.il/~omishali/material/xp08.pdf)
- **Timing**: TDD-Guide logs showed tests written for >10 min before any code, and first green after 15 min. The authors planned "timing alerts" — [Mishali et al. 2008 §4](https://csaws.cs.technion.ac.il/~omishali/material/xp08.pdf). Besouro saw first episodes 2–6× longer than average (up to ~31 min) — [Pedroso 2011 §5.2.1](https://repositorio.unb.br/bitstream/10482/9855/1/2011_BrunoSouzaCostaPedroso.pdf)
- **Version-history granularity**: Kou judged Wege's commit-history approach limited because developers don't commit at micro-step granularity. Besouro answered this by auto-committing every step with JGit — [Pedroso 2011 §4.2](https://repositorio.unb.br/bitstream/10482/9855/1/2011_BrunoSouzaCostaPedroso.pdf)

### Inferences
- Each failure maps to a todd design choice:
  - Q13 (red = assertion failure only) fixes the compile-error-as-red weakness found in both Zorro and TDD-Guide.
  - todd running the tests itself (Q4/Q5) avoids the "single test run green" and "developer didn't re-run" problems.
  - R4 "no skip/only" addresses the "comment out the red test" trick. The same move by an agent should be caught by an assertion-count drop or a lost test, not only by skip markers. Test removal or commenting-out should be covered explicitly.
  - Mutation-based R3/Q14 replaces the static method/statement heuristics behind the 10% prod/refactor ambiguity. Coverage delta reached 90% (Pedroso), and mutation is strictly stronger.
- The assertion-helper miscount warns that Q7 "max 1 assertion" counted statically can be gamed or false-positive via helper functions. A dynamic count (assertions executed per test) or a documented rule for helpers is needed.
- The insignificant-change threshold bug argues against any size threshold in todd. Q27 "all mutants on changed lines, no sampling" is consistent with that.
- TDD-Guide's multi-failing-test false positive is relevant to R5 (max one outer red test). Collateral reds caused by a green-step edit should be judged by "the before tree had exactly one red", not by the count after the edit.

### Gaps
- No source quantified how often compile-error "reds" caused misclassification in Zorro/Besouro.

## 6. Enforcing (not just measuring) TDD

### Takeaway
Among academic tools, only TDD-Guide (2008) offered enforcement. It disabled the Eclipse "new class" wizard's Finish button when no failing test existed, but in the editor the same rule was **advisory and overridable**. Participants were split on whether coding should be blocked outright. TCR is the practitioner-side extreme: on test failure, revert.

### Cited findings
- TDD-Guide: "When deviations are detected, the tool can guide the developer to correct the deviation or even **strictly enforce TDD** by not allowing the developer to perform an operation deviating from the practice". Enforcement was implemented by disabling the 'Finish' button in the Java class wizard; "in editing mode the same rule is not mandatory and can be overridden" — [Mishali et al. 2008 §1, §2.1](https://csaws.cs.technion.ac.il/~omishali/material/xp08.pdf)
- User reaction (34 4th-year CS students; 12 group logs analysed):
  - 24/33 answering agreed or tended to agree that messages helped them develop test-first
  - "When a failing test does not exist, the AOPS system should always disallow any coding": 5 agree, 13 tend to agree, 13 tend to disagree, 3 disagree (split)
  - 18 agreed or tended to agree that they sometimes ignored a message
  - 4/12 logs started with code before a test and corrected course after the deviation message
  - 8 cases in 6 logs moved Test→Code without running JUnit

  — [Mishali et al. 2008 §3.2](https://csaws.cs.technion.ac.il/~omishali/material/xp08.pdf)
- Student suggestion: "An error should not always be created in order to go forward… an option to skip the obvious errors in the beginning" (scaffolding friction) — [Mishali et al. 2008 §3.2.2](https://csaws.cs.technion.ac.il/~omishali/material/xp08.pdf)
- TCR ("test && commit || revert"), proposed by Kent Beck in **2018**: on green, auto-commit; on red, auto-revert the working change — [Kent Beck, "test && commit || revert", Medium](https://medium.com/@kentbeck_7670/test-commit-revert-870bbd756864) (URL from prior knowledge; not fetched in this session)

### Inferences
- TDD-Guide's experience mirrors todd's choices:
  - Advisory rules were ignored by about half of users, which supports todd's hard deny and revert (Q8).
  - The "scaffolding friction" complaint matches the need for todd's Q14 scaffold allowance.
  - Its compile-error warning was ignored, which supports Q13's refusal to count compile errors as red.
- TCR's revert-on-red is the opposite polarity to todd's model, where red is *required* before a prod edit. todd's post-call auto-revert to the pre-call snapshot (Q8) is closer to "revert on rule violation" than to TCR's "revert on test failure".

### Gaps
- No academic study was found that measures *enforcement* (blocking) effects on TDD outcomes, as opposed to measurement or advice.
- No academic work was found on enforcing TDD on LLM agents specifically (only prompting studies such as TDAD).
