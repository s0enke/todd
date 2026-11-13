# Hinting which slow tests to move down the pyramid

#250 proposes that todd tell the agent or the human which test-suite refactorings would speed up its own gate. Example: "mutants in `pkg/x` are detected only by `TestCorpus/...` (42 s); a unit test in `pkg/x` would detect them in pass 1". This note checks:

- how other tools report slow tests, and on what data;
- whether any tool uses a kill matrix plus timing to say *where* a cheaper test would catch the same fault;
- how non-blocking advice reaches an agent;
- how todd could tell "unit" from "e2e" deterministically in Go.

**Short answer:**

- **Every slow-test report found is measured time against a fixed threshold.** That covers Bazel, gotestsum, pytest, RSpec, Jest and PIT's test stats. Bazel is the only one that compares against a *declared* size. Even Bazel suggests changing the label ("Consider setting timeout=… or size=…"), not rewriting the test. "Move it down the pyramid" appears only in prose: the Google Testing Blog, the SWE book and Meszaros.
- **No tool or paper found says "this mutant is detected only by an e2e test; a unit test could catch it".**
  - The closest is ArcMutate's grouping of mutants: "D - Mutant killed by a slow test", which gets no recommendation of its own.
  - Trautsch et al. (JSS 2020) built a full per-test kill matrix and found "some defects were only detected by either unit or integration tests".
  - The raw data exists: PIT `fullMutationMatrix`, the Stryker schema's `killedBy`/`coveredBy`, Stryker `disableBail`. None of them combines it with per-test time.
- **Under fail-fast, `killedBy` depends on test order.** PIT runs covering tests fastest-first, so its single `killingTest` is close to the cheapest killer. Stryker doesn't sort, and one Stryker user found "2321 of 3575 killed mutants were killed by an integration test although 2756 were also covered by a unit test". todd's `killers.json` stores the first failing unit in coverage-map order, after the last killer. It is not the cheapest, and it is sticky.
- **todd already has the one deterministic fact the hint needs, and it doesn't need timing.** A mutant reaches pass 2 only if the mutated package's own tests didn't detect it in pass 1. Every pass-2 detection is a case of "the package's own tests miss this, a test elsewhere catches it". Time is needed only to rank the hints and to show the cost.
- **Per-test time is not recorded today.** `go test -json` carries `Elapsed`, but todd's event struct and the units helper both drop it. #238 needs the same field.
- **Delivery:** `hookSpecificOutput.additionalContext` reaches the model. It is capped at 10,000 characters. `systemMessage` reaches only the user. Anthropic's own guidance argues for "the smallest possible set of high-signal tokens".
- **A trap to check first:** if the agent follows the hint, it writes a test that passes at once. Q58 allows that only if the new test "kills >= 1 mutant no test killed before". Whether "no test" means the package's tests (then the hint works) or all tests (then the hint leads straight into `test-passes`) decides whether an agent-facing hint is viable at all.

Sources: tags and commits as linked, read 2026-10-28. todd code is cited at `main` = `c4b9aa5`. "(I)" marks inference.

## What todd records today

- **Pass 2 runs the covering units together, without `-failfast`.** It runs the stored last killer alone first ([check.go L186-L196](../internal/check/check.go)), then all other covering units in one `go test` per pattern group ([L197](../internal/check/check.go); [units.go L53-L75](../internal/lang/golang/units.go), no `-failfast`). So on the cold path todd sees the **full kill row** of each mutant over its covering units (`results`), but keeps only `firstFailed` in `among` order ([L221-L228](../internal/check/check.go)). On the warm path (the killer alone detects it) the row holds just that unit.
- **`killers.json` is `map[mutantID][2]string{package, test}`** ([covcache.go L110-L121](../internal/covcache/covcache.go)).
  - The ID is mutago's hash of file, mutator and line text ([lang.go L87-L93](../internal/lang/lang.go)), so the mutated file can't be recovered from the store.
  - The store has no cleanup (Q68), so an entry outlives the mutant reaching pass 2.
