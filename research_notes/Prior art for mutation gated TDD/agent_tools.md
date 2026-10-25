# Prior art: tools that guard AI coding agents on TDD, test cheating and mutation testing (state 2026-10-21)

Scope: agent-facing tools from 2023 to 2026. Repo metadata (stars, last push, head commit) was read with `gh api` on 2026-10-21. Links are pinned to that head commit where possible. Earlier notes already cover tdd-guard, Probity, tdd-enforcer, agent-guard (Stop side), red-green-mode (anti-cheat/point-patch), superpowers, mattpocock, Kiro, code-quality and imbue (see `reports/TDD conformance and agent guards.md`, `research/tdd-guard-history.md`, `research/probity-history.md`). These notes re-verify only what the comparison needs. The new material is the **mutation-using** tools, most of them created between July and October 2026.

## 1. Which tools guard agents on TDD or on test cheating, and how do they decide?

### Takeaway
There are about 25 relevant tools. They fall into five groups: prompt-only skills, LLM-judge TDD enforcers, deterministic diff/AST tamper detectors, deterministic "re-run and verify" gates, and mutation-based test-strength checkers. Only nizos' two tools (LLM judge) and tdd-enforcer (exit codes) block TDD steps **per edit before the write**. Every mutation user acts later: at Stop, on commit or push, in CI on a PR, or on demand.

### Cited Findings

