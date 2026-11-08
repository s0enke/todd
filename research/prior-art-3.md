# Prior art, round 3: who else does this? (2026-11-08)

Short answer: still nothing combines what todd does. No tool found judges each edit before it
lands, runs the real tests in a Docker shadow copy, reads verdicts from structured test output
and uses mutation testing of production code to deny over-implementation. Since October 2026 a
group of small agent hooks each cover one part. One large project shipped a deterministic TDD
gate.

Earlier rounds: [prior-art-2.md](prior-art-2.md), [tdd-guard-history.md](tdd-guard-history.md).

## New projects

Stars and dates as of 2026-11-08.

| project | what it enforces | when | how | vs. todd |
|---|---|---|---|---|
| davila7/claude-code-templates `tdd-gate.sh` (~33.2k stars, PR #1415, 2026-11-06) | no production edit until a test run failed after a test edit; Stop blocks until the full suite is green | PreToolUse, PostToolUse, Stop | bash/jq state machine; regex on commands (runners, `>`, `tee`, `sed -i`) and on output; failure from nonzero exit | watches only the agent's own runs; doesn't check the failing test is the edited one; misses `cp`, `mv`, `perl -i`, `git apply`; switch-off file/env; no shadow copy, Docker or mutation. Claude Code only |
| tonsai987654321/claude-tdd-harness (0 stars, last push 2026-08-06) | production paths blocked until `harness.py red` recorded a failing run | PreToolUse (exit 2) | per-project red exit codes in `.claude/harness.json`; coverage by regex | one red opens every path until `green`; `green` reverts touched files to the red SHA. Closest to todd's "red first", no mutation. Python/JS, Claude Code |
| keyboardsamurai/mutagate (7 stars, created 2026-10-06) | Stop blocked while mutation score < 0.8 (gate mode; advise mode never blocks) | PostToolUse runs mutation in background, Stop gates | PIT, mutmut, Stryker, gomutants (gremlins fallback), Stryker.NET | measures test strength at the end, not per edit; no over-implementation check. Broadest language/harness set (Claude Code, Codex, OpenCode, Pi), has Go. README only, code not read |
| MatiasPC/ios-quality-gate (0 stars, 2026-10-24) | `qg lock` refuses if tests already pass, then hash-locks tests; Stop blocked until build, tests and mutation on changed lines meet the threshold | PreToolUse denies locked-test edits; Stop | sha256 of test files; line/regex mutation; regex on shell writes | close to todd's test-weakening guard plus mutation, but at Stop; compile error counts as red; runs on host. Swift |
| hahahahahahahahah6/agent-guard (PyPI `agent-guard-hooks`, 0 stars, 0.7.1 2026-11-06) | Stop blocked when tests changed and no source did; tamper-shape scorer; "cheat sniffing" | SessionStart/Stop hash diff, plus PreToolUse | regex tables; `mutate-check` makes regex mutants of **test assertions** and reruns in a temp copy; optional advisory LLM reviewer | aimed at test tampering, not red-green or over-implementation. Claude Code, Codex, Gemini (warn only) |
| godic97/mutation-gate (0 stars, 2026-10-09) | nothing: reminders to run mutation tests, optional Stop score banner | PostToolUse, Stop (never blocks) | Stryker, mutmut, cargo-mutants, gremlins, PIT, LLM mutants | advisory only. Claude Code |
| Jott2121/crucible (1 star, v1.0.1 2026-09-25) | LLM test-hardening loop; GitHub Action fails the build below a mutation-score floor | CI | mutmut 3.7.0, pytest; "no model grades model output" | PR-level, not per edit. Prior art for a mutation floor in todd's checkpoint/CI mode. Python |
| wdm0006/mutmut-mcp, fkmurphy/claude-mutation-testing | nothing: mutation testing offered to agents as a tool (MCP server; Stryker plugin with an LLM survivor triager) | on demand | mutmut 3.x; Stryker | no gate, no TDD |

## Research

- **SWE-Mutation** (Sun et al., arXiv 2605.22175, ACL 2026 Findings): a benchmark that scores
  LLM-written test suites against mutated solutions. Offline evaluation, not a guard. A claim that
  its numbers support todd-style gating was refuted (0-3): cite it only as a benchmark.
- No paper or blog post on enforcing TDD on LLM agents survived verification this round.

## What it means for todd

- "Deterministic" in these projects mostly means "no LLM": most use regex on commands or output
  (claude-code-templates, ios-quality-gate, agent-guard, mutation-gate). todd's rule rejects that.
- All the mutation gates measure **test strength** (do tests kill mutants?). None mutates
  production code to deny code no test needs. That part of todd still has no counterpart.
- All gates except claude-tdd-harness act at Stop or in CI, not on each edit.
- The claude-code-templates gate is the one many Claude Code users will meet. It is the natural
  comparison for todd's docs: the agent's own runs plus regex, against shadow-copy runs plus
  structured output.

## Caveats

- One repo per finding. mutagate, mutmut-mcp and claude-mutation-testing were judged from README
  and file listings, the others from code.
- Apart from claude-code-templates, all projects are weeks old with 0–7 stars. Expect churn.
- No verified news on projects known from earlier rounds (TDD Guard, probity, tdd-enforcer, TCR
  tools, Meta ACH). That reflects search coverage, not proof nothing changed.
- No verified results for Cursor, Cline, Aider or Copilot TDD enforcement, or for awesome-lists.
- Refuted (0-3): "claude-tdd-harness proves only ordering" (probably the no-assertions and revert
  details); "agent-guard's tamper detection is only session-level" (it also has a PreToolUse
  guard); SWE-Mutation numbers as support for todd.

## Open questions

- How does mutagate's Go path (gomutants, gremlins) compare to mutago on speed and accuracy?
- Are there Cursor/Cline/Aider/Copilot TDD gates this search missed?
- Has any study measured whether hook-enforced red-green, as opposed to prompted TDD, improves
  agent output or reduces test tampering?

## Method

Deep-research workflow (run `wf_9a605e57-e4e`): 5 angles, 18 sources fetched, 88 claims
extracted, 25 verified by 3 independent votes, 22 confirmed, 3 refuted.

## Sources

- https://github.com/davila7/claude-code-templates/pull/1415
- https://github.com/tonsai987654321/claude-tdd-harness
- https://github.com/keyboardsamurai/mutagate
- https://github.com/MatiasPC/ios-quality-gate
- https://github.com/hahahahahahahahah6/agent-guard, https://pypi.org/project/agent-guard-hooks/
- https://github.com/godic97/mutation-gate
- https://github.com/Jott2121/crucible
- https://github.com/wdm0006/mutmut-mcp, https://github.com/fkmurphy/claude-mutation-testing
- https://arxiv.org/abs/2605.22175
