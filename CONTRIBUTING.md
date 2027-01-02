# Working on todd

todd guards its own repo: Claude may change todd's production code only while
a test fails on an assertion. Docs, config and test files are not gated.

## Setup (once)

1. Docker must work without `sudo`/`sg` in the shell that starts Claude
   (your user is in the `docker` group and you logged in again after adding it).
   Otherwise todd denies every Go edit with "test command failed … docker.sock".
2. Install the guard binary: `make install` (builds in Docker into `~/.local/bin/todd`).
3. Open the repo in Claude Code and trust it. The committed `.claude/settings.json`
   holds todd's hooks (the same as the plugin's `hooks/hooks.json`, a test keeps
   them identical). It sets
   `TODD_EXEC=docker compose -p todd-shadow run --rm -T -e GOFLAGS=-tags=php php`.
   So tests run in the compose `php` service (Go plus a pinned Codeception), with the
   `php` build tag: the guard also runs the PHP corpus (#313). It also sets
   `TODD_MUTANTS=off`: the guard of this repo runs no mutant (Q163), and the CI
   job `mutants` checks the changed production lines of a PR. No plugin install:
   hook changes apply on the next Claude start.

## Daily work

- Toolchain: `make test`, `make lint`, `make vuln`, `make check` (what CI runs).
  Everything runs through `compose.yaml`; no Go on the host needed.
- `make mutants` is CI's second net behind the guard (#1556, Q154), a job on
  every PR: mutago on the production lines the PR changes, each package
  against its own tests. It fails on a surviving mutant, on a package over 20
  minutes ("capped", not judged) and on an error of mutago. The job took 92 s
  to 429 s on six merged PRs, 60 s to 90 s of it setup.
- The guard is the todd from `main`. After each merge run `make install` again;
  `make install-if-stale` does so only when `~/.local/bin/todd.rev` isn't
  main's commit (the builder runs it at session start). It builds under the
  fixed compose project `todd-install`, so repeated installs share one network.
  Changes in your branch do not guard your own work until merged.
- Work in git worktrees; todd judges the project of the edited file, not the
  session's folder.

## Changes across files

todd judges one edit at a time, so every step must keep the tree green or move
it from red to green. Three shapes need care:

- Changing a signature used in other files (no tool adds a parameter: gopls
  only removes or moves them): widen, use, tighten. First add the parameter
  so old calls still compile (e.g. variadic, unused): a refactor. Then a red
  test calls the new form and an edit makes it pass. Last, tighten it when
  every caller uses it (gopls removes unused parameters).
- New code that needs a new import: Go rejects an unused import, so code and
  import must land in one edit (write the whole file), or the tree goes
  amber and todd denies the edit that fixes it.
- Removing a feature: one edit that only deletes whole lines, then delete the
  tests that went red. Delete what only the feature used in that same edit.
  A leftover, such as an append to a variable nothing reads any more, keeps
  a mutant that only the old tests detect. With mutants on, todd denies
  deleting them as test-weakened. The guard of this repo runs no mutant, so
  look for leftovers yourself. If the leftover shares a line with code that stays (`var
  tests, all []string`), first split it onto its own line in a refactor on
  green (#1236).

## Test kinds

Each kind pins one class of bug. The decision rows in the last column say
why.

| kind | what it pins | how it runs | where | Q |
|---|---|---|---|---|
| e2e | hook and CLI wiring | the todd binary, hook JSON in and out | `e2e*_test.go` | [Q70](docs/decisions.md) |
| plumbing | `check`'s wiring, one test per path | in-process `check.Check` on toy | `plumbing_test.go` | [Q70](docs/decisions.md) |
| scenario | verdicts of a fixed edit sequence | in-process on toy, from the catalogue | root `corpus_test.go` | [Q100](docs/decisions.md), [Q127](docs/decisions.md) |
| property | stored state against a from-scratch run, in random sequences of the catalogue's `calc` steps, checked and outside | in-process `check.Check` on toy, fixed seeds; `TODD_PROPERTY_SEEDS=<n>` plays the seeds 1 to n | `property_test.go` | [Q129](docs/decisions.md) |
| contract | the facts of a port, with the same rows for every adapter. For the Language port: the facts of each catalogue step, no verdicts (verdicts run on toy) | each adapter answers the rows with what it really uses: a language adapter with its real tools (those of toy, Go or PHP), the Git adapter with real git, the file store with a temp directory, an adapter in memory with nothing. The contract test of a language adapter imports of todd only `internal/lang`, the packages under it and `internal/fixture` (lint) | the rows: `internal/lang/langtest` (language), `internal/vcs/vcstest` (VCS), `internal/testrun/testruntest` (kept maps, coverage maps); each adapter's own tests call them | [Q100](docs/decisions.md), [Q118](docs/decisions.md), [Q128](docs/decisions.md), [Q138](docs/decisions.md) |
| integration | one driven adapter with the infrastructure that it uses, or one line of the wiring | real infrastructure: the file store on a temp directory, the Git adapter and the Bracket's store on real git in a temp repo (#1468), the plain adapter with a real run of toy; for a line of the wiring, the real chain | the package of the adapter (`internal/git`, `internal/testrun/cached`, `internal/testrun/plain`) or of the wiring (`internal/runwire`) | [Q178](docs/decisions.md) |
| unit | one package's logic | nothing real behind it: adapters in memory (`vcstest.Memory`, `testruntest.Maps`, `testruntest.KeptMaps`) and fakes; no tools | the package of the code it pins | [Q70](docs/decisions.md), [Q178](docs/decisions.md) |

Which kind pins which bug:

- A user saw a wrong verdict (a false allow, a false block, or a todd error
  that blocked a legitimate step): a catalogue scenario of the user's edit
  sequence, plus unit tests with fakes for the cause. Both fail before the
  fix. The scenario's steps also run in each adapter's contract suite; a fact
  the row doesn't compare yet gets a field first (Q127).
- An adapter gives a wrong fact (test result, mutants, reach, the build
  listing): a contract row field, plus a unit test in the adapter (Q128).
- An adapter or a line of the wiring is wrong with the real infrastructure
  behind it (a file, git, a process): an integration test in its package. If
  the port has contract rows, a fact that every adapter must give is a row.
- `check` takes a new path through the wiring: one plumbing test, then
  unit tests (CLAUDE.md, Unit tests first).
- The hook or CLI passes or prints the wrong thing (JSON shape, exec prefix,
  exit code): one e2e test per entrypoint and verdict category (Q70).
- Stored state (last green, caches) drifts from what a from-scratch run
  gives: the property test. The failing seed's story becomes a scenario
  (Q127).
- Everything else: a unit test (CLAUDE.md, Unit tests first).

## When todd blocks you

- First check the reason: it says what todd saw (no failing test, amber cause,
  test command failed with stderr).
- If the block is wrong (a legitimate TDD step was denied), file an issue with
  the label `false-block`: the edit (tool + file), the tree state, todd's
  reason, and why it is wrong.
- To keep working: put `"disableAllHooks": true` in your (gitignored)
  `.claude/settings.local.json` and restart Claude; remove it once fixed.

## Known caveats

- When todd's watchdog kills a hung `docker compose run`, the container may keep
  running. Remove it with `docker compose down` or `docker ps` + `docker rm -f`.
- Bash writes (`sed`, `echo >`) are not gated yet (planned: bypass detection).
- Do not also install the todd plugin for this repo: the hooks would run twice.
  Do not load it from the repo you edit (`claude --plugin-dir .`) either: Claude
  Code then treats every repo file as a protected plugin file and refuses edits.