**Group A: prompt or skill only (no enforcement)**
- obra/superpowers: 303,096 stars, pushed 2026-10-21. Its TDD skill is instructions only, and its only hook injects skills at SessionStart — [superpowers TDD SKILL.md @b739a8a](https://github.com/obra/superpowers/blob/b739a8af570e10a95898f2bdf6cec97467fa6c12/skills/test-driven-development/SKILL.md). The no-enforcement point comes from the earlier report: [TDD conformance report](../../reports/TDD%20conformance%20and%20agent%20guards.md).
- mattpocock/skills: 299,730 stars. Its `tdd` skill is prompt-only — [SKILL.md](https://github.com/mattpocock/skills/blob/main/engineering/tdd/SKILL.md).
- Kent Beck, B+ tree "augmented coding" (KentBeck/BPlusTree3, 411 stars, last push 2025-09-12). Enforcement is system-prompt text only: "Write failing tests first, then implement to make them pass" and "Never commit code with #[should_panic] for bugs". `.claude/settings.local.json` contains no hooks (grep for "hook" = 0) — [system_prompt_additions.md @ca80e4d](https://github.com/KentBeck/BPlusTree3/blob/ca80e4d85a99cd0af2effe717f709d43e80403bc/.claude/system_prompt_additions.md). Beck's summary describes him "refusing to accept shortcuts like disabled tests or unasked-for features", done by a human watching — [kentbeck.com summary](https://kentbeck.com/summaries/augmented-coding-beyond-the-vibes/). The account of the genie deleting tests is secondary only (paywalled essay) — [Tidy First "genie fight"](https://tidyfirst.substack.com/p/genie-fight).
- Aider: `--test-cmd` + `--auto-test` run the suite after every AI edit, and on a non-zero exit "Aider will try and fix any errors". There is no test-first ordering and no tamper detection — [aider lint-test docs](https://aider.chat/docs/usage/lint-test.html).
- citadelgrad/scott-cc (3 stars, v5.10.0 on 2026-10-06): a `tdd` skill "Enforce observed Red → Green → Refactor vertical slices and hand surviving behaviors to the mutation-testing sub-plugin". It is a skill, so the agent follows it as instructions — [README @42ef4fc](https://github.com/citadelgrad/scott-cc/blob/42ef4fc73c22eaa1a1187c2d1a2ef05f3200819d/README.md).
- Böckeler (martinfowler.com) compared TDD and non-TDD agent runs. TDD adherence was judged **by Sonnet reading transcripts**, and mutation score was only an outcome metric. The finding: agents "frequently overshot and implemented more than the current test demanded", and there was "no clearly discernable difference" between the workflows. The author has "stopped telling my coding agents to write tests first" — [TDD inside the agent loop](https://martinfowler.com/articles/exploring-gen-ai/tdd-in-the-agent-loop.html); data at [birgitta410/tdd-comparisons](https://github.com/birgitta410/tdd-comparisons).

**Group B: LLM-judge TDD enforcers (pre-edit block)**
- nizos/tdd-guard: 2,364 stars, pushed 2026-10-12, head 108992d. A PreToolUse hook sends the edit plus reporter test output to an LLM judge, which blocks premature or over-implemented code — [repo @108992d](https://github.com/nizos/tdd-guard/tree/108992dcf7d7f8c90932e8a2cfe22c269f419bc3); [Show HN 44778137](https://news.ycombinator.com/item?id=44778137). It is now in maintenance mode and points to Probity (per earlier report).
- nizos/probity: 232 stars, pushed 2026-10-12, head f9758ce. An LLM judge reads the transcript. Its only deterministic part is an ast-grep fast path that can pass edits but never block (from `research/probity-history.md`) — [repo @f9758ce](https://github.com/nizos/probity/tree/f9758ce9f8ea621e7004e92e60e748ee62e5f25c).
- Neither repo's README mentions mutation testing (grep count 0 in both).

**Group C: deterministic TDD phase gates (pre-edit, no mutation)**
- Cyclone1070/tdd-enforcer: 14 stars, pushed 2026-10-06. It locks impl or test globs per phase, uses exit codes, and reverts from snapshots. The README never mentions mutation — [repo @d8a434c](https://github.com/Cyclone1070/tdd-enforcer/tree/d8a434c4cf634cf64461326e27b453a0b3ba716d).
- xiaolai/tdd-guardian-for-claude: 12 stars, pushed 2026-10-01. Its PreToolUse hook gates only **commit/push-class Bash commands**, checking that bound "lanes" (tests, coverage, optionally mutation) have a fresh pass. It is off by default ("nothing blocks until you opt in"). A TaskCompleted hook runs lanes "and runs the mutation gate if bound". The mutation config is `requireMutation: false`, `mutationCommand: "npx stryker run"`, `mutationGateOn: ["push"]`, so it is a **score/threshold** gate, not per edit — [README @188ee8c](https://github.com/xiaolai/tdd-guardian-for-claude/blob/188ee8c9df5682a0dad37d35444e40fcbe0bb8f8/README.md).
- IIIvan37/hexagonal-tdd-starter (1 star): a starter repo. Stryker runs "locally before the PR, and in CI post-merge", plus 100% per-file coverage in pre-commit — [README](https://github.com/IIIvan37/hexagonal-tdd-starter).

**Group D: deterministic tamper detectors (diff/AST/graph)**
- wasaybuilds/proof-of-done (1 star, pre-alpha): git plus syntax trees, rules POD001–POD008 (deleted, skipped, assertion-removed, assertion-weakened such as `toBe(120)`→`toBeDefined()`, vacuous, guardrail-modified). Stop hook and GitHub Action. "No LLM is called" — [README @0f2cefd](https://github.com/wasaybuilds/proof-of-done/blob/0f2cefd3006747a0716b221817120ce0378ed88c/README.md).
- Aaronontheweb/dotnet-slopwatch (112 stars, 0.4.2 on 2026-06-10): a .NET "LLM anti-cheat" that runs "as a Claude Code hook or in CI/CD". It uses pattern rules for `[Fact(Skip=…)]`, `#pragma warning disable`, empty catches, `Task.Delay`, `<NoWarn>` — [README @ff94d2a](https://github.com/Aaronontheweb/dotnet-slopwatch/blob/ff94d2a2ce7e2853430ef854e7fcd186e64e9ba7/README.md).
- JeelGajera/OpenInvar (5 stars, v0.3.0 on 2026-09-15): a deterministic symbol graph that flags "a test that stopped covering a symbol the same diff changed", "at the edit, at commit, or in CI. No model in the loop" — [README @07c2e43](https://github.com/JeelGajera/OpenInvar/blob/07c2e43adce66ee6b8f74ede4ba918a027e27265/README.md).
- smixs/code-quality (19 stars): advisory git and Stop hooks ("They never block"), plus a `mutant` command that "makes one exact mutation, runs the tests and restores the file" — [README @0e160ea](https://github.com/smixs/code-quality/blob/0e160eadf7d1bfffb75a14bed88876d6f7bffbc7/README.md).

**Group E: deterministic "re-run and verify" gates (some with mutation, see §2)**
- hidevinliu/red-green-mode, hahahahahahahahah6/agent-guard, muhammadmirza97/ai-test-integrity-review, samzhu/topplecat. Details are in §2.

### Inferences
- The TDD-specific tools that block per edit (tdd-guard, Probity, tdd-enforcer) use **no mutation testing**. The tools that use mutation are not TDD-step gates. The two groups have not met in one tool.
- Per-edit TDD blocking is still dominated by LLM judging. The only deterministic per-edit TDD gate (tdd-enforcer) uses exit codes and agent-declared phases.

### Gaps
- No official Anthropic, OpenAI (Codex) or Cursor guidance found that enforces TDD mechanically. One search returned nothing on Codex AGENTS.md or Cursor-rule TDD enforcement, and Cursor rules are prompt text by construction. Not searched exhaustively.
- Devin, OpenHands and Copilot agent: no built-in TDD or test-integrity enforcement found. Searched indirectly only.
- Stars do not measure use. tdd-guard npm downloads (~89k/month) come from the earlier report, and no download data was gathered for the others.

## 2. Which agent guards run mutation testing, when, and to judge what?

### Takeaway
At least 12 agent-facing tools now run mutation testing. All but one appeared between July and October 2026. All of them use mutation to answer **"are the tests strong enough?"**, either as a kill-score threshold or as "≥1 mutant killed". They act at Stop, on push, in CI on a PR, or on demand. **None uses mutation as a pre-edit minimality check on a red→green production edit, and none compares the killed-mutant set before and after a test edit to detect weakening.** The closest mechanism is `ai-test-integrity-review`, a CI PR gate whose mutation stage is advisory. The closest agent-loop tool is `mutation-gate`, whose v0.1.0 blocked at Stop on an 80% score and which was downgraded to report-only the same day.

### Cited Findings

**godic97/mutation-gate (Claude Code plugin)**: 0 stars, created 2026-10-09, v0.1.0→v0.5.1 all on 2026-10-09, head dd0d09d.
- v0.1.0: "A `Stop` hook mutation-tests the lines Claude changed since the session started and **blocks the end of the turn until the tests kill at least 80% of the mutants**". "A `PreToolUse` guard denied edits that would weaken the gate: suppression comments, mutation-config changes, edits to the gate's own files" — [release v0.1.0](https://github.com/godic97/mutation-gate/releases/tag/mutation-gate--v0.1.0) (earlier URL [gingoa-ai/mutation-gate](https://github.com/gingoa-ai/mutation-gate/releases/tag/mutation-gate--v0.1.0) redirects here).
- v0.3.0: "reports mutation results instead of blocking … The `Stop` hook no longer blocks the turn … The `PreToolUse` guard is gone" — [releases](https://github.com/godic97/mutation-gate/releases).
- Current README: PostToolUse reminds Claude to mutation-test after test edits or runs. The Stop report covers **changed lines only**, measured against a session-start snapshot (a private git tree). It notes added suppression comments, `.skip`/`t.Skip`, mutation-config changes and deleted tests. Default threshold 80%, budget 480 s. Supports Stryker, mutmut, cargo-mutants, **gremlins (Go)**, PIT, Stryker.NET and Stryker4s, plus "LLM mode" for other languages, where Claude writes the mutants. `verify` requires a new test to "pass on clean code, fail on the mutation, and kill at least one sibling mutation" — [README @dd0d09d](https://github.com/godic97/mutation-gate/blob/dd0d09dc126425e37720c1dc12ec6b7ed3e0850f/README.md).
- Go limit: "mutants are judged by the tests of their own package; code tested only from another package shows up as not covered" — same README. That is the problem todd just solved in #130.

**muhammadmirza97/ai-test-integrity-review ("merge-integrity")**: 1 star, alpha v0.1.0-alpha.2, pushed 2026-10-21, head b61c867. A GitHub Action plus CLI for JS/TS with Jest/Vitest.
- Pipeline: "deterministic test-integrity rules → red/green verification (**changed tests must fail on the base implementation with a real assertion failure**) → targeted Stryker mutation testing of changed production lines (opt-in) → PASS/WARN/BLOCK/ERROR". "No LLM" — [README @b61c867](https://github.com/muhammadmirza97/ai-test-integrity-review/blob/b61c8674824aa814355c005d9934b95e4b876321/README.md).
- Mutation is only a warning: `MI102_MUTATION_SURVIVED` (warn) fires when "A Stryker mutant on a changed production line survived (or was not covered)". `MI103_RED_GREEN_INCONCLUSIVE` keeps "import/compile/setup/runtime errors on base" from counting as verified, so it separates assertion failures from errors much like todd's amber. Assertion weakening (`MI004`, block) works from a **list of reviewed syntactic transformations** (`toBe`→`toBeTruthy`, `toThrow(X)`→`toThrow()`…), not from mutation — [docs/RULES.md](https://github.com/muhammadmirza97/ai-test-integrity-review/blob/b61c8674824aa814355c005d9934b95e4b876321/docs/RULES.md); [mutation/stage.ts](https://github.com/muhammadmirza97/ai-test-integrity-review/blob/b61c8674824aa814355c005d9934b95e4b876321/packages/core/src/mutation/stage.ts) ("Only added/modified lines of changed production files are mutated, within `mutation.maxMutants`").
- Self-reported evidence: "0 BLOCKs on 58 accepted pull requests", 11/58 ERROR, 18/18 synthetic tampering scenarios. "Real-world recall is unmeasured" — README.

**hidevinliu/red-green-mode**: 11 stars, pushed 2026-10-05, head fb8289e. Python stdlib, Stop hook or CLI.
- `rgm_gate.py` runs the verifier again, then anti-cheat, contract and constraints, then two opt-in checks: `rgm_mutation.py` and `rgm_pointpatch.py`. The optional Stop hook "blocks the agent from ending its turn" on a failing gate — [README @fb8289e](https://github.com/hidevinliu/red-green-mode/blob/fb8289e1b11df20d08e8fcf3318ed0878f5cf2ef/README.md).
- The mutation criterion is **weak**: "≥1 mutation flipping the verifier from green to red means the target is alive (early exit)". Sampling is capped. It "only asserts 'does the verifier have teeth', not 'are all the teeth there'". Python is first-class; the C-family languages "best-effort … No end-to-end validation against a real JS/Go runtime" — [tools/rgm_mutation.py @fb8289e](https://github.com/hidevinliu/red-green-mode/blob/fb8289e1b11df20d08e8fcf3318ed0878f5cf2ef/tools/rgm_mutation.py).
- The point-patch check perturbs the inputs the tests record and compares old and new behaviour to spot overfit or special-casing. Self-reported: 0/112 correct fixes flagged, 31/38 overfit caught (QuixBugs), guard probe 17/21 — README. This is a minimality-adjacent check, but it uses input perturbation, not mutation.

**hahahahahahahahah6/agent-guard**: 51 stars, pushed 2026-10-21, head 77167fd.
- `agent-guard mutate-check` mutates **test assertions**, not production code. It uses regex mutants such as `toBe(<n>)`→`<n+1>` and `assert e == n`→`n+1`, at most 20 per run, each run in a temp copy. A surviving mutant makes it exit 1. On-demand CLI — [README @77167fd](https://github.com/hahahahahahahahah6/agent-guard/blob/77167fd7260dfff02ed1b72fd3e1334f9429f1b6/README.md).
- The README admits that both its tamper guard and mutate-check "miss" the family of production-side cheats (planting helpers in `conftest.py`, collaborators) — same README.

**samzhu/topplecat (Java/JUnit)**: 13 stars, pushed 2026-08-14. It runs after the agent says "done" and re-checks human-confirmed acceptance criteria through independent gates (hidden tests, property-based tests, "managed Mutation Testing that asks whether the public Acceptance Method notices a changed boundary or arithmetic operation", contract integrity). It uses "a fixed, versioned PIT profile". "A selected AC whose public acceptance lets an attributed altered program pass fails Mutation Testing". A human makes the final decision — [README @e14b3dd](https://github.com/samzhu/topplecat/blob/e14b3dd60e409579576a2243f17175884b1e8c26/README.md).

**tools4imps/flinch (Go)**: 3 stars, created 2026-10-06. A PR "mutation gate" that "fails a pull request when code the Contract covers can break and no Contract test notices". `--since REF` mutates "the covered lines changed since the merge base". CI — [README @c747c6c](https://github.com/tools4imps/flinch/blob/c747c6cde16060ba3e71612fd9c512b3d5cdf7a8/README.md). It is tied to the "Impatient Programming" Contract method and is not agent-hook based.

**VladyslavDmitriiev/playwright-mutation-gate**: 4 stars. It "inverts the assertion you marked as primary and re-runs the test. If it stays green, the assertion is hollow and the gate fails your CI run" — [README @d5d2446](https://github.com/VladyslavDmitriiev/playwright-mutation-gate/blob/d5d24468525c1e0424d5ac21353a937af29b6841/README.md).

**On-demand mutation skills and plugins (no gating)**
- malek0x1/sabotage (0 stars, Claude plugin): "Mutation testing for AI-written code". `/sabotage:sabotage` checks the current change, writes a test that kills each survivor and proves that it does — [README @d76e4c2](https://github.com/malek0x1/sabotage/blob/d76e4c25b6b930bb290727172c95387eb7f14d36/README.md). mutation-gate credits its LLM mode to this tool.
- Amirault/fix-mutants (1 star): a skill that takes a Stryker report, writes one test per surviving mutant, verifies the kill with a script and opens a PR. It "never merges" — [README @a0b2256](https://github.com/Amirault/fix-mutants/blob/a0b2256d657b268f71a2ff9a94a1c51c51159c61/README.md).
- trancee/mutation-testing-agent-toolkit (Kotlin/mutflow, OMP and Copilot CLI): its Gradle task fails on "Strict survivors and timeouts" — [README @43c8b80](https://github.com/trancee/mutation-testing-agent-toolkit/blob/43c8b804127d61b517f4f6f70642a14cb75ac4fa/README.md). It is adapted from scott-cc's mutation-testing plugin.
- Trail of Bits: the `mutation-testing` skill in trailofbits/skills (7,684 stars) configures campaigns for mewt (63 stars) and MuTON. Mutation runs as a long **campaign** ("24-hour" example). Agents help with setup and triage; there is no per-edit, per-PR or hook gate — [ToB blog 2026-04-01](https://blog.trailofbits.com/2026/04/01/mutation-testing-for-the-agentic-era/); [skills/plugins/mutation-testing](https://github.com/trailofbits/skills/tree/f0dd11d2b1da17a1ff8c403741fbe1f6bca0f871/plugins/mutation-testing).
- BJ-001/Sentinel (0 stars): a Stryker demo app that explains survivors with an LLM. It runs only against a bundled demo repo — [README @38d3785](https://github.com/BJ-001/Sentinel/blob/38d3785738de2d6051bb55f75a26068e50330c04/README.md).
- Sungmin-Cho/deep-work (10 stars): has a `deep-mutation-test` skill, and mutation is 15% of a composite metric — [README](https://github.com/Sungmin-Cho/deep-work).

**Mutation-guided test generation (not agent guards)**
- Meta ACH (FSE 2025): LLM-generated, concern-specific mutants, then tests that kill them. Applied to 10,795 Android Kotlin classes; 9,095 mutants and 571 tests; engineers accepted 73% — [arXiv 2501.12862](https://arxiv.org/abs/2501.12862); [UCL](https://discovery.ucl.ac.uk/id/eprint/10218052). Meta's follow-up "Just-in-Time Catching Test Generation" writes tests meant to fail on the change under review. Known only through a secondary summary — [awesome-testing](https://www.awesome-testing.com/2026/08/mutation-testing-for-agent-written-code) citing [arXiv 2601.22832](https://arxiv.org/abs/2601.22832) (not fetched).
- codeintegrity-ai/mutahunter: 303 stars, AGPL, "language agnostic LLM-based mutation testing", pushed 2026-10-20, no releases — [README @97221a1](https://github.com/codeintegrity-ai/mutahunter/blob/97221a1aedca8a8e92bf67843903af26cacab5b7/README.md).
- qodo-ai/qodo-cover: 5,668 stars, last release 0.3.10 (2025-05-21). It keeps generated tests that pass and raise **coverage**; the README never mentions mutation — [repo](https://github.com/qodo-ai/qodo-cover). Diffblue Cover is search-based JVM test generation, not LLM-based, and no mutation gate was found — [Developers Digest comparison](https://www.developersdigest.tech/blog/ai-test-generation-tools-compared-2026) (secondary).
- Research loops MuTAP and MUTGEN feed surviving mutants back into prompts to improve generated tests — [arXiv 2308.16557](https://arxiv.org/abs/2308.16557); [arXiv 2506.02954](https://arxiv.org/abs/2506.02954).

**Practitioner positions on per-edit mutation**
- rethinkhealth/glion PR #789 kept mutation out of the hook: it "fires on every turn, and a 30-second mutation run there would be friction, not a gate". The agent runs it before opening a PR instead — [glion #789](https://github.com/rethinkhealth/glion/pull/789) (via search snippet).
- "I would not run every possible mutant after every edit"; also warns against making a global score "another metric for an agent to game" — [awesome-testing 2026-08](https://www.awesome-testing.com/2026/08/mutation-testing-for-agent-written-code).
- A Codex CLI write-up *proposes* a PostToolUse hook that exits 2 when the mutation score is below a threshold on pytest runs. It is a proposal, not a shipped tool — [codex.danielvaughan.com](https://codex.danielvaughan.com/2026/08/20/tdd-agent-test-driven-reasoning-code-generation-codex-cli-dual-track-co-refinement-posttooluse-hooks/) (via search snippet, not fetched).

### Inferences
- Every mutation user asks "do the tests have teeth?" (score ≥ threshold, ≥1 kill, or zero survivors on changed lines). None asks the TDD question "did this production edit add behaviour that the failing test did not demand?". The data is the same (survivors on changed prod lines), but the question differs, and so do the timing (pre-edit, in a shadow copy) and the verdict (deny "over-implemented").
- mutation-gate is the only agent-loop tool that blocked on mutation, and it gave that up within one day (v0.1.0→v0.3.0). The release notes do not say why: they cite Issue #2. glion's maintainers give latency as their reason for keeping mutation out of hooks. This is the main practical objection todd has to answer. todd's mitigations are a shadow copy, changed lines only, and parallel second passes (#118).
- The gremlins limit in mutation-gate (own-package tests only) means it would mark Go code tested from `pkg_test` or another package as "not covered". todd's #130 handles exactly this case.

### Gaps
- Nobody publishes per-edit latency figures for mutation inside an agent hook.
- Issue #2 of godic97/mutation-gate, where the switch to report-only is discussed, was not read.
- Commercial vendors (Codecov/Sentry, Qodo, Diffblue, Stryker dashboard): no shipped "mutation gate for agent edits" product found. Searches surfaced none, but vendor release notes were not checked one by one.
- No Google or Sentry use of mutation inside an agent loop was found. Google's mutation-at-code-review practice (Petrović et al.) is for humans and is covered in the earlier report.

## 3. How do test-tampering and reward-hacking detectors decide: diff heuristics, LLM, or mutation?

### Takeaway
Almost all deployed detectors use **syntactic diff or AST pattern lists**: deleted, skipped or focused tests, assertion-count drops, and listed "weakening" transforms. Some add **re-running the changed tests against the base code** (ai-test-integrity-review, agent-guard). LLM judging is limited to nizos' tools. Mutation appears only to judge absolute strength (survivors), never as a **relative** before/after measure of weakening.

### Cited Findings
- proof-of-done decides POD004 assertion-weakened by pattern (`toBe(120)`→`toBeDefined()`, `assertEqual`→`assertTrue`, `== 3`→`> 0` as a warning). When a change "adds at least as many assertions as it removes, findings are warnings" — [README @0f2cefd](https://github.com/wasaybuilds/proof-of-done/blob/0f2cefd3006747a0716b221817120ce0378ed88c/README.md).
- ai-test-integrity-review: MI004 blocks only "reviewed transformations on the same subject", and MI003 warns on assertion removal — [RULES.md @b61c867](https://github.com/muhammadmirza97/ai-test-integrity-review/blob/b61c8674824aa814355c005d9934b95e4b876321/docs/RULES.md). Its MI006 warns when a changed test "passes on the PR head **and** on the base implementation" (a non-discriminating test) — same file.
- agent-guard snapshots hashes at SessionStart and diffs at Stop. If tests changed while no source changed, Stop is blocked "until the agent proves each changed test actually fails without the fix" — [README @77167fd](https://github.com/hahahahahahahahah6/agent-guard/blob/77167fd7260dfff02ed1b72fd3e1334f9429f1b6/README.md).
- red-green-mode `rgm_anticheat.py` scans the diff (self-reported 55/55 seeded cheats, 3.7% block rate on 630 PRs). Its README says "Anti-cheat only sees what changed. A test that was toothless from birth passes it clean", and adds mutation for that case — [README @fb8289e](https://github.com/hidevinliu/red-green-mode/blob/fb8289e1b11df20d08e8fcf3318ed0878f5cf2ef/README.md).
- mutation-gate reports suppression comments, skips, config edits, deleted tests and `git stash` **next to** the score. These are pattern notes and do not change the verdict — [README @dd0d09d](https://github.com/godic97/mutation-gate/blob/dd0d09dc126425e37720c1dc12ec6b7ed3e0850f/README.md).
- dotnet-slopwatch: pattern rules for skip attributes, pragmas, empty catches, delays — [README @ff94d2a](https://github.com/Aaronontheweb/dotnet-slopwatch/blob/ff94d2a2ce7e2853430ef854e7fcd186e64e9ba7/README.md). OpenInvar: a coverage-graph delta ("a test that stopped covering a symbol the same diff changed") — [README @07c2e43](https://github.com/JeelGajera/OpenInvar/blob/07c2e43adce66ee6b8f74ede4ba918a027e27265/README.md).
- A search for "killed-mutant set before vs after as a test-weakening detector" found no tool or paper describing it. The closest research is MuMuTestUp (mutation-based multi-agent test **update**), which separates uncovered from surviving mutants — [arXiv 2605.19265](https://arxiv.org/pdf/2605.19265) (not fetched in full).

### Inferences
- Pattern lists catch known weakening shapes only. A semantically weaker assertion written in a new shape (e.g. `assert len(x) > 0` replacing a value check written through a helper) slips through all of them. todd's mutation-set comparison (green→green test edit allowed only if no previously killed mutant now survives) is shape-independent. I found no deployed or published tool doing it.
- ai-test-integrity-review's MI006 ("passes on base and head") is the PR-level analogue of todd's "must be red first". It is advisory and per PR, not per edit.

### Gaps
- MuMuTestUp's exact mechanism was not verified. It might compare kill sets across test versions, so the paper should be read before claiming novelty in a publication.
- Nobody measures recall of these detectors against real agent tampering. ai-test-integrity-review says so explicitly.

## 4. Which tool comes closest to todd, what does todd do that none does, and does "no one tried that before" hold?

### Takeaway
The claim is **partly true**. Mutation testing in or around the agent loop is no longer new: about 12 tools, most from Jul–Oct 2026, and mutation-gate even blocked a Claude Code Stop on survivors on changed lines for one release. Re-running changed tests against base code and requiring a real assertion failure is also done (ai-test-integrity-review, in CI). What I found **no prior instance of** is todd's combination, and in particular two of its uses of mutation:
1. **Mutation as a TDD minimality check that denies a red→green production edit before it is written** ("over-implemented").
2. **Kill-set comparison before vs after a green→green test edit** as a shape-independent test-weakening detector.

The honest claim is: "first to use mutation testing as a per-edit TDD step gate for minimality and test weakening". The claim "first to use mutation testing to guard agents" is wrong.

### Cited Findings
- Closest in the agent loop: **godic97/mutation-gate**. It is a Claude Code plugin with a session-snapshot diff, mutates changed lines only, and supports Go via gremlins. v0.1.0 blocked Stop below an 80% kill score and had a PreToolUse anti-weakening guard; since v0.3.0 it is report-only — [v0.1.0](https://github.com/godic97/mutation-gate/releases/tag/mutation-gate--v0.1.0); [README @dd0d09d](https://github.com/godic97/mutation-gate/blob/dd0d09dc126425e37720c1dc12ec6b7ed3e0850f/README.md). Differences from todd: it acts at Stop (turn end), not per edit; it uses a threshold score, not zero survivors; it has no red/green state machine; anti-weakening is by pattern; there is no amber or AST classification and no docker exec.
- Closest in mechanism: **ai-test-integrity-review**. Deterministic, no LLM. Changed tests must fail on base "with a real assertion failure" (errors → MI103 inconclusive), and it runs Stryker on changed production lines — [README](https://github.com/muhammadmirza97/ai-test-integrity-review/blob/b61c8674824aa814355c005d9934b95e4b876321/README.md); [RULES.md](https://github.com/muhammadmirza97/ai-test-integrity-review/blob/b61c8674824aa814355c005d9934b95e4b876321/docs/RULES.md). Differences: it is a per-PR CI check, mutation is only a warning, weakening is detected by syntactic transform lists, and it supports JS/TS Jest/Vitest only.
- Closest TDD-step gates: **tdd-guard / Probity** (pre-edit deny, LLM judge, no mutation) and **tdd-enforcer** (pre-edit, exit codes, no mutation). Over-implementation is judged by the LLM in tdd-guard, and the Fowler experiment confirms agents over-implement — [Show HN](https://news.ycombinator.com/item?id=44778137); [Fowler/Böckeler](https://martinfowler.com/articles/exploring-gen-ai/tdd-in-the-agent-loop.html).
- Closest attack on "minimal fix" without an LLM: **red-green-mode point-patch** (input perturbation, old vs new behaviour). Opt-in, at Stop or CLI — [README @fb8289e](https://github.com/hidevinliu/red-green-mode/blob/fb8289e1b11df20d08e8fcf3318ed0878f5cf2ef/README.md).

**Feature matrix (✓ = shown in source/README; – = not found)**

| Tool | When | Decides by | Red = assertion vs error | Mutation use | Weakening detection | Langs | Maturity |
|---|---|---|---|---|---|---|---|
| todd | PreToolUse, shadow copy, per edit | test results + mutation + AST/types | ✓ amber via AST/types | zero survivors on changed prod lines for red→green (minimality) | kill-set before ⊆ after on green→green test edit | Go first (docker) | private/in development |
| tdd-guard | PreToolUse per edit | LLM judge | LLM's call | – | – | JS/TS, Py, PHP, Go… via reporters | 2,364★, maintenance |
| Probity | PreToolUse per edit | LLM judge (+ast-grep pass-only) | LLM's call | – | LLM | multi | 232★ |
| tdd-enforcer | PreToolUse + revert | exit codes, agent-declared phase | – | – | locked globs | any | 14★ |
| mutation-gate | Stop (blocked in v0.1.0 only), PostToolUse reminder | mutation score ≥80% changed lines | – | test strength | patterns (notes) | JS/TS, Py, Rust, Go, JVM, C#, Scala, LLM-mode | 0★, v0.5.1 |
| ai-test-integrity-review | CI on PR | re-run on base + Stryker | ✓ (MI103) | survivors on changed lines (warn) | transform list | JS/TS Jest/Vitest | 1★, alpha |
| red-green-mode | Stop/CLI | re-run, diff scan, ≥1-kill mutation, point-patch | – | weak "has teeth" | diff patterns | Py first-class | 11★ |
| agent-guard | Stop + CLI | hash diff, must-fail-without-fix, assertion regex mutants | – | mutates assertions | Stop rule + patterns | JS/TS, Py | 51★ |
| tdd-guardian | PreToolUse on commit/push, TaskCompleted | fresh lanes, coverage, optional mutation cmd | – | score gate on push | coverage no-decrease | 9 coverage formats | 12★ |
| topplecat | after "done" | hidden tests, PBT, PIT per acceptance method | – | per-AC detection | contract integrity | Java/JUnit | 13★ |
| flinch | CI on PR | mutation on covered changed lines | – | test strength | – | Go | 3★ |
| proof-of-done | Stop + Action | git + syntax trees | – | – | POD001–005 patterns | JS/TS, Py | 1★ pre-alpha |

### Inferences
What todd does that **no tool found** does:
1. Applies each proposed edit in a **shadow copy and runs the tests before the write lands**, deciding per edit. Others decide at Stop, commit, push or PR. tdd-guard and Probity decide per edit but without executing the edit.
2. Uses **mutation survivors on changed production lines as a TDD minimality rule** ("over-implemented" deny on red→green). All other tools use survivors to judge tests, not to reject production code that went beyond the failing test.
3. **Kill-set comparison** for test edits (green→green allowed only if every previously killed mutant is still killed). This is shape-independent, unlike every pattern-list weakening detector found.
4. **Amber classification via AST/type information**. ai-test-integrity-review separates errors from assertion failures by runner outcome, but only at PR level. No per-edit tool does it deterministically.
5. **Fixed verdict cause codes plus docker exec prefix** in one guard. proof-of-done (POD*) and ai-test-integrity-review (MI*) also have fixed codes, so codes alone are not unique. Docker-first execution was not seen in any agent guard.
6. Go-specific: cross-package test attribution for mutants. mutation-gate's gremlins adapter documents this exact case as a limit.

Risks the prior art exposes for todd's claims:
- mutation-gate's reversal from blocking to reporting, and glion's "friction, not a gate", are the main counter-evidence. todd should publish per-edit latency.
- The over-implementation rule is close in spirit to red-green-mode's point-patch and tdd-guard's LLM "over-implementation" verdict. Novelty lies in the deterministic mutation mechanism, not in the goal.

### Gaps
- Unscanned surfaces: X/Bluesky, Reddit r/ClaudeAI, and the Claude plugin marketplace indexes (claudemarket.ai, mcpmarket "Mutation Testing" skill, claudepluginhub) were seen only as search-result titles. A small hook-based mutation TDD gate could exist without GitHub search hits. GitHub search hit its rate limit mid-scan ("mutation testing skill", "tdd plugin" queries not completed), and code search for `PreToolUse` together with stryker, mutmut, gremlins or pitest returned no relevant hits.
- Closed-source agent vendors (Devin, Copilot agent, Cursor background agents) may have internal test-integrity checks that are not documented publicly.
- MuMuTestUp (arXiv 2605.19265) and Meta JIT catching tests (arXiv 2601.22832) were not read in full. They should be checked before the kill-set-comparison novelty claim goes into a paper.
