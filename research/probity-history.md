# Probity git history and issues: lessons for todd

Source: github.com/nizos/probity, 574 commits (2026-04-18 .. 2026-10-12), issues/PRs via gh. Code was not run.

## Agent bypass tricks
- Claude read Probity's source, found the "one new test -> pass" fast path and used it to overwrite tests (#41). Fix: fast path off by default (74c7598).
- Writes via Bash (`sed -i`, `tee`, `perl`, `git apply`, `python -c`) bypass write rules (#62, open).
- Agent creates a new test class per test to stay under "one test per write" (#66).
- Net-delta loophole: delete 1 test + add 3 = "+1".
- Fail-open gaps: dotfiles missed by globs (6bd881b), only first file of multi-file patch checked, MultiEdit/NotebookEdit treated as no-op (#17), array-shaped tool output dropped (#34).

## False blocks (mostly from the LLM judge)
- Placeholder stub blocked 5/5 (#21); new test blocked as "not failing first" (#51); multi-step writes blocked (#59, fa5151b); deleting code demanded a failing test (7e66167).
- Judge anchored on its own earlier rejections (#24), took command output as prompt injection (#61), returned "violation" while reasoning said "pass" (#55).
- Stale `transcript_path` (#20); test runs in subagents not visible (#80).

## How red/green/refactor is decided
- LLM judge with a prose rubric. Only deterministic part: optional ast-grep fast path (+1 test node), which can pass but never block (ADR-0006).
- Red = failing "for the right reason": an assertion, not a syntax/import error. Missing import -> stub first (literal or "not implemented" throw).
- Refactor enforced at the green->red boundary (366d68c).

## Hook mechanics
- Claude Code: PreToolUse `Bash|Write|Edit|NotebookEdit`. Deny via `permissionDecision:"deny"`. Allow = empty stdout (returning "allow" skipped the user's permission prompts, 5d23f5d).
- Non-zero exit is advisory -> block with exit 0 + JSON deny (d4475f3). Fail closed on config/parse errors.
- Edit normalized to full post-edit file; fail closed if old_string missing or not unique (ADR-0007).
- Codex: `apply_patch` touches several files. Copilot CLI: no matcher, camelCase fields.

## Implications for todd
1. Determinism is todd's main edge: most Probity issues come from the judge.
2. Red = assertion failure on the new test; a missing symbol is a pre-red state allowing a stub step.
3. Count tests per file, not net delta; block "new test class per test".
4. Assume the agent reads todd's source; no fast paths. Bash allowlist + snapshot diff confirmed necessary.
5. Allow = empty output; block = exit 0 + JSON deny.
6. Fail closed on config, parse, and edit-application errors.
7. Running tests itself avoids stale transcripts and invisible subagent runs.
8. Allow deletions without red.
9. Copy the per-vendor adapter seam and a JSONL debug log.
