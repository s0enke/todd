# On a tree that isn't green, no edit may break a test that passed

Under [0006](0006-only-green-needs-every-test.md) (Q59), red, amber and unscaffolded trees were told from the dirty tests only. A production edit on such a tree could therefore break a committed test that passed and nobody saw it. Once broken, that test kept the tree red, and then every later edit was allowed too. Test edits had the same hole: on a red tree any test edit that kept the suite red was allowed, so a passing test could be weakened or deleted while another test kept the tree red. On #194 an edit broke `TestExecPrefix` this way (#68). Now on every tree that isn't green, todd compares test by test, before and after the edit (Q67):

- **Production edit:** after the edit todd runs the dirty tests plus the affected tests ([0007](0007-affected-tests-only.md)). Only the tests that fail there are rerun on the tree before the edit. A test that passed before and is broken after denies the edit with `breaks-passing-test`. Broken means it failed, its package doesn't build, or it has no result (an earlier panic, a timeout, `os.Exit`). A test that was already red, also one red at HEAD, is ordinary red.
- **Test edit:** every test that reaches the changed test code must fail after the edit. A test reaches it when it is the changed test function itself, or when the static call graph has it calling a changed helper. A changed test that still passes is a refactor or a weakening, and both wait for green (`test-passes`). The one exception: a test edit that turns a test red at HEAD green, when no mutant is lost.

Every deny names the tests involved and the way out. Green trees keep their rules (`refactor-breaks-tests`, Q56).

## Considered Options

- **Full suite on every red edit**: exact, but 84 s per edit on todd. That is what 0006 removed.
- **Only dirty tests on red** (0006): cheap, but blind to collateral breakage.
- **Use the HEAD map's failed flags as "before"**: no extra run, but the map can be missing or older than the tree. A rerun of only the failures on the tree before the edit costs only on the deny path.
- **Deny when an already-broken test stays broken** ("fix HEAD first"): stricter, but a test red at HEAD is ordinary red work, and multi-step fixes would be impossible.
- **Allow a broken build in between** (#76 as it was): this hides collateral breakage until the build compiles again, and then the tree before the edit is amber and has no "passed before". Most multi-edit changes can be ordered so each edit compiles (parallel change). Moves need a refactoring tool (#96).
- **Rerun every test of a package that stops building, to learn which passed** (this ADR until 2026-11-06): exact, but ~4.5 min per deny on todd, on every retry. It only tells apart a package whose tests (and its importers' tests) all failed already: hardly reachable, and the amber it allows leads only to `amber-passes`. Replaced by `breaks-build` (#415).
- **Weakening check by mutation on every red test edit**, or **once at red → green against HEAD**: the per-test "must fail after" rule makes both unnecessary, and refactors stay green-only.
- **Prior art** (`research/red-baseline-prior-art.md`): Google TAP and Chromium CQ compare each test's pass → fail against an earlier trusted state. TDD Guard and Zorro/Besouro have no red-baseline handling.

## Consequences

- Q59's accepted blind spot (a clean test that panics because of dirty code, scenario `amber/clean-panic-unseen`) is gone for affected tests.
- Transition rules work on per-unit results (pass, fail, no result), not one suite result (Q60 amended).
- On a tree that isn't green, a failed build after the edit is no longer final (#197, #222): the affected tests still run, and packages whose tests passed count as broken. Since 2026-11-06 (#415): a production edit that stops a package's tests from building that built before is denied `breaks-build` with no test run; a package already broken before is ignored. Without a map of HEAD (HEAD does not build) every test is affected. `breaks-passing-test` comes before the amber and unscaffolded denies, since it names the test and the way out.
- #76 amended: amber in between is allowed only when it breaks no passing test. #96 loses its "allow green → amber → green" option.
- Flaky tests are an accepted gap. False denies get `false-block`.
- Whether an expected value is right is outside todd: a test red at HEAD "fixed" to match buggy code passes the exception. The diff and CI show it.
- Slices: #219 to #225 under spec #218.
