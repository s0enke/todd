# Spike: the cached coverage map as a decorating adapter, with gopls and rf (#1597, spec #1592)

2026-12-21. Scratch clone of origin/main `6f440eaf`, branch `spike/cached-map-poc`.
One script per step in `scripts/`, its log in `out/`, the tree after each step in
`out/steps.tsv`. Tool steps ran in the compose `refactor` service (gopls v0.24.0,
rf 85dbf8d5), tests in the compose `go` service (the guard's image).

**The end state is the last section, "Fakes, ports handed in, arch rules (steps 90–111)".**
The sections before it are the history; names in them (`covcache`, `cached.Memory`)
are the names at that step.

## Result

    core ──asks──▶ runport.Maps (port)
                      ▲ implemented by
                   cached.Maps          keeps maps, asks Inner for the stale units only
                      └─ Inner: passesStored   stores each run's passes (Q98)
                           └─ inner: plainMaps  the run with nothing kept

- **One port**, `internal/runport`: `Maps interface{ Map(q MapQ) MapA }`.
  It imports `lang` only.
- **The caching adapter decorates the plain one.** `cached.Maps{Inner runport.Maps, …}`
  implements `runport.Maps` and asks `Inner` through the same interface. It does
  not know which adapter is below it.
- **The core does not import the adapter.** Importers of `runport/cached`: `runner`
  only (the wiring). `check` and `result` no longer import it (`go list`, step 20).
- **The core asks the port.** rf rewrote all 15 production calls of
  `runner.UnitsMap` (and 2 in tests) to `runport.UnitsMap(runner.Maps(vcs, l, c), root, files)`
  in six packages, in one step (step 23). Build and vet were clean after it.
- **A core function tested with the in-memory adapter.** `refactor.passingNow(maps runport.Maps, …)`,
  extracted by gopls from `passTwo`, has two unit tests with `fake.Maps`. No tool
  runs: 0.004s.
- **The caching adapter's rules have eight unit tests** on `fake.Maps` as the inner
  adapter and the map store in memory (0.003s, no file): no kept map, no stale
  unit, units asked beside it, stale units, inner problem saves nothing, which map
  is latest, scan problem asks nothing, a question for some units goes through.
- **The map store is a port of the caching adapter** (`cached.Store`: `Nearest`,
  `Save`), with two adapters in `covcache`: `Files` (wired) and `Memory` (unit
  tests). One contract test runs both and pins that they answer alike
  (`TestMapStoresAnswerAlike`). One integration test runs the caching adapter on
  the file store (`TestMapsKeepsItsMapsInFiles`). Maintainer's rule: only
  integration tests touch the real store (steps 32–35).
- **Runner's 17 map tests pass unchanged** on the new wiring (`ok internal/runner 21.994s`).
- **Full `go test ./...` in the guard's image: 39 packages ok, 1 failed.** The
  failure is `TestPassOneCPULimit` in `lang/golang/passone` ("reruns 1, want 0"):
  the known flake #1618. The package depends on none of the changed packages
  (`go list -deps -test`), and the test passed when run alone (step 29).

## What is not in the target form yet

1. **The plain adapter and the wiring still live in `runner`** (`mapsport.go`).
   rf refuses the move to `runport/real` with an import cycle (step 27):
   the wiring functions `CoverageRun` / `CoverageMap` in `runner` need the
   adapter, and the adapter needs `runner.Config`, `ShadowWith`, `CoverageUnits`,
   `putResults`. The move works once those wiring functions have no caller left
   in `runner` (6 production calls and runner's own tests remain).
2. **The core constructs the adapter at each call** (`runner.Maps(vcs, l, c)`).
   It names the wiring, not the adapter, but the port is not handed in yet.
   Handing it in is `rf inject` work (#1598).
3. **`CoverageMap` ×3 and `CoverageRun` ×3 are not moved.** The three
   `CoverageRun` callers discard the map and want the units that ran: `MapA.Ran`
   answers that, not shown by a run.
4. **The core still knows the map store in three places.** `check` calls
   `covcache.CopyHead` / `HeadAsLatest`, `result` calls `covcache.SaveHead`,
   `base/mapfile.go` writes its last-green map file and reads the latest map
   back with `covcache.Load`. The spike first moved the head-map calls into
   `cached` by tool (steps 11–13), then out again to `covcache` (step 20),
   because the core must not import the adapter. They need their own port
   or belong in the wiring. Open.

## Design points the code showed

- **`MapQ` has three fields for "which units": `Only`, `Also`, `All`.** `Only`
  exists so that the decorator can ask its inner adapter for a part through the
  same interface. `Also` and `All` are asks about freshness that the plain adapter
  answers trivially. One `UnitSet` type would be cleaner (as in the earlier
  `proposed.go`). Decide before #1597 is rewritten.
- **One shadow copy per question, shared.** The caching adapter scans the copy and
  the plain one runs in it. The wiring gives both the same `copies` object. Without
  it each question copies the tree twice.
- **The outcome store (Q98) is its own decorator** (`passesStored`), about 20 lines. It
  was one of seven asks in the first shape; here it is a layer.
- **The cache's own needs are constructor fields, not port methods**: `Scan`
  (tree scan, toolchain, the language's standing and conversions) and `Log`.
- **`gopls` extract returns what the block defines**: `CoverageUnits` has five
  results `(error, bool, error, lang.CoverageMap, error)`. `plainMaps` joins them.

## Steps

| Step | By | What |
|---|---|---|
| 01 | gopls + rf | extract the tool run from `CoverageRun`, name it `CoverageUnits` |
| 02–13 | mixed | first shape (rules take a seven-method `Real`): superseded, see below |
| 15 | hand | the port `runport.Maps`, `MapQ`, `MapA`; the in-memory `fake.Maps` (52 lines) |
| 16 | hand | `cached.Maps` decorator (84 lines) and its eight tests (194 lines) |
| 17 | hand | `plainMaps`, `passesStored`, `copies`, the wiring `runner.Maps` (119 lines) |
| 18–19 | rf + hand | remove the first shape: `rm Map Real`, `rm realMaps.…`; old tests and two empty files by hand |
| 20 | gopls + rf | head-map functions out of the adapter: inline one, move two to `covcache` |
| 22 | hand | `runport.UnitsMap(m, root, files)`, 7 lines |
| 23 | rf | `ex` in six packages: 17 calls of `runner.UnitsMap` ask the port |
| 24 | gopls + rf | extract variable, extract function, rename: `passingNow(maps runport.Maps, …)` |
| 25 | hand | two unit tests of `passingNow` with `fake.Maps` (36 lines) |
| 27 | rf | trial: plain adapter to `runport/real`: refused, import cycle |
| 28–31 | test + hand | full `go test ./...`; rerun of the one failure; two more empty files deleted |
| 32 | hand | `cached.Store` port; `covcache.Files` and `covcache.Memory`; wiring (58 lines) |
| 33 | hand | unit tests to the store in memory; one integration test on files; store contract test |
| 34–35 | gofmt + test | format; `cached`, `covcache` and `runner` tests pass (runner 21.8s) |

Tool: every extract, rename, move, removal and caller rewrite. Hand: the port, the
three adapters, the wiring and the tests. Tools give no interface and no adapter,
as in the git adapter spike.

The first shape (steps 04–13) had the rules call a seven-method `cached.Real`
that `runner` implemented: the adapter was above the port and the rules were not
an adapter. It is replaced; its tool findings below still hold.

## Tool findings (new for the recipes)

1. rf `mv` into an **existing** package needs the full import path.
   `mv X ../runport/cached` says "exists but not loaded". Into a new package the
   relative path works.
2. rf in the container writes new directories and files as root: `chown` in the
   container after a move into a new place.
3. `rf rm T` does not remove the methods of `T`: name each (`rm T.A T.B T`).
4. `rf rm` refuses while a test still uses the name, and rolls back.
5. `rf ex` plus `rm` folds equal extracted functions into one.
6. The first file rf moves into a package keeps the source's package comment
   ("Package result is…" on `package cached`), and stays behind with only that
   when its function moves on.
7. A local variable with the target package's name makes rf import the package
   under an alias (`cachedpkg`). Rename the local first.
8. `rf ex` rewrites a call with two results to another call with two results,
   and adds the import, in production and test files (step 23).
9. rf could not move code up out of `runner` while 17 `package runner` tests call
   it: import cycle, 10 unexported fakes (4 shared), "refactoring diverged".

## Not shown by the run (inferred)

- The full `go test ./...` ran before steps 32–35; after them only `cached`,
  `covcache` and `runner` ran.
- `covcache.Memory` sits in a production package because it shares the
  nearest rule (`differing`) with `Files`. Whether test-only code may live
  there, and what the guard makes of its mutants: not decided.
- The caching adapter still reads one thing from disk outside a port: the
  staleness rule reads a changed unseen file from the shadow copy
  (`covcache.unseenLines`, through `Scanned.Dir`). No unit test reaches it.

- Pass-2 mutants of the new code: no guard ran in the scratch clone.
- A unit test of `plainMaps` alone (no kept map, no store): it is covered by
  runner's existing tests only. The acceptance criterion of #1597 asks for one.
- `MapA.Ran` for the three `CoverageRun` callers; the map's tree in the answer
  instead of the `covcache.Load` read-back.
- gofmt in the guard's image reports three files the spike did not touch
  (`lang/golang/mutation.go`, `lang/golang/standing/main.go`, `lang/lang.go`):
  not looked into.

## Proposed steps for #1597

1. gopls: extract `CoverageUnits` (step 01). Tool, one `go test ./...`.
2. Guarded, pure adds, red first: `runport` (port), `runport/fake`, then
   `runport/cached` with its eight tests.
3. Guarded: `plainMaps`, `passesStored`, `runner.Maps`; `CoverageRun` becomes the
   wiring. Runner's 17 map tests are the evidence. A unit test of `plainMaps` first.
4. rf: the 17 `UnitsMap` calls ask the port (step 23). Tool, one `go test ./...`.
5. #1598 (contract): move `CoverageMap` / `CoverageRun` callers, `rf inject` the
   port down from the composition root, then move the plain adapter and the
   wiring out of `runner`.
6. Own ticket: a port for the kept head map and the last-green map file
   (point 4 above).

## The covcache split (steps 40–70)

Asked: "spike the split", then "the name covcache is then also wrong because
that's an implementation detail of the adapter".

### Result

`internal/covcache` is gone. Its contents are in three packages:

| Package | What | Size (production) | Imports of todd |
|---|---|---|---|
| `internal/covermap` (core) | the questions the core asks of a map (`RanBy`, `CoveringTests`, `Reaching`, `Covering`, `Plan`, `Unrun`, `Green`, `FirstFailed`, `Kept`, `RanLines`), the data (`Tree`, `Cache`, `TestFile`, `FileHash`), the pure map operations (`Merge`, `Forget`), the declaration rules (`NewOnlyAdds`, `AddedOnly`, `DeclIdentity`), the unit index | 464 lines | `lang` only |
| `internal/cachedir` | the other stores of the cache directory (`Read`, `Write`, `Path`, `File`, `Drop`, `Remove`, killers) | 95 lines | `lang` only |
| `internal/runport/cached` (adapter) | the caching adapter `Maps` with its store port, the file and in-memory map stores, the staleness rules, the tree scan, the head map | 1142 lines | `covermap`, `cachedir`, `lang`, `runport`, `toddignore`, `vcs` |

Production importers of the adapter package: `runner` (the wiring) and three
core packages, `base`, `check`, `result`. `mutation`, `refactor`, `testedit`,
`weakened`, `cycle` and `cmd/todd` no longer import it.

### What the core still takes from the adapter (measured, production code)

| Package | Names (uses) | What it is |
|---|---|---|
| `check` | `CopyHead`×3, `HeadAsLatest`×1, `LoadHead`×1 | the head map, carried between root and shadow |
| `base` | `Load`×1, `LoadHead`×1, `Nearest`×1, `Scan`×1 | the last-green map file, built from the kept maps |
| `result` | `Load`×1, `SaveHead`×1, `Scan`×1, `AffectedWith`×1, `StaleThrough`×1 | head map after a clean run; affected and stale units asked directly |

These 14 uses are not movable by a tool: each is the core doing the adapter's
work. They need questions on a port (head map, last-green map, affected
units). Not spiked.

Tests of five core packages still seed the file store directly
(`SaveHead` ×85, of which `refactor` ×58, `Scan` ×11, `LoadHead` ×13,
`Save` ×5). With a port they would set up an in-memory adapter instead.

### Steps

| Step | Kind | What | Result |
|---|---|---|---|
| 40, 41 | tool (trial) | `rf -diff mv` of the map questions | cycle report names the helpers to export |
| 42 | tool | rf exports the unit index (`mv indexOf IndexOf`, methods too) and moves 17 names to `covermap`, 46 files | build, vet clean |
| 43 | tool | their 20 tests follow | ok |
| 44 | hand | 17 files left with only a package line deleted | |
| 45 | tool | other stores to `cachedir` | rf fails on a one-line import in `base/record.go` |
| 46 | hand | that import in block form | |
| 47 | tool | 8 names to `cachedir` | build, vet clean |
| 48, 49 | tool | their tests follow; `TestDrop` stays (uses names of both packages) | ok |
| 50 | hand | 3 empty files deleted | |
| 51 | tool | rf moves the adapter (`Maps`, `Maps.Map`, `Scanned`, `Store`) into `covcache` | prod ok; test move panics "overlapping edits" |
| 52 | hand | grouped `var ( … )` of the tests split into three | |
| 53–55 | tool | test move: a method must be named (`T.of`); helper `keptMaps` clashes with a name in the target | refused, reasons named |
| 56 | tool | rf renames the helper, moves 9 tests and 6 helpers | build, vet clean |
| 57 | tool (trial) | data types to `covermap` | one blocker: `NewOnlyAdds → addedOnly` |
| 58, 59 | tool | rf exports `addedOnly`, then `identity` | next blocker each time |
| 60 | hand | one-line import in the target file to block form | |
| 61 | tool | `Tree Cache TestFile FileHash NewOnlyAdds AddedOnly DeclIdentity` to `covermap`, 133 files | build, vet clean |
| 62 | tool | `Merge`, `Forget` to `covermap` | build, vet clean |
| 63 | tool (trial) | `gopls rename` of the package clause to a full import path | accepted; refuses on a local named `cached` |
| 64, 65 | tool | gopls renames two locals in `result.go`, then rewrites 137 files | edits done; directory not moved ("no such file") |
| 66 | hand | `git mv internal/covcache internal/runport/cached` | |
| 67, 68 | tool | build, vet; gofmt sorts 98 import blocks | clean |
| 69 | test | `covermap`, `cachedir`, `runport/...`, `testedit`, `weakened`, `cycle` | all ok |
| 70 | test | full `go test ./...` | vet ok; 40 packages ok, 1 failed: `TestPassOneCPULimit` in `lang/golang/passone` ("reruns 1, want 0"), the flake #1618 |

| 71, 72 | test | the failed test alone; its package's dependencies | passes alone (11.7s); of its 5 todd dependencies the spike changed `internal/lang` by whitespace only (step 68) |

Step 68 ran gofmt on every unformatted file, so it also formatted three
files the spike had not touched (`lang/lang.go`, `lang/golang/mutation.go`,
`lang/golang/standing/main.go`): whitespace only. In a real step, format
only the files the move changed.

20 commits for these steps; 48 on the branch. Against origin/main: 220
files, +1927 −1157.

### Tool findings (new)

11. rf's cycle report is the work list: it names each unexported helper the
    moved code needs. Export it with rf (`mv indexOf IndexOf`, also methods:
    `mv unitIndex.covering UnitIndex.Covering`), then move. One blocker is
    reported per run when the list is cut ("… and 101 more"), so it takes
    several runs.
12. rf breaks a file that has a one-line import (`import "x"`) when it must
    add an import there ("expected declaration"). Put it in block form by
    hand first. Applies to source files of callers and to the target file.
13. A test that uses names of both packages cannot follow its code (cycle).
    It stays, or becomes an external test.
14. `rf mv` of two names from one grouped `var ( … )` panics with
    "overlapping edits". Split the group by hand first.
15. `rf mv T` does not move T's methods: name each (`T T.of`). Same as `rm`.
16. rf reports a name clash in the target package ("redeclared"); rename
    with rf first.
17. `gopls rename` on the package clause takes a full import path and so
    moves a package to another directory of the module (a relative path is
    refused: "cannot move package across module boundary"). It refuses
    while a local would shadow the new package name, one site per run;
    rename each with gopls. From the CLI with `-w` it rewrites every file
    but does not move the directory; `git mv` by hand finishes it. gofmt
    must sort the import blocks afterwards (98 files here).
18. No tool updates comments: 17 comments and three package comments still
    say `covcache`, and each of the three packages carries the old package
    comment. File names follow the source (`covermap/covcache.go`).

### Not done, and inferred

- The 14 core uses above: spiked in the next section (steps 73–90).
- The plain adapter and the wiring are still in `runner`; the fake is in
  `runport/fake`.
- `Memory` (in-memory store) is now inside the adapter package, as
  proposed; `unseenLines` reading the shadow copy is the adapter's own.
- Whether `Cache` and `Tree` belong in `covermap` or at the port
  (`runport`): the tool moves them either way; `covermap` was tried only.
- The guard did not run: pass-2 mutants unknown.

## The core off the adapter (steps 73–90)

Question: the core called the adapter package directly (14 uses in `check`,
`base`, `result`). That breaks ports and adapters.

### Result

No core package imports the adapter now, in production code or in tests.
`runport/cached` is imported by `runner` (the wiring) only.

Two moves did it:

1. **The staleness rules are core, not adapter.** `StaleWith`,
   `StaleThrough`, `AffectedWith`, `Scan` and their helpers (877 lines, 87
   tests and helpers) moved to a new core package `internal/staleness`. The
   caching adapter uses them (adapter imports core). 5 of the 14 uses went
   away with that.
2. **A second port, `runport.KeptMaps`**, for the other 9 uses, all plain
   store access: `Latest`, `Nearest`, `Save`, `Head`, `SaveHead`. Both
   stores implement it (`cached.Files`, `cached.Memory`); the contract test
   runs both. `CopyHead` and `HeadAsLatest` became core functions on the
   port. rf rewrote 10 production calls and 103 test calls in five packages
   in one `ex` (92 files).

The adapter package is 282 lines of production code: the decorator
(`maps.go`), the two stores (`store.go`), the file layout (`mapset.go`,
`covcache.go`).

```
 CORE  added check mutation refactor testedit weakened base result
       covermap (map questions, data)   staleness (stale/affected rules, scan)
          │ asks                               ▲
          ▼                                    │ uses
 PORTS runport.Maps        runport.KeptMaps    │
          ▲                    ▲               │
 ADAPTERS │                    │               │
       runport/cached: Maps{Inner, Kept, Scan, Log} ──┘   Files │ Memory
          │ Inner
          ▼
       runner: wiring Maps(vcs,l,c), Kept();  passesStored ─▶ plainMaps
```

### Steps

| Step | Kind | What | Result |
|---|---|---|---|
| 73 | tool (trial) | rules to a core package, production only | blocked: tests call 4 unexported names |
| 74–76 | tool | rules and tests in one `mv` | cycle from 3 store tests (left out); helper `cached` clashes with the package name, rf renames it `keptOfCalc` |
| 77 | hand | staying store tests get their own helper `savedCalc` | |
| 78, 79 | tool | rules and tests in one `mv`, package `stale`, then `staleness` | "refactoring diverged" both times |
| 80 | tool | export the 4 names, then move | failed: `;` is not rf's separator |
| 81 | tool | rf exports `RemovedOnly WithoutImports Linked NewPackage`, moves the rules' production code to `internal/staleness` | build, vet clean |
| 82 | tool | the rules' tests and helpers follow | build, vet clean; 31 files left with a package line only |
| 83 | hand | delete the 31 files | |
| 84 | hand | port `runport.KeptMaps`, `CopyHead`, `HeadAsLatest` on it; three methods on `Files`, two on `Memory`; wiring `runner.Kept()`; contract test covers them | |
| 85 | tool | build, vet | clean |
| 86 | tool | rf `ex` over `check base result refactor mutation`: 7 rules, 92 files | build, vet clean; adapter imported by `runner` only |
| 87 | tool | `rf rm CopyHead HeadAsLatest` in the adapter | build, vet clean |
| 88 | hand | delete the emptied file | |
| 89 | test | `staleness`, `runport/...`, `covermap`, `cachedir` | all ok |

### Tool findings (new)

19. rf's command separator is a newline. `mv A B; mv C D` fails with
    "B; not found".
20. Moving production code and its tests in one `rf mv` gives "refactoring
    diverged". Two commands work: export the unexported names the tests
    call and move the production code; then move the tests.
21. A test helper named like a package the file imports (`cached`) breaks
    the move. Rename it with rf first.
22. A helper used by staying and by moving tests blocks the move ("name not
    exported"). Give the staying tests their own copy by hand.
23. One `rf ex` with several rules rewrites production and test files of
    the packages listed, adds the imports and drops the unused one.

## Fakes, ports handed in, arch rules (steps 90–111)

Three questions: where the in-memory adapters are; whether a core unit test
can set up a fake; whether the arch tool can enforce the form, with today's
exceptions as named debt.

### Result

1. **Both fakes are in `internal/runport/fake`.** `fake.Maps` (canned answer,
   records `Asked`) and `fake.KeptMaps` (a working store in memory). rf moved
   the store there from the adapter package and renamed it (step 91); the
   shared "nearest" rule went to `covermap.Differing`.
2. **The last-green map is on the port.** `KeptMaps` got `LastGreen` /
   `SaveLastGreen`; rf rewrote `base`'s file reads and writes and the tests
   (steps 93, 94). One call stays: `base/recorded_test.go:116` writes a value
   typed `any`, which `rf ex` does not match.
3. **A port can be handed in by rf.** `rf inject` made
   `base.Map(kept runport.KeptMaps, root string)` and rewrote its 33 callers
   in five packages (step 107). The core unit test
   `TestMapAsksThePortItIsHanded` runs six cases on `&fake.KeptMaps{}` with a
   root that does not exist: PASS, `ok base 0.002s` (step 109).
4. **depguard enforces the form** (golangci-lint 2.15.0, the repo's tool for
   the Language port, Q118). Three new rules in `.golangci.yml`:

   | Rule | Applies to | Denies |
   |---|---|---|
   | `run-wiring` | production code outside `runner`, `cmd/todd`, `runport/*` | any package under `internal/runport/` (adapter or fakes) |
   | `run-fakes` | tests outside `runport`, `runner` | `internal/runport/cached` |
   | `core-files` | production code under `internal/`, without adapters and kits (`lang/*`, `runport/*`, `vcs/*`, `git`, `runner`, `cachedir`, `fixture`, `corpus`) | `os` (prefix, so `os/exec` too), `io/fs`, `io/ioutil`, `internal/cachedir` |

   - Today's tree, every finding (step 97): **60 findings in 44 files, all
     `core-files`** (55 file system, 5 `cachedir`). `run-wiring` and
     `run-fakes`: 0.
   - By package: check 12, base 11, mutation 8, bracket 4, cycle 4,
     outcomes 4, refactor 4, testedit 4, result 3, parsing 2, staleness 2,
     toddignore 1, weakened 1.
   - **Debt baseline:** the 44 files as a generated list of `!**/internal/<pkg>/<file>.go`
     lines in the rule's `files`, built from the linter's JSON
     (`Pos.Filename`). With it: **0 issues** (step 99; again on the final
     tree, step 110).
   - **Six probe violations, all reported, rc 1** (step 99): `os` and
     `cachedir` in a clean core file; `runport/cached` and `runport/fake` in
     production code; `runport/cached` in a core test; `os` in a new file of
     a package that has debt files.
5. **The repo's normal lint run** on the final tree (all linters, new
   findings since origin/main): 2 gocognit findings, one of them the spike's
   (`TestMapStoresAnswerAlike`, 68 > 30); the other is
   `e2e_bashgreen_test.go`, not touched by the spike.
6. **Full `go test ./...` on the final tree (step 111):** 41 packages ok, 1 failed:
   `TestPassOneCPULimit` in `lang/golang/passone` ("reruns 1, want 0"), the
   known flake #1618. It passed when run alone (step 112, 12.7s).

### End state

```
 CORE   added check mutation refactor testedit weakened base result
        covermap (map questions, Tree/Cache)   staleness (rules, scan)
            │ asks                              no os / io/fs / cachedir
            ▼                                   (60 imports in 44 files = debt)
 PORTS  runport.Maps        runport.KeptMaps
            ▲       ▲            ▲        ▲
 ADAPTER    │       │ FAKES      │        │
 runport/cached     runport/fake
   Maps (decorator) ─ Inner ─▶ runner: passesStored ─▶ plainMaps
   Files (store)        Maps, KeptMaps (tests only)

 WIRING  runner.Maps(vcs,l,c), runner.Kept()   (only importer of runport/cached)
 LINT    run-wiring, run-fakes, core-files      (depguard, CI)
```

### Not in the target form

(The first three points are superseded by steps 113–162, last section.)

- **The core still fetches its ports.** Production calls left:
  `runner.Maps(` 15 (refactor 9, added 2, check, mutation, testedit,
  weakened 1 each), `runner.Kept()` 12 (check 6, result 3, base, mutation,
  refactor 1 each). Five packages hold `var Kept = runner.Kept()` as the
  seam `rf inject` needed; that is a step on the way, not the end form.
- **Core tests still reach files:** 103 test calls of `runner.Kept()`; one
  core test uses `fake.KeptMaps`.
- **`runner` is exempt from all three rules** as today's wiring, and still
  holds `plainMaps` and `passesStored`.
- **The debt list is per file.** A file on it may add another file-system
  import unseen.
- **`path/filepath` is not denied.** depguard denies whole packages, and the
  package is nearly all pure path handling: 42 core files import it, with
  89 `Join`, 31 `Clean`, 27 `ToSlash`, 21 `Dir`, 20 `FromSlash`. Two calls
  touch the file system (`WalkDir`), both in files on the debt list. A rule
  on those functions alone (`Walk`, `WalkDir`, `Glob`, `EvalSymlinks`, `Abs`)
  needs forbidigo, which is not in the repo's lint config; not run. Counts
  are from a text search of the source, not from the type checker.
- **Other stores are debt, not ports:** `base`'s record / skip-base / since
  files, the killers store, `bracket`, `outcomes`.

### Steps

| Step | Kind | What |
|---|---|---|
| 90 | hand | one-line import in `fake/maps.go` put in block form (finding 12) |
| 91 | rf | `Memory` and its methods to `runport/fake`, renamed `KeptMaps`; `differing` exported to `covermap` |
| 92 | hand | `LastGreen` / `SaveLastGreen` on the port, on `Files` and on the fake; contract test cases |
| 93 | rf | `base`'s reads and writes of the map file ask the port |
| 94 | rf | tests ask the port; const `mapFile` deleted |
| 95 | go list | which packages import `os`, `io/fs`, `cachedir` |
| 96 | hand | three depguard rules |
| 97 | lint | every finding: 60 in 44 files |
| 98 | hand | debt list generated from the linter's JSON |
| 99 | lint | 0 with the list; 6 probes reported |
| 100 | hand | `var Kept` in `base` |
| 101, 103–105 | rf (trial) | `inject` variants, diff only |
| 102 | rf | `base` asks its variable |
| 106 | hand | `var Kept` in `check`, `mutation`, `refactor`, `result` |
| 107 | rf | `inject Kept RemovalEndedRun`: `Map` takes the port, 33 callers pass it |
| 108 | hand | core unit test on the fake |
| 109 | test | that test and the moved packages |
| 110 | lint | depguard 0; the repo's lint run |
| 111 | test | full `go test ./...` |
| 112 | test | the failed test alone |

### Tool findings (new)

24. `rf mv` of a type with its methods to another package, then `rf mv Memory
    KeptMaps` in the same script, works in one step. The target file's
    one-line import had to be in block form first (finding 12 again).
25. `rf ex` matches generic calls by the argument's type:
    `cachedir.Write(root, name, m)` with `var m covermap.Cache` rewrote the
    map writes only; `cachedir.Read[covermap.Cache](root, name)` works as a
    pattern. A call whose value is typed `any` is not matched.
26. `rf inject Var Func` in the pinned rf is not what its doc says:
    - `Func` is the boundary that keeps reading the global. The functions it
      calls that use the global get a parameter, and every caller of those,
      in other packages and in tests, passes the global.
    - Naming the function that uses the global itself changes nothing (empty
      diff, rc 0).
    - With `-diff`, an `ex` earlier in the same script is not seen by
      `inject`: run them as two commands.
    - Bug: at callers in other packages rf writes the bare name (`Kept`, not
      `base.Kept`) → "undefined: Kept". Way round: give each calling package
      its own variable of that name first (hand), then it compiles.
27. depguard:
    - The rule's name is in the message text only (`… from list
      'core-files'`); the file is a structured field. The debt list was built
      from the file field of every finding. That all 60 belong to
      `core-files` was read from the message text: depguard has no field for
      the rule and no flag to run one rule alone.
    - `--output.json.path` is relative to the config file's directory.
    - `pkg: os` is a prefix and covers `os/exec`.
    - The repo's `new-from-merge-base: origin/main` hides old findings by
      itself, but unnamed; the list names the debt and makes the rule hold
      for the whole file set from day one.

### Not shown by the run (inferred)

- The guard did not run: pass-2 mutants of the moved and new code unknown.
- No unit test of `plainMaps` alone.
- That the remaining 27 production calls inject as `base.Map` did: one path
  was run, not all.
- CI with the new rules: the lint ran in the compose `lint` service, not in
  the workflow.

## Ports handed down, wiring and plain adapter out of `runner` (steps 113–162)

Asked for in the grill of 2026-12-21: spike A (plain adapter out of `runner`)
and B (the `Maps` port handed down), then the spike is done. Everything here
is measured in the scratch clone unless marked inferred.

### Result

```
 cmd/todd ── names runwire, hands down:  kept runport.KeptMaps
    │                                    mapsfor base.MapsBuilder
    ▼
 core (check, base, result, mutation, refactor, weakened, added, testedit)
    │ asks                                   ┆ 12 leftover sites name runwire
    ▼                                        ┆ (debt list, 9 files, #1598)
 runport   Maps, KeptMaps                    ▼
    ▲ implements                          runwire   Maps(vcs,l,c), Kept(),
    │                                               CoverageRun/Map, UnitsMap
 runport/cached  decorator + file store   ◀── builds ──┘
 runport/plain   PlainMaps, PassesStored, Copies ──▶ runner.CoverageUnits
 runport/fake    Maps, KeptMaps (tests)

 runner: imports no port and no adapter any more
```

- **B, the `Maps` port handed down.** The run config changes on the way down
  (`runner.ForEdit` sets `Until`, `CheckID`, `Outcomes`, `Base`, `T0`;
  `mutation` sets `Outcomes = nil`, `FirstFailure`, `Confirm`), and the
  outcome-store decorator reads `c.Outcomes` (from source). One port
  instance built in `cmd/todd` would change behaviour, so the **builder**
  is handed down: `type MapsBuilder func(vcs, l, c) runport.Maps` in `base`.
  One `rf inject base.MapsFor hookPre judgeBash main` from `cmd/todd`:
  166 files, 36 production functions take `mapsfor base.MapsBuilder`.
- **The `KeptMaps` port handed down** the same way: one
  `rf inject base.Kept hookPre judgeBash main`, 265 files, 65 functions take
  `kept runport.KeptMaps`.
- **A, wiring and plain adapter out of `runner`.** New packages
  `internal/runwire` (wiring, old entry points, their 17 tests) and
  `internal/runport/plain` (plain adapter, outcome-store decorator, shadow
  copies). `runner` imports neither `runport` nor an adapter.
- **Arch rules.** `run-wiring` and `run-fakes` now exempt `runwire`, not
  `runner`. New rule `run-locator`: only `cmd/todd` names `runwire`; debt
  list of 9 files. Without the debt list depguard reports 9 findings in
  those 9 files; as configured, 0 issues.
- **Left in the core (the debt list):** 5 `var Kept = runwire.Kept()` and
  `base.MapsFor = runwire.Maps` (the seams `inject` needed; read only by
  `cmd/todd`, `weakened.Of` and `refactor.OfWith`), and 6 calls of the old
  forms (`result` 3, `base` 2, `weakened` 1).
- **Tests.** rf made 546 test call sites pass the real file store and 242
  pass `base.MapsFor`. Which of them become unit tests on fakes is a
  decision per test, not a tool job.
- **Checks on the final tree `64a6e0f7bd`:** `go build ./...` clean,
  `go vet ./...` 0 lines, depguard 0 issues. Full `go test ./...` (step 162): 41 packages ok, 2
  failed, both CPU-limit timing tests in packages the spike changes no file
  of: `TestPassOneCPULimit` (#1618) and `TestRerunBySetByMatchesTheWrapper`
  (`lang/golang/contract/passonererun`: "helper logged cpuLimited 0,
  reruns 0; want at least one CPU-limited mutant"). Both pass alone (step
  163). The run shared the machine with a subagent. No ticket found for the
  second test (four search terms).

### Steps

| Step | Kind | What | Result |
|---|---|---|---|
| 113–115 | rf `ex` | every `runner.Kept()` call asks its package's variable | 115 calls; one command per package (finding 28) |
| 116–119 | rf / hand | one variable per package, injected | dead end: five parameters for one port (finding 30); reset |
| 120 | rf `ex` | the four other packages ask `base.Kept` | 0 calls left |
| 121 | rf `inject` | `base.Kept` handed down from `cmd/todd` | 265 files |
| 122 | lint | depguard | 0 issues |
| 123, 124 | test | full run; the two failures alone | 40 ok, 2 failed, both pass alone (below) |
| 126 | hand | `var MapsFor = runner.Maps` in `base` | 1 line |
| 127 | rf `ex` | 15 `runner.Maps(…)` calls ask `base.MapsFor` | 0 left |
| 128 | rf `inject` | on the func-typed variable | refused (finding 33) |
| 129 | hand | named type `MapsBuilder` | 2 lines |
| 130 | rf `inject` | `base.MapsFor` handed down from `cmd/todd` | 166 files |
| 131–146 | rf, trials | wiring out of `runner`; a kit for shared test helpers | refusals, one panic, dead ends (findings 34–37) |
| 147 | rf | 4 shared test helpers to a kit package | 46 uses rewritten |
| 148–153 | rf, trials | the wiring with its tests | "diverged"; cause found (finding 38) |
| 150 | rf | plain adapter's names exported in place | 14 renames |
| 154 | rf | the 17 tests and 10 local helpers to `runwire` | 15 test files |
| 156 | hand | `doc.go` in `runwire` | 2 lines (finding 39) |
| 157 | rf, two runs | wiring to `runwire`; plain adapter to `runport/plain` | rc 0, rc 0 |
| 158 | hand | lint rules for `runwire`, debt list | |
| 159 | lint | depguard with and without the debt list | 9 findings / 0, plus one real finding (kit) |
| 160 | rf | kit to `internal/lang/toy/toytest` | the existing `wiring` rule allows it there |
| 161 | lint | depguard, final tree | 0 issues |
| 162 | test | full `go test ./...` | 41 ok, 2 failed (timing tests) |
| 163 | test | the two failures alone | both pass |

Hand edits in this part: 5 small ones (126, 129, 156, 158 and deleting
files rf left with only a package line).

### Tool findings (new)

28. `rf ex` over several packages resolves the replacement's name in the
    command's package: import cycle. One `ex .` per package works.
29. `rf inject` takes several boundary functions and another package's
    variable (`rf inject base.Kept hookPre judgeBash main`, run in
    `cmd/todd`).
30. One variable per package gives one parameter per variable
    (`kept____, kept___, …`). Make all packages ask one variable first.
31. One `inject` from `cmd/todd` rewrites the whole call tree (265 files).
    Where `kept` is taken, the parameter is named `kept_` (7 places).
32. `inject` did not reach `weakened.Of`, `refactor.OfWith` and
    `selectionRun.passOne`. The first two are old forms that build their own
    `git.Adapter{}`; why rf stopped there is inferred.
33. `rf inject` of a variable of an unnamed func type fails: "extract type
    *types.Signature not implemented". A named type works.
34. rf checks each `mv` for import cycles on its own. A package that both
    uses and is used by the code to move must be split in the right order;
    rf names every reference that closes the cycle.
35. rf names every unexported helper a moved test needs. Helpers shared with
    tests that stay need a kit package first (the repo's rule).
36. Making that kit: `mv decl… <new package>` in one rf run works and
    creates the package. A file destination in a package that does not
    exist ("unknown package"), `mv file.go <new package>` in the script
    that makes the file (rf panics, `mvcode.go:218`) and a two-run form
    (the tree in between has a test import cycle) do not.
37. In one script, a later `mv` still sees the earlier one's code in the old
    package for the cycle check. Two rf runs work.
38. Cause of finding 20 ("refactoring diverged" when production code and
    tests move in one `mv`), read from rf's source and shown with a
    diagnostic copy of rf: rf loads two snapshots, the packages without and
    with their tests. In the one without tests the command fails ("Test…
    not found") and is skipped; the other rewrites production files; the
    two then differ. A command that names only tests, or only production
    code, does not diverge. So: **tests first** (they then call the old
    package), **production code second**.
39. Tests first leaves a package with test files only; the production `mv`
    into it then fails ("package name is shadowed", 17 times). One
    hand-written `doc.go` with the package clause fixes it.
40. rf leaves the source file behind with only its package line (13 test
    files, 2 production files); they are deleted by hand.

### The two failures of step 123

Tree `f4f40c62f3`: 40 packages ok, 2 failed, both timing tests in packages
the spike does not change:

- `TestPassOneCPULimit` (`lang/golang/passone`), the known flake #1618.
- `TestRanRecordsTheUnitsCPUTime/spins` (`lang/golang/units`): "cpu
  298.27ms, want at least 300ms". No ticket found for it (two search terms).

Both pass alone (step 124; `units` with `-count=3`).

### Can the wired tests move down? (steps 164–173, quadrant, repo rules)

**Measured on one test** (`TestCoverageMapTimedOutIsProblem`, decided by
`runport/plain/mapsport.go:35`, the `|| timedOut` clause):

| Step | Kind | What | Result |
|---|---|---|---|
| 164 | tool | rf `mv` of the test as it is into `runport/plain` | refused: import cycle `plain -> runwire -> plain` (the test calls `runwire.CoverageMap`) |
| 164 | tool | gopls `refactor.inline.call` on `CoverageMap`, `CoverageRun`, `Maps`, three in a row | rc 0 each; leaves an unused import and unformatted lines, vet fails |
| 165 | tool | `gopls imports -w`, `gopls format -w` | vet OK |
| 165 | tool | gopls inline of `wiredMaps.Map` | "no matching code action": the call goes through the port's interface value (`runport.Maps(wiredMaps{…}).Map`) |
| 166 | hand | drop the conversion (1 line) | |
| 167 | tool | gopls inline of `wiredMaps.Map` | rc 0: the whole chain (`cached.Maps{Inner: PassesStored{PlainMaps}…}`) stands in the test, in three nested function literals |
| 168 | hand | the test asks `plain.PlainMaps` alone (4 lines in, 24 out) | this cut changes what the test covers; no tool does it |
| 169 | tool | rf `mv` of the test and its fake language into `runport/plain` | rc 0, build and vet OK |
| 170 | test | the moved test; then with `|| timedOut` removed | ok 0.5 s; fails without the clause ("timed out false") |
| 173 | lint | depguard, whole tree | 0 issues |

Tree `cc55f64269`, HEAD `8c2517d2`, 97 commits. Step 172 (all linters, new
code only): 3 findings in the spike's tree, none from this move: gocognit
on `TestMapStoresAnswerAlike` (68) and `TestBashChangeOnAGreenTreeMeetsTheTreeCheck`
(32), staticcheck ST1019 (a second import of `base` in
`internal/check/treepaths_test.go`; from `rf inject`: inferred).

So: the tools make the chain explicit (gopls) and move the test (rf). The
cut in between is a hand edit per test, because to move a test down is to
change its subject. The moved test is still not a unit test by the repo's
table: it builds a real git repo and runs a real `sleep`.

**The 17 tests by the code that decides them** (from source: read by a
subagent, read-only; I checked rows 9, 11 and the wiring lines against the
code):

| Decided in | Tests | Move down means |
|---|---|---|
| plain adapter / `runner.CoverageUnits` | 1 `LogsItsFailures`, 9 `TimedOutIsProblem` (moved), 2 `StoresItsResults` (`PassesStored`) | adapter test in `runport/plain`; as step 164–169 |
| caching decorator + `staleness` / `covermap` | 3 `LineCountsCauses`, 5 `LogsItsRun`, 8 `ForgetsGoneTest`, 11 `ReadsTheNearestMap`, 13 `DropsRenamedDataSet`, 14 `FollowsMovedLines`, 16 `WholePackageDropsGoneDataSets` | unit test in `runport/cached` on `fake.Maps` + `fake.KeptMaps`: a new setup (canned maps, no toy run), written by hand |
| split: decorator and plain run | 6 `Cache` (hit: decorator; parse error: plain), 12 `RunsGivenUnits` (`Also`/`All`: decorator; a unit given twice: `once` in the plain run) | two tests |
| one wired line each (`runwire/mapsport.go:32–41`) | 4 and 7 (`Standing`, `Conversions` wired), 10 (toolchain), 15 (scan message), 17 (copy's problem returned) | the rule below is unit-tested already; one wiring test stays |

Only test 11 is pinned lower in full today (`TestMapsOfTheTreeAskedLastIsLatest`).
For the other 16 the subagent found at least one assertion with no lower
test, e.g. `cached.Maps` applying `Forget` and `Moved` in the merge
(`maps.go:72`), saving the moved map on a hit (`:47–48`), `PassesStored`
storing passes only, `once` in the map run. So none of the 17 can simply be
deleted except 11.

Gaps (from source): `runport/plain` had no test before step 169;
`CoverageUnits` is called by no test of `runner`; the `Maps` port has no
contract test.

**Against the test quadrant.** The 2×2 is not in the repo's docs. It is on
Garrido de Paz's page (driver side × driven side, each test or real); his
2021 guide attributes the staged order to Cockburn.

```
                      driven: test double            driven: real
 driver: test    core unit tests on fake.Maps /   plumbing, scenario (corpus),
                 fake.KeptMaps                    546 core test sites with the
                 (1 today: refactor.passingNow)   file store
 driver: real    none                             e2e (the todd binary)
```

The 17 wired tests are in no cell: they do not drive the core, they drive a
driven adapter chain with real git, real processes and real files. The
quadrant covers the hexagon; an adapter is tested apart from it. "After S2
the hexagon … can be tested in isolation": the spike has one core test
there, the rest of the core's tests sit top right.

**Against the repo's table** (CONTRIBUTING.md, "Each kind pins one class of
bug"):

- unit = "fakes, no tools". The 8 decorator tests on fakes meet it. The 17
  wired tests do not (they were unit tests of `runner` with real tools
  before the spike, too).
- "An adapter gives a wrong fact: a contract row field, plus a unit test in
  the adapter (Q128)". The contract kind is the language adapters'
  (`langtest`). The table has no row for a run-port adapter with real
  tools; `TestMapStoresAnswerAlike` and the moved test are of that kind.
- "one plumbing test per path, then unit tests": 5 of the 17 are that
  shape for the wiring (one per wired line), 12 are logic tested at the
  wiring level.

Prior tickets: #420 (closed) moved `internal/check`'s slow tests down;
#569 (open) moves logic out of `check` into unit-tested packages. None
covers the run adapters' tests.

Sources: https://jmgarridopaz.github.io/content/hexagonalarchitecture ,
https://jmgarridopaz.github.io/content/hexagonalarchitecture-ig/chapter3.html

### Not shown by the run

- The guard never ran: pass-2 mutants of the moved code are unknown.
- No contract test for the `Maps` port (the `KeptMaps` port has one).
- The other slices of #1592 (#1593–#1596) had no rf/gopls trial.
- The 12 leftover sites: removing them is #1598 (inferred to be hand work
  plus one more `inject` for the old forms).
- Names are the spike's: `runwire`, `runport/plain`, `runport/fake`,
  `toytest`, `MapsBuilder`. The repo's kits are `langtest` and `vcstest`.

## Port package renamed to `internal/testrun`, kit in the form of `vcs/vcstest` (steps 174–189)

Decision (user, 2026-12-21): the port package is `internal/testrun`, not
`internal/runport`. It names the thing as `lang` and `vcs` do; "port" is the
pattern. `run` is declared about 520 times and `runs` about 308 times as a
local name in production code (text search); `testrun` 0 times, so rf has no
"package name is shadowed" clash. `internal/runport` is not on origin/main
(0 files, in no doc or config), so the rename costs nothing there.

### End state (measured, tree `ae0dc6062f`, 108 commits over `6f440eaf`)

```
 internal/testrun                 ports: Maps, KeptMaps (+ Tree, MapQ, MapA)
 internal/testrun/cached          caching decorator, Files (map store in files)
 internal/testrun/plain           plain adapter (runs the tools)
 internal/testrun/testruntest     in-memory adapters Maps, KeptMaps
                                  + KeptMapsContract(t, store)   (non-test file)
 internal/runwire                 wiring (unchanged)
```

- The store contract is one function in the kit; each adapter runs it in its
  own test: `cached.TestFilesAnswerTheKeptMapsContract` (files) and
  `testruntest.TestKeptMapsAnswerTheContract` (memory). The old
  `TestMapStoresAnswerAlike` in the adapter package is gone.
- `go build ./...`, `go vet ./...`: clean. gofmt: 0 files.
- Tests of `testrun/...`, `runwire`, `base`, `refactor`: all ok (step 186);
  `testrun/...` again on the final tree (step 189).
- depguard, whole tree: 0 issues (step 187).
- No full `go test ./...` after step 162.

### Steps

| Step | By | Result |
|---|---|---|
| 174 | gopls rename at `maps.go:1:12` | "no identifier found": line 1 is the comment; no change |
| 175 | gopls `rename -w maps.go:3:9 testrun` | rc 2: "open /w/internal/testrun/keptmaps.go: no such file or directory". 41 files rewritten (package clauses, imports, qualifiers); directory not moved; 8 import lines of the nested packages left |
| 176 | hand | `git mv internal/runport internal/testrun`; the 8 import lines, the package comment and the paths in `.golangci.yml` |
| 177 | build, vet | ok; 17 files with unsorted imports |
| 178 | gofmt | 17 files, one line each |
| 179 | gopls `rename -w fake/maps.go:2:9 testruntest` | same error for the directory; all text edits done (5 importers, 0 `fake.` qualifiers left) |
| 180 | hand | `git mv` of the directory; 2 lines in `.golangci.yml` |
| 181 | gopls `codeaction -kind=refactor.extract.function` | rc 0: the test's body becomes `newFunction(t, s, of)`; vet ok |
| 182 | hand | the helper closure `of` moves into the function; the file store's `t.Setenv` stays with the caller |
| 183 | gopls rename + rf `mv KeptMapsContract …/testruntest` | rf rc 0, but into `store_test.go` of the kit: the adapter's test cannot import it (vet fails) |
| 184 | rf `mv KeptMapsContract contract.go` | rc 0: now in a non-test file; build and vet ok |
| 185 | hand | one test per adapter, each calls the contract |
| 186–189 | format, build, vet, tests, depguard | see above (188: hand, the kit's package comment) |

### Tool findings (new)

- **gopls CLI `rename -w` of a package does not move the directory.** It
  writes the text edits and then fails on the first file under the new path.
  Recipe: gopls rename, then `git mv`, then gofmt for the import order.
- **Nested packages:** with packages under the renamed one, 8 import lines of
  the nested packages were left (step 175); with none, the edits were complete
  (step 179). Cause inferred: the run stopped at the failed file.
- **rf `mv` from a test file lands in a test file** of the target package.
  A second `mv X file.go` inside the target package puts it in a non-test file.
- **gopls extract** passes a captured closure as a parameter; moving it into
  the function is a hand edit.

### Not shown by the run

- Glossary: `GLOSSARY.md` on origin/main has no entry for this port; "Test
  run port" comes with the first slice (not edited here).
- No contract for the `Maps` port yet; `KeptMapsContract` shows the form.
- The guard never ran; no full `go test ./...` on the final tree.
- The comment on #1597 and sections above use the old names `runport`,
  `runport/fake`.

## No "cache" wording in the core (steps 190–198)

Rule (user, 2026-12-21): "cache is an adapter wording". The value the
`KeptMaps` port speaks is a domain value, a coverage map with the tree it was
taken of; the core reads every field of it.

### Result (measured, 113 commits over `6f440eaf`)

| Was | Is | By |
|---|---|---|
| `covermap.Cache{Tree, Map, Deps, TestPackages}` | `covermap.Taken{Of, Map, Deps, TestPackages}` | gopls rename, type and field: 142 files, 221 uses, rc 0 |
| `testrun.Tree{Root, Files}` embedded in `MapQ` | `MapQ{Root, Files, Only, Also, All}`; the adapters' `Scan` and `Copies.Of` take the question | hand, 8 files |
| `covermap/covcache.go`, `staleness/covcache.go`, `staleness/covcache_test.go` | `covermap/taken.go`, `staleness/stale.go`, `staleness/stale_test.go` | hand (`git mv`) |

- gofmt after the renames: 10 files (alignment). Build, vet: clean.
- Tests of `covermap`, `staleness`, `testrun/...`, `runwire`: ok.
- depguard: 2 findings after the file rename (`staleness/stale.go` imports
  `io/fs` and `os`): the debt list names files by path. After the entry
  followed the file: 0 issues. **A file on the debt list cannot be renamed
  without the list.**
- `Tree` now means one thing: `covermap.Tree`.

### "cache" left in the core (gopls `workspace_symbol`, production code)

| Name | Core uses | Belongs to |
|---|---|---|
| `cachedir.*` (the cache directory's files) | 16: `base` 11, `check` 2, `mutation` 2, `cmd/todd` 1 | the other stores: #1593–#1596, #1598 |
| `runner.Config.Cache` (outcome store's directory) | 1 (`outcomes`) | outcome store slice |
| `runner.OutcomeCache` | 0 outside `runner` | outcome store slice |

No lint rule pins the wording: depguard sees imports, not names (not tried
with another linter).

## Cockburn's repository broker for the `Maps` port (steps 200–214)

Source (read 2026-12-21, Cockburn's slides of 2023 and 2025): "Configurator design #2: repository
broker (Dependency Lookup)". The configuration root sets a broker into the app; the app asks it
("get repository for country A"). Costs slide: "a constructor parameter for each driven actor, or a
setter function, or a call to the configurator to get it".

Before: `type MapsBuilder func(vcs, l, c) testrun.Maps`, a func handed down by `rf inject`, default
`base.MapsFor = runwire.Maps`, and `cmd/todd` passed that package variable.

After (measured):

```go
// internal/base (core)
type MapsBroker interface {
	For(l lang.Language, c runner.Config) testrun.Maps
}
// internal/runwire (wiring)
type Broker struct{ VCS vcs.VCS }
func (b Broker) For(l lang.Language, c runner.Config) testrun.Maps { return Maps(b.VCS, l, c) }
// cmd/todd/configurator.go (configuration root)
func mapsBroker() base.MapsBroker { return runwire.Broker{VCS: vcsPort()} }
// core, 15 calls
testrun.UnitsMap(mapsfor.For(l, c), root, files)
// a core unit test sets its own test broker (internal/added/ofbroker_test.go)
Of(oneMaps{maps, &asked}, &testruntest.KeptMaps{}, vcstest.Memory{T: t}, toy.Toy{}, runner.Config{}, …)
```

| Step | By | Result |
|---|---|---|
| 200 | hand | expand: `With(vcs).For(l, c)` beside the func type, 1 file |
| 201 | rf `ex`, one command per package | 15 production calls and 3 test calls ask the broker form |
| 202, 204 | hand | the type becomes an interface; `runwire.Broker` implements it |
| 206 | hand | the configurator builds the broker over `vcsPort()` |
| 207 | rf `ex` | `cmd/todd` passes `mapsBroker()` (6 calls); the 18 calls drop `With(vcs)` |
| 208 | hand | contract: `With` deleted |
| 209 | gopls rename | `MapsBuilder` → `MapsBroker`, `base.MapsFor` → `base.Broker`; 167 files |
| 210, 211 | hand, test | unit test with a test broker and the in-memory maps: passes in 0.00 s, no tool |
| 213 | lint | depguard, whole tree: 0 issues |

Findings (measured):
- **The VCS left the key.** All 215 test calls and all `cmd/todd` calls passed `git.Adapter{}` next
  to the builder, so the broker holds its VCS. The key is now language and run config.
- **An expand method that returns its own interface does not work across packages.** Go wants the
  exact return type, and the wiring cannot import the core package that declares the interface
  (cycle). An unnamed interface as return type worked (step 204) for the two steps it lived.
- **rf `ex` did both rewrites, 18 calls each, with typed patterns.** gopls did the renames.
- **Hand edits:** the type swap, the wiring's broker, the configurator's function, the test.

Gaps (measured unless marked):
- **The broker's key is not by purpose.** It names `runner.Config`, so the interface lives in `base`,
  not in the port package: `testrun` cannot import `runner`, which imports the git adapter.
  `testruntest` cannot hold a test broker for the same reason; the test has its own.
- **`base.Broker` is still a package variable** (`runwire.Broker{VCS: git.Adapter{}}`), used by 244
  sites: the two old forms (`weakened.Of`, `refactor.OfWith`) and the tests with real tools. It now
  also names the git adapter in `base/kept.go`; depguard has no rule against that (0 issues). Debt
  for #1598, as before.
- **The parameter is still called `mapsfor`** in 36 functions (`mapsfor.For(l, c)`); not renamed.
- Not run: the guard; whether the new test kills the mutants of `Of`'s first lines.

Full run on the final tree (step 214, `go test -count=1 ./...`, tree `8da9b187a8`): 44 packages ok,
1 failed, 3 without test files. The failure is `TestPassOneCPULimit` (#1618, a timing test in
`lang/golang/passone`, a package the spike did not touch): "got … reruns 1 …; want … 0". Alone it
passes (step 215, 11.8 s). `TestRerunBySetByMatchesTheWrapper`, which failed in the run of step 162,
passed here.

## Adapter-only names off the core's port (steps 216–229)

Rule (maintainer, 2026-12-21): a name whose only user is the caching adapter is adapter code.

Audit (steps 217, 229; `.poc/audit/main.go`, type checker via `go/packages`, tests included): for
each exported name, field and method of `testrun`, `covermap` and `staleness`, the packages that use
it. Result files: `out/217-audit.tsv`, `out/229-audit.tsv`.

| Package | Names | Used by the core | Adapters only | Own package only | Tests only |
|---|---|---|---|---|---|
| `testrun` | 24 | 11 | 13 | 0 | 0 |
| `covermap` | 43 | 41 | 1 | 1 | 0 |
| `staleness` | 20 | 3 | 2 | 13 | 2 |

Read by hand:
- **`MapQ.Only`: adapter code.** Set by the caching adapter for the plain one, read by nothing else.
  Moved off the port (below).
- **`MapQ`, `MapA`, `Maps.Map`, `Also`, `All`: port, not adapter code.** The core asks them through
  `testrun.UnitsMap` (15 calls) and the old entry points `runwire.CoverageRun`/`CoverageMap`
  (6 calls in `result`, `weakened`, `base`; the debt list of #1598). The audit counts those as
  adapter uses because the entry points live in the wiring.
- **`KeptMaps.Save`: port.** The core saves through `testrun.HeadAsLatest` (`check`).
- **`staleness.StaleWith`, `staleness.Moved`: shared rules.** Outside the package only the caching
  adapter calls them, but the package's own rules call them too, and the core (`result`, `base`)
  calls `StaleThrough`, `AffectedWith` and `Scan`.
- **`covermap.Differing`: the nearest rule of both store adapters** (file store and in-memory);
  the store contract pins both. Left in the core package.
- 13 names of `staleness` and `covermap.UnitIndex` are exported and used only in their own
  package: they came exported from `covcache`. Not changed.

The split (measured):

```go
// internal/testrun (the core's port)
type MapQ struct { Root string; Files map[string]string; Also []lang.Unit; All bool }
// internal/testrun/cached (the adapter's own inner interface, like cached.Store)
type Runs interface {
	Units(root string, files map[string]string, only []lang.Unit) testrun.MapA // nil = every unit
}
type Maps struct { Inner Runs; Kept Store; Scan …; Log … }
// internal/testrun/plain
func (p PlainMaps) Units(root string, files map[string]string, only []lang.Unit) testrun.MapA
func (p PassesStored) Units(…) testrun.MapA
```

| Step | By | Result |
|---|---|---|
| 218 | hand | expand: `cached.Runs`, `Units` on the two plain types, beside `Map` |
| 219 | hand | the caching adapter asks `Inner.Units(…)`; its pass-through branch for `Only` and that branch's test go; its tests get their own fake run |
| 221 | rf `ex` | the plain adapter's test asks `Units(root, nil, nil)` |
| 221, 222, 224 | rf `rm` | `PassesStored.Map` and `PlainMaps.Map` deleted |
| 223 | hand | the field's interface loses `Map` (1 line) |
| 225 | rf `ex`, rf `rm` | a core test drops its `q.Only` clause; `MapQ.Only` deleted |
| 226 | hand | restore a comment |
| 227, 228 | lint, test | depguard 0 issues; build, vet, gofmt clean; `testrun/...`, `runwire`, `refactor`, `base`, `added` ok |

Findings (measured):
- **`rf rm` refuses what would not type-check** and names the place: first the wiring that still
  needed `Map` through an interface (step 221), then a core test that read `q.Only` (step 224). Both
  were found by the tool, not by search.
- **`rf rm` of a struct field dropped the line comment of the next field** (`Files`); restored by
  hand in step 226.
- **The plain adapter no longer answers the core's port.** It answers `cached.Runs`; the wiring
  builds the same chain as before. `plain` lost 35 lines, and the `Only`/`Also`/`All` branch.
- The caching adapter now has two driven interfaces of its own (`Runs`, `Store`) and its unit
  tests fake both in memory.

Not run: a full `go test ./...` after step 226, and the guard.

## Decisions of the grilling after step 229, and forbidigo (steps 230–233)

**Q8 (user, 2026-12-21): test kinds.** `CONTRIBUTING.md` gets the end form only:
unit (one package's logic, nothing real behind it: in-memory adapters, fakes),
integration (one driven adapter with the infrastructure it uses; one wired
line), contract (a port's facts, the same for every adapter: langtest,
vcstest, testruntest); plumbing, scenario, property, e2e unchanged. A driven
adapter's default test is an integration test; a decorator without
infrastructure of its own is unit-tested on fakes. What goes away is named in
the tickets, not in the doc: the 12 wired-chain tests of `runwire` to move down
and delete, `TestSaveLoad`'s three checks that `KeptMapsContract` repeats, the
empty cell 2 (real driver, in-memory adapters) and the 542 core test files
that set up real files or adapters (coarse text search). The sentence "a new
path through the integration" becomes "the wiring".

**forbidigo (measured).** depguard sees imports only, so `path/filepath` stays
allowed in the core for its pure functions. Step 230 adds forbidigo with
`analyze-types` against `filepath.Walk|WalkDir|Glob|EvalSymlinks|Abs` in the
core (adapters, wiring, cmd and tests excluded by path). Step 231: config
verifies, 2 findings, both `filepath.WalkDir` (`internal/base/since.go:198`,
`internal/outcomes/outcomes.go:31`); the same 2 files a text search finds.
Step 232 lists them as debt by path; step 233: forbidigo and depguard on the
whole tree, 0 issues. Prior ticket: #1060 (forbidigo with analyze-types,
needs-triage; it says "not before the fix").

## Full test run on the final tree (steps 234–235) and the spec

- Step 234, `go test -count=1 ./...` on tree `8adb9c5c47`: 44 packages ok, 1
  failed: `TestPassOneCPULimit` ("got killed 1, cpuLimited 1, reruns 1,
  cpuBaselines 1; want 1, 1, 0, 1"), the flake of #1618.
- Step 235, that test alone: ok.
- The spec is the body of #1597 (label `ready-for-agent`); the ticket's old
  text is in `out/1597-old-body.md`, the spec in `out/1597-spec.md`.
