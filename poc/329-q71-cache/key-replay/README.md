# PoC #329 Q2: which key would have hit on real edits?

The question from #329's grill: does a key that survives a commit (package closure) win over the exact whole-tree key on real todd edits, and is it ever wrong? Fed by [research/mutation-cache-key.md](../../../research/mutation-cache-key.md): a closure key misses binaries a test builds and runs, so a third key adds the closures of packages a unit ran only through a child, and a fourth is your fallback (#341): no reuse when a run reaches a child.

Runs: 2026-11-02, todd at b840246 with a logging patch, through `TODD_EXEC` on the shared host (12 cores), deadline lifted, `TODD_TEST_TIMEOUT=15m`.

## Method

- `poc_log.go.txt` + `check.go.diff.txt`: at the point where a mutant runs against a list of units (Q71's before/after runs in `caught`, pass 2's `Alone`/`Rest` in `survivingAllTests`), one JSON line per run (`runs.jsonl`):
  - the whole-tree key: every file of the shadow copy with the mutant in place, plus the units;
  - the closure key: the files of each unit's test binary closure, from `go list -deps -test` (structured output), testdata and embeds, plus go.mod/go.sum and the units;
  - the outcome and the time taken.
- `replay.sh.txt`: replays the commits of PRs #336–#339 (11 commits, 24 checks). For each commit, its test files go first, then the rest, each as `todd check <root> <file> < content`. The file is written whatever the verdict. Verdicts are in `verdicts.jsonl`.
- `analyse.py.txt` (logged keys) and `children.py.txt` (keys recomputed offline from git, with the mutant's identity in every key):
  - `k1` whole tree
  - `k2` closure
  - `k3` closure plus children (closures of the packages a unit ran outside its own binary, from the coverage map)
  - `k2f` closure, with no reuse for a run that reaches a child

## Results

535 mutant runs, 265 run-minutes:

| check | runs | run-min |
|---|---|---|
| fd1b322 test edit (`covmap_test.go`, the #224 case) | 471 | 52.3 |
| fd1b322 `units/main.go` (pass 2, all tests: the map could not answer) | 15 | 200.0 |
| 050f89f test edit (`units/main_test.go`) | 46 | 4.2 |
| 050f89f `units/main.go` | 2 | 8.1 |
| 2abe547 `check.go` | 1 | 0.5 |

Outcomes: 148 caught, 279 not caught, 94 amber (the mutant doesn't compile), 14 timeouts.

| key | hits across checks | wrong | run-min saved |
|---|---|---|---|
| k1 whole tree | 0 | 0 | 0 |
| k2 closure | 0 | 0 | 0 |
| k3 closure + children | 0 | 0 | 0 |
| k2f closure, a child means a full run | 0 | 0 | 0 |

- **No mutant ran against the same units in two checks.** That holds by mutago's ID, and also by file, line, mutator and units. On these edits no key could reuse anything across edits. Every check mutated other code or met other tests.
- **Within one check, 19 runs (4%, 2.2 min) repeated a mutated tree exactly**: two mutago mutants with different IDs but the same resulting code. A key on the mutated content dedupes them for free.
- **Children:** only 1 of 427 cacheable runs had units that ran code outside their own test binary. The fallback costs almost nothing here.
- **A PoC flaw, not a finding.** The logged closure key shows 35 hits and 3 wrong reuses. All of them are pass 2 runs with `Rest == nil`, which means "all tests" (`covcache.Plan`). The patch gave those runs an empty closure, so unrelated mutants collided. The `children.py` recount leaves them out.
- **Where the time went:** 75% of the run-minutes are 15 pass-2 runs of *all* tests (12 hit the 15-minute timeout). The coverage map couldn't answer after an edit to the units helper itself, so pass 2 fell back to the whole suite. Neither a cache nor its key helps there.

## What this means for #329

- **The key decides little about hits on real edits.** On the replayed edits, cross-edit reuse is 0 under every key. The cache's value is what #329 opened with: a killed or retried check resumes from what finished. For that, the whole-tree key is exact and enough.
- **A key on the mutated content** (which is what the whole tree gives) also dedupes mutants that produce identical code within one check.
- **Your fallback (#341) is cheap:** 1 run in 427 reached a child.
- **The open costs are elsewhere:** the Q71 before-run of a widely covered test (471 runs here), and pass 2 falling back to all tests when the map can't answer. They belong to #325 (coverage cache) and the pass 2 plan, not to the key.

## Caveats

- Four PRs, one day, one developer, mostly one package (`internal/check` and the units helper). A longer session that goes back and forth over the same code would show more repeats.
- Each commit is applied as its final file contents, not as the edits actually made, so some verdicts differ from the real history (`amber-passes`, `over-implemented` denies).
- `k3` takes child packages from each root's final coverage map, not from the map at the time of the run.
- No kill or retry was replayed. That case is covered by the store PoC ([../README.md](../README.md), §1 and §3).
