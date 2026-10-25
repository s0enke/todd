# Mutation testing and per-mutant test selection when the killing tests are E2E / system tests

Scope note: research done 2026-10-21, about 18 tool calls. Sources were fetched where possible. Items taken only from search-result snippets are marked **(snippet)**, and items from my own background knowledge that I did not re-check are marked **(unverified)**.

## 1. Mutation tools and cross-process tests (Stryker, Infection, cosmic-ray/mutmut, PIT, go-mutesting/mutago)

### Takeaway
Every mainstream tool has a "black-box" mode: run a command and read its exit code (Stryker `command` runner, go-mutesting/mutago `--exec`, cosmic-ray `test-command`). That mode works with E2E suites, but it gives up all per-test coverage and test selection, so every mutant runs the whole suite. The per-test optimizations (Stryker `perTest`, PIT, Infection `--only-covering-test-cases`, mutago `--per-test`) all depend on coverage that the tool collects inside the test process, for unit-level runners. None of the docs I read covers tests that start servers or hit services in other processes or containers.

### Cited Findings
- **Stryker `command` runner** (the default): "bases the result on the exit code of that program (0 for success, otherwise failed)". It cannot use coverage analysis because Stryker has no visibility into the tests, so "Stryker cannot do any optimizations and just runs all tests for all mutants." — [Stryker config docs](https://stryker-mutator.io/docs/stryker-js/configuration/)
- Stryker's coverage analysis is supported by the mocha, jasmine, karma and jest runners. `perTest` means "Only the tests that cover a specific mutant are executed for each mutant", and it requires tests that can run independently and in any order. — [Stryker config docs](https://stryker-mutator.io/docs/stryker-js/configuration/)
- Stryker "static" mutants (code that runs at file load) are tested against all tests. `ignoreStatic` skips them and needs `perTest`. — [Stryker config docs](https://stryker-mutator.io/docs/stryker-js/configuration/)
- I found no official Stryker Playwright or Cypress test runner. A search for one returned nothing. — [search: stryker-js issues](https://fr.github.com/stryker-mutator/stryker-js/issues). A third-party DEV post shows browser tests run through web-test-runner reading the injected `__STRYKER_ACTIVE_MUTANT__` global **(snippet)**. — [DEV: Stryker + web-test-runner](https://dev.to/igomezal/setting-up-mutation-testing-with-stryker-and-web-test-runner-3c9p)
- **Infection** (PHP) supports PHPUnit, PhpSpec, Codeception and Testo. Codeception covers acceptance/browser suites, but Infection still needs coverage-xml + junit from the run. `--coverage=<dir>` reuses an existing report, and for PHPUnit/Codeception it expects `coverage-xml/` + `junit.xml`. — [Infection CLI docs](https://infection.github.io/guide/command-line-options.html)
- Infection `--only-covering-test-cases` runs only the test cases that cover the mutated line, using `--filter`, and works for PHPUnit only. Otherwise each mutant gets a generated `phpunit.xml` containing the covering test files. `--git-diff-lines` mutates only touched lines. — [Infection CLI docs](https://infection.github.io/guide/command-line-options.html)
- **cosmic-ray** (Python): runs a user `test-command`. The `http` distributor sends mutations to remote workers, and "each worker generally needs its own copy of the code under test". A timeout marks the mutant **incompetent**. The docs don't mention Docker or services. — [cosmic-ray concepts](https://cosmic-ray.readthedocs.io/en/latest/concepts.html)
- **PIT** (JVM) collects per-test line coverage, discards tests that don't reach the mutated line, and orders the rest by run time. Mutants run in child JVMs. The FAQ says nothing about integration/system tests or code that runs in other processes. — [PIT FAQ](https://pitest.org/faq/)
- PIT coverage is collected by bytecode instrumentation in the JVM it controls, so a mutant inside a separately deployed service is neither mutated nor covered **(unverified, inferred from the architecture; not stated in the FAQ)**.
- **go-mutesting `--exec`**: the external command gets `MUTATE_CHANGED`, `MUTATE_ORIGINAL`, `MUTATE_PACKAGE`, `MUTATE_TIMEOUT` and `TEST_RECURSIVE`. Exit 0 = killed, 1 = alive, 2 = skipped (e.g. compile error), >2 = unknown. The script owns the whole lifecycle (apply mutant → test → revert → report), and invocations "should be isolated and stateless". — [avito-tech/go-mutesting README](https://github.com/avito-tech/go-mutesting)
- **mutago** (fork of avito-tech → zimmski go-mutesting): the built-in exec writes the mutant in place, runs `go test -vet=off -failfast -count=1`, then restores the file. It also has `--coverage` (uncovered → "not covered"), **`--per-test`** ("runs only the tests that cover each mutant"), `--git-diff-lines`, `--exec-timeout` / `--timeout-coefficient`, and JSON reports (`report.json`, `mutago-summary.json`, `mutago-agentic.json`). Its README says a custom exec script should check for `[build failed]` to tell a build failure from a test failure, since `go test` exits 1 for both. — [quality-gates/mutago README](https://github.com/quality-gates/mutago)

### Inferences
- For todd, the `--exec` contract (env vars in, exit code 0/1/2 out) is already a language-neutral seam for running an E2E suite against a mutant. The hard part is deploying the mutant into the running service (section 2) and doing selection without in-process coverage (section 3).
- The mutago README's `[build failed]` advice is exactly the string-matching todd's rules forbid. A deterministic alternative is to run a separate `go build`/`go vet` step (or `go test -run ^$`) first and use its exit code before running the tests (my inference).
- mutago `--per-test` presumably uses Go per-test coverage in-process, so it can't see coverage from a backend binary that an E2E test hits over HTTP **(unverified; I did not read the implementation)**.

### Gaps
- I didn't fetch mutmut's docs. Its handling of servers and subprocesses (e.g. `--runner`, how it gets coverage) is unverified.
- No primary source found on Stryker + Playwright/Cypress (an issue or plugin). Absence isn't proof; someone should search the stryker-js issues for "playwright" directly.
- PIT status semantics (TIMED_OUT, RUN_ERROR, MEMORY_ERROR) are not on the FAQ page. I didn't fetch the PIT reference that defines them.

## 2. Getting a mutant into a running service: rebuild vs mount/reload vs mutant schemata

### Takeaway
There are three options. (a) Rewrite source and rebuild/restart per mutant: simple, but slow, and with containers it means an image rebuild or a bind-mount plus restart for every mutant. (b) Bytecode mutation (PIT): only practical on the JVM. (c) Mutant schemata / "mutation switching": compile all mutants in once and pick the active one at runtime, e.g. with an env var. Option (c) is the standard answer to "avoid a rebuild per mutant", and it is what lets you start a service container once with a mutant id. I found no academic work specific to deploying mutants into microservices or containers.

### Cited Findings
- Mutant schemata originate in Untch, Offutt & Harrold, "Mutation analysis using mutant schemata", ISSTA '93, published in ACM SIGSOFT Software Engineering Notes 18(3), pp. 139–148. Sources cite it both as SEN and as ISSTA proceedings, which are the same publication. DOI 10.1145/154183.154265 is **(unverified)**. Untch's 1995 Clemson dissertation is "Schema-based Mutation Analysis". — [bib entry](https://www.cs.unm.edu/~eschulte/dissertation/refs/untch1993mutation), [math genealogy](https://mathgenealogy.com/id.php?id=131899)
- Stryker.NET compared three approaches: source mutation with one compile per mutant ("slow"), bytecode mutation (fast, but hard to write and no exact locations), and mutant schemata. It chose schemata because it was the fastest option and still shows exact locations. Downsides: some mutations are impossible (constants, method names, access modifiers), and every mutant must compile, since one bad mutant breaks the whole batch. Its example is `if (Environment.GetEnvironmentVariable("ActiveMutation") == "1") { i--; } else { i++; }`. — [Stryker.NET research page](http://stryker-mutator.io/docs/stryker-net/technical-reference/research/)
- StrykerJS inserts all mutants into the source and activates them one at a time. This allows "hot reload", where tests load once and run against each mutant in turn **(snippet)**. — [StrykerJS v6 blog](https://stryker-mutator.io/blog/stryker-js-v6-expeditious-superior-mutations/)
- Mutta (Leotta, Paparella, Ricca, Software Quality Journal 2024, DOI 10.1007/s11219-023-09616-6) is described as the first tool for mutation testing of *entire* web applications. It "mutates the various server source files of the target web application, runs the E2E test suite against the mutated web applications, and finally collects the test outcomes" **(snippet; the paywalled full text was not read)**. — [IRIS UniGe record](https://iris.unige.it/handle/11567/1122536), [MUTTA via hebis](https://karla.hds.hebis.de/EdsRecord/edb%252C175358415)

### Inferences
- In a docker compose setup, the per-mutant options are: (1) rebuild the image (slowest); (2) bind-mount a shadow copy and restart the service. For PHP/Python with no build step this is cheap; Go needs a recompile inside the container; (3) schemata: build once, then `docker compose up` with `ACTIVE_MUTANT=<id>` on the service. Option (3) also allows several stacks in parallel, each with a different mutant id.
- Schemata need a language-specific instrumenter (Stryker does this for JS/TS/C#/Scala). For Go there is no schemata tool among the ones checked here. go-mutesting/mutago rewrite files, so today the Go option is shadow copy + rebuild per mutant.
- Hot reload in dev servers (Vite, PHP-FPM, uvicorn `--reload`) is effectively option (2) without a restart. It's fast, but the mutant is only live once the reload finishes. Without a deterministic readiness signal (healthcheck, `docker compose up --wait`) this races (my inference; no source).

### Gaps
- No peer-reviewed study found on mutation testing *of microservices* with per-mutant container deployment. Searches for microservice/container/Docker + mutation testing returned only tangential work. — [search results incl. arXiv 2207.06811](https://arxiv.org/pdf/2207.06811v1)
- I couldn't read how Mutta restarts or redeploys the server per mutant (paywall; the IRIS repository had an expired TLS certificate).

## 3. Coverage-guided selection of E2E tests per mutant

### Takeaway
Selection by per-test coverage is standard (PIT, Stryker `perTest`, Infection, mutago `--per-test`, Google's diff-based system), but every one of these collects coverage inside the test runner's process. For E2E tests the coverage has to come from the server process(es), split per test. Mutta, the one E2E-focused tool found, uses coverage to filter mutants down to those the E2E suite actually executes. I found no tool that does true per-test selection from out-of-process coverage.

### Cited Findings
- PIT: per-test line coverage; tests that don't reach the mutated line are discarded. — [PIT FAQ](https://pitest.org/faq/)
- Stryker `all`: mutants not covered by any test become `NoCoverage` and are not run. `perTest`: only covering tests run. The runner must report coverage, and the `command` runner can't. — [Stryker config docs](https://stryker-mutator.io/docs/stryker-js/configuration/)
- Infection reads PHPUnit coverage-xml + junit to map tests to lines, and `--only-covering-test-cases` narrows to test cases. — [Infection CLI docs](https://infection.github.io/guide/command-line-options.html)
- Google: mutation is done "incrementally, mutating only changed code during code review", and line coverage "determines the minimal set of tests that need to be run in an attempt to kill a mutant". Lines without coverage, and "arid" lines, are not mutated. Reported mutants are capped at 7× the number of files in the changelist. Scale: about 17M mutants over 760k changes, with 2M surfaced in review. — [Petrović et al., Practical Mutation Testing at Scale, arXiv 2102.11378](https://arxiv.org/html/2102.11378v2), [State of Mutation Testing at Google, ICSE-SEIP 2018](https://research.google/pubs/state-of-mutation-testing-at-google/)
- Mutta "took into account the coverage information to consider only the mutants actually executed" by the E2E suite **(snippet)**. — [IRIS UniGe record](https://iris.unige.it/handle/11567/1122536)
- mutago `--coverage` marks mutants on uncovered lines "not covered" and excludes them from the covered-code score. `--per-test` runs only covering tests. — [mutago README](https://github.com/quality-gates/mutago)

### Inferences
- todd's planned step ("select only tests whose coverage reaches the mutated line") matches what PIT, Stryker and Google do, but for E2E it needs per-test, server-side coverage. Two deterministic ways to get it: (a) run each E2E test in isolation against a coverage-instrumented server (Go `-cover` binaries with `GOCOVERDIR`, Xdebug/PCOV for PHP, coverage.py for Python, Istanbul for the TS frontend), and flush or reset coverage between tests; (b) tag requests with a test id and use per-request/contexts coverage (e.g. coverage.py dynamic contexts) **(unverified that each language supports per-request attribution cleanly; covered by the sibling research topic)**.
- Even without per-test data, union coverage (Stryker `all` / Mutta style) is a cheap first filter. If no E2E test reaches the mutated line, the mutant is `NoCoverage` and needs no second pass.

### Gaps
- No source found on a tool that does per-test selection from out-of-process (server) coverage for E2E suites.

## 4. Flakiness, timeouts, equivalent mutants and cost with E2E-driven mutation

### Takeaway
Tools disagree on how to classify timeouts: Stryker and Infection count them as killed/detected by default, while cosmic-ray marks them incompetent. Flaky tests make kill/survive verdicts non-deterministic. The main study (Shi, Bell, Marinov, ISSTA 2019) measured score swings of about 4–5 percentage points and about 9% of mutant-test pairs with unknown status, and fixed most of it with targeted reruns. E2E suites make all of this worse, and for E2E-driven mutation the cost is many full-stack test runs (Mutta: about 87k test runs for its case study).

### Cited Findings
- Stryker states: Killed, Survived, NoCoverage, **Timeout ("counted as detected")**, RuntimeError and CompileError (both excluded from the score), Ignored. Score = (killed + timeout) / valid. — [Stryker mutant states](https://stryker-mutator.io/docs/mutation-testing-elements/mutant-states-and-metrics/)
- Stryker's timeout per mutant run is `netTimeMs * timeoutFactor + timeoutMS + overheadMs` (defaults: factor 1.5, 5000 ms), with net time and overhead measured in the initial run. — [Stryker config docs](https://stryker-mutator.io/docs/stryker-js/configuration/)
- Infection counts timeouts as killed by default. `--with-timeouts` / `timeoutsAsEscaped` counts them as escaped, and `--max-timeouts=N` fails the build above N. `--skip-initial-tests` requires a green suite, "or failures will be misreported as caught mutants". — [Infection CLI docs](https://infection.github.io/guide/command-line-options.html)
- cosmic-ray: a timeout kills the test run and marks the mutant **incompetent**. — [cosmic-ray concepts](https://cosmic-ray.readthedocs.io/en/latest/concepts.html)
- PIT's timeout is "normal time * x + y". Results can vary between runs because "external factors (other processes on the machine etc)" affect timing, and hidden order dependencies can make PIT report a non-green suite. — [PIT FAQ](https://pitest.org/faq/)
- Shi, Bell & Marinov, "Mitigating the Effects of Flaky Tests on Mutation Testing", ISSTA 2019 (DOI 10.1145/3293882.3330568): flaky tests break mutation testing's determinism assumption. Scores varied by about 4 points (paper) / 5 points (abstract) between runs, and about 9% of mutant-test pairs had unknown status. Their rerun strategies, implemented in a modified PIT, cut "unknown" mutants by 79.4% across 30 projects. — [ISSTA 2019 page](https://conf.researchr.org/details/issta-2019/issta-2019-Technical-Papers/9/Mitigating-the-Effects-of-Flaky-Tests-on-Mutation-Testing), [NSF PAR PDF](https://par.nsf.gov/servlets/purl/10104340), [artifact](https://figshare.com/articles/Mitigating_the_Effects_of_Flaky_Tests_on_Mutation_Testing_Dataset_and_Tool_/8226332)
- Practitioners report that E2E testing in microservices causes delivery delays and bugs that are hard to isolate. — [Waseem et al., arXiv 2108.03384](https://arxiv.org/pdf/2108.03384)
- Cost data point: Mutta's case study generated more than 15k mutants and ran about 87k E2E test runs in total **(snippet)**. — [IRIS UniGe record](https://iris.unige.it/handle/11567/1122536)
- Equivalent mutants: MUTANDIS (Mirshokraie, Mesbah, Pattabiraman) guides JS mutant generation with static and dynamic analysis and reports more than 93% non-equivalent mutants **(snippet)**. — [UBC DSL: Guided mutation testing for JS web apps](https://blogs.ubc.ca/dependablesystemslab/2015/01/21/guided-mutation-testing-for-javascript-web-applications/). Google filters "arid" lines to cut unproductive mutants. — [State of Mutation Testing at Google](https://research.google/pubs/state-of-mutation-testing-at-google/)

### Inferences
- For a TDD guard that blocks on survivors, a timeout or flaky failure during the E2E second pass must not be read as "killed" without a check. The deterministic recipe: confirm the unmutated stack is green on the selected tests first (Infection's warning), use a timeout derived from the baseline (Stryker/PIT formula), and rerun on disagreement, as Shi et al. did. Reporting timeouts and infra errors as their own status, as Stryker's RuntimeError and cosmic-ray's incompetent do, keeps them out of "killed".
- Infra failures (container didn't start, DB not ready) must be told apart from test failures by exit codes or structured reports (`docker compose up --wait` exit code, healthchecks, a junit/Playwright JSON reporter), not by log text. Otherwise they show up as false kills.
- Cost scales as mutants × selected E2E tests × (stack restart + test time). Limiting to changed lines (as todd, Infection `--git-diff-lines` and Google do), filtering by union coverage first, and running unit tests first (todd's existing first pass) are the levers the sources support.

### Gaps
- No quantitative study found on flakiness rates specifically for E2E-driven mutation runs. Shi et al. used unit-level PIT suites.
- Couldn't get Mutta's timing, flakiness handling or per-mutant deploy mechanism (full text not accessible).
- Earlier web mutation work (webMuJava, Praphamontripong & Offutt, ICST 2010, HTML/JSP operators) is known only from a tools directory listing; the paper itself was not read. — [mutationtesting.uni.lu tools](https://mutationtesting.uni.lu/tools.php)
- Angular/TypeScript-specific operators (Augustin, Winkelmann, Kuchen 2025) and DOM-level mutation (2024) appeared only in search snippets with no stable primary link retrieved.
- EvoMaster: I found nothing on using EvoMaster system tests as the killing suite for code mutants inside services. One LLM REST-testing study reports EvoMaster at a 31.0% mutation score on hand-written requirement mutants, which isn't comparable to code mutants. — [Requirement-Aware LLM Testing for Backend REST APIs](https://www.researchgate.net/publication/407162719_Requirement-Aware_LLM_Testing_for_Backend_REST_APIs)
