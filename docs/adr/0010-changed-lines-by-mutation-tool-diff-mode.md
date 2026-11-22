# The mutation tool mutates only the cycle's changed lines, against a base repo built in the container

Supersedes [0005](0005-cycle-lines-from-host-git.md) for which code the mutation tool mutates.

The mutant gates that judge the cycle's changed lines (over-implemented, and green production edits judged the same way) used to mutate every function holding a changed line, with `--match`, and keep the mutants on changed lines. A changed line outside any function (a struct field, an import) or a new file named no function, which meant the whole package. On todd itself (2026-11-03, #361) an uncommitted struct-field change made a one-line edit in `Check()` mutate all of `internal/check`: 711 mutants, 1111 s, past the guard's deadline. Now mutago's own diff mode, `--git-diff-lines --git-diff-base=HEAD`, mutates only the changed lines: 1 mutant, 18 s on the same change. mutago reads the diff from a throwaway git repo that the mutation command builds inside the container, right before mutago, in the shadow copy: its commit holds only the HEAD versions of the cycle's changed production files, new files are added with `git add -N`, and the command removes `.git` before it exits. todd still finds the changed lines with git on the host (0005) and keeps only the survivors on them (#271: comments and formatting count as unchanged).

The traps 0005 measured with a copy of the project's `.git` do not apply to this repo (`poc/361-git-diff-lines`, 11 cases, the same mutants as todd kept before, locally and on a remote arm64 Docker host): git's ownership check passes with `safe.directory=*` as env config; `GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null` and a fresh repo leave no config that changes the diff; only the listed new files are added, so no nested repo becomes a gitlink; `go build` builds and `go test` stamps nothing. #99's 0-mutant cases (new files, single-file targets, unformatted files, lines near the top) do not happen with mutago v2.10.37, package dirs as targets and `git add -N`.

## Considered Options

- **Keep `--match` and stop type and import lines from naming the whole package** (#361's first plan): a Go AST rule per declaration kind; a `var` or `const` line and a new file (#164) still mutate the whole package, and every mutant of a changed function is still made and thrown away.
- **Copy the project's `.git` into the shadow copy** (0005's option): the traps above, and `remote.sh` syncs without `.git`.
- **One mutation run for all changed packages**: possible now, not needed for the measured cost; one run per package stays.

## Consequences

- Only for the changed-lines gates and Go. Where todd mutates code a test ran rather than changed lines, `--match` stays: production refactors (`covered`), Q71's mutant list. PHP keeps its path; Infection has the same flags.
- The git env (`safe.directory=*`, no system or global config) reaches the tests mutago runs. In the container there is no global or system config to lose.
- When mutago is killed at `TODD_MUTATION_TIMEOUT`, the container-owned `.git` stays in a local-docker shadow copy, which the host user cannot remove.
- Both ways still read git's diff text, now mutago instead of todd's hunk headers: no change on the deterministic-sources rule.
