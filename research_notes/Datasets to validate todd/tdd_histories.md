# Datasets of step-by-step TDD histories usable as test data for todd

Scope: datasets and repos that record TDD step by step (red/green/refactor per commit, per test run, or per IDE event), which todd could replay to show that (a) it **allows** valid TDD and (b) it **denies** violations. todd's rules come from `research/00-decisions.md`: Q7 red = 1 new/changed test, assertion failure; Q13 compile errors are not red; Q2/Q30 fake-it on first green; Q10 refactor with one side frozen; Q17 R1–R5; Q24 every check = f(before tree, after tree).

Method note: WebSearch and WebFetch hit a session rate limit midway. Many facts below were therefore checked straight from primary sources with `gh api`, the Zenodo/figshare REST APIs, curl and arXiv PDFs (text-extracted). Each item says how it was verified.

**Bottom line for the report writer:** No public, licensed, PHP- or TypeScript-native dataset of per-step TDD *code snapshots* was found. The best real-world corpus is **GRISE-UPM/FiDiPro_ESEIL_TDD**. It holds Java/C++ experiment code plus Besouro IDE event logs with episode labels, but only *final* code, not per-step trees. **cyber-dojo** has exactly the right format (one git commit per test run, red/amber/green). No bulk public export was found, though, so todd would have to make its own sessions on a self-hosted cyber-dojo, which supports PHP and TS. The only TS repo with a clean `red:`/`green:`/`refactor:` commit history found is small, unlicensed and recent.

---

## 1. Kata repos committed per red/green/refactor step (GitHub, Emily Bache, cyber-dojo)

### Takeaway
Repos with real per-step commits exist but are rare, small and often unlicensed. Most "TDD kata" repos on GitHub (PHP and TS) commit only end states or docs. cyber-dojo stores every test run as a git commit with a red/amber/green colour, which is the ideal replay format. Downloads are per session from the UI, and no public bulk dataset was found.

### Cited Findings

