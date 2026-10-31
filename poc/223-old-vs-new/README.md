# #223: old versions before, new versions after

Q71's rule for a test edit that ends red: the tests it **touched** that still pass get a mutant check. Each mutant of the code the old versions ran meets the old versions on the tree before and the new versions on the tree after. Caught before and missed after means lost, and the edit is denied `test-weakened`. This PoC runs the whole rule once, with no todd code, before pieces 1–3 go through the guard. It answers two questions: does the rule catch a weakening and allow the harmless edits, and what does it cost?

**Short answer:**
- **It works.** All 7 small cases give the wanted verdict once added tests count as new versions (a rename). On todd itself it catches a weakened `TestMerge` (2–3 lost), a deleted `TestMoved` (18 lost) and a plumbing test without its reason check (4 lost).
- **Cost:** a few seconds for a unit-test package. For one root plumbing test it took **6 min 11 s at 12 parallel runs**: 271 mutants in scope, each with a fresh build of the root test binary.
- **Three findings for the rule:**
  1. A rename must count the new name as a new version.
  2. Deleting a redundant test is denied unless other passing tests may catch the mutant ("B").
  3. A flaky before-run gives a **false deny**: 9 of 13 lost mutants at 12 parallel runs were flakes.

```
per test edit that ends red
────────────────────────────────────────────────────────────────────
touched = changed tests passing before and after + deleted tests that passed
new     = touched that still exist + tests the edit added that pass
  │
  ├─ none touched → allow, no runs
  ├─ cover profile of the old versions (before tree) → lines in scope
  ├─ mutago --exec=true per package in scope → mutants on those lines
  └─ per mutant, parallel:
        new versions, after tree   (A) → caught: fine, stop
        [other passing tests, after (B)]
        old versions, before tree      → caught: LOST
```

**How it was run.** `run.sh <work dir> [case...]` builds the fixtures and a Go driver (in a heredoc, so nothing joins todd's module). It then runs everything in one `golang:1.26-bookworm` container through `TODD_EXEC`: a remote 12-core Docker host, with the shared `todd-go` cache. The todd cases are todd at `837f221`, with a `TestPocRed` that always fails added to the edited package. Mutant runs use `go test -count=1 -timeout=60s -run '^(…)$' <pkg>`, and the exit code is the verdict. "baseline" (each tree's full package run with `-json`, to learn what passes) is PoC-only, because todd already knows each unit's result from its own runs. All numbers are **measured** unless marked otherwise.

## Results

Small cases: `calc.Price` (10% off from 10 items), with `TestPrice` passing and `TestFreeShipping` red. 13 mutants listed, 11 on lines `TestPrice` ran. Each case took 1.0–1.5 s in total.

| Case | Edit | Wanted | A: new versions | B: + other passing tests |
|---|---|---|---|---|
| s1-weaken | drop `TestPrice`'s `Price(10, 100)` assertion | deny | deny, 8 lost | deny, 8 |
| s2-delete | delete `TestPrice` | deny | deny, 10 | deny, 10 |
| s3-message | change only `TestPrice`'s messages | allow | allow | allow |
| s4-rename | `TestPrice` → `TestPriceOf` | allow | allow (deny, 10, before the fix in 1. below) | allow |
| s5-redundant | delete `TestPriceAgain`, a copy of `TestPrice` | allow? | **deny, 10** | allow |
| s6-fix-red | fix the red test's expectation | allow | allow, nothing touched, no runs | — |
| s7-new-red | a passing test changed to fail | allow | allow, nothing touched, no runs | — |

todd cases:

| Case | Edit | Scope | A | B | Time (j=12) |
|---|---|---|---|---|---|
| t1-weaken | `TestMerge` drops `\|\| len(got.Units) != 2` | covcache, 320 listed, 15 in scope | deny, 3 lost (`covcache.go:449`, `:455` ×2) | deny, 2 (one caught by another covcache test) | 3.6 s total |
| t2-delete | delete `TestMoved` | covcache, 18 in scope | deny, 18 (`Moved`, `covcache.go:428–439`) | deny, 18 | 4.4 s total |
| t3-plumbing | `TestProdEditOnRedBreaksPassingTest` drops its "change TestAdd first" check | 5 packages (check, covcache, cycle, judge, lang/golang), 1483 listed, 271 in scope | deny, **4 lost** after a rerun (13 at first, see 3. below) | sample only, see 2. below | listing 3.5 s, coverage 0.8 s, mutants 6 min 11 s |

The t3 runs:
- **A:** 271 runs, 9.7 s on average.
- **Old versions:** 138 runs (only the mutants A missed), 11.5 s on average.

The 4 losses:
- `judge/transition.go:105`;
- `lang/golang/units.go:160` ×2 and `:163`.

The old test fails on exactly the dropped assertion under each of the 4, for example: `reason "this edit breaks example.com/calc, …" should name TestAdd`. A rerun of the 13 with the same build cache took 1.1 s per run, so most of the 10 s is compiling and linking the root test binary under load (inference).

## Findings

1. **Rename: the new name is a new version.** Q71's "touched" pairs an old and a new version by name, so a rename is a deletion plus an added test, and every mutant is lost (s4, measured before the fix). With the edit's added tests (passing after) on the after side, the rename is allowed. Piece 3 needs that.
2. **Redundant deletion: only A or B decides.** s5 deletes a test that another passing test duplicates. Nothing is lost, but A denies. B, any other passing test of the package on the after tree, allows. B as "all other tests of the package" is too slow for the root package: in a 36-mutant sample of t3, a B run took 63 s on average (67 other root tests). B with the coverage map's choice (the tests that ran the mutant's line, `covcache.PlanFor`, minus the red tests) would cost a few such runs per mutant (inference, not measured). B also gives t1 one lost mutant fewer.
3. **A flake is a false deny.** The before-run is the only run whose failure leads to a deny. At j=12, 13 mutants of t3 came out lost. A rerun of only those 13 at j=4, with output, left 4, all genuine. The other 9 passed: their first failure was not caused by the mutant. Their output was not captured, so the cause (load, a timeout, a race) is unknown. Mutation elsewhere in todd errs the other way (a flake kills a mutant: one survivor fewer). Here, a lost mutant needs a confirming run before a deny. That costs one run per lost mutant (9 s here, at j=4).
4. **Cost is one mutation pass of the old versions' scope.** Listing (3.5 s) and coverage (0.8 s) are noise. The A run per mutant dominates, and it cannot share a build with the before run, because the test files differ. Running the before side first saves nothing: in t3, A caught 133 of 271, so about the same number of runs again. The scope is what #298 step 2 narrows for test refactors; the same narrowing applies here (inference).

## Open questions

- **A or B** for deleted and changed tests (finding 2)? B with the coverage map is the accurate one; A is simpler.
- **Confirming a loss** (finding 3): rerun each lost mutant once, alone, or count "caught before" only when the old version fails an assertion (`go test -json` `fail` on the test, not a timeout or build failure)? Both are structured. The first is cheaper to build.
- **Deadline:** 6 min for one plumbing test is under the 29-min deadline, but several touched plumbing tests grow the scope. Does piece 3 need a cap on the scope, or does it wait for #298 step 2?
