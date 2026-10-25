# Affected tests: union or fallback? (ADR 0007, Q4)

`run.sh` compares three test-selection rules on 5 real commits and 4
synthetic bugs:

- **full**: every test.
- **union**: dirty tests + tests that ran a changed function in the coverage
  map + every test in packages that import a changed package (the import graph).
- **fallback** (chosen in Q4): dirty tests + map, and the import graph only for
  packages whose change the map cannot answer (a new function, a change
  outside any function, a non-Go file the build sees).

A unit is what the coverage map has: a top-level test, or one of its data sets
(direct subtests). Selected units run the way todd runs them
(`Go.UnitsCommand`, one `go test` per top-level test with data sets).
Import-graph packages run whole (`go test <pkg>...`). Every rule runs on the
changed tree, with the map of its baseline (the commit's parent, or main
`7a01a82` for the synthetic bugs). A rule *misses* a test if the full run on
the changed tree fails it and the rule's run does not.

The inputs are all structured: the map is built by todd's embedded units
helper; changed and new functions come from comparing the baseline and the
changed file's AST (top-level `FuncDecl`s, printed without comments);
import changes are tracked on their own; packages come from
`go list -json` (`Imports`, `TestImports`, `XTestImports`); failures come
from `go test -json` events.

## Results

Run 2, 2026-10-25, on the shared host (a second todd run was going on at the
same time, load 16-20 on 12 cores). "map only" = dirty tests + map with no
import graph at all. It is not run; its misses are counted by test name.

| scenario | changed funcs | new funcs | outside | dirty tests | units full / union / fallback (map only) | seconds full / union / fallback | failing tests (full) | missed union / fallback (map only) |
|---|---|---|---|---|---|---|---|---|
| f5bf190 covcache symlink | 1 | 0 | - | 7 | 231 / 196 / **56** (56) | 199 / 145 / **47** | 0 | 0 / 0 (0) |
| d5b02ab #187 check.go | 2 | 3 | - | 42 | 233 / 177 / 177 (169) | 91 / 92 / 95 | 0 | 0 / 0 (0) |
| 150237b #185 check.go | 1 | 0 | - | 40 | 231 / 176 / 129 (129) | 94 / 95 / 97 | 0 | 0 / 0 (0) |
| 263a358 #183 units.go | 1 | 1 | - | 1 | 229 / 225 / 225 (30) | 116 / 118 / 96 | 0 | 0 / 0 (0) |
| 9f4fefb #145 covcache etc. | 4 | 1 | lang.go; covcache.go imports | 46 | 222 / 161 / 160 (120) | 105 / 99 / 125 | 0 | 0 / 0 (0) |
| a: checkAmber body | 1 | 0 | - | 0 | 233 / 177 / **10** (10) | 116 / 90 / **8** | 5 | 0 / 0 (0) |
| b: judge.Verdict JSON tag | 0 | 0 | judge.go | 0 | 233 / 180 / 180 (2) | 90 / 86 / 102 | 30 | 0 / 0 (**30**) |
| c: new func + call in judge | 1 | 1 | - | 0 | 233 / 180 / 180 (31) | 145 / 216 / 119 | 13 | 0 / 0 (0) |
| d: covcache.ranAny `<=` to `<` | 1 | 0 | - | 0 | 233 / 198 / **15** (15) | 91 / 104 / 73 | 1 | 0 / 0 (0) |

Run 1, which used the same maps and had less load, gave these times
(full / union / fallback): f5bf190 81/86/47, d5b02ab 85/161/93,
150237b 115/94/85, 263a358 89/93/90, 9f4fefb 92/91/89, a 85/80/8,
c 82/84/88, d 101/96/74. In run 1, b swapped two `judge.Next` constants; no
test failed, because every use goes by name. Treat any difference under
about 30 s as noise: in run 1 the same command took 93 s once and 161 s
another time (d5b02ab union and fallback). Building a map took 130-235 s for
each baseline.

## Findings

- **No rule missed a failing test.** The five real commits were green; the
  four bugs failed 5, 30, 13 and 1 tests, and union and fallback caught all of
  them. In b (a change outside any function) the map alone would have missed
  all 30: the import graph is needed there.
- **The fallback only pays off when the map answers on its own.** In a,
  d and f5bf190 it ran 10, 15 and 56 units in 8, 73 and 47 s, against 177-198
  units and about 90-145 s for union. Whenever todd's root package is run whole
  (union always; fallback after a new function or an outside change), the run
  takes about as long as the full suite. The root package is 166 of the
  roughly 230 units.
- **New functions trigger the fallback too often.** In 263a358 and c the new
  function is called from a changed function, so the map already selects the
  tests that reach it. Map only would have run 30 and 31 units and still
  caught all 13 failures in c. The fallback ran 225 and 180 units instead.
  "A new function no test ran" could mean "a new function no changed
  function calls", but telling that needs a call graph.
- **Dirty tests decide most real commits.** Each commit that touches
  `scenario_test.go` makes all of its roughly 40 tests dirty (more than 120
  units), so union and fallback come out about even (150237b, d5b02ab,
  9f4fefb).
- **Two units always count as affected.** Two data sets of
  `internal/check.TestOverImplementedSurvivors` fail under coverage in every
  map, so they count as running everything and join every selection.

## Notes

- Changes the AST compares: a changed or deleted function is "changed"; a
  function only in the changed tree is "new"; any other declaration, or the
  package clause, is "outside". Changed imports are reported separately
  (9f4fefb `covcache.go`). They also trigger the fallback; ignoring them
  would have changed nothing here (`NoImportsUnits` in the JSON).
- Non-Go files trigger the fallback for their nearest package only if they
  are under `testdata` or embedded. Other files, such as `CONTRIBUTING.md`,
  are ignored.
- "map only" misses are counted by name (a unit is the failing test, or is
  above or below it), not by running the selection.
- Baselines before #174 (9f4fefb) have no in-process corpus. Their root
  package imports nothing internal, so the import graph leaves it out.
- Synthetic bugs a-d apply to scratch copies only. Each one is a single
  string replacement in `run.sh`.

Reproduce (about 70 min plus one map build per baseline):
`TODD_EXEC=... ./run.sh <empty work dir>`. Each scenario writes its full
result (selected packages, failing tests, misses) to `<work>/out/*.json`.
