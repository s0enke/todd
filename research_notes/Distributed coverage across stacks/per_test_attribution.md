# Per-test coverage attribution across services (distributed test-to-code mapping)

Status: researched 2026-10-21. About 18 tool calls. Primary vendor docs fetched where reachable. Two Atlassian pages were locked, and the Elsner et al. PDF returned HTTP 429, so its details come from search snippets only. Anything marked **[unverified]** is from background knowledge, not a page fetched in this session.

## 1. How to mark the "current test" across processes (propagation, dump/reset, serialisation)

### Takeaway
There are two families. (a) **Time-sliced:** tell every coverage agent "test X starts now / ends now", then dump and reset its counters. This is simple and language-neutral, but sound only when tests run serially against an otherwise idle system. (b) **Request-tagged:** carry a test ID in every request, usually as W3C/OpenTelemetry `baggage`, and have each service's agent attribute coverage to that ID. This allows parallelism, but every hop needs context propagation and an agent that can split coverage by request context. Off-the-shelf language coverage tools (Go, coverage.py, JaCoCo) only support (a) natively.

### Cited findings
**Time-sliced (start/end signalling plus dump/reset)**
- Teamscale Java profiler REST API: `POST /test/start/{uniformPath}` "Signals to the profiler that the test with the given uniformPath is about to start" and `POST /test/end/{uniformPath}` "…has just finished". The end call takes `result` (required) plus optional `duration` and `message`. `GET /test` returns the current test. — [Teamscale testwise coverage recording](https://docs.teamscale.com/reference/coverage-profilers/teamscale-java-profiler/testwise-coverage-recording/)
- Teamscale `tia-mode` controls where each test's coverage goes. `exec-file` writes a `*.exec` file (default). `disk` writes JSON. `http` returns the test's coverage as JSON in the response to `/test/end`. `teamscale-upload` uploads at `/testrun/end`. The `http` mode "allows the caller to handle merging coverage of multiple tests into one testwise coverage report", which the docs suggest for profiling several microservices at once. — [same page](https://docs.teamscale.com/reference/coverage-profilers/teamscale-java-profiler/testwise-coverage-recording/)
- Teamscale's generic approach for any technology is to "run each of your tests separately, gather test coverage for only that one test", then merge the per-test reports with `teamscale-build` and upload with `teamscale-upload`. For the Maven plugin: "Parallelized tests are not supported"; TIA-enabled builds need `forkCount` and `threadCount` set to 1. — [Teamscale: providing testwise coverage](https://docs.teamscale.com/howto/providing-testwise-coverage/)
- Teamscale manual/system tests: "The profiler simply records all code that is being executed while your application is running." Backend coverage reached through a separate frontend is captured because frontend requests trigger backend code. The page does not describe concurrency handling. — [Teamscale manual tests](https://docs.teamscale.com/howto/setting-up-profiler-tga/manual-tests/)
- Go `runtime/coverage`: `ClearCounters()` "clears/resets all coverage counter variables in the currently running program". It is "not supported for programs not using atomic counter mode" and errors if the binary was not built with `-cover`. `WriteCounters(w)` / `WriteCountersDir(dir)` write "a snapshot taken at the point of the invocation"; `WriteMeta` / `WriteMetaDir` write the metadata. — [pkg.go.dev runtime/coverage](https://pkg.go.dev/runtime/coverage)
  - So a Go service built with `go build -cover -covermode=atomic` can expose a test-only endpoint that calls WriteMetaDir, then WriteCountersDir, then ClearCounters at each test boundary. Go ships no such endpoint, so the integrator writes it (inference). The package was added in Go 1.20 together with `go build -cover` / `GOCOVERDIR` **[unverified version]**.
- coverage.py dynamic contexts: `[run] dynamic_context = test_function` starts a new context per test function. A test runner or other tool "can call the `Coverage.switch_context()` method to set the context explicitly". Code run before any context is set goes into the empty-string context. Each context's data is recorded separately in the `.coverage` SQLite file. `coverage html --show-contexts` shows per-line context lists. pytest-cov exposes this as `--cov-context`. — [coverage.py: Measurement contexts](https://coverage.readthedocs.io/en/latest/contexts.html)
  - In a Python *server* process, a test-only hook that calls `cov.switch_context(test_id)` gives per-line, per-test attribution without dump/reset. It is still time-sliced: any request handled while the context is X is credited to X (inference).
- JaCoCo agent: `output=tcpserver` (agent listens on a port; tools connect to fetch data) or `tcpclient` (agent connects out). Both allow "optional execution data reset and execution data dump". There is a `sessionid` option, and with `jmx=true` the agent exposes `org.jacoco:type=Runtime`. The TCP and JMX modes "do not provide any authentication mechanism". — [JaCoCo Java agent](https://www.jacoco.org/jacoco/trunk/doc/agent.html). The `jacococli dump --reset` command is the usual per-test dump-and-reset **[unverified this session]**.
- Microsoft TIA (VSTest) collects inside IIS/services through a `.runsettings` data collector with `InstrumentIIS`, `ImpactLevel=file` and `ServicesToInstrument`. Tests run serially under TIA with VS2015. — [Microsoft Learn TIA](https://learn.microsoft.com/en-us/azure/devops/pipelines/test/test-impact-analysis)

**Request-tagged (header/baggage propagation)**
- SeaLights "uses OpenTelemetry to propagate the context of your tests", in two ways: **baggage** or a **cookie**. The test framework sets the test name and test session ID. The front-end agent (`slnodejs scan … --instrumentForBrowsers --enableOpenTelemetry`) and the back-end agent (Java: `-Dsl.otelEnabled=true -Dsl.otelConfiguration.enabled=true -Dsl.otelConfiguration.loadEmbeddedAgent=true -Dsl.featuresData.codeCoverageManagerVersion=v3`) each need flags. The stated goal is an "almost 1:1 relationship between a test and the code". — [SeaLights: context propagation](https://docs.sealights.io/knowledgebase/setup-and-configuration/integrations/testing-frameworks-integration/improve-test-optimization-with-context-propagation)
- SeaLights Playwright example: the baggage keys are `x-sl-test-name` and `x-sl-test-session-id`. A `beforeEach` dispatches a `set:baggage` CustomEvent in the page, and the browser agent then colours outgoing HTTP calls "by using the `baggage` header". `afterEach` dispatches `delete:context`. Parallel execution is not discussed. — [Sealights/sealights-integration-examples playwright-browser-agent-otel](https://github.com/Sealights/sealights-integration-examples/tree/main/playwright-browser-agent-otel)
- SeaLights links the test listener to the system under test with a **Lab ID** (or a Build Session ID where Lab ID is unsupported). For functional tests, the backend must be ready to receive "test footprints" before the tests run. — [SeaLights support wiki (search snippet; page locked when fetched)](https://sealights.atlassian.net/wiki/spaces/SUP/pages/3443195907)
- W3C/OTel baggage is a key-value store that "lets you propagate any data you like alongside context". It is the standard carrier for a test ID across HTTP hops. — [opentelemetry.io: Baggage](https://opentelemetry.io/docs/concepts/signals/baggage/)
- Datadog correlates frontend and backend through RUM plus APM. This needs APM tracing on the target services, an HTTP server that supports distributed tracing, and `allowedTracingUrls` in the Browser SDK. Test Optimization can link browser test sessions to RUM (opt-in; Cypress, Selenium, Playwright). This gives *trace* correlation, not per-test code coverage in services. — [Datadog: correlate RUM and traces](https://docs.datadoghq.com/opentelemetry/correlate/rum_and_traces/); [Datadog: instrument browser tests with RUM](https://docs.datadoghq.com/continuous_integration/guides/rum_integration/)

### Inferences
- For todd, the time-sliced model has the lowest integration cost across Go, PHP, Python and TS. The runner signals each service at test boundaries (dump plus reset, or switch context), and E2E tests run serially. Its soundness assumption is "no background work leaks across test boundaries". Async jobs, queues, cron jobs and in-flight requests break that assumption. A settle or quiesce step before dumping helps, but cannot guarantee it.
- Request-tagged attribution only works if the coverage tool can bucket counters by request context. Go `-cover`, coverage.py contexts and JaCoCo all use **global** counters, so request tagging with standard tools in practice still means serialisation. SeaLights builds its own agents to avoid this (its `codeCoverageManagerVersion=v3` flag hints at a context-aware collector, but the internals are undocumented).
- PHP (Xdebug/PCOV) and V8/Istanbul (`window.__coverage__`) are similar: global per-process counters that can be read and reset. Browser coverage can be read per test from `window.__coverage__` (Datadog's Cypress integration does this, see §2). PHP-FPM worker pools mean one "service" is several processes, so a dump has to cover every worker **[inference; PHP specifics not researched here]**.
- Mis-attribution risk in the time-sliced model goes both ways. Leaked background work gives false positives (extra lines credited to a test), which is safe for test selection. Work that finishes after the dump gives false negatives (missed lines), which is **unsafe**: a mutant could be judged "not covered by any test" or have its covering test skipped.

### Gaps
- The SeaLights docs do not say how attribution works without propagation (time windows per test session?) or how parallel tests are handled.
- No primary source found for a context-aware (per-request) line coverage collector in Go, Python or PHP.
- Keploy was not researched (out of call budget). As far as known, it records and replays API traffic and is not a per-test coverage attribution tool **[unverified]**.

## 2. Commercial TIA products: how they attribute across services, what they install, freshness, and safety

### Takeaway
Only **SeaLights** documents true cross-service, per-test code attribution (agents in every service plus OTel baggage or cookie propagation). **Teamscale** does it with profilers on every service and test start/end signalling, which in practice means serial tests. **Datadog TIA** is coverage-based but in practice in-process: it offers suite/file-level skipping, Cypress browser coverage via `window.__coverage__`, and "unskippable" marks for tests that hit remote services. **Microsoft TIA** is single-machine, managed (.NET Framework) code only. **Launchable** (now apparently CloudBees Smart Tests) is ML-predictive and not coverage-based. All coverage-based products fall back to running everything when they can't reason about a change.

### Cited findings
**Datadog Test Impact Analysis (Test Optimization)**
- Per-test (or per-suite) coverage is "transparently collected". A test is skipped only if there is "a record of the test passing in a commit where the covered and tracked files are identical to the current commit". With no such record it is not skipped, because Datadog "cannot guarantee a passing status". It searches previous tests in all relevant past commits, not only the last diff. A change to a *tracked file* reruns all tests. It "begins working immediately after a baseline of code coverage is gathered". — [Datadog TIA: how it works](https://docs.datadoghq.com/tests/test_impact_analysis/how_it_works/)
- Granularity is file-level: the matching works on "covered files". JavaScript skips "entire *test suites* (test files) rather than individual tests". For Cypress, "you must instrument your web application with code coverage" and dd-trace reads `window.__coverage__`. — [Datadog TIA JavaScript setup](https://docs.datadoghq.com/tests/test_impact_analysis/setup/javascript.md)
- Unskippable tests exist because coverage "may not be sufficient", e.g. for tests that read text files or call remote REST APIs. Marking a test unskippable "ensures that Test Impact Analysis runs them regardless of coverage data". — [Datadog TIA Java setup](https://docs.datadoghq.com/tests/test_impact_analysis/setup/java.md); [JS setup](https://docs.datadoghq.com/tests/test_impact_analysis/setup/javascript.md)
- The JS page notes that changes to an external service do not affect test code coverage. Nothing in the docs suggests backend services' coverage is attributed to tests. — [Datadog TIA JavaScript setup](https://docs.datadoghq.com/tests/test_impact_analysis/setup/javascript.md)
- Languages: .NET, Java, JavaScript, Python, Swift, Ruby, Go. — [Datadog TIA setup index](https://docs.datadoghq.com/tests/test_impact_analysis/setup/)

**SeaLights (Tricentis)**
- Agents: a build scanner plus agents on front-end (Node/browser instrumentation) and back-end (Java test listener as `-javaagent`, also via `JAVA_TOOL_OPTIONS`/`SEALIGHTS_OPTS`), linked to the test runner by Lab ID. Context propagates by OTel baggage or cookie (see §1). — [SeaLights context propagation](https://docs.sealights.io/knowledgebase/setup-and-configuration/integrations/testing-frameworks-integration/improve-test-optimization-with-context-propagation); [SeaLights Java agent: running tests](https://docs.sealights.io/knowledgebase/setup-and-configuration/sealights-agents-and-plugins/java-agent/default-usage-cli/running-tests)
- "Almost 1:1" test-to-code mapping is the vendor's claim, with no published accuracy evaluation found (**marketing claim**). Staleness and refresh policy and full-run triggers were not found in the fetched docs.

**Teamscale (CQSE)**
- Profilers are attached to the application (Java, .NET, JavaScript profilers listed). Per-test coverage comes from REST start/end signalling (Java) or from running each test separately. Parallel tests are unsupported in the Maven plugin. `http` mode lets a caller merge several microservices' per-test coverage. — [Teamscale testwise recording](https://docs.teamscale.com/reference/coverage-profilers/teamscale-java-profiler/testwise-coverage-recording/); [providing testwise coverage](https://docs.teamscale.com/howto/providing-testwise-coverage/); [manual tests](https://docs.teamscale.com/howto/setting-up-profiler-tga/manual-tests/)

**Microsoft Test Impact Analysis (Azure Pipelines, VSTest v2)**
- "Safe fallback. For commits and scenarios that TIA can't understand, it falls back to running all tests." It is "scoped to only managed code, and single machine topology". HTML/CSS changes cause a full run. An unknown file type in a commit causes a full run. It can "run all tests at a configured periodicity" (recommended). `DisableTestImpactAnalysis=true` forces a full run. Selection = impacted tests + previously failing tests + new tests. — [Microsoft Learn TIA](https://learn.microsoft.com/en-us/azure/devops/pipelines/test/test-impact-analysis)
- Not supported: "Multi-machine topology (where the test is exercising an app deployed to a different machine)", .NET Core, data-driven tests, adapter-level parallelism. Services under IIS on the same machine can be profiled (`InstrumentIIS`, `ServicesToInstrument`, `ImpactLevel=file`). — [same](https://learn.microsoft.com/en-us/azure/devops/pipelines/test/test-impact-analysis)
- Escape hatch: a user-supplied XML dependency map (`TIA.UserMapFile`) of the form test → dependencies. It can be approximate, and is meant for other languages or tests and code on different machines. To validate, run the selected tests and then all tests and compare. — [same](https://learn.microsoft.com/en-us/azure/devops/pipelines/test/test-impact-analysis)
- The page metadata shows ms.date 2018 (updated_at 2026-05). The feature looks unmaintained, with .NET Core unsupported (inference from the page).

**Launchable / CloudBees Smart Tests**
- Predictive Test Selection "uses machine learning to select the right tests to run for a specific code change", based on "data from past test runs". The login link points to "cloudbees-smart-tests", which suggests a rebrand **[unverified]**. — [Launchable PTS](https://help.launchableinc.com/features/predictive-test-selection/)
- No coverage and no agents in services (the docs say nothing about either). It works on test names, results and change metadata **[partly unverified; the fetched page is a short overview]**. It is unsound by design, a probabilistic trade-off between confidence and time.

### Inferences
- The common safety pattern across Datadog and Microsoft: (1) no coverage record means run the test; (2) a change to a file the tool can't map (tracked/config/unknown type) means run all; (3) periodic full runs; (4) manual "unskippable" overrides for tests with out-of-coverage dependencies such as fixtures, remote APIs and DBs. todd's line → tests map could adopt the same rules: a line with no map entry gets all E2E tests, and a stale map forces a full refresh.
- Datadog's freshness model is elegant. It does not "refresh a map". Each test result is keyed by the content hash of the files it covered, and a test may be skipped only when all of its covered files are identical to a commit where it passed. todd could key each per-test coverage record by the hashes of the files it covers, so that changes in any service invalidate just the affected tests (inference).

### Gaps
- SeaLights' staleness, refresh and full-run policies and its handling of parallel tests: not found in public docs.
- Whether Datadog collects coverage from backend services during E2E tests: no documentation found. It appears not to.
- Launchable model details (features, retraining cadence): the overview page lacked them, and subpages were not fetched.

## 3. Open-source and academic approaches (RTS for microservices and E2E, tracing-based)

### Takeaway
The academic work is thin. The key reference is Elsner et al., AST 2022 (microRTS), which uses distributed traces of E2E tests across microservices at method granularity. Its finding: naive cross-service traces select **all** tests, and filtering to make selection useful costs safety. Other work uses coarser artifacts (API gateway logs → service-level dependencies). No arXiv or academic tool was found that turns OTel spans into line-level per-test coverage.

### Cited findings
- Elsner, Bertagnolli, Pretschner, Klaus, "Challenges in Regression Test Selection for End-to-End Testing of Microservice-based Software Systems", AST 2022, pp. 1–5. It proposes **microRTS**, distributed RTS for manual and automated E2E tests. Case study: 20 manual E2E tests across 12 versions of the German Corona-Warn-App backend. The initial selection picked all tests. Semi-automated trace filtering cut effort by 10–50%. Method-level traces worked better than class-level for manual E2E tests. — [author PDF, mediaTUM](https://mediatum.ub.tum.de/doc/1657216/document.pdf) (details from search snippets; fetch hit HTTP 429); [dblp AST 2022](https://dblp.dagstuhl.de/db/conf/ast/ast2022.html). DOI not confirmed.
- MRTS-BP (Beihang, Journal of Cloud Computing, 2023) mines service dependencies from **API gateway logs** rather than code. Its authors report fewer tests and less time than retest-all and a CFG baseline while keeping fault detection. — [BUAA research portal](https://research.buaa.edu.cn/zh/publications/a-microservice-regression-testing-selection-approach-based-on-bel/); [Springer Professional](https://www.springerprofessional.de/a-microservice-regression-testing-selection-approach-based-on-be/24025170)
- Ruth and Tu (WWW 2007 poster): safe RTS for end-to-end verification of web services, a precursor to microservice RTS. — [WWW2007 poster 984](https://www2007.cpsc.ucalgary.ca/poster984.php)
- Trace-based testing (asserting on OTel traces produced by a test) exists in practice, e.g. an OpenSearchCon 2023 talk, but it is about assertions, not test selection. — [OpenSearchCon 2023 session](https://opensearch.org/events/opensearchcon/2023/north-america/sessions/fast-track-integration-tests-with-distributed-traces.html)

### Inferences
- OTel spans give **endpoint/service-level** attribution for free once a test ID is on the trace (via baggage or a root span per test). Line-level attribution still needs a coverage agent. A hybrid could work: spans establish which services and endpoints a test touched, and per-service line coverage is sliced by test boundary.
- Elsner's "all tests selected" result is the cautionary tale. Shared startup, auth, middleware and logging code is covered by every E2E test, so any change there selects everything. For todd's per-mutant selection that is correct, not a problem: a mutant in shared middleware *should* face all E2E tests. The cost is runtime, not soundness.

### Gaps
- No arXiv or ICSE/FSE/ISSTA paper found that evaluates OTel-span-based test selection or per-request line coverage. A targeted search ("trace-based regression test selection", "test impact analysis microservices ICST") might find more.
- Full text of microRTS (its propagation mechanism: Zipkin/Jaeger? header-based?) not verified.

## 4. Granularity trade-offs and soundness

### Takeaway
Finer granularity (line) gives smaller selections but needs per-test line coverage in every service. Coarser granularity (file, endpoint, service) is cheaper and more robust to small timing errors but selects more tests. Every documented product chooses **file-level** (Datadog, Microsoft `ImpactLevel=file`) or method-level (microRTS), and pairs it with run-all fallbacks. None claims soundness for cross-service E2E tests.

### Cited findings
- Datadog matches on covered and tracked *files*, and JS skips at suite (file) level. — [how it works](https://docs.datadoghq.com/tests/test_impact_analysis/how_it_works/); [JS setup](https://docs.datadoghq.com/tests/test_impact_analysis/setup/javascript.md)
- Microsoft uses `ImpactLevel=file`, runs all tests for unknown file types, and supports approximate user maps. — [Microsoft Learn TIA](https://learn.microsoft.com/en-us/azure/devops/pipelines/test/test-impact-analysis)
- microRTS: method-level beats class-level for manual E2E tests. — [Elsner et al. 2022](https://mediatum.ub.tum.de/doc/1657216/document.pdf)
- Coverage misses non-code inputs (fixture files, remote APIs), hence "unskippable". — [Datadog Java setup](https://docs.datadoghq.com/tests/test_impact_analysis/setup/java.md)

### Inferences
- Ways a cross-service map can miss a test (unsound):
  1. work after the dump (async jobs, queues, cron jobs, lazy flush);
  2. a process not instrumented (sidecar, worker container, PHP-FPM worker not dumped);
  3. behaviour driven by DB, schema or config that coverage doesn't see;
  4. a lost propagation header (a hop without OTel instrumentation, or a message bus);
  5. browser code bundled or minified without source maps;
  6. a stale map after code changes that move lines.
- Fallbacks to adopt: treat "line not in map" as "run all E2E tests"; invalidate per-test records when any covered file's hash changes (Datadog model); do periodic full refreshes (Microsoft); allow a per-test "always run" override (Datadog unskippable); serialise E2E tests and quiesce before each dump.
- For todd's mutant-to-tests selection, the asymmetric risk matters most: extra attribution (over-approximation) only costs time, while missed attribution leads to wrong "survived" or "no coverage" verdicts. So prefer over-approximation: wider time windows, dumping after a settle delay, and coarser fallbacks.

### Gaps
- No empirical data found on attribution error rates for time-sliced versus propagated attribution in E2E settings.
