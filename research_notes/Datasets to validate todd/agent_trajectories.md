# Public coding-agent trajectory datasets for replaying through todd's hooks (measuring false blocks)

Scope: datasets of real agent runs (per-step file edits + shell/test commands) that could be turned into a series of before/after trees and run through `todd check <before> <after>` (Q24/Q25: core is stateless, works on file-system snapshots, harness-agnostic). PHP and TypeScript preferred.

Verification method: Hugging Face Hub API (`/api/datasets/<id>`), datasets-server `/size` (row counts) and `/rows` (sampled rows) were queried directly on 2026-10-19; GitHub API for repo licenses. Row counts below are from datasets-server unless noted.

## Summary table

| Dataset | Link | Agent / harness | Languages | Size (trajectories) | License | Per-step edits? | Test runs between edits? | Adapt effort |
|---|---|---|---|---|---|---|---|---|
| SWE-chat (v2) | https://huggingface.co/datasets/SALT-NLP/SWE-chat | **Real users**: Claude Code, Codex, Gemini CLI, Cursor, OpenCode, Copilot CLI, Droid, Pi | Mixed real repos (language breakdown not stated) | 17,968 sessions, ~2M tool calls | ODC-BY, gated (click-through) | Yes, raw Claude Code JSONL transcripts + tool-use rows (file path, command, input JSON) | Whatever the user/agent ran; results truncated to 10 KB | Medium-high (need repo at the right commit; has checkpoints/commits tables) |
| Multi-SWE-bench trajectories | https://huggingface.co/datasets/ByteDance-Seed/Multi-SWE-bench_trajs | MSWE-agent (SWE-agent), MopenHands (OpenHands), MagentLess, RepoRepair | Java, **TS**, JS, Go, Rust, C, C++, Python | 37 TS run-zips (one per agent×model); e.g. one MSWE-agent TS zip = 209 `.traj` files | CC0-1.0 | Yes (`edit`, `create`, OpenHands `str_replace_editor`) | Rarely (measured: 10/209 TS trajs ran a JS test runner) | Medium (Docker images exist per instance) |
| SWE-bench Multilingual (tasks only) + experiments-repo trajs | https://huggingface.co/datasets/SWE-bench/SWE-bench_Multilingual ; https://github.com/SWE-bench/experiments/tree/main/evaluation/multilingual | mini-SWE-agent v2 runs (14 model submissions) | 9 langs incl. **PHP (43 instances)**, JS/TS (preact, axios, babel, vue, docusaurus, three.js, immutable-js) | 300 tasks × 14 runs | Dataset MIT; experiments repo has **no license** | mini-SWE-agent: bash-only (edits via sed/cat heredocs) | Rare / ad hoc | High (bash-only edits = todd's Q23 "bypass" path) |
| SWE-bench experiments (verified/lite) | https://github.com/SWE-bench/experiments | 182 verified submissions, free-form "reasoning traces" | Python | ~500 trajs per submission | No license on repo | Varies per submitter (format "non-specific") | Varies | High (heterogeneous) |
| nebius/SWE-agent-trajectories | https://huggingface.co/datasets/nebius/SWE-agent-trajectories | SWE-agent (line-range `edit`) | Python | 80,036 | CC-BY-4.0 | Yes (`edit N:M`, `create`) | Some (pytest mentions present) | Medium |
| nebius/SWE-rebench-openhands-trajectories | https://huggingface.co/datasets/nebius/SWE-rebench-openhands-trajectories | OpenHands (`str_replace_editor`, `execute_bash`) | Python | 67,074 | CC-BY-4.0 | Yes, OpenAI-style tool_calls | Yes, often (pytest calls seen) + `resolved`, `gen_tests_correct` labels | Low-medium |
| nvidia/SWE-Zero-openhands-trajectories | https://huggingface.co/datasets/nvidia/SWE-Zero-openhands-trajectories | OpenHands, Qwen3-Coder-480B, **execution-free** | Python | 318,115 | CC-BY-4.0 | Yes | By design no real execution feedback | Low format effort, low value for red/green |
| nvidia/SWE-Hero-openhands-trajectories | https://huggingface.co/datasets/nvidia/SWE-Hero-openhands-trajectories | OpenHands | Python | 34,269 | CC-BY-4.0 | Yes | (not verified) | Low-medium |
| SWE-Gym OpenHands SFT / Sampled | https://huggingface.co/datasets/SWE-Gym/OpenHands-SFT-Trajectories ; https://huggingface.co/datasets/SWE-Gym/OpenHands-Sampled-Trajectories | OpenHands | Python | 491 (SFT, successful) ; 6,055 (sampled) | MIT (SFT) | Yes | Some | Low-medium |
| SWE-smith trajectories | https://huggingface.co/datasets/SWE-bench/SWE-smith-trajectories | SWE-agent w/ `str_replace_editor` (tool/xml/ticks variants) | Python | 24,100 / 26,076 / 25,826 per format split | MIT | Yes | Some | Low-medium |
| Kwai-Klear mini-swe-agent-plus 66k | https://huggingface.co/datasets/Kwai-Klear/SWE-smith-mini_swe_agent_plus-trajectories-66k | mini-SWE-agent (one bash cmd per turn) | Python | 65,994 | MIT | Bash-only | Some | High (bash edits) |
| liangzhidanta Claude-Code × GLM-5.3 × SWE-smith | https://huggingface.co/datasets/liangzhidanta/claude-code-glm53-swesmith-trajectories | **Claude Code 2.1.258 harness** (Read/Edit/Bash/Grep), GLM-5.3 model | Python (SWE-smith) | 1K–10K bucket; card: 1,597 sampled tasks, 1,207 attempted | "other"; card calls it a **PRIVATE** archive, check LICENSE_NOTES before redistribution | Yes, native Claude Code tool calls | Graded by F2P/P2P; in-run tests vary | Low (closest to real hook payloads) — license blocker |
| nlile/misc-merged-claude-code-traces-v1 | https://huggingface.co/datasets/nlile/misc-merged-claude-code-traces-v1 | Claude Code / Claude API traces (merged from 10 HF sets) | Mixed (incl. Rust "hyperswitch") | 32,133 | **None declared** | Partly (`messages_json`, `tools_json`, some `gitdiff`) | Unknown | Medium; licensing unclear |
| crispwisp/wisp-claude-code-sessions | https://huggingface.co/datasets/crispwisp/wisp-claude-code-sessions | Claude Code raw `~/.claude/projects` JSONL | Sysadmin/dotfiles, little app code | n<1K | MIT | Yes (raw JSONL) | Few | Low format effort, low relevance |
| whitecircle GLM-5.1 Pi-agent traces | https://huggingface.co/datasets/whitecircle/swe-rebench-v2-glm-5.1-pi-agent-successful-traces | Pi agent (bash/read/edit/write) | Python only | 7,777 (successful only) | None declared | Yes | Some | Low-medium |
| SWE-PolyBench (tasks) | https://huggingface.co/datasets/AmazonScience/SWE-PolyBench | — (benchmark; no trajectory set found) | JS 1,017, **TS 729**, Py 199, Java 165 | 2,110 tasks | MIT | n/a | n/a | Would require generating own runs |
| SWE-rebench-V2 (tasks) | https://huggingface.co/datasets/nebius/SWE-rebench-V2 | — (tasks) | 20 langs incl. **PHP, TS, JS** | 32,079 tasks | CC-BY-4.0 | n/a | n/a | Task source for own TDD runs |
| TDAD runs (TDD-prompted agent) | https://github.com/pepealonso95/TDAD | Claude Code / Codex / mini-SWE-agent on SWE-bench Verified, incl. "TDD prompt" arm | Python | ~100 instances per arm | **No license** | **No** – only `predictions/*.jsonl` (patches) | n/a | Not usable for step replay |

