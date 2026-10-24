# Cross-package mutation for test-only packages (#180)

Question: can todd judge a test refactor in a package with no production
code (root, `e2e/`) with tools it already has?

Answer: yes. mutago's `--exec` runs our own command per mutant instead of the
mutated package's tests. It gets the mutant through `MUTATE_ORIGINAL`,
`MUTATE_CHANGED`, `MUTATE_PACKAGE`, `MUTATE_TIMEOUT`; exit 0 = killed,
1 = survived, 2 = skip. The script swaps the mutant in, runs the covering
tests of the other package, restores. mutago's own `--per-test` and
`--test-recursive` do not help: both only reach the mutated package's tests
(and, recursive, packages below it; the root is above).

## Fixture (`run.sh`)

`calc.Add` with an `a < 0` branch; test-only package `e2e` checks it. After:
the second assertion becomes `_ = calc.Add(-1, 3)`.

| | before | after |
|---|---|---|
| killed | 7 of 9 | 3 of 9 |
| lost | | branch/if :5, decrementer :4 :5, incrementer :5 |

The four lost mutants are what `test-weakened` would list.

## On todd (2026-10-24, guard host)

Mutating `checkAmber` in `internal/check` (`--match=^checkAmber$`), the exec
script running only its covering units from the coverage map (8: five
corpus data sets, three scenario tests): 4 of 6 mutants killed, the same in
all three runs below.

| `-run` for the covering units | time |
|---|---|
| one pattern, cut at depth 1 (whole `TestCorpus`) | 6 m 8 s |
| one pattern, cut at the shortest data set (depth 2: all of `TestCorpus/go/*`) | 5 m 53 s |
| one `go test` per top-level test, each at its own depth | 32 s |

Finding for today's second pass: `UnitsCommand` builds one pattern cut at the
shortest data set's depth, so a two-level scenario next to corpus data sets
runs the whole corpus. One `go test` per top-level test fixes that.

## Which tests use a changed helper (`reach.sh`)

Coverage cannot say (Go does not instrument `_test.go` files), the import
graph is per package (all of it). A call graph of the test package can:
x/tools `cha.CallGraph`, walked up from the helper to the `Test*` funcs.
On todd's root test package (66 tests, 2 s):

| helper | tests using it |
|---|---|
| `runScenario`, `applyChange`, `resultAfter`, `gitRepo` | `TestCorpus` |
| `toddResult` | 3 |
| `write` | 10 |
| `todd`, `fixture` | 37, 39 |

Trap: `testing` calls each `t.Run` closure through a function value, and
CHA links such a call to every `func(*testing.T)`, so a naive walk reaches
every test. The walk stays in the test package and goes from a closure to
its enclosing func. A helper used as a value (passed, stored) is "can't
tell": all tests of the package (none of the above is).

Chain for #180: call graph (tests using the change) → coverage map
(production lines they ran) → mutago `--exec` (killed before vs after).

## Open for #180

- Which mutants: the lines the edited file's units ran (map), per function
  via `--match`; per mutant only the units that ran its line needs the line
  from the mutant (diff `MUTATE_ORIGINAL` vs `MUTATE_CHANGED`).
- Cost bound for helpers every unit runs (`runScenario`): every mutant of
  `internal/check` × many units, twice.
