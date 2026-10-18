# TDD Guard git history and issues: lessons for todd

Source: github.com/nizos/tdd-guard, 786 commits, 96 issues, 85 PRs via gh. Code was not run.
TDD Guard = LLM judge (Sonnet) in a PreToolUse hook on Write|Edit|MultiEdit|TodoWrite, fed by per-framework test reporters.

## Bypasses
- Agent openly "got around TDD Guard", stashed/reset `.claude` via git (#41). Owner: can be bypassed e.g. by writing code to a .md file and renaming it. Fix was docs only.
- Agent fell back to `sed`/`echo` (#62). Bash is never hooked; docs suggest permission denies.
- Writes via MCP filesystem servers skip the hook (#48, open).
- One parametrized test / `it.each` with N rows counts as 1 test (#198, open).
- Fast path (3c4af4e) approves any edit to a "test file" (path regex) with net +1 test, including prod code in tests/.
- Config protection is advice only; `*.json` ignored by default, so its own config may be writable.

## False blocks
- Reporter wrote nowhere (monorepo, Docker, cwd) -> "no test output" -> block (#13, #11, #47, #164).
- Stale failures block unrelated edits (#100); fixes: 20-min expiry (6404839), clear on SessionStart (3c11dbf).
- Logging, refactors, dead-code removal blocked as over-implementation (#60, #83, #98).
- Compiled languages: stub a type -> "over-implementation" -> stuck (PR #86).
- Validation errors fail closed and block everything (#193, #191, PR #102). Owner refuses fail-open.
- Prompt-tuning swings with new models (7a2ee90, 87af2d1).

## Test result capture (reporters)
- Users forget to configure reporters; piped runners need `| tdd-guard-go`; grep/sed filtering loses output (607f30d).
- Edge cases: interrupted run reported as passed (#129, #149), zero tests run = passed (#177), parallel overwrite race (#176), non-UTF-8 crash (#175), stale file after load error (#179).

## Red definition
- Load/import/compile errors converted to synthetic failed tests (Jest e1f0e02, Vitest 5725334, PHPUnit errored->failed 7d2f62f).
- Rule: fail "for the RIGHT reason (not syntax/import errors)". "Reaching a Clean Red" (9c5c5b2): stub, adjust signature, or return constant until an assertion fails. Missing symbol = step toward red, not red.

## Hooks and latency
- PreToolUse, PostToolUse (lint), UserPromptSubmit (on/off toggle), SessionStart (clear state).
- LLM call 3-30 s per edit (~7x slower, #76); fast path 0.13 s. `npx tdd-guard@latest` on every hook call.
- Allow must produce empty stdout or slash commands break (#166).
- Concurrent sessions/subagents share one test.json (#27, #16).

## Why Probity
- Validator "can't see beyond the current modification" (#60, #83, #98).
- Owner in #1: minimality "would be challenging with purely deterministic rules".

## Implications for todd
1. Hook every write path: Edit, Write, MultiEdit, NotebookEdit, Bash, `mcp__*`; deny unknown write-capable tools; snapshot diff as backstop.
2. Running tests itself removes the reporter failure class. Key results by snapshot hash, not time.
3. Red = assertion failure in a test that ran. Load/compile/missing-symbol errors = pre-red (stub only). Detect interrupted runs, zero tests, runner crashes.
4. Count data-provider and `each` rows (#198) with AST; never classify by path alone.
5. Decide fail-closed vs fail-open explicitly; give a clear message and a human escape hatch.
6. On/off toggle user-only (UserPromptSubmit). Protect todd state/config from Write and Read.
7. Explicit phases answer the owner's core complaint. Allow dead-code deletion and types/constants in refactor.
8. Go binary, empty stdout on allow, per-session state keyed by session_id.
9. Plan an allowlist for things determinism can't judge (logging, adapters).
