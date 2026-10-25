# Import changes: package content or binary diff?

Today any change outside a function triggers the fallback: run every test
of the packages importing the changed package, through the import graph.
Changed imports count as outside too (`poc/affected-tests`), so a commit
that changes a function and adds `import "strings"` runs everything. An
import alone runs no code. Go rejects unused imports, so any code that uses
the import is a changed function, which the map answers, or some other
outside change. New code at program start can come only from a package that
is newly linked into a binary, because its `init` and package-level var
initializers then run.

`run.sh` checks two deterministic ways to decide whether an import change
must trigger the fallback. It runs them on every non-merge commit of todd's
history (baseline: the first parent) that changes the import block of a
production `.go` file (not `_test.go`, not under `testdata`, built in the
main module):

- **Way 1, package content.** Count an added or removed import if it, or any
  package it depends on, has executable top-level code. That means a
  `func init`, or a package-level var whose initializer is not a constant
  expression (`types.Info.InitOrder`, and `Types[rhs].Value == nil`).
  "calls" is a narrower variant: only `init`, or a var initializer that calls
  a function (not a conversion or a builtin).
- **Way 2, binary diff.** Count an import change if a binary that builds the
  package gains or loses a package through that package's own added or
  removed imports. The binaries are each test binary (`p.test`) and each
  program of the module (`cmd/todd`, which the scenario tests build and
  run). Compare their `Deps` from `go list -e -deps -test -json ./...`,
  parent tree vs changed tree. Test variants (`p [q.test]`) are folded to
  `p` using the `ForTest` field.

All inputs are structured. Import paths per file come from `go/parser`
(parent vs child). Package imports, deps and binaries come from the
`go list` JSON fields `Imports`, `Deps`, `ForTest`, `Module.Main` and
`Standard`. Executable code comes from `go/types`: each package is
type-checked from its `GoFiles`, with an importer built on `go list`'s
`ImportMap`. "Outside" and "new func" use the same AST comparison as
`poc/affected-tests`: any changed declaration that is not a function or an
import, and any function that exists only in the child. A row is
**import-only** if its package has neither, so the import change is the only
reason that package falls back.

Way 2 is also checked against one case that could still change behaviour
without a new package: a new import edge between packages that are already
linked can reorder their inits. `run.sh` computes each affected binary's
init order the way the spec has defined it since Go 1.21 (sort by import
path, then repeatedly take the first package whose imports are all
initialized), on `go list` `Imports`. It then compares the order of the
packages that parent and child both have.

## Results

Run on 2026-10-25 on the shared host, with HEAD `007334d`. 183 non-merge
commits had a parent. 29 of them changed imports in a main-module production
file, giving 40 rows (one per commit and package). "new / gone" lists the
packages that this row's import change adds to or removes from its binaries.

