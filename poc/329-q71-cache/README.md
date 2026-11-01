# PoC #329: a mutation outcome cache that survives kills, and its key

Found on #224 (2026-11-01): a one-line test edit on a red tree ran Q71's
mutant check for a test that covers ~170 blocks (`internal/check`,
`covcache`, the Go adapter) and hit the 30-minute hook timeout twice. Each
retry redid every run, because nothing is saved before the check ends.

Runs: 2026-11-01, through `TODD_EXEC` on the shared host (12 cores),
Go 1.26 image. Its own module; the sources are kept as `.txt` (`build.sh` builds
them in /tmp): Go files in a nested module make todd take their dirs for its
own packages, and the tree goes amber.

## 1. A store that grows while the runs go on (`store/`, `run-store.sh`)

One JSON line per outcome, appended with one write (`O_APPEND`); load skips
lines that don't parse.

| scenario | result |
|---|---|
| 120 runs of 100 ms, 12 at a time, SIGKILL after 0.5 s | 48 records kept |
| the same check again | ran 72, reused 48 |
| once more | ran 0, reused 120 |
| torn last line, then 30 new mutants | 1 line lost, 150 records |
| two processes at once, 500 each | 1000 lines, 0 broken |

Works, but hand-rolled: no pruning, one growing file.

## 2. Which key keeps outcomes across commits? (`replay/`, `run-replay.sh`)

Last 31 first-parent commits of main (0b7cf21 .. 7ff947d), per package with
tests:

- **tree**: hash of every file the shadow copy holds
- **closure**: the files the package's test binary can see: every module
  package it links (`go list -deps -test`, structured output), their files
  (test files only of the package itself) and `testdata/`, plus
  `go.mod`/`go.sum`

| key | kept across a commit |
|---|---|
| tree | 0 of 30 |
| closure | 166 of 234 package×commit pairs (71%) |

Lost most: the root package (21 of 30 commits) and `internal/check` (13):
the expensive ones, as in [mutation-cache-poc.md](../../research/mutation-cache-poc.md)
(hubs). Docs-only commits keep every closure key.

Not modelled: binaries a test builds and runs (`go run ./cmd/x`) are not
linked into its binary, so the closure misses them; their packages would
come from the coverage map (GOCOVERDIR), as Q68's PoC did.

The shadow copy holds ignored files too (it skips only `.git`): in this
checkout 14,781 of 16,011 files were ignored PoC dependencies
(`node_modules`, `.venv`). Removing them cut one `remote.sh` round trip
from 5.6 s to 1.25 s. A `git write-tree` key (research/test-result-cache.md)
would miss changes to ignored files; `covcache.Scan` already hashes them all.

## 3. `github.com/rogpeppe/go-internal/cache` as the store (`gocache/`)

An exported copy of Go's build cache (`cmd/go/internal/cache`), v1.16.0,
BSD-3 (the Go Authors). `PutBytes`/`GetBytes` by a 32-byte action id, one
file per entry, `Trim` prunes by age.

| scenario | result |
|---|---|
| 120 runs, SIGKILL after 0.5 s; again; once more | ran 72 / reused 48; ran 0 / reused 120 |
| two processes at once, 500 each; then a third | no error; third reused 500 |
| two-phase lookup: A cold, A, unrelated files changed, an input changed (B), back to A, B | miss, hit, hit, miss, hit, hit |
| an entry's data cut short | miss (`bad checksum`), never wrong data |

The two-phase lookup is Go's test cache (testID → test log → inputs) and
BuildXL's (weak fingerprint → pathset → strong fingerprint): phase 1 maps
the unit and its own source to the inputs it had last time, phase 2 keys
the outcome by those inputs' hashes now. Several versions live side by
side, so A → B → A costs B's misses once.

Cost: todd's second dependency (today only `yaml.v3`), and v1.16.0 needs
`go 1.25` (todd says 1.24).

## What this means for todd

- The store: `go-internal/cache` fits (kill-safe, multi-process, pruning,
  several versions) and replaces a hand-rolled one.
- Generic in todd, the adapter as today: the key's inputs come from
  `ParseDeps` (packages), `ParseUnits` (`Packages`: dirs) and `Classify`.
  No new adapter method; an adapter without a dependency graph keys by the
  whole tree (right, rarely hit).
- Coverage map (#325) and mutation outcomes (#329) can share the store with
  different phase-1 inputs: what the unit ran (coverage) vs the packages its
  binary links (mutation, since a mutant can reach code the plain run never
  ran: Q68's scenario 11).
- Not measured yet: how the 30 minutes split between coverage maps and
  mutant runs. That decides which cache comes first.
