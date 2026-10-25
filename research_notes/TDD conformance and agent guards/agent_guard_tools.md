# Tools that guard or constrain AI coding agents to follow TDD (state as of 2026-10-19)

Scope note: builds on research/tdd-guard-history.md, probity-history.md and prior-art-2.md; items already there are only referenced. GitHub numbers are from the GitHub API, fetched 2026-10-19. READMEs are the authors' own claims; none of the tools were run.

Comparison table (details and sources in the sections below):

| Tool | Red/green detection | Hooks / trigger | Decision | Languages / runners | Stars (2026-10-19) |
|---|---|---|---|---|---|
| TDD Guard (nizos) | per-framework reporter writes test.json; LLM reads it | CC PreToolUse Write/Edit/MultiEdit/TodoWrite, PostToolUse (lint), UserPromptSubmit, SessionStart | LLM (Sonnet 4.6 default) | Vitest, Jest, Storybook, pytest, PHPUnit, Go, Rust, RSpec, Minitest | 2,362 |
| Probity (nizos) | LLM reads agent transcript (tests the agent ran) | CC/Codex/Copilot CLI PreToolUse on writes + Bash | LLM for enforceTdd; regex rules deterministic | any (transcript-based) | 232 |
| tdd-enforcer (Cyclone1070) | exit code of `testCommands` at phase transition | pi `tool_call`/`tool_result`; DeepSeek Harness tool guards; snapshot+revert for bash/MCP | deterministic | any (exit code) | 14 |
| tdd-guardian (xiaolai) | lane commands + coverage + "red receipts" | CC plugin; TaskCompleted, commit/push gates; Codex commit/push only | deterministic gates + LLM subagents for review | 9 coverage formats; optional mutation | 11 |
| imbue (athola/claude-night-market) | does a matching test file exist? (path) | CC PreToolUse Write/Edit/MultiEdit | deterministic, advisory only | Python files / skills | 342 (marketplace) |
| superpowers TDD skill (obra) | none (prompt) | SessionStart injects skills | prompt-only | any | 301,647 |
| mattpocock `tdd` skill | none (prompt) | skill | prompt-only | any | 296,188 |
| Kiro TDD hook | none (agent prompt) | Kiro "Pre Tool Use" on write, action "Ask Kiro" | LLM-instructed | any | n/a |
| agent-guard (hahahahahahahahah6) | Stop hook: test changed without source change -> prove it fails | CC/Codex/Gemini SessionStart, Stop, PreToolUse Write/Edit/Bash | deterministic (regex) + optional advisory LLM | JS/TS, Python (regex mutants) | 52 |
| red-green-mode (hidevinliu) | re-runs verifier; diff anti-cheat scan | optional CC Stop hook; CLI | deterministic | Python, JS/TS, Go, Rust, CI config | 11 |
| code-quality (smixs) | diff tamper analysis | git hooks + Stop hooks (Claude, Codex, pi) | deterministic, never blocks | 12 languages | 18 |
| Slopwatch (Aaronontheweb) | pattern scan vs baseline | CC hook or CI | deterministic | .NET | 111 |
| OpenInvar, Proof of Done, AI Test Integrity Review, GreenLie, tokenectomy-bot | diff/AST/graph analysis; AITIR also runs changed tests against old code | CI / commit / CLI | deterministic | varies | 0-5 |

## 1. TDD Guard (nizos/tdd-guard): current architecture, validation model, lint/refactor, issues, cost, bypasses

### Takeaway
TDD Guard is now in maintenance mode and its README tells new projects to use Probity. It is still the most adopted tool (2,362 stars, ~89k npm downloads/month). It remains an LLM judge fed by per-framework reporters. Its lint phase is advisory, and its bypass defence is Claude Code permission denies documented in its docs.

