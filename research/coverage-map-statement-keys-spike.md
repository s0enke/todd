# Coverage map keyed by function and statement number (#214 option 2), spike 2026-12-21

Ticket: #214 (result and the brief for the grill are there). Side finding: #1736. Code and raw outputs: `research/coverage-map-statement-keys-spike/`.


**Result:** option 2 works when the statement numbers come from cover's own block list, and does not work with a hand count by go/ast. Its gain over today's code (Layout rule of #1648) is the rerun after a layout-only edit inside a function: median 11 units and 125 ms of test time per edit on seven todd packages.

**Setup.** Scratch copy of origin/main at 76a4bfcc. PoC of 2,149 lines that imports todd's real `Shape`, `StatementLines`, `covcache.Moved`, `StaleBy`, `Covering`, `Unrun`, `RanBy`. Units helper patched to keep columns and `NumStmt`. Go 1.26.10 and 1.27.4, linux/amd64, 3 CPUs. All figures below are measured unless marked.

**Key under test**

```
(file, function key, n)        n = running sum of cover's NumStmt over the
                               function's blocks, in source order ("2b")
(file, function key, n, rank)  for a block with 0 statements
query in a new tree:  line -> blocks of `go tool cover` on the new file
                      -> their numbers -> units.  No test run.
```

"2a" is the same number counted by go/ast; "2a+" is 2a with the `else if` and labeled-statement rules of cover added by hand.

### M1. Does a count by go/ast agree with cover?

| Corpus | Blocks | 2a count differs | 2a+ count differs | 2a+ numbers differ from 2b |
|---|---|---|---|---|
| todd, Go 1.26 (1,390 files) | 18,500 | 13 (`else if`) | 0 | 0 |
| todd, Go 1.27 | 20,928 | 13 | 0 | 0 |
| 32 std packages, Go 1.26 | 34,409 | 269 | 10 | 564 |
| 32 std packages, Go 1.27 | 33,404 | 242 | 0 | 836 |

- The hand count is wrong on todd's own code (13 blocks, 12 of 3,486 functions) and drifts further on other code. Numbers must come from the cover tool.
- Blocks with 0 statements: 70 in todd; 7 share a number with another such block, so the key needs the rank.
- Blocks outside every function declaration: 3 in todd (function literals in a package `var`); keyed by the declaration.
- No two functions with blocks share a key.

### Cover tool as the owner of the block list

- `go tool cover` on a file gives the same block list as the test build: 1,390 of 1,390 files, both Go versions.
- Time: 187 files in 370 to 469 ms (four at a time); all 1,508 files of the tree in 4.0 to 4.2 s. One file: about 4 ms with the cover binary, 10 ms through `go tool`.

### Cross version (Go 1.26 against 1.27, same source)

- Statement total per function equal in 3,486 of 3,486 functions.
- 1.27 splits 1.26's blocks in every function (every 1.26 block start is a 1.27 block start); same starts in 1,990.
- So a number names the same statement under both toolchains, while line blocks differ in every file (earlier check: 0 of 232 files with an identical block list).

### M2. Stability under layout-only edits

414 edits in 414 functions of 62 production files (142 comment lines, 82 blank lines, 159 wrapped calls, 31 statement pairs joined on one line); `Shape` says Body changed in 0 and Layout in 414. Per-test maps of seven packages (515 units): twice on the old tree, three times on the edited tree.

| Candidate, no test run | Units equal to the fresh run | Statement lines with the fresh run's units (of 6,161) |
|---|---|---|
| Keys (option 2) | 511 of 513 | 6,159 |
| `covcache.Moved` (line shift by function start) | 9 of 513 | 5,236 |
| Old line blocks as they are | 1 of 513 | 4,294 |

- The 2 differing units are run-to-run noise: three runs on the same edited tree differ from each other in 3 to 4 of 515 units, in different units each time; the functions range over a map.
- Every key of the old map has a block in the new tree, and no new block is named in part.
- Dropping the 0-statement blocks from the keys breaks `RanBy` in 5 of 7 packages. They must stay.
- `Moved` is wrong on 925 statement lines; on 466 of them it names no unit where the fresh run has some. Today's `StaleBy` reruns these units, which is the fix of #1648.

**Rerun cost that option 2 would remove**

| One layout edit in one function | Units stale by #1648 | Their summed test time |
|---|---|---|
| Median | 11 | 125 ms |
| Mean | 26.2 | 2.8 s |
| p90 / max | 52 / 211 | max 11.1 s |

89 of the 414 functions are reached by no unit. Test time is the tests' own `Elapsed`, without the build. How often a session makes a layout-only edit is not known: the hook metrics do not record the cause.

### M3. Two statements on one line

- 549 of 30,957 statement start lines hold two or more statements; on 540 they lie in different cover blocks.
- On the map: 30 lines where a unit ran one statement and not the other (317 line and unit pairs).
- Today's line model counts a unit for a line whose statements it did not run on 2 lines (6 pairs); on none of them is the line left with no real unit.
- From source: mutago's report gives todd a line and no column, so a mutant cannot pick its statement today.

### M4. Size and time (515 units, 187 files)

| Map form | Entries | Bytes | gzip |
|---|---|---|---|
| Line blocks (today's JSON) | 52,036 | 3,182,384 | 188,009 |
| Keys, one per block | 52,036 | 4,260,397 | 188,035 |
| Keys as runs per file and function | 25,979 | 574,687 | 33,175 |

Line blocks to keys for all units: 32 ms. Keys to the new tree's blocks: 19 ms. todd's `Shape` of the same files: 406 ms.

### M5. Spike 1's fixture (`Pick` / `TestPick`), eight variants

Keys give the fresh run's answer in 8 of 8 with no run. `Moved` is wrong in 5 (every edit inside the function), old lines in 6.

### What speaks against option 2

- It needs the cover tool's block list for each file of the new tree at query time (about 4 ms a file), and the helper must keep columns and `NumStmt`.
- It is a Go answer. The PHP and toy adapters need their own numbering or keep lines, so the map would carry two models.
- The gain is small since #1648: it only removes the rerun after a layout-only edit. An edit that changes a body makes the function stale in both designs.
- Statement precision on a shared line cannot be used for mutants without a column from mutago.

### Not tested

- Wiring into `check.Check`, the map file format and its migration.
- Edits that change a body (numbers after the edit shift; inferred: the function is stale anyway).
- PHP and toy adapters, arm64, maps of more than seven packages.
- How often layout-only edits happen in real sessions.

## How often the gain applies (2026-12-21)

The spike's only time gain is the rerun after an edit that changes a function's Layout and nothing else. Counted from the guard log and the session transcripts of todd's own development, 2026-11-15 to 12-21 (36.8 days):

| | Whole window | Since #1648 merged (0.98 days) |
|---|---|---|
| Guarded production Go edits, allowed | 2,975 | 135 |
| of these `code-unchanged` | 370 | 40 |
| of these changing a function's Layout | 12 (0.40 %) | 0 |
| Guard wall time | 236.1 h (6.4 h a day) | 9.8 h |

- At M2's median of 125 ms and mean of 2.8 s per edit, that is 0.04 to 0.9 s a day (an estimate from measured counts). If each edit cost a whole median coverage run (29.1 s), it is 9.5 s a day, 0.04 % of guard time.
- Two passes written apart found the same 12 edits (`classify.py` with `golex.py`; `pass2.py` from the tool results' patches). Git history, which also holds gofmt, rf and gopls changes, has 1 layout-only function in 744 commits (`githist.py`).
- Not measured: other projects, and a user who comments inside functions more often than the builder does.
- Result: parked, Q139 in `docs/decisions.md`.

Scripts and the per-day table are in `coverage-map-statement-keys-spike/layout-freq/`. They read Claude Code transcripts and the guard's metrics log, which are not in the repo: `extract_edits.py` (edits from transcripts), `guardlog.py` (check rows), `classify.py` and `totals.py` (pass 1, `per-day.csv`), `pass2.py` (pass 2), `twelve.py` (the 12 edits), `window_b.py` (since #1648), `githist.py` (git history), `logcount.sh` (a count from the log alone).

## Files

```
coverage-map-statement-keys-spike/
├── common.go            Key, keys (2b), the block list from `go tool cover`, the go/ast count (2a, 2a+)
├── m1.go                M1 and the cover-tool check
├── m2.go                M2: stability, Moved, StaleBy
├── m345.go              cross version, M3, M4, M5
├── perturb.go           the layout-only edits (Shape must say: Body same)
├── units-helper.patch   the units helper keeps columns and NumStmt
├── only.json            the seven packages of the map runs
├── job.sh, job2.sh      the runs, as they ran
├── go.mod, go.sum       own module, so the repo's `./...` leaves it out
└── results/             the raw output of each measurement
```

## How to run it again

The PoC imports todd's internal packages and was run against 76a4bfcc. It still builds against main at 1b736445 (`go build .` in the folder, Go 1.26.10); later changes to `covcache` may break it.

`job.sh` expects this layout, mounted at `/s` in a `golang` container:

```
/s/poc214/   the .go files and job.sh of this folder
/s/w/tool/   a copy of the todd tree (job.sh builds the PoC in its cmd/spike214)
/s/w/t0/     a copy of the todd tree, with the patched helper at .todd-units/main.go
/s/w/jobs/only.json
/s/results/  output
```

```sh
docker run --rm --cpus=3 -v $S:/s -v todd-go:/go -e GOCACHE=/go/cache -e GOTOOLCHAIN=local \
  -w /s/poc214 golang:1.26-bookworm sh /s/poc214/job.sh 126 data m1 tool maps m2 m3 m4 m5
docker run --rm --cpus=3 -v $S:/s -v todd-go:/go -e GOCACHE=/go/cache -e GOTOOLCHAIN=local \
  -w /s/poc214 golang:1.27-bookworm sh /s/poc214/job.sh 127 data m1 tool cross
```

`job2.sh` runs the edited tree twice more (the control for the two units that differed in M2). About 10 minutes in all on 3 CPUs.
