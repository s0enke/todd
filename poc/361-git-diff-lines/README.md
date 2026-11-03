# mutago `--git-diff-lines` in the shadow copy (#361, #112)

Question: can todd's mutation runs use mutago's own diff mode,
`--git-diff-lines --git-diff-base=HEAD`, instead of `--match` on the
functions holding changed lines (ADR 0005)? Each objection ADR 0005 and #99
raised gets a case here.

Answer: yes. A throwaway git repo built inside the container, just before
mutago runs, holds only the HEAD versions of the cycle's changed files.
mutago then mutates the same mutants todd keeps today, on every case,
locally and on the guard host through `remote.sh`. Every ADR 0005 trap has a fix.
On the case that took 20 minutes, mutago makes 1 mutant instead of 711.

## The base repo (in the container, before mutago)

todd writes the HEAD version of each changed file to `.todd-base/<path>`
and lists the new files in `.todd-base/.new` (host git, as today: ADR 0005
stays for *which* lines changed). The mutation command starts with:

```sh
export GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null \
  GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=safe.directory GIT_CONFIG_VALUE_0="*"
git init -q
# index = HEAD versions of the changed files only, worktree = the edit
for f in .todd-base/**: git update-index --add --cacheinfo 100644 $(git hash-object -w .todd-base/$f) $f
git commit -q --allow-empty -m base
git add -N -- <new files>
rm -rf .todd-base
mutago ... --git-diff-lines --git-diff-base=HEAD ./pkg
rm -rf .git   # owned by the container user: the host could not remove it
```

Untracked files (the rest of the tree) are not in `git diff HEAD`, so only
the changed files count. Nothing is copied from the project's `.git`.

## Same mutants (`run.sh`)

Reference: todd's way, mutate the whole package and keep the mutants on
the lines `git diff -U0 HEAD` changed (new files: all lines). Candidate:
`--git-diff-lines`. Compared on (file, line, mutator, id), listing only
(`--exec=true`). Local docker and the guard host (`EXEC="$TODD_EXEC"`, rsync
without `.git`) gave the same table.

| case | what changed | ref | diff-lines | missing | extra | whole pkg |
|---|---|---|---|---|---|---|
| body | one line in a function | 5 | 5 | 0 | 0 | 26 |
| struct | a struct field + a line in another function | 4 | 4 | 0 | 0 | 26 |
| typeonly | a struct field only | 0 | 0 | 0 | 0 | 23 |
| newfile | a new file in the package (#164) | 7 | 7 | 0 | 0 | 30 |
| unformatted | an unformatted line (#99) | 5 | 5 | 0 | 0 | 27 |
| firstlines | line 2 of a file (#99: "first hunk + 3") | 7 | 7 | 0 | 0 | 23 |
| formatonly | `a - b` → `a-b` | 1 | 1 | 0 | 0 | 23 |
| deleted | a block deleted | 0 | 0 | 0 | 0 | 17 |
| twohunks | two lines in two functions | 10 | 10 | 0 | 0 | 26 |
| movedfunc | a function moved to the end | 1 | 1 | 0 | 0 | 23 |
| nested | a nested repo in the project | 5 | 5 | 0 | 0 | 26 |

- #99's failures (new files, unformatted files, lines near the top) do not
  happen with mutago v2.10.37 and `git add -N` for new files.
- `formatonly`: both ways have the mutant; todd's #271 filter (comments and
  formatting count as unchanged) keeps applying to the survivors as today.
- `typeonly`: no mutant. todd today mutates the whole package there
  (`ChangedFuncs` gives nil for a line outside any function).

## ADR 0005's objections

| objection | measured | fix |
|---|---|---|
| git's ownership check: container user ≠ owner of `/w` | local docker: uid 0 in the container, `/w` uid 1000, every git call `fatal: detected dubious ownership`, mutago exit 3. Remote Docker host: both 0 | `safe.directory=*` as env config (`GIT_CONFIG_COUNT`, command-line scope, which git honours for it) |
| `go build` stamps or fails on VCS info | with the base repo `go build` exits 0 and stamps `vcs.modified=true`; `go test` stamps nothing (mutago's per-mutant runs). It fails only when git fails (ownership, fixed above) | none needed; `-buildvcs=false` also builds |
| repo config (`diff.noprefix`) changes the diff mutago reads | a hostile global config (`noprefix`, `mnemonicPrefix`, `diff.external`, `color.ui=always`) makes `git diff` die (`external diff died`) | the base repo is fresh (no repo config); `GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null`: correct `+++ b/calc.go` with the hostile file as `/etc/gitconfig` and `~/.gitconfig` |
| `git add -N .` turns nested repos into gitlinks | the shadow copy has no `.git` anywhere; the base adds only the listed files: the index holds `calc.go` only | `add -N` the listed new files, never `.` |
| (new) remote.sh syncs without `.git` | the base repo is built inside the container, after the sync | — |
| (new) a root-owned `.git` in the shadow | the host user could not remove the shadow (`Permission denied`) | the command removes `.git` before it exits |

The git env reaches the project's tests that mutago runs. In the container
there is no global or system config to lose; `safe.directory=*` makes a
test's own git calls more permissive, not less.

## Timing (`timing.sh`, the guard host, 2026-11-03)

The case from #361: `c.outcomes = &outcomeCache{l: l, root: root}` in
`Check()` plus uncommitted struct fields in `outcomeCache`, `internal/check`.

| scope | mutants | pass 1 with tests |
|---|---|---|
| whole package (todd today, struct uncommitted) | 711 | 1111 s (694 killed, 17 skipped) |
| `--match=^(Check)$` (todd today, struct committed) | 8 | 33 s (6 killed, 2 escaped) |
| `--git-diff-lines` | 1 | 18 s (1 escaped) |

The 18 s are mostly fixed cost: `go run` of mutago and its unmutated
baseline run of the package's tests. Escaped mutants go to pass 2 (the
tests that ran their line) either way. todd keeps only the changed-line
mutants of the first two runs too; the other 710 and 7 are work it throws
away.

## Run

```sh
./run.sh [case...]                                     # local docker
COMPOSE=../../compose.yaml EXEC="$TODD_EXEC" ./run.sh   # the guard host via remote.sh
TIMED=1 ./timing.sh <repo with uncommitted changes> internal/check Check
```
