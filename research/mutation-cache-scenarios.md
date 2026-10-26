# Scenarios where a cached mutation result is reused wrongly

Companion to [mutation-result-cache.md](mutation-result-cache.md) (the reuse rules of PIT, StrykerJS, Stryker.NET, mutmut, cargo-mutants and ReMT). That note isn't repeated here. This note collects concrete **scenarios** from the tools' own test suites and issue trackers, and checks each one against todd's candidate rule for #207.

**todd's candidate rule.** Reuse "mutant M caught by unit U" only when:
- the kill was a red test failure of U;
- M's function body is unchanged;
- U is not stale. Staleness comes from U's per-test coverage *with M in place* (`covcache.Stale`): U is stale if a function body it ran changed, if code outside functions changed in a package it ran, or if a test file, testdata file or other file in U's package changed.

Survivors and timeouts are never cached.

**Short answer:**

- **The tools' test suites check only the easy cases.** Every suite tests that "mutant text changed" and "killing test changed" cause a rerun. None tests a change to a helper, a callee, a dependency, a data file or the environment. The tools' own docs list exactly those as limits (StrykerJS, PIT, arcmutate, mutmut).
- **The confirmed wrong-result bugs fall into five groups:**
  - a callee changed but the cached result stayed: [mutmut#597](https://github.com/boxed/mutmut/issues/597), open, in 3.8.0;
  - a cached survivor after new tests: [stryker-js#4372](https://github.com/stryker-mutator/stryker-js/issues/4372), [#5017](https://github.com/stryker-mutator/stryker-js/issues/5017), [#6119](https://github.com/stryker-mutator/stryker-js/issues/6119), [stryker-net#3562](https://github.com/stryker-mutator/stryker-net/issues/3562);
  - broken tests made every mutant "killed", and the cache kept it: [mutmut#99](https://github.com/boxed/mutmut/issues/99), [#163](https://github.com/boxed/mutmut/issues/163);
  - timeouts that depend on load: [mutmut#545](https://github.com/boxed/mutmut/issues/545), [pitest#802](https://github.com/hcoles/pitest/issues/802);
  - coverage taken from the mutated tree but used with pristine line numbers: [mutmut#555](https://github.com/boxed/mutmut/issues/555).
- **todd's rule handles most of them.** It reruns on a callee change (#597), it caches no survivors (#4372, #6119), and it caches no timeouts (#545).
- **It can still be WRONG where U's coverage doesn't see an input.** I found four Go cases, all inference from `covcache.Stale`'s doc comment and `golang.Classify`, not run:
  1. **A constant or package-level variable of another package P.** If U ran no block of P, P isn't in U's coverage, so a change to P's constant isn't seen.
  2. **An embedded or testdata file in another package's dir.** The change reruns only that package whole; U in a different package is not marked stale.
  3. **A change to `go.mod`/`go.sum`** (dependency upgrade, or a new `go` directive that changes loop-variable semantics). `go.mod` counts as an "other" file, so the change reruns only the package of the module root. Every package reruns only when the root has no package.
  4. **A mutant that shifts lines in its own file.** If the mutated run's coverage is stored in the mutated file's line numbers, it is compared against the wrong lines (mutmut#555).

## 1. Test suites: what each tool expects

Legend for the todd column: **reuse ✓** (todd reuses, and that is right), **rerun ✓** (todd reruns, and that is right), **rerun (cost)** (todd reruns where reuse would have been safe), **WRONG** (todd would reuse a result that is no longer true), **n/a** (no Go analogue, or survivor/timeout only).

### StrykerJS v10.1.1: `incremental-differ.spec.ts`

[packages/core/test/unit/mutants/incremental-differ.spec.ts](https://github.com/stryker-mutator/stryker-js/blob/v10.1.1/packages/core/test/unit/mutants/incremental-differ.spec.ts). The fixture is `add(a, b) { return a + b }` with one test `add(40, 2) == 42`. The kill is by that test.

| Test | Change → expectation | todd |
|---|---|---|
| [L583](https://github.com/stryker-mutator/stryker-js/blob/v10.1.1/packages/core/test/unit/mutants/incremental-differ.spec.ts#L583) | nothing changed → reuse Killed | reuse ✓ |
| [L602](https://github.com/stryker-mutator/stryker-js/blob/v10.1.1/packages/core/test/unit/mutants/incremental-differ.spec.ts#L602) | `--force` → rerun | (todd: no flag; a full uncached run at Stop or in CI plays this role) |
| [L612](https://github.com/stryker-mutator/stryker-js/blob/v10.1.1/packages/core/test/unit/mutants/incremental-differ.spec.ts#L612) | old status Ignored → rerun | n/a |
| [L623](https://github.com/stryker-mutator/stryker-js/blob/v10.1.1/packages/core/test/unit/mutants/incremental-differ.spec.ts#L623) | CRLF↔LF only → reuse | depends on the body hash: gofmt makes it moot |
| [L647](https://github.com/stryker-mutator/stryker-js/blob/v10.1.1/packages/core/test/unit/mutants/incremental-differ.spec.ts#L647)–[L671](https://github.com/stryker-mutator/stryker-js/blob/v10.1.1/packages/core/test/unit/mutants/incremental-differ.spec.ts#L671) | lines or characters added or removed *above or before* the mutant (an import, a comment) → reuse | reuse ✓ only if the key is position-independent (function + offset in body). With an absolute line in the key (#207 draft: "file, line, mutation"): **rerun (cost)** |
| [L679](https://github.com/stryker-mutator/stryker-js/blob/v10.1.1/packages/core/test/unit/mutants/incremental-differ.spec.ts#L679) | mutant's own text changed (`+`→`*`) → rerun | rerun ✓ (body changed) |
| [L687](https://github.com/stryker-mutator/stryker-js/blob/v10.1.1/packages/core/test/unit/mutants/incremental-differ.spec.ts#L687) | runner reports no per-test coverage → reuse anyway | n/a: todd always has per-unit coverage, and without it it must not reuse |
| [L703](https://github.com/stryker-mutator/stryker-js/blob/v10.1.1/packages/core/test/unit/mutants/incremental-differ.spec.ts#L703)–[L727](https://github.com/stryker-mutator/stryker-js/blob/v10.1.1/packages/core/test/unit/mutants/incremental-differ.spec.ts#L727) | different mutator, replacement, location or file name → no reuse | rerun ✓ (key mismatch). A function moved to another file → rerun (cost) |
| [L843](https://github.com/stryker-mutator/stryker-js/blob/v10.1.1/packages/core/test/unit/mutants/incremental-differ.spec.ts#L843)–[L883](https://github.com/stryker-mutator/stryker-js/blob/v10.1.1/packages/core/test/unit/mutants/incremental-differ.spec.ts#L883) | test file: lines added above the test, text before or after it, a second test added below → reuse Killed | **rerun (cost)**: any change to a test file makes the package stale. Safe, but this is the most common miss in a TDD cycle |
| [L893](https://github.com/stryker-mutator/stryker-js/blob/v10.1.1/packages/core/test/unit/mutants/incremental-differ.spec.ts#L893) | code added inside the killing test → rerun | rerun ✓ |
| [L916](https://github.com/stryker-mutator/stryker-js/blob/v10.1.1/packages/core/test/unit/mutants/incremental-differ.spec.ts#L916), [L927](https://github.com/stryker-mutator/stryker-js/blob/v10.1.1/packages/core/test/unit/mutants/incremental-differ.spec.ts#L927) | generated tests (`for … it()`, `test.each`) share a start position → reuse ([#3909](https://github.com/stryker-mutator/stryker-js/issues/3909)) | n/a: the unit is the top-level `TestX`, so table rows aren't separate ids |
| [L937](https://github.com/stryker-mutator/stryker-js/blob/v10.1.1/packages/core/test/unit/mutants/incremental-differ.spec.ts#L937) | Survived, a test removed → reuse Survived | n/a (no survivors cached) |
| [L945](https://github.com/stryker-mutator/stryker-js/blob/v10.1.1/packages/core/test/unit/mutants/incremental-differ.spec.ts#L945) | Survived, a test added → rerun | n/a (survivors always rerun) |
| [L953](https://github.com/stryker-mutator/stryker-js/blob/v10.1.1/packages/core/test/unit/mutants/incremental-differ.spec.ts#L953) | Killed, another test (not the killer) removed → reuse | **rerun (cost)**: same test file → package stale. Reuse would be right |
| [L963](https://github.com/stryker-mutator/stryker-js/blob/v10.1.1/packages/core/test/unit/mutants/incremental-differ.spec.ts#L963) | killing test removed → rerun | rerun ✓ (U gone) |
| [L972](https://github.com/stryker-mutator/stryker-js/blob/v10.1.1/packages/core/test/unit/mutants/incremental-differ.spec.ts#L972) | **static** mutant (module-level code, no per-test coverage), Killed → reuse | Go analogue: a mutant in a package-level var initializer or `init`. Its kill depends on the whole package at load time, not on U. **Don't cache**, or key it on the package |
| [L1010](https://github.com/stryker-mutator/stryker-js/blob/v10.1.1/packages/core/test/unit/mutants/incremental-differ.spec.ts#L1010) | test body changed → counted as removed + added | rerun ✓ |
| [L1026](https://github.com/stryker-mutator/stryker-js/blob/v10.1.1/packages/core/test/unit/mutants/incremental-differ.spec.ts#L1026)–[L1081](https://github.com/stryker-mutator/stryker-js/blob/v10.1.1/packages/core/test/unit/mutants/incremental-differ.spec.ts#L1081) | results for files not mutated this run are kept, and dropped only inside the mutated scope | relevant: entries for functions outside today's diff must survive, not be evicted |

**e2e** [`e2e/test/incremental`](https://github.com/stryker-mutator/stryker-js/tree/v10.1.1/e2e/test/incremental) ([verify.js L40-L49](https://github.com/stryker-mutator/stryker-js/blob/v10.1.1/e2e/test/incremental/verify/verify.js#L40-L49)). Between the two runs it changes:
- `math.js`: `a + b` → `a - b`;
- `concat.js`: the greet text;
- `log.js`: the log text;
- `math.spec.js`: the weak `multiply(2, 0)` test becomes `multiply(2, 3) == 6`;
- `concat.spec.js`: the expected greeting.

It expects 4 reused results with full per-test data. The weak-to-strong test edit must turn the old `*`→`/` survivor into a rerun. In todd that is a survivor, so it always reruns. A test file edit makes U's package stale → rerun ✓.

**Interrupt e2e** [`incremental-interrupt/verify.js` L57](https://github.com/stryker-mutator/stryker-js/blob/v10.1.1/e2e/test/incremental-interrupt/verify/verify.js#L57), [L89](https://github.com/stryker-mutator/stryker-js/blob/v10.1.1/e2e/test/incremental-interrupt/verify/verify.js#L89). After SIGINT a partial report is saved, and a loop of interrupted runs must eventually test all 9 mutants. todd: a run cut by the watchdog or a deny must not record its in-flight mutants as kills. A signal-killed `go test` exits non-zero without a framed `fail` for U, so only the "red test failure" condition protects this.

### Stryker.NET 4.14.0: since and baseline

| Test | Change → expectation | todd |
|---|---|---|
| [SinceMutantFilterTests L38](https://github.com/stryker-mutator/stryker-net/blob/stryker%404.14.0/src/Stryker.Core/Stryker.Core.UnitTest/MutantFilters/SinceMutantFilterTests.cs#L38) | no changed files → all mutants Ignored ("not changed") | reuse ✓ |
| [L69](https://github.com/stryker-mutator/stryker-net/blob/stryker%404.14.0/src/Stryker.Core/Stryker.Core.UnitTest/MutantFilters/SinceMutantFilterTests.cs#L69) | the mutant's source file changed → all its mutants rerun | todd is finer: only M's function. Another function in the same file → reuse ✓ (the PoC's "unrelated func edit") |
| [L101](https://github.com/stryker-mutator/stryker-net/blob/stryker%404.14.0/src/Stryker.Core/Stryker.Core.UnitTest/MutantFilters/SinceMutantFilterTests.cs#L101) | a covering test's file changed, mutant's file unchanged → rerun | rerun ✓ |
| [L189](https://github.com/stryker-mutator/stryker-net/blob/stryker%404.14.0/src/Stryker.Core/Stryker.Core.UnitTest/MutantFilters/SinceMutantFilterTests.cs#L189) | NoCoverage, nothing changed → Ignored (bug [#1622](https://github.com/stryker-mutator/stryker-net/issues/1622), [#3562](https://github.com/stryker-mutator/stryker-net/issues/3562)) | n/a (not a kill) |
| [L237](https://github.com/stryker-mutator/stryker-net/blob/stryker%404.14.0/src/Stryker.Core/Stryker.Core.UnitTest/MutantFilters/SinceMutantFilterTests.cs#L237) | test file 1 changed → only mutants covered by tests in file 1 rerun; file 2's stay | matches todd's package granularity: rerun ✓ / reuse ✓ |
| [L281](https://github.com/stryker-mutator/stryker-net/blob/stryker%404.14.0/src/Stryker.Core/Stryker.Core.UnitTest/MutantFilters/SinceMutantFilterTests.cs#L281) | tests changed, mutant has no covering-test info → Ignored (reused) | todd must **not** reuse without coverage of U |
| [L314](https://github.com/stryker-mutator/stryker-net/blob/stryker%404.14.0/src/Stryker.Core/Stryker.Core.UnitTest/MutantFilters/SinceMutantFilterTests.cs#L314) | a non-`.cs` file (`config.json`) in the test project changed → rerun **all** | todd: an other file in U's package → U stale ✓. In *another* package → **WRONG** if U reads it (scenario G4 below) |
| [BaselineMutantFilterTests L238](https://github.com/stryker-mutator/stryker-net/blob/stryker%404.14.0/src/Stryker.Core/Stryker.Core.UnitTest/MutantFilters/BaselineMutantFilterTests.cs#L238) | mutant's source text + mutator match the baseline → status copied (Killed) | reuse ✓ |
| [L301](https://github.com/stryker-mutator/stryker-net/blob/stryker%404.14.0/src/Stryker.Core/Stryker.Core.UnitTest/MutantFilters/BaselineMutantFilterTests.cs#L301) | two current mutants match one baseline entry → both Pending ("inconclusive") | todd: two identical mutations in one function (`a+b+c`) need an index or column in the key, or they collide (see also [mutmut#280](https://github.com/boxed/mutmut/issues/280)) |
| [L186](https://github.com/stryker-mutator/stryker-net/blob/stryker%404.14.0/src/Stryker.Core/Stryker.Core.UnitTest/MutantFilters/BaselineMutantFilterTests.cs#L186), [L374](https://github.com/stryker-mutator/stryker-net/blob/stryker%404.14.0/src/Stryker.Core/Stryker.Core.UnitTest/MutantFilters/BaselineMutantFilterTests.cs#L374) | no source for the mutant, or file not in the baseline → run | rerun ✓ |

### PIT 1.22.1 core (identical in the pitest-history plugin)

The plugin is at [pitest-history@6374d59](https://github.com/pitest/pitest-history/tree/6374d597be7971370738c5e8c19d1169295b3eff/src/test/java/org/pitest/mutationtest/incremental). Its test method names are identical (diffed); its lines are about 10 lower. PIT 1.22.1 has no `DefaultCodeHistoryTest`; the class is `CodeHistoryTest`.

| Test | Change → expectation | todd |
|---|---|---|
| [IncrementalAnalyserTest L84](https://github.com/hcoles/pitest/blob/1.22.1/pitest-entry/src/test/java/org/pitest/mutationtest/incremental/IncrementalAnalyserTest.java#L84) | new mutant, no history → run | rerun ✓ |
| [L99](https://github.com/hcoles/pitest/blob/1.22.1/pitest-entry/src/test/java/org/pitest/mutationtest/incremental/IncrementalAnalyserTest.java#L99), [L118](https://github.com/hcoles/pitest/blob/1.22.1/pitest-entry/src/test/java/org/pitest/mutationtest/incremental/IncrementalAnalyserTest.java#L118) | Survived: coverage changed → rerun / unchanged → reuse | n/a |
| [L135](https://github.com/hcoles/pitest/blob/1.22.1/pitest-entry/src/test/java/org/pitest/mutationtest/incremental/IncrementalAnalyserTest.java#L135), [L150](https://github.com/hcoles/pitest/blob/1.22.1/pitest-entry/src/test/java/org/pitest/mutationtest/incremental/IncrementalAnalyserTest.java#L150) | TimedOut: class changed → rerun / class unchanged → reuse TimedOut (tests not checked) | n/a (todd doesn't cache timeouts). PIT's rule would be WRONG after a test edit that removes the infinite loop |
| [L165](https://github.com/hcoles/pitest/blob/1.22.1/pitest-entry/src/test/java/org/pitest/mutationtest/incremental/IncrementalAnalyserTest.java#L165) | Killed, neither class nor killing test changed → reuse | reuse ✓ |
| [L188](https://github.com/hcoles/pitest/blob/1.22.1/pitest-entry/src/test/java/org/pitest/mutationtest/incremental/IncrementalAnalyserTest.java#L188) | killed by two tests, one test class changed, one unchanged → reuse, credited to the unchanged one | todd: store **all** failing units of the kill run, and reuse if any one of them is not stale. Storing only the first one costs a rerun |
| [L221](https://github.com/hcoles/pitest/blob/1.22.1/pitest-entry/src/test/java/org/pitest/mutationtest/incremental/IncrementalAnalyserTest.java#L221) | killing test class changed → rerun | rerun ✓ |
| [L246](https://github.com/hcoles/pitest/blob/1.22.1/pitest-entry/src/test/java/org/pitest/mutationtest/incremental/IncrementalAnalyserTest.java#L246), [L270](https://github.com/hcoles/pitest/blob/1.22.1/pitest-entry/src/test/java/org/pitest/mutationtest/incremental/IncrementalAnalyserTest.java#L270) | class or test changed → rerun with the last killer first | todd should do this too: the cheapest miss |
| [CodeHistoryTest L66](https://github.com/hcoles/pitest/blob/1.22.1/pitest-entry/src/test/java/org/pitest/mutationtest/incremental/CodeHistoryTest.java#L66)–[L104](https://github.com/hcoles/pitest/blob/1.22.1/pitest-entry/src/test/java/org/pitest/mutationtest/incremental/CodeHistoryTest.java#L104) | new class / different hash / **modified superclass** → changed; same hash → unchanged | Go analogue of a superclass: an embedded struct. A changed promoted method that U ran → stale ✓. A new method that shadows a promoted one, or makes the type satisfy an interface: Q66 puts it outside function bodies, so the package is stale → rerun ✓ |
| [HistoryTest L52](https://github.com/hcoles/pitest/blob/1.22.1/pitest-entry/src/test/java/org/pitest/mutationtest/incremental/HistoryTest.java#L52)–[L117](https://github.com/hcoles/pitest/blob/1.22.1/pitest-entry/src/test/java/org/pitest/mutationtest/incremental/HistoryTest.java#L117) (end to end) | no change → 0 tests run. Class touched → same kills, tests run. Test altered → tests run. **Test removed → 0 detected.** Test added → 1 detected. Slow killer is tried first after a class change | all rerun ✓ / reuse ✓. The "test removed" case needs U's disappearance to drop its kills |

### mutmut 3.8.0

All in [tests/mutation/test_mutation.py](https://github.com/boxed/mutmut/blob/3.8.0/tests/mutation/test_mutation.py).

| Test | Change → expectation | todd |
|---|---|---|
| [L1344](https://github.com/boxed/mutmut/blob/3.8.0/tests/mutation/test_mutation.py#L1344), [L1350](https://github.com/boxed/mutmut/blob/3.8.0/tests/mutation/test_mutation.py#L1350) | function body changed → new hash; comment only → same hash (`ast.dump`) | a comment in M's function: rerun (cost) unless the body hash ignores comments |
| [L1388](https://github.com/boxed/mutmut/blob/3.8.0/tests/mutation/test_mutation.py#L1388) | `foo` changed, `bar` unchanged → foo's mutants reset, bar's kept | reuse ✓ for bar, **if** no unit that killed bar's mutants ran foo. mutmut keeps bar even when bar calls foo ([#597](https://github.com/boxed/mutmut/issues/597)) |
| [L1452](https://github.com/boxed/mutmut/blob/3.8.0/tests/mutation/test_mutation.py#L1452) | a method body changed → reset | rerun ✓ |
| [L1572](https://github.com/boxed/mutmut/blob/3.8.0/tests/mutation/test_mutation.py#L1572) | callee B changed → the B edges are dropped from the call graph (test selection only, not verdicts) | — |
| [L1670](https://github.com/boxed/mutmut/blob/3.8.0/tests/mutation/test_mutation.py#L1670) | timeout config changed → only timeouts reset | n/a |
| [L1687](https://github.com/boxed/mutmut/blob/3.8.0/tests/mutation/test_mutation.py#L1687) | type-check command changed → reset only the verdicts whose "caught by type checker" flips | Go analogue: `go vet` or build-failure "kills". Don't cache them as kills by U |
| [L1711](https://github.com/boxed/mutmut/blob/3.8.0/tests/mutation/test_mutation.py#L1711) | pytest args changed → full reset | todd: put the test command / `TODD_EXEC` / GOFLAGS / `-tags` into the key (not in the rule yet) |
| [L1746](https://github.com/boxed/mutmut/blob/3.8.0/tests/mutation/test_mutation.py#L1746) | cache from before the fingerprint existed → silently kept | todd: an entry without a key version → drop it |
| [L1761](https://github.com/boxed/mutmut/blob/3.8.0/tests/mutation/test_mutation.py#L1761), [L1775](https://github.com/boxed/mutmut/blob/3.8.0/tests/mutation/test_mutation.py#L1775) | `pyproject.toml` / `uv.lock` changed → *warn and keep* (default) or rerun all | `go.mod`/`go.sum`: see G5 below |
| [test_line_spans.py L135](https://github.com/boxed/mutmut/blob/3.8.0/tests/mutation/test_line_spans.py#L135) | stale line-span index → ignored, not used | the same class as #555: positions from another tree version must not be applied |

### cargo-mutants v27.1.0

The only test is [`iterate_retries_missed_mutants` (tests/main.rs L1701)](https://github.com/sourcefrog/cargo-mutants/blob/v27.1.0/tests/main.rs#L1701):

1. Untested `is_two` → 3 missed ([L1718](https://github.com/sourcefrog/cargo-mutants/blob/v27.1.0/tests/main.rs#L1718)).
2. A test is added → all caught ([L1768](https://github.com/sourcefrog/cargo-mutants/blob/v27.1.0/tests/main.rs#L1768)).
3. `--iterate` twice → nothing to test ([L1804](https://github.com/sourcefrog/cargo-mutants/blob/v27.1.0/tests/main.rs#L1804)).
4. A new function `not_two` that calls `is_two` → only its mutants are tested ([L1839](https://github.com/sourcefrog/cargo-mutants/blob/v27.1.0/tests/main.rs#L1839)).
5. A test catches some of them → the rest stay missed ([L1876](https://github.com/sourcefrog/cargo-mutants/blob/v27.1.0/tests/main.rs#L1876)).
6. Another test is added → all caught, and `previously_caught.txt` accumulates ([L1905](https://github.com/sourcefrog/cargo-mutants/blob/v27.1.0/tests/main.rs#L1905)).

No step changes code that a caught mutant's test runs, so the "heuristic" caveat is never exercised. todd: steps 1–6 are reuse ✓ / rerun ✓. Step 4 is the "new caller of a function with cached kills" case. The kills on `is_two` stay valid, because their units didn't change.

## 2. Issue trackers: wrong results in incremental mode

| Issue | What went wrong | Root cause | todd |
|---|---|---|---|
| [mutmut#597](https://github.com/boxed/mutmut/issues/597) (open, 3.8.0) | the callee `add` changed; the caller `total`'s cached results stayed, including a survivor | the call graph is recorded, but verdicts are keyed only on the mutant's own function hash | rerun ✓: U ran `add` → stale. This is the PoC's "production helper weaker" |
| [mutmut#99](https://github.com/boxed/mutmut/issues/99), [#163](https://github.com/boxed/mutmut/issues/163) | tests broken (or an ES connection down) → every mutant "killed" and cached | no clean baseline run before trusting a kill | todd: record a kill only if U passed **unmutated** in the same tree (red-with-M, green-without-M) |
| [mutmut#40](https://github.com/boxed/mutmut/issues/40) | a different `--runner` (a new test file passed through the runner) still hit the cache | the runner command is not in the key | put the test command in the key |
| [mutmut#545](https://github.com/boxed/mutmut/issues/545) (open) | the timeout budget ignores parallelism → spurious ⏰, and "cached ⏰ verdicts replay as final" | timeout = f(solo baseline), not f(load) | n/a: no timeouts cached. Supports that decision |
| [mutmut#555](https://github.com/boxed/mutmut/issues/555) (open) | after caching, covered lines are measured on `mutants/` (shifted by the trampoline) but applied to the pristine source → mutants silently dropped | coverage recorded in another tree's coordinates | **WRONG risk for todd**: the rule uses U's coverage *with M in place*. If M changes the line layout of its file, those blocks must be mapped back to pristine lines, or `Stale` compares the wrong ranges (G7) |
| [mutmut#280](https://github.com/boxed/mutmut/issues/280) | duplicate lines → the cached status of the first one was used | key = line text, not position | key needs function + position/index |
| [mutmut#511](https://github.com/boxed/mutmut/issues/511) | tests that clear `os.environ` deactivate the mutant → false survivors | mutant switch via env var | n/a for todd's overlay or rewrite mutants (fail-closed anyway) |
| [stryker-js#4372](https://github.com/stryker-mutator/stryker-js/issues/4372), [#6119](https://github.com/stryker-mutator/stryker-js/issues/6119), [#6278](https://github.com/stryker-mutator/stryker-js/issues/6278) | a static mutant kept Survived (with the old `testsCompleted: 56`) after tests that kill it were added | static mutants have no per-test coverage, so a new test doesn't invalidate | n/a (survivors not cached). #6278 adds a lesson: **mark reused results** in todd's output |
| [stryker-js#5017](https://github.com/stryker-mutator/stryker-js/issues/5017) | new tests didn't change the report under `coverageAnalysis: "all"` | no per-test coverage → a new test is invisible | n/a for kills; todd needs per-unit coverage for every reuse |
| [stryker-js#4085](https://github.com/stryker-mutator/stryker-js/issues/4085) | a renamed or moved test file kept its old coverage in the incremental file | the old test id is not dropped | todd: a renamed `TestX` is a new unit, and the old U is gone → its kills must be dropped (rerun ✓ if lookup is by U) |
| [stryker-js#3909](https://github.com/stryker-mutator/stryker-js/issues/3909) | `test.each` rows rerun every time | several tests share one start position | n/a (the unit is the top-level test) |
| [stryker-js#6004](https://github.com/stryker-mutator/stryker-js/issues/6004) (open) | vitest test ids differ on every run | numeric ids in discovery order | todd's unit ids are names; keep them so (no index-based ids) |
| [stryker-js#6150](https://github.com/stryker-mutator/stryker-js/issues/6150) | a mutant that breaks collection (import-time throw) → reported Survived | a collection error isn't a test failure | todd: a package-level failure (no framed `fail` for U) is detected but **not cacheable** as "killed by U" |
| [stryker-js#6257](https://github.com/stryker-mutator/stryker-js/issues/6257) (open) | the partial report is lost on a double SIGINT | exit handler | todd: write cache entries per finished mutant, atomically (`covcache.Save` already uses rename) |
| [stryker-js#6182](https://github.com/stryker-mutator/stryker-js/issues/6182) | cache shared across worktrees | — | todd: entries must be content-keyed, and checked against the tree they were recorded in, not against a branch or HEAD |
| [stryker-net#1803](https://github.com/stryker-mutator/stryker-net/issues/1803) (open) | a maintainer: without the since filter "All mutants covered by the old result could have wrong results" | the baseline reused without a change check | — |
| [stryker-net#3921](https://github.com/stryker-mutator/stryker-net/issues/3921) (open) | an empty test file path is treated as changed → everything reruns | missing test location | cost only. todd: a unit without coverage → rerun, never reuse |
| [stryker-net#3717](https://github.com/stryker-mutator/stryker-net/issues/3717) (open) | `--since` matches the target branch by substring → diff against the wrong branch | name lookup | n/a (todd diffs content) |
| [stryker-net#3331](https://github.com/stryker-mutator/stryker-net/issues/3331) | `ignore-changes-in: ["**/*", "!**/*.cs*"]` silently ignored every change | negation not supported | don't offer "ignore these files" knobs |
| [stryker-net#2553](https://github.com/stryker-mutator/stryker-net/issues/2553) | a maintainer: "a test file may also contain test setup or teardown methods that impact all tests" | test span ≠ what the test runs | todd: per-file test staleness covers `TestMain` and helpers in `_test.go` ✓ |
| [pitest#802](https://github.com/hcoles/pitest/issues/802) (open) | the same code gives different history files in CI | "timeouts and/or static initialisation code" (maintainer). The FAQ: [faq.markdown L211-L227](https://github.com/hcoles/pitest-site/blob/614bec6fd16670852e94c8cc03a002f6bf05db09/pages/faq.markdown#L211-L227) | timeouts n/a. Static init → G2 |
| [pitest#742](https://github.com/hcoles/pitest/issues/742) | intermittent coverage holes; fixed in 1.5.0: "Coverage of code that ran before the first test in the suite was not being recorded" (JUnit 5) | init-time code is not attributed to any test | **G2 for todd**: code run by `init()` or package var initializers before `TestX` starts — is it in U's coverage? |
| [pitest#763](https://github.com/hcoles/pitest/issues/763) | TestNG: history never reused | coverage per class, history per method | n/a (todd uses one unit definition, Q65/#183) |
| [pitest#792](https://github.com/hcoles/pitest/issues/792), [#568](https://github.com/hcoles/pitest/issues/568) | history not keyed on the mutator set; the format is "brittle … between versions" | — | key on the mutator set and a cache format version |
| [pitest#1120](https://github.com/hcoles/pitest/issues/1120) | the maintainer repeats that class behaviour depends on dependencies (and points to arcmutate) | — | — |
| [cargo-mutants#423](https://github.com/sourcefrog/cargo-mutants/issues/423) (open) | a mutant fails t1 and hangs t2 → counted as a timeout | the harness doesn't stop at the first failure | todd: if U fails (framed `fail`) before the timeout hits, that is a cacheable kill. A pure timeout is not |

## 3. Go scenarios the sources point to, with todd's verdict

These come from mapping the above onto Go and `covcache.Stale`'s documented behaviour. They are inference, not run.

- **G1. A const or package-level var in another package that U runs no block of.** Go inlines `const`s, and a `var X = T{…}` literal runs no coverable block. If `q.F` uses `p.Limit` and U runs only q's code, then p is not among U's packages. An edit to `p.Limit` (outside functions) only makes stale the units that ran code of p → **WRONG**. Same for struct tags read by reflection (`encoding/json`) and for type changes in p.
- **G2. Init-time code.** The kill depends on `init()` or a package var initializer (`var table = build()`). Whether that code is in U's coverage depends on how per-unit coverage is cut (one process per unit: yes; counter snapshots per test: no, see pitest#742). If not → **WRONG** when `build` changes. A mutant *inside* an initializer is the static-mutant case: don't cache it.
- **G3. A child process.** `go run ./cmd/x` or a binary built in `TestMain`: the PoC covers it.
- **G4. An embedded file or testdata of another package.** U in q calls `p.Load()`, which reads a `//go:embed` file or `../p/testdata/x`. A change to that file reruns p whole, but q's U is not stale → **WRONG**. Same-package testdata → stale ✓ (PoC "testdata loosened").
- **G5. `go.mod` / `go.sum` / `go.work` / `vendor/`.**
  - A dependency upgrade (say go-cmp or testify changes behaviour) or a `go` directive bump (1.21→1.22 changes `for` loop-variable semantics) is an "other" file at the root. Per `packageOf` that reruns only the root package, or the whole map if the root has no package. If the root has a package → **WRONG** for every other package.
  - Vendored `.go` files aren't in U's coverage → **WRONG**.
- **G6. The toolchain or the test command.** A change of Go version, Docker image, `-tags`, GOFLAGS, `TODD_EXEC` or the mutator set isn't in the tree → **WRONG** unless it is in the key (mutmut L1711, pitest#792).
- **G7. A mutant that changes the line layout of its own file.** The mutated-run coverage must be stored in pristine coordinates (mutmut#555). Otherwise `Stale`'s block ranges for M's file are off → **WRONG** or spurious rerun.
- **G8. A kill that is not U's red failure.** Compile error, vet error, panic in `init`, a package-level `FAIL` without a framed test `fail`, a signal or watchdog kill, U already red unmutated (mutmut#99). Detected, but **not cacheable** as "killed by U".
- **G9. Several units fail under M.** Store all of them; reuse while any one is not stale (PIT L188). Storing one costs a rerun, not a wrong result.
- **G10. Order and shared state.** If U fails under M only because another test V ran first in the same process and left global state, a change to V (another package) doesn't make U stale → **WRONG**. That is impossible if each unit runs in its own process with `-run '^U$'`; check how the kill run is cut. memory `optimise-for-good-practice` accepts order-dependent tests as a gap.
- **G11. A flaky kill.** Cached forever (pitest#802). Accepted risk; the full uncached run at Stop or in CI catches it.
- **G12. Position-only change.** Lines added above M's function, or the function moved within the file: reuse is right, but an absolute line in the key → rerun (cost; StrykerJS L647-L671).
- **G13. Renamed or removed killing test.** U is gone → drop its kills (StrykerJS #4085, PIT HistoryTest L91).
- **G14. A new interface implementation or a new method that changes dispatch.** U runs `x.(Stringer)`, and a new `String()` method appears. That is outside functions (Q66) → package stale → rerun ✓.

## Scenarios todd's PoC should add

Each line: base tree → edit → test that catches M → right answer. **[covered]** marks the ones the PoC already has.

1. **[covered]** unrelated func edit: base `Add`, `Sub` with tests; edit `Sub`'s body; `TestAdd` kills M in `Add` → reuse.
2. **[covered]** other test refactored: edit `TestSub` in another package; `TestAdd` kills M → reuse. Same file → rerun (cost).
3. **[covered]** mutant's func edited: edit `Add`'s body; M in `Add` → rerun.
4. **[covered]** production helper weaker: `Add` calls `norm()`; `norm` edited so it masks the mutant; `TestAdd` → rerun, which now gives a survivor (mutmut#597).
5. **[covered]** test helper weaker: `assertEq` in `helpers_test.go` loosened; `TestAdd` → rerun → survivor.
6. **[covered]** testdata loosened: golden in `testdata/` of `TestAdd`'s package regenerated weaker → rerun → survivor.
7. **[covered]** const outside funcs (same package): `const scale = 2` used by `Add`; edit to 1 → rerun.
8. **[covered]** child process: `TestCLI` runs `go run ./cmd/x`, which calls `Add`; M in `Add`, then an edit in `cmd/x` weakens its output check → rerun.
9. **[covered]** test helper stricter (old survivor): a survivor is never cached → rerun → now killed.
10. **[covered]** new test: add `TestAddNeg` → old kills reused, survivors rerun.
11. **[covered]** mutant opens a path into a function that then changes: M flips `if neg {…}` so `TestAdd` reaches `abs()` only under M; `abs` weakened → rerun (mutated-run coverage).
12. **cross-package const (G1):** `p.Limit = 10` used inline by `q.Clamp`; `TestClamp` in q kills M in `Clamp`; edit `p.Limit` so the mutant becomes equivalent → must rerun → survivor. Expect todd **WRONG** today.
13. **cross-package var literal / struct tag (G1):** `var p.Default = Cfg{Retries: 3}`, or a json tag in p; `TestQ` kills M; the literal or tag changes so M is masked → must rerun.
14. **embedded file of another package (G4):** `p` has `//go:embed rules.txt`; `TestQ` in q calls `p.Rules()` and kills M in `q.Apply`; `rules.txt` edited to mask M → must rerun.
15. **testdata of another package (G4):** `TestQ` reads `../p/testdata/in.json`; that file is loosened → must rerun.
16. **go.mod `go` directive (G5):** module with a root package; `q.Collect` captures a loop variable; under `go 1.21` `TestCollect` kills M, under `go 1.22` M is equivalent; bump the directive → must rerun.
17. **dependency upgrade (G5):** `go.mod` gets a `replace` that points `lib` at a copy outside the module whose `lib.Equal` is weaker; `TestQ` in `q` uses `lib.Equal` and the module root has a package → must rerun.
18. **init-time code (G2):** `var table = build()` in p; `TestLookup` kills M in `Lookup` via `table`; `build` weakened → must rerun. Shows whether init coverage reaches U.
19. **mutant in a package var initializer (StrykerJS L972):** M in `var limit = 2 + 1` → never cached as killed by U.
20. **line-shifting mutant (G7):** a mutator that deletes a statement in `Add` (file lines shift); `helper()` below it in the same file then changes; `TestAdd` ran `helper` under M → must rerun.
21. **kill not by U (G8):** M makes `Add` fail to compile, or panics in `init` → detected, not cached; the next check reruns it.
22. **U red without M (mutmut#99):** the edit breaks `TestAdd` unmutated; M "fails" `TestAdd` → no kill recorded, and the old kill is not reused.
23. **two killers (PIT L188):** `TestAdd` and `TestSum` both fail under M; edit `TestSum`'s package → reuse via `TestAdd`.
24. **renamed killer (StrykerJS #4085):** rename `TestAdd`→`TestAddition` with an identical body → no reuse via the old name; rerun.
25. **two identical mutations in one function (Stryker.NET L301):** `a + b + c`, the second `+` is killed and the first survives → separate entries, no crossover.
26. **lines added above the function (StrykerJS L647):** add an import or comment above `Add` → reuse (if the key is position-independent) — cost check, not safety.
27. **killed and hung (cargo-mutants#423):** M makes `TestA` fail and `TestB` loop; the framed `fail` of `TestA` arrives before the timeout → cacheable as a kill by `TestA`. With the timeout only → not cached.
28. **interrupted run (StrykerJS interrupt e2e):** the watchdog kills `go test` mid-mutant → nothing recorded for that mutant; the next check reruns it.
29. **toolchain or command change (G6):** the same tree with a different `-tags` or Go image → no reuse.