- **Timing is not stored.**
  - The adapter's event is `struct{ Action, Package, Test, Output, FailedBuild string }` ([golang.go L83](../internal/lang/golang/golang.go)).
  - The units helper decodes only `Action, Test` ([units/main.go L231](../internal/lang/golang/units/main.go)).
  - The only time todd measures is the whole before-run, for the per-mutant timeout ([check.go L94](../internal/check/check.go)).
- **Units are top-level tests, or their direct subtests ("data sets").** Each runs alone with `-test.gocoverdir` and `GOFLAGS=-cover` ([units/main.go L125-L139, L204-L218](../internal/lang/golang/units/main.go)). So `TestCorpus/<scenario>` is a unit, and its `Elapsed` comes from its own `pass`/`fail` event (I).
- **The allow hint already exists:** `additionalContext: "todd allow: <cause> · after: <result>"` with no `permissionDecision` ([cmd/todd/main.go L84-L91](../cmd/todd/main.go), #173).

## 1. How other tools report slow tests

| Tool | Data | Rule | Output / phrasing | Kind |
|---|---|---|---|---|
| Bazel 9.3.1 | declared `size`/`timeout` vs measured max shard time, PASSED tests only | fuzzy range: ½ of the previous timeout up to 90 % of this one ([TestTimeout.java L42-L99](https://github.com/bazelbuild/bazel/blob/9.3.1/src/main/java/com/google/devtools/build/lib/packages/TestTimeout.java#L42-L99)) | `WARNING: … Test execution time (%.1fs excluding execution overhead) outside of range for %s tests. Consider setting timeout="…" or size="…"` ([TestResultAggregator.java L301-L343](https://github.com/bazelbuild/bazel/blob/9.3.1/src/main/java/com/google/devtools/build/lib/runtime/TestResultAggregator.java#L301-L343)). Off by default; a one-liner points to `--test_verbose_timeout_warnings` ([TerminalTestResultNotifier.java L341-L344](https://github.com/bazelbuild/bazel/blob/9.3.1/src/main/java/com/google/devtools/build/lib/runtime/TerminalTestResultNotifier.java#L341-L344)) | deterministic rule on a measured value; per target, not per test case |
| gotestsum v1.13.0 `tool slowest` | `go test -json` `Elapsed`, median over repeats | `--threshold` default 100 ms | a list, or `--skip-stmt` rewrites the AST to add `if testing.Short() { t.Skip("too slow for testing.Short") }` to slow tests ([slowest.go L37-L71](https://github.com/gotestyourself/gotestsum/blob/v1.13.0/cmd/tool/slowest/slowest.go#L37-L71)) | deterministic; its fix is "skip in -short", not "move down" |
| pytest 9.2.0 | setup/call/teardown durations | `--durations N`, `--durations-min` 0.005 s ([runner.py L53-L68](https://github.com/pytest-dev/pytest/blob/9.2.0/src/_pytest/runner.py#L53-L68)) | "slowest N durations" | deterministic |
| RSpec 3.13.2 | example run time | `--profile [COUNT]`, default 10 | "Top N slowest examples (X seconds, Y% of total time)", plus groups ([profile_formatter.rb L33-L53](https://github.com/rspec/rspec-core/blob/v3.13.2/lib/rspec/core/formatters/profile_formatter.rb#L33-L53)) | deterministic; a *share* of the total |
| Jest 30.5.2 | per test **file** runtime | `slowTestThreshold: 5` s ([Defaults.ts L77](https://github.com/jestjs/jest/blob/v30.5.2/packages/jest-config/src/Defaults.ts#L77), [runTest.ts L331](https://github.com/jestjs/jest/blob/v30.5.2/packages/jest-runner/src/runTest.ts#L331)) | runtime in red after PASS/FAIL | deterministic |
| PIT 1.30.1 test stats | per-test time and blocks from the coverage run | none | "Slowest test (…) took N ms", "Largest test (…) covered N blocks" ([BasicStatListener.java L14-L40](https://github.com/hcoles/pitest/blob/1.30.1/pitest-entry/src/main/java/org/pitest/coverage/BasicStatListener.java#L14-L40)) | deterministic |
| SonarQube 2026.3 | generic report `duration` per test case ([generic test data](https://docs.sonarsource.com/sonarqube-community-build/analyzing-source-code/test-coverage/generic-test-data.md)) | none | only the aggregate `test_execution_time` ([metrics](https://docs.sonarsource.com/sonarqube-server/2026.3/user-guide/code-metrics/metrics-definition)); "no drilldown is available" ([8.9 docs](https://docs.sonarsource.com/sonarqube/8.9/analyzing-source-code/test-coverage-and-execution)) | aggregate only |
| Develocity PTS, Launchable / CloudBees Smart Tests, Meta, Google TAP | history of changes and outcomes | ML model | which tests to *run*, not where tests should live ([Develocity PTS](https://docs.develocity.ai/2026.3/guides/predictive-test-selection/); [Machalica et al. 2019, arXiv 1810.05286](https://arxiv.org/abs/1810.05286); [Memon et al. 2017](https://research.google/pubs/pub45861/)) | statistical; doesn't fit a guard |
| tsDetect | AST | 19 smells, no "slow test". Closest is *Sleepy Test*: a `Thread.sleep()` call ([testsmells.org](https://testsmells.org/pages/testsmells.html)) | smell list | deterministic, static, Java |
| golangci-lint v2.15.0 | AST/SSA | `tparallel`, `paralleltest`, `thelper`, `usetesting` ([builder_linter.go L567-L716](https://github.com/golangci/golangci-lint/blob/v2.15.0/pkg/lint/lintersdb/builder_linter.go#L567-L716)) | none is about size or speed | deterministic, static |

**Guidance in prose** (none of it is a tool):

- The Google Testing Blog's [Test Sizes](https://testing.googleblog.com/2010/12/test-sizes.html) (2010) defines sizes by what a test may do. Small: no network, DB, filesystem, sleep or threads; 60 s. Medium: localhost only; 300 s. It suggests enforcing this with a security manager.
- [Just Say No to More End-to-End Tests](https://testing.googleblog.com/2015/04/just-say-no-to-more-end-to-end-tests.html) (2015): "Google often suggests a 70/20/10 split".
- [SWE at Google ch. 11](https://abseil.io/resources/swe-book/html/ch11.html) separates **size** ("memory, processes, and time": "small tests run in a single process, medium tests run on a single machine") from **scope** ("the specific code paths we are verifying"), and gives 80/15/5 by scope.
- Meszaros' [Slow Tests](http://xunitpatterns.com/Slow%20Tests.html) names four causes: Slow Component Usage, General Fixture, Asynchronous Test, Too Many Tests. Each has a fix (Test Double / Fake Database, a smaller fixture, Humble Object, Subset Suite).

**For todd:** #250's hint is about *scope* (the detector is far from the mutated code). It should not be a *size* check. The cost (`Elapsed`) is what makes the scope gap worth mentioning.

## 2. Kill matrices, timing, and "where would a cheaper test catch it"

**PIT 1.30.1:**

- `fullMutationMatrix` runs every covering test instead of stopping "after the first killing test" ([PitMojo.java L240-L248](https://github.com/hcoles/pitest/blob/1.30.1/pitest-maven/src/main/java/org/pitest/maven/PitMojo.java#L240-L248)). It is XML only ([EntryPoint.java L170-L174](https://github.com/hcoles/pitest/blob/1.30.1/pitest-entry/src/main/java/org/pitest/mutationtest/tooling/EntryPoint.java#L170-L174)). It writes `<killingTests>`, `<succeedingTests>` and `<coveringTests>`; without it, a single `<killingTest>` ([XMLReportListener.java L99-L106](https://github.com/hcoles/pitest/blob/1.30.1/pitest-entry/src/main/java/org/pitest/mutationtest/report/xml/XMLReportListener.java#L99-L106)).
- Docs: "a partially supported feature added due to demand from the research community" ([pitest.org](https://pitest.org/quickstart/maven/)).
- **Default order is fastest-first.** `DefaultTestPrioritiser` orders "by execution speed with a weighting towards tests whose names imply they are intended to test the mutated class" ([DefaultTestPrioritiser.java L15-L50](https://github.com/hcoles/pitest/blob/1.30.1/pitest-entry/src/main/java/org/pitest/mutationtest/build/DefaultTestPrioritiser.java#L15-L50)). The time comes from the coverage run (`TestInfo.time`). The name match (`FooTest` → `Foo`, [TestToClassMapper.java L28-L43](https://github.com/hcoles/pitest/blob/1.30.1/pitest-entry/src/main/java/org/pitest/classinfo/TestToClassMapper.java#L28-L43)) earns a 1000 ms bonus.
- (I) So a slow `killingTest` in default PIT means every faster covering test ran first and missed. That is close to the fact #250 wants. Per-test time is not written to `mutations.xml`.

**ArcMutate** (commercial PIT):

- `+csv_test_stats` writes `tests.csv` (time, blocks) and `killing_tests.csv` (kills per test). It warns that a test with no recorded kills may still be effective, because "other tests may have been run against the mutants they covered before them" ([base features](https://docs.arcmutate.com/docs/base-features.html)).
- [Performance](https://docs.arcmutate.com/docs/performance.html): integration code "is often tested only via slow running integration tests, so is the most expensive code to mutate".
- The blog [Making Mutation Testing Faster](https://blog.arcmutate.com/faster-mutation-testing/) (2025-07-10) groups mutants A–E, with "D - Mutant killed by a slow test". It recommends fast tests only for E (survivors covered by slow tests). **D is exactly #250's case, and nobody gives it a hint.**

**mutation-testing-report-schema v3.9.0** ([schema](https://github.com/stryker-mutator/mutation-testing-elements/blob/v3.9.0/packages/report-schema/src/mutation-testing-report-schema.json)):

- Per mutant:
  - `coveredBy` (L43-L49);
  - `killedBy` (L64-L70): "best practice to 'bail' on first failing test, in which case you can fill this array with that one test";
  - `testsCompleted` (L98-L101);
  - `duration` (L55-L58): per mutant, not per test.
- `testFiles[].tests[]` has only `id`, `name` and `location` (L113-L151). **There is no per-test duration field.**
- The HTML Test view classifies each test as Killing, Covering or NotCovering ([test-view.ts L57-L72](https://github.com/stryker-mutator/mutation-testing-elements/blob/v3.9.0/packages/elements/src/components/test-view/test-view.ts#L57-L72)). It shows counts, no time.

**StrykerJS v10.1.1:**

- It measures `timeSpentMs` per test ([test-result.ts L20](https://github.com/stryker-mutator/stryker-js/blob/v10.1.1/packages/api/src/test-runner/test-result.ts#L20)), but the report drops it ([mutation-test-report-helper.ts L353-L364](https://github.com/stryker-mutator/stryker-js/blob/v10.1.1/packages/core/src/reporters/mutation-test-report-helper.ts#L353-L364)).
- `disableBail` exists for "you want to know which tests are killing the mutants" ([configuration.md L196-L214](https://github.com/stryker-mutator/stryker-js/blob/v10.1.1/docs/configuration.md#L196-L214)).
- Its only "slow" warning is about static mutants ([mutant-test-planner.ts L222-L268](https://github.com/stryker-mutator/stryker-js/blob/v10.1.1/packages/core/src/mutants/mutant-test-planner.ts#L222-L268)).
- Anecdote, not authoritative: [ai-driven-dev/framework#1036](https://github.com/ai-driven-dev/framework/issues/1036). Integration tests were credited with 2321 of 3575 kills, although unit tests covered 2756.

**cargo-mutants v27.1.0** records `duration` per phase (check, build, test), not per test ([outcome.rs L295-L327](https://github.com/sourcefrog/cargo-mutants/blob/v27.1.0/src/outcome.rs#L295-L327)). It doesn't report the catching test: "it only needs to find out if any tests fail" ([fail-fast.md](https://github.com/sourcefrog/cargo-mutants/blob/v27.1.0/book/src/fail-fast.md)).

**Mull 0.35.0** has no `killedBy` ([elements_reporter.rs L11-L50](https://github.com/mull-project/mull/blob/0.35.0/rust/mull-reporters/src/elements_reporter.rs#L11-L50)) and keeps time per mutant only.

**Literature:**

- **Shi et al., FSE 2014** ([PDF](https://mir.cs.illinois.edu/gyori/pubs/fse14reduction.pdf)) reduce suites by killed mutants. They had to extend PIT for "the full coverage and kill matrices" (§4.1), and they use suite *size* as the cost proxy (§2.3). Yoo & Harman (ISSTA 2007, [doi](https://doi.org/10.1145/1273463.1273483)) make execution cost an objective. I didn't read Yoo & Harman; it is cited via Shi §2.3.
- **Zhang, Marinov, Khurshid, ISSTA 2013** ([PDF](https://lingming.cs.illinois.edu/publications/issta2013a.pdf)) order tests per mutant to kill sooner. Cost is counted in test–mutant pairs, not seconds.
- **Kurtz et al., FSE 2016** ([doi](https://doi.org/10.1145/2950290.2950322)) define dynamic subsumption and dominator mutants. That is redundancy among *mutants*, not tests.
- **Niedermayr et al., 2016** ([arXiv 1611.07163](https://arxiv.org/abs/1611.07163)), §5: pseudo-tested methods are 11.41 % under unit tests and 35.48 % under system tests. Caveat: the unit and system figures come from different projects.
- **Vera-Pérez et al., 2019** ([arXiv 1807.05030](https://arxiv.org/abs/1807.05030)) "did not attempt to distinguish between unit and integration tests" (§5).
- **Trautsch, Herbold, Grabowski, JSS 2020** ([preprint](https://www.swe.informatik.uni-goettingen.de/sites/default/files/publications/main2_0.pdf)) is the only per-test kill matrix by test level found. It took ~35 CPU-months for 38,782 tests. Findings: "some defects were only detected by either unit or integration tests", and "mutants that are hard to kill are (on average) more effectively killed by unit tests". The study normalises by test LOC, not runtime.
- **Google** ([Petrović et al., arXiv 2102.11378](https://arxiv.org/abs/2102.11378), §2) reports only survivors in review. Nothing on which test killed what, or at what cost.

**For todd:**

- (I) Pass 1 gives todd what PIT's ordering only approximates. Every mutant pass 2 detects was *not* detected by the mutated package's own tests: a set fact, not a ranking. That is a stronger claim than PIT's and needs no timing.
- "Only detected by X" is *not* known: on the warm path only X ran. The wording must say "detected by X", not "only by X".
- #238 (cheapest first plus `-failfast`) would turn `killers.json` into PIT's "approximately cheapest killer". It would also drop today's full cold-path row.

## 3. Delivering the hint

**Claude Code hooks** ([docs](https://code.claude.com/docs/en/hooks), read 2026-10-28):

- **PreToolUse:**
  - `additionalContext` is "String added to Claude's context alongside the tool result".
  - `permissionDecisionReason` on `"allow"` is "written to the debug log only". On `"deny"` it is shown to Claude.
  - `systemMessage` is a "Warning message shown to the user", not to the model.
  - Exit 0 stderr is never seen by Claude.
- **PostToolUse:** `additionalContext` works as above. `decision:"block"` "adds the `reason` next to the tool result".
- **Stop:**
  - `hookSpecificOutput.additionalContext` is "Non-error feedback for Claude", placed "at the end of the turn".
  - `decision:"block"` "prevents Claude from stopping". That is too strong for advice.
- **Cap:** `additionalContext` is "capped at 10,000 characters". Past that, Claude gets a file path and a 2,000-character preview, and "Claude Code doesn't ask Claude to read the file". The cap can't be raised.

**First-party guidance on extra context:**

- [Effective context engineering](https://www.anthropic.com/engineering/effective-context-engineering-for-ai-agents) (2025-09-29) on "context rot": "the smallest possible set of high-signal tokens that maximize the likelihood of some desired outcome".
- [Writing tools for agents](https://www.anthropic.com/engineering/writing-tools-for-agents) (2025-09-11): "return only high signal information", and make error responses "specific and actionable".
- [Best practices](https://code.claude.com/docs/en/best-practices): "piling on emphasis mostly makes Claude over-apply the rule. If it's a rule that can't bend, turn it into a hook".
- (I) A hint that is optional and repeats on every allow risks being over-applied mid-cycle. Keep it rare, short, and tied to one concrete action.

**How linters phrase non-blocking advice:**

- **SARIF 2.1.0 §3.27.10** `level: "note"`: "a minor problem or an opportunity to improve the code" ([OASIS](https://docs.oasis-open.org/sarif/sarif/v2.1.0/errata01/os/sarif-v2.1.0-errata01-os-complete.html)).
- **LSP 3.17** has the severity `Hint = 4` ([spec](https://microsoft.github.io/language-server-protocol/specifications/lsp/3.17/specification/)).
- **gopls v0.24.0** uses Hint "for analyzer diagnostics that do not indicate mistakes, but offer simplifications". "By their nature, hints should generally carry quick fixes", and they are "less intrusive than Info" ([analysis.go L93-L115](https://github.com/golang/tools/blob/gopls/v0.24.0/gopls/internal/settings/analysis.go#L93-L115)).
- **go/analysis** `SuggestedFix.Message` is "A verb phrase describing the fix… Example: 'Remove the surplus argument'" ([diagnostic.go](https://github.com/golang/tools/blob/v0.52.0/go/analysis/diagnostic.go#L9-L78)).
- **ESLint:** `"warn"` "doesn't affect exit code". `meta.type: "suggestion"` means "could be done in a better way but no errors will occur" ([rules](https://eslint.org/docs/latest/use/configure/rules), [custom rules](https://eslint.org/docs/latest/extend/custom-rules)).
- **Pattern:** a stable code, a severity below warning, one verb-phrase fix. That matches ADR 0002 / Q54 (code first, prose after).

## 4. Deterministic "slow" and "cheaper layer" in Go

**Measured time:**

- test2json `Elapsed float64 // seconds` "is set for 'pass' and 'fail' events. It gives the time elapsed for the specific test or the overall package test" ([main.go L37-L74, go1.26.10](https://github.com/golang/go/blob/go1.26.10/src/cmd/test2json/main.go#L37-L74)).
- It is a structured field, but its *value* is noisy (load, parallel units, `-cover`). A verdict must never depend on it. A ranking or threshold on it can flap between runs (I). Bazel's answer is a fuzzy range with headroom.

**Declared size:**

- Bazel sizes are small/medium/large/enormous with 60/300/900/3600 s. "Unit tests are considered 'small', integration tests 'medium', and end-to-end tests 'large' or 'enormous'". The default is medium ([common definitions](https://bazel.build/reference/be/common-definitions), [test encyclopedia](https://bazel.build/reference/test-encyclopedia)).
- rules_go `go_test` inherits that attribute ([test.bzl L498, v0.65.0](https://github.com/bazelbuild/rules_go/blob/v0.65.0/go/private/rules/test.bzl#L498)).
- Go itself has no size: only `testing.Short()` ([testing.go L745, go1.27.3](https://github.com/golang/go/blob/go1.27.3/src/testing/testing.go#L745)), and `//go:build integration`, which is a community convention not in the Go docs.

**Signals todd could compute per unit:**

| Signal | Source | Axis | Measured / static | Deterministic? |
|---|---|---|---|---|
| Detector is outside the mutated package | pass 2 happened at all; unit `Package` vs mutant's package | scope | measured (set membership) | yes |
| Import distance from the test package to the mutated package | `go list -deps -test -json`: `Imports`, `ForTest`, `TestImports`/`XTestImports` ([list.go L61-L121, L204-L216](https://github.com/golang/go/blob/go1.27.3/src/cmd/go/internal/list/list.go#L61-L121)). BFS over `Imports`, because `Deps` is flat (I). todd already has `DepsCommand` | scope | static | yes |
| Unit ran an instrumented child binary | count of distinct `covmeta.<hash>` and pids in `covcounters.<metahash>.<pid>.<nanotime>` in the unit's `GOCOVERDIR` ([cross-process-coverage.md](cross-process-coverage.md), [defs.go L335-L341](https://github.com/golang/go/blob/go1.27.3/src/internal/coverage/defs.go#L335-L341)) | size (SWE: >1 process) | measured | yes. Misses uninstrumented children, as the coverage map does |
| Packages and blocks the unit ran | coverage map `Ran` (cf. PIT's "Largest test … covered N blocks") | scope | measured | yes |
| Test imports `os/exec`, `net/http/httptest`, `net` | `TestImports` | size | static | deterministic, but a proxy: import ≠ use (I) |
| Unit wall time | `Elapsed` from the coverage-map run (unit alone) | cost | measured | the value is not; only show it or rank by it |

## Options for todd

**A. Allow hint from the live pass-2 result (for the agent)**

- **Data:** this check's `detected[i]` from `survivingAllTests`, plus per-unit `Elapsed`. `Elapsed` is newly kept from the coverage-map run (unit alone, the same field #238 needs for "cheapest first").
- **Trigger:** an allow after pass 2 in which ≥1 mutant was detected only in pass 2. Never on deny: there, the survivors are the message.
- **Wording:** cause code first, at most 3 lines, grouped by (mutated package, detecting unit) and sorted by `Elapsed`:
  `todd allow: refactor · after: green · hint/pass-2: 4 mutants in internal/check (check.go:158, :197, …) were not detected by internal/check's tests; TestCorpus/refactor-prod detected them (41.8 s). Write a test in internal/check that fails on one, and they move to pass 1.`
- **Deterministic?** The trigger and the "not detected by its own tests" claim, yes. The seconds are measured and shown only. No "only", because on the warm path only the last killer ran.
- **Cost:** a few hundred characters, far under the 10k cap.
- **Risks:**
  - Mid-cycle distraction.
  - Repetition on every edit of the same function. Dedupe per mutant ID within a cycle (I).
  - The Q58 question (open question 1).

**B. `todd report` for the human backlog** (like gotestsum `slowest` or RSpec `--profile`)

- **Data:** an append-only log of pass-2 detections per check: mutant ID, file, line, package, detecting unit, `Elapsed`, timestamp. `killers.json` can't serve this: it has no file and no cleanup.
- **Output:** one row per mutated package, aggregated:
  - mutants that went to pass 2;
  - their distinct detectors with `Elapsed`;
  - share of pass-2 time (RSpec's "% of total time");
  - import distance (detector package → mutated package);
  - whether the detector ran a child binary (covmeta count).

  Example:
  `cmd/todd  23 mutants → pass 2 in 9 checks · detectors: TestCorpus/* (12 units, median 38 s), TestScenario* (3, 6 s) · distance 1 · child binary: yes`
- **Trigger:** on demand only. No hook output.
- **Deterministic?** Counts and sets, yes. Times are aggregated measurements; use the median, as gotestsum does.
- **Fits:** "who it is for = human"; this is the #139 decision input, made routine.

**C. Budget-triggered escalation (Bazel style)**

- **Data:** the check's own pass-2 wall time against the check deadline (#82) or the 600 s hook limit.
- **Trigger:** pass 2 used more than a fixed share of the deadline. For a fuzzy range like Bazel's, use e.g. >50 % to start the hint and <30 % to stop it (I). Only then emit A's hint, or emit it once per turn through a **Stop** hook `additionalContext` (end of turn, not per edit).
- **Wording:** `todd hint/slow-gate: pass 2 took 212 s of this check's 600 s; 80 % of it was TestCorpus/* detecting mutants in cmd/todd. Tests in cmd/todd would detect them in pass 1.`
- **Deterministic?** The trigger compares a measured time, so it is not run-stable. Acceptable for a hint, never for a verdict.
- **Fits:** "only past a threshold". It keeps the hint silent on fast projects, which follows the context-rot guidance.

**D. No hint; fix the order only (#238)**

- Cheapest-first plus `-failfast` cuts the cost of D-category mutants without any advice. But it drops the full cold-path row (§2), and it makes `killers.json` the cheapest killer instead of the first killer.
- If A or B is wanted, record the full row (or at least "detected outside its package") *before* #238 lands, or keep pass-1-miss as the hint's only claim.

**Recommendation (I):** B first. It is human-facing, needs no verdict-path change, and its log is cheap. A behind C's threshold second, once open question 1 is settled. All of them need `Elapsed` kept from the coverage-map run, which #238 needs anyway.

## Open questions (mapped to #250)

1. **Is the hint actionable under todd's own rules?** (Who it is for.) Following it means writing a test that passes at once. Q58 allows that only if it "kills >= 1 mutant no test killed before" ([00-decisions.md Q58](../docs/decisions.md)). Q56 scopes test-edit mutation to "that package's tests". If Q58 uses the same scope, the hinted mutant counts as new and the test is allowed. If not, the agent hits `test-passes` ([transition.go L137](../internal/judge/transition.go)). Needs a scenario: a mutant detected only by a root-package test, then a new passing test in the mutated package → allow?
2. **When to hint.**
   - Choices: on allow (A, via the existing #173 channel), at Stop (C), or on demand (B).
   - Deny is ruled out: survivors come first there, and #114 owns deny hints.
   - Should it repeat for the same mutant ID across a cycle?
3. **What counts as "slow".**
   - Prior art offers three kinds of threshold: absolute (gotestsum 100 ms, Jest 5 s, Bazel's ranges), share of total (RSpec), and declared versus measured (Bazel).
   - todd's structural trigger (pass 2 happened) needs none of them. Is time only for ranking, or also a gate (C)?
   - Which `Elapsed`: the coverage-map run (alone, with `-cover`) or the pass-2 run (parallel, mutated, possibly failing early)? (I: the former is steadier.)
4. **Fit with other hints.**
   - #16/Q40 suggest a *tool op* for a denied hand edit, and #114 suggests a fix per survivor kind. This hint is about the *test suite*, not the edit, so give it its own code prefix (`hint/…`) and keep it out of deny reasons.
   - #217/#244 enrich allow and deny prose on red. They could share the 3-line budget with this one.
   - #238 changes what `killers.json` means (§2, D).
5. **Scope vs size** (SWE book). Should the hint name both, i.e. distance and child binary (B), or only scope (A)? Child-binary detection is deterministic only for instrumented Go children ([cross-process-coverage.md](cross-process-coverage.md)).
6. **Data lifetime.** `killers.json` has no cleanup and no file path. B needs its own log. Should entries expire when the mutant ID no longer reaches pass 2?
