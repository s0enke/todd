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
| after #799 (16 scenarios, 4 checkpoint cases on toy) ³ | 11-18 05:51 | 2,054 | 1,229 | 210 | 144 | **3,637** | 660 | 85 % |
| same day, map of the tree before #799's root edit | 11-18 05:51 | 1,334 | 657 | 345 | 166 | **2,503** | 660 | 79 % |
| **after #800 (64 scenarios, 46 checkpoint cases on toy)** ⁴ | 11-18 07:08 | **699** | **350** | 156 | 95 | **1,301** | 665 | 66 % |
| after #801 (67 scenarios on toy; the 4 red shared-helper ones wait for #784), 2 maps | 11-18 08:20–08:25 | 740–925 | 321–394 | 182–185 | 78–81 | **1,321–1,584** | – | – |
| after #803 (plumbing: 2 tests on toy, 1 moved down to golang/contract, 1 waits for #769) | 11-18 09:50 | 925 | 394 | **107** (186 before, 09:45 map) | 81 | **1,506** | 678 | 69 % |
| after #804 + #805 (the hook knows toy; 9 e2e tests on toy, 3 stay in e2e_test.go) ⁵ | 11-18 12:02 | 742 | 390 | 150 | 3 | **1,286** | 504 | 72 % |
| after #831 (#769: toy has several packages; 9 language-only scenarios on toy, embedded-copy-runs stays on Go for #791), 2 maps ⁶ | 11-19 02:08 | 581–791 | 349–389 | 31–45 | 3 | **978–1,214** | 578 | 63–68 % |
| after #834 (#814: an undefined call fails toy's build; missing-function, stub-passes, two-stubs on toy), 2 maps ⁷ | 11-19 03:31 | 589–815 | 194–215 | 25 | 3 | **818–1,058** | 584 | 58–64 % |
| after #835 (#815: toy has a panic result; clean-panic-unseen on toy), 2 maps ⁸ | 11-19 04:52 | 487–630 | 211–243 | 24 | 3 | **770–868** | 589 | 57–60 % |
| after #838 (#784: toy narrows test-file edits to the tests they reach; the 4 red shared-helper scenarios on toy), maps 07:06–07:16 ⁹ | 11-19 07:16 | 589–1,009 | 420–436 | 22 | 2 | **1,033–1,483** | 616 | 63 % |
| after #839 (#781: the 3 red build-failure scenarios on toy), map of #839's root check ¹⁰ | 11-19 08:28 | 695 | 222 | 29 | 3 | **939** | 610 | 61 % |
| same day, maps of the tree before #839's root edit (07:34, 08:24) | 11-19 07:34–08:24 | 518 | 198 | 29 | 3 | **749** | 610 | 55 % |
| after #842 (#782: toy maps else to its if; red/case-line-mutant and the new red/weaken-case-line-check on toy), maps of #842's root check ¹¹ | 11-19 09:44–09:48 | 784 | 233 | 29 | 3 | **1,049** | 608 | 63 % |
| same day, map of the tree before #842's root edit, and the last green map before it | 11-19 08:52–09:43 | 544–581 | 214–313 | 29 | 3 | **811–892** | 608 | |
| after #844 (#783: toy traces a bash child; over-implemented/tests-in-other-package on toy), map of the edited tree ¹² | 11-19 11:08 | 491 | 224 | 28 | 3 | **748** | 617 | 55 % |
| same day, maps of the tree before #844's root edit | 11-19 10:15–11:08 | 562–588 | 194–212 | 28 | 3 | **786–818** | 617 | |
| after #845 (6 more scenarios on toy: extra-branch, triangulated, equivalent-mutant, break-build-in-untested-code, skip, unskip-test), map of the edited tree ¹³ | 11-19 12:31 | 456 | 295 | 23 | 5 | **781** | 615 | 56 % |
| same day, maps of the tree before #845's root edit | 11-19 11:43–12:31 | 519–557 | 204–254 | 23 | 5 | **789–794** | 615 | |
| after #870 (B8/B9 on toy: legacy-characterise-then-extract, legacy-extract-same-text), map of the edited tree ¹⁴ | 11-20 01:33 | 254 | 203 | 32 | 3 | **491** | 698 | 41 % |
| newest map of the main worktree before it | 11-19 21:02 | 540 | 207 | 37 | 3 | **788** | 727 | 52 % |
| after #872 + #873 + #878: 3 Go scenarios split out to opt-outs (embedded-copy-runs, unformatted-file, rename-method-untested), and legacy-new-code-on-error-path moved to toy, map of the edited tree ¹⁵ | 11-20 04:00 | 225 | 163 | 32 | 4 | **424** | 680 | 38 % |
| same root, the other maps of 03:05–04:00 | 11-20 03:05–04:00 | 177–245 | 121–163 | | | **331–424** | | |
| after #790 (the shared contract rows for PHP in `internal/lang/php/contract`; root's PHP corpus, 57 units, 319 s, stays until #791) ¹⁶ | 11-23 07:02 | 197 | 126 | 59 | 3 | **704** (385 without PHP) | 527 | 57 % |
| after #791 slice A (root's catalogue-driven PHP runs deleted: 46 units; 7 PHP wiring tests, 11 units, stay) ¹⁷ | 11-23 07:40 | 197 | 126 | 59 | 3 | **452** (PHP 67) | 513 | 47 % |
| after #791 slice B (no root test runs real PHP but `TestCheckTreePicksPHP`, PHP's entry-point test) ¹⁸ | 11-23 08:31 | 134 | 120 | 22 | 3 | **291** (PHP 12) | 518 | 36 % |
| after #787's data-provider split (its PHP fixture: 3 TestContract rows; root +1 corpus-file unit) ¹⁹ | | | | | | ≈ 291 | + 3 contract rows | |
| after #935 + #936 (the `mutants` rows in the Go contract suite, #922 story 23) ²¹ | CI | | | | | – | `golang/contract` 28.7 → 27.4 s | |
| **after #791 slice C (no root test runs real Go but the hook tests; root is all toy)** ²⁰ | 11-24 21:06 | **98** | **60** | 21 | 3 | **181** | 264 | 41 % |
| same day, map of the tree before the root edit | 11-24 21:07 | 120 | 80 | 20 | 2 | **222** | 264 | 46 % |
| spec estimate, generic scenarios + checkpoints + plumbing + e2e on toy | | | | | | ~600 | + contract rows | |
| spec estimate, the 27 language-only scenarios split too | | | | | | ~100 | + contract rows | |

