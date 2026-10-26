# Only green needs every test; red and amber come from the dirty tests

Superseded for trees that aren't green by [0008](0008-no-edit-breaks-a-passing-test.md).

A check used to run the whole suite before and after each edit, also on a red tree that stays red: most steps of a TDD cycle. On todd itself that was 162 s of a 200 s check (#151). Red needs one test that fails on an assertion, and amber from broken code shows when the packages compile. So todd compiles every package and runs the dirty tests (every test in a test file changed since HEAD); only when they cannot decide, or the answer would be green, does it run more: later the tests whose coverage reaches the changed files (#145), for now the full suite.

## Considered Options

- **Full suite for every check** (before): exact, but slow on every step.
- **Re-run the tests that failed in the before run**: still needs a full before run; rejected for the dirty tests, which need no run to find.
- **Remember the last result per tree** (#136): skips the before run too, but brings cache invalidation (edits outside the guard, refactor tools that bypass it); not needed once the before run is cheap.

## Consequences

- A clean test that panics or hangs because of dirty production code is not seen until a full run: the tree counts as red where a full run says amber. Scenario `amber/clean-panic-unseen` pins this.
- The full suite inside todd is a stopgap. CI runs every test; todd moves to coverage-selected tests, for green as well. Done in [0007](0007-affected-tests-only.md).
