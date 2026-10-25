# PHP and TypeScript/JavaScript bug and test datasets for validating todd

Context: todd decides red (assertion failure) / amber (compile error, crash, zero tests) / green, and allows a prod edit only when the BEFORE tree is red (00-decisions.md, Q13, Q17, Q4: todd parses JUnit XML). A bug dataset with a (test_patch, fix_patch, base_commit) triple gives three scenarios per instance:
1. apply test_patch on base → expect **red** (F2P tests fail on an assertion) — or amber, which shows where todd's red/amber split needs care;
2. then apply fix_patch → expect **allow + green**;
3. apply fix_patch with no test first (tree green) → expect **deny**.

Counts below were checked on 2026-10-19 via GitHub API, Hugging Face API, datasets-server statistics, or by counting JSONL lines.

## Real-bug datasets (bug → failing test → fix): BugsJS, BugsPHP, Multi-SWE-bench, SWE-PolyBench, SWE-bench Multilingual

### Takeaway
For TS/JS, **SWE-PolyBench** (1,017 JS + 729 TS, MIT, a pre-built Docker image for each instance) and **Multi-SWE-bench** (356 JS + 224 TS, CC0, Docker) are the best fit: each has test_patch/fix_patch plus F2P/P2P lists. For PHP, the options are the **SWE-bench Multilingual** PHP subset (43 tasks, MIT, Docker), **Multi-SWE-RL's PHP batch** (320 instances from 5 repos, with a Multi-SWE-bench Docker harness for PHPUnit) and **BugsPHP** (513 bugs, MIT, no Docker, the archive is on Google Drive). **BugsJS** (453 bugs, MIT, Mocha) has exactly the "buggy / fixed-only-test-change / fixed" versions todd needs, but it is old (last push 2019) and has no Docker. None of these datasets emits JUnit XML natively: all of them parse console or JSON output.

