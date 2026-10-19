# todd

todd enforces strict TDD on AI coding agents, deterministically (no LLM judge).
Right now: Claude may change Go production code only while a test fails on an
assertion. Compile errors, panics, timeouts and zero tests do not count.

## Install (Claude Code)

1. Install the binary (needs Go 1.24+), make sure it is on `PATH`:

       go install github.com/s0enke/todd/cmd/todd@latest

2. In Claude Code:

       /plugin marketplace add s0enke/todd
       /plugin install todd@todd

3. Restart Claude Code. In a Go project, ask Claude to change production code
   while all tests pass: the edit is denied with "no failing test".

If `todd` is missing or crashes, the hook exits 2 and the edit is blocked.
