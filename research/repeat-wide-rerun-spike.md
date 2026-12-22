# Repeat wide reruns: affected tests from the nearest proven map (spike for #1633)

Question (2026-12-22, #1633): after a wide production edit, every following check reruns the same wide set of tests until one check ends green, because the affected tests are picked against the last green's map (ADR 0011). Can a check pick them against a map of a nearer tree instead, without changing a verdict, and what is the net gain?

Ticket: #1633. Spec: #1766. Code and raw outputs: `research/repeat-wide-rerun-spike/`.

**Short answer:**

- **Yes.** A check picks its affected tests against the *nearest proven map*: a map of a checked tree in which every unit's result at that tree is known. The last green's map is one of them. Only the choice of tests changes; what the gate judges and when the last-green record moves stay on the last green.
- **The map refresh must read the proven map too.** With the choice alone, the first repeat check still ran 1,710 of 2,560 units (measured).
- **It must be gated.** Reading 55 MB maps on every check costs more than it saves on narrow checks. With a gate (proven maps are read only when the last-green choice runs more than N units) a narrow check costs what it costs today within the noise (measured).
- **Measured on todd's own tree, 3 CPUs:** the four checks after a wide edit took 1,903 s today and 181 s gated. Verdict, cause and after-state were the same in every mode, for every check.
- **38 before/after cells** (26 production edits, 12 test edits): verdicts and record moves equal in 38 of 38, 0 soundness misses (measured).
- **Projected onto the logged week** (computed from the log): about 16,800 s net, 6.6 % of check time, about 43 min a day.
- **One decision's wording is contradicted:** Q96's last clause ("reuses results only on an exact key"). See the notes under the matrix.

**Setup.** Scratch clones of todd at 6c6bc84e, one unmodified (`todd-base`), one with the prototype applied (`todd`). All runs in `golang:1.26-bookworm` containers with 3 CPUs, one at a time, `TODD_EXEC` empty (todd runs its tools in the container). No `php` tag: the image has no php. Nothing ran on the builder. All figures below are measured unless marked "from source", "inferred" or "computed from the log".

**Timings are not the builder's.** A wide coverage run took about 600 s here (`gain/report.txt`, c1) against about 115 s on the builder (from the issue). Unit counts carry over; seconds do not.

## The 7-day measurement

Computed from the guard's metrics log of the builder (2,908 checks, 256,063 s of check time, window 6.47 days). The log itself is not in the repo: its rows hold private paths. The scripts are in `log/`, their tables in `out/far-kinds.txt` and `out/repeat-verdicts.txt`.

- A **far check** is a production check with a coverage-map row whose units exceed the sum of its cause counts (`by_func`, `by_dir`, `by_test`, `by_unseen`, `by_decl`, `by_conv`, `whole_pkgs`) by 500 or more (`log/far.py`).
- A **stretch** is the far checks of one project between two moves of the last-green record.
- 277 far checks in 106 stretches; their far coverage-map rows sum to 36,824 s, 14.4 % of check time.

| place in the stretch | checks | far coverage-map s | share of check time |
|---|---|---|---|
| first | 106 | 13,255 | 5.2 % |
| repeat | 171 | 23,568 | 9.2 % |

The repeats by verdict and cause (`out/repeat-verdicts.txt`):

| verdict | cause | checks | s |
|---|---|---|---|
| allow | red | 97 | 13,391 |
| deny | over-implemented | 39 | 5,200 |
| allow | amber | 17 | 2,584 |
| deny | breaks-passing-test | 6 | 843 |
| allow | refactor | 5 | 652 |
| deny | amber-passes | 2 | 316 |
| deny | test-weakened | 2 | 293 |
| deny | todd-error | 3 | 292 |

So most repeats are allowed edits that do not end green (red, amber), then denials. Neither moves the record.

## The prototype

Five modes, switched by `TODD_SPIKE_R` (and `TODD_SPIKE_N` for the gate):

| mode | `TODD_SPIKE_R` | what it does |
|---|---|---|
| off | `off` | today's choice (`affectedUnits` against the last green) |
| R | empty | the choice reads the last green's map and every proven map; the smallest set wins |
| R2 | `r2` | R, and the map refresh in `runner.CoverageRun` takes a proven map if it has fewer stale units than the nearest kept map |
| r3 | `r3` | R and the refresh, both behind a gate; each proven map file is read once per process |
| r3s | `r3s` | r3, and a check whose gate stayed closed saves no proven map |

**A proven map** of a tree T holds, for every unit, its result at T, plus T's `Deps` and test packages. It is built after a complete coverage run (`choice.prove`, `patches/result_proven.go.txt`):

- the units that ran carry their own result and coverage;
- the others are carried from the map the choice was made against, relabelled to T (`covcache.Forget`, `Moved`, `Merge`): `AffectedWith` said they are unaffected;
- a failed unit stays failed in the map, so it reruns on every later check, as the last green's failed units do today (from source; measured in cells P06, P14 to P20, where a failing test is held and rerun).

**When one is saved** (from source, confirmed by the runs named):

- after the coverage run of a production edit, in both places that make one: `AfterGreen` and `stateTouching` through `coverageResultOf`;
- also when the choice is empty and no run is needed (`ran=0`, stretch check c2);
- not when the run timed out or failed: the code returns before `prove` (cells P09, P10, P25, P26, `TestSpike1633IncompleteRunProvesNothing`);
- not when the build fails before any coverage run (cells P07, P16, P19);
- not when a test asked by name did not run (`why=unrun`), nor when the Deps listing fails (`why=deps`);
- not by a test edit, and not by the before-state run. Both stay on the last green in the prototype.

Three proven maps are kept (`proven-maps.json` and `proven-<sha256 of the tree's files>.json`, `patches/covcache_proven.go.txt`), apart from the kept maps of `maps.json`.

**"Nearest" is by weight, not by files.** The choice runs `AffectedWith` against the last green's map and against each proven map, and takes the one whose set runs the fewest units (a whole package counts each of its units). Each set is sound by itself. **On a tie the last green wins** (cell P04: last green 1, proven 1, the last green is taken).

**The gate (r3).** The choice against the last green is always made first. Only if it runs more than N units (default 50) are the proven maps read. The refresh has the same gate on its stale set against the nearest kept map. Below N the check does what it does today, plus the save (r3) or nothing (r3s).

**Attribution stays on the last green.** The prototype touches only which units the coverage run is asked for and which map the refresh starts from. Verdict rules, pre-existing failures, removals and the record's moves read the last green as before (from source: the diff of `internal/result/aftergreen.go`, `result.go` and `internal/runner/run.go` in `patches/prototype.patch` is 26 added and 6 removed lines).

**Shortcuts of the prototype:**

- The proven file name hashes the tree's files only. There is no toolchain fingerprint.
- Two checks at once: the last write of the index wins.
- One extra `deps` tool run per check if the choice made none.
- A failed unit appears twice in the chosen list (the report script dedupes).
- No study of how many proven maps to keep.

## Why spike #1413 failed

- **From source:** #1413 picked the affected tests against the nearest *kept* map (`covcache.Nearest`). Kept maps carry a unit's pass or fail across `covcache.Moved` relabels and store no `Deps`, so their results are not proven for their tree (#1419).
- `TestStateAffectedReadsHeadMap` (`internal/result/result_test.go:356` at 6c6bc84e) pins exactly that: it saves by hand a kept map of the *edited* tree that holds HEAD's map content, and requires that `test_add` still runs. A kept map's results must not be trusted for its tree.
- **The proven map does not contradict it.** The choice never reads kept maps. It reads only proven maps, which are written only after a complete run, with that run's own results and the tree's Deps.
- **Measured:** the test passes unchanged in every mode (`out/suite-*.txt`).

## Results

### The stretch on todd's own tree

A clone of todd at 6c6bc84e as the project (3,959 units). `gain/steps.log` has one line per check, `gain/report.txt` the rows behind each.

- c0, a narrow edit that builds HEAD's map: 1,016 s (full map 975 s).
- c1, the wide edit, a new method `Spike1633` on `Toy` in `internal/lang/toy`: `deny untested-change`, 642 s, coverage map 600 s, 2,560 of 3,959 units (`by_dir` 1,710). A proven map of the denied tree was saved.
- Then, from the same cache snapshot for each mode: c2 the method with another value, c3 a test of the method (a test edit), c4 the method wrong, c5 the method right (green, the record moves), c6 a small edit after the green.

| check | off (today) | R | R2 | r3 (N=50) | verdict (all modes) |
|---|---|---|---|---|---|
| c2 | 617 s; map 579 s; 2,560 units | 446 s; map 402 s; 1,710 units | 63 s; no map run | 51 s; no map run | deny untested-change |
| c3 | 9 s | 24 s | 9 s | 9 s | allow amber, after amber/compile-error |
| c4 | 623 s; map 585 s; 2,561 units | 48 s; 1 unit | 57 s; 1 unit | 49 s; 1 unit | allow amber, after red |
| c5 | 654 s; map 597 s; 2,561 units | 68 s; 1 unit | 93 s; 1 unit | 72 s; 1 unit | allow red, after green |
| c6 | 44 s; 1 unit | 50 s; 1 unit | 58 s; 1 unit | 46 s; 1 unit | deny refactor-breaks-tests |
| **sum c2..c5** | **1,903 s** | **586 s** | **222 s** | **181 s** | |

- **Why R alone leaves 1,710 units at c2.** R's choice asked for 0 units (`asked=0`), but the coverage run still ran 1,710. From source: on a clean tree the before-state saves HEAD's map again as the newest kept map (`internal/runner/run.go:425-428` at 6c6bc84e); the refresh's `Nearest` then ties at one differing file and takes the newest, HEAD's, so the refresh itself reruns the `by_dir` units. R2's row at c2 shows it: `picked=proven nearest=1710 proven=[0, 1710]`.
- c3 under R (24 s against 9 s) is build-cache noise: its compile run took 21.3 s against 6.4 s.
- An r3s stretch was not run. Inferred: it equals r3, since the last-green set is above N at c2, c4 and c5.

### A narrow check, three times per mode

The same narrow production edit after the green, from the same snapshot, in turn (`gain/steps.log`, n1 to n3; ms in `gain/report.txt`):

| mode | run 1 | run 2 | run 3 | median |
|---|---|---|---|---|
| off | 45.1 s | 44.1 s | 46.5 s | 45.1 s |
| r3 | 49.0 s | 46.0 s | 46.7 s | 46.7 s |
| r3s | 49.6 s | 47.8 s | 44.3 s | 47.8 s |

All nine: `deny refactor-breaks-tests`. r3 is +1.6 s at the median, which matches its save (below) but sits inside the run-to-run range (2.4 s for off). r3s does strictly less than r3 and measured +2.7 s: the differences are noise.

R2 as first built had no gate: its narrow check c6 took 58 s against 44 s for off (one run each).

### Where the overhead goes

From the `choice`, `proven` and `refresh` rows of `gain/report.txt`, on 55 MB maps:

- **R and R2, every production check:** the choice takes 7.5 to 9.4 s with two or three proven maps. Of that, 3.2 to 3.8 s is the last-green part that exists today; reading proven maps is 1.5 to 2.4 s (0.77 s for one map); the Deps listing 0.41 to 0.44 s. Saving a proven map: 0.35 to 1.5 s.
- **R2's refresh as first built:** 4.6 to 6.5 s per `CoverageRun` call, one to four calls per check, because the runner read every proven map again. This is why c5 is 93 s under R2 against 68 s under R.
- **r3, gate open:** about 7.0 s over today (c2 7.0, c4 6.6, c5 8.5: the choice beyond its last-green part, the refresh, the save).
- **r3, gate closed:** the save only, 1.44 s (median of 1,811, 1,448, 1,440 and 1,428 ms). r3s: nothing.

Size on disk (`gain/cache-files.txt`): one proven map is 55.0 MB, a kept map of the same tree 54.2 MB, the index 0.69 MB. Three proven maps are kept.

### Full suite

`go test -json -count=1 -timeout 30m ./...`, the form CI uses (`out/suite-*.txt`, made by `suite-summary.py` from the JSON events):

| mode | exit | time | pass | fail | corpus |
|---|---|---|---|---|---|
| base (unmodified) | 0 | 351 s | 4,322 | 0 | 149/149 |
| R | 1 | 258 s | 4,319 | 9 | 149/149 |
| R2 | 1 | 267 s | 4,318 | 11 | 149/149 |
| r3, N=50 | 1 | 296 s | 4,359 | 9 | 149/149 |
| r3s, N=50 | 0 | 508 s | 4,372 | 0 | 149/149 |

The failing tests, and what they pin:

- **Under R, R2 and r3, the same nine in `internal/result`:** `TestAfterGreen` with `/affected_test_fails`, `/affected_test_passes`, `/no_affected_test`; `TestRedEditCoverageRunFallsBack` with `/a_unit_panics`; `TestRedEditGreenInOneRun`; `TestRedEditOneCoverageRun` with `/an_affected_unit_fails`. Each has the same result and cause as before; the pinned list of tool runs has one extra `deps` run, from the save (for example `runs [dirty map deps]; want runs [dirty map]`). They pin the run list, not a verdict.
- **Under R2, two more in `internal/runner`:** `TestCoverageMapCache` with `/nothing_changed`. It pins that nothing runs when nothing changed (`covmap_test.go:44: tool runs: true, want false`). From source: R2's refresh writes a metrics row of its own and calls `Standing` and `Conversions` even then. It passes under r3.
- **Under r3s: none.** A closed gate is today's path.
- The corpus (`TestCorpus/...`) passes 149 of 149 in every mode. #1413 quoted 124; the corpus has grown.

Caveat: at N=50 nearly every fixture of the suite runs with the gate closed, so the r3 and r3s suites show that a closed gate is today's behaviour. The open gate is covered by the spike tests (N=0), the matrix and the stretch. An r3 suite at N=0 was not run; the R2 suite is the nearest evidence.

### Soundness tests

In `patches/check_spike1633_test.go.txt`; they run `check.Check` in-process on toy fixtures and pass in every mode that has them (`out/matrix-dev8-run.txt`):

| test | what it showed |
|---|---|
| `TestSpike1633Q96` | Q96's counter-example: check 1 makes `Total` call `Cap` and does not end green, check 2 breaks `Cap`. Verdicts equal (`allow red`, `allow red`, `deny breaks-passing-test`). With the prototype check 2 asked `test_cap`, `test_total`, `test_big`; off asked those plus `test_other`. |
| `TestSpike1633UndoAndApply` | A denied Write of a new file, then an edit that does not contain it. The denied check left a proven map of the tree that was never written. Against it check 2 is the whole package, so the last green won and `test_mul` ran. Verdicts equal (`deny untested-change`, `allow refactor`). |
| `TestSpike1633IncompleteRunProvesNothing` | A complete run leaves a proven map; a failing coverage run (`deny todd-error`) and a failing build (`allow amber`) leave none. |
| `TestSpike1633RefreshFromProven` | Both scenarios above with the refresh reading proven maps (R2): same verdicts, same tests run. |
| `TestSpike1633Gate` | Both scenarios in r3 and r3s at N=0 (as R) and at N=50 (as off; r3s then saves no proven map). |

## The state matrix

`TestSpike1633Matrix` (`patches/check_spike1633_matrix_test.go.txt`) runs two checks per cell on a toy fixture (`calc.toy` with `K=1`, `add`, `mul`, `sub`, three tests, and a warm-up refactor that sets the last green), once in mode off and once in r3 with N=0. The fixtures have 3 to 5 units, so N=50 would never open the gate. After check 2, every unit runs on check 2's tree: a unit that fails there and that r3 neither ran nor holds as failed is a soundness miss.

The wide edit in toy is a changed line outside the functions, which reruns every unit of the package. Toy has no "new method" trigger; that one is the stretch above.

Raw rows: `out/matrix-dev8.jsonl` (76 rows: 38 cells, two modes). `out/matrix-table.md` is the table as `matrix-report.py` prints it, with the shape of both edits per cell. The table below is the same, shortened by hand.

- "picks from": the base check 2's choice took, then the weights: last green first, then the proven maps.
- "units": chosen (ran), off / r3; "pkg" is the whole package.
- "verdicts equal": then check 2's verdict, then whether the record moved after check 1 and after check 2 (the same in both modes in every cell).
- Decisions: **A** = ADR 0011 (the record moves only on an allowed green). **B** = Q88/Q98 "an amber run stores nothing" and Q96's second hole (early return). **C** = #1419 "affected tests may come from any map whose results are verified for its tree", with ADR 0007/Q64 and Q96's first hole. **D** = Q91 with #990 (test edits are apart).

| # | edit | before | after | verdict (cause) | proven map saved | check 2 picks from | units check 2: off / r3 | verdicts equal | full run agrees | decision | agrees? |
|---|---|---|---|---|---|---|---|---|---|---|---|
| P07 | production | green | amber/compile-error | allow (amber) | no: no coverage run | last green (LG 3; proven 3) | pkg (3) / pkg (3) | yes; c2 allow refactor; moved no, yes | yes | A | agrees |
| P09 | production | green | amber/timeout | deny (refactor-breaks-tests) | no: run incomplete | last green (3; 3) | pkg (3) / pkg (3) | yes; c2 allow refactor; no, yes | yes | B | agrees |
| P01 | production (wide) | green | green | allow (refactor) | yes | last green (1; 1, 3) | 1 (1) / 1 (1) | yes; c2 allow refactor; yes, yes | yes | A | agrees |
| P02 | production (narrow) | green | green | allow (refactor) | yes | last green (1; 1, 2) | 1 (1) / 1 (1) | yes; c2 allow refactor; yes, yes | yes | A | agrees |
| P03 | production (wide + unrun function; retry) | green | green | deny (untested-change) | yes | **proven** (3; 0, 3) | pkg (3) / **0 (no run)** | yes; c2 deny untested-change; no, no | yes | C | agrees, extends (note 1) |
| P04 | production (same; check 2 without check 1's edit) | green | green | deny (untested-change) | yes | last green (1; 3, 1) | 1 (ran 3) / 1 (**ran 1**) | yes; c2 allow refactor; no, yes | yes | C | agrees, extends |
| P05 | production (wide + mul broken) | green | red | deny (refactor-breaks-tests) | yes | **proven** (3; 1, 3) | pkg (3) / **1 (1)** | yes; c2 allow refactor; no, yes | yes | C | agrees, extends (note 1) |
| P06 | production (statement deleted) | green | red | allow (removal) | yes | last green (2; 2, 2) | 2 (2) / 2 (2) | yes; c2 allow red; no, no | yes (test_sub fails, held) | C | agrees |
| P08 | production (wide + mul exits) | green | red | deny (refactor-breaks-tests) | yes | **proven** (3; 1, 3) | pkg (3) / **1 (1)** | yes; c2 allow refactor; no, yes | yes | C | agrees, extends (note 1) |
| P10 | production (coverage run fails) | green | run failed | deny (todd-error) | no: run incomplete | last green (3; 3) | pkg (3) / pkg (3) | yes; c2 allow refactor; no, yes | yes | B | agrees |
| P16 | production | red | amber/compile-error | deny (breaks-build) | no: no coverage run | last green (3; 3) | pkg (4) / pkg (4) | yes; c2 allow red; no, no | yes (test_abs fails, held) | A | agrees |
| P25 | production (wide + mul sleeps) | red | amber/timeout | allow (red) | no: run incomplete | no choice | none / none | yes; c2 deny amber/timeout; no, no | yes (chosen units only) | B | agrees |
| P11 | production (narrow) | red | green | allow (red) | yes | last green (1; 1, 3) | 1 (1) / 1 (1) | yes; c2 allow refactor; yes, yes | yes | A | agrees |
| P12 | production (wide) | red | green | allow (red) | yes | last green (1; 1, 3) | 1 (1) / 1 (1) | yes; c2 allow refactor; yes, yes | yes | A | agrees |
| P13 | production (wide + asked function + unrun one; then without it) | red | green | deny (over-implemented) | yes | **proven** (3; 0, 3) | pkg (4) / **0 (no run)** | yes; c2 allow red, after green; no, yes | yes (chosen units; the last green's map is identical in both modes) | C | agrees, extends (note 1) |
| P14 | production (wide) | red | red | allow (red) | yes | **proven** (3; 2, 3) | pkg (4) / **2 (2)** | yes; c2 allow red; no, no | yes (test_abs fails, held) | C, Q134 | agrees, extends (notes 1, 2) |
| P15 | production (wide + mul broken) | red | red | deny (breaks-passing-test) | yes | **proven** (3; 2, 3) | pkg (4) / **2 (2)** | yes; c2 allow red; no, no | yes | C | agrees, extends (note 1) |
| P17 | production (wide + mul exits) | red | red | deny (breaks-passing-test) | yes | **proven** (3; 2, 3) | pkg (4) / **2 (2)** | yes; c2 allow red; no, no | yes | C | agrees, extends (note 1) |
| P18 | production (statement deleted) | red | red | allow (removal) | yes | last green (3; 3, 3) | 3 (3) / 3 (3) | yes; c2 allow red; no, no | yes | C | agrees |
| P19 | production | amber/compile-error | amber/compile-error | allow (amber) | no: no coverage run | last green (3; 3) | pkg (4) / pkg (4) | yes; c2 allow amber; no, no | yes | A | agrees |
| P26 | production (missing function, sleeping) | amber/compile-error | amber/timeout | deny (amber/timeout) | no: run incomplete | last green (3; 3) | pkg (4) / pkg (4) | yes; c2 allow amber; no, no | yes | B | agrees |
| P24 | production (no test in the tree) | amber/zero-tests | amber/zero-tests | deny (amber/zero-tests) | no: no run | no choice | none / none | yes; c2 deny amber/zero-tests; no, no | yes (chosen units only) | none | n/a |
| P21 | production (wide + missing function, right) | amber/compile-error | green | deny (amber-passes) | yes | **proven** (3; 1, 3) | pkg (4) / **1 (1)** | yes; c2 allow amber; no, no | yes | C | agrees, extends (note 1) |
| P22 | production (build fixed, narrow; #643) | amber/compile-error | green | allow (refactor) | yes | last green (1; 1, 2) | 1 (1) / 1 (1) | yes; c2 allow refactor; yes, yes | yes | A | agrees |
| P23 | production (build fixed, wide; #643) | amber/compile-error | green | allow (refactor) | yes | last green (1; 1, 3) | 1 (1) / 1 (1) | yes; c2 allow refactor; yes, yes | yes | A | agrees |
| P20 | production (wide + missing function, wrong) | amber/compile-error | red | allow (amber) | yes | **proven** (3; 2, 3) | pkg (4) / **2 (2)** | yes; c2 allow red; no, no | yes | C, Q134 | agrees, extends (notes 1, 2) |
| T02 | test (of a missing function) | green | amber/compile-error | allow (amber) | no: test edit | last green | 1 (1) / 1 (1) | yes; c2 allow amber; no, no | yes | D | agrees |
| T11 | test (sleeps past the timeout) | green | amber/timeout | deny (amber/timeout) | no: test edit | last green | 1 (1) / 1 (1) | yes; c2 allow refactor; no, yes | yes | D | agrees |
| T03 | test (passing test added) | green | green | allow (test-redundant) | no: test edit | last green | 2 (2) / 2 (2) | yes; c2 allow refactor; yes, yes | yes | D | agrees |
| T04 | test (check weakened) | green | green | deny (test-weakened) | no: test edit | last green | 1 (1) / 1 (1) | yes; c2 allow refactor; no, yes | yes | D | agrees |
| T05 | test (check turned around) | green | green | allow (refactor) | no: test edit | last green | 1 (1) / 1 (1) | yes; c2 allow refactor; yes, yes | yes | D | agrees |
| T06 | test (of an untested committed function) | green | green | allow (test-added) | no: test edit | last green | 2 (2) / 2 (2) | yes; c2 allow refactor; yes, yes | yes | D | agrees |
| T12 | test (every test deleted) | green | green | deny (test-weakened) | no: test edit | last green | 1 (1) / 1 (1) | yes; c2 allow refactor; no, yes | yes | D | agrees |
| T01 | test (failing test added) | green | red | allow (red) | no: test edit | last green | 2 (2) / 2 (2) | yes; c2 allow red; no, yes | yes | D | agrees |
| T07 | test (red test made to pass) | red | green | allow (refactor) | no: test edit | last green | 2 (2) / 2 (2) | yes; c2 allow refactor; yes, yes | yes | D | agrees |
| T08 | test (second failing test) | red | red | allow (red) | no: test edit | last green | 3 (3) / 3 (3) | yes; c2 allow red; no, no | yes | D | agrees |
| T09 | test (second failing test, after a wide production edit left a proven map) | red | red | allow (red) | no: test edit | last green (3; 3, 3) | pkg (5) / pkg (5) | yes; c2 allow red; no, no | yes | D | agrees |
| T10 | test (failing test, tree not building) | amber/compile-error | amber/compile-error | allow (amber) | no: test edit | last green | 2 (2) / 2 (2) | yes; c2 allow amber; no, no | yes | D | agrees |

**Count:** 38 cells tested (26 production, 12 test). Verdicts and record moves are equal off/r3 in 38 of 38. Soundness misses: 0. The last green's map (tree, units, failed, blocks) is identical between the modes in 38 of 38. r3 changes check 2's choice in 9 cells (P03, P05, P08, P13, P14, P15, P17, P20, P21) and the units run in one more (P04). No cell contradicts a decision outright; the wording points are below.

By a reading of `internal/judge/transition.go` at 6c6bc84e (from source) there are 31 verdict branches; the 38 cells cover 22, and 9 are not tested (listed below).

### Notes on decisions

1. **Q96, last clause: contradicted in wording.** Q96 says the sound version "reuses results only on an exact key (Q88)" and that "a files-only key would carry results across a toolchain change (Q88 rejected that)". The prototype closes both holes Q96 names:
   - First hole, a newer diff read against an older map: the choice diffs against the proven map's own tree (`TestSpike1633Q96`; cells P05, P08, P14, P15, P17).
   - Second hole, runs that return early: an incomplete run saves no proven map (cells P09, P10, P25, P26; `TestSpike1633IncompleteRunProvesNothing`).
   - The contradiction: a unit that `AffectedWith` calls unaffected keeps its pass on a different tree, and the proven map has no toolchain fingerprint. From source: this is the inference ADR 0007/Q64 already makes from the last green's map, extended to trees that are not green. Storing Q74's toolchain fingerprint with the proven map would close the toolchain part; that is not built.
2. **Q134: its premise would need amending.** "Staleness counts from the last green (ADR 0011), so after a declaration change in a widely imported package every check until green reruns the same units again" stops being true after the first complete wide check (cells P14, P20). The hint itself was not measured: the toy fixtures have fewer than 200 units (inferred).
3. **#1419 "green maps only": extended, not contradicted.** #1419's rule stays ("affected tests may come from any map whose results are verified for its tree"); proven maps of trees that are not green are added. #1419's acceptance holds: `TestStateAffectedReadsHeadMap` and the corpus pass unchanged.

### Cells where r3 changes nothing (28), and why that is expected

- The record moved to check 1's tree, so the proven map is the last green: P01, P02, P11, P12, P22, P23.
- Check 1 had no complete run, so nothing was saved: P07, P09, P10, P16, P19, P24, P25, P26.
- Check 2 has no wide part, so the last green is as near or nearer: P06, P18.
- Test edits: the prototype leaves them on the last green and saves nothing (from source): T01 to T12.

### Not reachable (from source)

- A production edit with before `zero-tests` or `timeout` never gets an after-state verdict: `transition.go:93-94` denies `amber/<cause>` (cell P24; also check 2 of P25).
- These exits end before any test run, so there is no choice and nothing is saved in either mode: `internal/check/edit.go:24` (file outside the project), `:33` and `:90` (other), `:36` and `:87` (toddignore), `:39` (code-unchanged), `:48` (unused-addition), `:51` (test-not-built); `internal/check/check.go:39` (deadline), `:72` (committed-content); `internal/check/testedit.go:26`.

### Not tested, with the reason

- **The helper edit kind (#629):** toy has no `lang.TestPackager` (`internal/check/testpackages.go:20-21`), so it cannot be built on toy.
- **Amber-before `breaks-build`, `breaks-passing-test` and `removalOnRed`:** they share `transition.go:98-102` with red-before, which is tested (P15 to P18) (from source).
- **Six test-edit branches:** breaks a passing test of another file (`transition.go:316-321`), `RemovalTests` on red and on green, `TestsBackToLastGreen` through the gate, `OwnTestsAtLastGreen`, and deny `test-passes`. By construction r3 equals off there, because test edits neither read nor save proven maps (from source); no run shows it.
- Whether T07 goes through `TestLastGreen` is inferred, not checked.
- **A Go-style panic that kills the test binary:** in toy a panic stays inside its unit and reads as a failure (P08, P17). The rule "units asked but not reported" is covered by `TestSpike1633IncompleteRunProvesNothing` instead.
- **The "new method" trigger and the fan-out across packages (Q66/Q115):** toy has neither; they were measured on todd's own tree in the stretch.

### Seen on the way (today's behaviour, the same in both modes)

- P25: a production edit on red whose after run times out is allowed as `red`. Red-before has no `noRed(after)` rule, while amber-before has one (`transition.go:115-116`). The next check is then denied `amber/timeout`. This may be an existing gap; it has nothing to do with the proven map.
- P04: off ran 3 units for a choice of 1, because the refresh compares with the kept map of the denied tree; r3 ran 1.

## Projection onto the logged week

Computed from the log, not a run: `project.py` over `far.py`'s output, result in `out/projection.txt`.

**Reach.** Of the 171 repeats (23,568 s), 1 (130 s) has no earlier complete far check in its stretch and is not reached. Of the 170 reached, 152 carry the same trigger labels as the far check before them (20,917 s) and 18 differ (2,521 s). The labels carry no names, so "same labels" is the cautious column and "all reached" the upper one.

**Model.**

- Saving per reached repeat = its far coverage-map time minus 4.06 s, the median narrow coverage row of the log (110 rows with fewer than 10 units).
- Overhead per production check with a coverage row (1,126 of 1,596): gate open 7.0 s, gate closed 1.44 s (r3) or 0 (r3s), as measured here on 3 CPUs. The gate is open when a row has more than N units.
- Gross saving: 22,749 s (all reached), 20,301 s (same labels).

| N | gate open / closed | r3 overhead s | r3 net s: all reached / same labels | % of check time | min/day |
|---|---|---|---|---|---|
| 10 | 991 / 135 | 7,131 | 15,617 / 13,169 | 6.1 / 5.1 | 40.2 / 33.9 |
| 50 | 774 / 352 | 5,925 | 16,824 / 14,376 | 6.6 / 5.6 | 43.3 / 37.0 |
| 200 | 543 / 583 | 4,641 | 18,108 / 15,660 | 7.1 / 6.1 | 46.6 / 40.3 |

At N=50, all reached:

| variant | overhead s | net s | % of check time | min/day |
|---|---|---|---|---|
| R2 as first built, +14 s on the 1,126 checks with a coverage row | 15,764 | 6,985 | 2.7 | 18.0 |
| R2 as first built, +14 s on all 1,596 production checks | 22,344 | 405 | 0.2 | 1.0 |
| r3 as measured here | 5,925 | 16,824 | 6.6 | 43.3 |
| r3, overhead scaled by 1/1.4 | 4,232 | 18,517 | 7.2 | 47.7 |
| r3, overhead scaled by 1/5.2 | 1,139 | 21,609 | 8.4 | 55.7 |
| r3s as measured here | 5,418 | 17,331 | 6.8 | 44.6 |

With "same labels", R2 as first built nets 4,537 s or -2,043 s: without the gate the fix can cost more than it saves.

**The machine factors** are derived, not measured on the builder: the wide run took 600 s here against about 115 s there (5.2); a narrow coverage row took 5.8 s here against the log's median 4.06 s (1.4). The overhead on the builder lies between the two scalings (inferred).

**Approximations.**

- "Far" is the definition above (500 units or more beyond the named causes).
- The units a row ran stand for the weight of the last-green choice in the gate; the log has no such field.
- Every rerun is priced at the narrow median, though a repeat like c2 runs no unit at all.
- The 497 gate-open checks that are not far checks (774 less 277) pay the overhead with no counted gain.
- Only coverage-map seconds count as saving.
- Production checks without a coverage row pay nothing under r3 (from source).
- min/day divides by the window, 6.47 days; `out/projection.txt` also gives it by 7.

## What a real change needs

- **`internal/covcache`:** a store for proven maps with Deps, or a "proven" mark plus Deps on the kept map of the same tree. Inferred: the second avoids a second 55 MB file per tree.
- **`internal/result`:** the gated choice against the last green and the proven maps; the save after each complete coverage run. The attribution code is untouched.
- **`internal/runner`:** the gated refresh from a proven map.
- **The run-list pins:** r3s needs none rewritten at N=50 (0 failures). If the save moves to closed-gate checks too (r3), the nine pins in `internal/result` see one more `deps` run, unless the save reuses a listing the check already makes.
- **One Deps listing per check.** A check lists Deps at up to seven call sites already (`internal/result/result.go:306` and `:323`, `internal/check/testnotbuilt.go:42`, `internal/check/testpackages.go:33`, `internal/base/mapfile.go:207`, `internal/mutation/reach.go:33`, `internal/testedit/keptin.go:43`); the choice adds its own. Sharing one would take most of the 7 s gate-open overhead away (from source and inferred).
- **r3 or r3s.** r3s leaves closed-gate checks on today's path and adds nothing to narrow checks. Its cost is gain, not soundness: a chain of narrow edits that together cross N pays one wide run it could have avoided (inferred).

## Not shown / open

- **Timings on the builder.** Every overhead is from the 3-CPU spike machine.
- **Soundness is argued and tested, not proven.** `AffectedWith` is now used between arbitrary pairs of trees, including trees of denied edits that were never written. The matrix and the soundness tests cover the shapes listed; 9 verdict branches are not tested.
- **A toolchain fingerprint** on the proven map (note 1).
- **The Q134 hint** at real sizes.
- **Before-state runs and test edits.** The prototype leaves both on the last green. A wide before-state run did not occur in the stretch, so its cost on a repeat check was not shown.
- **Two checks at once:** the last index write wins and a proven map can be lost.
- **Fewer passing entries in `State.Units`.** A check that runs fewer units reports fewer results. No reader needed them in the suite, the corpus or the spike tests; a reader outside those would.
- **How many proven maps to keep,** and the read cost as their number grows (0.77 s each at this size).
- **An r3s stretch** (inferred equal to r3) and **an r3 suite at N=0**.
- **The `php` tag and the PHP adapter.**
- **A stretch that is denied as over-implemented, or allowed amber, on todd's own tree.** The stretch here was untested-change, amber, red; the matrix has the other verdicts on toy only.
- **A Go package whose test build fails inside a coverage run.** From source: the units helper exits 1 and `CoverageRun` saves nothing.
- **Which of two causes fails `TestCoverageMapCache/nothing_changed` under R2** (the extra row or the extra `Standing`/`Conversions` runs); r3 has neither.

## Files

```
research/repeat-wide-rerun-spike/
  patches/
    prototype.patch                     the prototype as a diff against 6c6bc84e (dev.sh exports it), tests included
    apply.pl                            applies it inside the container: copies the sources below, replaces five places
    covcache_proven.go.txt              -> internal/covcache/proven.go
    result_proven.go.txt                -> internal/result/proven.go
    runner_spike1633.go.txt             -> internal/runner/spike1633.go
    check_spike1633_test.go.txt         -> internal/check/spike1633_test.go (soundness tests)
    check_spike1633_matrix_test.go.txt  -> internal/check/spike1633_matrix_test.go (the 38 cells)
    r2-asbuilt/                         the prototype as it stood when R2 was measured (no gate)
  dev.sh  full.sh  run-tests.sh         reset and patch the clone, build, run tests
  gain-lib.sh  gain-a.sh .. gain-d.sh   the stretch and the narrow checks
  gain-report.py                        steps.log and the metrics rows -> gain/report.txt
  matrix-report.py                      matrix-dev8.jsonl -> out/matrix-table.md
  suite-summary.py                      a suite's JSON events -> out/suite-<mode>.txt
  project.py  repeat-verdicts.py        the projection and the verdict table, over far.py's output
  log/
    far.py  godecl.py                   the far checks and stretches of the guard log
    kinds.py                            their trigger kinds -> out/far-kinds.txt
    gitmoves.py                         git commands that move the tree, from session transcripts (an input of far.py)
  out/
    matrix-dev8.jsonl                   the matrix run's rows
    matrix-dev8-run.txt                 that run's go test output without the rows (the spike tests' lines, PASS, ok)
    matrix-table.md                     the generated table and the shapes of the edits
    suite-base.txt suite-proto.txt suite-r2.txt suite-r3n50.txt suite-r3s50.txt
    projection.txt                      project.py's output
    far-kinds.txt  repeat-verdicts.txt  the 7-day tables
  gain/
    steps.log                           one line per check of the stretch
    report.txt                          per check: the coverage map, choice, proven and refresh rows, the tool runs
    cache-files.txt                     the map files of the project's cache dir with their sizes
```

- The `.go` sources are kept as `.go.txt` and applied in the container. The scratch clones carry the repo's `.claude/settings.json`, so an Edit or Write of a Claude Code session inside a clone runs todd's hook on it.
- `suite-proto` is mode R. The R suite and the R and off columns of the stretch ran on a state of the prototype before the refresh hook was added; that state was not kept apart. `r2-asbuilt/` is the next state, on which the R2 suite and the R2 column ran. Modes off and R do the same in both.
- Not copied: the cache snapshots and the project clone of the stretch (2 GB), `metrics-*.jsonl` and `test-*.jsonl` (the suites' raw events, 4 MB each), and the 7-day log with `far.py`'s output rows (private paths).
- `log/godecl.py` imports `golex.py` from `research/coverage-map-statement-keys-spike/layout-freq/`.

**Numbers in this note that no copied file holds:**

- The builder's figure of about 115 s for a wide coverage run, and so the machine factor 5.2: from issue #1633.
- The 7-day figures other than those in `out/far-kinds.txt`, `out/repeat-verdicts.txt` and `out/projection.txt`: none are used.
- The two test messages quoted (`runs [dirty map deps]; want runs [dirty map]` and `covmap_test.go:44: tool runs: true, want false`): from the suites' raw test events, not copied.
- The machine factor 1.4: its 5.8 s is read off the 1-unit coverage rows of `gain/report.txt` (5.7 to 6.4 s in off, R and r3); the 4.06 s is in `out/projection.txt`.
- The count of 31 verdict branches and every file:line: from reading the source at 6c6bc84e.

## How to run it again

`$S` is an empty scratch directory; it is mounted as `/s`, and every script expects that mount. `$A` is `research/repeat-wide-rerun-spike` of this repo.

```sh
git clone https://github.com/s0enke/todd $S/todd-base && git -C $S/todd-base checkout -q 6c6bc84e
git clone $S/todd-base $S/todd
cp -r $A/patches $A/*.sh $A/*.py $S/ && mkdir -p $S/out
run() { docker run --rm --cpus=3 -v $S:/s -v todd-go:/go -e GOCACHE=/go/cache -e GOTOOLCHAIN=local -e TODD_EXEC= "$@"; }
```

`dev.sh` resets `/s/todd`, applies `patches/apply.pl`, builds, and writes `/s/patches/prototype.patch` again. Never point it at a clone with work in it.

The suites (4 to 9 minutes each):

```sh
run -w /s/todd-base golang:1.26-bookworm /s/run-tests.sh todd-base base -count=1 -timeout 30m ./...
run -w /s/todd golang:1.26-bookworm /s/full.sh proto
run -e TODD_SPIKE_R=r2 -w /s/todd golang:1.26-bookworm /s/full.sh r2
run -e TODD_SPIKE_R=r3 -e TODD_SPIKE_N=50 -w /s/todd golang:1.26-bookworm /s/full.sh r3n50
run -e TODD_SPIKE_R=r3s -e TODD_SPIKE_N=50 -w /s/todd golang:1.26-bookworm /s/full.sh r3s50
python3 $A/suite-summary.py $S/out/test-r3s50.jsonl $S/out/test-r3s50.exit
```

The matrix and the soundness tests (about 7 minutes):

```sh
run -e SPIKE_MATRIX_OUT=/s/out/matrix-dev8.jsonl -w /s/todd golang:1.26-bookworm \
  /s/dev.sh dev8 -count=1 -run TestSpike1633 -v ./internal/check
python3 $A/matrix-report.py $S/out/matrix-dev8.jsonl
```

The stretch (c0 and c1 take about 28 minutes, each wide check of mode off about 10):

```sh
run -w /s/todd golang:1.26-bookworm /s/dev.sh apply        # the prototype into /s/todd
run -w /s/todd golang:1.26-bookworm /s/gain-a.sh           # c0, c1, the snapshot (deletes /s/gain first)
run -w /s/todd golang:1.26-bookworm /s/gain-b.sh r off     # c2..c6 in R and off
run -w /s/todd golang:1.26-bookworm /s/gain-c.sh r2        # R2
run -w /s golang:1.26-bookworm /s/gain-d.sh                # r3, then the narrow checks in off, r3, r3s
python3 $A/gain-report.py $S/gain
```

The R2 column was measured on `patches/r2-asbuilt/`. To repeat that state exactly, copy it over `$S/patches/` and run `dev.sh apply` before `gain-c.sh r2`, then put `patches/` back and run `dev.sh apply` again before `gain-d.sh`.

The 7-day tables, with a guard log at hand (`<out>` is a directory for `far.py`'s rows):

```sh
python3 $A/log/gitmoves.py <transcripts dir> <from, UTC ISO> <out>/gitmoves.jsonl
python3 $A/log/far.py <hook-metrics.jsonl.gz> <edits-recent.jsonl> <out>/gitmoves.jsonl <todd repo> <out>
python3 -I $A/log/kinds.py <out>/far-checks.jsonl <out>/checks-7d.jsonl
python3 $A/repeat-verdicts.py <out>
python3 $A/project.py <out>
```

`edits-recent.jsonl` is the output of `research/coverage-map-statement-keys-spike/layout-freq/extract_edits.py`, cut to the builder's rows of the window.