### Cited Findings
**BugsJS** — https://github.com/BugsJS/bug-dataset
- License MIT; last push 2019-11-27 — [GitHub API repos/BugsJS/bug-dataset](https://github.com/BugsJS/bug-dataset)
- 453 real, manually validated JS bugs from 10 server-side projects (~444k LOC); published at ICST 2019 — [BugsJS publication page](https://www.inf.u-szeged.hu/~ferenc/publication/gvs19)
- Projects: Bower, ESLint, Express, Hessian.js, Hexo, Karma, Mongoose, Node-redis, Pencilblue, Shields. Unique IDs per project in `*_bugs.csv`: Bower 3, Eslint 333, Express 27, Hessian.js 9, Hexo 12, Karma 22, Mongoose 29, Node-redis 7, Pencilblue 7, Shields 4 (total 453) — [Projects dir](https://github.com/BugsJS/bug-dataset/tree/master/Projects)
- Revisions: `buggy`, `fixed-only-test-change` (only the new tests applied to the buggy revision) and `fixed` (cleaned fix plus tests); CLI `python3 main.py -p Bower -b 1 -t checkout -v fixed` — [README](https://github.com/BugsJS/bug-dataset)
- Test commands are Mocha with `--reporter json`, and each bug lists its Node version, e.g. Express: `node_modules/.bin/_mocha --require test/support/env --reporter json test/ test/acceptance/` — [Express_commands.csv](https://github.com/BugsJS/bug-dataset/blob/master/Projects/Express/Express_commands.csv)
- Node-redis tests need IPv6; ESLint per-test coverage data is 3 GB, stored separately — [README](https://github.com/BugsJS/bug-dataset)
- Each project is a fork with one branch per bug (e.g. `BugsJS/express`, MIT) — [GitHub BugsJS/express](https://github.com/BugsJS/express)

**BugsPHP** — https://github.com/EmInReLab/bugsPHP (the old `BugsPHP/bugsphp` URL redirects here)
- License MIT; 513 test bugs from 15 projects: symfony 188, laravel/framework 94, PHP-CS-Fixer 82, cakephp 33, magento2 23, composer 18, doctrine/orm 15, PhpSpreadsheet 12, Carbon 11, doctrine/dbal 9, easywechat 9, monolog 7, laravel-permission 6, google-api-php-client 3, PHP-Parser 3; MSR 2024 — [README](https://github.com/EmInReLab/bugsPHP)
- Versions: only `buggy` and `fixed` (fixed = fix plus updated tests); tasks are `checkout`, `install`, `test` and `failing-test-only`. The repos come as a Google Drive archive, and you need host PHP via `apt install php-all-dev ...` (no Docker) — [README](https://github.com/EmInReLab/bugsPHP)
- There is also a separate, larger training set (buggy/fixed folders, meta.json) on Google Drive — [README](https://github.com/EmInReLab/bugsPHP)

**Multi-SWE-bench** (ByteDance) — https://github.com/multi-swe-bench/multi-swe-bench
- 1,632 instances in 7 languages (Java, TS, JS, Go, Rust, C, C++); NeurIPS 2025 D&B. Mini (400) and flash (300) subsets exist — [README](https://github.com/multi-swe-bench/multi-swe-bench)
- Harness code is Apache-2.0 — [GitHub API](https://github.com/multi-swe-bench/multi-swe-bench). The dataset is CC0 "subject to any intellectual property rights ... owned by Bytedance", and you must also comply with the upstream repo licenses — [HF dataset card](https://huggingface.co/datasets/ByteDance-Seed/Multi-SWE-bench)
- JS/TS instance counts (JSONL lines): JS = svelte 272, dayjs 56, github-readme-stats 19, axios 4, express 4, insomnia 1 (356); TS = mui/material-ui 174, vuejs/core 48, darkreader 2 (224) — [HF files](https://huggingface.co/datasets/ByteDance-Seed/Multi-SWE-bench/tree/main)
- Fields include `fix_patch`, `test_patch`, `f2p_tests`, `p2p_tests`, `s2p_tests`, `n2p_tests` (tests new in the PR), `run_result`, and a `hints` field (added 2025-09) that describes new symbols — [HF dataset card](https://huggingface.co/datasets/ByteDance-Seed/Multi-SWE-bench); [README](https://github.com/multi-swe-bench/multi-swe-bench)
- Docker-based; pre-built images via `scripts/download_images.sh scripts/images_verified.txt` — [README](https://github.com/multi-swe-bench/multi-swe-bench)
- The harness has per-language repo modules, including `php` and `typescript`/`javascript` — [harness/repos](https://github.com/multi-swe-bench/multi-swe-bench/tree/main/multi_swe_bench/harness/repos)

**Multi-SWE-RL** (the RL companion; it includes **PHP**)
- 4,723 initial instances — [README](https://github.com/multi-swe-bench/multi-swe-bench). License "other" (same card family) — [HF](https://huggingface.co/datasets/ByteDance-Seed/Multi-SWE-RL)
- PHP files in the `data_20250401_20250631/php/` batch: laravel/framework 133, composer 83, Carbon 43, Slim 32, doctrine/dbal 29 (320 lines) — [HF files](https://huggingface.co/datasets/ByteDance-Seed/Multi-SWE-RL/tree/main)
- Additional TS repos in the RL set: zod, nuxt, redux, react-router, trpc, lexical, react-hook-form, payload, vscode, etc.; JS adds mongoose, async, zx, commander.js, react, KaTeX — [HF files](https://huggingface.co/datasets/ByteDance-Seed/Multi-SWE-RL/tree/main)
- The PHP harness for laravel uses base images `php:8.2-cli` / `php:7.2-cli` and runs `php -d memory_limit=256M vendor/bin/phpunit --testdox` — [harness/repos/php/laravel/framework.py](https://github.com/multi-swe-bench/multi-swe-bench/blob/main/multi_swe_bench/harness/repos/php/laravel/framework.py)

**SWE-PolyBench** (Amazon) — https://github.com/amazon-science/SWE-PolyBench
- 2,110 instances in Java/JS/TS/Python; PB500 subset (125 per language); Verified subset of 382 — [README](https://github.com/amazon-science/SWE-PolyBench)
- Language split (full): JavaScript 1,017, TypeScript 729, Python 199, Java 165 — [HF datasets-server statistics](https://datasets-server.huggingface.co/statistics?dataset=AmazonScience/SWE-PolyBench&config=default&split=test); same JS/TS numbers in [arXiv 2504.08703](https://arxiv.org/abs/2504.08703)
- Verified split: JS 100, TS 100, Python 113, Java 69 per HF stats ([datasets-server](https://datasets-server.huggingface.co/statistics?dataset=AmazonScience/SWE-PolyBench_Verified&config=default&split=test)). The README says 72 Java, which is a **discrepancy** ([README](https://github.com/amazon-science/SWE-PolyBench))
- JS/TS repos (full): sveltejs/svelte 496, mui/material-ui 488, serverless 307, microsoft/vscode 205, prettier 196, tailwindcss 20, three.js 18, code-server 14, angular 2 — [HF statistics](https://datasets-server.huggingface.co/statistics?dataset=AmazonScience/SWE-PolyBench&config=default&split=test)
- License MIT (repo and HF datasets) — [GitHub API](https://github.com/amazon-science/SWE-PolyBench); [HF](https://huggingface.co/datasets/AmazonScience/SWE-PolyBench)
- Columns: `patch`, `test_patch`, `base_commit`, `Dockerfile`, `F2P`, `P2P`, `F2F`, `test_command`, `task_category` (Bug Fix / Feature / Refactoring) and AST node-change flags — [datasets-server rows](https://datasets-server.huggingface.co/rows?dataset=AmazonScience/SWE-PolyBench&config=default&split=test&offset=0&length=1); [README](https://github.com/amazon-science/SWE-PolyBench)
- Frozen per-instance images on GHCR: `ghcr.io/timesler/swe-polybench.eval.x86_64.<instance_id>:v1.1` — [README](https://github.com/amazon-science/SWE-PolyBench)
- Example test_commands: serverless `npx mocha <file> --reporter json`; vscode `yarn compile ; xvfb-run ... ./scripts/test.sh --run <file>` (needs Electron and xvfb) — [HF filter API](https://datasets-server.huggingface.co/filter?dataset=AmazonScience/SWE-PolyBench&config=default&split=test)

**SWE-bench Multilingual** — https://www.swebench.com/multilingual.html
- 300 tasks, 42 repos, 9 languages — [swebench.com/multilingual](https://www.swebench.com/multilingual.html). HF stats show 41 unique repo labels, a minor **discrepancy** — [HF statistics](https://datasets-server.huggingface.co/statistics?dataset=SWE-bench/SWE-bench_Multilingual&config=default&split=test)
- HF dataset license MIT — [HF](https://huggingface.co/datasets/SWE-bench/SWE-bench_Multilingual)
- **PHP: 43 tasks**: laravel/framework 13, php-cs-fixer 10, phpoffice/phpspreadsheet 10, briannesbitt/carbon 10. **JS/TS: 43**: preactjs/preact 17, axios 6, babel 5, vuejs/core 5, facebook/docusaurus 5, three.js 3, immutable-js 2 — [HF statistics](https://datasets-server.huggingface.co/statistics?dataset=SWE-bench/SWE-bench_Multilingual&config=default&split=test)
- The PHP log parser reads PHPUnit `--testdox` output (✔/✘/↩), not JUnit XML — [log_parsers/php.py](https://github.com/SWE-bench/SWE-bench/blob/main/swebench/harness/log_parsers/php.py). The JS parsers are per repo (jest, jest_json, vitest, karma, tap, mocha variants) — [log_parsers/javascript.py](https://github.com/SWE-bench/SWE-bench/blob/main/swebench/harness/log_parsers/javascript.py)

**TypeScript-specific Defects4J-style dataset (BugsTS, TSSB)**
- The closest find is an MSR '26 taxonomy of 633 bug reports from 16 TS repos (Tang, Alimadadi, Sumner). It is an empirical study, and the search results don't show runnable tests — [arXiv 2601.21186](https://arxiv.org/html/2601.21186v1)

### Inferences
- The best first targets for todd's TS adapter are the vuejs/core instances (Vitest; in Multi-SWE-bench, SWE-bench Multilingual and Multi-SWE-RL) and dayjs (Jest, 56 in Multi-SWE-bench). They are small and quick to test. vscode, material-ui and svelte are heavy, so leave them for later.
- For PHP, the Carbon, Slim, composer and dbal instances (Multi-SWE-RL and SWE-bench Multilingual) are lighter than laravel/symfony. Their harness already runs PHPUnit in `php:*-cli` images, so todd only needs to swap `--testdox` for `--log-junit`. PHPUnit supports that natively, but this was not verified per instance.
- todd's own runner would emit JUnit XML: Jest via `jest-junit`, Vitest via `--reporter=junit`, Mocha via `mocha-junit-reporter`. The datasets' own parsers can't be reused, because they read console output.
- The `test_patch` often contains several tests and several assertions. That breaks Q7's "max 1 new test, 1 assertion" red rule, so expect deny unless scenarios split the patch into single-test steps. The datasets are good for checking the red-before-prod gate and red/amber classification. They are not a direct oracle for Q7 granularity.
- Many F2P tests fail on base with *missing symbol / import errors* (new API used by the test). Under Q13 that is **amber**, not red. Multi-SWE-bench's `hints` field (new symbols) helps generate the scaffold step that todd requires (Q14).
- Scenario 3 (fix without test → deny) works for every instance with no extra data.

### Gaps
- No TypeScript-specific, Defects4J-style dataset with runnable tests turned up (BugsTS, TSSB-TS: no reliable source found).
- "ManySStuBs JS", "Bears" (Java-only) and "PHPBugs" were not verified in this pass. No reliable PHP alternative to BugsPHP turned up.
- Per-repo test runners for SWE-PolyBench mui, svelte, prettier and tailwind were not retrieved (the datasets-server filter API timed out). These need checking in the `test_command` column.
- How many F2P failures are assertion failures vs errors (red vs amber) was not measured for any dataset.

## Test-generation and TDD benchmarks: TDD-Bench Verified, SWT-bench, TestGenEval, WebApp1K, HumanEval-X, MultiPL-E, Exercism, Aider polyglot

### Takeaway
TDD-Bench Verified, SWT-bench and TestGenEval are **Python-only** (derived from SWE-bench), so they have no PHP/TS content. **Exercism PHP (121 practice exercises, PHPUnit 10/11) and TypeScript (111, Jest 29)** are MIT-licensed. They are the most practical kata-style fixtures for todd: each exercise has a test file, a stub and an example solution, and is easy to split into one-test-at-a-time red steps. **MultiPL-E** has HumanEval/MBPP in PHP, TS and JS. **WebApp1K** has 1,000 React tasks with Jest + RTL success and failure tests (MIT). The Aider polyglot benchmark has **no PHP or TS** (JS only), and **HumanEval-X has no PHP or TS**.

### Cited Findings
- **TDD-Bench Verified**: 449 instances derived from SWE-bench Verified (Python); prediction = tests that fail on c_old and pass on c_new; Docker harness; measures fail-to-pass and coverage — [README](https://github.com/IBM/TDD-Bench-Verified). License Apache-2.0 — [GitHub API](https://github.com/IBM/TDD-Bench-Verified)
- **SWT-bench**: reproducing-test generation (the test must fail before and pass after the patch); Docker; built on SWE-bench (Python); subsets of 276 / 433 / 2,294 instances; needs ~120 GB disk — [README](https://github.com/logic-star-ai/swt-bench). MIT — [GitHub API](https://github.com/logic-star-ai/swt-bench)
- **TestGenEval**: 1,210 code/test file pairs from 11 repos; Docker images per repo version, with coverage and mutation-testing dependencies; code mostly **CC-BY-NC** — [README](https://github.com/facebookresearch/testgeneval); LICENSE is "Attribution-NonCommercial 4.0" — [LICENSE](https://github.com/facebookresearch/testgeneval/blob/main/LICENSE). Python-only, based on its SWE-bench-docker lineage — [README](https://github.com/facebookresearch/testgeneval)
- **WebApp1K (React)**: 1,000 rows, each with a success test and a failure test. The tests use Jest-style `test/expect` with React Testing Library and `fetchMock`. MIT — [HF onekq-ai/WebApp1K-React](https://huggingface.co/datasets/onekq-ai/WebApp1K-React). The repo (MIT) needs Python ≥3.8 and Node ≥14, has no Docker, and also has duo/trio/quartet test dirs — [GitHub onekq/WebApp1k](https://github.com/onekq/WebApp1k)
- **HumanEval-X**: Python, C++, Java, JavaScript, Go; 164 problems per language (820 total); Apache-2.0 — [HF zai-org/humaneval-x](https://huggingface.co/datasets/zai-org/humaneval-x)
- **MultiPL-E**: has configs `humaneval-php`, `humaneval-ts`, `humaneval-js`, `mbpp-php`, `mbpp-ts`, `mbpp-js` — [HF datasets-server splits](https://datasets-server.huggingface.co/splits?dataset=nuprl/MultiPL-E). License conflict: the HF card says MIT ([HF](https://huggingface.co/datasets/nuprl/MultiPL-E)), but the GitHub repo LICENSE is "BSD 3-Clause License with Machine Learning Restriction" ([LICENSE](https://github.com/nuprl/MultiPL-E/blob/main/LICENSE))
- **Exercism PHP**: MIT; 121 practice exercises; PHPUnit `^10.5 | ^11.5`; layout per exercise: `TwoFer.php`, `TwoFerTest.php`, `.meta` (example solution), `.docs` — [exercism/php](https://github.com/exercism/php); [composer.json](https://github.com/exercism/php/blob/main/composer.json)
- **Exercism TypeScript**: MIT; 111 practice exercises; Jest ^29.7, TypeScript ~5.6; each exercise is self-contained with `package.json`, `jest.config.cjs`, `tsconfig.json`, `*.test.ts`, stub `*.ts`, `.meta` — [exercism/typescript](https://github.com/exercism/typescript); [two-fer dir](https://github.com/exercism/typescript/tree/main/exercises/practice/two-fer). Exercism JavaScript is also MIT — [exercism/javascript](https://github.com/exercism/javascript)
- **Aider polyglot benchmark**: C++, Go, Java, JavaScript, Python, Rust only (no PHP or TS); JS has 49 practice exercises; the repo has **no license file**, and content is "copyright © Exercism ... used in accordance with Exercism's open source licenses" — [Aider-AI/polyglot-benchmark](https://github.com/Aider-AI/polyglot-benchmark); [javascript/exercises/practice](https://github.com/Aider-AI/polyglot-benchmark/tree/main/javascript/exercises/practice); background — [aider blog](https://aider.chat/2024/12/21/polyglot.html)

### Inferences
- Exercism tests mark all but the first test as skipped (`xit` / `markTestSkipped`), which matches Q7's one-test-at-a-time red step. Un-skipping one test is the "apply failing test → red" step, and the example solution in `.meta` is the oracle for the green step. (I know this skip convention from Exercism, but did not check it per exercise. Verify it.) Note R4 forbids skip/only in the agent's tree, so the scenario harness has to strip the skips first.
- WebApp1K's success/failure pair maps to two red→green cycles per task. React + fetchMock is a realistic setting for TS-style UI TDD, but the tests are JS, not TS.
- MultiPL-E prompts (signature, docstring and asserts as a single test function) give many tiny PHP/TS fixtures. But all asserts sit in one test, which breaks Q7's max-1-assertion rule unless split.

### Gaps
- Exercism's test runner Docker images (exercism/php-test-runner, exercism/typescript-test-runner) and their output format were not verified in this pass.
- Whether the MultiPL-E PHP/TS harness uses PHPUnit or Jest (vs plain scripts) was not verified.
- No PHP- or TS-specific TDD-benchmark (TDD-Bench-like) was found.

## Which have runnable Docker environments and JUnit XML output?

### Takeaway
Docker: SWE-PolyBench (per-instance GHCR images), Multi-SWE-bench / Multi-SWE-RL (pre-built image lists plus a build harness), SWE-bench Multilingual, TDD-Bench, SWT-bench and TestGenEval. No Docker: BugsJS, BugsPHP, WebApp1K, MultiPL-E (not verified), and Exercism track repos (test-runner images not verified). **None of the datasets checked emits JUnit XML.** They parse PHPUnit `--testdox`, Mocha/Jest JSON, or console logs, so todd must inject its own JUnit reporter flags.

### Cited Findings
- SWE-PolyBench GHCR images `ghcr.io/timesler/swe-polybench.eval.x86_64.<id>:v1.1`; the Dockerfile is a dataset column; images were updated so the gold patch passes 100% on the Verified split — [README](https://github.com/amazon-science/SWE-PolyBench)
- Multi-SWE-bench: "uses Docker for reproducible evaluations"; image lists for mini, verified and RL — [README](https://github.com/multi-swe-bench/multi-swe-bench)
- SWE-bench PHP parsing is testdox-based — [php.py](https://github.com/SWE-bench/SWE-bench/blob/main/swebench/harness/log_parsers/php.py); JS parsing includes jest, jest_json, vitest, karma, tap — [javascript.py](https://github.com/SWE-bench/SWE-bench/blob/main/swebench/harness/log_parsers/javascript.py)
- Multi-SWE-bench laravel runs `phpunit --testdox` — [framework.py](https://github.com/multi-swe-bench/multi-swe-bench/blob/main/multi_swe_bench/harness/repos/php/laravel/framework.py)
- BugsJS uses Mocha `--reporter json` and a per-bug Node version, with no Docker in the README — [Express_commands.csv](https://github.com/BugsJS/bug-dataset/blob/master/Projects/Express/Express_commands.csv); [README](https://github.com/BugsJS/bug-dataset)
- BugsPHP installs PHP on the host via apt — [README](https://github.com/EmInReLab/bugsPHP)
- Disk cost: SWT-bench recommends ~120 GB free — [README](https://github.com/logic-star-ai/swt-bench)

### Inferences — effort to adapt (rough ranking)
| Dataset | Lang | Size (PHP/TS/JS) | License | Docker | Runner | Effort |
|---|---|---|---|---|---|---|
| Exercism PHP / TS | PHP, TS | 121 / 111 exercises | MIT | no (track repo) | PHPUnit 10/11, Jest 29 | **Low**: unskip one test → red, copy `.meta` example → green |
| SWE-bench Multilingual | PHP, JS/TS | 43 PHP, 43 JS/TS | MIT | yes | PHPUnit, Jest/Vitest/Karma | Low–medium: add `--log-junit` / junit reporters |
| SWE-PolyBench (PB500/Verified first) | JS, TS | 1,017 JS / 729 TS (Verified 100/100) | MIT | yes (GHCR per instance) | Mocha, Jest, vscode script… | Medium: per-repo reporter injection; vscode needs xvfb |
| Multi-SWE-bench | JS, TS | 356 JS / 224 TS | CC0 + upstream | yes | Jest, Vitest, etc. | Medium |
| Multi-SWE-RL PHP | PHP | 320 (5 repos) | "other" (card) | harness builds `php:*-cli` | PHPUnit testdox | Medium: swap testdox → junit |
| BugsJS | JS | 453 | MIT | no | Mocha (old Node) | Medium–high: build Node images; has `fixed-only-test-change` |
| BugsPHP | PHP | 513 | MIT | no | PHPUnit (host PHP) | High: Google Drive archive, host PHP, mixed PHP versions |
| WebApp1K | JS (React) | 1,000 tasks | MIT | no | Jest + RTL | Low–medium |
| MultiPL-E | PHP, TS | humaneval/mbpp configs | MIT (HF) vs BSD-3+ML restriction (GitHub) | partial | n/a | Medium: split asserts into single tests |
| TDD-Bench / SWT-bench / TestGenEval | Python only | 449 / 276–2,294 / 1,210 | Apache / MIT / CC-BY-NC | yes | pytest | Useful only for todd's Python phase |

### Gaps
- I could not confirm whether any of these Docker images include the mutation tools todd needs (Infection, Stryker). They almost certainly don't for PHP/TS (TestGenEval has mutation dependencies, but for Python).
- How many SWE-PolyBench and Multi-SWE-bench images are CPU-arch-specific (x86_64 only) or very large was not measured.
