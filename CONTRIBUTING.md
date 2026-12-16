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
   `php` build tag: the guard also runs the PHP corpus (#313). No plugin install:
   hook changes apply on the next Claude start.

## Daily work

- Toolchain: `make test`, `make lint`, `make vuln`, `make check` (what CI runs).
  Everything runs through `compose.yaml`; no Go on the host needed.
- The guard is the todd from `main`. After each merge run `make install` again.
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
  a mutant that only the old tests detect, and todd denies deleting them as
  test-weakened. If the leftover shares a line with code that stays (`var
  tests, all []string`), first split it onto its own line in a refactor on
  green (#1236).

## When todd blocks you

- First check the reason: it says what todd saw (no failing test, amber cause,
  test command failed with stderr).
- If the block is wrong (a legitimate TDD step was denied), file an issue with
  the label `false-block`: the edit (tool + file), the tree state, todd's
  reason, and why it is wrong.
- Fixing a verdict bug a user saw (Q127): first a red catalogue scenario of
  the user's edit sequence (toy fixture); when the path reads a Go-adapter
  fact (coverage, listing, test ids, deletion tokens, mutants), also a red
  in-process `check.Check(golang.Go{}, …)` contract test at the faulty step,
  from a prepared state. Both fail before the fix.
- To keep working: put `"disableAllHooks": true` in your (gitignored)
  `.claude/settings.local.json` and restart Claude; remove it once fixed.

## Known caveats

- When todd's watchdog kills a hung `docker compose run`, the container may keep
  running. Remove it with `docker compose down` or `docker ps` + `docker rm -f`.
- Bash writes (`sed`, `echo >`) are not gated yet (planned: bypass detection).
- Do not also install the todd plugin for this repo: the hooks would run twice.
  Do not load it from the repo you edit (`claude --plugin-dir .`) either: Claude
  Code then treats every repo file as a protected plugin file and refuses edits.
