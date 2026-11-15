# Test level: can a gate tell a unit test from an integration test, and "written too high"?

Question (2026-11-15, for #608): can todd decide deterministically, without names or LLM judgement, whether a test is a unit or an integration/e2e test, and whether a new test was written at the lowest level that could pin the behaviour? The repo rule says the red test is a unit test in the package of the code it pins, and outside-in only for one wiring test per new path. A gate is to replace that prose rule. Deep research run (100 agents, 18 sources fetched, 25 claims checked by three verifiers each: 19 confirmed, 6 refuted). Evidence is mostly Java/Python from 2017–2020, plus one Google paper from 2025. None was measured on Go or PHP.

**Short answer:**

- **No single test can say "a unit test could have pinned this".** Every source that tried reports the same limit: coverage shows what a test *ran*, not what it *checks*. Closing that gap takes the author's intent.
- **Two signals are sound:**
  - **Test size:** enforceable by a sandbox (one process, no network, no disk outside a temp dir, a time limit).
  - **Test level by coverage:** the IEEE rule says a test is a unit test if all production code it ran lies in one package. It is deterministic, and was run on 38k–49k tests.
- **The closest proxy for "what it checks" is where its killed mutants lie.** todd already has them.
- **Names, folders, build tags and developer labels must not be signals.** They disagree with the definitions in ~40 % of tests.
- **"Inconclusive" is a normal outcome.** Google's classifier reaches 38 % conclusive on all eight of its questions at once. A gate should deny only when every signal agrees, allow with a hint otherwise, and give the one wiring test per new path an explicit, structural escape.

## Findings

### Size and level are different things (high)

- **Size** is the resources a test may use, enforced by infrastructure (Google, Bazel):
  - small: one process, no sleep, no I/O, no network, no disk (in-memory filesystem allowed);
  - medium: one machine, network only to localhost;
  - large: may span machines.
  - Google's Java security manager fails a small-tagged test that breaks the rules. Bazel ties a *declared* size to an enforced timeout (60/300/900/3600 s); hermeticity is enforced too (a claim that it isn't was refuted 0-3).
  - For todd: running a package's test binary through `TODD_EXEC` with no network, a temp filesystem and a time budget would be the soundest gate with the fewest false blocks. But it gates size, not level: a sociable in-process test across five packages is still "small".
- **Scope** is "the code being validated, not the code being executed" (Google, ch. 11). A narrow unit test may legitimately run code in many packages, because Google keeps real dependencies where it can.
  - Szeged (SQJ 2019) finds that a coverage cluster spanning several packages can mean missing mocks, a package split that is too fine, or a legitimate integration test. Breadth alone can't decide.

