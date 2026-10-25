# Frontend (browser JS/TS) coverage in E2E tests, and merging it with backend coverage

Researched 2026-10-21. Sources are official docs, READMEs and the CDP protocol definition, unless a source is marked third-party. Items under "Inferences" are my reasoning, not sourced facts.

## 1. Mechanisms: native V8 coverage vs. Istanbul instrumentation

### Takeaway
There are two ways to collect frontend coverage. (a) **Native V8 coverage** comes through the Chrome DevTools Protocol (CDP) `Profiler` domain. It needs no build changes but works only in Chromium. (b) **Istanbul instrumentation** happens at build time (babel/vite/nyc). Counters land in `window.__coverage__`, which the test harness reads. It works in any browser but changes the build. Both give structured JSON, so neither depends on parsing tool output.

### Cited Findings
- CDP `Profiler.startPreciseCoverage` "Enable[s] precise code coverage… Coverage data for JavaScript executed before enabling precise code coverage may be incomplete. Enabling prevents running optimized code and resets execution counters." Parameters: `callCount` ("Collect accurate call counts beyond simple 'covered' or 'not covered'"), `detailed` ("Collect block-based coverage"), `allowTriggeredUpdates` ("Allow the backend to send updates on its own initiative"). It returns a monotonically increasing `timestamp`. — [CDP js_protocol.json](https://raw.githubusercontent.com/ChromeDevTools/devtools-protocol/master/json/js_protocol.json) (human-readable page: [Profiler domain](https://chromedevtools.github.io/devtools-protocol/tot/Profiler/))
- `Profiler.takePreciseCoverage`: "Collect coverage data for the current isolate, and resets execution counters." It returns `ScriptCoverage[]` plus a `timestamp`. `stopPreciseCoverage` "releases unnecessary execution count records and allows executing optimized code." `getBestEffortCoverage` "may be incomplete due to garbage collection." — [CDP js_protocol.json](https://raw.githubusercontent.com/ChromeDevTools/devtools-protocol/master/json/js_protocol.json)
- Playwright's `page.coverage` wraps this API: "Coverage APIs are only supported on Chromium-based browsers." `stopJSCoverage()` returns entries with `url`, `scriptId`, `source` and `functions[]`. Each function has `isBlockCoverage` and `ranges` holding offsets and counts, which the docs call the "V8-specific coverage format". — [Playwright Coverage API](https://playwright.dev/docs/api/class-coverage)
- Playwright's `resetOnNavigation` defaults to `true`, and the docs warn that "passing `false` does not guarantee that coverage persists through navigations". Anonymous (`eval`/`new Function`) scripts are excluded unless `reportAnonymousScripts: true` is set. — [Playwright Coverage API](https://playwright.dev/docs/api/class-coverage)
- Istanbul route: "Cypress does not instrument your code - you need to do it yourself." The options are `nyc instrument`, `babel-plugin-istanbul` and `vite-plugin-istanbul`. Instrumented code keeps its counters in `window.__coverage__`. "Once the plugin is in place, `window.__coverage__` will be populated when the app runs in the browser." By default these tools instrument app code only, not `node_modules`. — [Cypress code coverage guide](https://docs.cypress.io/app/tooling/code-coverage)
- Monocart Coverage Reports (MCR) accepts both V8 data and Istanbul data. "If the V8 data format is used for Istanbul reports, it will be automatically converted from V8 to Istanbul." — [monocart-coverage-reports README](https://github.com/cenfun/monocart-coverage-reports)

### Inferences
- `takePreciseCoverage` resets the counters. Calling it at each test boundary should therefore give per-test deltas from a single long-lived browser, without restarting it. This follows from the spec text, but I did not test it.
- Enabling precise coverage disables optimized code (per the spec), so expect slower JS execution during coverage runs.

### Gaps
- I found no official CDP documentation of exact V8 slowdown figures.

## 2. Playwright

### Takeaway
Playwright has two paths. The native path is `page.coverage` (Chromium-only V8 data, converted with `v8-to-istanbul` or MCR). The other path is a custom fixture that reads Istanbul's `window.__coverage__` and works in all browsers. Both are naturally per-test, because a fixture wraps each test.

### Cited Findings
- The official docs example converts each `stopJSCoverage()` entry with `v8-to-istanbul`: create a converter from the script source, call `applyCoverage(entry.functions)`, then `toIstanbul()`. — [Playwright Coverage API](https://playwright.dev/docs/api/class-coverage)
- `v8-to-istanbul` needs the original source, because "its contents are used during the conversion algorithm". It supports `/* v8 ignore next|next N|start/stop */` hints (before 9.2.0 these had to be written as `c8 ignore`). Its README does not discuss source maps. — [v8-to-istanbul README](https://github.com/istanbuljs/v8-to-istanbul)
- MCR integrates with Playwright through `page.coverage.startJSCoverage()/startCSSCoverage()` and a fixture example. It also has an `MCR.CDPClient` for raw CDP sessions (Playwright, Puppeteer, Node debug port). — [MCR README](https://github.com/cenfun/monocart-coverage-reports)
- MCR multi-process flow: the main process calls `cleanCache()`, each worker calls `add()`, and the main process calls `generate()`. Data is staged in `[outputDir]/.cache`. `inputDir` merges saved `raw` reports from separate runs (shards). MCR 3.x requires Node ≥ 22.15.0. — [MCR README](https://github.com/cenfun/monocart-coverage-reports)
- Istanbul-based Playwright pattern (third-party demo repo by Playwright maintainer Max Schmitt): a `baseFixtures.ts` overrides `context`. An init script sends `window.__coverage__` to an exposed `collectIstanbulCoverage` function on `beforeunload`. That function writes each payload to a uniquely named JSON file in `.nyc_output`, and on teardown the fixture flushes all open pages after each test. The repo notes that `page.coverage` "is Chromium-only — no Firefox or WebKit", while instrumentation "is collected the same way in every browser". Tested versions: Playwright 1.60, vite-plugin-istanbul 9, nyc 18. — [mxschmitt/playwright-test-coverage](https://github.com/mxschmitt/playwright-test-coverage), [baseFixtures.ts](https://raw.githubusercontent.com/mxschmitt/playwright-test-coverage/main/e2e/baseFixtures.ts)

### Inferences
- In the demo fixture, each test writes its own UUID-named file. Naming the file after the test ID instead would give per-test Istanbul JSON for free. I did not see this done in the repo.

### Gaps
- I found no official Playwright doc, issue or changelog stating any plan for Firefox/WebKit coverage. Only the docs statement "only supported on Chromium-based browsers" exists.

## 3. Cypress (@cypress/code-coverage) and its "full stack" coverage

### Takeaway
The Cypress plugin reads `window.__coverage__` after each test and **merges it into one combined report per run**, written to `.nyc_output` plus lcov/HTML. Backend coverage is pulled over HTTP from a `GET /__coverage__` endpoint at the end of the run. This is the only built-in "frontend + backend in one report" mechanism I found, and it covers only JS (Istanbul-instrumented Node) backends.

### Cited Findings
- The plugin "merges coverage from each test and saves the combined result." For parallel runs, "copy the produced code coverage report into a common folder under a unique name to avoid overwriting it", then run `nyc merge`. — [Cypress code coverage guide](https://docs.cypress.io/app/tooling/code-coverage)
- Full stack: instrument the server with `nyc` (`nyc --silent node src/server`) and expose coverage through `@cypress/code-coverage/middleware/express` or `/hapi`, or "define a `GET /__coverage__` endpoint and return the `global.__coverage__` object". Point the plugin at it with `codeCoverage.url`, which accepts a single URL or an array. Server coverage "will be requested at the end of the test run" and merged with client coverage. — [Cypress guide](https://docs.cypress.io/app/tooling/code-coverage); [@cypress/code-coverage README](https://github.com/cypress-io/code-coverage)
- Related flags are `expectBackendCoverageOnly` and `expectFrontendCoverageOnly`. Large reports can time out, which `sendCoverageBatchSize` mitigates. — [@cypress/code-coverage README](https://github.com/cypress-io/code-coverage)
- Config migration: `Cypress.env()` was deprecated in v15.10.0 and will be removed in Cypress 16. The `codeCoverage` key moves from `env` to `expose`. — [@cypress/code-coverage README](https://github.com/cypress-io/code-coverage)
- Filtering: `exclude` globs, nyc `include`/`exclude`, `all: true` (placeholders for unvisited files), and `excludeAfterRemap: true` (exclusions applied after source-map remapping). — [@cypress/code-coverage README](https://github.com/cypress-io/code-coverage)
- The Cypress guide does not mention V8/native coverage. Its approach is Istanbul-only. A third-party `cypress-monocart-coverage` plugin exists. — [Cypress guide](https://docs.cypress.io/app/tooling/code-coverage); [MCR README](https://github.com/cenfun/monocart-coverage-reports)

### Inferences
- The backend endpoint is fetched once at the end of the run, not per test. Out of the box, backend coverage cannot be attributed to individual E2E tests. You would need to reset and fetch the backend per test yourself.
- The `/__coverage__` endpoint contract returns Istanbul JSON, so it only fits JS backends. Go/PHP/Python backends need their own dump mechanism plus format conversion.

### Gaps
- The README does not document exact reset semantics (per test vs. per spec). It only mentions "reset code coverage in interactive mode" in a debug log.

## 4. Puppeteer, WebDriver/Selenium, Firefox/WebKit

### Takeaway
Puppeteer has the same CDP-based `page.coverage` (Chromium). Firefox and WebKit have no native coverage API usable from these tools. For non-Chromium browsers, or Selenium/WebDriver, the practical route is Istanbul instrumentation and reading `window.__coverage__` through script execution.

### Cited Findings
- Puppeteer's `page.coverage` offers `startJSCoverage/stopJSCoverage/startCSSCoverage/stopCSSCoverage`. Its docs say: "To output coverage in a form consumable by Istanbul, see puppeteer-to-istanbul." — [Puppeteer Coverage class](https://pptr.dev/api/puppeteer.coverage)
- MCR notes that Puppeteer needs `includeRawScriptCoverage: true` to obtain raw V8 data. It lists browser V8 coverage as Chromium-only and Safari/Firefox as unsupported. — [MCR README](https://github.com/cenfun/monocart-coverage-reports)
- Instrumentation works the same in every browser. — [mxschmitt/playwright-test-coverage](https://github.com/mxschmitt/playwright-test-coverage) (third-party)
- Teamscale's JS profiler (an instrumenter plus a WebSocket "collector") supports Chrome 51+, Firefox 54+, Safari 10+ and Edge 79+. "The obtained coverage is aggregated in the Web browser and sent to a collecting server (the collector) once a second." It is aimed at a deployed system under test driven by manual or automated UI tests. — [Teamscale JS profiler](https://docs.teamscale.com/reference/coverage-profilers/teamscale-javascript-profiler/), [setup how-to](https://docs.teamscale.com/howto/setting-up-profiler-tga/javascript/)

### Gaps
- **Unverified:** whether WebDriver BiDi or Selenium exposes any native JS coverage command. I found no source. Selenium can reach CDP on Chromium, but I did not verify a documented coverage example.
- I found no primary source on Firefox's internal JS coverage being exposed to automation tools.

## 5. Source maps: mapping bundles back to TypeScript

### Takeaway
Both paths depend on source maps for TS/bundled code. Istanbul instruments at transpile time, so its counters already refer to the sources (via babel/vite). V8 coverage is byte ranges on the shipped bundle and must be remapped through the bundle's source map. Inaccurate maps, especially with minification, produce wrong "covered" lines.

### Cited Findings
- MCR maps V8 coverage of bundles to original sources through source maps, so the build must emit them (webpack/rollup/esbuild/vite). It filters on bundle URLs (`entryFilter`) and unpacked sources (`sourceFilter`/`outputFilter`). Source paths from source maps are "virtual" and need `sourcePath` normalization. — [MCR README](https://github.com/cenfun/monocart-coverage-reports)
- MCR's stated limitations: unexpected coverage is usually a source-map accuracy problem, so it recommends `minify: false`. V8→Istanbul output "does not support minified code" and has no bytes metric. "V8 cannot provide effective branch coverage information for `AssignmentPattern`." For non-JS code such as Vue templates/JSX, "a perfect solution may not always be possible." — [MCR README](https://github.com/cenfun/monocart-coverage-reports)
- With pre-instrumented code, nyc must run with `--exclude-after-remap false`, or files remapped into excluded folders get dropped. — [nyc README](https://github.com/istanbuljs/nyc); the Cypress plugin has the matching `excludeAfterRemap`. — [@cypress/code-coverage README](https://github.com/cypress-io/code-coverage)
- Teamscale: "Besides the coverage information, also the source maps of the code in the browser are sent to the collector once." The collector remaps coverage to the original code. — [Teamscale JS profiler](https://docs.teamscale.com/reference/coverage-profilers/teamscale-javascript-profiler/)

### Inferences
- For todd's line-level decisions, Istanbul instrumentation of the TS sources is likely more accurate per line than remapped V8 byte ranges. Istanbul statement maps are generated from the source AST, while V8 depends on source-map fidelity. The cost is a separate instrumented build. MCR's own caveats support this, but I found no head-to-head accuracy study.

### Gaps
- I found no quantitative study of V8 vs. Istanbul line-accuracy differences for TS bundles.

## 6. Per-test attribution

### Takeaway
Most tooling aggregates per run by default (Cypress plugin, nyc, Codecov). Per-test frontend coverage comes from fixture code: one coverage dump per test, either Istanbul JSON from `window.__coverage__` or a V8 `stop/takePreciseCoverage` snapshot. Attributing *backend* lines to the same E2E test requires per-test reset/dump of every backend service, or a commercial agent that correlates requests to tests.

### Cited Findings
- Cypress: per-test coverage is merged into one combined result, and backend coverage is fetched once at end of run. — [Cypress guide](https://docs.cypress.io/app/tooling/code-coverage); [README](https://github.com/cypress-io/code-coverage)
- In the Playwright Istanbul fixture, each test's coverage is written to a separate file in `.nyc_output` (summarized from the source). — [baseFixtures.ts](https://raw.githubusercontent.com/mxschmitt/playwright-test-coverage/main/e2e/baseFixtures.ts)
- CDP `takePreciseCoverage` resets counters on each call, which allows snapshots at test boundaries. — [CDP js_protocol.json](https://raw.githubusercontent.com/ChromeDevTools/devtools-protocol/master/json/js_protocol.json)
- Teamscale: "most coverage tools do not provide coverage information on a per-test level, but rather for the full test run." Teamscale defines a "testwise coverage" upload format, and `teamscale-build` can upload it "if you can already gather per-test(-suite) coverage data". — [Teamscale testwise tutorial](https://docs.teamscale.com/tutorial/generating-testwise-coverage), [testwise format](https://docs.teamscale.com/reference/upload-formats-and-samples/testwise-coverage/)
- SeaLights (Tricentis), commercial: functional tests run against a live instrumented app, and "SeaLights correlates each request with the test that triggered it". A "Lab ID … connects the test listener to the coverage listener." Frontend and backend instrumentation each have their own guides. — [SeaLights Node.js capturing tests](https://docs.sealights.io/knowledgebase/setup-and-configuration/sealights-agents-and-plugins/node.js-agent/capturing-tests)

### Inferences
- A deterministic, open-source way for todd to get per-test, cross-tier attribution is **serial execution with per-test reset/dump at every tier**: browser (Istanbul JSON or CDP snapshot) plus each backend container (its native coverage dump), keyed by test ID. Correlating concurrent requests to tests (SeaLights-style) needs test-ID propagation through requests, which none of the open-source tools above provide.

### Gaps
- I could not confirm whether SeaLights correlates browser and backend coverage for the same test in one lab, or how (headers, time windows). Its docs page was high-level.
- Teamscale's JS profiler page does not mention testwise/per-test recording.
- I found no open-source tool that attributes one E2E test to both frontend and backend lines.

## 7. Combining frontend and backend coverage (formats, merge tools)

### Takeaway
Within JS, Istanbul JSON is the merge format (`nyc merge`, the Cypress plugin, MCR). Across languages, teams typically convert everything to a common report format (lcov or Cobertura) and merge it, or upload per-component reports to a service like Codecov with **flags**. Codecov merges uploads and keeps per-flag views but does not attribute lines per test.

### Cited Findings
- "The nyc merge command is for producing one raw coverage output file that combines the results from many test runs." `temp-dir` defaults to `./.nyc_output`. — [nyc README](https://github.com/istanbuljs/nyc)
- MCR outputs `json`, `lcov`, `lcovonly`, `cobertura`, `clover`, `codecov` and `raw` (for later merging), among others. — [MCR README](https://github.com/cenfun/monocart-coverage-reports)
- The Cypress plugin produces lcov and HTML by default in `coverage/lcov-report`. — [@cypress/code-coverage README](https://github.com/cypress-io/code-coverage)
- Codecov flags "Group coverage reports based on type of tests or sub-projects/teams", applied at upload with `-F`. Multiple reports with one flag are merged. Uploads are flagged per project (e.g. `-F front-end`, `-F back-end`) with per-flag path mapping and targets. "Specifying multiple flags for a single report upload can result in erroneous coverage." Carryforward flags update only the tests that ran. — [Codecov flags](https://docs.codecov.com/docs/flags)

### Inferences
- For todd, the relevant unit is "test → set of (file, line)" across all tiers, not a merged per-run report. Converting the frontend side to Istanbul JSON or lcov and keying files by test ID gives a format that is easy to join with backend per-test dumps. Backend formats (Go coverprofile, PHP clover, Python coverage.py JSON) are covered by other researchers.

### Gaps
- I did not verify lcov merge tooling (`lcov -a`) or Cobertura merge tools in this pass.

## 8. Cost, overhead, flakiness

### Takeaway
Primary sources give only qualitative overhead statements. Precise V8 coverage disables optimized code. Istanbul instrumentation slows the app and inflates bundles. Large coverage payloads can time out in Cypress. Navigation resets and `beforeunload` timing are the main sources of lost coverage, which shows up as flaky attribution.

### Cited Findings
- V8 precise coverage "prevents running optimized code". — [CDP js_protocol.json](https://raw.githubusercontent.com/ChromeDevTools/devtools-protocol/master/json/js_protocol.json)
- Teamscale: instrumented apps can slow down, so instrument only the code you need, because framework/library code adds overhead. A CSP must allow WebSocket connections to the collector. — [Teamscale JS profiler](https://docs.teamscale.com/reference/coverage-profilers/teamscale-javascript-profiler/)
- Cypress plugin timeouts on large reports are mitigated with `sendCoverageBatchSize`. — [@cypress/code-coverage README](https://github.com/cypress-io/code-coverage)
- Playwright `resetOnNavigation: false` "does not guarantee that coverage persists through navigations". — [Playwright Coverage API](https://playwright.dev/docs/api/class-coverage)
- Playwright's Istanbul fixture collects coverage on `beforeunload` and again at teardown, to catch pages still open. — [baseFixtures.ts](https://raw.githubusercontent.com/mxschmitt/playwright-test-coverage/main/e2e/baseFixtures.ts)
- Instrumentation should be enabled only for E2E builds (e.g. behind an env var). — [mxschmitt/playwright-test-coverage](https://github.com/mxschmitt/playwright-test-coverage)

### Inferences
- With Istanbul, full page navigations discard in-page counters unless they are flushed before unload. V8 with default `resetOnNavigation` also resets. A per-test collector has to flush at both navigation and test end to be deterministic.

### Gaps
- I found no primary-source benchmark numbers for V8 precise coverage or Istanbul runtime overhead in browsers.
