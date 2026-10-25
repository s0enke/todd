# Prior art: mutation testing as a gate on individual changes

Scope: who gates a single change (diff, commit, PR, edit) on mutation results; what they compare; how they stay fast; how close each is to todd's two gates (G1: red→green production edit is denied if any mutant on the changed lines survives, two passes; G2: a green→green test edit is denied unless the edited tests still kill every mutant they killed before). Checked 2026-10-21. Existing notes (fanout-prior-art.md, Distributed coverage across stacks.md) already cover sharding, schemata and E2E coverage; they are not repeated here.

## Google: diff-scoped mutants in code review — advisory, not blocking

### Takeaway
Google mutates only covered, added or modified lines of a changelist, at most one mutant per line, and shows surviving mutants as code-review "findings". Findings are advisory: the author does not have to resolve them unless a human reviewer marks one as mandatory ("Please fix"). The scope matches todd's G1. Google re-runs on every snapshot but never denies a change automatically, and it never compares kill sets between versions.

### Cited Findings
- Scope: "Affected lines are added or modified lines in the changelist, and covered lines are defined by the coverage analysis results." One mutant is requested per affected covered line, and a different operator is tried when the first one does not apply. Arid AST nodes, such as logging and memoization, are never mutated. — [Petrović, Ivanković, Fraser, Just, "Practical Mutation Testing at Scale", arXiv:2102.11378v2](https://arxiv.org/abs/2102.11378)
- Test selection: line coverage "determines the minimal set of tests that need to be run in an attempt to kill a mutant". Each mutant gets a temporary VCS state derived from the changelist, and the tests run in parallel across all those states, using the version-control and build-system caches. — [arXiv:2102.11378v2](https://arxiv.org/abs/2102.11378)
- Reporting cap: survivors are picked at random, and at most 7 × (number of files in the changelist) are shown "to ensure that the cognitive overhead … is not too high". — [arXiv:2102.11378v2](https://arxiv.org/abs/2102.11378)
- Blocking status: "Unlike human-generated comments, findings do not need to be resolved by the author before submission, unless a human reviewer marks them as mandatory." Reviewers can click "Please Fix", and authors can click "Not useful". — [arXiv:2102.11378v2, §2.4](https://arxiv.org/abs/2102.11378)
- Per-snapshot re-runs: "we surface mutants in each snapshot; when the developers update their code, possibly writing tests to kill mutants, we rerun mutation testing on the new code and report new mutants". Redundant mutants are suppressed so that reports stay consistent across snapshots. — [arXiv:2102.11378v2, §3](https://arxiv.org/abs/2102.11378)
- Scale: 776,740 changelists, 16,935,148 mutants generated, 2,110,489 surfaced, and 66,798 with explicit feedback. Arid-node heuristics moved the share of productive mutants from 15% to 89%, and developers originally rated 85% of reported mutants unproductive. — [arXiv:2102.11378v2](https://arxiv.org/abs/2102.11378)
- Effect over time: developers who are shown mutants write more tests and improve their suites so that fewer mutants survive. Using past high-priority fixes, the authors argue that mutants are coupled to real faults, and that a live mutant on the faulty change could have prevented the bug. — [Petrović et al., "Does mutation testing improve testing practices?", ICSE 2021, pp. 910–921](https://homes.cs.washington.edu/~rjust/publ/PetrovicIFJ2021b-abstract.html); [arXiv:2103.07189](https://arxiv.org/abs/2103.07189)

### Inferences
- Google confirms that todd's G1 scope (changed lines, covered, per-mutant test selection by line coverage) works at production scale. The difference is enforcement: Google is advisory with human escalation, while todd denies automatically. Google's caps (one mutant per line, 7×files) and arid-node suppression exist because the findings go to humans. An automated denial gate is exposed to the same unproductive or equivalent mutants, with no "Not useful" click to escape them.
- Re-running on every snapshot resembles todd running on every edit. Google re-reports new survivors, though, and never checks whether the new snapshot's tests still kill what the old snapshot's tests killed.

### Gaps
- I did not read the 2018 ICSE-SEIP paper ("State of Mutation Testing at Google") directly. The 2021 paper describes the same system in more detail, and I relied on it.
- I found no public source saying whether the system was later changed to block submission.

## Meta: mutation-guided test *generation*, not a gate on human diffs

### Takeaway
Meta uses mutants to drive LLM test generation: ACH creates "hardening" tests that kill concern-specific mutants, and JIT "catching" tests try to fail on a buggy diff before it lands. Engineers review the generated tests. No source says either system blocks a diff because of surviving mutants.

### Cited Findings
- ACH generates few mutants, "currently undetected faults that are specific to an issue of concern" (privacy), and tests that kill them. It ran on 10,795 Android Kotlin classes across 7 platforms, producing 9,095 mutants and 571 privacy-hardening tests. Engineers accepted 73% of the tests, and 36% were judged privacy-relevant. An LLM equivalent-mutant detector reached precision 0.79 and recall 0.47 (0.95 and 0.96 with pre-processing). — [Foster et al., "Mutation-Guided LLM-based Test Generation at Meta", arXiv:2501.12862 (FSE 2025 Industry)](https://arxiv.org/abs/2501.12862)
- "Catching tests are meant to fail, surfacing bugs before code lands." The study analysed 22,126 generated tests. Change-aware generation produced 4× more candidate catches than hardening tests and 20× more than coincidentally failing ones. Assessors cut human review load by 70%. Of 41 candidates reported to engineers, 8 were confirmed true positives. — [Becker et al., "Just-in-Time Catching Test Generation at Meta", arXiv:2601.22832 (Jan 2026)](https://arxiv.org/abs/2601.22832)
- A secondary summary says the JIT pipeline infers risks from the diff and builds mutants that represent them. The arXiv abstract does not mention mutants. — [alphaxiv overview (third-party)](https://www.alphaxiv.org/overview/2601.22832); [arXiv abstract](https://arxiv.org/abs/2601.22832)
- The terms "hardening" (passes now, guards future regressions) and "catching" (fails on a faulty new change) are defined in [Harman et al., "Harden and Catch for Just-in-Time Assured LLM-Based Software Testing", arXiv:2504.16472](https://arxiv.org/html/2504.16472v2).

### Inferences
- Meta points the mutants the other way from todd. Meta generates tests to kill mutants. todd refuses production code that leaves mutants alive and makes the agent write the test. Meta's "catching" test, one that fails on the change, is close to todd's red phase, but Meta generates it after the fact rather than requiring it before the production edit.

### Gaps
- Whether ACH or JIT results ever block a diff from landing is not stated in the abstracts I read.

## Open-source diff/incremental modes

### Takeaway
Every major tool can now restrict mutation to changed lines (Infection, mutago, Arcmutate/PIT, cargo-mutants, Stryker via `--mutate file:lines`). Failing a PR is done through score thresholds (`--min-covered-msi`), "new escaped mutant vs committed baseline" (mutago), or ad-hoc CI scripts that fail when any survivor sits on a changed line. All of them run per PR or commit in CI, not per edit, and none treats test-only diffs specially. cargo-mutants says explicitly that a diff that touches only tests runs no mutants.

### Cited Findings
- **Infection (PHP):** `--git-diff-lines` "Allows mutating only touched lines of code". `--git-diff-filter` and `--git-diff-base` select files and the base branch. `--min-msi` and `--min-covered-msi` are threshold gates. `--only-covering-test-cases` runs "only those test cases that cover mutated line". `--logger-github` "prints GitHub Annotation warnings for escaped Mutants right in the Pull Request". `--ignore-msi-with-no-mutations` forces exit 0 when the MSI is not reached because nothing was mutated. — [Infection CLI options](https://infection.github.io/guide/command-line-options.html)
- **mutago (Go):** `--git-diff-lines` "limits mutation to lines changed since a given git ref" (merge-base with `origin/HEAD`, falling back to `master`). `--per-test` runs only covering tests per mutant. `--min-msi`/`--min-covered-msi` fail CI. With a committed baseline (`--update-baseline`, then `--baseline --fail-on-escaped`), "Future runs only fail when a *new* mutant escapes — not an already-known one." Exit 4 means a score gate failed, and exit 3 is a tool error. — [quality-gates/mutago README](https://github.com/quality-gates/mutago)
- **cargo-mutants (Rust):** `--in-diff` "tests only mutants that overlap with regions changed in the diff". The docs recommend diffing the PR branch against its base in CI, and warn that incremental runs are "not a substitute for a full test run" because edits can weaken testing elsewhere. A diff that "only deletes or changes test code won't cause any mutants to run". — [mutants.rs/in-diff](https://mutants.rs/in-diff.html)
- **PIT + Arcmutate (Java/Kotlin):** git change mode analyses "only code modified between the specified git refs". By default only mutations on modified lines count, and `scope[class]` widens that to the whole class. `to` defaults to `-Local-` (uncommitted changes). The `gitci` output feeds the GitHub, GitLab, Bitbucket and Azure DevOps PR integrations with a configurable level (error, warning or notice). It requires pitest ≥ 1.22.0; the example uses pitest-maven 1.30.0 and pitest-git-plugin 2.3.4, and it needs a commercial licence. — [Arcmutate git integration docs](https://docs.arcmutate.com/docs/git-integration.html)
- **PIT history (incremental analysis):** a killed mutant is assumed still killed if neither the class nor the killing test changed. A survivor is assumed still alive if no new test covers it and none of its covering tests changed. Since 1.14.4, if the class or killing test changed, the old killer runs first; this is the only optimisation the docs call error-free. The docs admit that dependency changes outside superclasses and outer classes are missed, and that results "may be incorrect". — [pitest.org incremental analysis](https://pitest.org/quickstart/incremental_analysis/)
- **StrykerJS incremental:** diffs mutated files and test files against the previous `stryker-incremental.json`. A killed mutant is reused if "its culprit test still exists and hasn't changed". A survivor is reused if no new test covers it and no tests changed. How precisely changes are detected depends on the runner: Jest, Vitest and Cucumber give per-test locations; Mocha works per file; Jasmine and Karma give names only; the command runner gives nothing. Changes outside mutated and test files (dependencies, env, snapshots) are not detected. `--force` together with `--mutate src/app.js:5-7` re-runs only a line range. — [Stryker incremental docs](https://stryker-mutator.io/docs/stryker-js/incremental/)
- **Mutahunter:** an LLM-based, language-agnostic mutation tool. Its README documents no diff-only mode, CI gate or Action. — [codeintegrity-ai/mutahunter](https://github.com/codeintegrity-ai/mutahunter)
- **Ad-hoc "fail PR on a survivor on a changed line" CI jobs** appear in many repositories in 2026: Stryker-based ([Cinette #271](https://github.com/MaxMB15/Cinette/pull/271)), cargo-mutants `--in-diff` ([Rullst #461](https://github.com/Rullst/Rullst/pull/461), [pina #623](https://github.com/pina-rs/pina/pull/623), advisory there), and mutmut mapped to changed lines ([airflow-provider-rivet #36](https://github.com/panchenkoai/airflow-provider-rivet/pull/36)). These come from search snippets only. I did not open them, and several look agent-authored.

### Inferences
- An "absolute score threshold" (Infection, mutago `--min-covered-msi`) is a different policy from todd's "zero survivors on changed lines". The ad-hoc CI jobs and mutago's "no new escaped mutant vs baseline" are the closest match to G1, and they still run per PR, not per edit, and without todd's red-first precondition.
- The incremental caches of PIT and Stryker hold killed-mutant state per test ("culprit/killing test"). That is the raw material for G2. Both use it only to *skip work*, never to *flag* a mutant that changed from killed to survived after a test edit as a regression.
- Infection's "zero exit when nothing was mutated" (`--ignore-msi-with-no-mutations`) and cargo-mutants' "test-only diff runs no mutants" show the hole G2 fills: in mainstream tools, a weakened test passes unnoticed.

### Gaps
- I did not verify mull's or mutmut's diff options from primary docs (budget).
- Infection's exact exit code on a failed MSI gate is not in the CLI page.
- I found no marketplace GitHub Action from a tool vendor whose documented default is "fail when any survivor is on a changed line". The pattern exists only as per-repo scripts or the Arcmutate integration's "error" level.

## Comparing kill sets between two test-suite versions (G2)

### Takeaway
The idea that "a test change must not lose kills" exists in research as **mutation testing as a safety net for test-code refactoring**: Parsai et al. 2015, and the MeteoR tool by Teixeira et al. at XP 2025, which compares per-mutant states before and after. Regression Mutation Testing (Zhang et al., ISSTA 2012) reuses results across *program* versions for speed. I found no production tool or CI integration that automatically blocks a test edit because mutants it previously killed now survive.

### Cited Findings
- Parsai, Murgia, Soetens and Demeyer propose "mutation testing as a means to verify if the behavior of the test code is preserved after refactoring", which can locate improperly refactored test code. — [arXiv:1506.07330 (XP 2015 workshops)](https://arxiv.org/abs/1506.07330)
- Teixeira, Silveira and Guerra, "Mutation Testing in Test Code Refactoring: Leveraging Mutants to Ensure Behavioral Consistency", XP 2025 (Agile), open access CC-BY. — [Semantic Scholar record / DOI 10.1007/978-3-031-94544-1_12](https://doi.org/10.1007/978-3-031-94544-1_12). Search snippets (not verified against full text) say that it compares the states of individual mutants (killed / survived / not covered) before and after the refactoring, rather than only the score, that two suites count as equivalent when each mutant is killed by both or by neither, and that the MeteoR tool "effectively detects changes in test behavior in most cases" on a catalogue of test refactorings. — [MDPI Computers 12(11):230 (MeteoR precursor)](https://www.mdpi.com/2073-431X/12/11/230) (page returned 403 to my fetch)
- Regression Mutation Testing (ReMT): Zhang, Marinov, Zhang and Khurshid, ISSTA 2012, pp. 331–341. It incrementally computes mutation results for a new program version by reusing old-version results that static analysis shows are safe to reuse. — [preprint PDF](https://userweb.cs.txstate.edu/~rp31/papersSSE/regrMuteTest.pdf); [Zhang dissertation 2014](https://repositories.lib.utexas.edu/bitstream/2152/25055/1/ZHANG-DISSERTATION-2014.pdf)
- A targeted web search for tools that detect "previously killed now survive" after a test change returned only generic material. — (negative result; queries in session)

### Inferences
- todd's G2 is MeteoR's per-mutant equivalence relation used as a one-sided gate: killed-before ⊆ killed-after, with survived-before → killed-after allowed. It runs automatically on every agent test edit. The research positions it as a check for refactorings that a human runs on demand. todd applies it to every green→green test edit, which covers the agent "weakens the assertion to make things pass" case. MeteoR is the closest prior art for G2, and the one-sided, per-edit, blocking form appears to be new.
- The per-test kill records in PIT history and Stryker incremental ("killing/culprit test") could implement G2 cheaply. The real problem is soundness, because PIT's own docs say its reuse rules "may be incorrect". todd re-runs instead of trusting a cache, so it avoids that problem.

### Gaps
- I could not read MeteoR's full text (Springer and MDPI blocked automated fetches). Its mutation engine, its language, and whether it is one-sided or symmetric are unverified.
- I found no industrial report (Google, Meta or others) of gating test-only changes on mutation-set regression.

## Speed techniques for per-change runs

### Takeaway
Per-change mutation runs everywhere rely on three levers: restrict to changed covered lines, select tests per mutant from line coverage, and reuse previous results. Google adds parallel per-mutant VCS states with build caching. todd's two-pass design (the package's own tests first, then survivors against coverage-selected tests elsewhere) is a variant of coverage-based selection. I saw it nowhere else as an explicit two-stage scheme.

### Cited Findings
- Google: coverage picks the minimal tests per mutant, and mutants run in parallel as temporary VCS states, using the build system's caches. — [arXiv:2102.11378v2](https://arxiv.org/abs/2102.11378)
- Per-mutant covering-test selection: Infection `--only-covering-test-cases` ([docs](https://infection.github.io/guide/command-line-options.html)), mutago `--per-test` ([README](https://github.com/quality-gates/mutago)), Stryker's per-test coverage from the dry run ([incremental docs](https://stryker-mutator.io/docs/stryker-js/incremental/)).
- Reuse across runs: PIT history ([docs](https://pitest.org/quickstart/incremental_analysis/)), Stryker incremental ([docs](https://stryker-mutator.io/docs/stryker-js/incremental/)), ReMT ([preprint](https://userweb.cs.txstate.edu/~rp31/papersSSE/regrMuteTest.pdf)). PIT also runs the previous killer first when the class or test changed.
- Coverage-based selection depends on in-process coverage, and a black-box command runner gets no optimisation. This was already documented in `reports/Distributed coverage across stacks.md`, which cites Stryker's note that the command runner "cannot do any optimizations".

### Inferences
- For G2, PIT's "run the previous killing test first" trick maps directly onto todd: for each mutant killed before, run the old killer from the edited suite first, and stop as soon as one kill is confirmed. Only mutants whose old killer no longer kills them need the wider set.
- No tool documents a two-pass "local package tests first, then cross-package coverage-selected" scheme. It is close to, but not the same as, Google's single coverage-selected pass.

### Gaps
- I did not research how other tools handle coverage of subprocesses and binaries for selection. It is covered in part by the existing distributed-coverage report.

## Closest prior art vs todd, and what remains unique

### Takeaway
G1's closest match is **Google's changelist mutation** (same scope: changed covered lines with coverage-selected tests). Google is advisory and per-snapshot rather than blocking and per-edit. Mutago's "fail on new escaped mutant" and ad-hoc "fail PR on survivor in changed lines" CI jobs are the closest *blocking* match. G2's closest match is **MeteoR / Parsai et al.** (per-mutant comparison before and after a test refactoring), which is a research tool and not a gate. What appears to be unique to todd is the combination: enforcement per edit inside an agent loop, the red-first precondition that ties the mutant gate to a red→green transition, and an automatic one-sided kill-set non-regression check on every test edit.

### Cited Findings
- Google advisory findings: [arXiv:2102.11378v2 §2.4](https://arxiv.org/abs/2102.11378)
- Blocking per-PR variants: [mutago baseline/fail-on-escaped](https://github.com/quality-gates/mutago); [Infection min-covered-msi + git-diff-lines](https://infection.github.io/guide/command-line-options.html); [cargo-mutants in-diff](https://mutants.rs/in-diff.html); [Arcmutate gitci levels](https://docs.arcmutate.com/docs/git-integration.html)
- Test-refactoring kill-set comparison: [Parsai et al. 2015](https://arxiv.org/abs/1506.07330); [Teixeira et al. 2025](https://doi.org/10.1007/978-3-031-94544-1_12)

| | Scope | Timing | Compared | Blocking? |
|---|---|---|---|---|
| Google Mutagenesis | changed + covered lines, 1/line, arid filtered | each CL snapshot in review | survivors on new lines | advisory unless a reviewer marks it mandatory |
| Meta ACH / JIT catch | concern- or diff-specific LLM mutants | test-a-thons / pre-land | mutants used to generate tests | no evidence of blocking |
| Infection | `--git-diff-lines` | CI per PR | MSI / covered MSI threshold | yes (threshold) |
| mutago | `--git-diff-lines` | CI per PR | threshold, or new survivors vs committed baseline | yes |
| cargo-mutants | `--in-diff` | CI per PR | missed mutants | via exit code; test-only diffs run nothing |
| Arcmutate | modified lines (or class) | CI per PR / local | survivors in change | PR annotation level |
| PIT history / Stryker incremental | whole run, reuse | any | per-test kill records (for skipping only) | n/a |
| Parsai / MeteoR | test refactoring | on demand | per-mutant state before/after | report |
| **todd G1** | changed prod lines, 2-pass selection | **every agent edit, red→green only** | zero survivors on changed lines | **deny** |
| **todd G2** | mutants killed before the test edit | **every green→green test edit** | killed-before ⊆ killed-after | **deny** |

### Inferences
- Google's experience (85% initially unproductive, then 89% productive only after arid-node heuristics, one mutant per line, a 7×files cap, "Not useful" feedback) is the strongest evidence for the risk G1 runs. An automatic deny on *any* survivor will hit equivalent and arid mutants. todd needs some equivalent of the arid filter or an escape hatch, or false blocks will dominate. That agrees with the repo's existing `false-block` triage label.
- G2's one-sidedness is an advantage over symmetric equivalence (MeteoR as summarised): it allows strengthening tests and denies only lost kills.

### Gaps
- I cannot rule out closed-source agent guards that use mutation gates. I found no public description of one.
