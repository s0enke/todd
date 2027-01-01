# todd

[![test](https://github.com/s0enke/todd/actions/workflows/test.yml/badge.svg?branch=main)](https://github.com/s0enke/todd/actions/workflows/test.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/s0enke/todd.svg)](https://pkg.go.dev/github.com/s0enke/todd)
[![Go Report Card](https://goreportcard.com/badge/github.com/s0enke/todd)](https://goreportcard.com/report/github.com/s0enke/todd)
[![Go version](https://img.shields.io/github/go-mod/go-version/s0enke/todd)](go.mod)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![Guarded by todd](https://img.shields.io/badge/TDD-guarded_by_todd-2ea44f)](#what-it-checks)

**todd enforces test-driven development, deterministically.** It sits in front of an AI coding agent (Claude Code today) and judges every edit before it lands. Production code may change only while a test fails for the right reason, and no change may do more than the tests demand. No LLM judges anything: verdicts come from exit codes, structured test output, the AST, per-test coverage and mutation testing.

```
agent wants to edit calc.go
        │
        ▼
todd hook pre ──► run the affected tests in a shadow copy, with and without the edit
        │         compare: red → green? did a passing test break? does every changed
        │         line have a mutant that some test kills?
        ▼
allow / deny + a cause code (e.g. "no failing test", "over-implemented")
```

## Status

| | |
|---|---|
| **Go** | Full support: `go test`, per-test coverage, mutation testing with [mutago](https://github.com/quality-gates/mutago), and coverage-map shortcuts for test-file edits. |
| **PHP** | Partly: Codeception projects, with tests, per-test coverage (pcov or Xdebug) and mutation testing with [Infection](https://infection.github.io). Some Go-only shortcuts (which test-file edits rerun what) aren't there yet. |
| **Harness** | Claude Code hooks (`PreToolUse`, `PostToolUse`, `Stop`). IDEs, git hooks and CI checkpoints are next: `todd check-tree` already judges a whole tree against a base. |

todd guards its own development: every change to its production code in this repo went through todd.

## What it checks

Every edit is one **transition** from the tree as it is to the tree with the edit. todd runs the tests on both and gives one verdict.

- **Red before green.** A production edit needs a failing test first: one that fails on an **assertion**. A compile error, a panic, a timeout or zero tests is **amber**, not red, and doesn't count.
- **No edit breaks a passing test.** On a red tree, an edit that makes a test fail that passed before is denied (`breaks-passing-test`, or `breaks-build` when that test no longer builds).
- **Nothing more than the tests demand.** When the tests go green, every changed line must have a mutant some test detects. Otherwise the edit is `over-implemented`, or `untested-change` when no test runs the line.
- **Refactors keep behaviour.** A green→green edit to production code or to test code alone is a refactor. todd checks that no mutant a test detected before goes undetected after it (`refactor-breaks-tests`), and that a test edit doesn't weaken what the tests pin (`test-weakened`, `test-redundant`).
- **Only the affected tests run.** A per-test coverage map picks the tests that ran the changed code. Where the map can't answer (code outside a function, a new method), every test of the importing packages runs. CI still runs everything.
- **Every verdict carries a cause code**, so the agent (and you) see what todd saw: `test-passes`, `compile-error`, `zero-tests`, `over-implemented`, `breaks-passing-test`, `test-weakened`, `todd-error`, …
- **Bash writes are judged too** (Go and toy projects). todd snapshots the tree before and after each Bash call. A call that moves a ref (commit, stash, checkout of a branch) stays unjudged, and one that puts every code file back as at the last green is kept without a check. Otherwise, a call that adds or changes one code file is judged as a Write of that file's new content, so a red step through Bash passes like one through Edit; a deny puts the file back with the cause. A call that changes several code files, or deletes one, must go green → green through the whole-tree check (as a refactoring tool's run does); otherwise its code changes are put back (`bash-put-back`).
- **The last commit is always a way back.** An Edit or Write that gives a code file its content in HEAD is allowed even where the check denies it (cause `committed-content`), and the last green stays where it was. A `test-passes` deny names the files: `git checkout HEAD -- <files>`, or a Write of each file's committed content. git compares the bytes with HEAD's, so on a checkout that runs a smudge or eol filter (line-end conversion, `ident`, a filter driver) the file is not equal to HEAD, and the edit is judged as any other.
- **Fail closed.** If todd is missing, crashes or times out, the edit is blocked.

What a correct TDD step should get is written down once, in a language-neutral catalogue of scenarios, one file each (`testdata/corpus/catalogue/<group>/<name>.yaml`). Go and PHP fixtures replay it, so the two adapters can't disagree on the same step.

## Install (Claude Code)

1. Install the binary (Go 1.25+) and make sure it is on `PATH`:

       go install github.com/s0enke/todd/cmd/todd@latest

2. In Claude Code:

       /plugin marketplace add s0enke/todd
       /plugin install todd@todd

3. Restart Claude Code. In a Go project, ask Claude to change production code while all tests pass: the edit is denied with "no failing test".

If `todd` is missing or crashes, the hook exits 2 and the edit is blocked.

## Run the tools in Docker

todd never assumes a toolchain on the host. Set `TODD_EXEC` to a command prefix, and todd runs every tool through it, from the project root (the folder with `go.mod`):

    TODD_EXEC="docker compose -p myproject-todd run --rm -T go"

- **Working directory:** the container's working directory must be the project root.
- **Project name:** todd runs tests in temporary copies of the project. Without `-p`, Compose names a new project (and network) after each copy, `run --rm` leaves the networks behind, and Docker eventually runs out of address pools. A fixed project name makes all runs share one network.
- **Stdin:** the prefix must pass stdin to the tool, because todd gives its own helpers their input there. `docker compose run --rm -T` does; `docker run` and `docker exec` need `-i`.
- **Where to set it:** in the project's `.claude/settings.json` under `env`.
- **When the command fails:** if it fails before any test runs, for example Docker is unreachable or the service unknown, todd denies with "test command failed (exit N): …" and the last stderr lines.

**PHP:** todd doesn't copy `vendor/` into the temporary copies, so mount it read-only. todd passes the project root as `TODD_ROOT`:

    TODD_EXEC='docker compose -p myproject-todd run --rm -T -v "$TODD_ROOT/vendor:/app/vendor:ro" php'

Clones and worktrees of one repository share stored results. A file that the exec prefix mounts, and that `.toddignore` lists or that lies outside the project root, does not keep two copies apart: both copies must mount the same content.

Coverage: todd uses pcov when the container's php has it loaded, and turns it on only for its coverage runs (`-d pcov.enabled=1`), so `pcov.enabled=0` in the image is fine. Without pcov it uses Xdebug (`XDEBUG_MODE=coverage`).

A checkpoint whose `composer.lock` differs from its base is skipped (allow, cause `skipped`), because the mounted `vendor/` may not match the new lock.

## Commands

| command | what it does |
|---|---|
| `todd hook pre` / `post` / `stop` | the Claude Code hooks (see `hooks/hooks.json`) |
| `todd check <root> <file>` | judges one edit; the new content comes on stdin; prints the verdict as JSON |
| `todd check-tree <base> [<tree>]` | a checkpoint: judges a whole tree against a base commit (before a commit, in CI). Exit 1 on deny, 2 on a todd error. |
| `todd result <dir>` | the test result of a project as todd sees it: red, green or amber, plus the cause |

## Switch the mutants off

The mutant runs can take a large part of the time of a check. Set `TODD_MUTANTS=off`, and no check starts one. The values are `on` and `off`, and empty means `on`. With another value each check denies with `todd-error`.

With `off`, todd no longer checks:
- if code that the tests run does more than they need. The edit is allowed (with `on`: `over-implemented` or `untested-change`);
- if a test edit weakens a test (with `on`: `test-weakened`);
- if a new test detects anything new. A green test edit gets the cause `refactor` (with `on`, a new test gets `test-added` or `test-redundant`). A test edit that closes a cycle keeps the cause `red`.

The hint of an allowed green test edit says which of the last two todd did not check. The tests and the coverage still judge each edit. A production edit that breaks a passing test is still denied, unless it is a step of a removal. A cycle still cannot end with a changed line that no test runs.

An allowed green edit moves the last green, as with `on`. So the hook does not judge the changes from this time by mutants later, also after the setting is `on` again.

## Metrics

Set `TODD_METRICS` to a file path, and todd appends one JSON line for each tool run:
- the command;
- its duration in ms;
- its exit code (-1: it never started);
- whether it timed out.

Each check adds one more line with the file, the verdict, the cause and its duration. To sum the time per tool:

    jq -s 'map(select(.msg == "tool run")) | group_by(.argv[0]) | map({tool: .[0].argv[0], ms: (map(.ms) | add)})' metrics.jsonl

A check of a test edit can stop early: the run of the tests in the changed test files is red, and no package has to run as a whole. The check then skips the refresh of the coverage map and the runs of further tests, and it adds one `stopped at red` line. todd still judges whether the failures existed before the edit, and it can run a failed test again for that. So the verdict can be another one than red. It is in the `check` line with the same `check_id`.

A test edit can be judged by the mutants of every package its tests ran. The `tool run` and `pass 1 run` lines of such a judging have a `route` field:
- `test-only`: the edited package has no production code, or its tests ran none there;
- `against-last-green`: the edit is judged against the last green;
- `changed-tests-since`: the tests changed since the last green are judged, also when a production edit is about to move the last green;
- `weakened`: the tests are red after the edit.

For a language that gives each test an id and whose mutation report names the test that caught a mutant, a `detection map` line for each package counts mutants. Of the shipped languages, only Go logs this line: PHP does not name the test, and the toy language has no test ids. The first three counts are the plan of the run. If the `path` of the `pass 1 run` line is `wrapper` and its `stored` is less than its `shards`, the wrapper ran each function whole, all its mutants against all its tests. The counts are:
- `kept`: the stored answer for the mutant still holds, so its verdict comes from there;
- `again`: the stored answer for the mutant no longer holds, so the mutant runs again, against all its tests;
- `newOnly`: no test caught the mutant before, so it runs only against the tests that are new or changed. The count also has a mutant that needs a new or changed test which the run does not have; that mutant runs against its tests in the run;
- `unnamed`: of those kept or run now, the ones caught by a test the report does not name, so the answer holds only while all the tests stay the same.

The `selection` lines of `against-last-green` carry no route. The `bash bracket` lines have a `route` field of their own, with other values (`write`, `tree`).

The clones of a project share their stored answers and their coverage maps. The log says when an answer or a map came from another clone. It never names the other clone.
- A `store hit` line and a `stored run` line count answers: `own_clone` is how many of them this clone stored, and `other_clone` is how many another clone stored. A missing count is zero. A line without the field `hits` is about one answer. The answers left over (`hits` minus the two counts) are those for which todd does not know the clone, for example because an older todd stored them.
- An `affected choice` line and a `map refresh` line have the field `clone` for the picked map: `own` or `other`. Without the field, todd does not know the clone, or an `affected choice` had no map. A kept map that leaves nothing stale writes no `map refresh` line, also when another clone saved it. So the lines do not show each reuse of a map.
- Two checks run in a temporary copy, which counts as a clone of its own: `todd check-tree <base> <tree>`, and the check of a Bash call whose `bash bracket` line has the route `tree`. Without `<tree>`, only the check of the base uses a copy. The lines of a check in a copy can say `other` for an answer or a map of your own clone, and your clone can later say `other` for what the copy stored.

To see where todd's own process spends its time between the tool runs, set `TODD_PROFILE` to the absolute path of an existing directory outside the project (inside it, the files count as changes of the tree). Each `todd hook pre` that judges an edit and each `todd check <dir> <file>` then writes a new directory there, named by its start time. The check of a Bash write in `todd hook post` and the tree checks write none. The directory holds two files, and reading them needs a Go toolchain:
- `cpu.pprof`: the CPU time by function, read with `go tool pprof -top cpu.pprof`;
- `trace.out`: the waiting too (files, locks, child processes), read with `go tool trace trace.out`.

The variable is off by default: a profile costs time and disk space.

## Working on todd

See [CONTRIBUTING.md](CONTRIBUTING.md): setup, daily work under todd's own guard, and what to do when todd blocks you.

CI runs `make check` (lint, govulncheck, the Go suite and the PHP corpus) on GitHub-hosted runners, for every pull request and every push to `main`.

- **Terms:** [GLOSSARY.md](GLOSSARY.md).
- **Design decisions:** [docs/adr/](docs/adr/) and [docs/decisions.md](docs/decisions.md).
- **Measurements and prior-art notes:** [research/](research/).

## On whose shoulders

- **TDD itself:** Kent Beck, *Test-Driven Development: By Example*. Red, green, refactor, and "fake it till you make it", which todd's stub steps follow.
- **Mutation testing as the measure of test strength:**
  - [mutago](https://github.com/quality-gates/mutago) for Go;
  - [Infection](https://infection.github.io) for PHP;
  - earlier, [go-mutesting](https://github.com/jonbaldie/go-mutesting), whose mutators todd still enables.
- **Test running and coverage:** the Go toolchain (`go test -json`, `-cover`, `GOCOVERDIR` for child processes) and [Codeception](https://codeception.com) with pcov or Xdebug for PHP.
- **Storage:** [rogpeppe/go-internal](https://github.com/rogpeppe/go-internal)'s copy of Go's build cache stores outcomes, safe across processes. [go-yaml](https://github.com/go-yaml/yaml) reads the scenario catalogue.
- **Refactoring tools for todd's own code:** [gopls](https://pkg.go.dev/golang.org/x/tools/gopls) and [rf](https://pkg.go.dev/rsc.io/rf).
- **Prior art in guarding AI agents:**
  - [TDD Guard](https://github.com/nizos/tdd-guard) and [Probity](https://github.com/nizos/probity) by nizos, both LLM judges in agent hooks. Their issue trackers taught todd most of what to avoid: bypasses, false blocks, and counting "red" from compile errors. See `research/tdd-guard-history.md` and `research/probity-history.md`.
- **Research on test selection and test levels:**
  - regression test selection and per-test coverage (Ekstazi, testmon and others, `research/papers-test-selection-full-text.md`);
  - Google's test sizes;
  - Trautsch et al. on unit vs integration tests (`research/test-level-gate.md`).
- [Claude Code](https://claude.com/claude-code)'s hooks make a deterministic guard possible in the first place.

## Made with Claude Code

This repository has been co-authored by [Claude Code](https://claude.com/claude-code). The code, tests, research notes and docs were written by Claude Code under the maintainer's direction and review, and under todd's own guard. Treat it like any other open-source code: read it before you rely on it.

## License

[MIT](LICENSE). © 2026 Soenke Ruempler.
