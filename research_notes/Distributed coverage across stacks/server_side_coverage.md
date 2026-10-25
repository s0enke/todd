# Out-of-process (server-side) coverage per runtime

Scope: line/statement coverage of code running in a *separate* process (server, worker, CLI binary, often in a container) while tests run elsewhere; dump on demand, reset between tests, merge across processes. Researched 2026-10-21. Claims marked **[unverified]** come from background knowledge, not a fetched primary source.

## Go: integration coverage (`go build -cover`, GOCOVERDIR, runtime/coverage, covdata)

### Takeaway
Go has first-class, structured out-of-process coverage: `-cover` binaries write binary `covmeta`/`covcounters` files to `GOCOVERDIR` on normal exit, and `runtime/coverage` lets a running server dump (`WriteCountersDir`) and reset (`ClearCounters`, atomic mode only) on demand. Data is lost on panic, fatal error, or signal kill unless the program exits via `os.Exit`/`main` return, so servers need a SIGTERM handler or an explicit dump endpoint.

### Cited Findings
- Build: `go build -cover -o myprogram.exe .`; by default only main-module packages are instrumented, dependencies/stdlib are excluded; `-coverpkg` takes a list of *import paths* (not package names) to widen selection — [go.dev/doc/build-cover](https://go.dev/doc/build-cover)
- `-coverpkg=main` does not select the main package; use the import path. Recipe to instrument all non-stdlib deps: `go list -f '{{if not .Standard}}{{.ImportPath}}{{end}}' -deps . | paste -sd ","` → `-coverpkg=...` — [go.dev/doc/build-cover](https://go.dev/doc/build-cover)
- "Binaries built with '-cover' write out profile data files at the end of their execution to a directory specified via the environment variable GOCOVERDIR." If unset the binary still runs and warns `warning: GOCOVERDIR not set, no coverage data emitted` — [go.dev/doc/build-cover](https://go.dev/doc/build-cover)
- Files: `covcounters.<hash>.<pid>.<timestamp>` per run, `covmeta.<hash>` written once (meta-data doesn't change across runs). Many processes can share one GOCOVERDIR without collision (pid+timestamp in name) — [go.dev/doc/build-cover](https://go.dev/doc/build-cover)
- "Programs built with go build -cover will only write out complete profile data at the end of execution if the program invokes os.Exit() or returns normally from main.main." Unrecovered panic or fatal exception (segfault, divide by zero) → "profile data ... will be lost" — [go.dev/doc/build-cover](https://go.dev/doc/build-cover). Signal termination is not mentioned on the page; by implication default SIGTERM/SIGKILL (no `os.Exit`) loses the counters **[inference]**.
- `runtime/coverage` package: "APIs for writing coverage profile data at runtime", aimed at long-running/server programs that don't exit via `os.Exit`. Functions: `WriteCountersDir(dir)`, `WriteCounters(w io.Writer)`, `WriteMetaDir(dir)`, `WriteMeta(w)`, `ClearCounters()`. Counter writes are a snapshot at call time; errors if not built with `-cover` or dir missing — [pkg.go.dev/runtime/coverage](https://pkg.go.dev/runtime/coverage)
- `ClearCounters()` resets all counters; "Clearing of coverage counters is also not supported for programs not using atomic counter mode" (i.e. build with `-covermode=atomic`; flag name is my inference, page says "atomic counter mode") — [pkg.go.dev/runtime/coverage](https://pkg.go.dev/runtime/coverage)
- `go tool covdata <mode> -i=<dir1,dir2,...>`: `percent` (matches `go test -cover`), `textfmt -i=dir -o profile.txt` (legacy text profile usable by `go tool cover -func/-html`), `merge -i=a,b -o merged`; most modes take `-pkg` — [go.dev/doc/build-cover](https://go.dev/doc/build-cover). Other modes (`func`, `subtract`, `intersect`, `debugdump`) exist **[unverified — not on the fetched page; see `go tool covdata -help`]**.
- golang/go#60182 "runtime/coverage: coverage from other binaries is not collected in tests" (opened May 2023, still open, Unplanned): a test that runs a separately built `-cover` binary gets 0% because `testsupport.go` only processes data whose meta hash matches the test binary (filter added for #57924). Maintainer thanm: important that reported numbers "don't incorporate any of the data files" in the shared dir. Workaround used by commenters: own GOCOVERDIR + `go tool covdata` — [github.com/golang/go/issues/60182](https://github.com/golang/go/issues/60182)

### Inferences
- For todd: per-test attribution in Go = (1) build server `-cover -covermode=atomic`, (2) expose a test-only hook (HTTP endpoint or signal handler) calling `ClearCounters()` before a test and `WriteCountersDir(dir/<testid>)` + `WriteMetaDir` after, (3) `covdata textfmt` per dir. All structured, no output parsing.
- Don't rely on `go test -coverprofile` to include subprocess data (#60182); read GOCOVERDIR yourself.
- `docker stop` sends SIGTERM (see Docker section); the Go server must trap SIGTERM and `os.Exit`/return from main, or call `WriteCountersDir` in the handler.

### Gaps
- Runtime overhead of `-cover`/atomic mode: no primary benchmark found.
- Whether a SIGTERM handler that calls `os.Exit` reliably flushes in all cases (e.g. during goroutine-heavy shutdown): not documented.

## Python: coverage.py for servers and subprocesses

### Takeaway
coverage.py supports out-of-process measurement via `COVERAGE_PROCESS_START` + `process_startup()` (or, since 7.10, `[run] patch = subprocess`), parallel-mode per-process data files merged with `coverage combine`, SIGTERM flushing (`sigterm`, 6.4+), on-demand dump via `--save-signal USR1/USR2` (7.10+), and per-test attribution via dynamic contexts / `Coverage.switch_context()`. No documented "reset counters" API for a running server; per-test separation is done with contexts instead.

### Cited Findings
- `[run] patch` (added 7.10): `subprocess` (Python subprocesses "normally won't get coverage measurement"; patch covers `subprocess`, `os.system()`, `execv`/`spawnv` families), `_exit` (save data before `os._exit()`), `execv` (save before exec replaces process), `fork` — [config docs](https://coverage.readthedocs.io/en/latest/config.html); [subprocess docs](https://coverage.readthedocs.io/en/latest/subprocess.html)
- With `patch = subprocess` you also need parallel mode so each process writes its own file, then `coverage combine` — [subprocess docs](https://coverage.readthedocs.io/en/latest/subprocess.html)
- Manual mode: set `COVERAGE_PROCESS_START` to the absolute config path; call `import coverage; coverage.process_startup()` early (e.g. from a `.pth` file) — [subprocess docs](https://coverage.readthedocs.io/en/latest/subprocess.html)
- `[run] parallel`: "Append the machine name, process id and random number to the data file name"; `[run] relative_files` (5.0+) and `[paths]` remapping ("file paths that should be considered equivalent when combining data from different machines") — needed when containers use different source roots — [config docs](https://coverage.readthedocs.io/en/latest/config.html)
- `[run] sigterm` (6.4; always on in 6.3): "register a SIGTERM signal handler to capture data when the process ends due to a SIGTERM signal" — [config docs](https://coverage.readthedocs.io/en/latest/config.html)
- `coverage run --save-signal=USR1|USR2` (added 7.10): "a signal that will trigger coverage to write its collected data"; not on Windows; if the program intercepts that signal, no data is written — [cmd_run docs](https://coverage.readthedocs.io/en/latest/commands/cmd_run.html)
- multiprocessing: `concurrency = multiprocessing` + `sigterm`; processes must exit cleanly (close+join pools) — [subprocess docs](https://coverage.readthedocs.io/en/latest/subprocess.html)
- Contexts: static `--context=LABEL` per run; dynamic `[run] dynamic_context = test_function` (only in-process test functions); or a runner calls `Coverage.switch_context()`; pytest-cov `--cov-context` uses that API. Code measured before any switch goes in the "" context. Data file is SQLite; `combine` retains all contexts; `report/html --contexts=REGEX`, `html --show-contexts` — [contexts docs](https://coverage.readthedocs.io/en/latest/contexts.html)

### Inferences
- For E2E against a separate server, `dynamic_context = test_function` doesn't help (tests run in another process). A per-test approach: in the server, a test-only middleware/endpoint calls `coverage.Coverage.current().switch_context(test_id)` when the driver announces the next test; data then carries per-test attribution in SQLite (`context` table, queryable via `CoverageData.contexts_by_lineno`/`set_query_context`) **[API names unverified]**. Alternatively, one data file per test via `--save-signal` + rename, but a save does not reset counters (not documented as resetting).
- gunicorn/uwsgi prefork workers: worker processes are forks; coverage's fork handling plus `parallel` and `sigterm` should give one file per worker **[unverified — no primary gunicorn/uwsgi/celery doc fetched]**. uwsgi/gunicorn may kill workers with SIGKILL after a timeout → data loss **[inference]**.

### Gaps
- No primary source fetched for gunicorn/uwsgi/celery specifics (`--preload` interaction, `max_requests` recycling, celery prefork pool).
- Overhead: coverage.py has a C tracer and, on Python 3.12+, a `sys.monitoring` core (`COVERAGE_CORE=sysmon`) that is lower-overhead **[unverified]**; no numbers fetched.

## Node / TypeScript: NODE_V8_COVERAGE, c8, nyc/istanbul

### Takeaway
Node's built-in `NODE_V8_COVERAGE=dir` writes V8 `ScriptCoverage` JSON (plus source-map cache) per process, propagates to child processes, and `v8.takeCoverage()` dumps-and-resets on demand while `v8.stopCoverage()` stops. Coverage is NOT written on default SIGINT/SIGTERM termination (node#35212, closed not planned 2026), so servers need signal handlers. c8 turns the JSON into Istanbul reports with source-map remapping.

### Cited Findings
- `NODE_V8_COVERAGE=dir`: Node outputs V8 coverage and Source Map data as JSON to files with a `coverage` prefix; it "will automatically propagate to subprocesses"; set to empty string to prevent propagation — [nodejs.org CLI docs](https://nodejs.org/api/cli.html#node_v8_coveragedir)
- Format: `{"result": [ScriptCoverage...]}` (DevTools Profiler `ScriptCoverage`); experimental `source-map-cache` key keyed by file with `url`, parsed v3 map `data`, `lineLengths` — [nodejs.org CLI docs](https://nodejs.org/api/cli.html#node_v8_coveragedir); [ScriptCoverage type](https://chromedevtools.github.io/devtools-protocol/tot/Profiler#type-ScriptCoverage)
- `v8.takeCoverage()` (v15.1.0/v14.18.0/v12.22.0): writes coverage started by NODE_V8_COVERAGE to disk on demand, can be called repeatedly; "Each time the execution counter will be reset and a new coverage report will be written". One last report is written at exit unless `v8.stopCoverage()` was called — [nodejs.org v8 docs](https://nodejs.org/api/v8.html#v8takecoverage)
- `v8.stopCoverage()`: stops collection so V8 can release counts and optimize code — [nodejs.org v8 docs](https://nodejs.org/api/v8.html#v8stopcoverage)
- node#35212: V8 coverage isn't written when the process gets SIGINT/SIGTERM without a handler; closed as not planned July 2026. bnoordhuis: `process.on("SIGTERM", v8.stopCoverage)` should work, but JS handlers won't run if stuck in a busy loop — [github.com/nodejs/node/issues/35212](https://github.com/nodejs/node/issues/35212)
- c8: uses Node's built-in coverage; `--temp-directory` defaults to `NODE_V8_COVERAGE`; `c8 report` regenerates reports from an existing run; `--all` adds unloaded files at 0%; supports inline and separate source maps, `--exclude-after-remap`; Node >= 12 — [github.com/bcoe/c8](https://github.com/bcoe/c8)
- Graceful shutdown on SIGINT/SIGTERM is required so V8 can write the report; in Docker, a shell entrypoint may not forward signals (use exec form / dumb-init) — [ITNEXT article (secondary)](https://itnext.io/getting-code-coverage-through-integration-tests-in-node-342392300b3a); [Keploy blog (secondary)](https://wp.keploy.io/2024/08/22/how-to-handle-node-js-code-coverage-with-nyc-in-docker-containers/)

### Inferences
- `takeCoverage()` dump-and-reset maps cleanly onto per-test attribution: call it (via a test-only endpoint) at each test boundary, map the newest `coverage-*.json` to the test. Output file naming per call **[unverified: pid-timestamp-counter naming]**.
- nyc/istanbul alternative: source is pre-instrumented (babel-plugin-istanbul / `nyc instrument`), counters live in `global.__coverage__` and can be read/reset from inside the server via an endpoint **[unverified — no primary doc fetched]**. V8 approach needs no build change, so preferable for todd.
- Browser-side TS (frontend) is a separate problem (Chrome DevTools Profiler `takePreciseCoverage`, e.g. Playwright `page.coverage`) — out of scope here **[unverified]**.

### Gaps
- V8 coverage granularity (block vs function, "best-effort" vs "precise count") under NODE_V8_COVERAGE not confirmed from primary docs.
- Worker threads behaviour not documented in fetched sources.
- Overhead numbers not found.

## PHP: pcov, Xdebug, php-code-coverage, phpcov

### Takeaway
PHP has no "coverage dir" env var; out-of-process coverage of php-fpm/Apache is done with an `auto_prepend_file` shim that starts php-code-coverage (driver pcov or Xdebug) per request and serializes a `.cov` file at shutdown, later merged with `phpcov merge`. Each request is its own collection unit, so "reset" is natural and per-test attribution is possible via the test id passed to `CodeCoverage::start()`.

### Cited Findings
- pcov: "A self contained CodeCoverage compatible driver for PHP"; INI `pcov.enabled` (SYSTEM), `pcov.directory` (auto-detects `src`, `lib`, `app`, else cwd), `pcov.exclude` (PCRE), `pcov.initial.memory`, `pcov.initial.files`; API `\pcov\start()`, `\pcov\stop()`, `\pcov\collect($type, $filter)` (`all`/`inclusive`/`exclusive`), `\pcov\clear(bool $files=false)`, `\pcov\waiting()`, `\pcov\memory()` — [github.com/krakjoe/pcov](https://github.com/krakjoe/pcov)
- pcov is line coverage; path coverage not implemented. "zero cost - code runs at full speed" when disabled; with `pcov.enabled=1` "interoperability with Xdebug is not possible" — [github.com/krakjoe/pcov](https://github.com/krakjoe/pcov)
- Xdebug: `xdebug.mode=coverage` only settable in php.ini/startup files (not `.htaccess`/`.user.ini`/`php_admin_value`); `XDEBUG_MODE` env overrides. `xdebug_start_code_coverage(XDEBUG_CC_UNUSED|XDEBUG_CC_DEAD_CODE|XDEBUG_CC_BRANCH_CHECK)`; `xdebug_get_code_coverage()` returns file→line→{1,-1,-2}; branch/path data with BRANCH_CHECK; `xdebug_stop_code_coverage(false)` keeps data — [xdebug.org/docs/code_coverage](https://xdebug.org/docs/code_coverage)
- Xdebug: analysis options "will reduce PHP's performance"; a correctly configured filter gives ~"2-fold speed increase"; filter must be set before code loads, recommended via an auto-prepended file — [xdebug.org/docs/code_coverage](https://xdebug.org/docs/code_coverage)
- php-code-coverage usable as a plain library: `new CodeCoverage((new DriverSelector)->forLineCoverage($filter), $filter)`, `$coverage->start('<name of test>')`, `stop()`, report facade; `Unserializer` reads serialized data — [github.com/sebastianbergmann/php-code-coverage](https://github.com/sebastianbergmann/php-code-coverage) (current line appears to be 14.x, inferred from ChangeLog-14.5.md)
- phpcov `merge` merges multiple `.cov` files (as written by PHPUnit `--coverage-php`) into Clover/OpenClover/Cobertura/Crap4J/PHPUnit XML/HTML/JSONL/text or back to `.cov` (`--php`); `.cov` stores paths relative to a common base; `patch-coverage` exit codes 0/1/2 — [github.com/sebastianbergmann/phpcov](https://github.com/sebastianbergmann/phpcov)

### Inferences
- E2E shim pattern: `auto_prepend_file=coverage_start.php` that builds Filter+CodeCoverage, `start($testIdFromHeader)`, and `register_shutdown_function` that stops and writes a serialized `.cov` (`Report\PHP` writer) to a mounted dir named per request **[pattern not documented in fetched primary sources; unverified]**. Test id can come from a request header set by the E2E driver → deterministic per-test attribution.
- php-fpm long-lived workers are irrelevant for counters since collection is per request; but PHP CLI workers (queue consumers, Swoole/RoadRunner/FrankenPHP worker mode) need explicit start/stop per job **[inference]**.
- pcov is the cheaper driver for line coverage; Xdebug only if branch/path coverage is needed.

### Gaps
- No primary doc found describing the auto_prepend E2E pattern or the `.cov` serialization format stability across php-code-coverage majors (merge needs same version — unverified).
- php-code-coverage `Selector` method names (`forLineCoverage`, `forLineAndPathCoverage`) — only `forLineCoverage` confirmed.

## JVM: JaCoCo agent

### Takeaway
JaCoCo's Java agent records into memory and can dump on exit (file), or serve/push via TCP (`tcpserver`/`tcpclient`) or JMX; `jacococli dump --reset` pulls and resets over TCP, giving dump+reset per test; `merge` combines exec files.

### Cited Findings
- Agent options: `destfile` (default `jacoco.exec`), `append` (default true), `output=file|tcpserver|tcpclient|none`, `address`, `port` (6300), `dumponexit` (true), `sessionid`, `jmx` (`org.jacoco:type=Runtime`), `includes` — [jacoco.org agent](https://www.jacoco.org/jacoco/trunk/doc/agent.html)
- CLI `dump --address --port --destfile [--reset] [--retry] [--quiet]` ("reset execution data on test target after dump"); `merge` "Merges multiple exec files into a new one" — [jacoco.org cli](https://www.jacoco.org/jacoco/trunk/doc/cli.html)

### Inferences
- `tcpserver` + `jacococli dump --reset` per test is the cleanest dump/reset protocol of all runtimes (no app code changes). `sessionid` can label dumps.

### Gaps
- JaCoCo overhead numbers not fetched.

## Docker: getting coverage out of containers, flushing, permissions

### Takeaway
`docker stop` sends SIGTERM then SIGKILL after 10 s (Linux default), so every runtime above except PHP-per-request must flush on SIGTERM (Go: handler + os.Exit; Python: `sigterm=true`; Node: handler calling exit/stopCoverage; JaCoCo: JVM shutdown hook via `dumponexit`). Coverage dirs are bind-mounted volumes; on-demand dump APIs avoid relying on shutdown at all.

### Cited Findings
- "The main process inside the container will receive SIGTERM, and after a grace period, SIGKILL"; default 10 s Linux / 30 s Windows; `--signal`, `--timeout` (-1 disables), `STOPSIGNAL`, `--stop-signal`, `--stop-timeout` — [docs.docker.com docker stop](https://docs.docker.com/reference/cli/docker/container/stop/)
- Shell-form entrypoints may not forward signals to the app; use a signal-forwarding init (dumb-init) — [Keploy blog (secondary)](https://wp.keploy.io/2024/08/22/how-to-handle-node-js-code-coverage-with-nyc-in-docker-containers/)
- Go `.cov`-like files must land in GOCOVERDIR, which must exist (WriteCountersDir errors if dir missing) — [pkg.go.dev/runtime/coverage](https://pkg.go.dev/runtime/coverage)
- Python cross-container path remapping: `[paths]` + `relative_files` — [coverage config](https://coverage.readthedocs.io/en/latest/config.html)

### Inferences
- Permissions: files written by a container running as root on a bind mount are root-owned on the host; run the container with `--user $(id -u):$(id -g)` or a pre-chowned volume **[general Docker knowledge, unverified here]**.
- `docker compose run` one-shot containers exit normally → Go/Python/Node exit-flush works; long-running `compose up` services need SIGTERM handling or explicit dump calls before `compose down`.
- SIGKILL (grace timeout, OOM) loses in-memory counters in every runtime; on-demand dumps after each test bound the loss.

### Gaps
- No primary source on volume UID mapping specifics (rootless Docker, userns-remap).

## Comparison: overhead, flush/reset, merge format, per-test attribution

### Takeaway
All five runtimes can dump on demand; only Go (atomic mode), Node (`takeCoverage` auto-resets), JaCoCo (`dump --reset`), pcov (`\pcov\clear`) and per-request PHP give a true reset. Merge formats are runtime-specific binary/JSON; per-test attribution is native only in coverage.py contexts and php-code-coverage test ids — elsewhere todd must segment by dumping at test boundaries.

### Cited Findings
| Runtime | Enable | Dump while running | Reset | On SIGTERM | Merge | Per-test |
|---|---|---|---|---|---|---|
| Go | `go build -cover`, `GOCOVERDIR` ([doc](https://go.dev/doc/build-cover)) | `WriteCountersDir` ([pkg](https://pkg.go.dev/runtime/coverage)) | `ClearCounters` (atomic mode only) | lost unless app exits via os.Exit/main | `go tool covdata merge`, `textfmt` | dump per test |
| Python | `COVERAGE_PROCESS_START`/`patch=subprocess` ([doc](https://coverage.readthedocs.io/en/latest/subprocess.html)) | `--save-signal USR1/USR2` (7.10) ([doc](https://coverage.readthedocs.io/en/latest/commands/cmd_run.html)) | not documented | `sigterm = true` (6.4+) | `coverage combine` (SQLite) | contexts / `switch_context` ([doc](https://coverage.readthedocs.io/en/latest/contexts.html)) |
| Node | `NODE_V8_COVERAGE` ([doc](https://nodejs.org/api/cli.html#node_v8_coveragedir)) | `v8.takeCoverage()` ([doc](https://nodejs.org/api/v8.html)) | implicit on takeCoverage | lost without handler ([#35212](https://github.com/nodejs/node/issues/35212)) | c8 report over dir ([c8](https://github.com/bcoe/c8)) | dump per test |
| PHP | pcov/Xdebug + php-code-coverage shim | per request | `\pcov\clear` / new request ([pcov](https://github.com/krakjoe/pcov)) | n/a per request | `phpcov merge` `.cov` ([phpcov](https://github.com/sebastianbergmann/phpcov)) | `start('<test>')` ([pcc](https://github.com/sebastianbergmann/php-code-coverage)) |
| JVM | `-javaagent` ([agent](https://www.jacoco.org/jacoco/trunk/doc/agent.html)) | tcpserver/JMX, `jacococli dump` | `dump --reset` ([cli](https://www.jacoco.org/jacoco/trunk/doc/cli.html)) | `dumponexit` | `jacococli merge` | dump per test |

### Inferences
- A language-neutral todd contract could be: "before test: reset; after test: dump to `<dir>/<testid>`", implemented per runtime by a tiny adapter (Go endpoint, Node endpoint, coverage.py `switch_context`, PHP header→test id, JaCoCo tcp). Then convert each runtime's native format to one normalized line map (Go textfmt, coverage.py json/lcov, c8 lcov/json, phpcov clover, JaCoCo XML) — all structured, satisfying the no-grep rule.
- Parallel tests against one shared server break dump/reset attribution (counters are process-global); per-test attribution requires serial E2E tests or one server per worker. Only header-scoped PHP collection is request-local **[inference]**.

### Gaps
- No primary overhead benchmarks found for any runtime except Xdebug's qualitative "2-fold speed increase" with filtering and pcov's "zero cost when disabled".
- Ruby, .NET (coverlet/dotnet-coverage collect) not researched.