**softer-sudo/tdd-kata (TypeScript, Jest)**
- Self-described "Tiny arithmetic expression parser/evaluator in TypeScript, built strictly test-first (red/green/refactor history, Jest mocks + DI, 100% coverage)". Size 82 KB, **no license** (`license: null`), 0 stars, last push 2026-10-13 — [GitHub API / repo](https://github.com/softer-sudo/tdd-kata) (verified via `gh api repos/softer-sudo/tdd-kata`)
- Commit-prefix counts (verified via `gh api .../commits`): `red`=37, `green`=37, `refactor`=5, `chore`=2, `docs`=2 (83 commits). Example messages: "red: entry point exports the building blocks", "green: export the building blocks from the entry point", "refactor: tidy index.ts layout; tests import types from the entry point" — [commits](https://github.com/softer-sudo/tdd-kata/commits)
- The README suggests replaying with `git log --reverse --format='%h %s'` — [repo README](https://github.com/softer-sudo/tdd-kata) (per search summary)
- todd use: replay commit N-1 → N as `todd check <before> <after>`. Expected: `red:` → allow (new test, assertion failure); `green:` → allow (prod-only diff, before tree red); `refactor:` → allow when one side is frozen. Also a source of **mutated negatives**: squash red+green into one step (expect deny under R1/Q7), drop the test from a red commit (prod edit on a green tree, expect deny), or add a second assertion to a red step (expect deny, Q7). Effort: low (Node + Jest, one repo). Caveat: no license means it can't be redistributed in todd's repo; fetch at test time or ask the author.

**jlin412/tdd-example (FizzBuzz + Stack; JS/TS/Python/Java/C#)**
- PR #3 (merged): "Add step-by-step TDD trails for FizzBuzz and Stack (all languages)". It adds "a runnable snapshot after every TDD step (test list → RED → GREEN → REFACTOR → …)". FizzBuzz is in JS/Python/Java/C#, Stack in **TypeScript**/Python/Java/C#. Each `<lang>-steps/` trail has a README "quoting the real failure behind every red — every one reproduced by actually running that step's tests against the previous step's code" — [PR #3](https://github.com/jlin412/tdd-example/pull/3) (verified via `gh api`)
- Repo license **MIT**, main language C#, 567 KB — [repo](https://github.com/jlin412/tdd-example) (verified via `gh api`)
- todd use: each step is a folder snapshot, so it maps directly to `todd check <stepN-1> <stepN>`. Expected verdicts follow the README labels (RED → allow red, GREEN → allow, REFACTOR → allow). Effort: low; the folder-per-step layout needs no git replay.

**Kojo-Brown boilerplate PRs (Nuxt/TS, Swift, Kotlin)**
- PRs titled "TDD kata — … built red→green→refactor, one commit per step" exist in boilerplate-nuxt (#51, useIdleTimeout, TS), boilerplate-ios-swift (#61) and boilerplate-android-kotlin (#59) — [nuxt PR #51](https://github.com/Kojo-Brown/boilerplate-nuxt/pull/51); [swift PR #61](https://github.com/Kojo-Brown/boilerplate-ios-swift/pull/61); [kotlin PR #59](https://github.com/Kojo-Brown/boilerplate-android-kotlin/pull/59) (search results only; licenses and commit lists not verified)

**Typical PHP/TS kata repos do NOT have step histories (negative finding)**
- GitHub search "tdd kata language:php" returned 242 repos and "tdd kata language:typescript" 543 repos — [GitHub search API](https://api.github.com/search/repositories?q=tdd+kata+language:php) (via `gh api`, 2026-10-19)
- Sampled commit messages (via `gh api .../commits`):
  - ShawnMcCool/tdd-kata (PHP): "update readme…", "change project from phpunit to phpspec" — [repo](https://github.com/ShawnMcCool/tdd-kata)
  - morafabio/php-fizzbuzz-tdd-example: 2 commits — [repo](https://github.com/morafabio/php-fizzbuzz-tdd-example)
  - elchris/kata_tdd_php_symfony: "cleaned-up tests", merges, package upgrades — [repo](https://github.com/elchris/kata_tdd_php_symfony)
  - cesalberca/katas (TS, MIT, 172★): merges and "feat:" commits — [repo](https://github.com/cesalberca/katas)
  - lean-mind/hangman-kata-quick-tdd-intro-ts (Unlicense): readme/typo commits — [repo](https://github.com/lean-mind/hangman-kata-quick-tdd-intro-ts)
  - niksumeiko/iban-validator-react-tdd-kata (TS, 104★, no license): "test: …" / "feat: …" / "refactor: …". This is coarse-grained but test-labelled — [repo](https://github.com/niksumeiko/iban-validator-react-tdd-kata)
- GitHub commit search for `"red:" "failing test"` reported ~109,000 hits — [GitHub search API](https://api.github.com/search/commits?q=%22red:%22+%22failing+test%22) (via `gh api`). The count is noisy and includes unrelated commits, and repeated queries hit the secondary rate limit.
- matatk/tdd-bdd-commit (MIT, Python) is a tool that "Helps you stick to a red-green-refactor (or similar) pattern of commits". It could serve as a mining filter (repos using it have labelled commits) — [repo](https://github.com/matatk/tdd-bdd-commit) (verified via `gh api`)

**Emily Bache katas**
- GildedRose-Refactoring-Kata: MIT, 4,310★, "Starting code … in many programming languages" (PHP and TypeScript included) — [repo](https://github.com/emilybache/GildedRose-Refactoring-Kata) (verified via `gh api`)
- Tennis-Refactoring-Kata has php and typescript folders but is a *refactoring* kata, with no red/green history — [repo](https://github.com/emilybache/Tennis-Refactoring-Kata)
- todd use: not step histories, but fixtures for the **legacy/characterisation path** (R1: green-at-once test-only diff that kills ≥1 mutant on lines unchanged vs HEAD) and for **refactor with tests frozen** (Q10, green→green; any behaviour change → deny). Effort: medium (author the steps yourself).

**cyber-dojo**
- Each test run makes a "traffic light": red = one or more tests failed, amber = tests did not run (e.g. syntax error), green = all passed — [blog.cyber-dojo.org, traffic-light transitions (2014)](https://blog.cyber-dojo.org/2014/08/traffic-light-transitions.html) (fetched via curl)
- Jon Jagger analysed "a sample of about 500 practice sessions". Transition counts: amber→amber 1462, red→green 607, red→red 604, green→green 598, amber→green 447, green→amber 436, red→amber 432, green→red 420, amber→red 379. The post gives no data download — [same post](https://blog.cyber-dojo.org/2014/08/traffic-light-transitions.html)
- The cyber-dojo web UI has a download dialog: "Download your practice session as a git repository (in a .tgz file) with one commit per test/edit event". Only the latest event offers it — [cyber-dojo/web `_download.erb`](https://github.com/cyber-dojo/web/blob/main/app-web/source/server/web/views/kata/_download.erb) (verified via `gh api`)
- The saver service API has `kata_events` (per-event summary with `colour`, `time`, `diff_added_count`, `diff_deleted_count`), `kata_event` (full `files`, `stdout`, `stderr` for one index) and `kata_download` ("a gzipped tar archive of the kata's git repository"). Each v2 kata is stored as a git repo — [cyber-dojo/saver docs/api.md](https://github.com/cyber-dojo/saver/blob/main/docs/api.md); [docs/reads-via-git.md](https://github.com/cyber-dojo/saver/blob/main/docs/reads-via-git.md) (verified via `gh api`)
- cyber-dojo/saver code license: BSD-2-Clause — [repo](https://github.com/cyber-dojo/saver) (verified via `gh api`). No license or terms for *user session data* were found.
- TDDViz used cyber-dojo data: "41,766 fine-grained snapshots from 2,601 programming sessions" covering 30 tasks, with 35 student participants in the controlled study; "each time a user runs tests, the code is committed to a git repository" — [Springer, TDDViz (XP 2016)](https://link.springer.com/chapter/10.1007%2F978-3-319-33515-5_5) (search snippet; full text not retrieved)
- No cyber-dojo page describing researcher data access or an anonymised bulk export was found. Jagger's contact (jon@jaggersoft.com) appears in a 2016 ACCU deck — [ACCU 2016 PDF](https://accu.org/conf-docs/PDFs_2016/JonJagger_StoryOfCyberDojo.pdf)

### Inferences
- cyber-dojo's format (git commit per run + colour) is nearly isomorphic to todd's `f(before, after)`. Its **amber** maps to todd's "not red" (Q13). So amber→green after a test edit is a case todd should treat differently from red→green: a compile-error "red" is not accepted. A cyber-dojo corpus gives free labels:
  - red→green with prod-only diff → expect allow
  - green→green with prod+behaviour change → expect deny (R3/no red)
  - amber→green → expect deny under Q13 if the amber came from a new test
- Practical path: **self-host cyber-dojo** (it is open source and runs in Docker) with PHP/PHPUnit and TS/Jest start points. Record your own sessions (valid TDD plus deliberate cheats), then `kata_download` each as git. This avoids licensing issues entirely. Effort: medium.
- Asking Jon Jagger for the TDDViz-era sessions, or for a sample of public sessions, is the only route to large real cyber-dojo data. Availability is unknown.

### Gaps
- Whether cyber-dojo.org session data can be shared for research, and under what terms: not found.
- Whether the TDDViz 2,601-session corpus was ever published: not found. The full paper was not retrieved.
- No PHP repo with clean per-step `red:`/`green:` commits was found in the sample. A systematic GitHub mining pass (commit messages matching `^(red|green|refactor)[:\]]`, language PHP/TS) was not completed because of rate limits.
- Licenses of the Kojo-Brown repos were not verified.

---

## 2. IDE event datasets (Zorro/Besouro/Hackystat) and TDD experiment data (Fucci, Romano, Santos et al.)

### Takeaway
Most TDD experiment replication packages publish **only metrics spreadsheets** (Zenodo/figshare, CC BY 4.0). The exception is **GRISE-UPM/FiDiPro_ESEIL_TDD**: it holds raw participant code from the multi-site experiment family (Java, C++, Genexus) and, for several sites, **Besouro event logs plus Zorro/Besouro episode labels**. It has no license and no per-step code snapshots.

### Cited Findings

**GRISE-UPM/FiDiPro_ESEIL_TDD — strongest real-world find**
- The repo is cited in "A Family of Experiments on Test-Driven Development" (Santos, Vegas, Dieste, Uyaguari, Tosun, Fucci, Turhan, Scanniello, Romano, Karac, Kuhrmann, Mandić, Ramač, Pfahl, Engblom, Kyykka, Rungi, Palomeque, Spisak, Oivo, Juristo) as footnote 7: `https://github.com/GRISE-UPM/FiDiPro_ESEIL_TDD` — [arXiv 2011.11942](https://arxiv.org/pdf/2011.11942) (PDF text-extracted)
- The same paper says participants were assured their data would be anonymized and that "the public repository contains only the code of those participants who gave us consent" — [arXiv 2011.11942](https://arxiv.org/pdf/2011.11942) (per search snippet)
- README: "This repo contains the raw data (source code) collected during the FiDiPro ESEIL project … Each folder corresponds with a different experiment". Folders: COMPANY_02, COMPANY_03, COMPANY_04, UNIVERSITY_01, UNIVERSITY_03, analysis. 9,996 tree entries, 174 MB, **license: null**, last push 2018-12-17 — [repo](https://github.com/GRISE-UPM/FiDiPro_ESEIL_TDD) (verified via `gh api`)
- Per-site details (verified via site READMEs):
  - COMPANY_02 (2015): C++ with BoostTest, Eclipse CDT, ITLD and TDD groups (C01–C20), task BowlingScoreKeeper — [COMPANY_02/README.md](https://github.com/GRISE-UPM/FiDiPro_ESEIL_TDD/tree/master/COMPANY_02)
  - COMPANY_03 (2016): Java, Eclipse Luna, JRE 1.7 — [COMPANY_03](https://github.com/GRISE-UPM/FiDiPro_ESEIL_TDD/tree/master/COMPANY_03)
  - COMPANY_04 (2016): Genexus XPZ, plus one Java/NetBeans subject — [COMPANY_04](https://github.com/GRISE-UPM/FiDiPro_ESEIL_TDD/tree/master/COMPANY_04)
  - UNIVERSITY_01 (2014): Java, Eclipse Luna, tasks incl. MusicPhone and MarsRoverAPI — [UNIVERSITY_01](https://github.com/GRISE-UPM/FiDiPro_ESEIL_TDD/tree/master/UNIVERSITY_01)
  - UNIVERSITY_03: BowlingScoreKeeper and MarsRoverApi, ~100+ numbered subjects — [UNIVERSITY_03](https://github.com/GRISE-UPM/FiDiPro_ESEIL_TDD/tree/master/UNIVERSITY_03)
- READMEs warn: "some projects may not compile. The code has been uploaded as received from the experimental subjects" — [COMPANY_02/README.md](https://github.com/GRISE-UPM/FiDiPro_ESEIL_TDD/tree/master/COMPANY_02)
- 1,593 files sit under `.besouro/<timestamp>/` directories: `actions.txt`, `besouroEpisodes.txt`, `zorroEpisodes.txt`, `randomHeuristicEpisodes.txt`, `disagreements.txt`, `userComments.txt`. They are present for COMPANY_03, UNIVERSITY_01 and UNIVERSITY_03, in both TDD and ITLD (test-last) groups — [repo tree](https://github.com/GRISE-UPM/FiDiPro_ESEIL_TDD) (verified via `gh api git/trees?recursive=1`)
- Sample `actions.txt` (UNIVERSITY_01/TDD/U05/MusicPhone) holds timestamped events with file sizes and method/statement counts, such as `FileOpenedAction 1395245901425 App.java 473 1 6 0`, `RefactoringAction … ADD SmokeTest.java CLASS`, `CompilationAction …` and `UnitTestCaseAction … SmokeTest.java OK`. The paired `besouroEpisodes.txt` labels episodes like `1395246192097 test-addition 1 290 true` and `1395248778950 test-first 1 956 true` — [file](https://github.com/GRISE-UPM/FiDiPro_ESEIL_TDD/blob/master/UNIVERSITY_01/TDD/U05/MusicPhone/.besouro/20140319171806487/actions.txt) (verified via `gh api contents`)
- No `.git` object stores were found inside `.besouro`, so Besouro's JGit per-step snapshots were not published (grep over the tree returned 0) — [repo tree](https://github.com/GRISE-UPM/FiDiPro_ESEIL_TDD)
- Prior notes: Besouro persists every episode's code to a local git repo via JGit — [Pedroso 2011 §4.2](https://repositorio.unb.br/bitstream/10482/9855/1/2011_BrunoSouzaCostaPedroso.pdf)
- todd use:
  1. Event-level oracle: convert Besouro episode sequences into synthetic step pairs, or cross-check todd's red/green inference against Besouro's labels (test-first/test-last/production/refactoring) on the same event stream.
  2. Final code of TDD vs ITLD (test-last) groups, in Java, for later "is this test suite + prod consistent with TDD" heuristics.
  3. Kata specs (BowlingScoreKeeper, MarsRover, MusicPhone) to port into PHP/TS fixtures.
- Expected verdicts: Besouro `test-first` episodes → allow; `test-last`/`production` (code edit then pass with no failing test) → deny; `refactoring` → allow only if one side is frozen. Effort: **high**. The data is Java/C++ (not todd's languages), has no per-step trees, and needs a new mapping from events to todd's before/after model. The missing license blocks redistribution.

**Metrics-only replication packages (not step data)**
- Zenodo 7071956, "An External Replication on the Effects of Test-driven Development Using a Multi-site Blind Analysis Approach" (ESEM 2016 supplement): one file `MetricsExtractionMR_BSK.xlsx` (19.7 kB), **CC BY 4.0**, open — [Zenodo](https://zenodo.org/records/7071956)
- Zenodo 15075335, "Data from TDD Experiment Series" (Raura, Dieste, Fonseca; 2025): "performance metrics, task completion data, and demographic information". **Restricted** access (files not public), CC BY 4.0 — [Zenodo](https://zenodo.org/records/15075335)
- figshare 6850013, "Lab Package Longitudinal Study of TDD UniBA" (Davide Fucci): `LabPackageUniba.zip` (1.78 MB), **CC BY 4.0** — [figshare](https://doi.org/10.6084/m9.figshare.6850013.v1) (metadata via figshare API). Cited as the lab package of Fucci et al.'s ESEM 2018 longitudinal study ("Open Data Recognition" at ESEM 2018) — [arXiv 2105.03312](https://arxiv.org/pdf/2105.03312). The zip download through the API failed (not a valid zip from the versions endpoint), so contents are unverified.
- figshare 20197832, Romano, "Do Static Analysis Tools Affect Software Quality when Using Test-driven Development? Online Material": Main.xlsx, Refactoring-types.xlsx, Notebook.Rmd/html, Post-experiment-data.csv, **CC BY 4.0** — [figshare](https://figshare.com/articles/online_resource/Do_Static_Analysis_Tools_Affect_Software_Quality_when_Using_Test-driven_Development_Online_Material/20197832) (verified via API)
- figshare 22047764, Romano, "TDD and Embedded Systems: An Exploratory Investigation" replication package: All.xlsx raw data, Experimental_material.zip (×2), R notebook, **CC BY 4.0** — [figshare](https://figshare.com/articles/online_resource/Replication_Package_of_Test-Driven_Development_and_Embedded_Systems_An_Exploratory_Investigation_/22047764) (verified via API)
- Fucci et al., "A Dissection of the TDD Process" (TSE 2017): "82 data points collected from 39 professionals". The arXiv page has no replication or data link — [arXiv abs 1611.05994](https://arxiv.org/abs/1611.05994). Data came from Besouro in Eclipse — [ar5iv](https://ar5iv.arxiv.org/html/1611.05994)
- Besouro tool source: Java Eclipse plugin, **no license**, last push 2018 — [brunopedroso/besouro](https://github.com/brunopedroso/besouro) (verified via `gh api`)
- Kessel & Atkinson, "Data Set: Promoting Open Science in Test-Driven Software Experiments" (Zenodo 8208246, 3.2 GB parquet, CC BY 4.0). Its keywords point to HumanEval/LLM code generation, so it is *not* TDD process data — [Zenodo](https://zenodo.org/records/8208246)

### Inferences
- The FiDiPro family (≈ the industry/academic sites behind Fucci/Romano/Santos papers) is the one place with real-developer event-level TDD process data. It is effectively the raw input behind the "dissection" analyses, but only partially (consenting subjects, sites with Besouro).
- Experimental_material.zip packages (Romano) probably contain task starter code and acceptance tests, which would make good kata specs. This is unverified.
- For todd's goal of deterministic allow/deny on before/after trees, self-recorded or synthetic histories in PHP/TS will be far cheaper than adapting this Java/C++ event data.

### Gaps
- No Hackystat/Zorro raw dataset download was found (no query hit). Zorro's original validation data seems unpublished.
- Romano et al.'s TDD *observation* data (video/IDE) was not found as a public package.
- Exact contents of LabPackageUniba.zip and Romano's Experimental_material.zip were not verified.
- Whether the FiDiPro repo authors would add a license is unknown.

---

## 3. Mined TDD repos (Borle et al.) and commit datasets labelled test-first

### Takeaway
Borle et al. classified 256,572 Java GitHub repos (via Boa, 2015) into a TDD spectrum, but no standalone downloadable dataset was found. Commit granularity in the wild is too coarse for todd's step rules anyway.

### Cited Findings
- Borle, Feghhi, Stroulia, Greiner, Hindle, "Analyzing the effects of test driven development in GitHub", EMSE (DOI 10.1007/s10664-017-9576-3), ICSE 2018 journal-first. The data comes from 256,572 Java repositories archived in Sept 2015, accessed through **Boa**. 9,537 repos were classified as TDD, each against an equal-size control set — [ICSE 2018 entry](https://conf.researchr.org/details/icse-2018/icse-2018-Journal-first-papers/10/Analyzing-The-Effects-of-Test-Driven-Development-In-GitHub); [PeerJ preprint 1920](https://peerj.com/preprints/1920v2); [Never Work in Theory summary](https://neverworkintheory.org/2021/09/16/analyzing-the-effects-of-tdd-in-github.html)
- The preprint and final paper report different findings: the preprint reported fewer commits and bug-fixing commits for TDD repos, while the final reports "very few significant differences" — [PeerJ v2](https://peerj.com/preprints/1920v2); [ICSE 2018](https://conf.researchr.org/details/icse-2018/icse-2018-Journal-first-papers/10/Analyzing-The-Effects-of-Test-Driven-Development-In-GitHub)
- Kou judged commit-history TDD mining (Wege 2004) limited because developers don't commit at micro-step granularity. Besouro auto-committed each step for that reason — [Pedroso 2011 §4.2](https://repositorio.unb.br/bitstream/10482/9855/1/2011_BrunoSouzaCostaPedroso.pdf)
- Zenodo REST searches for "test-first commits dataset", "TDD process conformance", "besouro", "zorro TDD episodes" and "cyber-dojo" returned no relevant TDD process dataset (2026-10-19) — [Zenodo API](https://zenodo.org/api/records?q=besouro)
- Zenodo 3711509 "JTeC: A Large Collection of Java Test Classes" (CC BY 4.0) is test code only, with no order or step info — [Zenodo](https://zenodo.org/records/3711509)

### Inferences
- Borle's repo-level labels ("TDD-like" = test file committed before or with source) could be re-derived with Boa or GH Archive, but they would give commit-level, Java, coarse steps. In todd terms, most real commits combine test + prod, so todd would legitimately *deny* most of them. That makes them weak as "allow" positives.
- A better mining target is repos with explicit `red:`/`green:` commit conventions (e.g. users of matatk/tdd-bdd-commit). This needs a fresh crawl.

### Gaps
- No replication package URL for Borle et al. was found. The final paper's data-availability statement was not read (paywall, rate limit).
- No dataset of commits labelled test-first in PHP or TS was found.

---

## 4. Kent Beck "TDD by Example" step histories; screencasts transcribed into steps

### Takeaway
No official or high-quality per-step commit history of Beck's Money example was found. Community repos found commit chapters or uploads, not micro-steps. The book itself (Part I, ch. 1–17) is the de-facto step spec, so todd would have to transcribe it.

### Cited Findings
- veilair/test-driven-development (Go, MIT): the README claims to "separate the implementation by commits, following as close as possible the work described in the book". The actual history is 20 commits, mostly "Add files via upload", so it is not usable step data — [repo](https://github.com/veilair/test-driven-development) (verified via `gh api`; README claim per search snippet)
- hambone01/tdd-by-example (Java 11/JUnit 5, Udemy course) has about 7 commits — [repo](https://github.com/hambone01/tdd-by-example) (search snippet)
- michaelecrippa/TDD is organised by book chapters, with per-step commits unconfirmed — [repo](https://github.com/michaelecrippa/TDD) (search snippet)
- The Money example is Part I, chapters 1–17 — [horadecodar.com.br](https://horadecodar.com.br/?p=40940) (secondary)

### Inferences
- Transcribing Money (Part I) and the xUnit example (Part II) into PHP and TS step folders by hand gives canonical "allow" fixtures with known red/green/refactor labels. It also exercises Q2 fake-it: Beck's `return 10` in "Multi-Currency Money" is the archetypal fake-it green. Effort: medium (≈17 chapters × several steps each). Copyright: write your own code, don't copy book text.

### Gaps
- No transcribed screencast datasets were found (e.g. TDD screencasts turned into step lists).

---

## 5. Licensing and availability summary

### Takeaway
Only metrics packages carry clear CC BY 4.0 licenses. The usable step-level sources are either unlicensed (softer-sudo, FiDiPro, Besouro) or carry no session-data license (cyber-dojo). jlin412/tdd-example (MIT) is the one clearly licensed step-trail source that includes TypeScript.

### Cited Findings
| Source | Lang | Size | License | Access | todd use / expected verdicts | Effort |
|---|---|---|---|---|---|---|
| [softer-sudo/tdd-kata](https://github.com/softer-sudo/tdd-kata) | TS/Jest | 83 commits (37 red / 37 green / 5 refactor), 82 KB | none stated | public git | replay each commit; red→allow, green→allow, refactor→allow; squashed/mutated variants→deny | low |
| [jlin412/tdd-example PR #3](https://github.com/jlin412/tdd-example/pull/3) | TS (Stack), JS, Py, Java, C# | step folders, 567 KB repo | MIT | public | folder N-1→N per README label | low |
| [GRISE-UPM/FiDiPro_ESEIL_TDD](https://github.com/GRISE-UPM/FiDiPro_ESEIL_TDD) | Java, C++, Genexus | 174 MB, ~1.6k Besouro log files, 5 experiments | none stated | public git | Besouro episode labels as oracle (test-first→allow, test-last/production→deny); final code only | high |
| [cyber-dojo](https://github.com/cyber-dojo/saver) (self-host) | 40+ incl. PHP, TS | per-session git, one commit per test run | code BSD-2; session data terms unknown | per-session download; no bulk dataset found | red→green allow; amber→green deny (Q13); green→green behaviour change deny | medium |
| [TDDViz corpus](https://link.springer.com/chapter/10.1007%2F978-3-319-33515-5_5) | multiple | 2,601 sessions / 41,766 snapshots | unknown | not public (not found) | same as cyber-dojo | unknown |
| [Zenodo 7071956](https://zenodo.org/records/7071956) | — | 19.7 kB xlsx | CC BY 4.0 | open | none (metrics) | n/a |
| [Zenodo 15075335](https://zenodo.org/records/15075335) | — | unknown | CC BY 4.0 | restricted | none known | n/a |
| [figshare 6850013](https://doi.org/10.6084/m9.figshare.6850013.v1) | — | 1.78 MB zip | CC BY 4.0 | open (zip not verified) | likely task material | unknown |
| [figshare 20197832](https://figshare.com/articles/online_resource/Do_Static_Analysis_Tools_Affect_Software_Quality_when_Using_Test-driven_Development_Online_Material/20197832), [22047764](https://figshare.com/articles/online_resource/Replication_Package_of_Test-Driven_Development_and_Embedded_Systems_An_Exploratory_Investigation_/22047764) | — | xlsx/Rmd, material zips | CC BY 4.0 | open | kata specs at best | low–medium |
| [Borle et al. (Boa)](https://peerj.com/preprints/1920v2) | Java | 256,572 repos, 9,537 TDD | unknown | via Boa infrastructure | coarse commits, mostly deny | high |
| [emilybache/GildedRose-Refactoring-Kata](https://github.com/emilybache/GildedRose-Refactoring-Kata) | PHP, TS, many | 3.7 MB | MIT | public | legacy characterisation (R1) + refactor-frozen-tests (Q10) fixtures, self-authored steps | medium |
| [brunopedroso/besouro](https://github.com/brunopedroso/besouro) | Java (tool) | 4.5 MB | none stated | public | episode rules as reference oracle | medium |

(License/size/access columns verified via `gh api`, Zenodo and figshare APIs on 2026-10-19 unless stated.)

### Inferences
- Recommended path for todd's Q9 scenario suite:
  1. Hand-written PHP/TS kata step folders (Money, Bowling, String Calculator), with an expected verdict per step.
  2. Import jlin412's MIT TS Stack trail.
  3. Generate negatives by mutating valid steps (merge red+green, add a 2nd assertion, delete an assertion, add `.skip`/`.only`, prod edit on a green tree, compile-error "red").
  4. Optionally record self-hosted cyber-dojo sessions for realism.
  5. Use FiDiPro/Besouro labels only as a secondary, cross-language sanity check.
- Unlicensed sources (softer-sudo, FiDiPro) should be fetched at test time or used only after asking the authors, not vendored.

### Gaps
- GitHub's secondary rate limit stopped a systematic crawl for per-step-committed PHP/TS katas. A follow-up crawl, done slowly, could still find better-licensed sources.
