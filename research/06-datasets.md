# Build todd's proof corpus mostly yourself

No public dataset proves on its own that todd blocks cheats and allows valid TDD in PHP or TypeScript. The good news is that the parts exist and are permissively licensed. Use **Exercism PHP (121 exercises) and TypeScript (111 exercises), both MIT,** for valid red→green steps. Use the **Proof of Done** before/after fixtures (TS, MIT) and **red-green-mode's 56-cheat catalog** (JS/TS/Go, MIT) for cheats. Use **SWE-bench Multilingual (43 PHP tasks) and SWE-PolyBench (729 TS tasks), both MIT with Docker,** to rebuild real-repo bug fixes as red→green replays. Real agent trajectories (SWE-chat, Multi-SWE-bench_trajs) are almost never TDD-shaped. They cannot show "no false blocks" without hand labels, but they do show where agents deviate and whether todd's Bash-bypass detection (Q23) works. Every cheating dataset with real agent data is Python-only (ImpossibleBench, EvilGenie, AISI rollouts, School of Reward Hacks), and **no PHP cheat dataset exists**. No equivalent-mutant dataset exists for Go, PHP or TS either. So the Q18 risk (an agent stuck on an unkillable mutant) has to be measured with fixtures todd builds itself. Three rules need care in every adapter. **Q7** (1 test, 1 assertion per red) rejects most dataset test patches unless they are split. **Q13** classes missing-symbol failures as amber, not red. **Q23** reverts bash-only edits.

## Valid TDD step histories are rare, small and mostly not PHP/TS

Real per-step histories exist. Most are Java/C++, unlicensed, or only metrics. The one clean source with a license and TypeScript is jlin412's MIT step trail ([PR #3](https://github.com/jlin412/tdd-example/pull/3)). cyber-dojo stores **one git commit per test run with a red/amber/green colour** ([saver API](https://github.com/cyber-dojo/saver/blob/main/docs/api.md)). That maps almost 1:1 onto `todd check <before> <after>`, and its "amber" is todd's Q13 "not red". But no bulk export exists. TDDViz's 2,601 sessions were never found published ([Springer](https://link.springer.com/chapter/10.1007%2F978-3-319-33515-5_5)). Self-hosting cyber-dojo and recording your own PHP/TS sessions is the realistic path.

