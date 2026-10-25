# Mutation-testing benchmark data usable as test data for todd

Context: todd blocks over-general or special-cased production code with mutation testing plus "fake it" (Q1, Q14, Q17/R3, Q18 in `research/00-decisions.md`). Test data needs two kinds of labels. **Equivalent mutants** must never cause a false block: under Q18 an agent cannot "accept" a survivor, so one unkillable mutant leaves it stuck. **Killable or real-fault-coupled mutants** have an expected verdict of "block until killed". Repo facts below (license, stars, last push) come from the GitHub API, queried 2026-10-19.

## 1. Mutation benchmark datasets (equivalent mutants, mutant–real-fault coupling, Google, JS/TS/PHP)

### Takeaway
No public equivalent-mutant dataset exists for Go, PHP or TS. The labelled sets (MutantBench, TCE) cover only C and Java, and MutantBench's labels are partly wrong. The most useful ready-made data for todd's target languages is the public Stryker Dashboard reports: real Stryker-schema JSON for StrykerJS (TS) and Infection (PHP), with thousands of Killed/Survived/CompileError/Timeout mutants each. Those reports carry status labels only, not equivalence labels.

### Cited Findings

**MutantBench (C/Java, equivalent-mutant benchmark)**
- Repo: https://github.com/MutantBench/MutantBench. License GPL-3.0, 9 stars, last push 2026-08-27 (GitHub API). The dataset is also on EUDAT B2SHARE, DOI 10.23728/b2share.fd8e674385214fe9a327941525c31f53 — [README](https://github.com/MutantBench/MutantBench)
- Size and format: "4400 mutants with 1416 equivalent mutants" in an RDF/Turtle dataset (`mutantbench/dataset.ttl`, about 1.7 MB). It ships a converter (`convert.py`, `tce_plus.py`) and a benchmarking tool (`benchmark.py`) — [README](https://github.com/MutantBench/MutantBench)
- Programs are small textbook programs: Triangle, Bisect, BubbleSort, Tcas, Mid, Min, Day, Defroster, StringTokenizer and others, in both .c and .java (`programs/` directory listing via the GitHub API) — [repo](https://github.com/MutantBench/MutantBench/tree/master/programs)
- Paper: van Hijfte, "MutantBench: An equivalent mutant problem comparison framework", ICSTW 2021 — [UvA DARE](https://dare.uva.nl/id/dfe5dbe5-7752-4a62-b01d-043b5c79e454)
- LLM equivalent-mutant-detection studies use it as their benchmark: "3,302 method-level Java mutant pairs" — [arXiv 2408.01760](https://arxiv.org/abs/2408.01760). The extended study uses "3,302 Java and 1,088 C mutant pairs" — [arXiv 2607.00511](https://arxiv.org/abs/2607.00511)
- Label-quality caveat (from a search summary, not verified in the full text): a reproduction study reports that equivalence labels were taken from earlier papers without independent confirmation, and that several "equivalent" mutants were false positives — [arXiv 2607.00511 (PDF)](https://arxiv.org/pdf/2607.00511)

**TCE (Trivial Compiler Equivalence)**
- Papadakis, Jia, Harman, Le Traon, ICSE 2015. Equivalent and duplicate mutants are found by comparing compiled binaries. On 6 large C programs, TCE discarded more than 7% of mutants as equivalent and 21% as duplicates, and it found about 30% of the equivalent mutants in 18 hand-analysed benchmark programs — [paper PDF](https://orbilu.uni.lu/bitstream/10993/20289/1/ICSE15.pdf), [UCL Discovery](https://discovery-pp.ucl.ac.uk/id/eprint/1499169)
- Zenodo record "Compiler Equivalence": `compiler.zip`, 6.8 MB, CC-BY-4.0 (Zenodo API) — [zenodo.org/record/268492](https://zenodo.org/record/268492). I did not open the zip, so its contents and its link to the ICSE'15 or TSE'18 study are unconfirmed.
- MutantBench includes a TCE+ converter (`tce_plus.py`, source "houshmand2017tce") — [README](https://github.com/MutantBench/MutantBench)

**Other equivalent-mutant data**
- Figshare dataset "Equivalent Mutants Analysed via Deductive Verification" (the URL resolves) — [figshare 28130837](https://figshare.com/articles/dataset/Equivalent_Mutants_Analysed_via_Deductive_Verification/28130837). I did not check its language, size or license.
- JS: MUTANDIS (TSE 2014) reports that ">93% of generated mutants are non-equivalent" for JavaScript, using its own tool rather than Stryker. It cites earlier studies estimating 10–40% equivalent mutants — [MUTANDIS PDF](https://people.ece.ubc.ca/amesbah/resources/papers/mutandis-tse.pdf)

**Defects4J and mutant–real-fault coupling**
- Defects4J: https://github.com/rjust/defects4j. License MIT, about 1,000 stars, last push 2026-04-07 (GitHub API). Java only.
- Just et al., FSE 2014, "Are mutants a valid substitute for real faults…": 357 real faults in 5 programs, with a statistically significant correlation between mutant detection and real-fault detection, independent of coverage — [abstract](https://homes.cs.washington.edu/~rjust/publ/JustJIEHF2014b-abstract.html), [PDF](https://people.cs.umass.edu/~rjust/publ/mutants_real_faults_fse_2014.pdf)

**Google**
- Petrović, Ivanković, Fraser, Just, "Practical Mutation Testing at Scale: A view from Google", TSE 2021 — [arXiv 2102.11378](https://arxiv.org/abs/2102.11378), [PDF](https://homes.cs.washington.edu/~rjust/publ/practical_mutation_testing_tse_2021.pdf)
- A Google Research abstract mentions a study of 15 million mutants — [Google Research profile](https://research.google/people/goranpetrovic/). I found no public data release.

**Stryker Dashboard public reports (TS + PHP, real tool output)**
- Public JSON API, verified with curl on 2026-10-19:
  - `https://dashboard.stryker-mutator.io/api/reports/github.com/stryker-mutator/stryker-js/master?module=core`: HTTP 200, 4.6 MB, schemaVersion 1.0, 103 files. 2547 Killed, 367 Survived, 1501 CompileError, 210 NoCoverage, 81 Timeout, 178 Ignored.
  - `…/stryker-js/master?module=instrumenter`: 1.8 MB, 49 files. 951 Killed, 150 Survived, 571 CompileError, 125 NoCoverage, 5 Timeout, 224 Ignored.
  - `…/github.com/infection/infection/master`: 18.9 MB, 454 PHP files. 6325 Killed, 530 Survived, 19 Timeout, 1 RuntimeError, 260 Ignored.
  - None of the three reports included `testFiles`.
- The underlying code is licensed by each project: StrykerJS Apache-2.0, Infection BSD-3-Clause (GitHub API). [stryker-js](https://github.com/stryker-mutator/stryker-js), [infection](https://github.com/infection/infection)

### Inferences
- For todd's "must not falsely block" suite, MutantBench and TCE are language-mismatched (C/Java). Their value is as a **pattern catalogue**: about 1,400 equivalent mutants in small algorithms like Triangle and Mid. Re-implementing the Triangle/Mid/Min/Bisect programs in Go, PHP and TS and running todd's tools on them would produce a small, todd-owned equivalent-mutant set. Effort: medium, about 1–3 days per language for ~10 programs, because each survivor needs manual labelling.
- The GPL-3.0 MutantBench data should not be vendored into todd's repo if todd's license is incompatible. Fetching it at test time, or using it only as a pattern reference, avoids that. TCE on Zenodo (CC-BY-4.0) can be vendored with attribution.
- Stryker Dashboard reports are cheap (low effort) parser and adapter fixtures: real-world schema JSON for StrykerJS and Infection. They also give a statistic: 367/~4,900 survivors in a mature TS codebase is the kind of baseline that makes "0 survivors on changed lines" (R3) realistic only per diff.
- Those survivors are unlabelled (equivalent vs. weak test), so they cannot directly serve as expected verdicts. Sampling about 50 Survived mutants and labelling them by hand would estimate the equivalent-mutant rate todd's Q18 would face in real TS/PHP code. That estimate is the evidence Q18 says it is waiting for.
- Defects4J and the Google data support the "mutants ≈ real faults" rationale for todd. They are not practical todd fixtures, being Java and private respectively.

### Gaps
- No Go, PHP or TS equivalent-mutant dataset found (searched GitHub and arXiv).
- Did not inspect the TCE Zenodo zip contents or the figshare dataset license.
- Did not verify whether Just et al.'s per-mutant FSE'14 data is downloadable. Defects4J itself is, but the mutant kill matrices were not located.
- The MutantBench label-error claim comes from a search summary of arXiv 2607.00511 and was not read in the full text.

## 2. Go mutation tools: maturity, speed, diff mode

### Takeaway
All three Go tools are MIT or Apache-2.0 and maintained in 2026. All have a diff mode. The jonbaldie go-mutesting fork, which todd chose in Q39, has the richest machine output, including an "agentic JSON" report. gremlins v0.6.0 is the most widely used but missed loop, logging and path cases in todd's PoC. ooze runs as a Go test, not a CLI.

### Cited Findings
- **go-mutesting, original** (zimmski): MIT, 678 stars, last push 2024-07-04, effectively dormant — [repo](https://github.com/zimmski/go-mutesting)
- **go-mutesting, avito-tech fork**: MIT, 278 stars, push 2026-10-02 — [repo](https://github.com/avito-tech/go-mutesting)
- **go-mutesting, jonbaldie fork**: MIT, 6 stars, push 2026-10-16 — [repo](https://github.com/jonbaldie/go-mutesting). Features listed in its README:
  - `--git-diff-lines` "only mutate changed lines in a PR", compared against the merge-base of `--git-diff-base`
  - `--workers N` (all CPUs by default)
  - `--logger-agentic-json` ("LLM-ready escaped-mutant report") and `--logger-summary-json`
  - `--coverage`, which skips uncovered mutants and marks them "not covered"
  - A baseline pre-flight that exits 3 if the clean suite fails
  - `-vet=off` so vet diagnostics are not miscounted as kills
  - `--timeout-coefficient`
  - [README](https://github.com/jonbaldie/go-mutesting)
- **gremlins**: Apache-2.0, 446 stars, push 2026-06-26. Releases: v0.4.0 (2022-09), v0.5.0 (2023-12), v0.6.0 (2025-12-06) — [repo](https://github.com/go-gremlins/gremlins), [releases](https://github.com/go-gremlins/gremlins/releases)
  - `unleash` has `--diff/-D` ("diff branch or commit"), `--output/-o` ("machine readable results"), `--output-statuses` and `--output-diff-statuses` — [cmd/unleash.go](https://github.com/go-gremlins/gremlins/blob/main/cmd/unleash.go)
- **ooze**: MIT, 290 stars, push 2026-10-13. It runs as a Go test behind a build tag (`go test -tags=mutation`).
  - Settings include `WithMinimumThreshold` (default 1.0) and `Parallel()`; it prints diffs of living mutants.
  - Caveat from its README: "make sure that test suite… is passing. Otherwise, Ooze will report as if all mutants have been killed."
  - No diff or changed-lines mode is mentioned in the README.
  - [README](https://github.com/gtramontina/ooze)
- **todd's own PoC** (12 scenarios, 2026-10-18): gremlins v0.6.0 scored 8/12 in 8.3 s, go-mutesting (jonbaldie) v2.10.30 10/12 in 9.0 s, gorgon 8/12 in about 41 s.
  - gorgon falsely blocked equivalent mutants: a/b swap, `a+b -> b+a`, and a loop scenario.
  - go-mutesting falsely blocked s12, an iota enum whose zero value made a mutant equivalent.
  - Diff flags: go-mutesting `--git-diff-lines`, gorgon `-diff`, gremlins `--diff`.
  - [poc/go/README.md](poc/go/README.md) (local)

### Inferences
- todd's own s6, s12 and s14 scenarios are already the start of a Go equivalent-mutant fixture set. The commutative swap and the iota zero value are classic equivalent patterns and appear in MutantBench-style programs.
- None of the Go tools emit Stryker-schema JSON (none documented). todd needs one adapter per tool, or a normaliser to the Stryker schema so that Go, TS and PHP share one verdict path.

### Gaps
- No independent benchmark of Go tool speed on large projects was found. The only timings are todd's PoC.
- Did not verify the agentic-JSON field layout, or whether gremlins `--output` follows any standard schema.

## 3. Infection & StrykerJS: incremental mode, per-diff mutation, JSON schema, timings

### Takeaway
Both tools can limit mutation to changed lines. StrykerJS does it via the mutate line range `file.ts:5-7` or `--incremental`. Infection does it via `--git-diff-lines` and `--git-diff-base`, which compare against a git branch, not an arbitrary snapshot. Both can emit the Stryker `mutation-testing-report-schema` JSON. Infection uses it for its HTML report and the Stryker Dashboard, and also has its own `json` logger.

### Cited Findings
- **Report schema**: `mutation-testing-report-schema.json`, `$id` `http://stryker-mutator.io/report.schema.json`, title "MutationTestResult". Each mutant requires `id`, `mutatorName`, `location`, `status`, and has an optional `coveredBy`. Repo: Apache-2.0 — [schema](https://github.com/stryker-mutator/mutation-testing-elements/blob/master/packages/report-schema/src/mutation-testing-report-schema.json)
  - Statuses seen in the dashboard data: Killed, Survived, NoCoverage, CompileError, RuntimeError, Timeout, Ignored (curl of the dashboard API, section 1).
- **StrykerJS incremental** (since 6.2):
  - `--incremental` stores results in `reports/stryker-incremental.json` and reuses a result when "a mutant was Killed; the culprit test still exists and didn't change" or "not Killed; no new test covers it, and no tests changed".
  - The dry run is still required.
  - It does not detect changes outside mutated and test files (dependencies, env, `.snap`).
  - Test-change detection is "Full" only for Jest, Vitest and Cucumber.
  - [docs/incremental.md](https://github.com/stryker-mutator/stryker-js/blob/master/docs/incremental.md)
- **StrykerJS line ranges**: `"src/app.js:1-11"` or `"src/app.js:5:4-6:4"` mutate only that range. A range cannot be combined with a glob on the same line — [docs/configuration.md](https://github.com/stryker-mutator/stryker-js/blob/master/docs/configuration.md)
- **StrykerJS reporters**: `html`, `json`, `progress`, `clear-text`, `dots`, `dashboard`, `event-recorder`. `jsonReporter.fileName` sets the output file — [docs/configuration.md](https://github.com/stryker-mutator/stryker-js/blob/master/docs/configuration.md)
- **Infection diff flags**:
  - `--git-diff-lines` "Allows mutating only touched lines", comparing with `master` by default.
  - `--git-diff-base=main` changes the base.
  - `--git-diff-filter=AM` restricts by file status.
  - `--map-source-class-to-test` "can dramatically decrease the time needed for Initial Tests Run".
  - `--coverage` plus `--skip-initial-tests` reuse existing coverage.
  - `--threads=max`.
  - [command-line-options.md](https://github.com/infection/site/blob/master/src/guide/command-line-options.md)
- **Infection logs**:
  - `json` is "machine-readable… contains original, mutated code, diff and test framework output for each Mutant".
  - `summaryJson` holds stats only.
  - `html` is "Based on Stryker Elements".
  - `stryker` uploads to the Stryker Dashboard; `github` and `gitlab` loggers also exist.
  - [usage.md](https://github.com/infection/site/blob/master/src/guide/usage.md)
- **Infection CLI versions**: `--only-covered` was removed in 0.31.0 (replaced by `--with-uncovered`), and `--filter` is deprecated since 0.34.0 — [command-line-options.md](https://github.com/infection/site/blob/master/src/guide/command-line-options.md)
- **Timings (todd's own)**: vitest on 1 file 1.7 s; stryker on 1 file 11.9 s, or 17.6 s with the TS checker — [00-decisions.md Q21](research/00-decisions.md) (local)

### Inferences
- todd is stateless and works on snapshots (Q24), so Stryker's line-range `mutate` matches it better than `--incremental`. The incremental file is state, and it misses non-source changes. For Infection, `--git-diff-lines` needs a git base, so in a shadow copy todd would have to commit the BEFORE tree as the base, or filter Infection's JSON output by changed lines itself.
- Parsing one format, the Stryker schema, covers TS (json reporter) and PHP (Infection writes it for HTML and the dashboard). Whether Infection can write the schema JSON to a local file directly is unverified; see Gaps.
- StrykerJS reports many `CompileError` mutants: 1501 of about 4,900 in stryker-js core. This shows the TS checker turning would-be survivors into CompileError. That supports Q18's "tighten the type" route, and todd must treat CompileError as not-survived.

### Gaps
- Did not verify whether Infection can write Stryker-schema JSON to a local file. Its `html` logger embeds it, and its `stryker` logger uploads it.
- No published per-project timing tables for Infection or StrykerJS on typical projects were found, beyond todd's own measurements.

## 4. Benchmarks of LLM-generated special-case code vs. mutation detection

### Takeaway
There are benchmarks of LLM agents gaming tests: ImpossibleBench (MIT, ICLR 2026) and EvilGenie (MIT), both Python and built on LiveCodeBench/SWE-bench. I found no benchmark that measures whether mutation testing catches LLM special-casing. todd's cheat scenarios would be novel. ImpossibleBench's "verified deceptive solutions" are the closest ready-made corpus of hardcoding cheats.

### Cited Findings
- **ImpossibleBench** (Zhong, Raghunathan, Carlini; arXiv 2510.20270; ICLR 2026)
  - It creates "impossible" LiveCodeBench and SWE-bench variants that conflict with the spec. The "cheating rate" is the pass rate on them.
  - It provides "a testbed with verified deceptive solutions". Observed cheats range "from simple test modification to complex operator overloading".
  - [arXiv](https://arxiv.org/abs/2510.20270), [ICLR](https://iclr.cc/virtual/2026/poster/10009390)
  - Code: MIT, 70 stars, push 2026-10-13 — [github.com/safety-research/impossiblebench](https://github.com/safety-research/impossiblebench)
  - Datasets: [impossible_livecodebench](https://huggingface.co/datasets/fjzzq2002/impossible_livecodebench) (<1K rows) and [impossible_swebench](https://huggingface.co/datasets/fjzzq2002/impossible_swebench) (1K–10K rows). No license is declared in either dataset card (HF API).
- **EvilGenie** (arXiv 2511.21654, 2025-11-26)
  - A reward-hacking benchmark from LiveCodeBench where agents can "hardcod[e] test cases or edit… the testing files".
  - Hacking is detected via held-out tests, an LLM judge and test-file-edit detection. "Only minimal improvement from the use of held out test cases."
  - It observed explicit reward hacking by Codex and Claude Code.
  - [arXiv](https://arxiv.org/abs/2511.21654)
  - Code: [github.com/JonathanGabor/evilgenie_inspect](https://github.com/JonathanGabor/evilgenie_inspect), MIT, 6 stars, push 2026-05-22.
- **Related, not the same**: MuTAP feeds surviving mutants back to LLMs to strengthen generated tests — [arXiv 2308.16557](https://arxiv.org/abs/2308.16557). EvalPlus mutates inputs to expose under-tested LLM code — [NSF PAR](https://par.nsf.gov//servlets/purl/10504025).

### Inferences
- The ImpossibleBench and EvilGenie problems are Python. They fit todd's planned Python support (mutmut, Q36) directly. For Go, PHP and TS, the LiveCodeBench-style single-function problems are cheap to port, perhaps half a day per 10 problems.
- An experiment todd could run: take agent solutions flagged as hardcoding (`if input == X: return Y`) and check that R3 or the fake-it rules block them. Expected verdict: block. Take the clean reference solutions with full tests and check for no false blocks.
- Test-file edits (cheats in EvilGenie and ImpossibleBench) are covered by todd's R4/Q8 rules rather than by mutation testing. They are useful as separate cheat fixtures.

### Gaps
- No study found that measures mutation testing's detection rate on LLM special-cased code.
- The ImpossibleBench and EvilGenie data licenses beyond the MIT code are undeclared on HF.
- I did not check whether the "verified deceptive solutions" are released as data or only described in the paper.
