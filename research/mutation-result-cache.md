# Caching mutation results across checks without hiding a survivor

#207 proposes to store "mutant M was killed by unit U" and to reuse that kill while M's function body is unchanged and U is not stale in the coverage map (`covcache.Stale`). Survivors are not cached. The risk: a kill that is reused wrongly hides a survivor, so the gate fails open. Test-selection errors don't do that, because a missed test yields a survivor that is rechecked (see [test-result-cache.md](test-result-cache.md)). This note checks how other mutation tools reuse results across runs, and what the research proves.

**Short answer:**

- **Every tool that reuses a kill keys it on the killing test only.** PIT, StrykerJS and Stryker.NET all do this. Changes to other tests that cover the mutant don't matter for a kill: adding or changing a test can't undo a kill by a test that didn't change. mutmut and cargo-mutants don't check tests at all.
- **None of them checks the code the killing test runs, apart from the mutated unit.**
  - PIT checks the mutated class plus its superclass and outer class. It calls the assumption that other dependencies rarely flip a result "currently **unproven**".
  - StrykerJS checks only the mutant's own text span and the killing test's own text span, and says so: "Stryker will not detect any changes you've made in files other than mutated files and test files."
  - todd's proposal is stricter than all of them: U is stale when any code it *ran* changed.
- **One gap is left, and only ReMT closes it.** A mutant changes control flow, so the mutated run can reach code that the unmutated run (the coverage map) never ran. ReMT (Zhang et al., ISSTA 2012) is the only work with a correctness argument for reusing results. It reuses a (mutant, test) result only if the test reaches no changed code *before* the mutated statement (dynamic coverage) **and** cannot reach changed code *after* it (static reachability). todd's coverage map covers only the first condition.
- **Timeouts are handled three different ways.**
  - PIT reuses a timeout while the class is unchanged, and doesn't check the tests at all.
  - Stryker treats a timeout as "not killed": it is reused unless a covering test is new or changed.
  - mutmut drops cached timeouts only when the timeout settings change.
  - cargo-mutants never skips a timeout: `--iterate` skips only caught and unviable mutants.
- **Child processes and non-code inputs are blind spots in every tool.** Stryker, mutmut, arcmutate and cargo-mutants say so in their docs. mutmut adds a list of watched files and only *warns* by default.
- **PIT moved its history feature out of the core in 1.23.0** (Feb 2026), into a plugin that is "looking for a maintainer". Infection has no result cache. Its maintainers say a cache can't tell when "a mutation is caused by another file". I found no result cache in Mull, Gremlins, go-mutesting, ooze or mutago. Google reruns mutation on every review snapshot.

Sources: release tags as linked. Source was read from shallow clones of those tags. Papers were read from the linked PDFs. Everything else is from docs, or marked as inference.

## PIT (pitest): history files

