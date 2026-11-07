# Does any mutation tool store one result per mutant × test, and reuse it when the set of tests differs?

On 2026-11-06 one test-file edit took 99 minutes. 51 of them were pass 2: 16 survivors each ran all of their 180–277 covering units, twice (after the edit, and before it). Q74's outcome store hits only when the whole command repeats, and the command lists every unit. The idea under consideration is to store one result per mutant × unit, on the same exact-tree key, so that the next edit's "before" run can reuse cells from the previous edit's "after" run even when the unit set differs. This note reads the tools' source again at their latest tags, plus Go's test cache, to see who does this, under which assumptions, and what goes wrong in the code. The baseline is [mutation-result-cache.md](mutation-result-cache.md); this note doesn't repeat it except where the code says something new.

**Short answer:**

- **No surveyed tool stores a reusable result per mutant × test on an exact-tree key.** Every tool stores one verdict per mutant.
  - Some keep per-test names *inside* that record: PIT's `killingTests`/`succeedingTests`, StrykerJS's `killedBy`/`coveredBy`, and Javalanche's per-test pass and fail lists. Those lists are inputs to a per-mutant decision, never reused one cell at a time.
  - Only ReMT (ISSTA 2012) reuses per (mutant, test) cell, and it does so across *changed* trees. Its code is not public (searched; see ReMT).
- **When the covering-test set differs, kills are reused but survivors are not.**
  - **Kills:** PIT and StrykerJS reuse a kill while one old killer is unchanged and still covering, whatever else changed in the test set.
  - **Survivors:** a survivor is reused only if no covering test was added or changed. When the set grows, both rerun *all* covering tests, not just the new ones (PIT: class-level coverage id; StrykerJS: `testFilter: coveredBy`).
  - mutmut and Stryker.NET don't look at new tests at all.
