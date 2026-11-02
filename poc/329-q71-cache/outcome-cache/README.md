# PoC #329 Q4: the outcome cache inside a real `todd check`

The question: does the cache decided in #329's grill (Q1–Q4) hold inside real checks? That means resume after a kill, two checks at once, and the same verdict as without it. Runs: 2026-11-02, todd at e9760b1 plus the patch, through `TODD_EXEC` on the shared host (12 cores), `TODD_TEST_TIMEOUT=15m`, deadline 4h.

## What the patch does (`poc_cache.go.txt`, `patch.diff.txt`)

- **Store:** `github.com/rogpeppe/go-internal/cache` v1.16.0 (go.mod 1.24 → 1.25).
- **Key:** project root + every file of the run's tree (root, the check's files, the mutant in place; `.git` left out, as the shadow copy) + the adapter's env fingerprint + exec prefix + env + the command with the timeout value left out.
- **Stored:** caught, not caught and amber; never a timeout or a problem. Each entry is put right after its run.
- **Runs:** Q71's before and after runs and pass 2's Alone/Rest per mutant (`unitsResult` → `pocUnitsResult`), and every mutago call (`mutantSet`: pass 1 and the mutant listing). How and when mutago is called doesn't change.
- **Adapter independence:** the cache code knows no language. It asks the adapter for `EnvCommand()` (Go: `go version && go env -json -changed`).

`run.sh.txt`: two checks from the key-replay ([../key-replay](../key-replay)). Each starts without the coverage map and killers (`~/.cache/todd/<root>` removed). Each goes through six scenarios: cold, warm, SIGKILL at half the cold time and then resume, two at once on a fresh cache, then one more.

- **C1:** `fd1b322` `covmap_test.go`, a test edit: 471 Q71 runs.
- **C2:** `050f89f` `units/main.go`, a production edit: 1 mutago call and 2 pass 2 runs of all tests.

## Results (`results.txt`, `log.jsonl`)

| run | verdict | wall | lookups hit / miss | run-min of misses |
|---|---|---|---|---|
| C1 cold | allow red | 627 s | 16 / 458 | 63.2 |
| C1 warm | allow red | 263 s | 471 / 3 | 0.6 |
| C1 killed at 313 s | — | — | 10 / 258 | 27.9 |
| C1 resumed | allow red | 370 s | 273 / 201 | 29.5 |
| C1 two at once | allow red, allow red | 1276 s, 1254 s | 203 / 275, 191 / 285 | 73.8, 71.9 |
| C1 after both | allow red | 211 s | 471 / 3 | 0.6 |
| C2 cold | deny over-implemented | 492 s | 0 / 3 | 7.2 |
| C2 warm | deny over-implemented | 278 s | 3 / 0 | 0 |
| C2 killed at 246 s, resumed | deny over-implemented | 510 s | 0 / 3 | 7.3 |
| C2 two at once | **deny over-implemented, allow red** | 916 s, 939 s | 0 / 3, 1 / 2 | 12.2, 12.2 |
| C2 after both | **allow red** | 273 s | 3 / 0 | 0 |

- **Resume works.** C1 killed at 313 s, then resumed in 370 s: 683 s in all against 627 s for one cold run. Without the cache the resume starts over.
- **Two at once share as they go.** Each C1 check reused about 200 outcomes the other had just stored. There were no store errors and no torn entries. C1 after both: the same outcomes as warm.
- **Within one check the key dedupes for free:** 16 hits in C1 cold (mutants whose code is identical; the key-replay counted 19).
- **The cache kept a result that failed under load.** With two C2 checks at once, the all-tests pass 2 runs took 360 s instead of 212 s. `TestRefactorMutationOverrun` (1 of 486) failed in three of four runs, so the mutant counted as caught (#301: root tests fail under parallel load). The second check overwrote the first's correct `not caught`. The run after both read `caught` for both mutants and allowed an over-implementation that cold, warm and resume all denied. Without the cache the wrong allow happens once, in the loaded run. With it, the wrong allow repeats until the tree changes.
- **The C2 kill came too early:** at 246 s, before pass 1 started (about 270 s), so nothing was stored yet and resume equals cold.

## Found while building it

1. **The command can't go into the key as is.** Q71 sets the timeout from a timing run (`caught`, 2 × baseline + 10 s), so the command differs every check and Q71 would never hit. The timeout value is left out, which is safe since a timeout is never stored.
2. **The full `go env -json` is not stable.** `GOGCCFLAGS` holds a new temp dir each call (`-ffile-prefix-map=/tmp/go-buildNNN`). `go env -json -changed` plus `go version` is stable and still shows a changed setting (tried with `GOFLAGS`).
3. **The same mutago call can have a different command.** The functions passed to mutago come out of a Go map (`cycle/scope.go`), so their order varies. 1 of 3 listing calls missed on every warm run. Fix: sort them.
4. **mutago's report can't tell a timeout from a kill.** `stats` holds `totalMutantsCount, killedCount, notCoveredCount, escapedCount, errorCount, skippedCount`; todd's comment says mutago counts a timed out mutant as killed. A stored pass 1 report can therefore hold a timeout, against Q3.
5. **A listing adapter wraps the Go adapter** (`listing{l}`), so an interface check on it must unwrap it first.

## Open for the grill

- A result that failed under load is stored as `caught` (above).
- Pass 1 entries may hold a mutago timeout (4).
- `killers.json` (Q68) is still written once at the end of pass 2.
