# Prior art for a moving baseline in test selection

Question (2026-12-22, for #1633): todd picks the affected tests of a check by diffing with the tree of the last green check. After one wide edit the same tests rerun on every check until one ends green. The fix under discussion stores each test's result with the tree it belongs to after every complete run, also a red or denied one (a "proven map"), and picks the affected tests against the nearest such tree. Failed tests always rerun. Attribution stays on the last green (ADR 0011). Which other tools work in this space, what do they measure a change against, and does a failed or partial run move that baseline?

This note holds only what the earlier notes do not have. Section 3 lists, per tool, the note that already covers it. Decisions it builds on: Q64, Q66, Q74, Q88, Q96, Q115 in `docs/decisions.md`. (I) marks an inference.

**Short answer:**

- **Closest: Datadog Test Impact Analysis, Vitest `--since-last-run` (new in v5.1.0) and pytest-testmon.** All three measure each test against a stored record of that test, not against one tree for the whole suite. Datadog searches all past runs for one where the test passed and its covered files are identical to now. Vitest and testmon keep each test's own last run.
- **None of them lets a failed result stand as proof.** Datadog ignores failed runs. Vitest reruns a failed file "until it passes". testmon reruns failed tests and still stores their new fingerprints. Only Ekstazi's default skips a test that failed and whose dependencies did not change.
- **Nothing is reusable from Go beyond what todd already has.** `go-internal/cache` is in use (Q74). Two tools select Go tests from per-test coverage: assay (Go, CLI only, all code under `internal/`) and testtrim (Rust CLI). Both keep the baseline on a commit, and testtrim saves nothing when a test fails or the tree is dirty. So both would show the problem of #1633 (I).
- **Lesson 1: a stored result is proof only together with the coverage of the same run.** Ekstazi's paper states the condition: selection is safe if it compares with "the latest revision for which dependencies were collected". Vitest documents the hole that opens otherwise. It is the hole Q96 names.
- **Lesson 2: the nearest tree can differ per test.** In Datadog's example one commit skips test A on the evidence of commit 4 and test B on the evidence of commit 5.
- **Lesson 3: a partial run may add failures, never passes.** Vitest, testmon and assay each have a rule for this.

## 1. Comparison

Only tools with new facts for this question. The other candidates are in section 3.

| Tool | Granularity | Baseline | Failed or partial run updates state? | New code without coverage | Usable from Go |
|---|---|---|---|---|---|
| Datadog Test Impact Analysis | test or suite, dependencies are covered files | any past run where this test passed and its covered and tracked files are identical to the current commit | a failed run is stored but gives no evidence: the test runs again | not stated | CLI `ddtest` plus a closed backend |
| Vitest v5.1.2 `--since-last-run` | test file, dependencies are loaded files | each test file's own last run (time of the run against file modification times) | yes for the tests it ran. A partial run only adds dependencies and failures. A failed file runs until it passes | a file no test loaded in its last run is not detected | idea only |
| pytest-testmon v2.4.2 | test, dependencies are code blocks | each test's own last run, per environment | yes: results are saved in batches of 250 tests and on Ctrl-C. Failed tests always rerun | a test without stored dependencies "is affected until it runs" | idea only |
| assay v0.8.0 | test, per package, from an index of covered lines | a git ref (HEAD, or `--since`). An index record counts only if the base tree has the same content | watch mode keeps failing tests in memory and reruns them first. The index is only built on a clean tree | change outside a function body, or an added, deleted, renamed or non-Go file: the package runs in full | CLI only (`internal/` packages) |
| testtrim v0.14.11 | test, dependencies are functions, files, packages, network | the nearest ancestor commit with saved coverage | no: nothing is saved when a test fails or the working tree is dirty | changed `*_test.go` file: all tests of that file. Changed `const` or package `var`: known hole | CLI (Rust), supports Go |
| Ekstazi (ISSTA 2015 paper) | test class, dependencies are files | the last run. "Sparse collection": the latest revision with collected dependencies | yes, also for failing tests (see section 3) | an entity without dependency information is selected | idea only |
| Azure Pipelines Test Impact Analysis | test method, dependencies are files | not stated | "previously failing tests" are always included | "newly added tests" are always included. Unknown file types run all tests | no (.NET, Azure Pipelines) |
| Buck2, Pants | build target, test file | action digest over declared inputs | Buck2: no test result is reused by default. Pants: only successful runs are cached | not applicable (declared inputs) | CLI |
| Wallaby.js, NCrunch, Visual Studio Live Unit Testing, Infinitest | test or test class | an in-memory or workspace snapshot, details not documented | not stated | Wallaby: all project tests when a change maps to no test | no |

## 2. Per project

### Datadog Test Impact Analysis

The per-test coverage mechanics for Go and the known wrong skips are in [per-test-coverage-go.md](per-test-coverage-go.md) §5 and [cross-process-coverage.md](cross-process-coverage.md) §3. New here is the baseline.

1. **Granularity.** "per-test (or per-suite, depending on the framework) code coverage is transparently collected and sent to Datadog" ([how it works](https://docs.datadoghq.com/tests/test_impact_analysis/how_it_works/)). The unit of comparison is the covered file.
2. **Baseline.** Not one tree. "The Datadog backend uses that information to search through previous test runs to determine if a given test can be skipped. If Datadog has a record of the test passing in a commit where the covered and tracked files are identical to the current commit, the test is skipped." The page sets this against tools that "only consider the last commit diff" (same page).
3. **Failed tests.** A failed run is no evidence. From the page's example: "test runs from commits 1 and 3 cannot be used because they failed, and the test run from commit 2 cannot be used because tracked files have been changed since commit 2 until commit 4." A test that never passed runs: "there are no previous test runs that passed for Test A. Since Test Impact Analysis cannot guarantee a passing status if it were run, it doesn't skip it." In the same example, a later commit skips test A "thanks to the test run in commit 4" and test B "thanks to the test run in commit 5": the proving run differs per test.
4. **New code.** Not stated on the pages read. Not verified.
5. **Holes and limits.** Wrong skips for library dependencies, compiler options, external services and data files. "Tracked files" make all tests run when they change. `//dd:test.unskippable` pins a test ([index](https://docs.datadoghq.com/tests/test_impact_analysis/), [Go setup](https://docs.datadoghq.com/tests/test_impact_analysis/setup/go/)). The search is bounded: "Datadog analyzes only recent commit history for a change", a commit with more than 5,000 changed files is not analyzed, and a test that covers more than 16,000 files is not skipped. The covered-file check is a Bloom filter with a false-positive rate of about 0.04%, so it errs toward running. "the default branch of your repository is automatically excluded" (index page).
6. **From Go.** `ddtest instrument go test -cover -covermode=count -coverpkg=./... ./...`, with `ddtest >= 1.14.0` (Go setup page). The search runs in Datadog's backend, which is closed.
7. **Transferable.** The rule itself: a test is proven on the current tree if any stored run has it passing with identical covered files. That is the proven map with "nearest" decided per test. Datadog needs no order of trees for it (I).

### Vitest `--since-last-run` (experimental, since v5.1.0)

[incremental-verification-baseline.md](incremental-verification-baseline.md) §3 has `--changed` at v5.0.5. The flag below is absent from `docs/guide/cli.md` at v5.0.5 and present from v5.1.0.

1. **Granularity.** Test file. Dependencies are the files a test file loaded.
2. **Baseline.** "Run only the tests whose dependencies were modified since the last run of the test. A test is selected when one of the files it loaded during its last run has a newer modification time than that run, or was deleted." "Every run with this flag updates the records of the tests it ran, so the next run selects only the tests affected by changes made in between." ([cli.md L277-L295](https://github.com/vitest-dev/vitest/blob/v5.1.2/docs/guide/cli.md#L277-L295)). The recipe page names the question: "changed compared to what?", and says of `--changed` that "a change that is committed and merged stops being "changed", even if the tests never ran against it on your machine" ([affected-tests.md](https://github.com/vitest-dev/vitest/blob/v5.1.2/docs/guide/recipes/affected-tests.md)).
3. **Failed tests.** "A test file that failed in its last run also runs, until it passes, because the cause of a failure can be outside the recorded files, for example an environment variable or a server that was down." (cli.md, same lines).
4. **Partial runs.** "A run that skips some tests of a file ... only adds files to an existing record and never creates one." ([experimental.md](https://github.com/vitest-dev/vitest/blob/v5.1.2/docs/config/experimental.md)). A partial run keeps the old time stamp and unions the dependencies ([dependencies.ts L122-L168](https://github.com/vitest-dev/vitest/blob/v5.1.2/packages/vitest/src/node/cache/dependencies.ts#L122-L168)). For results: "A run that did not execute the whole file ... can mark the file as failed, but it cannot mark it as passed." ([cache.md](https://github.com/vitest-dev/vitest/blob/v5.1.2/docs/config/cache.md)).
5. **New code.** "A test that never ran with this flag has no record and always runs." A file that no test loaded in its last run is not detected.
6. **Holes.** The documented ones:
   - Modification times: "A `git checkout` or an unpacked archive that sets old modification times is not detected."
   - A stale record: "If a change that adds an import is committed before the test runs again, a later change in the newly imported file does not select the test" (experimental.md). This is Q96's unsafe case (edit 1 adds the call, edit 2 breaks the callee) in another tool.
   - "Files read with `fs` (for example, fixtures) and the imports of externalized modules are not recorded." `forceRerunTriggers` reruns everything for listed files ([forcereruntriggers.md](https://github.com/vitest-dev/vitest/blob/v5.1.2/docs/config/forcereruntriggers.md)).
   - The docs' answer to all of them is a full run at the end (affected-tests.md).
7. **Store.** One record per test file (`at`, `deps`) in `dependencies.json`. `update()` reads the file again, merges and writes with an atomic rename. There is no lock ([dependencies.ts L17-L22, L231-L256](https://github.com/vitest-dev/vitest/blob/v5.1.2/packages/vitest/src/node/cache/dependencies.ts#L231-L256)).
8. **From Go.** Idea only.
9. **Transferable.** The partial-run rules (point 4) and the stale-record warning. Vitest keeps one record per test file, so it cannot go back to an older proof as Datadog can.

### pytest-testmon v2.4.2: what is new since the earlier notes

Covered at v2.2.0 and v2.3.0 in [incremental-verification-baseline.md](incremental-verification-baseline.md) §3, [test-result-cache.md](test-result-cache.md) ("Coverage-map test selection") and [export-data-change-rule.md](export-data-change-rule.md) §5. Additions from v2.4.2 (commit [57db0b5](https://github.com/tarpas/pytest-testmon/tree/v2.4.2)):

- **Partial runs update the store.** Results are saved per batch of 250 tests during the run and again on a keyboard interrupt ([pytest_testmon.py L448-L470](https://github.com/tarpas/pytest-testmon/blob/v2.4.2/testmon/pytest_testmon.py#L448-L470), [testmon_core.py L55](https://github.com/tarpas/pytest-testmon/blob/v2.4.2/testmon/testmon_core.py#L55)). The CI page says: "Restore `.testmondata` before the tests and save it after them, also when the tests fail." ([testmondata](https://testmon.org/ci/testmondata/)).
- **A row without dependencies proves nothing.** Schema comment: "Without deps (NULL) the test has no result that can be judged: it is affected until it runs." ([db.py L40-L81](https://github.com/tarpas/pytest-testmon/blob/v2.4.2/testmon/db.py#L40-L81)).
- **One row per test.** "The file holds only the last result of each test, as seen by one job." "Parallel jobs of one environment (shards, concurrent runs) can't merge their results." "When the cache is evicted, the next run runs all tests." (testmondata page).
- **Concurrent writers.** SQLite with a 60 s busy timeout, WAL mode and `BEGIN IMMEDIATE` ([db.py L88-L99, L160-L175](https://github.com/tarpas/pytest-testmon/blob/v2.4.2/testmon/db.py#L88-L175)). A file that another run judged in the meantime is treated as all stale ([db.py L218-L274](https://github.com/tarpas/pytest-testmon/blob/v2.4.2/testmon/db.py#L218-L274)).
- **Stale state.** A data-version mismatch deletes the file ([db.py L102-L112](https://github.com/tarpas/pytest-testmon/blob/v2.4.2/testmon/db.py#L102-L112)). An environment change deletes all data ([db.py L660-L725](https://github.com/tarpas/pytest-testmon/blob/v2.4.2/testmon/db.py#L660-L725)).
- **Child processes.** v2.4.2 has a `setup_subprocess` helper (sets `COVERAGE_PROCESS_START`) and an option `--testmon-singleprocess`, but the plugin calls `setup_coverage()` with the default `subprocess=False`. Only a test passes `True` ([testmon_core.py L877-L946, L1072-L1093](https://github.com/tarpas/pytest-testmon/blob/v2.4.2/testmon/testmon_core.py#L877-L946)). The claim in test-result-cache.md (children are invisible) still holds.

Transferable: the NULL-dependencies rule and "judged by another run meanwhile means stale" are the two rules a proven map needs when two checks overlap (I).

### assay (Go)

[emoss08/assay](https://github.com/emoss08/assay), v0.8.0, commit 5c3a6aa, MIT. Created 2026-08-07, 2 stars at the time of reading: young, and judged here from its README and five source files only.

1. **Granularity.** Package graph always. Then per test and line "with a coverage index built by `assay index`" ([README L31](https://github.com/emoss08/assay/blob/5c3a6aad588bc0dfc2f03d778f05f393949592bb/README.md#L31)). The index comes from one process per package: an injected `TestMain` (through `-overlay`) snapshots and clears the `runtime/coverage` counters between tests. A package with its own `TestMain` runs one process per test (README L205-L225).
2. **Baseline.** A git ref: "With no `--since`, `assay` diffs the working tree against `HEAD`" (README L148). An index record is used "when the selection's base tree has byte-identical digests for that package's files, its dependency closure, the module files, and the same toolchain" (README L241). "`assay index` refuses to run on a dirty tree" (README L265), and records made with `--allow-dirty` are not used for narrowing. So coverage always belongs to a commit, and the diff always starts at a commit.
3. **Failed tests.** Watch mode only: "Failing tests are **sticky**: they re-run at the front of every following cycle until they pass, whichever file the save touched." (README L179). The set lives in memory and is kept per test name: a cycle that ran a subset clears only the names it ran, and an infrastructure error keeps the entry ([loop.go L52-L60](https://github.com/emoss08/assay/blob/5c3a6aad588bc0dfc2f03d778f05f393949592bb/internal/watch/loop.go#L52-L60)).
4. **New code without coverage** (README L273-L296, L353-L354):

   | Change | Rule |
   |---|---|
   | inside a covered function body | the covering tests |
   | outside any function body (type, const, var, import, signature) | the package runs in full |
   | inside a body but in no coverage block | skipped |
   | added, deleted or renamed file, any non-Go file | the package runs in full |
   | a package "reached by any change with no line attribution" | runs in full |
   | no index record that matches the base tree | runs in full |
   | a test in the record without a profile (skipped, panicked) | always selected |
   | `go.mod`, `go.sum`, `go.work`, `go.work.sum` changed | everything runs |

5. **Holes and checks.** Files are attributed to packages by directory (testdata, embedded files). `assay verify` runs the complement of the narrowed selection, and a failure there shows the narrowing was unsound (README L306-L309). It is meant for a nightly job.
6. **Store.** Graph cache: content hashes, "holds the 32 most recent graphs, and commits entries by rename so concurrent runs cannot observe a partial write" (README L616-L627). Flake journal: one JSONL file with a lock file, compacted above 4 MiB to the newest 128 observations per test ([journal.go L15-L36](https://github.com/emoss08/assay/blob/5c3a6aad588bc0dfc2f03d778f05f393949592bb/internal/flake/journal.go#L15-L36)). The index fingerprint includes the build identity and `runtime.Version()` ([fingerprint.go L15-L38](https://github.com/emoss08/assay/blob/5c3a6aad588bc0dfc2f03d778f05f393949592bb/internal/index/fingerprint.go#L15-L38)).
7. **From Go.** `go install github.com/emoss08/assay@latest`. All packages are under `internal/`, so nothing can be imported.
8. **Transferable.** Three rules: records are valid by content, not by commit name; failures are kept per test name; a complement run measures unsoundness. Its baseline does not move: in watch mode a wide change (a new method on a type) keeps every reached package in full until the next commit and index run (I, from the table above and [cycle.go L67-L177](https://github.com/emoss08/assay/blob/5c3a6aad588bc0dfc2f03d778f05f393949592bb/internal/watch/cycle.go#L67-L177)).

### testtrim (Rust CLI, supports Go)

[testtrim](https://codeberg.org/testtrim/testtrim), tag v0.14.11, commit acd9afa.

1. **Granularity.** Test. Dependencies: covered functions, plus files and network endpoints seen through syscall tracing with strace on Linux ([README](https://codeberg.org/testtrim/testtrim/src/tag/v0.14.11/README.md)).
2. **Baseline.** A commit: "Look at a source control diff since the last time you did #2" (README L26). Coverage is saved under a commit id with its ancestor's id. It is saved only for a clean working tree ([run_tests.rs L208-L232](https://codeberg.org/testtrim/testtrim/src/tag/v0.14.11/testtrim-cli/src/cmd/run_tests.rs#L208-L232)). With a dirty tree the search for a baseline includes HEAD, with a clean tree it starts at HEAD's ancestors.
3. **Failed runs.** `run_tests` returns an error when a test fails, before the save step ([run_tests.rs L248-L293](https://codeberg.org/testtrim/testtrim/src/tag/v0.14.11/testtrim-cli/src/cmd/run_tests.rs#L248-L293), [golang.rs L1321](https://codeberg.org/testtrim/testtrim/src/tag/v0.14.11/testtrim-cli/src/platform/golang.rs#L1321)). So a failed run stores nothing, and the next run diffs against the same ancestor again. This is the last-green behaviour todd has today.
4. **New code.** A test that is not in the parent's coverage data "will be run as a new test" ([get_test_identifiers.rs L503](https://codeberg.org/testtrim/testtrim/src/tag/v0.14.11/testtrim-cli/src/cmd/get_test_identifiers.rs#L503)). Go test files are not instrumented, so "changing such a file requires rerunning all the tests defined in this file" (README L134).
5. **Holes.** "testrim can be fooled when `const` and package-level `var` values are changed" (README L135, [issue 136](https://codeberg.org/testtrim/testtrim/issues/136)). "any test that touches the network will always be rerun on a future commit", unless a policy in `.config/testtrim.toml` says otherwise (README L42).
6. **Store.** SQLite at `$XDG_CACHE_HOME/testtrim/testtrim.db`, or PostgreSQL, or a remote API server (README L204).
7. **From Go.** CLI only.
8. **Transferable.** The network rule (a test with an untraceable input is never skipped) and the open `const`/`var` hole, which confirms Q66/Q115's rule for declarations. Nothing for the moving baseline.

### Ekstazi: the ISSTA 2015 paper

The tool at commit b6ee1f2 is in [incremental-verification-baseline.md](incremental-verification-baseline.md) §3, the thesis in [export-data-change-rule.md](export-data-change-rule.md) §5. From the paper itself ([Gligoric, Eloussi, Marinov](https://users.ece.utexas.edu/~gligoric/papers/GligoricETAL15Ekstazi.pdf)):

- **§5, Sparse Collection.** Dependencies can be collected at every n-th revision. "this approach is safe as long as the analysis phase checks the changes between the current revision and the latest revision for which dependencies were collected. This avoids the cost of frequent collection but leads to less precise selection." This is the rule Q96 arrived at: diff with the map's own tree.
- **§3.1.** "if there is no dependency information for some entity, it is selected."
- **§3.3.** The collected set includes files a test tried to access that did not exist, so adding such a file selects the test.
- **§3.4.** One dependency file per test entity, because with parallel test JVMs "using one dependency file would require costly synchronization".
- **§5, Flaky Tests.** Dependencies come from a single run. A test whose dependencies vary between runs can be missed.

### Azure Pipelines Test Impact Analysis

Fallbacks and scope are in [test-result-cache.md](test-result-cache.md) ("Coverage-map test selection") and [cross-process-coverage.md](cross-process-coverage.md) §3. New: the selection "includes existing impacted tests, previously failing tests, and newly added tests" ([docs](https://learn.microsoft.com/en-us/azure/devops/pipelines/test/test-impact-analysis?view=azure-devops)). Which earlier build the diff starts from is not stated. Not verified.

### Buck2 and Pants: failed and passing test results

Inputs and keys are in [test-result-cache.md](test-result-cache.md) ("Declared inputs"). New:

- **Buck2** (commit 588f3e8) reuses no test result by default. The test stage reads the remote action cache only if the rule sets `supports_test_execution_caching`, and local test runs are never uploaded ([orchestrator.rs L1684-L1740](https://github.com/facebook/buck2/blob/588f3e828a606321a670492562b4f4c7697f2201/app/buck2_test/src/orchestrator.rs#L1684-L1740)).
- **Pants** (commit 2c90b36): "Cache test runs only if they are successful, or not at all if `--test-force`." ([pytest_runner.py L424-L425](https://github.com/pantsbuild/pants/blob/2c90b36215b069eb46299e7ac817abadf29f83e0/src/python/pants/backend/python/goals/pytest_runner.py#L424-L425)). The scope names are in [process.py L33-L47](https://github.com/pantsbuild/pants/blob/2c90b36215b069eb46299e7ac817abadf29f83e0/src/python/pants/engine/process.py#L33-L47). The link to the Pants test goal in test-result-cache.md returns 404 today. The page lives at [dev/docs/python/goals/test](https://www.pantsbuild.org/dev/docs/python/goals/test).
- **Bazel 9.4.0**: "Test results are _always_ saved", and the option only decides whether a saved result is used ([user manual](https://bazel.build/docs/user-manual)). So a failed result is stored and not trusted.
- **Nx**: "The default `base` is your `main` branch", and for CI "set the base to the latest successful commit on the `main` branch" ([affected](https://nx.dev/docs/features/ci-features/affected)). That is the last-green baseline, per branch.

### Continuous test runners in editors

Little is documented, and three of the four are closed source.

- **Wallaby.js.** "By default, Wallaby re-runs a minimal set of tests for a code change." When a change maps to no test or application code, it runs all project tests (`runAllTestsWhenNoAffectedTests`) ([config](https://wallabyjs.com/docs/config/overview.html)). The server "has a cache of all the source files; it applies the diff and runs the affected tests" ([how it works](https://wallabyjs.com/docs/v1/intro/how-it-works.html)). Handling of failed tests is not stated.
- **NCrunch.** Impact detection compares IL by default: "This impact detection method is not 100% comprehensive." ([impact detection mode](https://www.ncrunch.net/documentation/reference_global-configuration_impact-detection-mode)).
- **Visual Studio Live Unit Testing.** "automatically runs any affected unit tests in the background" and "persists data about the status of your tests" ([docs](https://learn.microsoft.com/en-us/visualstudio/test/live-unit-testing?view=vs-2022)). The baseline is not stated.
- **Infinitest VERSION5.2.0.** A static class-file dependency graph and an in-memory index of modification times ([ClassFileTestDetector.java L58-L74](https://github.com/infinitest/infinitest/blob/VERSION5.2.0/infinitest-lib/src/main/java/org/infinitest/parser/ClassFileTestDetector.java#L58-L74)). Whether failed tests rerun was not found in the source.

### Go libraries

- **`github.com/rogpeppe/go-internal/cache` v1.16.0.** Already todd's store (Q74, Q88). For the size question: an entry's mtime is touched at most once an hour, a trim runs at most once a day and deletes entries unused for 5 days, with `trim.txt` behind a file lock ([cache.go L278-L344](https://github.com/rogpeppe/go-internal/blob/v1.16.0/cache/cache.go#L278-L344)).
- **`github.com/wcharczuk/go-incr` v1.4.13.** A library for "partial computation of large graphs of operations", after Jane Street's incremental: nodes are built and stabilized in the running process ([README](https://github.com/wcharczuk/go-incr/blob/v1.4.13/README.md)). The README names no store on disk (source not read), so it does not fit a guard that starts a new process per check (I).
- **gotestsum v1.13.0.** `--rerun-fails` and `--watch` per package. It keeps no selection state ([README](https://github.com/gotestyourself/gotestsum/blob/v1.13.0/README.md)). Also in [per-test-coverage-go.md](per-test-coverage-go.md) §5.

### Theory

- **Rothermel and Harrold, "A safe, efficient regression test selection technique"** (ACM TOSEM 6(2), 1997, [copy](https://www.cs.purdue.edu/homes/xyzhang/fall07/Papers/p173-rothermel.pdf)). "An algorithm that selects every fault-revealing test in T is safe." (§3.1.2). The proof needs controlled regression testing: testing the new program "under conditions equivalent to those that were used to test" the old one. The technique compares the new program with the program the test history (per test, the edges it ran) was recorded on. For todd: toolchain, env and command belong to the "conditions", which is why Q88's key has them (I).
- **Build Systems à la Carte** (Mokhov, Mitchell, Peyton Jones, ICFP 2018, [paper](https://www.microsoft.com/en-us/research/uploads/prod/2018/03/build-systems.pdf)).
  - A verifying trace records "the values/hashes of dependencies used last time", and a key is dirty if one changed (§4.2.2). A trace is recorded per key, "After successfully building a key", not per build.
  - "A constructive trace additionally stores the resulting value. Once we are storing the complete result it makes sense to record many constructive traces per key" (§4.2.3).
  - "Any system using verifying traces is unlikely to see significant benefit from storing more than one Trace per key" (§4.3).
  - "volatile tasks cannot be cached" (§6).
  - Mapping (I): a test is a key, its covered code is its dependency list, its result is the value. testmon and Vitest keep one verifying trace per test. Datadog keeps many traces per test. Q88 is a constructive trace with the whole tree as the dependency. The proven map replaces the whole tree by the test's covered code.
- **salsa** ([algorithm](https://github.com/salsa-rs/salsa/blob/7699c1c05bbef4231d4fe76b55114f64d46b9986/book/src/reference/algorithm.md)). One revision counter. Per input "the revision in which it was last changed". A memoized result is reused when none of its recorded inputs changed since. "Durability" marks inputs that rarely change, so that results depending only on them are valid without a walk. Mapping (I): the toolchain and `go.mod` are high-durability inputs. A change there invalidates everything, and they need one check per run, not one per test.

## 3. Covered by existing notes

Not described again here.

| Candidate | Note and section |
|---|---|
| Jest `-o`, `--changedSince`, watch; Vitest `--changed`; Gradle Test task; Develocity Predictive Test Selection; Bazel `--cache_test_results`; STARTS | [incremental-verification-baseline.md](incremental-verification-baseline.md) §3 |
| Ekstazi tool, pytest-testmon basics, Microsoft TIA fallbacks, Launchable, Nx and Turborepo inputs, Go test cache | [test-result-cache.md](test-result-cache.md) |
| Google TAP (carry-forward), Chromium CQ, Gradle test-retry, Launchable | [red-baseline-prior-art.md](red-baseline-prior-art.md) |
| RTSLinux, STARTS papers, Google TAP, Meta predictive test selection | [papers-test-selection-full-text.md](papers-test-selection-full-text.md) |
| HyRTS, Chianti, Ekstazi thesis, testmon module block | [export-data-change-rule.md](export-data-change-rule.md) §5 |
| whichtests (BlackBuck), gtr, go-graft, gta | [go-reachability-tools.md](go-reachability-tools.md) §9 |
| Datadog per-test coverage in Go, rules_go, gremlins, gotestsum | [per-test-coverage-go.md](per-test-coverage-go.md) §5 |
| Stryker, Stryker.NET, PIT history, Infection, cargo-mutants, mutmut, Mull, Gremlins, go-mutesting, ooze, mutago | [mutation-result-cache.md](mutation-result-cache.md), [mutation-result-reuse-source.md](mutation-result-reuse-source.md), [one-pass-mutation-tools.md](one-pass-mutation-tools.md), [incremental-verification-baseline.md](incremental-verification-baseline.md) §1 |
| ReMT | [remt-regression-mutation-testing.md](remt-regression-mutation-testing.md) |
| Go test cache internals, `testlog` | [mutation-cache-key.md](mutation-cache-key.md), [mutation-result-reuse-source.md](mutation-result-reuse-source.md), [go-reachability-tools.md](go-reachability-tools.md) §8 |
| The spike behind Q96 | [last-checked-tree-spike.md](last-checked-tree-spike.md) |

Checked again against newer releases without a change in behaviour: Jest v30.5.2, Gradle v9.9.4, StrykerJS v10.2.0, cargo-mutants v27.1.0, Infection 0.35.16, Gremlins v0.10.0 (still only `--diff`).

## 4. Lessons for the fix

### (a) The moving baseline and failed runs

- **From source: three tools move the baseline per test, and none needs a green suite for it.** Datadog (any past passing run of that test with identical covered files), Vitest (`--since-last-run`), testmon (per-test rows, saved in batches).
- **From source: a failed result is stored, and it is never proof.** Datadog cannot use failed runs. Vitest and testmon rerun failed tests. Bazel saves every result and reruns a failed one. Pants caches only successes. This matches "failed tests always rerun".
- **From source: the opposite design exists and has the known cost.** Ekstazi by default stores a failing test's dependencies and does not select it again ([incremental-verification-baseline.md](incremental-verification-baseline.md) §3). testtrim stores nothing on failure and so repeats the same selection, as todd does today.
- **From source: the diff must start at the tree the coverage was recorded on.** Ekstazi paper §5, Vitest's warning about an import added before the next run, Q96.
- **Inferred: the proven map should store coverage and result from the same run, per test.** Then "nearest tree" is a per-test question, as in Datadog: any stored tree where this test passed and whose covered code equals the current tree's. A red check can then prove its passing tests, because each passing test carries its own coverage of that tree. The failing tests of that check prove nothing and rerun.
- **Inferred: attribution on the last green is not contradicted by any source.** No tool read here does attribution. Google TAP's culprit finding is the nearest ([red-baseline-prior-art.md](red-baseline-prior-art.md)).

### (b) Stale results

- **From source: partial runs.** Vitest: a partial run "can mark the file as failed, but it cannot mark it as passed", and it only adds dependencies to a record. assay: a cycle clears only the test names it ran. testmon: a row without dependencies "is affected until it runs". Q88 has the same rule for a test without a result. The spike note's "early-returning runs leave reached tests unrun" is this case.
- **From source: global inputs wipe the state.** testmon deletes all data when the environment changes. assay runs everything for `go.mod`, `go.sum`, `go.work`. Datadog has tracked files. Vitest has `forceRerunTriggers`. Q88's key covers this by the toolchain fingerprint, exec prefix and env.
- **From source: inputs the coverage cannot see.** testtrim never skips a test that touched the network. Datadog lets a test be pinned as unskippable. Vitest names fixtures read with `fs`. All three end with "run everything now and then".
- **Inferred: a check that measures the hole is cheap to add.** assay's `verify` runs the tests the selection skipped. Run in CI or nightly, it would give a number for missed tests per week.

### (c) New code without coverage

- **From source:** assay runs the package in full for a change outside a function body and for an added, deleted or renamed file, and every package the change reaches. Ekstazi avoids the question by class granularity and names the two unsafe cases at method granularity (a new overriding method, a changed constant). testtrim has the `const`/`var` case as an open bug. Wallaby runs all tests when a change maps to none.
- **Inferred:** no tool has a narrower sound rule than Q66 and Q115. The wide rerun after a new method stays. The fix only makes it happen once: after it, each passing test has a record on the new tree.

### (d) Concurrent runs writing the store

- **From source:** testmon uses SQLite with WAL, `BEGIN IMMEDIATE`, a 60 s timeout, and treats a file as stale when another run judged it meanwhile. Vitest reads, merges and writes with an atomic rename, without a lock, so two runs can lose each other's update. Ekstazi writes one file per test entity to avoid synchronization. assay commits cache entries by rename and guards its journal with a lock file.
- **Inferred:** per-test entries in the content-addressed cache todd already uses (Q74) are the Ekstazi layout: independent writes, no merge step. A shared index of "trees with a proven map" would need a lock or an append-only form. Looking results up by key instead of walking an index avoids it.

### (e) Eviction and size

- **From source:** testmon and Vitest keep one record per test, so size is bounded by the suite. Datadog looks only at "recent commit history" and caps a test at 16,000 covered files. assay keeps 32 graphs and compacts its journal at 4 MiB to 128 observations per test. `go-internal/cache` deletes entries unused for 5 days. Build Systems à la Carte: with verifying traces, more than one trace per key rarely pays.
- **Inferred:** one record per test (the newest passing one) gives most of the gain. Several records per test pay only when the tree goes back to an earlier state, such as an undo or a branch switch, and Q88's exact-tree results already serve that case.

## 5. Not covered / not verified

- **Datadog:** how new tests and new files without coverage are treated, and how the backend orders or bounds its search, beyond the limits quoted. The backend is closed.
- **Azure Pipelines TIA:** which earlier build the diff starts from.
- **Wallaby.js, NCrunch, Live Unit Testing:** baseline and failed-test handling are not documented. NCrunch pages were read only in short quotes.
- **Infinitest:** whether failed tests rerun.
- **Turborepo:** whether a failed task is cached. The caching page says only that `--force` "disables **reading** the cache, **not writing**" ([caching](https://turborepo.dev/docs/crafting-your-repository/caching)).
- **assay:** read from the README and five source files, not run. A young project with few users.
- **testtrim:** read from the README and three source files, not run. Its Go coverage path was not read in detail.
- **testmon:** whether module-level lines run at import count for every test (still open in export-data-change-rule.md).
- **Rothermel and Harrold:** read for the definitions in §3.1.2 only.
- **Not read:** microRTS (Elsner et al.), Chromium's `infra/rts`, Launchable beyond the existing notes.
- **Dropped:** coder/whichtests (plans reruns of changed tests for a flake workflow, no selection by dependency), urechandro/ripple (static call graph against a git ref, no stored state: same class as go-reachability-tools.md §9).
- **Unreachable:** the Pants "stable" docs URL (404), Wallaby's unversioned how-it-works page (404), Datadog's docs through raw GitHub paths (404), two older copies of the Rothermel and Harrold PDF.