- **Exact-repeat reuse exists only by accident, through Go's own test cache.**
  - Gremlins, go-mutesting and mutago (todd's pass 1 included) run mutants without `-count=1`. Only ooze passes it.
  - Go caches only passing runs, so what can come back cached is a *survivor*.
  - The granularity is one whole `go test` package run per (test binary content, `-run`/`-timeout`/… args). There are no per-test cells.
- **No tool runs a mutant × test alone by default. All of them run a mutant's tests together in one process, mostly stopping at the first failure.**
  - Stryker.NET goes further and tests several mutants in one test session.
  - Independence is assumed, never checked at run time. StrykerJS's docs require tests to "run independently of each other and in random order". Javalanche ships a manual task to check that "the outcome of the tests should not depend on the execution order". mutmut switches off random-order plugins. cargo-mutants' docs require hermetic tests.
- **Go's test log is per process, not per test.**
  - It records `getenv`, `stat`, `open` and `chdir` made by the test process between the start and the end of `m.Run`. `open` is hashed by size, mode and mtime, not by content.
  - Only paths under the package's module root count.
  - `os.Environ` is not logged. A child process leaves only `open <executable>` and the `PATH` lookup's stats.
  - So #404's "files each test opened" can't come from one `go test` run of many tests (inference).
- **Contradictions with the earlier notes:**
  - Stryker.NET's reuse doesn't work the way its docs and the baseline say. The Since filter runs before the Baseline filter, so unchanged mutants are marked Ignored and never get the baseline status. A disk baseline also never matches, because the paths differ.
  - mutago does store something across runs: an opt-in survivor list.
  - Go mutation tools leave Go's test cache on, which the baseline missed.
  - mutmut's HISTORY claims caller invalidation that the code doesn't do.

Sources: shallow clones of the tags below, read on 2026-11-07, nothing built or run. Line links are to those tags. Docs and papers are marked as such. "(inference)" marks what I concluded from code without running it.

| Tool | Tag read | Date | Baseline tag | Relevant code changed? |
|---|---|---|---|---|
| PIT core | [1.30.2](https://github.com/hcoles/pitest/tree/1.30.2) | 2026-11-05 | 1.22.1 | history logic moved out; SPI left in core |
| pitest-history | [0.0.1](https://github.com/pitest/pitest-history/tree/0.0.1) (`0c7e06f`) | 2026-02-04 | main `6374d59` | no (README and pom only) |
| StrykerJS | [v10.1.1](https://github.com/stryker-mutator/stryker-js/tree/v10.1.1) | 2026-10-23 | same | — |
| Stryker.NET | [dotnet-stryker@5.0.0](https://github.com/stryker-mutator/stryker-net/tree/dotnet-stryker%405.0.0) | 2026-09-11 | stryker@4.14.0 | filters and helpers unchanged (diffed) |
| mutmut | [3.8.1](https://github.com/boxed/mutmut/tree/3.8.1) (tag, no GitHub release) | 2026-10-28 | 3.8.0 | no (diffed) |
| cargo-mutants | [v27.1.0](https://github.com/sourcefrog/cargo-mutants/tree/v27.1.0) | 2026-06-02 | same | — |
| Infection | [0.35.9](https://github.com/infection/infection/tree/0.35.9) | 2026-11-02 | 0.35.8 | no cache change; new timeout rule |
| Mull | [0.37.0](https://github.com/mull-project/mull/tree/0.37.0) | 2026-11-02 | 0.35.0 docs only | first code read; runner is now Rust |
| Gremlins | [v0.6.0](https://github.com/go-gremlins/gremlins/tree/v0.6.0) | 2025-12-06 | same | — |
| go-mutesting | [v2.3.1](https://github.com/avito-tech/go-mutesting/tree/v2.3.1) | 2025-12-26 | same | — |
| ooze | [v0.3.1](https://github.com/gtramontina/ooze/tree/v0.3.1) | 2023-05-04 | same | — |
| mutago | [v2.10.40](https://github.com/quality-gates/mutago/tree/v2.10.40); todd pins [v2.10.37](https://github.com/quality-gates/mutago/tree/v2.10.37) | 2026-10-26 / 2026-10-21 | v2.10.39 (grep only) | no (diffed) |
| Go | [go1.27.3](https://github.com/golang/go/tree/go1.27.3) | 2026-10-19 | go1.27.3 in test-result-cache.md | — |
| Javalanche | [`dd68852`](https://github.com/david-schuler/javalanche/tree/dd68852cf8b1891adc4827426005ff3d0afabda9) (no tags) | 2012-03-13 | not read | — |

## PIT 1.30.2 and pitest-history 0.0.1

**What is left in core.** The `History` interface stays: `initialize`, `limitTests`, `processCoverage`, `analyse` and `recordResult` ([History.java L10-L31](https://github.com/hcoles/pitest/blob/1.30.2/pitest-entry/src/main/java/org/pitest/mutationtest/History.java#L10-L31)). `limitTests` lets a plugin cut the tests the coverage run runs ([MutationCoverage.java L141-L163](https://github.com/hcoles/pitest/blob/1.30.2/pitest-entry/src/main/java/org/pitest/mutationtest/tooling/MutationCoverage.java#L141-L163)). Turning history on without a plugin throws an error ([ErroringHistoryFactory.java L13-L17](https://github.com/hcoles/pitest/blob/1.30.2/pitest-entry/src/main/java/org/pitest/mutationtest/incremental/ErroringHistoryFactory.java#L13-L17)). The plugin's analyser matches 1.22.1 core apart from imports and one change: reused results no longer carry `coveringTests` (diffed). The plugin builds against pitest 1.16.1 (pom.xml L26).

1. **Granularity and key.**
   - **Per mutant:** one record, `MutationIdentifier` → `MutationStatusTestPair`, Java-serialised and Base64-encoded ([ObjectOutputStreamHistory.java L43-L49](https://github.com/pitest/pitest-history/blob/0.0.1/src/main/java/org/pitest/mutationtest/incremental/ObjectOutputStreamHistory.java#L43-L49)).
   - **Per class:** a deep hash and a coverage id (L82-L99).
   - **The record's fields:** `numberOfTestsRun`, `status`, `killingTests`, `succeedingTests` and `coveringTests` ([MutationStatusTestPair.java L23-L66](https://github.com/hcoles/pitest/blob/1.30.2/pitest/src/main/java/org/pitest/mutationtest/MutationStatusTestPair.java#L23-L66)). Its javadoc says that without the full matrix, `killingTests` holds only the first killer and `succeedingTests` is empty (L80-L103).
   - **The coverage id** is a sum of the deep hashes of the test classes that cover the class, or 0 when none do ([CoverageData.java L122-L161](https://github.com/hcoles/pitest/blob/1.30.2/pitest-entry/src/main/java/org/pitest/coverage/CoverageData.java#L122-L161)).
2. **Survivors are reused** when the class deep hash and its coverage id are both unchanged ([IncrementalAnalyser.java L98-L102](https://github.com/pitest/pitest-history/blob/0.0.1/src/main/java/org/pitest/mutationtest/incremental/IncrementalAnalyser.java#L98-L102)). TIMED_OUT is reused whenever the class is unchanged (L78-L80). Every other status reruns (L104).
3. **Differing test sets.**
   - **Kills:** a kill is reused if one stored killer is still in `getTestsForClass(class)` and its test class is unchanged ([L82-L96, L106-L123](https://github.com/pitest/pitest-history/blob/0.0.1/src/main/java/org/pitest/mutationtest/incremental/IncrementalAnalyser.java#L82-L123)). That check is at *class* level, while the mutant's own test list comes from block coverage ([DefaultTestPrioritiser.java L33-L50](https://github.com/hcoles/pitest/blob/1.30.2/pitest-entry/src/main/java/org/pitest/mutationtest/build/DefaultTestPrioritiser.java#L33-L50)). So a killer that no longer reaches the mutant's block still counts (inference).
   - **Survivors:** any added or changed covering test class changes the sum, and the survivor reruns every covering test.
   - **No partial reuse:** no code reuses the result of one test while it runs only the rest.
4. **Exact repeat:** none. Nothing is keyed on all inputs. The JVM, jars, resources and config are not in any key.
5. **Isolation.**
   - **One minion JVM per mutation unit** (a group of mutants), with mutants run in sequence ([MutationTestUnit.java L70-L135](https://github.com/hcoles/pitest/blob/1.30.2/pitest-entry/src/main/java/org/pitest/mutationtest/build/MutationTestUnit.java#L70-L135)).
   - **Per mutant:** the class is hot-swapped in, then the covering tests run in one JVM ([MutationTestWorker.java L94-L164](https://github.com/hcoles/pitest/blob/1.30.2/pitest/src/main/java/org/pitest/mutationtest/execute/MutationTestWorker.java#L94-L164)). By default the run stops at the first failure ([L187-L222](https://github.com/hcoles/pitest/blob/1.30.2/pitest/src/main/java/org/pitest/mutationtest/execute/MutationTestWorker.java#L187-L222); [MultipleTestGroup.java L35-L44](https://github.com/hcoles/pitest/blob/1.30.2/pitest/src/main/java/org/pitest/testapi/execute/MultipleTestGroup.java#L35-L44)).
   - **`fullMutationMatrix`** (default false) runs every covering test and records each failing and passing test ([ConfigOption.java L170-L173](https://github.com/hcoles/pitest/blob/1.30.2/pitest-entry/src/main/java/org/pitest/mutationtest/config/ConfigOption.java#L170-L173); [CheckTestHasFailedResultListener.java L31-L63](https://github.com/hcoles/pitest/blob/1.30.2/pitest/src/main/java/org/pitest/mutationtest/execute/CheckTestHasFailedResultListener.java#L31-L63)). The tests still share one JVM and its static state, so those per-test cells are not independent observations (inference).
   - **Order dependence:** the code doesn't handle it. The FAQ names "a hidden order dependency" as a cause of a suite that isn't green (docs: [faq.markdown L65-L74](https://github.com/hcoles/pitest-site/blob/614bec6fd16670852e94c8cc03a002f6bf05db09/pages/faq.markdown#L65-L74)).

## StrykerJS v10.1.1

Paths are under [packages/core/src](https://github.com/stryker-mutator/stryker-js/tree/v10.1.1/packages/core/src).

1. **Granularity and key.**
   - **What a mutant record holds:** one record per mutant in the mutation-testing-elements report, with `status`, `statusReason`, `testsCompleted`, `killedBy[]` and `coveredBy[]` ([mutation-test-report-helper.ts L137-L162](https://github.com/stryker-mutator/stryker-js/blob/v10.1.1/packages/core/src/reporters/mutation-test-report-helper.ts#L137-L162)). A Timeout gets no `killedBy` (L147-L154).
   - **No per-test outcome is stored.** A survivor's `coveredBy` only implies that those tests passed (inference).
   - **Keys:** a mutant is `file@start-end\nmutator: replacement`, a test is `file@start\nname` ([incremental-differ.ts L580-L602](https://github.com/stryker-mutator/stryker-js/blob/v10.1.1/packages/core/src/mutants/incremental-differ.ts#L580-L602)).
   - **No hash:** validity comes from a text diff of the mutated and test files. The report is read without checking the Stryker version or config: "TODO: Validate against the schema or stryker version?" ([project-reader.ts L412](https://github.com/stryker-mutator/stryker-js/blob/v10.1.1/packages/core/src/fs/project-reader.ts#L412)).
2. **Survivors** (and every status other than Killed) are reused unless a covering test was added. A test whose span changed counts as added ([incremental-differ.ts L394-L436](https://github.com/stryker-mutator/stryker-js/blob/v10.1.1/packages/core/src/mutants/incremental-differ.ts#L394-L436), [L320-L341](https://github.com/stryker-mutator/stryker-js/blob/v10.1.1/packages/core/src/mutants/incremental-differ.ts#L320-L341)). A *removed* covering test never forces a rerun of a non-killed mutant (L456-L467).
3. **Differing test sets.**
   - **Tests absent from this run are carried forward as Success** with 0 ms: "Make sure that tests that didn't run this time around aren't forgotten" ([L140-L163](https://github.com/stryker-mutator/stryker-js/blob/v10.1.1/packages/core/src/mutants/incremental-differ.ts#L140-L163)).
   - **A survivor that gets a new covering test reruns all its covering tests** (`testFilter: coveredBy`, [mutant-test-planner.ts L100-L113](https://github.com/stryker-mutator/stryker-js/blob/v10.1.1/packages/core/src/mutants/mutant-test-planner.ts#L100-L113)). No per-test result is reused.
   - **Mocha and Tap report no test location**, so a whole file is one span, and any edit makes all its tests "added" ([L678-L686](https://github.com/stryker-mutator/stryker-js/blob/v10.1.1/packages/core/src/mutants/incremental-differ.ts#L678-L686)).
4. **Exact repeat:** none. `--force` reruns all (L172).
5. **Isolation.**
   - **Covering tests run together** in one runner call. Bail is on by default ([mocha-test-runner.ts L165-L209](https://github.com/stryker-mutator/stryker-js/blob/v10.1.1/packages/mocha-runner/src/mocha-test-runner.ts#L165-L209)), so `killedBy` is usually only the first killer (inference).
   - **Workers are reused across mutants** without limit by default (`maxTestRunnerReuse`, docs: [configuration.md L414-L420](https://github.com/stryker-mutator/stryker-js/blob/v10.1.1/docs/configuration.md#L414-L420)). The environment is reloaded only after a static mutant ([reload-environment-decorator.ts L33-L67](https://github.com/stryker-mutator/stryker-js/blob/v10.1.1/packages/core/src/test-runner/reload-environment-decorator.ts#L33-L67)).
   - **The assumption is written down** (docs): per-test coverage needs tests "able to run independently of each other and in random order" ([configuration.md L167](https://github.com/stryker-mutator/stryker-js/blob/v10.1.1/docs/configuration.md#L167)).

## Stryker.NET dotnet-stryker@5.0.0

Paths are under [src/Stryker.Core/Stryker.Core](https://github.com/stryker-mutator/stryker-net/tree/dotnet-stryker%405.0.0/src/Stryker.Core/Stryker.Core). Compared with 4.14.0, `MutantFilters/`, `Baseline/Utils/` and `JsonReport.cs` are unchanged (diffed). Only the disk and S3 baseline providers changed.

1. **Granularity and key.**
   - **What is stored:** the whole JSON report of the last run, as `baseline/<branch>` ([BaselineReporter.cs L25-L32](https://github.com/stryker-mutator/stryker-net/blob/dotnet-stryker%405.0.0/src/Stryker.Core/Stryker.Core/Reporters/BaselineReporter.cs#L25-L32)). `JsonMutant` has `CoveredBy`, `KilledBy` and `TestsCompleted`.
   - **What is reused:** only `Status` ([BaselineMutantFilter.cs L101-L118](https://github.com/stryker-mutator/stryker-net/blob/dotnet-stryker%405.0.0/src/Stryker.Core/Stryker.Core/MutantFilters/BaselineMutantFilter.cs#L101-L118)).
   - **Key:** the file, the original node's text and the mutator.
2. **Every status is copied,** Survived and Timeout included.
3. **Differing test sets:** there is no per-test reuse. Only *changed* test files reset mutants ([SinceMutantFilter.cs L52-L83, L118-L142](https://github.com/stryker-mutator/stryker-net/blob/dotnet-stryker%405.0.0/src/Stryker.Core/Stryker.Core/MutantFilters/SinceMutantFilter.cs#L52-L142)). New tests are not checked (inference).
4. **Exact repeat:** none.
5. **Isolation: mutants are mixed in one test session.**
   - **How the mixing works:** mutants whose covering tests don't overlap are tested in the same session ([MutationTestProcess.cs L172-L224](https://github.com/stryker-mutator/stryker-net/blob/dotnet-stryker%405.0.0/src/Stryker.Core/Stryker.Core/MutationTest/MutationTestProcess.cs#L172-L224)). The data collector switches the active mutant at each test start ([CoverageCollector.cs L203-L258](https://github.com/stryker-mutator/stryker-net/blob/dotnet-stryker%405.0.0/src/Stryker.DataCollector/CoverageCollector.cs#L203-L258)). So a test runs right after tests that faced a different mutant.
   - **The docs admit the risk** (docs): `disable-mix-mutants` is "useful when mixed mutants have unintended side effects" ([configuration.md L476-L482](https://github.com/stryker-mutator/stryker-net/blob/dotnet-stryker%405.0.0/docs/configuration.md#L476-L482)). Static initialisers run "only once during tests", and `perTestInIsolation` runs tests one by one (L455-L466).
   - **The MTP runner runs one mutant per session** "or grouping … would … falsely report them as survived" (MutationTestProcess.cs L174-L182).
   - **One flag has no reader:** `MustBeTestedInIsolation` is set ([CoverageAnalyser.cs L118-L119](https://github.com/stryker-mutator/stryker-net/blob/dotnet-stryker%405.0.0/src/Stryker.Core/Stryker.Core/CoverageAnalysis/CoverageAnalyser.cs#L118-L119)), but a grep finds nothing that reads it (inference, grep only).
   - **A session timeout** makes every mutant in it Timeout ([Mutant.cs L34-L56](https://github.com/stryker-mutator/stryker-net/blob/dotnet-stryker%405.0.0/src/Stryker.Core/Stryker.Core/Mutants/Mutant.cs#L34-L56)).
7. **Contradicts the baseline** (code read; not run):
   - **Filter order.** Filters run in enum order, and `Since` (6) comes before `Baseline` (7) ([MutantFilter.cs L3-L23](https://github.com/stryker-mutator/stryker-net/blob/dotnet-stryker%405.0.0/src/Stryker.Core/Stryker.Core/MutantFilters/MutantFilter.cs#L3-L23)). Since marks the mutants of unchanged files Ignored ([SinceMutantFilter.cs L72](https://github.com/stryker-mutator/stryker-net/blob/dotnet-stryker%405.0.0/src/Stryker.Core/Stryker.Core/MutantFilters/SinceMutantFilter.cs#L72)). The broadcast filter then drops them from the following filters ([BroadcastMutantFilter.cs L18-L37](https://github.com/stryker-mutator/stryker-net/blob/dotnet-stryker%405.0.0/src/Stryker.Core/Stryker.Core/MutantFilters/BroadcastMutantFilter.cs#L18-L37)).
     - So the baseline status reaches only the mutants Since kept, which are the changed ones. The docs (and the baseline note) say the reverse: "For unchanged mutants the previous result is reused".
     - Upstream issue [#1803](https://github.com/stryker-mutator/stryker-net/issues/1803) (open) reports part of this.
   - **Path mismatch.** The report keys files by `FullPath` ([JsonReport.cs L62-L68](https://github.com/stryker-mutator/stryker-net/blob/dotnet-stryker%405.0.0/src/Stryker.Core/Stryker.Core/Reporters/Json/JsonReport.cs#L62-L68)), but the filter looks them up by `RelativePath` (BaselineMutantFilter.cs L71-L76). So a disk baseline that Stryker wrote never matches. Issues [#3892](https://github.com/stryker-mutator/stryker-net/issues/3892) and [#3725](https://github.com/stryker-mutator/stryker-net/issues/3725) report it.

## mutmut 3.8.1

1. **Granularity and key.**
   - **What is stored:** one exit code per mutant, in `mutants/<file>.meta` as `exit_code_by_key`, `hash_by_function_name` and durations ([data.py L97-L133](https://github.com/boxed/mutmut/blob/3.8.1/src/mutmut/mutation/data.py#L97-L133)).
   - **Key:** the mutant name, guarded by a 12-character prefix of the SHA-256 of the function's `ast.dump` ([file_mutation.py L43-L61](https://github.com/boxed/mutmut/blob/3.8.1/src/mutmut/mutation/file_mutation.py#L43-L61)).
   - **No test identity is stored:** "TODO: we should be able to get information on which tests killed mutants" ([`__main__.py` L947](https://github.com/boxed/mutmut/blob/3.8.1/src/mutmut/__main__.py#L947)).
   - **Per-test data is used only to select tests:** `tests_by_mangled_function_name` and `duration_by_test` ([stats.py L107-L147](https://github.com/boxed/mutmut/blob/3.8.1/src/mutmut/stats.py#L107-L147)).
2. **Survivors and timeouts are reused:** "otherwise let the result stand" ([L1028-L1030](https://github.com/boxed/mutmut/blob/3.8.1/src/mutmut/__main__.py#L1028-L1030)). Timeouts reset only when the `timeout` config group changes. The `test_execution` or `test_selection` groups reset everything ([L624-L655](https://github.com/boxed/mutmut/blob/3.8.1/src/mutmut/__main__.py#L624-L655)).
3. **Differing test sets:** new tests only trigger stats collection ([L658-L698](https://github.com/boxed/mutmut/blob/3.8.1/src/mutmut/__main__.py#L658-L698)). A cached survivor stays even when a new test covers its function (inference).
4. **Exact repeat:** none. Reuse is per mutant, on the function hash alone.
5. **Isolation.**
   - **One forked child per mutant** runs all its covering tests in one `pytest -x`, fastest first ([isolation.py L848-L871](https://github.com/boxed/mutmut/blob/3.8.1/src/mutmut/workers/isolation.py#L848-L871)).
   - **Random-order plugins are switched off:** `-p no:randomly -p no:random-order` ([harness.py L139-L145](https://github.com/boxed/mutmut/blob/3.8.1/src/mutmut/runners/harness.py#L139-L145)). No comment says why. It reads as a guard against order effects (inference).
7. **HISTORY doesn't match the code.** HISTORY 3.7.0 says callers are invalidated when a callee changes ([HISTORY.rst L63](https://github.com/boxed/mutmut/blob/3.8.1/HISTORY.rst#L63)). The code records the edges ([stats.py L150-L173](https://github.com/boxed/mutmut/blob/3.8.1/src/mutmut/stats.py#L150-L173)), but it discards the result ([`__main__.py` L677-L679](https://github.com/boxed/mutmut/blob/3.8.1/src/mutmut/__main__.py#L677-L679)) and resets no caller's exit code. The baseline's "changes to called functions reset nothing" holds.

## cargo-mutants v27.1.0

1. **Granularity and key:** a mutant name, `file:line:col: description` ([mutant.rs L158-L176](https://github.com/sourcefrog/cargo-mutants/blob/v27.1.0/src/mutant.rs#L158-L176)), written into text lists. `--iterate` reads `caught.txt`, `unviable.txt` and `previously_caught.txt` ([output.rs L272-L290](https://github.com/sourcefrog/cargo-mutants/blob/v27.1.0/src/output.rs#L272-L290)). The union is written back, so "caught" builds up forever, across any change ([main.rs L615-L619](https://github.com/sourcefrog/cargo-mutants/blob/v27.1.0/src/main.rs#L615-L619)).
2. **Survivors and timeouts are never reused.**
3. **Differing test sets:** there is no test data at all.
4. **Exact repeat:** none.
5. **Isolation:** each mutant runs `cargo test` or `nextest` on its whole package ([cargo.rs L96-L164](https://github.com/sourcefrog/cargo-mutants/blob/v27.1.0/src/cargo.rs#L96-L164)). The docs say tests must be hermetic, and that flaky or external-state tests give wrong conclusions (docs: [limitations.md L5-L7](https://github.com/sourcefrog/cargo-mutants/blob/v27.1.0/book/src/limitations.md#L5-L7)).

## Infection 0.35.9

1. **No cross-run result cache, and no mutant × test matrix.** `killedBy` exists only in the HTML report, parsed from output ([StrykerHtmlReportBuilder.php L334-L345](https://github.com/infection/infection/blob/0.35.9/src/Reporter/Html/StrykerHtmlReportBuilder.php#L334-L345)).
   - **The PHPUnit result cache only orders tests.** It is kept per mutant hash with `executionOrder=defects` ([XmlConfigurationManipulator.php L131-L158](https://github.com/infection/infection/blob/0.35.9/src/TestFramework/PhpUnit/Config/XmlConfigurationManipulator.php#L131-L158)), kept 30 days on purpose ([CleanUpAfterMutationTestingFinishedSubscriber.php L56-L74](https://github.com/infection/infection/blob/0.35.9/src/Event/Subscriber/CleanUpAfterMutationTestingFinishedSubscriber.php#L56-L74)).
   - **That hash has no file content in it:** it is MD5 of the path, mutator, index and positions ([Mutation.php L202-L215](https://github.com/infection/infection/blob/0.35.9/src/Mutation/Mutation.php#L202-L215)). Harmless, since the cache only orders (inference).
2. **New in 0.35.9: a timeout can count as SKIPPED.** When the covering tests' nominal time already reaches the limit, the timeout "is not a sign of an infinite loop" ([TestFrameworkMutantExecutionResultFactory.php L102-L139](https://github.com/infection/infection/blob/0.35.9/src/Mutant/TestFrameworkMutantExecutionResultFactory.php#L102-L139)). This is relevant to Q77.
5. **Isolation.**
   - **One PHPUnit process per mutant:** it runs the covering test files, fastest first, with `stopOnDefect` ([MutationConfigBuilder.php L76-L127](https://github.com/infection/infection/blob/0.35.9/src/TestFramework/PhpUnit/Config/Builder/MutationConfigBuilder.php#L76-L127); [XmlConfigurationManipulator.php L165-L175](https://github.com/infection/infection/blob/0.35.9/src/TestFramework/PhpUnit/Config/XmlConfigurationManipulator.php#L165-L175)).
   - **The project's own order setting is lost:** `executionOrder=defects` overwrites it, so a `random` or `depends` order is replaced (L140; inference).

## Mull 0.37.0 (code, not docs)

1. **Granularity and key.**
   - **One SQLite row per mutant per test-program run.** Repeated runs into the same file append rows ([sqlite_reporter.rs L9-L128](https://github.com/mull-project/mull/blob/0.37.0/rust/mull-reporters/src/sqlite_reporter.rs#L9-L128)).
   - **The key** is the mutant id `mutator:file:begin:end` ([mutant.rs L47-L98](https://github.com/mull-project/mull/blob/0.37.0/rust/mull-state/src/mutant.rs#L47-L98)). It holds no code hash and no test-binary hash.
2. **/ 4. No reuse across runs.** The runner never reads a previous report ([mull-runner.rs L116-L297](https://github.com/mull-project/mull/blob/0.37.0/rust/mull-tools/mull-runner.rs#L116-L297)). `use_cache` is only in the archived docs, and it cached object files.
3. **Differing test sets: an offline merge.**
   - **How it merges:** `mull-reporter` merges the rows of several test programs per mutant and keeps the "strongest" status: Failed > Crashed > Timedout > … > Passed. Its comment: "In cases when the same mutant is run against different tests we are only concerned with a single most appropriate execution result" ([state_restoration.rs L64-L106](https://github.com/mull-project/mull/blob/0.37.0/rust/mull-state/src/state_restoration.rs#L64-L106)).
   - **No version check:** nothing ties a row to a code version (inference).
5. **Isolation:** each mutant runs the whole test program in its own process, with env `<mutant_id>=1` ([runner.rs L63-L90](https://github.com/mull-project/mull/blob/0.37.0/rust/mull-tools/runner.rs#L63-L90)).

## Go mutation tools

None of them stores its own result. Three of them leave Go's test cache on for mutant runs:

| Tool | Mutant run | `-count=1`? | Tests per mutant |
|---|---|---|---|
| Gremlins v0.6.0 | file mutated in a per-worker module copy; `go test -timeout -failfast <pkg>` ([executor.go L160-L242](https://github.com/go-gremlins/gremlins/blob/v0.6.0/internal/engine/executor.go#L160-L242)) | no | whole package |
| go-mutesting v2.3.1 | file swapped in the real tree; `go test -timeout <pkg>` ([main.go L449-L470](https://github.com/avito-tech/go-mutesting/blob/v2.3.1/cmd/go-mutesting/main.go#L449-L470)) | no | whole package |
| ooze v0.3.1 | fresh symlink tree per mutant; `go test -count=1 ./...` ([release.go L51](https://github.com/gtramontina/ooze/blob/v0.3.1/release.go#L51)) | **yes** | whole module |
| mutago v2.10.40 | `go test -overlay -timeout -vet=off -failfast [-run]` ([gotest.go L83-L145](https://github.com/quality-gates/mutago/blob/v2.10.40/internal/engine/gotest.go#L83-L145)) | only baseline and coverage runs ([testflags.go L51-L56](https://github.com/quality-gates/mutago/blob/v2.10.40/internal/engine/testflags.go#L51-L56)) | package, or covering tests with `--per-test` |

- **What Go's cache does here.** Go stores only passing runs (next section), so a cached hit is a survivor. The overlay is part of the build key: `fileHash` reads `fsys.Actual` ([buildid.go L389-L390](https://github.com/golang/go/blob/go1.27.3/src/cmd/go/internal/work/buildid.go#L389-L390)). So each mutant gets its own test binary ID (inference).
- **Hits are rare in Gremlins.** Its workdirs are fresh temp dirs, and without `-trimpath` the dir is in the build key ([exec.go L298-L303](https://github.com/golang/go/blob/go1.27.3/src/cmd/go/internal/work/exec.go#L298-L303)). Hits are unlikely there (inference).
- **Gremlins' timeout baseline can come from a cached run** (inference). It is timed on a `go test -cover` run that is also cached ([coverage.go L144-L164](https://github.com/go-gremlins/gremlins/blob/v0.6.0/internal/coverage/coverage.go#L144-L164)). mutago fixed that class of bug in v2.9.3: "Adaptive timeout baselines now bypass Go's test-result cache" ([CHANGELOG L287](https://github.com/quality-gates/mutago/blob/v2.10.40/CHANGELOG.md#L287)).
- **mutago's stored ids.**
  - **The mutant `id`** is MD5 over the file, mutator, removed lines and added lines, plus the occurrence index. There are no line numbers in it ([baseline.go L46-L70](https://github.com/quality-gates/mutago/blob/v2.10.40/internal/baseline/baseline.go#L46-L70); [mutantid.go L15-L39](https://github.com/quality-gates/mutago/blob/v2.10.40/internal/engine/mutantid.go#L15-L39)).
  - **The report** has no per-test field and no timeout outcome ([report.go L18-L66](https://github.com/quality-gates/mutago/blob/v2.10.40/internal/models/report.go#L18-L66)). A test timeout exits 1 and is recorded as Killed ([engine.go L1831-L1856](https://github.com/quality-gates/mutago/blob/v2.10.40/internal/engine/engine.go#L1831-L1856)); this confirms #410.
  - **The one thing stored across runs:** the opt-in `mutago-baseline.json`, a list of "known-surviving mutants" by `id`. It only filters the escaped gate, and every mutant still runs ([baseline.go L1-L35, L99-L113](https://github.com/quality-gates/mutago/blob/v2.10.40/internal/baseline/baseline.go#L1-L113)).
- **Isolation:** all four run a package's tests together in one binary. None has code or comments about test order.

## Go's test cache (go1.27.3)

[test-result-cache.md](test-result-cache.md) already cited this code at go1.27.3. This section rechecks it line by line and adds what matters for per-test reuse.

**What is cached.**
- **Only passing package runs.** `saveOutput` is called only when the run succeeded ([test.go L1722-L1742](https://github.com/golang/go/blob/go1.27.3/src/cmd/go/internal/test/test.go#L1722-L1742)), and a hit must end in an `ok` line (L1985-L1991). A failing run is never reused.
- **One entry per whole `go test` package run.** No per-test entry exists. `go test` with no package list never caches, and neither does a package outside any module, GOPATH or GOROOT ([L1794-L1812](https://github.com/golang/go/blob/go1.27.3/src/cmd/go/internal/test/test.go#L1794-L1812)).

**Key, level 1: `testID`.**
- **Fields:** a hash of the test binary ID (first the link action ID, then the binary's content ID, [L1570-L1580](https://github.com/golang/go/blob/go1.27.3/src/cmd/go/internal/test/test.go#L1570-L1580)), the cacheable args and the `-exec` wrapper: `"test binary %s args %q execcmd %q"` ([L1907-L1909](https://github.com/golang/go/blob/go1.27.3/src/cmd/go/internal/test/test.go#L1907-L1909)).
- **Which flags count:** `-test.run`, `-skip`, `-timeout`, `-failfast`, `-v`, `-cpu`, `-parallel`, `-short`, `-benchtime`, `-list` and `-fullpath` go into the key. `-coverprofile` and `-outputdir` are allowed but not keyed. Any other flag turns caching off ([L1841-L1880](https://github.com/golang/go/blob/go1.27.3/src/cmd/go/internal/test/test.go#L1841-L1880)).
- **So the `-run` set and the `-timeout` value are both in the key.** A subset run or a different timeout misses. The docs' "reused regardless of -timeout" means a cached run can't time out, not that the value is ignored (L135-L140; inference from L1866).
- **Hash:** SHA-256 ([hash.go L82-L83](https://github.com/golang/go/blob/go1.27.3/src/cmd/go/internal/cache/hash.go#L82-L83)).

**Key, level 2: `testInputsID`, from the test log of the last run under that `testID`** ([L1919-L1942](https://github.com/golang/go/blob/go1.27.3/src/cmd/go/internal/test/test.go#L1919-L1942); [`computeTestInputsID` L2018-L2076](https://github.com/golang/go/blob/go1.27.3/src/cmd/go/internal/test/test.go#L2018-L2076)):
- **Env:** `GODEBUG` always (L2021-L2022). `getenv NAME` hashes the current value or its absence.
- **`chdir`:** stat and lstat of the dir. It also sets the base for later relative paths.
- **`stat`:** stat plus lstat ([`hashStat` L2133-L2150](https://github.com/golang/go/blob/go1.27.3/src/cmd/go/internal/test/test.go#L2133-L2150)).
- **`open`:** size, mode, mtime and is-dir. A directory adds the same for every entry. File content is never hashed: "assume the mtime and size … are good enough". A file younger than 2 s makes the run uncacheable ([`hashOpen` L2090-L2131](https://github.com/golang/go/blob/go1.27.3/src/cmd/go/internal/test/test.go#L2090-L2131)). A missing file hashes as its error, so a file that appears later invalidates the entry.
- **The module-root restriction:** a `stat` or `open` path outside `a.Package.Root` is skipped (L2047-L2063). `Root` is the "Go root, Go path dir, or module root dir containing this package" ([load/pkg.go L74](https://github.com/golang/go/blob/go1.27.3/src/cmd/go/internal/load/pkg.go#L74)). So it is the package's own module only. The module cache, another module of a workspace, `/tmp` and `$HOME` are not checked (inference).

**What writes the log.**
- **The flag:** `go test` passes `-test.testlogfile`, unless caching is off or an `-exec` wrapper is set ([L1591-L1595](https://github.com/golang/go/blob/go1.27.3/src/cmd/go/internal/test/test.go#L1591-L1595)). With `-exec` there is no log, and `saveOutput` returns before saving anything ([L2174-L2184](https://github.com/golang/go/blob/go1.27.3/src/cmd/go/internal/test/test.go#L2174-L2184)). So `-exec` turns caching off (inference).
- **When logging runs:** the logger is installed in `m.before()` and cut in `m.after()` ([testing.go L2593-L2594, L2816-L2834](https://github.com/golang/go/blob/go1.27.3/src/testing/testing.go#L2593-L2594); [testdeps/deps.go L117-L138](https://github.com/golang/go/blob/go1.27.3/src/testing/internal/testdeps/deps.go#L117-L138)). Reads in `init` or in `TestMain` before `m.Run` are not logged (inference from the order).
- **A log line is `op name`, with no test name** ([deps.go L99-L113](https://github.com/golang/go/blob/go1.27.3/src/testing/internal/testdeps/deps.go#L99-L113)). The log can't say which test opened what.
- **The hooks:**
  - env: `os.Getenv` and `os.LookupEnv` ([env.go L101-L114](https://github.com/golang/go/blob/go1.27.3/src/os/env.go#L101-L114));
  - files: `os.OpenFile`, `openDir`, `os.Stat`/`Lstat`, `os.Chdir` and `os.Root` ([file.go L411, L427](https://github.com/golang/go/blob/go1.27.3/src/os/file.go#L411); [stat.go L11-L26](https://github.com/golang/go/blob/go1.27.3/src/os/stat.go#L11-L26); [root.go L83](https://github.com/golang/go/blob/go1.27.3/src/os/root.go#L83)).
- **What is not logged:**
  - `os.Environ` ([env.go L139-L141](https://github.com/golang/go/blob/go1.27.3/src/os/env.go#L139-L141));
  - raw `syscall` opens, cgo and the network (inference: no hook in those paths);
  - embedded files, which are build inputs instead.

**Child processes.**
- **Only the executable leaves a trace.** `os.StartProcess` logs `open <executable>` and nothing else ([exec.go L271-L274](https://github.com/golang/go/blob/go1.27.3/src/os/exec.go#L271-L274)). `exec.Command`'s `LookPath` adds `getenv PATH` and a `stat` for each candidate path ([lp_unix.go L22-L23, L60](https://github.com/golang/go/blob/go1.27.3/src/os/exec/lp_unix.go#L60)).
- **The child gets the whole environment** through `syscall.Environ`, which is not logged ([exec.go L1211-L1218](https://github.com/golang/go/blob/go1.27.3/src/os/exec/exec.go#L1211-L1218); [execenv_default.go L17](https://github.com/golang/go/blob/go1.27.3/src/internal/syscall/execenv/execenv_default.go#L17)).
- **The child has no logger,** so its own reads never reach the key.
- **For the go tool and temp binaries:** `go` sits outside the module root, so even its `open` is skipped. A binary built into `t.TempDir()` is skipped for the same reason.

**Invalidation.** There are four ways a cached result goes away:
- **A different binary or args** gives a new `testID`.
- **A logged input changes** its value or stat, which gives a new `testInputsID`.
- **`go clean -testcache`** writes `testexpire.txt`; older entries are ignored ([L855-L866](https://github.com/golang/go/blob/go1.27.3/src/cmd/go/internal/test/test.go#L855-L866), [L1979-L1984](https://github.com/golang/go/blob/go1.27.3/src/cmd/go/internal/test/test.go#L1979-L1984)).
- **The build cache trims it by age.**

Nothing else is checked.

## ReMT and Javalanche

- **ReMT (paper; no public code found).**
  - Searched: GitHub ("regression mutation testing", "remt"), Lingming Zhang's repos, and the web. The UT dissertation (ZHANG-DISSERTATION-2014.pdf) returned 403. The tech-report link is still dead.
  - From the [paper](https://userweb.cs.txstate.edu/~rp31/papersSSE/regrMuteTest.pdf): the stored result is a full matrix M × T → {U, E, N, K} (Def. 2.1). Reuse is per cell, so a survivor cell (N) is reused per test.
  - New tests and U cells run (Alg. 1, lines 9-19). This is the only design that reuses across differing test sets.
  - The paper doesn't discuss isolation. Def. 2.1 treats a cell as independent of the other tests (inference).
- **Javalanche** (code; ReMT extends it).
  - **What it stores:** per mutant, one `MutationTestResult` with per-test failure, error and pass lists (name, touched, duration), in a database ([MutationTestResult.java L63-L79](https://github.com/david-schuler/javalanche/blob/dd68852cf8b1891adc4827426005ff3d0afabda9/src/main/java/de/unisb/cs/st/javalanche/mutation/results/MutationTestResult.java#L63-L79); [TestMessage.java L58-L74](https://github.com/david-schuler/javalanche/blob/dd68852cf8b1891adc4827426005ff3d0afabda9/src/main/java/de/unisb/cs/st/javalanche/mutation/results/TestMessage.java#L58-L74)).
  - **How tests run:** one at a time in one JVM, each under its own timeout and with its own result ([MutationTestDriver.java L589-L632](https://github.com/david-schuler/javalanche/blob/dd68852cf8b1891adc4827426005ff3d0afabda9/src/main/java/de/unisb/cs/st/javalanche/mutation/runtime/testDriver/MutationTestDriver.java#L589-L632)).
  - **Test independence is a precondition, checked by hand:** "Run the tests multiple times in different order. The outcome of the tests should not depend on the execution order." ([javalanche-tasks.xml L105](https://github.com/david-schuler/javalanche/blob/dd68852cf8b1891adc4827426005ff3d0afabda9/src/main/resources/javalanche-tasks.xml#L105)). A `check-tests-permuted` mode shuffles the tests (MutationTestDriver.java L298-L331).

## Comparison

| Tool | Granularity of a stored result | Key | Survivors reused? | Reuse across differing test sets? | Isolation assumption | Source tag |
|---|---|---|---|---|---|---|
| PIT + history | per mutant (killer and passer lists inside) | mutant id + class deep hash (Adler32 sums) + coverage id (sum of covering test-class hashes) | yes, if class and coverage id unchanged | kill: yes, one unchanged killer still covering the class; survivor: no, reruns all | tests share one JVM per mutant; no check | 1.30.2, history 0.0.1 |
| StrykerJS | per mutant (`killedBy`, `coveredBy`) | file+span+mutator+replacement; test = file+start+name; text diff | yes, unless a covering test is added or changed | kill: yes; survivor: reruns all covering tests; absent tests carried as Success | all covering tests in one reused worker; docs require independence | v10.1.1 |
| Stryker.NET | per mutant (status only) | file + node text + mutator | yes, every status (in practice blocked, see above) | no per-test reuse; only changed test files reset | several mutants per test session | dotnet-stryker@5.0.0 |
| mutmut | per mutant exit code | function AST hash (SHA-256 prefix) | yes, timeouts too | new tests ignored | covering tests in one `pytest -x`; random order off | 3.8.1 |
| cargo-mutants | caught or unviable name list | `file:line:col: description` | no | no test data | whole package per mutant; docs: hermetic | v27.1.0 |
| Infection | none (order hints only) | — | — | — | covering files in one PHPUnit, stop on defect | 0.35.9 |
| Mull | per mutant per program run, merged offline | `mutator:file:begin:end` | no reuse | offline merge: strongest status wins | whole program per mutant | 0.37.0 |
| Gremlins, go-mutesting, mutago | none of their own; Go's cache stores passes | Go's key (below) | implicitly, via Go's cache | no | package per mutant, one binary | v0.6.0, v2.3.1, v2.10.40 |
| ooze | none | — | — | — | whole module, `-count=1` | v0.3.1 |
| Go test cache | per package run (`ok` only) | binary ID + `-run`/`-timeout`/… + exec; then logged env, stat and open (size, mtime) under module root | passes only | no: the `-run` set is in the key | one process; the log has no per-test attribution | go1.27.3 |
| ReMT (paper) | per mutant × test cell | mapped mutant + test identity; dynamic and static reachability of changes | yes, per cell | yes, per cell; new tests run | not discussed; cells assumed independent | ISSTA 2012 |
| Javalanche | per mutant, per-test lists | mutant in DB | no cross-run reuse found | — | one test at a time in one JVM; order independence checked by hand | `dd68852` |

## What this means for todd

**Nobody stores per mutant × test on an exact-tree key.** The pieces exist separately:
- ReMT reuses per cell, but on changed trees, with a static analysis to make that safe.
- Go reuses on an exact key, but per whole run.

todd's idea combines the strict key with the fine cell. The exact-tree key removes ReMT's whole staleness problem: the before tree is byte-identical to the previous after tree, so no change analysis is needed (inference). What is left is the one assumption every tool makes and none checks: that a test's result doesn't depend on which other tests ran with it.

**Pitfalls the code shows:**

1. **Company.**
   - todd runs a mutant's units together. `UnitsCommand` gives one `go test -count=1` per pattern group, no `-failfast` (`internal/lang/golang/units.go` L56-L87).
   - A cell taken from a run of 277 units, reused in a run of 180, assumes no pollution between tests in one binary.
   - Every tool assumes this, and the careful ones say so: StrykerJS's docs, Javalanche's manual permuted-run check, mutmut turning random order off. Stryker.NET's `disable-mix-mutants` shows the effect is real enough to need a switch.
   - This fits the accepted gap for order-dependent tests (memory *optimise-for-good-practice*). It should still be recorded as an assumption of the cell store, not left implicit.
2. **Only units that ran and reported get a cell.**
   - Bail and fail-fast leave the rest unrun: PIT's default, StrykerJS's bail, `pytest -x`, mutago's `-failfast`. PIT's javadoc warns that `succeedingTests` is empty unless the full matrix runs.
   - A unit that didn't run must not be stored as passed. StrykerJS's "absent tests carried as Success" is exactly the wrong move for a guard.
   - todd has no fail-fast in pass 2, and per-unit results come from structured events (`Outcome.Units`), so cells can come straight from them. A unit missing from the events gets no cell.
3. **Composing a verdict from cells.**
   - The rule: detected if any covering unit's cell failed; survived only if *every* covering unit has a passing cell (ReMT's matrix; Mull's "strongest status" merge is the same OR).
   - When cells are missing, run only those units. That run is new company for them (pitfall 1).
4. **Run-level failures are not cells.**
   - A timeout kills the process, so the other units in it have no result: a Stryker.NET session timeout marks every mutant in it Timeout. Q74 already doesn't store timeouts. For cells, drop the whole process's results, not only the unit that hung.
   - A build failure, a panic in `init` or `TestMain`, or a "no tests ran" belongs to the package run, not to a unit. Store no cells for it.
5. **The command part of the key.**
   - Q74 keys on the whole command, minus the timeout. A cell key needs the unit's own command shape instead (package, unit, flags).
   - The `-run` pattern of a group can run extra tests (`UnitsCommand`'s doc). The cell is the unit's result from the events, whatever else matched.
   - Go keeps `-timeout` in its key. todd leaving it out is fine as long as timed-out runs are never stored (inference).
6. **Env.** Go always hashes `GODEBUG` plus every variable the process read. Q74's debt (the host env that tools inherit isn't in the key) carries over to cells unchanged.
7. **Go's cache already serves survivors in pass 1** (inference, not measured).
   - todd runs mutago with `GOFLAGS=-trimpath` and no `-count=1` (`internal/lang/golang/mutation.go` L22), with `GOCACHE` on the persistent `todd-go` volume (`compose.yaml`). mutago adds `-count=1` only to its baseline and coverage runs.
   - So a mutant run whose binary, `-run`/`-timeout` args and logged inputs repeat can come back "(cached)" and be reported as escaped.
   - That key is narrower than Q74's: it covers the package closure plus logged files, not children (the #128 gap).
   - A stale cached pass gives a survivor, which costs a false block, not a hidden bug. Pass 2 reruns with `-count=1`.
   - mutago's adaptive `-timeout` value is in Go's key and likely changes between runs, so hits may be rare.
   - Worth a measurement, or `-count=1` in todd's mutago flags for determinism. That decision is the maintainer's.
8. **#404 (keys from the files each test opened) can't use one shared run.**
   - The test log is per process, carries no test names, starts at `m.Run` (so `TestMain` setup is invisible), checks only paths under the package's module root, and trusts size and mtime.
   - A child leaves only `open <exe>`, and it gets `os.Environ`, which is unlogged.
   - Per-test file sets need one process per test and still miss children (inference). That is the same blind spot as before, now confirmed in code.

## Gaps

- **ReMT:** no implementation is public. The dissertation PDF returned 403. Its correctness proof is unread.
- **Stryker.NET:** the filter-order and path findings come from reading code and issue texts. They were not run.
- **todd's pass-1 cache hits:** whether Go's test cache actually hits under todd was not measured. The stale-survivor scenario is inference.
- **Not read:** arcmutate history (closed source); Javalanche's storage of results across runs, beyond the entity classes; Major, LittleDarwin, PIT's Kotlin or other plugins.
- **Not measured:** how often a test's outcome changes with its company in todd's own suite. A run of each pass-2 unit alone against its result in the group, on the 2026-11-06 edit, would answer it.