## Q1: Which SWE-bench-family / OpenHands / SWE-agent trajectory datasets exist, with size, license, language?

### Takeaway
There are hundreds of thousands of permissively licensed agent trajectories, but almost all are **Python** (SWE-bench derivatives). The only sizeable public **TypeScript/JS** trajectories are the Multi-SWE-bench leaderboard dumps (CC0); **PHP** trajectories exist only implicitly in SWE-bench Multilingual leaderboard runs (43 PHP tasks: laravel, carbon, php-cs-fixer, phpspreadsheet) via the unlicensed experiments repo, and in SWE-chat's real-user sessions.

### Cited Findings
- nebius/SWE-agent-trajectories: 80,036 rows, CC-BY-4.0; columns `instance_id, model_name, target, trajectory, exit_status, generated_patch, eval_logs`; SWE-agent system prompt with a 100-line windowed file editor — [HF](https://huggingface.co/datasets/nebius/SWE-agent-trajectories)
- nebius/SWE-rebench-openhands-trajectories: 67,074 rows, CC-BY-4.0; columns include `trajectory, tools, model_patch, exit_status, resolved, gen_tests_correct, pred_passes_gen_tests`; trajectories are OpenAI tool_calls such as `str_replace_editor` — [HF](https://huggingface.co/datasets/nebius/SWE-rebench-openhands-trajectories)
- nvidia/SWE-Zero-openhands-trajectories: 318k OpenHands trajectories by Qwen3-Coder-480B, "Execution-free Fine-tuning", sourced only from MIT/Apache-2.0/BSD repos, CC-BY-4.0; per-row `license` field — [HF](https://huggingface.co/datasets/nvidia/SWE-Zero-openhands-trajectories), [tech report](https://arxiv.org/abs/2604.01496)
- nvidia/SWE-Hero-openhands-trajectories: 34,269 rows, CC-BY-4.0 — [HF](https://huggingface.co/datasets/nvidia/SWE-Hero-openhands-trajectories)
- SWE-Gym/OpenHands-SFT-Trajectories: 491 rows (split `train.success.oss`), MIT — [HF](https://huggingface.co/datasets/SWE-Gym/OpenHands-SFT-Trajectories); OpenHands-Sampled-Trajectories: 6,055 examples — [HF](https://huggingface.co/datasets/SWE-Gym/OpenHands-Sampled-Trajectories)
- SWE-bench/SWE-smith-trajectories: MIT; splits `tool` 24,100, `xml` 26,076, `ticks` 25,826 (same runs in three tool-call formats); `str_replace_editor` calls with `command/path` args — [HF](https://huggingface.co/datasets/SWE-bench/SWE-smith-trajectories); SWE-smith repo MIT — [GitHub](https://github.com/SWE-bench/SWE-smith)
- Kwai-Klear/SWE-smith-mini_swe_agent_plus-trajectories-66k: 65,994 rows, MIT; prompt requires "exactly ONE bash code block with ONE command" — [HF](https://huggingface.co/datasets/Kwai-Klear/SWE-smith-mini_swe_agent_plus-trajectories-66k)
- Multi-SWE-bench: 7 languages (Java, TS, JS, Go, Rust, C, C++), 1,632 instances; task schema has `fix_patch`, `test_patch`, `f2p_tests`, `p2p_tests` — [HF](https://huggingface.co/datasets/ByteDance-Seed/Multi-SWE-bench), [paper](https://arxiv.org/abs/2504.02605); harness repo Apache-2.0 — [GitHub](https://github.com/multi-swe-bench/multi-swe-bench); HF dataset card says `license: other` — [HF](https://huggingface.co/datasets/ByteDance-Seed/Multi-SWE-bench)
- Multi-SWE-bench_trajs: "all trajectories and logs generated by agents evaluated on the Multi-SWE-bench leaderboard", CC0-1.0, folders per language (c, c++, go, java, javascript, python, rust, typescript, mini, flash); `typescript/` has 37 zips (MSWE-agent, MagentLess, MopenHands, RepoRepair × many models), `javascript/` 36 — [HF](https://huggingface.co/datasets/ByteDance-Seed/Multi-SWE-bench_trajs)
- SWE-bench Multilingual: 300 tasks, MIT; repo mix includes laravel/framework 13, briannesbitt/carbon 10, php-cs-fixer 10, phpoffice/phpspreadsheet 10 (= 43 PHP), preactjs/preact 17, axios 6, babel 5, vuejs/core 5, docusaurus 5, three.js 3, immutable-js 2 — [HF](https://huggingface.co/datasets/SWE-bench/SWE-bench_Multilingual) (counted via datasets-server rows API)
- SWE-bench experiments repo: `evaluation/multilingual` has 14 submissions (all mini-SWE-agent v2, e.g. claude-4-5-opus, gpt-5-2-codex, gemini-3-5-flash); `evaluation/verified` has 182; trajectories downloadable via `python -m analysis.download_logs`, older ones on `s3://swe-bench-submissions/`; reasoning-trace format is intentionally "non-specific" (any text format) — [GitHub](https://github.com/SWE-bench/experiments). GitHub API reports **no license** for this repo — [GitHub API](https://api.github.com/repos/SWE-bench/experiments)
- SWE-PolyBench: 2,110 tasks (JS 1,017, TS 729, Py 199, Java 165), MIT; also PolyBench_500 and _Verified (394) — [HF](https://huggingface.co/datasets/AmazonScience/SWE-PolyBench); repo MIT — [GitHub](https://github.com/amazon-science/SWE-PolyBench)
- SWE-rebench-V2: 32,079 tasks in 20 languages incl. PHP, TypeScript, JS, CC-BY-4.0, per-instance repo license field — [HF](https://huggingface.co/datasets/nebius/SWE-rebench-V2), [paper](https://arxiv.org/abs/2602.23866). A strided 1,000-row sample gave ts 136, js 139, php 46 (my count via datasets-server).
- whitecircle GLM-5.1 Pi-agent traces: 7,777 successful trajectories, Python-only tasks from SWE-rebench-V2, Pi agent tools `bash, read, edit, write`; no license declared — [HF](https://huggingface.co/datasets/whitecircle/swe-rebench-v2-glm-5.1-pi-agent-successful-traces)
- SWE-smith-php exists but has only 1 row (task, not trajectories) — [HF](https://huggingface.co/datasets/SWE-bench/SWE-smith-php)

### Inferences
- For TS: Multi-SWE-bench_trajs (CC0) is the only directly usable public source; MopenHands zips should contain OpenHands `str_replace_editor` events (not opened — only the MSWE-agent zip was inspected).
- For PHP: no dedicated trajectory dataset. Options: (a) pull multilingual-split trajs from the experiments repo (license unclear, bash-only edits), (b) filter SWE-chat for PHP repos, (c) generate own runs on SWE-bench Multilingual PHP tasks / SWE-rebench-V2 PHP tasks with Claude Code + todd in shadow mode.

### Gaps
- No public trajectory dataset for SWE-PolyBench was found (leaderboard trajectories not located).
- Exact trajectory counts inside each Multi-SWE-bench zip other than the one inspected not computed.

## Q2: Public Claude Code / Aider / Codex CLI session transcripts

### Takeaway
SWE-chat (ODC-BY, gated) is the standout: ~18k **real** sessions from Claude Code, Codex and others, with raw per-session JSONL transcripts. Smaller Claude-Code-native sets exist but have missing or restrictive licenses. No curated Aider or Codex CLI dataset was found; Aider logs exist only scattered on GitHub.

### Cited Findings
- SWE-chat: "first large-scale dataset of real coding agent sessions collected from open-source developers in the wild", ~18,000 sessions, 229,000 user prompts, 2M tool calls; agents author virtually all committed code in 41% of sessions; users push back in 50% of turns — [arXiv 2604.20779](https://arxiv.org/abs/2604.20779) (COLM 2026)
- SWE-chat HF: ODC-BY, gated (agree to share contact info), ~47 GB; agents Claude Code, Codex, Gemini CLI, Cursor, OpenCode, Copilot CLI, Factory Droid, Pi, collected via Entire.io CLI; tables `conversations, sessions, session_logs, checkpoints, commits, repositories, subagent_tasks, ...`; `transcripts/` holds ~17.8k per-session JSONL files; tool-use rows have tool name, file path, command, input JSON; tool results truncated to 10 KB; v1 5,851 sessions (2026-04-29), v2 17,968 (2026-10-02) — [HF](https://huggingface.co/datasets/SALT-NLP/SWE-chat)
- liangzhidanta: GLM-5.3 driving **Claude Code 2.1.258** (Read/Edit/Bash/Grep) in Docker envs from SWE-smith, graded on F2P/P2P with cheating checks; card states "PRIVATE dataset ... see docs/LICENSE_NOTES.md before any redistribution", license `other` — [HF](https://huggingface.co/datasets/liangzhidanta/claude-code-glm53-swesmith-trajectories)
- nlile/misc-merged-claude-code-traces-v1: 32,133 deduplicated traces merged from archit11/* and robin0307/claude-code-mend etc.; fields `messages_json, tools_json, gitdiff, claude_log`; no license in card — [HF](https://huggingface.co/datasets/nlile/misc-merged-claude-code-traces-v1)
- crispwisp/wisp-claude-code-sessions: MIT, n<1K, mirrors `~/.claude/projects/` layout, one JSONL per session, mostly system config / computer-use benchmark — [HF](https://huggingface.co/datasets/crispwisp/wisp-claude-code-sessions)
- netpreme/coding_agent_traces: Claude Code harness on SWE-Bench Pro (Opus: 731) and Verified (gpt-oss-120b: 500); Opus split has only token counts (ISL/OSL), not content — [HF](https://huggingface.co/datasets/netpreme/coding_agent_traces)
- Many HF sets named "claude-fable-5-claude-code" etc. are distillation sets; e.g. armand0e/claude-fable-5-claude-code has 63 rows — [HF](https://huggingface.co/datasets/armand0e/claude-fable-5-claude-code). ratanon/claude-code is crawled docs, not sessions — [HF](https://huggingface.co/datasets/ratanon/claude-code)
- Codex CLI stores rollouts as JSONL under `~/.codex/sessions/` (date-partitioned) — [blog](https://codex.danielvaughan.com/2026/03/30/codex-cli-session-analytics-jsonl-rollout); no published HF dataset of Codex rollouts was found (HF search "codex-cli" returned only unrelated sets).
- GitHub code search finds 5,296 files named `.aider.chat.history.md` (2026-10-19, via `gh api search/code`) — [GitHub search](https://github.com/search?q=filename%3A.aider.chat.history.md&type=code); 1,632 committed `.jsonl` under `.claude/projects` paths — same method.
- Local verification (this machine's Claude Code transcripts, not a URL): Edit `toolUseResult` records carry `filePath, oldString, newString, originalFile, structuredPatch, replaceAll, userModified`; some Bash results carry `bashEditDiff`.

### Inferences
- Claude Code JSONL is the cheapest to replay: `tool_use` input is already the exact PreToolUse payload (`Edit{file_path, old_string, new_string}`, `Write{file_path, content}`, `Bash{command}`), and `originalFile` lets you reconstruct the before-file without checking out the repo (only for touched files; todd needs the full tree to run tests, so a repo checkout is still required).
- SWE-chat's `checkpoints`/`commits` tables likely allow pinning the repo state per session; this is the best "real-world false-block" corpus (real users, not benchmarks).
- Aider logs are markdown with SEARCH/REPLACE blocks; usable only after scraping, no license uniformity → low priority.

### Gaps
- Programming-language breakdown of SWE-chat repos not stated on the card (gated; not downloaded).
- Whether SWE-chat transcripts include full file contents (`originalFile`) after redaction is unverified.

## Q3: Which include test runs between edits; can edits map to Edit/Write/Bash hook payloads?

### Takeaway
Edit mapping is easy for OpenHands/SWE-smith (`str_replace_editor` ≈ Claude `Edit`/`Write`) and trivial for Claude Code JSONL; SWE-agent's line-range `edit` and mini-SWE-agent's bash edits need replay against a checked-out repo. Test runs between edits are **sparse** in benchmark trajectories (often reproduce scripts, not the project test runner) — but todd runs tests itself (Q4/Q5), so the dataset only needs to provide edits; red/green is recomputed by todd.

### Cited Findings
- OpenHands tool calls: `str_replace_editor` with `command` (`view`/`create`/`str_replace`/...) and `path` — [nebius HF rows](https://huggingface.co/datasets/nebius/SWE-rebench-openhands-trajectories), [SWE-smith HF](https://huggingface.co/datasets/SWE-bench/SWE-smith-trajectories)
- SWE-agent trajectories use `edit N:M` line-range commands and `create` (sampled row: 121 `edit ` occurrences, 2 pytest mentions) — [nebius HF](https://huggingface.co/datasets/nebius/SWE-agent-trajectories)
- Multi-SWE-bench TS (MSWE-agent × DeepSeek-R1 zip, 209 `.traj` files, my analysis): action counts edit 629, open 321, find_file 235, submit 196, create 79, yarn 37, npm 35, node 23; only **10/209** trajectories invoked jest/vitest/`npm test`/`yarn test`/mocha; avg 8.6 steps — [HF file](https://huggingface.co/datasets/ByteDance-Seed/Multi-SWE-bench_trajs/blob/main/typescript/20250329_MSWE-agent_DeepSeek-R1.zip)
- `.traj` top-level keys: `environment, trajectory, history, info` (same file).
- SWE-Zero trajectories are "execution-free" — [HF](https://huggingface.co/datasets/nvidia/SWE-Zero-openhands-trajectories)
- nebius OpenHands rows carry `resolved` and `gen_tests_correct` labels — [HF](https://huggingface.co/datasets/nebius/SWE-rebench-openhands-trajectories)

### Inferences
- Replay design: check out `base_commit` in the instance's Docker image (SWE-bench / Multi-SWE-bench / SWE-rebench provide images), apply each edit step, snapshot tree before/after, call `todd check before after`. Because todd is stateless (Q24) the exact hook JSON is optional; a thin adapter generating PreToolUse/PostToolUse JSON is only needed to test the plugin layer.
- Bash-only agents (mini-SWE-agent, many SWE-bench Multilingual runs) will all hit Q23 "code change by non-write tool → revert". That is a correct verdict, not a false block — but it means these datasets mostly test bypass detection, not R1–R5.
- Expected verdicts: almost no benchmark trajectory is TDD-shaped (edits prod first, adds tests rarely). Most will be *legitimately* blocked. To measure **false** blocks you need ground truth: (a) label a subset manually, (b) synthesise TDD-like trajectories by reordering: apply the task's `test_patch` one test at a time (red), then `fix_patch` hunks (green) — tasks with `test_patch`/`fix_patch`/`f2p_tests` (SWE-bench, Multi-SWE-bench, PolyBench, SWE-rebench-V2) enable this, (c) run Claude Code with a TDD skill under todd in shadow/log-only mode (Q29 debug JSONL log).
- Classification target for non-TDD trajectories: count first-violating rule (R1..R5, Q23 bypass, fake-it Q2, loop Q19) — gives a profile of how real agents deviate.

### Gaps
- Fraction of test-runner invocations in nebius/SWE-Gym OpenHands sets not measured at scale (only one row sampled each).

## Q4: Datasets of agents explicitly instructed to do TDD

### Takeaway
No public step-level trajectory dataset of agents explicitly told to follow red-green-refactor was found. Closest: TDAD (has a "TDD prompt" arm on SWE-bench Verified but publishes only patches, no license) and TDFlow (test-resolution workflow with human-written tests, not test-first by the agent).

### Cited Findings
- TDAD: adding "TDD procedural instructions without targeted test context increased regressions to 9.94%" vs 6.08% baseline; GraphRAG impact analysis cut regressions to 1.82% (Qwen3-Coder 30B, 100 instances) — [arXiv 2603.17973](https://arxiv.org/abs/2603.17973)
- TDAD repo has `benchmark_runs/*tdd_prompt*` and `analysis/first100_vanilla_tddprompt_graphrag_comparison.csv`, but the tree contains only `predictions/*.jsonl` and evaluations — 0 files matching "traj"; GitHub API reports no license — [GitHub](https://github.com/pepealonso95/TDAD)
- TDFlow: sub-agents propose/debug/revise patches to pass given human-written tests; 88.8% SWE-Bench Lite, 94.3% Verified; 7 instances of test hacking in 800 runs — [arXiv 2510.23761](https://arxiv.org/abs/2510.23761)
- TDD-Agent: prompts model to generate tests first, then dual-track refinement; evaluated on LiveCodeBench/RepoEval (function-level, not agent tool trajectories) — [arXiv 2608.16742](https://arxiv.org/abs/2608.16742)
- GTDD: separate testing agent generates adversarial inputs after each implementation — [arXiv 2610.02952](https://arxiv.org/abs/2610.02952)
- Survey of test-driven LLM SE approaches incl. agent skills — [arXiv 2609.12012](https://arxiv.org/abs/2609.12012)

### Inferences
- todd's "should-allow" corpus must be generated: (1) synthetic reordering of gold `test_patch`+`fix_patch` (deterministic, cheap, all languages incl. PHP/TS via SWE-bench Multilingual / Multi-SWE-bench / SWE-rebench-V2), (2) live Claude Code runs with a TDD skill (e.g. mattpocock `tdd` skill) with todd in log-only mode. Benchmark trajectories serve as the "should-classify/block" corpus and for bypass detection.
- TDAD's finding that TDD prompting alone increases regressions supports enforcing via tooling rather than prompts (relevant framing for todd).

### Gaps
- No search of Zenodo/figshare for replication packages of TDD-agent studies (WebSearch was rate-limited for part of this session).
- No dataset of human TDD sessions at keystroke/IDE level (e.g., Besouro/Zorro-style) was searched here; covered by other research notes.

## Recommended shortlist (effort ascending)

1. **SWE-chat** (ODC-BY, gated) — real Claude Code/Codex JSONL; best for false-block rate on real usage; filter to PHP/TS repos. Effort: medium (JSONL → payloads trivial; repo state reconstruction via commits/checkpoints).
2. **Multi-SWE-bench_trajs TS/JS** (CC0) — MopenHands zips map `str_replace_editor`→Edit/Write; Docker images available. Effort: medium.
3. **nebius/SWE-rebench-openhands-trajectories** (CC-BY-4.0, 67k, Python) — for the Python phase (Q36/Q38); has resolved/test labels. Effort: low-medium.
4. **Synthetic TDD replays** from SWE-bench Multilingual (43 PHP tasks), Multi-SWE-bench TS, SWE-PolyBench TS (729), SWE-rebench-V2 (PHP/TS) gold patches — ground-truth "allow" corpus. Effort: medium (split test_patch per test, fix_patch per hunk; may need fake-it step to satisfy Q2).
5. Avoid for redistribution/CI fixtures: SWE-bench experiments repo, TDAD, nlile merged set, whitecircle (no license); liangzhidanta (self-declared private).
