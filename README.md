# todd

todd enforces strict TDD deterministically (no LLM judge). First harness: AI
coding agents (Claude Code); IDEs, git hooks and CI later.
Right now: Claude may change Go production code only while a test fails on an
assertion. Compile errors, panics, timeouts and zero tests do not count. Docs,
config and files outside a Go module are not gated.

## Install (Claude Code)

1. Install the binary (needs Go 1.24+), make sure it is on `PATH`:

       go install github.com/s0enke/todd/cmd/todd@latest

2. In Claude Code:

       /plugin marketplace add s0enke/todd
       /plugin install todd@todd

3. Restart Claude Code. In a Go project, ask Claude to change production code
   while all tests pass: the edit is denied with "no failing test".

If `todd` is missing or crashes, the hook exits 2 and the edit is blocked.

## Tests in Docker

Set `TODD_EXEC` to a command prefix and todd runs every tool through it, from
the project root (the folder with `go.mod`), e.g.

    TODD_EXEC="docker compose -p myproject-todd run --rm -T go"

The container's working directory must be the project root. todd runs tests in
temporary copies of the project; without `-p`, Compose names a new project (and
network) after each copy and `run --rm` leaves the networks behind until Docker
runs out of address pools. A fixed project name makes all runs share one network. Set it in the
project's `.claude/settings.json` under `env`. If the command fails before any
test runs (Docker unreachable, unknown service), todd denies with
"test command failed (exit N): ..." and the last stderr lines.

In a PHP project, todd does not copy `vendor/` into the temporary copies.
Mount it read-only instead. todd passes the project root as `TODD_ROOT`, and
the path after the colon is the container's working directory:

    TODD_EXEC='docker compose -p myproject-todd run --rm -T -v "$TODD_ROOT/vendor:/app/vendor:ro" php'

A checkpoint (`todd check-tree <base>`) whose `composer.lock` differs from the
base is skipped: allow, cause `skipped`. The mounted `vendor/` may not match the
new lock.

## Metrics

Set `TODD_METRICS` to a file path. todd then appends one JSON line for each tool
run: the command, its duration in ms, its exit code and whether it timed out.
An exit code of -1 means the command never started. Each check and each
checkpoint adds one more line: the file or base, the verdict, the cause and its
duration in ms. This `jq` command sums
the time per tool:

    jq -s 'map(select(.msg == "tool run")) | group_by(.argv[0]) | map({tool: .[0].argv[0], ms: (map(.ms) | add)})' metrics.jsonl