¹ #726 counted `TestCorpus` + `TestCorpusIntegrity` the same way.

¹⁴ The drop of 788 → 491 s (`baseline.py --root` on the PR's worktree; both maps have 193 root units) is only partly the move.
- **The move itself is ~81 s.** The two Go legacy units, 40.4 s each, are gone; their toy twins take 1–2 s.
- **The rest is load.** The 21:02 map ran while the 2 h `todd-error` check of #852 step 5 kept 6–12 full `go test ./...` runs on the guard host. The 01:33 map ran at night. The toy units' median went from 2.2 to 1.6 s, and the Go units left at root were ~40 % faster too (e.g. `legacy-new-code-on-error-path` 40.2 → 24.6 s).
- **So on a quiet map, root is about 700 s.**
- **Left on Go at root:** 11 catalogue scenarios (delivery comment on #791).
- **Chunk cost:** fixtures (yaml, no check), toy contract rows 389 s (allow refactor), and one root edit of 46.1 min (allow refactor). The root edit's pass 2 surfaced 5 mutants in #853's and #852's merged code. #871 pins them. The CI `test` job took 1m37s.

¹⁵ Read with `baseline.py --root <the fixed worktree>`: 190 root units, against 193 after #870.
- **What moved:** the three opt-outs are yaml only, with no guarded root edit. Each deletes a Go fixture whose split pins now sit in `internal/lang/golang` (embedded files listed, statement lines of unformatted files and one-line methods) and in core unit tests. The legacy scenario moved to toy with its `case`; that needed #876 (toy's case lines, #874).
- **Root fell 491 → 424 s.** The newest map of 04:00 is at 331 s, so ~100–160 s came off root, about 40 % of the 788 s busy map of 11-19.
- **Left on Go at root:** multi-file-package and case-line-tested-elsewhere (wait on #730), and change-directive (waits on #852 step 5). #791 can't delete the root's real-adapter run before those.
- **Chunk cost of #878:** contract row 288 s, root edit 46.1 min (allow refactor), no pass-2 mutants. CI `test` 1m25s. Pass 1 found no detection-map entry on the root cut, because the yaml changed P (#661).

¹⁶ Read with `baseline.py --root <the fixed worktree>`, 247 root units.
- **The PHP corpus is in the map now.** Since #892 the guard runs with `-tags=php`, so root's 57 PHP corpus units (319 s, 45 % of root) count at root. Without them root is 385 s, against 424 s after #878.
- **The contract rows themselves:** `TestContract` ran 73 rows in parallel in 9.4 s wall in the check's verdict run. The 07:02 map was written before that edit, so its per-unit time waits for the next map. Other `php/contract` tests: 35 s.
- **What #791 takes off:** the root PHP corpus, up to 319 s per run, once the contract rows stand in for it.
- **Chunk cost:** `Row.Same` in three checks (test amber 7 s, stub red 80 s, code green 154 s), contract rows 205 s (test-redundant), no pass-2 mutants.

¹⁷ Read with `baseline.py --root <the fixed worktree>`, 201 root units.
- **What went:** `TestCorpusPHPCheckpoints` (28 units, 130 s) and `TestCorpusPHPEnds` (18 units, 79 s). Their verdicts run on toy at root (45 of the 46 PHP fixture scenarios; `refactor/subtests` has its PHP result in the contract row `refactor/subtests/step1`), their test results in `TestContract`.
- **Root fell 704 → 452 s.** The 7 wiring tests left ran at 67 s in this map, against 110 s in the 07:02 one: load.
- **Chunk cost:** the deletion 20.4 min (allow refactor). Its pass 2 took 68 min of tool time on 19 mutants of `internal/lang/php/mutation.go` (lines 89 and 150–159) that the deleted tests ran and no test killed. The pins: `TestDiff` 1.8 min (test-added), two refactors 1.6 and 1.0 min that leave no equivalent mutant, no pass-2 mutants.

¹⁸ Read with `baseline.py --root <the fixed worktree>`, 196 root units.
- **What went:** the 7 PHP wiring tests at root, 11 units. Five were deleted on their twins, one moved to `php/contract` (`TestBases`), and `TestPHPSuitesFromConfig` became `TestCheckTreePicksPHP` (e2e, 3 units, 12 s) plus `php/contract` `TestSuitesRunOnlyTheirTests`.
- **Root fell 452 → 291 s.** The PHP layer went 67 → 12 s. The catalogue also ran faster in this map (197 → 134 s, the same units): load.
- **Chunk cost:** 13 checks, 30.4 min in all, the first deletion 11.6 min, every other step 0.5–2.6 min. Two red tries of new tests were redone fresh: the hook doesn't judge PHP edits, and Codeception's every-suite run needs each suite's dir. No pass-2 mutants.

¹⁹ No map holds the new rows yet.
- **What moved:** nothing left root. `over-implemented/data-provider` (languages: [php]) never ran anywhere: it had no PHP fixture and no opt-out, and TestCorpusIntegrity checks only the corpus languages. `TestCorpusNamedLanguagesHaveFixtures` now checks every language a scenario names. Its PHP fixture gives TestContract 3 rows.
- **The gate:** `todd check-tree 58be36a` allowed green in 22 s, with 2 tool runs. It ran only the new root test. The 3 contract rows read the fixture YAML at runtime, so a YAML change selects no test for them (#771). CI's `corpus-php` is their only run.
- **Chunk cost:** the red test 0.5 min (allow red), the gate 22 s.

²⁰ Read the way `baseline.py --root <the fixed worktree>` does: 182 root units, against 194 in the map of the tree before.
- **What went:** the 12 Go units left at root, 27.6 s in the map before. Two scenarios ran: `red/case-line-tested-elsewhere` and `refactor-prod/multi-file-package`, with one checkpoint case each. Their contract rows now check `mutants` (#935, #936), and the core pins are named in their split comments. The other 8 were Go opt-outs that ran only as skipped subtests. Root keeps 99 toy scenarios, their checkpoint cases, plumbing, and the e2e hook tests (`TestAdd` for Go, `TestCheckTreePicksPHP` for PHP).
- **Root fell 222 → 181 s.** That's 41 s, of which 27.6 s was the Go units; the rest is load. Against the baseline (2,059 s) it is −91 %. Against the spec estimates it is below the ~600 s for the generic scenarios on toy, and above the ~100 s for the language-only scenarios split too. The toy catalogue and checkpoint layers are what's left (158 s).
- **The #727 list:** check.go:89 now writes `os.ModePerm` (95e55ca), so there's no number left to mutate. after.go:15 is killed by plumbing (`TestProdEditWhileAmber`), which stays. units.go:191 was killed by nothing then and isn't touched.
- **Chunk cost:** one whole-file root edit, 23.8 min (allow refactor). Its pass 2 met one mutant in code this edit didn't touch, `internal/mutation/declarations.go:25` (branch/if, no test catches it).

²¹ The `internal/lang/golang/contract` package's time per CI `test` run, from go test's summary line in the job log. CI runs only on pull requests, and test-json is uploaded only since #937 (11-25), after both merges.
- **Before:** 28.7 s (5cb34f1, 11-24 09:33, before #935).
- **The PRs:** #935's own run 36.4 s (its row only), #936's 32.7 s (its row only).
- **After both:** 27.4 s (6066804, #938's run, 11-24 20:10).
- **The move cost the contract suite nothing measurable:** 27–36 s across these runs, within run-to-run noise.

¹³ The edited tree's map (12:31, 96 toy and 14 Go catalogue units, 62 toy and 7 Go checkpoint cases) sits at 781 s, about the same as the 789 s before it. The catalogue fell 557 → 456 s, but toy checkpoint cases ran at 3.9 s each against 1.9 s before. That is the same jump footnote ⁹ showed and footnote ¹⁰ traced to load, so this map ran while the root check's mutation runs shared the guard host. Per unit, the 6 moves take about 6 × (17.8 − 2.2) ≈ 94 s per run off the catalogue on a quiet map. Left on Go at root: 14 catalogue scenarios and 7 checkpoint cases, 266 s of the 781, all waiting on #786, #787 and the B7–B10 splits before #791 can delete the root's real-adapter run. Chunk cost for the bundle: 3 fixture-only moves, two toy features (each red then green, 3.8–4.8 min per step), contract rows 5.6 min, one root edit 42 min (allow refactor), no pass-2 mutants. The CI `test` job took 2m01s for #845. Guard day 11-19 so far: 77 checks, median 3.8 min, 2 pass-2 minutes.

¹² #844's root check wrote two maps at 11:08. The one with 90 toy and 20 Go catalogue units is the edited tree: 748 s. One checkpoint case moved with the scenario (57 toy, 12 Go). Go units ran at 16.0 s per catalogue scenario against 19.2 s in the map before, so this map also ran under less load. Per unit, the move saves about 14 s at root. With #844 the toy spec's moves (#781–#784) are done. Left on Go at root: 20 catalogue scenarios and 12 checkpoint cases, 411 s of the 748, which #791 takes on. Chunk cost for #783: red test 1.9 min, BASH_ENV code 5.2 min, scope test 2.8 min, contract rows 5.8 min, root edit 42.1 min (allow refactor), no pass-2 mutants. The CI `test` job took 2m10s for #844. Guard day 11-19 so far: 71 checks, median 3.3 min, 2 pass-2 minutes.

¹¹ The catalogue now holds 110 root units. #782 added one new scenario (`red/weaken-case-line-check`, [go, toy]; Go runs it in its contract package) and moved `red/case-line-mutant`, so root has 89 toy and 21 Go catalogue units. The 1,049 s map ran under load: Go units took 21.7 s per scenario and toy 3.7 s, against 14.2 s and 2.5 s in the 09:43 map of the tree before. So the root total rose while the work moved off Go. Per unit, the move saves about 12 s per Go scenario moved; the new scenario costs about 2 s on toy. Chunk cost for #782: else-mapping red and code 0.7 + 2.4 min, contract rows 6.9 min, root edit 42.5 min (allow refactor), plus one pass-2 mutant on lines.go:53 pinned by a unit test (3.7 min). The CI `test` job failed once on an unrelated runner flake (TestRunWithinTimesOut, #843) and took 2m8s on the rerun. Guard day 11-19 so far: 66 checks, median 3.2 min, 2 pass-2 minutes.

¹⁰ The 749 s maps (07:34, 08:24) settle footnote ⁹'s open check: toy checkpoint cases take 1.6 s each there, against 4.5 s in the 07:16 map. That jump was load, not #784's narrow path. The 08:28 map holds #781's 3 scenarios on toy (87 toy catalogue units, 22 Go). It sits at 939 s, above 749 s, because its Go units ran at 21.1 s per catalogue scenario against 14.0 s in the 749 s maps: the root check's mutation runs shared the guard host. Toy units ran at 2.7 s against 2.0 s for the same reason. Per unit, the move saves about 12 s per scenario (Go 14.0 s against toy 2.0 s on the quiet maps), so about 36 s per run for #781. Chunk cost for #781: contract rows 7.2 min, root edit 42.4 min (allow refactor); no production code. The CI `test` job took 2m10s for #839. Guard day 11-19 so far: 58 checks, median 3.2 min, 1 pass-2 minute.

⁹ Four maps were written by the toy checks after #838's root check: three at 1,483 s (07:06–07:13) and one at 1,033 s (07:16, last green). The spread is mostly in the Go units: Go catalogue scenarios averaged 33.2 s per unit in the 07:06 map and 16.8 s in the 07:16 one, while CI and the #838 checks shared the guard host. Toy catalogue scenarios stayed flat at 2.0–2.1 s (84 units). **Checked in ¹⁰, it was load:** the checkpoint layer doubled against #835 (211–243 → 420–436 s). Its 13 Go cases take 13–17 s each, and its 56 toy cases now take 3.8–4.5 s each. Since the toy catalogue is flat, load doesn't explain this. A likely cause is that the narrow path now runs a coverage run for toy test-file edits in checkpoint cases. Chunk cost for #784: root edit 44.2 min (allow refactor) plus 55 s of pass 2 for two mentions.go:72 mutants, later pinned by a unit test. The CI `test` job took 2m26s for #838. Guard day 11-19 so far: 56 checks, median 3.2 min, 1 pass-2 minute.

⁸ Both maps were written by #835's root check (04:52); 770 s is the lower. Chunk cost for #815: four toy red-and-code slices of 0.4–5.4 min each, contract rows 5.6 min, root edit 40.6 min (allow refactor). The CI `test` job took 2m12s for #835. Guard day 11-19 so far: 37 checks, median 3.2 min, no pass-2 minutes. Root per run is now 770–868 s against the 2,059 s baseline.

⁷ Both maps were written by #834's root check (03:31); 818 s is the lower. The two maps differ by 226 s in the catalogue layer for the same 109 units, so load still swings the root total more than 3 scenarios move it. Chunk cost for #814: toy red and code steps 0.4 + 4.2 min, contract rows 6.4 min, root edit 39.9 min (allow refactor). The CI `test` job took 2m01s for #834. Guard day 11-19 so far: 25 checks, median 3.8 min, still no pass-2 minutes.

⁶ Both maps were written by #831's root check (02:08). 978 s is the lower of the two, likely the tree after the root edit; 1,214 s matches the 01:25–01:29 maps before it. Since #816 and #821 (11-18 night) the maps hold each unit once and no deleted package, and `baseline.py` counts units as they are. Chunk cost for #769's move: toy contract rows 6.6 min, root edit 40.0 min (allow refactor; 21 mutation runs, 1,843 s of the 2,398 s), plus six toy slices of 2–10 min each. The CI `test` job took 2m13s for #831. Guard day 11-19 so far: 17 checks, median 3.8 min, no pass-2 minutes.

⁵ `baseline.py` counts e2e by file (`e2e_test.go`), so the toy e2e tests in `e2e_toy_test.go` land in "plumbing". Plumbing + e2e together: 153 s, against 188 s after #803 (09:50 map). The CI `test` job took 2m36s for #805, against 3m14s (#804). Guard cost of #805: 8 toy e2e tests added (prewarm 21.1 min, guarded 2.7 min), 9 Go e2e tests removed (prewarm 20.6 min, guarded 4.6 min). #804 (the hook knows toy, 8 guarded edits) cost about 40 min, most of it the e2e wiring test's prewarm (11.5 min).

⁴ First row where the move shows in the root total: −37 % against the baseline (2,059 s), −41 % against the same-day map before #800's root edit (2,215 s, 07:00). Per unit, unchanged: Go 13.1 s per catalogue scenario and 11.0 s per checkpoint case, toy 1.9 s and 2.1 s. Left on Go at root: 44 catalogue scenarios and 23 checkpoint cases, 829 s of the 1,301. The CI `test` job took 2m51s for #800, against 3m57s (#798) and 4m03s (#799). Chunk cost for #800, 48 scenarios in one root edit: 11.5 min (toy contract list), 40.4 min (root prewarm), 7.9 min (guarded root edit), about 60 min in all. #799 moved 2 in about 71 min, and #776 moved 9 in about 107 min. A root edit costs about the same whatever its size (mutation pass 1 dominates, 1,588–1,661 s), so bundle chunks. The prewarm's coverage map of the edited tree fell from 501 s (#799) to 210 s (#800).

³ The two 05:51 maps differ by 2 scenarios and 2 checkpoint cases on toy, yet by 1,134 s. Go units took 22.0 s (catalogue) and 18.8 s (checkpoint) on average in the after map, against 14.0 s and 9.7 s in the before map; it was built while the prewarm's mutation runs shared the guard host. Toy stays flat: 1.4–1.8 s per scenario, 2.1–3.8 s per checkpoint case. Load swings the Go units by up to 1.6×, which hides the 20 units moved so far. So compare chunks by the toy and Go means per unit, not by the root total, until most units have moved. Go's contract rows (internal/lang/golang/contract) now show as their own package: 118 s per coverage run.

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
- Until #892 the guard did not run the PHP corpus (`-tags php`), and no map before 11-22 holds it.