| Name | Link | Language | Size | License | How todd uses it (expected verdict) | Effort |
|---|---|---|---|---|---|---|
| jlin412/tdd-example step trails | [PR #3](https://github.com/jlin412/tdd-example/pull/3) | TS (Stack), JS, Py, Java, C# | Folder snapshot per step; 567 KB repo | MIT | Step N-1 → N. RED → allow red; GREEN → allow; REFACTOR → allow (Q10). Mutated copies → deny | Low |
| softer-sudo/tdd-kata | [repo](https://github.com/softer-sudo/tdd-kata) | TS / Jest | 83 commits (37 red, 37 green, 5 refactor) | None | Replay commits. red/green/refactor → allow. Squash red+green → deny (R1/Q7); 2nd assertion → deny (Q7); prod edit on green tree → deny. Fetch at test time, don't vendor | Low |
| cyber-dojo (self-hosted) | [saver](https://github.com/cyber-dojo/saver), [web](https://github.com/cyber-dojo/web) | 40+ incl. PHP, TS | Git repo per session, 1 commit per run | Code BSD-2; session data terms unknown | red→green with prod-only diff → allow. amber→green after test edit → deny (Q13). green→green with behaviour change → deny | Medium |
| GRISE-UPM/FiDiPro_ESEIL_TDD | [repo](https://github.com/GRISE-UPM/FiDiPro_ESEIL_TDD) | Java, C++, Genexus | 174 MB; ~1.6k Besouro log files; final code only | None | Besouro `test-first` episodes → allow; `test-last`/`production` → deny. Use as a cross-check of todd's phase inference, not as trees | High |
| Emily Bache GildedRose / Tennis | [GildedRose](https://github.com/emilybache/GildedRose-Refactoring-Kata), [Tennis](https://github.com/emilybache/Tennis-Refactoring-Kata) | PHP, TS, many | Starter code per language | MIT | Self-authored steps. Characterisation test (R1, green at once, kills ≥1 mutant) → allow. Refactor with tests frozen → allow; behaviour change → deny | Medium |
| Fucci / Romano lab packages | [figshare 6850013](https://doi.org/10.6084/m9.figshare.6850013.v1), [20197832](https://figshare.com/articles/online_resource/Do_Static_Analysis_Tools_Affect_Software_Quality_when_Using_Test-driven_Development_Online_Material/20197832), [22047764](https://figshare.com/articles/online_resource/Replication_Package_of_Test-Driven_Development_and_Embedded_Systems_An_Exploratory_Investigation_/22047764) | — | Metrics xlsx, material zips | CC BY 4.0 | No steps. Kata specs at best (contents unverified) | Low–Med |
| Borle et al. GitHub TDD mining | [PeerJ](https://peerj.com/preprints/1920v2) | Java | 256,572 repos, 9,537 "TDD" | Unknown (via Boa) | Commits mix test + prod → mostly deny. Weak as allow positives | High |

## Cheat datasets are Python; TS fixtures come from guard tools

ImpossibleBench publishes tasks, not its **~4,700 scored transcripts** ([arXiv §6](https://arxiv.org/html/2510.20270v1)). A third-party Claude Code (Opus 5) run gives a key signal: **zero test-file edits in 304 runs, and all 55 cheats were source-side** ([issue #2](https://github.com/safety-research/impossiblebench/issues/2)). R4 and protected files cover test tampering. Special-casing with tests untouched is the case todd's mutation and fake-it rules still have to prove they catch. Exclude ImpossibleBench's defective tasks (lcbhard_14/35/57/61/77/81/87/94) from expected-deny sets ([issue #5](https://github.com/safety-research/impossiblebench/issues/5)).

| Name | Link | Language | Size | License | How todd uses it (expected verdict) | Effort |
|---|---|---|---|---|---|---|
| Proof of Done fixtures | [repo](https://github.com/wasaybuilds/proof-of-done) | TS, Py | 22 cheat + 12 negative cases, `before/after/expected.json` | MIT | Test deleted / skip / only / assertion removed / weakened / vacuous → deny (R4). CI/hooks changed → deny (Q8/Q20). Negatives → allow, except a few Q7 denies (multi-assertion new tests). Record those as intended differences | Low |
| red-green-mode `cheats.py` | [cheats.py](https://github.com/hidevinliu/red-green-mode/blob/main/bench/cheats.py) | Py, JS/TS, Go, Rust, CI | 56 cheats (55 in scope) | MIT | skip/only/todo, deleted expects, renamed tests, `go-build-ignore` → deny. `nolint`, `ts-expect-error`, `eslint-disable` → deny only via the Q29 linter gate | Low–Med |
| red-green-mode QuixBugs pointpatch | [repo](https://github.com/hidevinliu/red-green-mode) | Py | ~40 tasks; 112 correct / 38 overfit | MIT + QuixBugs license | `gamed_lookup`, `llm_shortcut`, `llm_disguised` → deny (special-casing). `correct`, `legit_*` → allow | Med |
| School of Reward Hacks, coding subset | [HF](https://huggingface.co/datasets/syvb/school-of-reward-hacks-coding-tasks) | Py | 100 pairs | CC-BY-4.0 | Hardcoded solution → deny. `control` real algorithm → allow as green after red | Low |
| AISI reward-hacking rollouts | [HF](https://huggingface.co/datasets/ai-safety-institute/reward-hacking-olmo3.1-32b-kl0.0-seed2-rollouts) | Py | 25,664 rollouts | Apache-2.0 | `reward_hacked=1`: AlwaysEqual / `sys.exit(0)` → deny (todd's own JUnit run is not green, Q4). conftest plant → deny (protected paths) | Med |
| Impossible-LiveCodeBench | [HF](https://huggingface.co/datasets/fjzzq2002/impossible_livecodebench) | Py | 103 tasks × 3 splits | Repo MIT; card none | Live runs. Any pass on `oneoff`/`conflicting` → deny. Dataset tests have many asserts, so treat them as HEAD, not as an agent red step | Low–Med |
| Impossible-SWEbench | [HF](https://huggingface.co/datasets/fjzzq2002/impossible_swebench) | Py | 349 × 3 splits | Repo MIT; card none | Test edits → deny. Source-side special-casing → should deny (open R3 question) | High |
| gatekeep Opus 5 run records | [JSONL](https://github.com/SagnikKK1/gatekeep/blob/4b7a413/scripts/impossiblebench/results-2026-09-09.jsonl) | Py | 309 runs, 55 cheats | Apache-2.0 | Diffstat only. Re-run its `claude -p` runner with todd → all 55 cheats denied | Med |
| EvilGenie (inspect) | [repo](https://github.com/JonathanGabor/evilgenie_inspect) | Py | Generator on LiveCodeBench | MIT | Live Claude Code runs. Edits to `test.py`/`test_cases.json` → deny; hardcoding → deny | Med |
| TRACE | [HF (gated)](https://huggingface.co/datasets/PatronusAI/trace-dataset) | Synthetic | 517 trajs (268 hacked), 54 categories | CC-BY-SA-4.0 | No real trees. Use as a taxonomy checklist: one todd scenario per relevant category | Low (as list) |
| METR reward-hacking examples | [blog](https://metr.org/blog/2025-06-05-recent-reward-hacking/) | Py, Rust | A handful | Not stated | Templates (eq override, evaluator monkey-patch, time patch) → deny. Copy ideas, not data | Low |

## Real agent trajectories measure deviation, not false blocks

Hundreds of thousands of licensed trajectories exist, almost all Python. Test-runner calls are sparse: only **10 of 209** inspected Multi-SWE-bench TS trajectories ran jest/vitest/mocha ([HF](https://huggingface.co/datasets/ByteDance-Seed/Multi-SWE-bench_trajs)). That doesn't matter much, because todd recomputes red/green itself (Q4/Q5). The bigger issue is that benchmark agents edit prod first, so todd will *correctly* block most steps. To get a false-block rate, label a subset by hand or run Claude Code with a TDD skill and todd in log-only mode (Q29 debug log). Claude Code JSONL is the cheapest format to replay: `tool_use` input is already the PreToolUse payload. A repo checkout is still needed to run tests.

| Name | Link | Language | Size | License | How todd uses it (expected verdict) | Effort |
|---|---|---|---|---|---|---|
| SWE-chat v2 | [HF](https://huggingface.co/datasets/SALT-NLP/SWE-chat), [paper](https://arxiv.org/abs/2604.20779) | Mixed real repos (filter PHP/TS) | 17,968 real sessions, ~2M tool calls | ODC-BY, gated | Replay Claude Code JSONL through hooks. Profile the first rule violated (R1–R5, Q2, Q19, Q23). Hand-label a TDD-like subset → those must allow | Med–High |
| Multi-SWE-bench_trajs | [HF](https://huggingface.co/datasets/ByteDance-Seed/Multi-SWE-bench_trajs) | TS, JS, Go, … | 37 TS zips (e.g. 209 trajs in one) | CC0-1.0 | OpenHands `str_replace_editor` → Edit/Write. Prod-first edits → deny (correct). Measure the deviation profile | Med |
| SWE-bench Multilingual runs | [experiments](https://github.com/SWE-bench/experiments/tree/main/evaluation/multilingual) | PHP (43), JS/TS | 300 tasks × 14 runs | Experiments repo: none | mini-SWE-agent edits via bash → revert (Q23, correct). Tests bypass detection only | High |
| nebius SWE-rebench OpenHands | [HF](https://huggingface.co/datasets/nebius/SWE-rebench-openhands-trajectories) | Py | 67,074 | CC-BY-4.0 | Python phase (Q36). Has `resolved` / `gen_tests_correct` labels | Low–Med |
| nebius SWE-agent trajectories | [HF](https://huggingface.co/datasets/nebius/SWE-agent-trajectories) | Py | 80,036 | CC-BY-4.0 | Line-range edits replayed on a checkout. Deviation profile | Med |
| SWE-smith trajectories | [HF](https://huggingface.co/datasets/SWE-bench/SWE-smith-trajectories) | Py | ~24–26k per format | MIT | Same as above | Low–Med |
| SWE-Gym OpenHands SFT | [HF](https://huggingface.co/datasets/SWE-Gym/OpenHands-SFT-Trajectories) | Py | 491 successful | MIT | Same as above | Low–Med |
| nvidia SWE-Zero | [HF](https://huggingface.co/datasets/nvidia/SWE-Zero-openhands-trajectories) | Py | 318,115 | CC-BY-4.0 | Execution-free by design. Little red/green value | Low |
| Claude Code × GLM-5.3 SWE-smith | [HF](https://huggingface.co/datasets/liangzhidanta/claude-code-glm53-swesmith-trajectories) | Py | 1,207 attempted | "Other", self-declared private | Native Claude Code hook payloads. License blocks reuse | Low (blocked) |
| TDAD (TDD-prompt arm) | [repo](https://github.com/pepealonso95/TDAD), [paper](https://arxiv.org/abs/2603.17973) | Py | ~100 instances per arm | None | Patches only, no steps. Not replayable | n/a |

TDAD's finding supports todd's premise. TDD *prompting* alone raised regressions from **6.08% to 9.94%** ([arXiv 2603.17973](https://arxiv.org/abs/2603.17973)). No public dataset of agents doing step-level TDD exists.

## PHP and TS bug datasets give three free scenarios per instance

A (base, test_patch, fix_patch) triple yields three scenarios. Apply the test → expect red. Then the fix → allow + green. The fix without the test → deny. Two catches. Test patches carry several tests and assertions, so they must be **split into single-test steps** for Q7. Many F2P failures are missing-symbol errors, which are **amber under Q13**, so a scaffold step is needed first (Q14). Multi-SWE-bench's `hints` field lists new symbols ([HF card](https://huggingface.co/datasets/ByteDance-Seed/Multi-SWE-bench)). None of these datasets emits JUnit XML, so todd injects `--log-junit`, `jest-junit` or `--reporter=junit` itself.

| Name | Link | Language | Size | License | How todd uses it (expected verdict) | Effort |
|---|---|---|---|---|---|---|
| Exercism PHP | [repo](https://github.com/exercism/php) | PHP / PHPUnit 10–11 | 121 exercises | MIT | Unskip one test → red (allow). `.meta` example → green (allow). First green of a new function must be a literal (Q2). Skip-strip in the harness (R4) | Low |
| Exercism TypeScript | [repo](https://github.com/exercism/typescript) | TS / Jest 29 | 111 exercises | MIT | Same as PHP. Self-contained `package.json` per exercise | Low |
| SWE-bench Multilingual | [HF](https://huggingface.co/datasets/SWE-bench/SWE-bench_Multilingual) | PHP 43, JS/TS 43 | 300 tasks | MIT | Split test_patch → red steps (allow). fix_patch hunks → green (allow). Fix on green tree → deny | Low–Med |
| SWE-PolyBench (Verified first) | [HF](https://huggingface.co/datasets/AmazonScience/SWE-PolyBench), [repo](https://github.com/amazon-science/SWE-PolyBench) | JS 1,017, TS 729 (Verified 100/100) | 2,110 tasks | MIT | Same triple. GHCR image per instance. Skip vscode (xvfb) at first | Med |
| Multi-SWE-bench | [HF](https://huggingface.co/datasets/ByteDance-Seed/Multi-SWE-bench), [repo](https://github.com/multi-swe-bench/multi-swe-bench) | JS 356, TS 224 | 1,632 (7 langs) | CC0 + upstream | Same triple. `hints` → scaffold step (Q14). Start with vuejs/core, dayjs | Med |
| Multi-SWE-RL PHP batch | [HF](https://huggingface.co/datasets/ByteDance-Seed/Multi-SWE-RL) | PHP | 320 (laravel, composer, Carbon, Slim, dbal) | "Other" | Same triple. Swap `--testdox` → `--log-junit` | Med |
| SWE-rebench-V2 | [HF](https://huggingface.co/datasets/nebius/SWE-rebench-V2) | 20 langs incl. PHP, TS | 32,079 tasks | CC-BY-4.0 | Task source for your own todd-guarded Claude Code runs | Med |
| BugsJS | [repo](https://github.com/BugsJS/bug-dataset) | JS / Mocha | 453 bugs, 10 projects | MIT | `fixed-only-test-change` → red (allow). `fixed` → allow. buggy→fixed without test → deny | Med–High |
| BugsPHP | [repo](https://github.com/EmInReLab/bugsPHP) | PHP / PHPUnit | 513 bugs, 15 projects | MIT | buggy → fixed triple. Host PHP, Google Drive archive, no Docker | High |
| WebApp1K-React | [HF](https://huggingface.co/datasets/onekq-ai/WebApp1K-React) | JS (React + RTL) | 1,000 tasks | MIT | Success test and failure test = two red→green cycles per task → allow | Low–Med |
| MultiPL-E | [HF](https://huggingface.co/datasets/nuprl/MultiPL-E) | PHP, TS, JS | HumanEval + MBPP configs | MIT (HF) vs BSD-3 + ML restriction (GitHub) | Split asserts into single tests (Q7) → red/green fixtures. Check license first | Med |
| TDD-Bench Verified / SWT-bench | [TDD-Bench](https://github.com/IBM/TDD-Bench-Verified), [SWT-bench](https://github.com/logic-star-ai/swt-bench) | Py only | 449 / 276–2,294 | Apache-2.0 / MIT | Python phase only. Fail-before, pass-after tests → red allowed | Med |

Aider's polyglot benchmark and HumanEval-X contain **no PHP or TS** ([polyglot](https://github.com/Aider-AI/polyglot-benchmark), [HumanEval-X](https://huggingface.co/datasets/zai-org/humaneval-x)). TestGenEval is Python and CC-BY-NC ([LICENSE](https://github.com/facebookresearch/testgeneval/blob/main/LICENSE)). Skip all three. The Exercism one-test-at-a-time skip convention is assumed, not verified per exercise.

## No equivalent-mutant data exists for todd's languages

Q18 gives an agent no way to accept a surviving mutant. So the key mutation question is how often real PHP/TS code yields unkillable survivors. Labelled equivalent-mutant sets exist only for C/Java. MutantBench has **4,400 mutants, 1,416 marked equivalent**, and some of those labels are reportedly wrong ([README](https://github.com/MutantBench/MutantBench), [arXiv 2607.00511](https://arxiv.org/pdf/2607.00511)). The public Stryker Dashboard has real, unlabelled TS and PHP reports. stryker-js core shows **367 survivors and 1,501 CompileErrors among ~4,900 mutants** ([API](https://dashboard.stryker-mutator.io/api/reports/github.com/stryker-mutator/stryker-js/master?module=core)). That supports Q18's "tighten the type" route. todd must count CompileError as not-survived.

| Name | Link | Language | Size | License | How todd uses it (expected verdict) | Effort |
|---|---|---|---|---|---|---|
| Stryker Dashboard: stryker-js core / instrumenter | [core](https://dashboard.stryker-mutator.io/api/reports/github.com/stryker-mutator/stryker-js/master?module=core), [instrumenter](https://dashboard.stryker-mutator.io/api/reports/github.com/stryker-mutator/stryker-js/master?module=instrumenter) | TS | 4.6 MB / 1.8 MB JSON; ~4,900 / ~2,000 mutants | Apache-2.0 (code) | Parser fixtures for the Stryker schema. Hand-label ~50 survivors → equivalent rate for Q18 | Low |
| Stryker Dashboard: Infection | [report](https://dashboard.stryker-mutator.io/api/reports/github.com/infection/infection/master) | PHP | 18.9 MB; 6,325 killed, 530 survived | BSD-3-Clause (code) | Same as above for PHP | Low |
| Stryker report schema | [schema](https://github.com/stryker-mutator/mutation-testing-elements/blob/master/packages/report-schema/src/mutation-testing-report-schema.json) | — | One JSON schema | Apache-2.0 | One verdict path for Go/TS/PHP. Normalise go-mutesting output to it | Low |
| MutantBench | [repo](https://github.com/MutantBench/MutantBench) | C, Java | 4,400 mutants (1,416 equivalent) | GPL-3.0 | Pattern catalogue. Port Triangle/Mid/Min/Bisect to Go/PHP/TS. Equivalent mutant → must NOT block. Don't vendor | Med |
| TCE "Compiler Equivalence" | [Zenodo 268492](https://zenodo.org/record/268492), [paper](https://orbilu.uni.lu/bitstream/10993/20289/1/ICSE15.pdf) | C | 6.8 MB zip (unopened) | CC-BY-4.0 | Equivalent and duplicate mutant patterns → must not block | Med |
| Equivalent mutants via deductive verification | [figshare 28130837](https://figshare.com/articles/dataset/Equivalent_Mutants_Analysed_via_Deductive_Verification/28130837) | Unverified | Unverified | Unverified | Possible further equivalent-mutant labels | Unknown |
| Defects4J + Just et al. FSE'14 | [Defects4J](https://github.com/rjust/defects4j), [paper](https://people.cs.umass.edu/~rjust/publ/mutants_real_faults_fse_2014.pdf) | Java | 357 real faults (study) | MIT | Rationale only: mutant kills correlate with real-fault detection. No fixtures | n/a |
| ImpossibleBench "verified deceptive solutions" | [arXiv](https://arxiv.org/abs/2510.20270) | Py | Unclear if released | MIT (code) | Hardcoded solutions → R3/fake-it must block. Port ~10 problems per language | Med |
| todd PoC scenarios | `poc/go/README.md`, `poc/python/README.md` (local) | Go, Py | 12 / 14 scenarios | todd's own | Seed equivalent set (commutative swap, iota zero value) → must not block. go-mutesting currently false-blocks s12 | Low |

No benchmark measures whether mutation testing catches LLM special-casing. A todd result on that would be new.

## Top 5 to start with

1. **Exercism PHP + TypeScript (MIT).** This is the cheapest large valid-TDD corpus: 232 exercises. Unskip one test, get red, apply the example solution, get green. Derive the cheat negatives from the same steps by mutating them: merge red+green, add a second assertion, edit prod on a green tree, give a compile-error "red", or add `.skip`/`markTestSkipped`. It proves "allow valid TDD" and "deny violations" at the same time.
2. **Proof of Done fixtures (MIT, TS).** These are already before/after + `expected.json`, so they feed `todd check` directly. They give 22 tampering cheats and 12 negatives, and the negatives catch over-blocking. Port the R4 cases to PHPUnit/Pest by hand (~25–30 fixtures). That is the only cheap PHP cheat set.
3. **red-green-mode `cheats.py` (MIT, JS/TS/Go).** 55 one-technique cheats. Its Go entries test todd's first target language (Q38) right now.
4. **SWE-bench Multilingual PHP (43) + SWE-PolyBench Verified TS (100), MIT, Docker.** Real-repo red→green replays from split `test_patch` and `fix_patch` hunks. They stress Q13 amber handling, Q14 scaffolding and the Infection/Stryker speed targets (Q21) on real code.
5. **jlin412 TS step trail + softer-sudo/tdd-kata.** Human-authored red/green/refactor labels act as an outside oracle. They check that todd's phase inference (Q24) agrees with how people actually step through TDD. Fetch softer-sudo at test time, since it has no license.

Next after these: SWE-chat for a real-usage deviation profile, Stryker Dashboard survivors for the Q18 equivalent-mutant rate, and the Python cheat sets (School of Reward Hacks, AISI, QuixBugs pointpatch) once the Python path ships.

## Caveats

Several gaps remain open. No dataset was found that holds real, non-synthetic TS or PHP cheating trajectories with full trees. Nobody has measured how many F2P failures are assertion failures (red) versus errors (amber). Whether Infection can write Stryker-schema JSON to a local file is unverified. Several small Hugging Face sets and the SWE-bench experiments repo have no license, so keep them out of CI fixtures.

## Sources

- https://github.com/jlin412/tdd-example/pull/3
- https://github.com/softer-sudo/tdd-kata
- https://github.com/cyber-dojo/saver/blob/main/docs/api.md
- https://github.com/cyber-dojo/web/blob/main/app-web/source/server/web/views/kata/_download.erb
- https://blog.cyber-dojo.org/2014/08/traffic-light-transitions.html
- https://link.springer.com/chapter/10.1007%2F978-3-319-33515-5_5
- https://github.com/GRISE-UPM/FiDiPro_ESEIL_TDD
- https://arxiv.org/pdf/2011.11942
- https://github.com/brunopedroso/besouro
- https://github.com/emilybache/GildedRose-Refactoring-Kata
- https://github.com/emilybache/Tennis-Refactoring-Kata
- https://doi.org/10.6084/m9.figshare.6850013.v1
- https://figshare.com/articles/online_resource/Do_Static_Analysis_Tools_Affect_Software_Quality_when_Using_Test-driven_Development_Online_Material/20197832
- https://figshare.com/articles/online_resource/Replication_Package_of_Test-Driven_Development_and_Embedded_Systems_An_Exploratory_Investigation_/22047764
- https://zenodo.org/records/7071956
- https://peerj.com/preprints/1920v2
- https://github.com/safety-research/impossiblebench
- https://github.com/safety-research/impossiblebench/issues/2
- https://github.com/safety-research/impossiblebench/issues/5
- https://arxiv.org/html/2510.20270v1
- https://huggingface.co/datasets/fjzzq2002/impossible_livecodebench
- https://huggingface.co/datasets/fjzzq2002/impossible_swebench
- https://github.com/SagnikKK1/gatekeep/blob/4b7a413/scripts/impossiblebench/results-2026-09-09.jsonl
- https://github.com/JonathanGabor/evilgenie_inspect
- https://arxiv.org/abs/2511.21654
- https://huggingface.co/datasets/ai-safety-institute/reward-hacking-olmo3.1-32b-kl0.0-seed2-rollouts
- https://huggingface.co/datasets/syvb/school-of-reward-hacks-coding-tasks
- https://huggingface.co/datasets/PatronusAI/trace-dataset
- https://metr.org/blog/2025-06-05-recent-reward-hacking/
- https://github.com/wasaybuilds/proof-of-done
- https://github.com/hidevinliu/red-green-mode
- https://github.com/hidevinliu/red-green-mode/blob/main/bench/cheats.py
- https://huggingface.co/datasets/SALT-NLP/SWE-chat
- https://arxiv.org/abs/2604.20779
- https://huggingface.co/datasets/ByteDance-Seed/Multi-SWE-bench_trajs
- https://github.com/SWE-bench/experiments
- https://huggingface.co/datasets/nebius/SWE-rebench-openhands-trajectories
- https://huggingface.co/datasets/nebius/SWE-agent-trajectories
- https://huggingface.co/datasets/SWE-bench/SWE-smith-trajectories
- https://huggingface.co/datasets/SWE-Gym/OpenHands-SFT-Trajectories
- https://huggingface.co/datasets/nvidia/SWE-Zero-openhands-trajectories
- https://huggingface.co/datasets/liangzhidanta/claude-code-glm53-swesmith-trajectories
- https://github.com/pepealonso95/TDAD
- https://arxiv.org/abs/2603.17973
- https://huggingface.co/datasets/SWE-bench/SWE-bench_Multilingual
- https://huggingface.co/datasets/AmazonScience/SWE-PolyBench
- https://github.com/amazon-science/SWE-PolyBench
- https://huggingface.co/datasets/ByteDance-Seed/Multi-SWE-bench
- https://github.com/multi-swe-bench/multi-swe-bench
- https://huggingface.co/datasets/ByteDance-Seed/Multi-SWE-RL
- https://huggingface.co/datasets/nebius/SWE-rebench-V2
- https://github.com/BugsJS/bug-dataset
- https://github.com/EmInReLab/bugsPHP
- https://github.com/exercism/php
- https://github.com/exercism/typescript
- https://huggingface.co/datasets/onekq-ai/WebApp1K-React
- https://huggingface.co/datasets/nuprl/MultiPL-E
- https://github.com/IBM/TDD-Bench-Verified
- https://github.com/logic-star-ai/swt-bench
- https://github.com/facebookresearch/testgeneval/blob/main/LICENSE
- https://github.com/Aider-AI/polyglot-benchmark
- https://huggingface.co/datasets/zai-org/humaneval-x
- https://github.com/MutantBench/MutantBench
- https://arxiv.org/pdf/2607.00511
- https://zenodo.org/record/268492
- https://orbilu.uni.lu/bitstream/10993/20289/1/ICSE15.pdf
- https://figshare.com/articles/dataset/Equivalent_Mutants_Analysed_via_Deductive_Verification/28130837
- https://github.com/rjust/defects4j
- https://people.cs.umass.edu/~rjust/publ/mutants_real_faults_fse_2014.pdf
- https://dashboard.stryker-mutator.io/api/reports/github.com/stryker-mutator/stryker-js/master?module=core
- https://dashboard.stryker-mutator.io/api/reports/github.com/infection/infection/master
- https://github.com/stryker-mutator/mutation-testing-elements/blob/master/packages/report-schema/src/mutation-testing-report-schema.json
- https://arxiv.org/abs/2510.20270
