# todd runs only the affected tests; CI runs them all

todd runs as few tests as it can, by default, so every check stays fast; it never runs the full suite. A test is affected by a change if it is a dirty test (in a test file changed since the last green), or ran a changed function in the coverage map of the last green (function level, as the map's cache invalidates: an inserted line has no old line, but its function has). Where the map cannot answer (a new method or `init`, code outside any function, an import change that adds or removes a package in a test binary or program, no map yet), every test in a package that imports the changed package (directly or not) is affected instead; for a program (`main` package), which nothing imports, the units that ran its `main()` in the map. A new plain function (no receiver, not `init`) needs no fallback: only changed code can call it, and the map already selects that code's tests. A changed import needs none either when each test binary links the same packages as before. The import then acts only through its bindings: the fingerprint of a function, and of a declaration outside functions, holds its code and its bindings, so a changed binding makes stale the tests that ran its users (Q165, Q66). An adapter that gives no bindings keeps the older rule: only another set of linked packages counts. The import graph only knows packages, so used always it would select nearly every test of todd's root package for any change in `internal/check`; as the fallback it keeps the map's precision. A missed test (one that would have failed) is accepted: CI runs every test, and its red shows the miss. This finishes the move [0006](0006-only-green-needs-every-test.md) started: green no longer falls back to the full suite. For a test-only edit, before and after are the old and the new version of the dirty tests, seconds instead of a full suite each (86 s on todd, 2026-10-24).

"Since the last green" is since git HEAD for now: committed counts as green (Q57, CI checks it), and #136 replaces HEAD with a recorded last green. The coverage map is the map of HEAD: refreshed once per new commit (incrementally, by the map's cache), then used without a refresh by every check until the next commit.

## Considered Options

- **Full suite for green** (0006, Q59): exact, but about 85 s per green check on todd, twice in a test refactor check.
- **Remember green trees** (#136): skips repeated full runs of the same tree; still one full run per new tree, and an exact whole-tree key (`research/test-result-cache.md`, `poc/green-record`).
- **Import graph and coverage map always together**: the import graph swamps the map's precision (above).
- **Only this edit's changes**: fewer tests, but on a red tree earlier edits of the cycle would never be checked again.
- **Refresh the map before each check**: exact, but a coverage run on every check.

## Consequences

- todd's green means "the affected tests pass", not "every test passes". A test outside the selection that the change breaks is first seen in CI.
- The map of HEAD is stale only for tests changed since HEAD (they are dirty) and calls added since HEAD (their caller changed); a test that reaches changed code only through an uninstrumented child process is a CI-only failure.
- A committed test that turned red without a change (not self-contained) cannot be fixed yet: #191.