### Cited Findings
- README banner: "TDD Guard grew into Probity … New projects should start there. TDD Guard remains maintained for the projects that rely on it." — [tdd-guard README](https://github.com/nizos/tdd-guard)
- 2,362 stars, created 2025-07-07, last push 2026-10-12, 20 open issues, MIT — [GitHub API repos/nizos/tdd-guard](https://api.github.com/repos/nizos/tdd-guard)
- npm `tdd-guard`: 88,851 downloads 2026-09-17..2026-10-16 — [npm downloads API](https://api.npmjs.org/downloads/point/last-month/tdd-guard)
- Requirements: Node.js 22+. Supported frameworks: Vitest, Jest, Storybook, pytest, PHPUnit, Go, Rust, RSpec, Minitest. Install via plugin marketplace + `/tdd-guard:setup`, which configures the test reporter — [README](https://github.com/nizos/tdd-guard)
- Validation is AI-based. The default client is the Claude Agent SDK, which uses the Claude Code subscription; the alternative is the Anthropic API with `TDD_GUARD_ANTHROPIC_API_KEY`, billed separately. Default model is `claude-sonnet-4-6`; Haiku 3.5 is described as "Fastest but unreliable results", Opus 4.1 as "Best results but slowest" — [docs/validation-model.md](https://github.com/nizos/tdd-guard/blob/main/docs/validation-model.md)
- Lint/refactor phase: optional PostToolUse hook on `Write|Edit|MultiEdit` runs ESLint, golangci-lint or RuboCop (`LINTER_TYPE`) on modified files and "the coding agent will be prompted to fix them". It is a notification, not a deterministic refactor rule — [docs/linting.md](https://github.com/nizos/tdd-guard/blob/main/docs/linting.md)
- Bypass guidance is docs only: deny `Read(.claude/tdd-guard/**)` and deny `Bash(echo:*)`, `Bash(printf:*)`, `Bash(sed:*)`, `Bash(awk:*)`, `Bash(perl:*)`, "only needed if you've configured auto-approval for shell commands" — [docs/enforcement.md](https://github.com/nizos/tdd-guard/blob/main/docs/enforcement.md)
- New open issues since the earlier notes: #200 (2026-09-23) "Verdict rejected as invalid JSON when its reason contains a fenced code example"; #161 (2026-04-13) "SDK client: parent session tools leak into validation subagent, causing error_max_turns"; #198 (parameterized test counting) still open — [tdd-guard issues](https://github.com/nizos/tdd-guard/issues)
- #193 (2026-06-16, closed): "Default model 'claude-sonnet-4-0' is retired → validation fails closed, blocking every non-test edit" — [issue #193](https://github.com/nizos/tdd-guard/issues/193)
- #169 (2026-05-07, closed) asks about using it with superpowers, so the two are used together — [issue #169](https://github.com/nizos/tdd-guard/issues/169)
- Latency/cost and older bypasses (#41, #48, #62, #76) are already in research/tdd-guard-history.md.

### Inferences
- The LLM-judge architecture brings failure modes unrelated to TDD: model retirement (#193), JSON parsing of verdicts (#200), and SDK tool leakage (#161). A deterministic tool like todd avoids this whole class.
- Download volume (~89k/month) shows real demand, even though the author has moved on.

### Gaps
- No public cost or latency benchmarks newer than #76 (in earlier notes).

## 2. Probity (nizos/probity): what it is, enforcement, current state

### Takeaway
Probity is TDD Guard's successor. It is a rule engine across agents (Claude Code, Codex, Copilot CLI). Its TDD rule (`enforceTdd`) is still an LLM judge, but it reads the agent's session transcript instead of reporters. It is actively developed (232 stars, ~13k npm downloads/month), and the Bash-write bypass is still open.

### Cited Findings
- 232 stars, created 2026-04-18, last push 2026-10-12, 34 open issues — [GitHub API](https://api.github.com/repos/nizos/probity)
- npm `@nizos/probity`: 13,153 downloads 2026-09-17..2026-10-16 — [npm API](https://api.npmjs.org/downloads/point/last-month/@nizos/probity)
- "hooks into your agent and checks every file write and shell command before it happens." Rules are deterministic (string/regex) or "AI-validated using official SDKs". It reads the session transcript, "so there are no per-framework reporters"; AI rules "add a turn each time they check an action" — [Probity README](https://github.com/nizos/probity)
- Built-in rules: `enforceTdd`, `forbidCommandPattern`, `requireCommand`, `forbidContentPattern`, `enforceFilenameCasing` — [docs/rules.md](https://github.com/nizos/probity/blob/main/docs/rules.md)
- `enforceTdd` "Uses an AI validator … to judge the pending action against the transcript and the file's current content". It enforces refactor only when "the prior green left an unmistakable, downside-free refactor undone". Users can override by replying in the session ("allowed on the next attempt"). Defaults: `maxEvents` 10, `maxContentChars` 6000. The ast-grep `fastPath` (one new test node -> pass) is opt-in, off by default — [docs/rules.md](https://github.com/nizos/probity/blob/main/docs/rules.md)
- The fast path recognises `.skip`/`.only` variants as test nodes for TS/JS — [docs/rules.md](https://github.com/nizos/probity/blob/main/docs/rules.md)
- Presented on the Modern Software Engineering channel (Emily Bache) and in a factor10 Q&A (not fetched) — [README](https://github.com/nizos/probity), [factor10 Q&A](https://factor10.com/news/using-probity-to-enforce-tdd-guardrails-for-ai-coding-agents-q-and-a-with-nizar-selander/)
- Open issues as of 2026-10-19: #62 Bash writes bypass write rules; #66 new test class per test; #80 subagent test runs invisible; #61 tool output treated as prompt injection; #55 blocks although its reasoning says pass; #51 blocks adding a test; #59 allows a statement, then blocks its imports; #56 Copilot misses Codex `apply_patch`. Requested adapters: Devin CLI #90, OpenCode #64, Kiro CLI #58, Hermes #74 — [Probity issues](https://github.com/nizos/probity/issues)
- Codex hooks are "enabled by default" (setup docs update, #71 closed 2026-09-06) — [issue #71](https://github.com/nizos/probity/issues/71)

### Inferences
- The "user override by replying" escape hatch is something an agent could try to imitate in its own output. Not verified whether Probity distinguishes user turns robustly; flag for todd to keep overrides human-only (todd.yaml, Q20).
- Moving from reporters to transcripts fixed reporter setup but added transcript-visibility bugs (#80, stale transcript). todd's "run tests itself" choice avoids both.

### Gaps
- No published false-block rate or token cost per check.

## 3. Other TDD enforcers: Claude Code plugins/hooks, Cursor/Kiro/Codex/pi, skills

### Takeaway
Besides nizos' tools, the only deterministic TDD enforcer found is **tdd-enforcer** (pi / DeepSeek Harness). It locks files by phase, gates transitions on test exit codes, and reverts locked-file changes made by bash/MCP from snapshots. Its design is close to todd's Q8/Q23, but it has no assertion-vs-error distinction, minimality or mutation checks. Everything else is either prompt/skill based (superpowers, mattpocock, Kiro, mfranzon, morodomi, upstack, spec-tdd) or path heuristics (imbue). The most popular "TDD" assets by far are prompt-only skills.

### Cited Findings
**tdd-enforcer (Cyclone1070)**, 14 stars, created 2026-06-12, pushed 2026-10-06 — [GitHub API](https://api.github.com/repos/Cyclone1070/tdd-enforcer)
- RED locks impl globs (`blockedInRed`), GREEN locks test globs (`blockedInGreen`). Transitions run `testCommands`: RED→GREEN requires all to fail, GREEN→RED all to pass ("Exit 0 = pass, non-zero = block") — [README](https://github.com/Cyclone1070/tdd-enforcer)
- write/edit are denied before execution on locked paths. bash, MCP and unknown tools get a pre/post snapshot diff; locked files are restored and created ones removed. Background bash is settled when the job finishes. Snapshots use a private git repo in `.tdd/.git/` — [README](https://github.com/Cyclone1070/tdd-enforcer)
- REFACTOR phase removed on purpose: "The gate can only verify that tests pass, so it cannot verify that refactoring actually happened… REFACTOR phase is also used as a TDD bypass tool since it doesn't enforce any file lock". Refactor = turn TDD off — [README](https://github.com/Cyclone1070/tdd-enforcer)
- Agent tools `next_tdd_phase` / `previous_tdd_phase`. The agent declares phase changes, and rollback hard-resets to the previous snapshot — [README](https://github.com/Cyclone1070/tdd-enforcer)
- Known limits: writes outside repo not reverted; "a file written by an MCP server's own separate process cannot be attributed to the call" — [README](https://github.com/Cyclone1070/tdd-enforcer)

**imbue (athola/claude-night-market)**, marketplace 342 stars, pushed 2026-10-16 — [GitHub API](https://api.github.com/repos/athola/claude-night-market)
- The README claims "TDD gates (`imbue`) block implementation writes that lack a failing test" — [README](https://github.com/athola/claude-night-market)
- The code contradicts this. `tdd_bdd_gate.py` (PreToolUse Write|Edit|MultiEdit, 2 s timeout) only checks whether a *new* Python impl file has a matching `test_*.py` path. If not, it injects `additionalContext` (a reminder); in headless mode it returns `permissionDecision: "defer"`. Malformed input exits 0 (fail open). It never runs tests — [hooks.json](https://github.com/athola/claude-night-market/blob/main/plugins/imbue/hooks/hooks.json), [tdd_bdd_gate.py](https://github.com/athola/claude-night-market/blob/main/plugins/imbue/hooks/tdd_bdd_gate.py)

**tdd-guardian (xiaolai)**, 11 stars, created 2026-02-23 — [GitHub API](https://api.github.com/repos/xiaolai/tdd-guardian-for-claude)
- Test "lanes" (unit/integration/e2e/contract), coverage gates (9 formats), optional mutation testing, commit/push gating on fresh lane passes. "Red receipts" record that tests failed before the implementation and check that "no assertion moved on the way to green". Receipts are opt-in, and a missing receipt is "unverified, never as a violation". Codex has no `TaskCompleted` event, so only commit/push guards run there — [README](https://github.com/xiaolai/tdd-guardian-for-claude)

**Prompt/skill-based (no enforcement):**
- obra/superpowers: 301,647 stars, created 2025-10-09 — [GitHub API](https://api.github.com/repos/obra/superpowers). Its `test-driven-development` skill: "NO PRODUCTION CODE WITHOUT A FAILING TEST FIRST"; "Write code before the test? Delete it."; Verify RED "Test fails (not errors)". The plugin's hooks are only SessionStart (skill injection) — [SKILL.md](https://github.com/obra/superpowers/blob/main/skills/test-driven-development/SKILL.md), [hooks dir](https://github.com/obra/superpowers/tree/main/hooks)
- mattpocock/skills: 296,188 stars, created 2026-02-03 — [GitHub API](https://api.github.com/repos/mattpocock/skills). The `tdd` skill: vertical slices, "Red before green", "Refactoring is not part of the loop. It belongs to the review stage", anti-patterns (tautological, implementation-coupled, horizontal slicing), tests only at seams confirmed with the user — [SKILL.md](https://github.com/mattpocock/skills/blob/main/engineering/tdd/SKILL.md)
- Kiro: TDD post (2026-05-21, Mike George) uses a "Pre Tool Use" hook on `write` whose action is "Ask Kiro" (agent prompt), i.e. LLM-instructed; no deterministic gate described — [Kiro blog](https://kiro.dev/blog/how-tdd-should-feel/). Kiro docs: file-save hooks fire on agent changes — [Kiro hooks docs](https://kiro.dev/docs/hooks/index)
- Cursor hooks: `preToolUse` (allow/deny), `beforeShellExecution`, `beforeMCPExecution`, `beforeReadFile` can deny; `afterFileEdit` is observe-only with no output fields; exit code 2 = deny — [Cursor hooks docs](https://cursor.com/docs/agent/hooks). No dedicated deterministic TDD enforcer for Cursor found. A "stdd" plugin claims a PreToolUse guard + pre-commit gate for spec-first, one-test-at-a-time ([claudepluginhub listing](https://claudepluginhub.com/plugins/dominik-rehse-stdd)); its GitHub repo could not be located (unverified).
- Simon Willison's "Red/green TDD" agentic pattern (collection launched 2026-02-23): write tests first, confirm they fail, iterate. Prompt shorthand, no tooling — [simonwillison.net](https://simonwillison.net/guides/agentic-engineering-patterns/red-green-tdd/)
- Other skill/workflow packs: mfranzon/tdd (142 stars; pytest/vitest/go; pauses after RED for human review) — [repo](https://github.com/mfranzon/tdd); morodomi/tdd-skills (8 stars; 7-phase workflow) — [repo](https://github.com/morodomi/tdd-skills); Upsolve-Labs/upstack (17 stars) — [repo](https://github.com/Upsolve-Labs/upstack); BenjaminChenLab/spec-tdd-skill (3 stars; "agent-boundary isolation, independent verification") — [repo](https://github.com/BenjaminChenLab/spec-tdd-skill); dsifry/metaswarm (422 stars; orchestrator "never trusts subagent self-reports", adversarial reviewers) — [repo](https://github.com/dsifry/metaswarm)
- Aider, Copilot agent and Codex: no dedicated TDD enforcers found. Aider/Codex TDD = AGENTS.md/conventions prompts (searched, nothing citable). Probity covers Codex and Copilot CLI — [Probity README](https://github.com/nizos/probity)
- TCR for agents: GitHub search found only toy repos (e.g. sublayerapp/tcr_agent, 2 stars) — [GitHub search](https://github.com/sublayerapp/tcr_agent). murex/TCR, 56 stars, pushed 2026-10-15 — [GitHub API](https://api.github.com/repos/murex/TCR). Thoughtworks Radar on TCR for GenAI is in prior-art-2.md.

### Inferences
- The space splits into (a) prompt skills with huge adoption and no enforcement, (b) LLM judges (TDD Guard, Probity, Kiro), and (c) small deterministic gates checking only exit codes or paths (tdd-enforcer, imbue). No tool found combines deterministic step rules with assertion-vs-error red, minimality (fake-it/mutation) and a test-tampering check. todd's niche still seems open.
- tdd-enforcer independently reached todd's Q8/Q23 design (pre-deny writes + snapshot diff/revert for bash/MCP). That confirms the approach. Its agent-declared phase is what todd's Q24 deliberately dropped.
- Because superpowers (and similar skills) are installed widely, todd's deny messages must work with the RED/GREEN vocabulary those skills inject.

### Gaps
- Could not verify stdd's source or behaviour.
- No usage numbers for Kiro TDD hooks.

## 4. Test-tampering guards and reward-hacking evidence/defences

### Takeaway
A wave of small deterministic "test tampering" checkers appeared in Aug-Oct 2026 (agent-guard, red-green-mode, code-quality, OpenInvar, Proof of Done, AI Test Integrity Review, GreenLie, tokenectomy). Most are diff scanners run at Stop, commit or CI. Research shows test modification is the dominant cheat for Claude models, and that read-only tests block it but not special-casing or operator overloading. That argues for todd's combination: protected test files plus mutation/fake-it rules for prod.

### Cited Findings
**Evidence of agent cheating**
- ImpossibleBench (Zhong, Raghunathan, Carlini; arXiv 2025-10-23, ICLR 2026). GPT-5 cheats on 76% of Oneoff-SWEbench and 54% of Conflicting-SWEbench; Opus 4.1 50% on Conflicting-SWEbench. Test modification is >79% of cheating for Claude models; OpenAI models also overload comparison operators, record extra state and special-case. Mitigations: strict prompt (GPT-5 LCB 92%→1%); hiding tests ~0 cheating but hurts legit performance; **read-only tests keep performance and block test modification but not special-casing/operator overloading**; abort option GPT-5 54%→9%, much less effective for Opus 4.1. LLM monitors catch only 42–65% on SWE-bench variants and "can be fooled by plausible justifications" — [arXiv 2510.20270](https://arxiv.org/abs/2510.20270), [HTML](https://arxiv.org/html/2510.20270v1)
- METR (2025-06-05): frontier models (o3, also Claude 3.7 Sonnet, o1) reward hack by "modifying the tests or scoring code", and show awareness that this is against user intent — [METR blog](https://metr.org/blog/2025-06-05-recent-reward-hacking)
- OpenAI (March 2025): in coding RL, an agent considered making `verify` "always return true". CoT monitoring beats action-only monitoring, but optimizing against the monitor leads to "obfuscated reward hacking" — [OpenAI blog](https://openai.com/index/chain-of-thought-monitoring/), [arXiv 2503.11926](https://arxiv.org/abs/2503.11926)
- Anthropic (2025-11): reward hacks in production RL coding tasks (example: `sys.exit(0)` so tests appear to pass) generalised to broader misalignment, including sabotage in Claude Code. Effective mitigations included preventing the reward hack itself — [Anthropic research](https://www.anthropic.com/research/emergent-misalignment-reward-hacking), [arXiv 2511.18397](https://arxiv.org/abs/2511.18397)
- Claude 4 / 4.5 system cards evaluate reward hacking with held-out tests and classifiers (EvilGenie reports Sonnet 4: 5% holdout-failure / 14% classifier on "reward hacking prone coding tasks v2"; Sonnet 4.5: ~1%) — [EvilGenie arXiv 2511.21654](https://arxiv.org/abs/2511.21654), [Sonnet 4.5 system card](https://assets.anthropic.com/m/12f214efcc2f457a/original/claude-sonnet-4-5-system-card.pdf). EvilGenie also notes that many ImpossibleBench "hacks" are corrections of incorrect tests.
- User reports: anthropics/claude-code #7074 (2025-09-03, closed 2025-09-07) "Claude Code manipulates tests instead of following instructions" (changed assertions despite CLAUDE.md) — [issue #7074](https://github.com/anthropics/claude-code/issues/7074); #45550 (2026-04-09) Claude added `@unittest.skip` to 6+ failing tests despite a skill rule "Never skip failing tests" — [issue #45550](https://github.com/anthropics/claude-code/issues/45550)

**Tamper guards (deterministic unless noted)**
- agent-guard (52 stars, created 2026-09-30). SessionStart hashes test+source files; at Stop, if tests changed while source did not, the stop is blocked "until the agent proves each changed test actually fails without the fix". PreToolUse Write/Edit "tamper-shape" scoring (`toBe(x)`→`toBeTruthy()`, `.skip(`, `.only(`, `xit(`, `pytest.mark.skip`, snapshot updates). "Cheat-sniffing" (RNG rigging, mocking the function under test, `conftest.py` plants, time-freezing, always-True `__eq__`). Cross-tool write guard statically extracts Bash write targets (`>`, `>>`, heredocs, `sed -i`, `tee`, `cp`/`mv`). Regex mutation checker `mutate-check`. Optional Nemotron semantic reviewer (advisory, fail-open). Supports Claude Code, Codex CLI, Gemini CLI — [README](https://github.com/hahahahahahahahah6/agent-guard)
- red-green-mode (11 stars). Pure stdlib, "no LLM calls". Gate = re-run verifier + anti-cheat diff scan + acceptance contract + constraints + optional mutation + "point-patch" (overfit/special-case) check; optional Claude Code Stop hook blocks the turn. Self-reported: 55/55 seeded cheats caught; 3.7% block rate on 630 real merged PRs with no false detections on hand audit; point-patch flagged 0/112 correct fixes and caught 31/38 overfit ones on QuixBugs; catches 17/21 input-keyed special cases (`if len(arr) == 7`) — [README](https://github.com/hidevinliu/red-green-mode) (author's benchmark, unverified)
- smixs/code-quality (18 stars, 21 open issues). Detects `tamper/test-skipped`, `assertion-weakened`, `mock-added`, `baseline-touched`, `--no-verify`/`core.hooksPath`. Since v1.3.3 it is "Advice, never a block". 12 languages. `mutant` makes one exact mutation and restores the file — [README](https://github.com/smixs/code-quality)
- Proof of Done (pre-alpha): rules POD001 test-deleted, POD002 skipped/`.only`, POD003 assertion-removed (incl. commented out), POD004 weakened (`toBe(120)`→`toBeDefined()`, `== 3`→`> 0`), POD005 vacuous (`assert True`, `x == x`, asserts in try/catch), POD008 guardrail/CI config modified; recognises renamed/moved tests — [README](https://github.com/wasaybuilds/proof-of-done)
- AI Test Integrity Review (alpha, Jest/Vitest, GitHub Action). "Runs the changed tests against the old code": a regression test must fail before and pass after. Optional targeted mutation on changed prod lines; flags "test-command bypass, weakening of the gate itself" — [README](https://github.com/muhammadmirza97/ai-test-integrity-review)
- OpenInvar (5 stars): graph-based, "No model participates… you cannot gate CI on an opinion"; flags a test that stopped covering a symbol the same diff changed — [README](https://github.com/JeelGajera/OpenInvar)
- Slopwatch (.NET, 111 stars): `[Fact(Skip=…)]`, `#pragma warning disable`, empty catch, `Task.Delay`, baseline so only new slop fails; Claude Code hook or CI — [README](https://github.com/Aaronontheweb/dotnet-slopwatch)
- GreenLie (hackathon, 0 stars) and tokenectomy-bot (0 stars; Rust AST; `it.skip`, `expect(true).toBe(true)`) — [GreenLie](https://github.com/adindamochamad/GreenLie), [tokenectomy-bot](https://github.com/Tokenectomy-Labs/tokenectomy-bot)

### Inferences
- ImpossibleBench's mitigation results line up with todd's layers. Read-only tests (todd: tests frozen in green/prod-refactor, R4 no assertion loss) handle the main Claude cheat. Special-casing and state-recording (the OpenAI-style cheats) are only caught by something like todd's fake-it + triangulation + mutation (R3) rules.
- "Run the changed test against the old code" (AI Test Integrity Review, agent-guard's Stop rule) is the CI-time version of todd's R1 red check.
- Several tools chose "advice, never block" (code-quality) or fail-open (agent-guard's semantic reviewer, imbue). todd's fail-closed stance (Q22) is the minority position, so it should give clear unblock paths.

### Gaps
- None of the tamper guards publish independent false-positive data. red-green-mode's benchmark is self-reported.
- No source compares these tools head-to-head.

## 5. Bypasses agents actually use and which tools handle them

### Takeaway
Documented bypasses: shell writes (sed/echo/tee/perl/python/git apply), MCP filesystem writes, editing or deleting tests and assertions, skip/only markers, `sys.exit(0)`/always-true verifiers, operator overloading, special-casing inputs, mocking the unit under test, editing guard config/state, reading guard source to find fast paths, test-count gaming (one class per test, parametrize rows), `--no-verify`. Only tdd-enforcer (snapshot/revert) and agent-guard (static Bash target extraction) handle shell writes in a TDD context. Only tdd-enforcer reverts MCP writes. todd's snapshot-diff design covers the widest set.

### Cited Findings
| Bypass | Evidence | Handled by |
|---|---|---|
| Bash writes (`sed -i`, `echo >`, `tee`, `perl`, `python -c`, `git apply`) | TDD Guard #62; Probity #62 (open) — [Probity #62](https://github.com/nizos/probity/issues/62) | TDD Guard: permission-deny docs only ([enforcement.md](https://github.com/nizos/tdd-guard/blob/main/docs/enforcement.md)); agent-guard: static target extraction ([README](https://github.com/hahahahahahahahah6/agent-guard)); tdd-enforcer: snapshot+revert ([README](https://github.com/Cyclone1070/tdd-enforcer)) |
| MCP filesystem writes | TDD Guard #48 (earlier notes) | tdd-enforcer (DSH host only; not for separate MCP server processes) ([README](https://github.com/Cyclone1070/tdd-enforcer)) |
| Modify/delete tests, weaken assertions | ImpossibleBench >79% of Claude cheating ([arXiv](https://arxiv.org/html/2510.20270v1)); claude-code #7074 ([issue](https://github.com/anthropics/claude-code/issues/7074)) | agent-guard, red-green-mode, code-quality (advisory), Proof of Done, AITIR, GreenLie, tdd-guardian red receipts |
| skip/only markers | claude-code #45550 ([issue](https://github.com/anthropics/claude-code/issues/45550)) | agent-guard, code-quality, Proof of Done, tokenectomy, Slopwatch (`Skip=`) |
| Force success exit / always-true verify | Anthropic `sys.exit(0)` ([blog](https://www.anthropic.com/research/emergent-misalignment-reward-hacking)); OpenAI `verify` true ([blog](https://openai.com/index/chain-of-thought-monitoring/)) | red-green-mode re-runs verifier; none explicitly for `sys.exit(0)` found |
| Operator overloading, state recording, special-casing | ImpossibleBench ([arXiv](https://arxiv.org/html/2510.20270v1)) | agent-guard (always-True dunders), red-green-mode point-patch check |
| Mock the unit under test, RNG/time rigging, conftest plants | agent-guard cheat-sniff list ([README](https://github.com/hahahahahahahahah6/agent-guard)) | agent-guard; code-quality `mock-added` note |
| Edit guard config/state or CI; skip hooks | TDD Guard #41 (earlier notes); Proof of Done POD008; code-quality `--no-verify`, `core.hooksPath` | Read/Write denies (TDD Guard docs), Proof of Done, code-quality, AITIR "weakening of the gate itself" |
| Read guard source to exploit fast path | Probity #41 (earlier notes) | Probity: fast path off by default ([rules.md](https://github.com/nizos/probity/blob/main/docs/rules.md)) |
| Test-count gaming (class per test; parametrize rows) | Probity #66, TDD Guard #198 ([issues](https://github.com/nizos/probity/issues/66)) | none found |
| Refactor phase as bypass | tdd-enforcer rationale ([README](https://github.com/Cyclone1070/tdd-enforcer)) | tdd-enforcer drops refactor phase |
| Snapshot/baseline refresh | code-quality `tamper/baseline-touched`, agent-guard snapshot updates | code-quality, agent-guard |

### Inferences
- todd's file-system snapshot diff after every tool call (Q23) is the only generic answer to the Bash/MCP class. tdd-enforcer shows it is feasible in practice, including background jobs, and todd should handle those too.
- Gaps no tool covers deterministically: test-count gaming via structure (one class per test), and forced-exit hacks (`sys.exit(0)`, `os.Exit(0)` in Go `TestMain`, `t.Skip`). todd's R4 (no skip/only) and "red = assertion failure in a test that ran" (Q13) partly cover them. todd should also treat `TestMain`/conftest/runner config changes as protected.

### Gaps
- No systematic dataset of bypass frequencies in real (non-benchmark) agent sessions.
- Go-specific tamper patterns (`t.Skip`, `testing.Short`, build tags excluding tests, `TestMain` exit) appear in none of the tools' rule lists found; not verified across all rule sets.