| commit | package | files | + imports | - imports | new / gone in binaries | Way 1 | Way 2 | outside / new func | import-only |
|---|---|---|---|---|---|---|---|---|---|
| 33ddbeb | cmd/todd | main.go | encoding/json, os | - | - / - (package new, new binary cmd/todd) | yes | no | no / yes | no |
| 8dbc012 | cmd/todd | main.go | bufio, bytes, os/exec | - | bufio, context, os/exec, path/filepath / - | yes | yes | no / yes | no |
| 03b3569 | cmd/todd | main.go | strings | - | - / - | yes | no | yes / yes | no |
| 150d049 | cmd/todd | main.go | errors | - | - / - | yes | no | no / no | **yes** |
| ca6badb | cmd/todd | main.go | fmt | - | - / - | yes | no | no / no | **yes** |
| a8d90a7 | cmd/todd | main.go | internal/lang, internal/lang/golang | bufio, bytes | internal/lang, internal/lang/golang / - | yes | yes | yes / yes | no |
| a8d90a7 | internal/lang/golang | golang.go | bufio, bytes, encoding/json +2 | - | internal/lang / - (package new) | yes | yes | yes / yes | no |
| faa94bb | cmd/todd | main.go | path/filepath | - | - / - | yes | no | no / yes | no |
| 6539410 | cmd/todd | main.go | bytes | - | - / - | yes | no | yes / yes | no |
| 74c3693 | cmd/todd | main.go | syscall, time | - | - / - | yes | no | yes / no | no |
| 0d846bd | cmd/todd | shadow.go | io/fs | - | - / - | yes | no | yes / yes | no |
| 871f720 | internal/lang/golang/analyze | main.go | encoding/json, errors, go/ast +9 | - | - / - (package new, new binary) | yes | no | yes / yes | no |
| 871f720 | internal/lang/golang | golang.go | embed | - | embed / - | yes | yes | yes / yes | no |
| 2cc5819 | cmd/todd | main.go | io | - | - / - | yes | no | yes / yes | no |
| 21daffc | cmd/todd | main.go | sort | - | sort / - | yes | yes | yes / yes | no |
| 21daffc | internal/lang/golang | mutation.go | math, path/filepath, strconv, time | - | - / - | yes | no | yes / yes | no |
| 21daffc | internal/lang | lang.go | time | - | - / - | yes | no | yes / no | no |
| 417b27a | internal/lang/golang | coverage.go, mutation.go | fmt, go/ast, go/parser +2 | - | go/ast, go/build/constraint, go/parser +2 / - | yes | yes | no / yes | no |
| 8520929 | internal/lang/golang | coverage.go | go/printer | - | go/doc/comment, go/printer, text/tabwriter / - | yes | yes | no / yes | no |
| 923355c | cmd/todd | main.go | runtime, sync | - | - / - | yes | no | no / no | **yes** |
| 1b17a1b | cmd/todd | main.go | maps | - | maps / - | yes | yes | no / yes | no |
| 9ab733b | cmd/todd | main.go | slices | - | - / - | yes | no | no / yes | no |
| 9ab733b | internal/lang/golang | units.go | regexp, slices | - | regexp, regexp/syntax / - | yes | yes | yes / yes | no |
| 9ab733b | internal/lang/golang/units | main.go | bufio, bytes, encoding/json +10 | - | - / - (package new, new binary) | yes | no | yes / yes | no |
| 7f346e6 | cmd/todd | main.go | internal/judge | - | internal/judge / - | yes | yes | yes / no | no |
| 7f346e6 | internal/judge | judge.go | fmt, internal/lang, sort, strings | - | - / - (package new) | yes | no | yes / yes | no |
| d449f5d | internal/judge | judge.go | cmp, slices | sort | - / - | yes | no | no / no | **yes** |
| f8a7120 | internal/lang/golang | changedfuncs.go | maps | - | - / - (new binary internal/lang/golang.test) | yes | no | no / yes | no |
| 9000813 | internal/judge | transition.go | - | - | - / - | no | no | yes / yes | no |
| 642e3fc | cmd/todd | main.go | internal/cycle | - | internal/cycle / - | yes | yes | no / no | **yes** |
| 642e3fc | internal/cycle | cycle.go | errors, fmt, internal/lang +4 | - | - / - (package new) | yes | no | no / yes | no |
| 1bc7804 | internal/cycle | scope.go | maps, slices | - | - / - (new binary internal/cycle.test) | yes | no | yes / yes | no |
| f0c2b61 | internal/lang/golang/units | main.go | errors, slices | - | - / - | yes | no | yes / yes | no |
| 3460812 | cmd/todd | main.go | internal/covcache | - | crypto/sha256, encoding/hex, internal/covcache + 26 crypto/hash deps / - | yes | yes | no / no | **yes** |
| 3460812 | internal/covcache | covcache.go | crypto/sha256, encoding/hex, encoding/json +5 | - | crypto/sha256, encoding/hex + 26 / - (package new, new binary) | yes | yes | yes / yes | no |
| 3460812 | internal/lang/golang | shape.go | crypto/sha256, encoding/hex, go/format | - | crypto/sha256, encoding/hex, go/format + 26 / - | yes | yes | no / yes | no |
| 9f4fefb | internal/covcache | covcache.go | maps, path, slices | - | - / - | yes | no | no / yes | no |
| 2136a7d | cmd/todd | claude.go, main.go, shadow.go | internal/check | bytes, internal/covcache, internal/cycle +9 | internal/check / - | yes | yes | yes / yes | no |
| 2136a7d | internal/check | check.go, shadow.go | bytes, encoding/json, errors +17 | - | - / - (package new, new binary) | yes | no | yes / yes | no |
| b034953 | internal/check | check.go | cmp | - | - / - | no | no | yes / yes | no |