**Where the code lives.** Incremental analysis was in the core up to 1.22.1. Commit [`1b87fdd`](https://github.com/hcoles/pitest/commit/1b87fddb1d704d09ef729f4dcf071f884e861123) ("remove default history analysis", first in 1.23.0) moved it to [pitest/pitest-history](https://github.com/pitest/pitest-history/tree/6374d597be7971370738c5e8c19d1169295b3eff), whose README opens with "**This plugin is looking for a maintainer**". In 1.30.1, enabling history without a plugin throws an error ([ErroringHistoryFactory.java](https://github.com/hcoles/pitest/blob/1.30.1/pitest-entry/src/main/java/org/pitest/mutationtest/incremental/ErroringHistoryFactory.java#L13-L16)). The plugin's analyser has the same logic as 1.22.1, apart from imports and one constructor argument (diffed). Line links below are to 1.22.1.

**What is stored.**
- One record per mutant: `MutationIdentifier` → `MutationStatusTestPair`.
- One record per class: a `HierarchicalClassId` plus a "coverage id" ([ObjectOutputStreamHistory.java L62-L118](https://github.com/hcoles/pitest/blob/1.22.1/pitest-entry/src/main/java/org/pitest/mutationtest/incremental/ObjectOutputStreamHistory.java#L62-L118)).
- The mutant id is the location (class, method, method descriptor), the instruction indexes and the mutator name ([MutationIdentifier.java L36-L50](https://github.com/hcoles/pitest/blob/1.22.1/pitest/src/main/java/org/pitest/mutationtest/engine/MutationIdentifier.java#L36-L50)).
- The class hash is an Adler32 checksum of the bytecode ([AddlerHash.java](https://github.com/hcoles/pitest/blob/1.22.1/pitest-entry/src/main/java/org/pitest/classinfo/AddlerHash.java#L9-L11)). The "deep hash" *adds* the hashes of the superclass and the outer class to it ([ClassInfo.java L65-L76](https://github.com/hcoles/pitest/blob/1.22.1/pitest-entry/src/main/java/org/pitest/classinfo/ClassInfo.java#L65-L76)).
- The coverage id of a class is the sum of the deep hashes of the test classes that cover it ([CoverageData.java L122-L160](https://github.com/hcoles/pitest/blob/1.22.1/pitest-entry/src/main/java/org/pitest/coverage/CoverageData.java#L122-L160)). Both are sums of 32-bit checksums, so collisions are possible (inference).

**Reuse rules** ([IncrementalAnalyser.java L73-L111](https://github.com/hcoles/pitest/blob/1.22.1/pitest-entry/src/main/java/org/pitest/mutationtest/incremental/IncrementalAnalyser.java#L73-L111)):

1. **Mutated class changed** (its deep hash differs): the mutant runs again. If it had a killing test, that test is moved to the front (`prioritiseLastTest`, L131-L148).
2. **TIMED_OUT** and the class is unchanged: reused as TIMED_OUT. No test is checked.
3. **KILLED**: reused if at least one killing test is still among the tests that cover the class *and* that test's defining class is unchanged (`filterUnchangedKillingTests`, L112-L124). Only the killing tests are checked, not all covering tests. "Unchanged" is the test class's own deep hash, not the code the test calls. If no killing test passes, the mutant reruns with the last killing test first.
4. **SURVIVED**: reused if the class's coverage id is unchanged, which means the same set of covering test classes with the same hashes.
5. Anything else runs again.

There is no per-test or per-mutant coverage check of other production classes. Coverage itself is recomputed on every run (`processCoverage`), so a deleted killing test is noticed.

**The documented assumption** ([pitest-site incremental_analysis.markdown L18-L30](https://github.com/hcoles/pitest-site/blob/614bec6fd16670852e94c8cc03a002f6bf05db09/quickstart/incremental_analysis.markdown#L18-L30)), verbatim:

> 1. If an infinite loop was detected in the last run, and the class has not changed then it can be assumed that this mutation still results in an infinite loop.
> 2. If a mutation was killed in the last run and neither the class under test or the killing test has changed, then it can be assumed that this mutation is still killed.
> 3. If a mutation survived in the last run, no new tests cover it, and none of the covering tests have changed, then it must still survive.
> 4. If a mutation was previously killed, but the class or killing test has changed then it is likely that the last killing test will still kill it and it should therefore be prioritised above others. (since 1.14.4)
>
> With the exception of 4), all these optimisations introduce a degree of potential error into the analysis.
>
> The main issue is that class behaviour is defined not only by its bytecode, but also by its dependencies (i.e the classes it interacts with and the graph of classes that they interact with). PIT will only consider the strongest of these dependencies - changes to super classes and outer classes, when deciding if a class's behaviour might have changed.
>
> So the incremental feature is based on the assumption that it will be relatively rare for changes in the dependencies of a class to change the status of a mutation. Although this assumption seems reasonable, it is currently **unproven**.

**Known failure modes.**
- [hcoles/pitest#802](https://github.com/hcoles/pitest/issues/802) (open): the same code gives different history files. The maintainer: the format "is opaque and badly thought out", and the cause may be "variation in the results due to timeouts and/or static initialisation code".
- [#792](https://github.com/hcoles/pitest/issues/792) (open): the history doesn't record which mutators were used.
- The commercial successor, [arcmutate history](https://docs.arcmutate.com/docs/history.html), keys on class-file hashes too. It warns that a change to a resource file (CSV, XML) may go unseen, so "a stale historic result may be recycled", and that bytecode differs between javac versions (unversioned docs, read 2026-10-26).

## StrykerJS: `--incremental`

**Key.** A mutant is identified by "file name, mutator name, location and replacement". A test is identified by "test name, test file name (if present) and location (if present)" ([incremental-differ.ts L37-L57](https://github.com/stryker-mutator/stryker-js/blob/v10.1.1/packages/core/src/mutants/incremental-differ.ts#L37-L57), keys at [L580-L602](https://github.com/stryker-mutator/stryker-js/blob/v10.1.1/packages/core/src/mutants/incremental-differ.ts#L580-L602)).

**Which old results stay valid.** The old and new texts of each mutated file and test file are diffed with diff-match-patch. An old mutant or test stays reusable only if no insertion or deletion touches its *own span* ([`performFileDiff`, L481-L557](https://github.com/stryker-mutator/stryker-js/blob/v10.1.1/packages/core/src/mutants/incremental-differ.ts#L481-L557)). For a mutant, that span is the mutated expression, not the enclosing function. A test's span runs from its start to the start of the next test ([`closeLocations`, L667ff](https://github.com/stryker-mutator/stryker-js/blob/v10.1.1/packages/core/src/mutants/incremental-differ.ts#L667)), so shared helpers and `beforeEach` outside that span are not part of the test (inference from the code).

**Reuse rules** ([`mutantCanBeReused`, L394-L436](https://github.com/stryker-mutator/stryker-js/blob/v10.1.1/packages/core/src/mutants/incremental-differ.ts#L394-L436)):
- **No per-test coverage** from the runner: everything is reused.
- **Killed**: reused if at least one old killing test is "same", meaning unchanged *and* still in the mutant's covering tests from this run's dry run. Only the killing tests are checked.
- **Any other status** (Survived, Timeout, NoCoverage, …): reused unless a covering test was added. A changed test counts as added.
- The dry run always runs again, to get fresh per-test coverage ([docs/incremental.md L45](https://github.com/stryker-mutator/stryker-js/blob/v10.1.1/docs/incremental.md#L45)).

**Documented limits** ([docs/incremental.md L55-L85](https://github.com/stryker-mutator/stryker-js/blob/v10.1.1/docs/incremental.md#L55-L85)):
- "Stryker will not detect any changes you've made in files other than mutated files and test files."
- "Any other changes to your environment are not detected, such as updates to other files, updated (dev) dependencies, changes to environment variables, changes to `.snap` files".
- The `command` runner reports no tests, so "incremental mode will only detect changes in mutants, not their tests".
- `--force` reruns everything.

**Known failure modes.** [stryker-js#6119](https://github.com/stryker-mutator/stryker-js/issues/6119) (open): a static mutant has no per-test coverage, so newly added tests didn't invalidate a stale Survived. "a stale `Survived` from an earlier run was presented as a current result". That is the fail-closed direction, and it doesn't apply to a kills-only cache.

## Stryker.NET: `since` and `with-baseline`

- **Matching** ([BaselineMutantHelper.cs L13-L18](https://github.com/stryker-mutator/stryker-net/blob/stryker%404.14.0/src/Stryker.Core/Stryker.Core/Baseline/Utils/BaselineMutantHelper.cs#L13-L18)). A baseline mutant matches a current one in the same file by the text of the original syntax node plus the mutator name. The location is not part of the key. If more than one mutant matches, all of them run again ([BaselineMutantFilter.cs L101-L118](https://github.com/stryker-mutator/stryker-net/blob/stryker%404.14.0/src/Stryker.Core/Stryker.Core/MutantFilters/BaselineMutantFilter.cs#L101-L118)).
- **Invalidation** works per file, from `git diff` against the target ([SinceMutantFilter.cs L57-L82, L118-L142](https://github.com/stryker-mutator/stryker-net/blob/stryker%404.14.0/src/Stryker.Core/Stryker.Core/MutantFilters/SinceMutantFilter.cs#L57-L82)):
  - A changed source file reruns all mutants in that file.
  - A changed `.cs` file in a test project reruns every mutant that *any* covering test in that file covers. This checks all covering tests, not just the killing test.
  - Any changed non-`.cs` file in a test project reruns everything.
  - Changes to other source files that the mutated code calls are not checked.
- **What is reused.** Every status is reused as-is, including Killed, Survived and Timeout. The docs: "Any changed source code or unit test results in a reset of the mutants affected by the change. For unchanged mutants the previous result is reused" ([configuration.md L521-L534](https://github.com/stryker-mutator/stryker-net/blob/stryker%404.14.0/docs/configuration.md#L521-L534)). `since.ignore-changes-in` is offered "when you are prepared to sacrifice accuracy for performance" (L504-L511).

## mutmut 3

- **Key.** The cache key is a SHA-256 of the mutated function's AST (`ast.dump`), so formatting and comments don't count ([file_mutation.py L42-L54](https://github.com/boxed/mutmut/blob/3.8.0/src/mutmut/mutation/file_mutation.py#L42-L54)).
- **Reuse.** A mutant keeps its cached exit code while its function's hash is unchanged ([`__main__.py` L198-L215](https://github.com/boxed/mutmut/blob/3.8.0/src/mutmut/__main__.py#L198-L215)). That covers every verdict: killed, survived and timeout.
- **What it doesn't check.** Test changes, and changes to called functions, reset nothing. New tests only trigger new stats collection ([L690-L698](https://github.com/boxed/mutmut/blob/3.8.0/src/mutmut/__main__.py#L690-L698)).
- **Config changes.** A config fingerprint invalidates by group ([configuration.py L257-L278](https://github.com/boxed/mutmut/blob/3.8.0/src/mutmut/configuration.py#L257-L278), applied at [`__main__.py` L623-L655](https://github.com/boxed/mutmut/blob/3.8.0/src/mutmut/__main__.py#L623-L655)):
  - a change to pytest args resets everything;
  - a timeout change resets only timeouts;
  - a type-check change resets only the verdicts whose type-check status flips.
- **Non-Python files** ([README L511-L579](https://github.com/boxed/mutmut/blob/3.8.0/README.rst#L511-L579)). Changes "cannot be tied to a function, so they would otherwise be missed and you would get cached results that no longer reflect reality". mutmut finds changed non-Python files with git, or falls back to a fixed list of lock and build files. The default policy is `warn`, which keeps the cache. `rerun` is opt-in.

## cargo-mutants: `--iterate`

([book/src/iterate.md L13-L31](https://github.com/sourcefrog/cargo-mutants/blob/v27.1.0/book/src/iterate.md#L13-L31), [output.rs L272-L287](https://github.com/sourcefrog/cargo-mutants/blob/v27.1.0/src/output.rs#L272-L287))

- **What is skipped.** Mutants listed in `caught.txt`, `unviable.txt` and `previously_caught.txt` are not tested again. Timeouts and missed mutants are not in those lists, so they always run again.
- **Key.** Mutants are matched by "file name, line, column, and description". Nothing about tests or other code is checked.
- **The docs' own caution:** "`--iterate` is a heuristic, and makes the assumption that any new changes you make won't reduce coverage, which might not be true. After you think you've caught all the mutants, you should run again without `--iterate` to make sure."

## Tools without a result cache

- **Infection** (0.35.8). There is no cross-run cache. The open request is [infection#1085](https://github.com/infection/infection/issues/1085). A maintainer there asks: "what if a mutation is caused by another file, which is technically not covered by the test?" ([comment](https://github.com/infection/infection/issues/1085#issuecomment-592486692)). Infection does turn on PHPUnit's result cache per mutant hash with `executionOrder=defects`, so earlier failures run first ([XmlConfigurationManipulator.php L131-L143](https://github.com/infection/infection/blob/0.35.8/src/TestFramework/PhpUnit/Config/XmlConfigurationManipulator.php#L131-L143)). That orders tests; it doesn't reuse a verdict.
- **Mull** (0.35.0). Incremental mode only limits mutants to `git diff` lines ([IncrementalMutationTesting.rst](https://github.com/mull-project/mull/blob/0.35.0/docs/IncrementalMutationTesting.rst)). Its old `use_cache` option cached object files, not results.
- **Go tools.** Gremlins (v0.6.0) has a diff filter ([internal/diff](https://github.com/go-gremlins/gremlins/blob/v0.6.0/internal/diff/diff.go)) and nothing more. go-mutesting (v2.3.1), ooze (v0.3.1) and mutago (v2.10.39) have no result cache: a grep for cache, incremental and history finds only in-process package-load caches.
- **Google.** Mutation runs on the changed, covered lines of each code-review snapshot. "when the developers update their code, possibly writing tests to kill mutants, we rerun mutation testing on the new code and report new mutants" ([Petrović et al., TSE 2021, §3.2.4, arXiv 2102.11378v2](https://arxiv.org/abs/2102.11378)). No result reuse across snapshots is described.
- **Meta.** [Beller et al., ICSE-SEIP 2021](https://arxiv.org/abs/2010.13464) describes no result reuse.

## Research: what is proven

**ReMT: Regression Mutation Testing** ([Zhang, Marinov, Zhang, Khurshid, ISSTA 2012](https://userweb.cs.txstate.edu/~rp31/papersSSE/regrMuteTest.pdf)) reuses (mutant, test) results from the old version.

- **Rule (§4.3, Algorithm 1).** A cell is copied only for a test that has execution history, still covers the mapped mutant, and is not in `DReachabilityCheck`. A test is in that set if (1) its old coverage *before* the mutated node hits a changed ("dangerous") edge, or (2) a dangerous edge is *statically reachable* from the mutated node, computed by a context-free-language reachability over the interprocedural CFG of the old version.
- **Why condition 2 exists.** It is there because the mutated execution can leave the paths the unmutated run took.
- **What is run anyway.** New tests always run. Unmatched mutants always run.
- **Correctness (§4.5).** The claim is "for each mutant-test result reused from the old version, the same result would be obtained if the corresponding mutant and test were run on the new version". It is argued "similarly to regression test selection". The full proof is in a tech report whose link (`webspace.utexas.edu/lz3548/...tr2012a.pdf`) is dead (tried 2026-10-26).
- **Assumptions.** None are stated in the paper. Determinism, and that all behaviour is in the analysed Java CFG (no native code or child processes), are implicit (inference). Only statement-level mutation operators are supported (§4.5). The implementation checked its incremental results against full Javalanche runs (§5).
- **Test order.** ReMT puts the old killing test first, as PIT's rule 4 does (§4.4).

**Predictive Mutation Testing** ([Zhang et al., ISSTA 2016; TSE version](https://research.facebook.com/publications/predictive-mutation-testing/)) predicts killed or survived from features, without running the mutant. It reports "above 0.80 AUC values for the majority of projects" and a speedup of up to 151.4×. It is statistical by design, with no guarantee, so it doesn't fit a guard.

## Comparison

| Tool | Kill reused while | Checks covering tests other than the killer? | Checks code the test runs? | Timeout reused? | Child processes / non-code inputs |
|---|---|---|---|---|---|
| PIT history (≤1.22.1, plugin) | mutated class + super/outer unchanged, killing test class unchanged and still covering | no | no ("unproven") | yes, if class unchanged, no test check | not seen; arcmutate warns about resources |
| StrykerJS `--incremental` | mutant span unchanged, a killing test's span unchanged and still covering | no | no (documented) | yes, unless a covering test is added or changed | not seen (documented) |
| Stryker.NET baseline | mutated file unchanged, no covering test's file changed | yes (file level) | no | yes | non-`.cs` test-project file → rerun all |
| mutmut 3 | mutated function's AST hash unchanged | no | no | yes (reset on timeout config change) | git-detected file changes, `warn` by default |
| cargo-mutants `--iterate` | same file/line/col/description | no | no | **no** | not seen ("heuristic") |
| ReMT (paper) | per (mutant, test): no changed code before the mutant (dynamic), none reachable after (static) | per test | **yes** | n/a | assumed away |
| todd #207 proposal | function body hash unchanged, unit U not stale | no (U only) | yes, what U ran unmutated | open | as far as the coverage map sees |

## What this means for todd #207

**Where the proposed slice matches prior art:**
- **The kill is keyed on the killing unit only.** PIT, StrykerJS and ReMT's per-cell reuse do the same. A kill by an unchanged U can't be undone by other tests, so not checking all covering units is fine.
- **The mutant is keyed by function body hash.** This is mutmut's key (AST hash). It is stricter than StrykerJS (mutant span) and PIT (class hash) at the function level.
- **U is stale when any code it ran changed.** This is stronger than every tool above, and it is what PIT calls unproven and Infection's maintainers worry about.
- **Survivors are not cached.** This avoids the StrykerJS #6119 failure mode, and it is the fail-closed side anyway.
- **Coverage is recomputed (or kept fresh) before reuse.** StrykerJS and PIT check that the killer still covers the mutant in the current coverage. todd gets this from `covcache.Stale`, as long as a removed or renamed test makes U disappear or go stale. Per `Stale`'s doc, a changed test file reruns its package whole.

**Gaps:**
1. **Code reached only under the mutant (ReMT condition 2).** `covcache` records what U ran *unmutated*. A mutant that flips a branch can send U into a function g that the unmutated run never executed. If g changed, U is not stale, yet the kill may have come from g's old behaviour, so this fails open. Two ways to close it:
   - **Option a: record the killing run's own coverage.** Run the mutant with coverage on and store the blocks the *mutated* run executed. Under determinism, the same code and the same test reproduce the same kill. It is exact for that execution, like Ekstazi, and costs one covered run per new kill.
   - **Option b: treat a kill as stale when any changed function is statically reachable from M** (ReMT's analysis; heavy).
   - The cheap middle ground is to also drop the kill when any function in M's package changed. This is inference; how often it costs a cache miss is unmeasured.
2. **Timeouts.** No tool re-validates a cached timeout against new timing. Following cargo-mutants, don't cache timeouts as kills: rerun them, or store them only to put U first. todd counts a timeout as detected (Q56), so a cached timeout that would now pass is a hidden survivor. mutmut's rule (reset timeouts when the timeout settings change) is the minimum if they are cached at all. The per-mutant timeout depends on the measured baseline time (Q56), so it changes between checks anyway.
3. **Kills that are not test failures.** A kill from a build failure, a panic in `init`, or a crash depends on the whole package or the process, not on M's body and U's coverage. Cache only kills that are a reported failure of U, from structured output (`go test -json` action `fail` for U's test). Don't cache build errors or "no test ran".
4. **Child processes and non-Go inputs.** A kill that happened inside an uninstrumented child process, or through `testdata`/embeds, is invisible to `Stale` unless those files are in the tree hash. This is the same blind spot as Stryker's documented limits and mutmut's `warn`. `covcache` reruns a package whole when a non-production file changes, which covers `testdata` in the package dir. A child built from other packages is covered only if the coverage map follows children (test-result-cache.md, recommendation 4).
5. **Flaky kills become permanent.** A one-off failure of U gets cached as a kill (pitest#802 shows results varying between runs). The project is assumed deterministic (memory `optimise-for-good-practice`), but a cache makes a flake sticky where a rerun would not. A cheap guard: keep the safety net of a full uncached run at Stop or CI (cargo-mutants' "run again without `--iterate`", TIA's periodic full run).
6. **Toolchain and config.** None of the tools above puts the toolchain in the key. Only mutmut keys on its own config. Put the Go version or Docker image ID, the mutator set (pitest#792) and the adapter command into the key, as test-result-cache.md recommends for verdicts.
7. **Hash strength.** PIT sums Adler32 checksums. Use a cryptographic hash, as `covcache` already does (SHA-256).
