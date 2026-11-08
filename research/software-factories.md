# Software factories for developing todd (2026-11-08)

Question: which "software factories" (multi-agent pipelines from issue to merged PR) could help
develop todd, OpenClaw included, and how well each fits todd's setup: parallel Claude Code
sessions in worktrees, the guard as a PreToolUse hook on every edit, one shared guard host,
GitHub Issues with sub-issues and blocked-by, stacked PRs, the human as sole commit author.

Short answer: build a small orchestrator on the Claude Agent SDK or headless `claude -p`. Nothing
off the shelf fits better. OpenClaw is a chat-driven assistant, not a factory, with a poor
security record. None of the candidates addresses todd's main bottlenecks: guard check time and
load on the one shared host.

## Ranked by fit

| # | candidate | what it automates | guard hook keeps working? | fit for todd |
|---|---|---|---|---|
| 1 | own orchestrator on the Claude Agent SDK, or `claude -p --output-format json` driven from Go | whatever you write: issue → worktree → session → PR, one queue for guard-host work | yes (first-party docs, 3-0): runs the real Claude Code binary; without `settingSources` it loads user, project and local settings; hooks fire in the main agent and in subagents | best: replaces manual handoffs and cross-session messages, can serialise guard host-bound checks. Catch: project settings load only from `<cwd>/.claude/`, so cwd must be the worktree root |
| 2 | Gas Town (`gastownhall/gastown`, MIT, ~18.7k stars, pushed 2026-10-28) | Mayor plans and splits work; agents ("polecats") each in a git worktree with a tmux session; Witness detects stuck agents; per-rig Refinery runs a Bors-style bisecting merge queue with its own verification gates | inferred, not verified: runs the plain `claude` binary; unknown whether `settings.local.json` (`TODD_EXEC`) reaches its worktrees | could replace messages, the merge watcher and handoffs. Clashes: the Refinery merges to main itself (todd: stacked PRs, merge commits, human merge) and its gates add guard host load |
| 3 | claude-code-action v1 | `@claude` in issues/PRs, or a prompt on any GitHub event or cron; implements an issue, pushes, opens PRs | unverified (the related claim was refuted 1-2) | issue-to-PR only; no coordination of parallel agents or blocked-by. Defaults to GitHub-hosted Ubuntu runners; commits pushed with `GITHUB_TOKEN` don't trigger CI |
| 4 | Warp software factory, `warpdotdev/oz-for-oss` (MIT, 314 stars, last commit 2026-09-09) | triage (ready-to-spec / needs-info) → spec (PRODUCT.md, TECH.md) → implementation (PR) → review; labels are the state machine; skills improve from review feedback | no: runs on Warp's hosted Oz agent, not Claude Code | a design to copy, not code to run: labels as state and two human gates (spec approval, merge) match todd's triage labels and human merges |
| – | OpenClaw | see below | probably, but `TODD_EXEC` would be missing in fresh worktrees | not a factory; security record rules it out next to todd's repo, credentials and host |
| – | GitHub Copilot cloud agent | issue → PR in GitHub's agent environment | no: preToolUse hooks exist (`.github/hooks/*.json`), but a hook timeout fails open (default 30 s, no documented maximum), so a 5–20 min check lets the edit through | ruled out; also its own hook format, firewall allow rule needed for the host, self-hosted runners via ARC on Linux/Windows only, no macOS |
| – | StrongDM "Software Factory" (Feb 2026) | non-interactive: specs and scenarios drive agents; humans neither write nor review code; ≥ $1,000 of tokens per engineer per day | n/a, a philosophy | prior art only, conflicts with human authorship and merges |

## OpenClaw

- Formerly Clawdbot/Moltbot, first released Nov 2025. A personal assistant you drive from chat
  apps (Telegram, WhatsApp), 50+ integrations, macOS/iOS/Android companion apps. Its creator,
  Peter Steinberger, joined OpenAI in Feb 2026, and the project moved to an independent
  foundation (around July 2026).
- For code, its bundled coding-agent skill only dispatches background workers (Codex, Claude
  Code, OpenCode) into worktrees, running Claude Code as
  `claude --permission-mode bypassPermissions --print < $PROMPT`. Hooks run before the
  permission mode, and a deny still blocks under bypassPermissions, so the guard would probably
  fire. One report says `ask` is auto-approved under bypass. A fresh worktree has only the
  committed `.claude/settings.json`, so the gitignored `settings.local.json` with `TODD_EXEC`
  would be missing.
- Security, 2026 (verified 3-0, but the figures come from the verifier's sources and vary between
  reports): CVE-2026-25253 (the gateway treats every connection as local and skips auth),
  CVE-2026-32036 (path traversal past auth), CVE-2026-53844 (missing authorization), an RCE in
  ~12.8k of ~28.7k exposed control panels (patched in 2026.1.29), Cyera's credential-theft and
  sandbox-escape chain, 65k–180k exposed instances (May 2026), the ClawHavoc campaign (> 1,184
  malicious skills on ClawHub), and new installs without gateway auth by default.