| rule | rows that fall back (of 40) | import-only rows that fall back (of 6) |
|---|---|---|
| today (any import change) | 40 | 6 |
| Way 1 (init or non-constant var in the closure) | 38 | 6 |
| Way 1 "calls" | 38 | 6 |
| Way 2 (package added to or removed from a binary) | 15 | 2 |

`run.sh` prints the full table (`<work>/table.md`). That version also has
Way 1's evidence for each added import: the first executable declaration,
and how many packages in its closure have executable code.

## Findings

- **Way 1 gains nothing.** Every package with a new import says yes, either
  itself or through its closure. Even `errors` has
  `var ErrUnsupported = New(...)`, `strings` has a composite-literal table,
  and `os`, `sync` and `runtime` have `func init`. Packages with no
  executable code of their own (`sort`, `maps`, `slices`, `cmp`) still
  import packages that have it. The narrower "calls" variant gives the same
  numbers. The only two "no" rows (9000813, b034953) add no import path to
  the package: the file's imports changed, but another file of the package
  already imported the path. Those two are not about content at all.
- **Way 2 drops most import fallbacks.** It flags 15 of 40 rows and 2 of the
  6 import-only rows. Standard packages that are already linked (`errors`,
  `fmt`, `runtime`, `sync`, `cmp`, `slices`) add nothing. Four of the six
  commits with an import-only row would not fall back at all under Way 2:
  150d049, ca6badb, 923355c and d449f5d. Today all four run the whole
  fallback.
- **Where Way 2 still fires on an import-only row, the commit falls back
  anyway.** In 642e3fc and 3460812, `cmd/todd` newly imports an internal
  package that the same commit creates (`internal/cycle`,
  `internal/covcache`). That package's new functions trigger the fallback on
  their own. So over todd's history, Way 2 never once triggered a fallback
  that would not have happened anyway.
- **Init order was the only suspect, and it never mattered here.** In two
  rows of 21daffc (`internal/lang/golang`, `internal/lang`), Way 2 finds no
  new package for that row, but `cmd/todd`'s init order of the shared
  packages changes. The cause is the same commit adding `sort` to `cmd/todd`
  (Way 2 = yes on that row). Inserting a package can reorder the ones
  already there. No commit has the same packages in a different order.
- **Programs count.** `cmd/todd` has no test binary, and no package imports
  it. The scenario tests build it and run it. A test-binary-only diff found
  no binary at all for 27 of the 40 rows: 17 `cmd/todd` rows, and early
  packages that had no tests yet. Way 2 has to include the module's main
  packages as binaries. The same gap exists in the import graph that
  `poc/affected-tests` builds: there, the fallback for a `cmd/todd` change
  reaches no test package.
- **Cost.** `go list -e -deps -test -json ./...` took 0.00-0.09 s per tree
  inside the container (median 0.06 s, 60 trees, 3.7 s in all, warm module
  cache). Each commit needs two trees, and the parent's can be kept with the
  map. The whole run, with the type-checking for Way 1, took 6 s. Starting
  the container through `TODD_EXEC` costs much more than the `go list`.
  Nothing is built.

## Notes

- Way 2 attributes to a row only the packages in the closure of *that
  package's* added or removed imports (package level, `go list` `Imports`).
  Something new through another package's change shows up on that package's
  row.
- Removals count for Way 2. No row lost a package from a binary: whatever a
  removed import provided was still linked through another path.
- A binary that is new in the child (a package's first test file, a new
  program) is skipped, because its tests are all dirty anyway. Such rows say
  "new binary".
- Three of the oldest trees (35094f7, 6f953bd, aa0c734) have no `go.mod`.
  `go list` reports a pattern error for them, so they count as empty
  baselines (33ddbeb is the first commit with a module).
- Dependency sets are for the container's platform (linux, cgo on). A
  package that is new only on another GOOS/GOARCH, or only with other build
  tags, is not seen.
- What Way 2 does not cover: changes to non-Go files the build sees
  (testdata, embedded files), and a `go.mod` version bump. Under the same
  packages, a bump can change code. Both stay outside changes.

Reproduce (about 10 s plus container start):
`TODD_EXEC=... ./run.sh <empty work dir>`. Each row is written in full to
`<work>/rows.json`: files, AST import diff, Way 1 evidence, new and gone
packages, and init-order changes.
