# todd runs only the affected tests; CI runs them all

todd runs as few tests as it can, by default, so every check stays fast; it never runs the full suite. A test is affected by a change if it is a dirty test (in a test file changed since the last green), lives in a package that imports a changed package (directly or not), or ran a changed function in the coverage map (function level, as the map's cache invalidates: an inserted line has no old line, but its function has; code outside any function counts as the whole package). Each source covers a blind spot of another: the import graph misses tests that build and run a binary (todd's own scenario tests), the coverage map has nothing yet on new code, and new or changed tests are dirty. A missed test (one that would have failed) is accepted: CI runs every test, and its red shows the miss. This finishes the move [0006](0006-only-green-needs-every-test.md) started: green no longer falls back to the full suite. For a test-only edit, before and after are the old and the new version of the dirty tests, seconds instead of a full suite each (86 s on todd, 2026-10-24).

## Considered Options

- **Full suite for green** (0006, Q59): exact, but about 85 s per green check on todd, twice in a test refactor check.
- **Remember green trees** (#136): skips repeated full runs of the same tree; still one full run per new tree, and an exact whole-tree key (`research/test-result-cache.md`, `poc/green-record`).
- **Only one source of "affected"**: import graph or coverage map alone; each has a blind spot the other covers.

## Consequences

- todd's green means "the affected tests pass", not "every test passes". A test outside the selection that the change breaks is first seen in CI.
- Coverage misses a test whose child processes are not instrumented, and the import graph misses tests that reach code only through a built binary; a test missed by both is a CI-only failure.