Sources: [SWE at Google ch. 11](https://abseil.io/resources/swe-book/html/ch11.html), [Bazel test encyclopedia](https://bazel.build/reference/test-encyclopedia), [Szeged GBH19](https://www.inf.u-szeged.hu/~gertom/Kutatas/GBH19.pdf).

### Level from per-test coverage is deterministic (high)

- **The rules (Trautsch, JSS 2020 and thesis):**
  - IEEE: a test is a unit test if every project-internal production unit it covered lies in one package.
  - ISTQB, stricter: in one class.
  - Coverage is transitive: a test that calls one unit, which reaches another package, is an integration test.
- **Robustness:** dynamic coverage is robust to DI, reflection and mocks. An import-based variant was 95.5 % correct by hand check, but a claim that imports alone decide soundly was refuted 0-3.
- **What didn't work:** counting asserted units, and the Surefire/Failsafe split.
- **The rule chosen changes the verdict:** mean integration share is ~73 % under IEEE and ~85 % under ISTQB.
  - IEEE (package) matches todd's rule, "unit test in the package of the code it pins".
  - ISTQB would flag ordinary sociable Go tests inside one package.
- **For todd:** computable today from the coverage map plus each file's package. Go is crisp: directory = package, `_test.go` and the external `_test` package are structural. PHP needs a PSR-4 namespace-to-directory mapping, which wasn't verified here.

Sources: [Trautsch et al., JSS 2020](https://www.swe.informatik.uni-goettingen.de/node/2878), [thesis](https://www.swe.informatik.uni-goettingen.de/sites/default/files/publications/ediss_ftrautsch_0.pdf), [thesis abstract](https://www.swe.informatik.uni-goettingen.de/node/2889).

### Labels and names are unreliable (high)

- Folder-based "unit" counts differed from the definition counts in most revisions of 10 Python projects (aws-cli: ~100 believed, ~5 real).
- In 27 projects, name and path conventions disagreed with IEEE/ISTQB in ~40 % of tests.
- At Google, three senior developers couldn't agree on unit/integration labels, and the labels were dropped.
- This backs todd's rule against string heuristics.

Sources: [ICST 2017](https://www.swe.informatik.uni-goettingen.de/sites/default/files/publications/paper_2.pdf), [Google, AST 2025](https://homes.cs.washington.edu/~rjust/publ/test_type_analysis_ast_2025.pdf).

### Inconclusive is unavoidable (medium)

- Google replaced unit/integration with eight questions, each answered Yes, No or Inconclusive: artifact under test, static or dynamic, API or GUI, measurement, output analysis, output assertions, protocol assertions, dependency handling.
- It took ~15k lines of Go and ~9 engineer-months. Each question is conclusive for ≥ 53 % of tests, all eight together for 38.4 %. The authors call 100 % unrealistic.
- A three-way verdict (deny / allow / allow with a hint) is standard practice.

### Lower-level tests localize faults (medium)

- The call-sequence length from the test to the method holding a killed mutant is significantly shorter for definition-classified unit tests, with large effects. It is not shorter under developer labels.
- Run time per covered line showed no difference, but "run time doesn't separate levels" was refuted 0-3, so the run-time evidence is mixed: a tiebreak at most.
- This is the empirical reason to push tests down, and it shows killed mutants carry the "validated code" signal.

### Traceability is probabilistic (medium)

- TCTracer (static + dynamic + naming) reaches ~85 % MAP at method level and 92 % at class level: good for ranking, not for a deny.
- todd can sidestep it, because the guard knows the edit (changed and newly covered lines) and the killed mutants.

Source: [TCTracer, EMSE 2022](https://link.springer.com/article/10.1007/s10664-021-10079-1).

## Candidate criteria for todd, ranked (synthesis, not verified)

1. **Size sandbox:** soundest, fewest false blocks, but gates size, not level. Go: the test binary through `TODD_EXEC` without network, with a temp filesystem and a timeout. PHP: PHPUnit size attributes with time limits (not verified).
2. **Mutation locality:** if every mutant the new test kills, and every changed line it newly covers, lies in package P, and the test isn't in P's own test package, then deny with a hint to move it into P.
   - The data is all in todd today, and this is the closest proxy for validated scope.
   - False blocks are moderate where P lacks the seams or fakes, which is the wiring-test case.
   - **No empirical backing:** the one mutation-based level analysis checked (CLING) was refuted 0-3, so this needs its own spike on todd's history.
3. **Coverage breadth (IEEE package rule):** use it to classify, not to deny on its own; sociable tests span packages legitimately.
4. **Reachability from P's exported API** (type and call graph): would raise confidence, but has no verified prior art.
5. **Run time:** tiebreak only.
6. **Names, folders, build tags:** reject.

Deny only on a conjunction of signals. Keep an explicit, structural per-path wiring-test declaration, and allow inconclusive with a hint.

## Not verified

- PHPUnit size and strict-mode enforcement.
- Go's `testing.Short` and build tags.
- depguard/ArchUnit-style tests.
- Pyramid ratios in CI.
- Test carving (Elbaum et al.).
- Contract tests and fake drift.

These five areas came back without a verified claim, so anything said about them above is inference.

## Open questions

- When a new outside-in test's killed mutants all lie in one package with its own tests, how often can a unit test there actually kill the same mutants? Spike on todd's history before any deny rule.
- How to mark the one allowed wiring test per new path without names: a structural marker, or "it covers a cross-package call edge no other test covers"?
- Which deterministic signal catches fakes drifting from the real type, for example a contract test run against the real implementation?
- PHP: what PHPUnit's size attributes enforce, and whether PSR-4 gives a package boundary as crisp as a Go directory.
