# Working on todd

todd guards its own repo: Claude may change todd's production code only while
a test fails on an assertion. Docs, config and test files are not gated.

## Setup (once)

1. Docker must work without `sudo`/`sg` in the shell that starts Claude
   (your user is in the `docker` group and you logged in again after adding it).
   Otherwise todd denies every Go edit with "test command failed … docker.sock".
2. Install the guard binary: `make install` (builds in Docker into `~/.local/bin/todd`).
3. Open the repo in Claude Code and trust it. The committed `.claude/settings.json`
   adds the todd marketplace, enables `todd@todd` and sets
   `TODD_EXEC=docker compose run --rm -T go`, so tests run in the compose `go` service.

## Daily work

- Toolchain: `make test`, `make lint`, `make vuln`, `make check` (what CI runs).
  Everything runs through `compose.yaml`; no Go on the host needed.
- The guard is the todd from `main`. After each merge run `make install` again.
  Changes in your branch do not guard your own work until merged.
- Work in git worktrees; todd judges the project of the edited file, not the
  session's folder.

## When todd blocks you

- First check the reason: it says what todd saw (no failing test, amber cause,
  test command failed with stderr).
- If the block is wrong (a legitimate TDD step was denied), file an issue with
  the label `false-block`: the edit (tool + file), the tree state, todd's
  reason, and why it is wrong.
- To keep working: `/plugin disable todd@todd`, then `/plugin enable todd@todd`
  once fixed.

## Known caveats

- When todd's watchdog kills a hung `docker compose run`, the container may keep
  running. Remove it with `docker compose down` or `docker ps` + `docker rm -f`.
- Bash writes (`sed`, `echo >`) are not gated yet (planned: bypass detection).
- Do not load the plugin from the repo you edit (`claude --plugin-dir .`):
  Claude Code then treats every repo file as a protected plugin file and
  refuses edits. Use the marketplace install (committed settings) or point
  `--plugin-dir` at another checkout.