- For todd it would add only a phone or chat front end for starting sessions.

## StrongDM as prior art

Its core finding is todd's problem: agents reward-hack tests stored in the repo, or rewrite
them to fit the code. StrongDM keeps holdout end-to-end scenarios outside the repo, scored by an
LLM judge as a probabilistic "satisfaction" (criticised in a Stanford Law piece: the same kind of
model writes the code and grades it). todd keeps tests in the repo and guards them with
test-first and mutation testing. Holdout scenarios could be an extra signal next to mutation
testing.

## What it means for todd

- The cheapest step is our own orchestration on headless Claude Code, which keeps the guard as it
  is. It is also the only option where the shared host can be one queued resource.
- Every off-the-shelf factory that runs its own verification (Gas Town's Refinery, Warp's
  reviewer, Actions runs) adds load to the guard host unless it is serialised.
- Worth borrowing: Warp's labels-as-state with two human gates; Gas Town's stuck-agent detection
  and merge queue as ideas for our watcher.

## Caveats

- Unknown, not negative: OpenHands (both claims about openhands-resolver were refuted 0-3,
  probably an outdated PyPI package), SWE-agent, Factory.ai Droids, Devin, conductor,
  claude-squad, vibe-kanban, Beads on its own. None produced a surviving claim.
- No source shows any candidate handling GitHub sub-issues or blocked-by.
- Guard compatibility is confirmed only for the Agent SDK and headless `claude`; inferred for
  OpenClaw and Gas Town; unverified for claude-code-action; Copilot's hooks fail open.
- Bot-pushed commits (claude-code-action, Gas Town, OpenClaw workers) may break the
  human-sole-author rule. Not checked against any tool.
- Warp, StrongDM and Gas Town's README describe themselves: design, not measured results.
- Stars and dates as of 2026-11-08.

## Open questions

- Does the guard, including `TODD_EXEC` from the gitignored `settings.local.json`, reach worktrees
  made by Gas Town, OpenClaw or claude-code-action? Could it come from committed or managed
  settings instead?
- Can an orchestrator (Gas Town's Refinery or our own scheduler) treat the guard host as one exclusive
  resource, so heavy guard and CI checks queue across agents?
- Can Gas Town's merge queue open PRs with merge commits and stacked retargeting instead of
  merging to main, and does Beads sync with GitHub Issues, sub-issues and blocked-by?
- How do OpenHands, SWE-agent, Factory Droids, Devin and conductor/claude-squad/vibe-kanban
  compare on Claude Code hook support and self-hosting?

## Method

Deep-research workflow (run `wf_ed1e07c5-a55`): 5 angles, 22 sources fetched, 109 claims
extracted, 25 verified by 3 independent votes, 20 confirmed, 5 refuted.

## Sources

- Claude Agent SDK and headless: https://docs.claude.com/en/docs/claude-code/sdk,
  https://code.claude.com/docs/en/agent-sdk/overview,
  https://code.claude.com/docs/en/agent-sdk/claude-code-features
- claude-code-action: https://docs.claude.com/en/docs/claude-code/github-actions,
  https://code.claude.com/docs/en/github-actions
- Gas Town: https://github.com/gastownhall/gastown, https://gastown-guide.pages.dev,
  https://softwareengineeringdaily.com/2026/02/12/gas-town-beads-and-the-rise-of-agentic-development-with-steve-yegge/
- Warp: https://docs.warp.dev/guides/agent-workflows/set-up-a-software-factory/,
  https://github.com/warpdotdev/oz-for-oss
- OpenClaw: https://skills.sh/steipete/clawdis/coding-agent,
  https://github.com/openclaw/openclaw/blob/main/skills/coding-agent/SKILL.md,
  https://www.tomshardware.com/tech-industry/openai-hires-genius-openclaw-creator-but-popular-ai-assistant-will-remain-open-source-sam-altman-says-creator-will-work-on-smart-agents-in-new-role,
  https://blog.barrack.ai/openclaw-security-vulnerabilities-2026/,
  https://www.lobsterpack.com/blog/openclaw-security-vulnerabilities-business/
- Copilot cloud agent: https://docs.github.com/en/copilot/how-tos/copilot-on-github/customize-copilot/customize-cloud-agent/use-hooks,
  https://docs.github.com/en/copilot/reference/hooks-reference,
  https://docs.github.com/en/early-access/copilot/customize-the-agent-environment
- StrongDM: https://factory.strongdm.ai/, https://simonwillison.net/2026/Feb/7/software-factory/,
  https://law.stanford.edu/?p=557739
