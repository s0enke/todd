# Corpus move: performance table (#773)

Rerun for each chunk: `python3 baseline.py --from <day> --to <day>` (from `research/corpus-move-perf`).

## Root per run (s, guard host, sum of unit `Elapsed` in the guard's newest map)

| row | map | catalogue | checkpoint | plumbing | e2e | **root** | other pkgs | root share |
|---|---|--:|--:|--:|--:|--:|--:|--:|
| #726 (before) | 11-17 00:16 | 1,392 ¹ | 691 | 225 | 119 | **2,427** | – | – |
| **baseline (#773)** | 11-17 18:35 | **1,305** | **654** | **44** | **56** | **2,059** | 508 | 80 % |
| spread of the root's 4 kept maps on 11-17 | 15:40–18:35 | 1,305–1,659 | 654–862 | 40–59 | 56–78 | 2,059–2,583 | 440–508 | |
| after #795 + #796 (5 scenarios, 2 checkpoint cases on toy) | 11-18 03:33 | 1,451 | 731 | 192 | 93 | **2,467** | 561 | 81 % |
| after #797 + #798 (14 scenarios, 2 checkpoint cases on toy; Go contract rows in their own package) ² | 11-18 04:33 | 1,523 | 900 | 210 | 109 | **2,743** | 543 | 83 % |
| spec estimate, generic scenarios + checkpoints + plumbing + e2e on toy | | | | | | ~600 | + contract rows | |
| spec estimate, the 27 language-only scenarios split too | | | | | | ~100 | + contract rows | |

¹ #726 counted `TestCorpus` + `TestCorpusIntegrity` the same way.

² Since 11-18 the maps hold 166 root units (and 20 in other packages) twice, from two runs with slightly different `Elapsed`. A raw sum gave 5,178 s. `baseline.py` now counts each unit once, at the mean of its entries. The 03:33 row may include some double entries; its map is no longer kept. The root total sits above the 11-17 spread because Go units ran slower here (mean 16.0 s against 14.0 s), likely load: #798's CI and the prewarms shared the guard host. Toy units: 14 at a mean of 1.3 s. #798's own gain is in the Go adapter package: its tests take 18 s per coverage run, against 33 s before, and its mutation pass 1 finished in 386 s (the delete check), where it had passed the 25-min limit with the contract rows inside.

### Per scenario on the guard host (map of 11-18 03:33, each unit alone, with coverage)

| unit | n | mean s |
|---|--:|--:|
| catalogue scenario, Go | 103 | 14.0 |
| catalogue scenario, toy | 5 | 2.6 (1.4–3.9) |
| checkpoint case, Go | 67 | 10.8 |
| checkpoint case, toy | 2 | 2.4 |

Toy is ~5× faster per unit on the guard host, not the 24–38× of the local spike: the map runs each unit alone, and every root `go test` call pays `TestMain`'s `go build ./cmd/todd` (~1.5–2 s). The root total is inside the maps' daily spread (2,059–2,683 s), so 7 units don't show yet. Chunk cost: #796 (4 scenarios, check-tree) 90 min; #776 (9 scenarios, per edit) 53 min guarded + 54 min prewarm, both inflated by Go contract rows inside the golang package (moved out next).

## Guard minutes per day, 2026-11-11 to 11-17 (tool-run minutes, parallel runs summed; mean per day)

| kind | catalogue | checkpoint | plumbing | e2e | **root** | other pkgs | all |
|---|--:|--:|--:|--:|--:|--:|--:|
| verdict (batched units run) | 65 | 30 | 25 | 12 | **133** | 22 | 155 |
| coverage run | 58 | 29 | 25 | 13 | **125** | 24 | 149 |
| pass 1 (mutago, diff and named-test modes) | 0 | 0 | 0 | 0 | **0** | 210 | 210 |
| pass 2 (`-failfast` units runs) | 205 | 91 | 77 | 150 | **522** | 200 | 722 |
| dirty + full `go test ./...` | 9 | 5 | 5 | 4 | **22** | 33 | 56 |
| other (`go list`, `go version`) | | | | | – | – | 12 |
| **all** | **337** | **155** | **132** | **179** | **802** | **489** | **1,304** |

Checks: 145 per day, median 2.0 min (todd-error left out), 653 check wall-minutes per day. Measured root `package time` (pass 2 + verdict only): 180 min/day.

Per day (all kinds, tool-run min / root est.): 11-11 733/438, 11-12 2,923/2,032, 11-13 1,321/877, 11-14 1,334/935, 11-15 1,116/598, 11-16 1,115/447, 11-17 587/289. Pass 2 alone swings from 2,280 (11-12) to 16 (11-17).

## Method and caveats

- **Root per run** = sum of unit `Elapsed` for package `github.com/s0enke/todd` in `maps.json[0]` of the todd root's cache dir (what `covcache.Load` reads). Layer by the test's file in today's root `*_test.go` files: `TestCorpus*` = catalogue, `TestCheckpointCorpus*` = checkpoint, `e2e_test.go` = e2e, every other root file = plumbing. The maps vary by up to 1.25× within one day (2,059–2,583 s), so compare chunks on several maps, not one. Most of #726's plumbing and e2e have since moved into packages; that is why root is 2,059 now, not 2,427.
- **Guard minutes** = the #726 split, unchanged: `tool run` rows classified by argv, verdict and pass-2 while-loops split by matching each `-run` pattern against the newest map older than the row, coverage and full runs split by the whole map, dirty runs by their `-run` names. Pass 1 (mutago) never targets root (no production code there), so it is all "other". Root names that have since left root are mapped by `git show` of main's root test files back to a week before the window. No root time was left unassigned.
- These are **estimates** of where tool time went, summed over parallel runs (so above wall time). The `-failfast` stops, parallel subtests, build time and incremental coverage runs (which units ran is unknown) all blur the split. The measured root `package time` covers only the root binary running in pass 2 and verdict runs.
- **The work mix drives the day totals.** Pass 2 runs only when pass-1 mutants survive (8 on 11-17 against 200 on 11-12), so compare chunks over a window of similar edits, or per check, not on one day.
- The PHP corpus (`-tags php`) is not run by the guard and is not in any map.
