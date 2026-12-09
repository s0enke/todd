# Pass one over todd's packages: wrapper path against the helper (#1093)

Before the helper became pass one's default (Q114, rollout), the same pass one ran over todd's own packages once on each path and the survivor sets were compared. The harness is in `pass-one-comparison/` (`run.sh`, `compare.sh`, the driver).

**Result (measured, 9abfe22, cold caches):** both sides ran all 30 packages without a problem. 29 of 30 packages had equal survivors. The one difference is explained by #1188 and fixed in #1203 (below). The helper took 4174 s against 5074 s on the wrapper path, 18 % less.

## Conditions

- Each side ran in a fresh container with an init (`init: true`), and the driver unset `CMP_*` (#1180).
- A first run was void. `go test` ran as PID 1 and reaped no orphans, so each tool run's watchdog subshell stayed behind as a zombie. After about 2.5 h the container held 127,731 tasks against the Docker VM's threads-max of 128,559, and every fork in the VM failed. Mutating `internal/mutation` also ran the driver again from inside its tests, because `CMP_*` was inherited, and the nested run overwrote results.
- `internal/lang/golang/contract` stays out on both sides: mutago cannot list it (exit 3).

## Wall time

| | wrapper | helper |
|---|---|---|
| all 30 packages | 5074 s | 4174 s |
| packages with problems | 0 | 0 |

Per package, the largest savings (wrapper → helper):

| package | wrapper | helper |
|---|---|---|
| internal/mutation | 450 s | 217 s |
| internal/runner | 650 s | 442 s |
| internal/refactor | 104 s | 59 s |
| internal/covcache | 72 s | 32 s |
| internal/lang/toy | 194 s | 146 s |
| cmd/todd | 143 s | 126 s |

The biggest package barely moves: `internal/lang/golang` took 2067 s against 1997 s. It has 870 mutants, and 267 of them fell back to their own build.

## Helper stats

- `wholeFallback`: never.
- `typeCheckRemoved`: 6, all in `internal/lang/golang/passone`.
- `ownBuilds`: from 2 (`internal/toddignore`) to 267 (`internal/lang/golang`).

## The one difference (#1188)

`internal/mutation/selection.go:90 expression/remove` (7a78f12e) survived on the helper side only. The mutant removes `!ran`, which leaves `ran` declared and not used. On the wrapper path its own build fails and mutago skips it. In the helper's switched source the original branch still reads `ran`, so the type check passed and the one build ran the mutant, which no test detects. #1188 (PR #1203, merged before the flip) adds a second type check: each kept mutant in its own files, unswitched. A mutant that does not compile there is taken out as on the wrapper path. The comparison ran before that fix and was not rerun. The fix is pinned by a unit test with 7a78f12e's shape (`TestTypeCheckRemovesWhatBreaksAlone`).
