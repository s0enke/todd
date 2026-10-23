# How real tools invalidate test-result / per-test-coverage caches

Scope: cache key, tracked inputs (source, runtime-read files, env, flags, toolchain), granularity, failure modes. Written for todd (Go TDD guard, coverage map test unit -> code blocks, incremental update per edit).

Source-code citations for Go refer to the **go1.27.3** toolchain source (VERSION file: `go1.27.3`, `time 2026-10-19`), read locally from the module-cache copy of `golang.org/toolchain@v0.0.1-go1.27.3.<os>-<arch>/src`. Paths below are relative to `src/`; the same files are at `https://go.googlesource.com/go/+/refs/tags/go1.27.3/src/<path>`. Line numbers are from that tag. pytest-testmon citations refer to `github.com/tarpas/pytest-testmon` at commit `dccc58d2ed8edec98096ff1974acb7c07d3e3482` (2025-12-01).

## Go's own test cache (`go test` result caching)

### Takeaway
Go caches a **whole package's test-binary run** (not individual tests), in two steps. Step 1: hash the test binary (via the link action ID, or the binary's content ID) plus the allow-listed `-test.*` args and the exec prefix. That lookup returns the *testlog* of the previous run: the env vars, files, stats and chdirs that `os` reported during the run. Step 2: re-hash the current values of exactly those inputs and use the result as the second half of the key. Source changes are covered because they change the binary ID; runtime inputs are covered only if they went through package `os`, only within the module/GOPATH/GOROOT root, and only by size+mtime+mode, not by content. Only passing runs are stored.

### Cited Findings
**Documented contract (`go help test`, text in `cmd/go/internal/test/test.go` L120–140):**
- Caching applies only in "package list mode". A match needs "the same test binary", with flags drawn "entirely from a restricted set of 'cacheable' test flags, defined as -benchtime, -coverprofile, -cpu, -failfast, -fullpath, -list, -outputdir, -parallel, -run, -short, -skip, -timeout and -v". Any other flag disables caching. "The idiomatic way to disable test caching explicitly is to use -count=1." "Tests that open files within the package's module or that consult environment variables only match future runs in which the files and environment variables are unchanged." — [cmd/go/internal/test/test.go L120–140](https://go.googlesource.com/go/+/refs/tags/go1.27.3/src/cmd/go/internal/test/test.go)

**When it refuses to cache (`tryCacheWithID`, L1794–1879):**
- No package args (`go test` in local directory mode) sets `disableCache` (L1795–1802). — [test.go](https://go.googlesource.com/go/+/refs/tags/go1.27.3/src/cmd/go/internal/test/test.go)
- A package outside any module, GOPATH or GOROOT (`a.Package.Root == ""`) is not cached (L1804–1811). — same file
- Any test arg that is not `-test.X=…`, or that is outside the allow-list, disables caching (L1840–1879). `-test.coverprofile` and `-test.outputdir` are cacheable "and do not invalidate the cache when they change" (L1866–1870). The cacheable args are hashed into the key (`cacheArgs`). — same file
- If `work.FindExecCmd()` is non-empty (a `-exec`/`go_$GOOS_$GOARCH_exec` wrapper), the go command does not pass `-test.testlogfile`, so no testlog is written (L1592–1595). `saveOutput` then finds no testlog and returns without saving (L2173–2183). Separately, `work.ExecCmd` is part of testID (L1919). — same file. *Inference:* tools run under an exec wrapper are never cached. This matters if todd ever uses `go test -exec`. It does not matter for a docker prefix that wraps the whole `go` command.
- Only successful runs are saved: `saveOutput` is called right after printing the `ok  \t…` line (L1741–1742). A cached hit also has to parse as an `ok` line (L1984–1989). — same file
- Results older than `go clean -testcache` (`testCacheExpire`) count as misses (L1978–1983). — same file
- In `hashOpen`, a regular file read during the test whose mtime is less than `modTimeCutoff = 2 * time.Second` old returns `errFileTooNew`. That makes the run uncacheable, "to avoid problems for very recent files where a new write might not change the mtime due to file system mtime precision" (L2090–2131). — same file

**Key structure (two-level lookup, comment L1881–1903):**
- `testID = hash("testResult", "test binary %s args %q execcmd %q")` (L1917–1920). The ID is tried twice. First comes the **link action ID**, which skips the link step when the link inputs are unchanged (L1789–1792). Then comes the **built binary's content ID**, so different inputs that produce an identical binary still hit (comment L1570–1580). — same file
- Entry `testID` stores the previous testlog. `testAndInputKey(testID, testInputsID) = Subkey(testID, "inputs:%x")` stores the output (L2152–2155, L2203–2204). — same file
- Coverage: the cover profile is cached under `coverProfileAndInputKey`. With `-coverpkg`, a `covMeta` hash over the build action IDs of the "write coverage meta-data file" action's deps is folded in. That way the cache "invalidates when covered packages change" even when the test binary itself does not (L1813–1838, L2157–2166). If the cached profile is missing, the lookup is a miss (L1944–1966). — same file

**What the test binary ID covers (`cmd/go/internal/work/exec.go`, `buildActionID` L264–440, `linkActionID` L1540–1622):**
- Per compiled package: the source dir (when not trimpath), the module `go` version (`go %s`), `goos/goarch`, the import path, cgo tool ID plus `CC`/`CXX`/`FC` and their flags/IDs, cover mode plus cover tool ID (L351), fuzz flags, modinfo, the compile tool ID plus gcflags, asmflags, arch env (GOARM etc.), `GOEXPERIMENT`, the "magic" env vars `GOCLOBBERDEADHASH`, `GOSSAFUNC`, `GOSSADIR`, `GOCOMPILEDEBUG`. It also hashes the **file content hash** of every Go/Cgo/C/C++/F/M/H/S/syso/Swig file **and every `//go:embed` file (`p.EmbedFiles`)** (L415–430), the content IDs of every dependency's build (`import %s %s`, L434), and the PGO file (L437). — [cmd/go/internal/work/exec.go](https://go.googlesource.com/go/+/refs/tags/go1.27.3/src/cmd/go/internal/work/exec.go)
- Link: buildmode, goos/goarch, `defaultgodebug` (from go.mod/`//go:debug`), every packagefile content ID, link tool ID, ldflags, `GOEXPERIMENT`, `GOROOT`, `GO_EXTLINK_ENABLED` (L1545–1612). — same file
- *Inference:* toolchain version enters through the tool IDs (`b.toolID("compile")` etc.), so a Go upgrade invalidates. Editing any source file or embedded file in the transitive import graph changes the binary ID. Flags such as `-race`, `-cover` and `-tags` change it because they change the compiled packages and file sets.

**How runtime inputs are recorded (`internal/testlog`, `testing/internal/testdeps`, `os`):**
- `internal/testlog` exposes `Getenv`, `Open`, `Stat` hooks (`internal/testlog/log.go` L50–64). The testing package installs a logger. It writes `# test log\n` and then one `op name` line per event: `getenv`, `open`, `stat`, `chdir` (`testing/internal/testdeps/deps.go` L82–127). Names that are empty or contain `\n` are silently dropped (deps.go L99–102). — [internal/testlog/log.go](https://go.googlesource.com/go/+/refs/tags/go1.27.3/src/internal/testlog/log.go), [testing/internal/testdeps/deps.go](https://go.googlesource.com/go/+/refs/tags/go1.27.3/src/testing/internal/testdeps/deps.go)
- Call sites in `os`: `Getenv` and `LookupEnv` (`os/env.go` L102, L113), `os.Open`/`OpenFile` (`os/file.go` L411, L427), `MkdirTemp`-style dir probe (`os/file.go` L363), `Stat`/`Lstat` (`os/stat.go` L12, L25), `OpenRoot` (`os/root.go` L83), `StartProcess` logs the **executable name** as `open` (`os/exec.go` L272). — [os/env.go](https://go.googlesource.com/go/+/refs/tags/go1.27.3/src/os/env.go), [os/file.go](https://go.googlesource.com/go/+/refs/tags/go1.27.3/src/os/file.go), [os/exec.go](https://go.googlesource.com/go/+/refs/tags/go1.27.3/src/os/exec.go)
- `computeTestInputsID` (test.go L2018–2075) always hashes `GODEBUG`, because "The runtime always looks at GODEBUG, without telling us in the testlog." It then hashes each logged item:
  - `getenv`: set/unset plus the value.
  - `chdir`: updates pwd and hashes stat.
  - `stat`/`open`: resolves relative names against pwd. "Do not recheck files outside the module, GOPATH, or GOROOT root" (`search.InDir(name, a.Package.Root)`).
  - Unknown ops or malformed lines make the run uncacheable. — [test.go](https://go.googlesource.com/go/+/refs/tags/go1.27.3/src/cmd/go/internal/test/test.go)
- `hashOpen` (L2094–2131) hashes the stat (size, mode, **mtime**, isDir) of a regular file. "Because files might be very large, do not attempt to hash the entirety of their content … assume the mtime and size … are good enough." For a directory, it hashes the stat of every entry, not the contents. A missing file hashes the error, so a file *appearing* invalidates. `hashStat` hashes both `Stat` and `Lstat`, which covers symlink changes (L2133–2146). — same file

**Known failure modes (issue tracker):**
- golang/go#26790 (open, Backlog): the inputs are hashed *after* the run. A file edited during the run can therefore cache a result that does not match what the test read. Quote: "We appear to have cached the result based on the contents of the testdata directory after the run completed." rsc suggested comparing mtimes against the run start. — [golang/go#26790](https://github.com/golang/go/issues/26790). *Note:* the `modTimeCutoff` 2s rule in current source narrows this window, but I did not verify that it was the response to #26790.
- golang/go#22593: tests that read files outside the expected places, or depend on env, rely on users passing `-count=1`. Seen only via search-result summary; not read in full, so treat as **unverified**. — [golang.org/issue/22593](https://golang.org/issue/22593)
- Files outside the module root are deliberately not rechecked (commit 4a2d3d06, fixing #29111). Seen only via search-result summary; current-source behaviour is confirmed at test.go L2047–2063. — [go.googlesource.com commit 4a2d3d06](https://go.googlesource.com/go/+/4a2d3d06873559df2b6933f260dc8f75c54c9771%5E%21/)

### Inferences
- **Granularity is package × cacheable-args, never per test.** The testlog is binary-wide: any test that opens a file adds it to the key for the whole run. A `-run` filter is part of the key, so `-run TestA` and `-run TestB` are separate entries, each with the union of inputs touched during *that* run, including `init`/`TestMain`.
- **Untracked inputs** (straight from the code paths above):
  - reads that bypass `os`: `syscall.Open`, `syscall.Getenv`, cgo, `unix.*`;
  - **whatever a child process reads** (only the executable path is logged);
  - network, time, randomness, `/proc`;
  - files outside the module root, e.g. `$HOME` config or `/etc`;
  - content edits that keep size and mtime, e.g. `touch -r` or coarse-mtime file systems;
  - env vars read by subprocesses;
  - env vars read by the go command itself, apart from those the build hashes.
- For todd: Go's cache is a sound baseline for "can this package's result be reused". The per-test coverage map cannot reuse it directly, because it has no per-test input sets. If todd records per-test inputs, the cheapest deterministic source is the same `-test.testlogfile` mechanism. todd would have to run one test per binary invocation to get per-test attribution, since the log has no test markers. *Inference, unverified:* `-test.testlogfile` is an internal flag, not a documented API.
- A safe Go invalidation rule for a coverage map entry must therefore cover:
  1. the test binary's transitive build inputs: sources, embeds, go.mod/go.sum through module versions, build tags, toolchain, GOOS/GOARCH/GOEXPERIMENT, gcflags/ldflags, cgo env, cover mode/coverpkg;
  2. test args;
  3. GODEBUG plus every env var read via `os`;
  4. every file/dir opened or stat'ed under the module root;
  5. an explicit "uncacheable" escape hatch (exec wrappers, subprocesses, outside-root reads).

### Gaps
- Not checked: whether `go test -json` or `-coverprofile` with `-coverpkg` changes testlog behaviour beyond what is shown above.
- The full text of #22593 and #29111 was not read.

## pytest-testmon (block-level fingerprints)

### Takeaway
testmon stores, per test, a list of **CRC32 checksums of the AST-dumped bodies of the functions/module blocks the test executed**, per file. File position attributes are not part of the dump, so pure line shifts within a block do not invalidate. Detection is staged: file sha (git blob sha or content hash) first, then method checksums only for files whose sha is unknown. Any change of installed package set (major.minor) or Python version wipes the environment and forces everything to rerun. Non-Python files are fingerprinted as one whole-file block, but only if the tracer reports them.

### Cited Findings
- Blocks: "testmon splits source code into blocks". A test "depends on Blocks 1, 2, and 4, but not Block 3", the unexecuted `return a - b`. testmon "doesn't store the whole code of the block but just a checksum of it", and it will "re-execute dependent tests even on smallest change". — [testmon.org: determining affected tests](https://testmon.org/blog/determining-affected-tests/)
- `Module.dump_and_block` follows `ast.dump(tree, annotate_fields=False)`. It replaces the `body` of every `FunctionDef`/`AsyncFunctionDef`/`Module` with the token `transformed_into_block` and emits a `Block(start, end, code=str(counter)+":"+repr)` (process_code.py L134–189). — [testmon/process_code.py](https://github.com/tarpas/pytest-testmon/blob/dccc58d2ed8edec98096ff1974acb7c07d3e3482/testmon/process_code.py)
- Checksum = `zlib.crc32(block.encode("UTF-8"))`, signed (process_code.py L34–39). — same
- Non-`.py` file: `self._blocks = [Block(1, len(lines), self.source_code)]`, i.e. the whole file is one block. A `.py` file with a `SyntaxError` gets no blocks: "no tests depending on this file will ever get executed" (L195–210). — same
- `create_fingerprint(module, covered_lines)` keeps the checksums of blocks whose `[start,end]` contains a covered line (L291–306). `match_fingerprint` succeeds iff every stored checksum is still present among the file's current block checksums: `set(fingerprint) - set(module.checksums)` must be empty (L280–283). — same
- File identity uses `git ls-files --stage -m` blob shas for unmodified tracked files, and falls back to hashing the content (L235–272). — same
- Pipeline: `determine_stable` computes file shas, `db.fetch_unknown_files` returns files whose sha is not in the DB, method checksums are computed only for those, and `db.determine_tests` yields affected and failing tests (testmon_core.py L346–370). Stored per-test deps are `filename`, `mtime`, `fsha`, `method_checksums` (L296–319). — [testmon/testmon_core.py](https://github.com/tarpas/pytest-testmon/blob/dccc58d2ed8edec98096ff1974acb7c07d3e3482/testmon/testmon_core.py)
- Environment: the key is (`environment_name`, `system_packages`, `python_version`). `system_packages` is the sorted `name version` list of all installed distributions minus `testmon_ignore_dependencies`, with patch versions dropped (common.py L76–95; pytest_testmon.py L145–147). If the packages or the Python version differ, `packages_changed` is set and the old environment row is deleted and replaced (db.py L664–711). — [testmon/db.py](https://github.com/tarpas/pytest-testmon/blob/dccc58d2ed8edec98096ff1974acb7c07d3e3482/testmon/db.py), [testmon/common.py](https://github.com/tarpas/pytest-testmon/blob/dccc58d2ed8edec98096ff1974acb7c07d3e3482/testmon/common.py)
- The DB path can be overridden via `TESTMON_DATAFILE` (testmon_core.py L52). Selection is deactivated (forced) when `-m`, `-k`, `-l`, `-lf` or `file::test` selectors are used (pytest_testmon.py L61). — testmon_core.py / pytest_testmon.py at same commit

### Inferences
- **Line shifts:** `ast.dump` omits `lineno`/`col_offset` by default, so moving code inside a file does not change a block's checksum. However, each block's checksum is prefixed with `self.counter`, its ordinal among the file's blocks. Inserting a new function *before* existing ones therefore shifts the counters and invalidates all later blocks. That is conservative, not unsound. Block ranges are recomputed from the current file, so new line positions are handled.
- Because a block is the function **body**, a change to code *outside* function bodies changes the `Module` block. That block covers module-level lines, which every importing test covers, so module-level edits rerun all of that file's dependents.
- Not tracked: env vars, data files opened at runtime (unless coverage traces them), and non-Python files. The env/dependency handling is all-or-nothing invalidation.
- A Go analogue: per test, per file, keep a set of hashes of the go/ast func-decl bodies the test covered, plus a whole-file hash for the package-level declarations. Exclude positions, which `go/printer` output of the node does if you hash the node text rather than `token.Pos`.

### Gaps
- Not verified whether testmon tracks files read at runtime, beyond what coverage reports. The code suggests it does not.
- Whether a package-change wipe also deletes test executions via a cascade was not traced in the SQL schema.

## coverage.py dynamic contexts & pytest-cov `--cov-context=test`

### Takeaway
With `dynamic_context = test_function`, coverage.py records one context per test function in a single run and stores the line/arc data in a SQLite `.coverage` DB. pytest-cov's `--cov-context=test` sets the context per pytest test. This is what testmon-style tools consume. Code that runs outside a test (imports, collection, between tests) lands in the empty context and is not attributed to any test.

### Cited Findings
- "Each test function you run will be considered a separate dynamic context, and coverage data will be segregated for each." A test function is one whose name starts with "test". "Initially, when your program starts running, the dynamic context is an empty string." Runner code before and between tests lands there. The `.coverage` file is a SQLite database. — [coverage.py: Measurement contexts](https://coverage.readthedocs.io/en/latest/contexts.html)
- "The pytest plugin pytest-cov has a `--cov-context` option that uses this to set the dynamic context for each test." — [same](https://coverage.readthedocs.io/en/latest/contexts.html)

### Inferences
- The Go equivalent problem is the same: package `init`, `TestMain` and package-level var initialisers run outside any test. Go's coverage counters are binary-wide, so per-test attribution needs one process per test, or a counter reset/snapshot between tests. Code reached only during init must be attributed to *all* tests of that binary, or it becomes a blind spot.

### Gaps
- Not checked: coverage.py's handling of subprocesses and threads under contexts.

## Bazel test caching

### Takeaway
Bazel reruns a test only if its inputs (the test action and its transitive dependencies) changed, if it is tagged `external`, if multiple runs were requested, or if it failed. Soundness rests on **declared, hermetic inputs** plus a fixed test environment. Bazel says outright that access to undeclared resources "is not enforced".

### Cited Findings
- `--cache_test_results=auto` (default): rerun only if "Bazel detects changes in the test or its dependencies", "the test is marked as `external`", "multiple test runs were requested with `--runs_per_test`", or "the test failed". `yes` also caches failures and test runs with `--runs_per_test`. `no` runs everything. — [Bazel user manual](https://bazel.build/docs/user-manual)
- `--test_env` injects extra variables; with no value it inherits the variable from the shell. `--action_env` sets env for all actions. `--flaky_test_attempts` allows 3 attempts for `flaky` tests, max 10. `--check_tests_up_to_date` reports cache state without running. — [Bazel user manual](https://bazel.build/docs/user-manual)
- Tests "ought to access only those resources on which they have a declared dependency". "Currently, such behavior is not enforced". The `external` tag means "an external dependency; disable test caching". Tests get a defined env (`TZ=UTC`, locale vars unset, `TEST_TMPDIR`, …) and "should not depend on the presence, absence, or value of any environment variable not listed above." — [Bazel test encyclopedia](https://bazel.build/reference/test-encyclopedia)

### Inferences
- Bazel inverts Go's approach. Go *observes* inputs at runtime. Bazel *prescribes* them (declared deps plus a scrubbed env) and leaves undeclared reads as user error, with sandboxing as partial enforcement.

### Gaps
- The exact composition of the action key (command line, env, input digests, platform) is in the remote-execution/caching docs, which were not fetched. Not verified here.

## Gradle test caching / Develocity Predictive Test Selection

### Takeaway
A Gradle `Test` task is cacheable on its declared inputs. Gradle does **not** track env vars, and it tracks only the Java *major* version, so users must declare extra inputs. Develocity PTS is ML over change and test history. It hedges with "always run new/changed/failed/flaky" rules and falls back to running everything. Subset results are never written to the build cache.

### Cited Findings
- "Gradle does not track changes in environment variables for tasks. For example for `Test` tasks it is completely possible that the outcome depends on a few environment variables" … "you need to add environment variables as inputs". "Gradle tracks only the major version of Java as an input for compilation and test execution." Vendor is not tracked by default. `Test` tasks with a symlink on the runtime classpath are not cached between Windows and Linux. — [Gradle: common caching problems](https://docs.gradle.org/current/userguide/common_caching_problems.html)
- PTS: "A snapshot of the test suite and the code-under-test is cross-referenced with change and test result history to predict the subset of relevant tests." "Tests will always be chosen if they're recently new, recently changed, recently failed, or recently flaky." All tests run with insufficient history (<14 days), with server lag, or when the server is unreachable. "The results from running only a subset of all tests or failing tests are never stored in the Build Cache." PTS "needs to know about all additional test inputs impacting the outcome of the test." — [Develocity: Predictive Test Selection](https://docs.develocity.ai/predictive-test-selection/)

### Inferences
- Even ML-based selection depends on *declared inputs*, and it keeps the cache key (exact reuse) separate from selection (probabilistic skipping). todd's guard verdicts should likewise not treat a "selected subset passed" result as equivalent to a full cached pass.

### Gaps
- None of the details of the PTS model (features, algorithm) are public in the docs.

## Jest `--onlyChanged` / `--changedSince`, Nx / Turborepo affected

### Takeaway
Jest selects tests from VCS-changed files through a static module dependency graph, and it documents that this fails with dynamic requires. Turborepo uses a content hash over declared files, env and lockfile at package/task granularity. Both are coarse and graph-based, not coverage-based.

### Cited Findings
- `--onlyChanged`: "Attempts to identify which tests to run based on which files have changed in the current repository. Only works if you're running tests in a git/hg repository at the moment and requires a static dependency graph (ie. no dynamic requires)." `--changedSince` / `--lastCommit` behave similarly. `--findRelatedTests` runs tests "that cover a space separated list of source files". — [Jest CLI](https://jestjs.io/docs/cli)
- Turborepo has a global hash and a task hash: "If either of the hashes change, the task will miss cache."
  - Global: lockfile ("Updating dependencies in root `package.json` will cause **all** tasks to miss cache"), `globalEnv` values, `globalDependencies` files, flags like `--env-mode`, passthrough args.
  - Package: `turbo.json`, `package.json`, lockfile entries, files that "Defaults to all source-controlled files in the package directory."
  — [Turborepo caching](https://turborepo.dev/docs/crafting-your-repository/caching)

### Inferences
- Jest's "static graph" caveat matches Go's untracked runtime reads: graph-based selection misses inputs that don't appear in the import graph.

### Gaps
- The Nx caching docs URLs returned 404 (`nx.dev/docs/concepts/how-caching-works`, `nx.dev/concepts/how-caching-works`). The Nx hash composition is not verified.

## Industrial test selection: Meta PTS and Google TAP

### Takeaway
Both companies **invalidate on the build dependency graph, not on coverage**. Their stated reasons: per-test coverage is too costly to collect and keep fresh at monorepo scale, it is hard across languages, and dynamic data from a prior version is inherently unsound. Both then *prune* the dependency-selected set with history or ML, accepting a measured miss rate.

### Cited Findings
- Meta: build-dependency selection was used because build metadata makes it "very easy to identify all tests transitively depending on modified files". More importantly, "strict build isolation enforced by the build system guarantees this technique identifies all tests that could possibly be impacted by the change." Its disadvantage: tests selected per change are "in the order of 10^4", and "almost 99.9% of test targets selected by build-dependency-based selection strategy pass." — [Machalica et al., arXiv:1810.05286](https://arxiv.org/abs/1810.05286) (§I, §III-B)
- Meta on dynamic/coverage methods: "all dynamic methods must be treated as approximate", because selection "cannot be based on dynamic analysis of test's behavior on this exact version" and "even a small code change can arbitrarily alter runtime behavior." "maintaining per-test code coverage information accurate enough to drive the test selection process is impractical in large monolithic repositories, while recording it requires language-specific infrastructure and is challenging across language boundaries." Ekstazi (class-level dynamic deps) is cited as the dynamic exemplar. — [arXiv:1810.05286](https://arxiv.org/abs/1810.05286) (§I)
- Meta model: gradient boosted decision trees. Features:
  - change-level: file change history over 3/14/56 days, file cardinality, target cardinality, file extensions, distinct authors;
  - target-level: failure rates over 7/14/28/56 days, project, number of tests;
  - cross: minimal graph distance, common path tokens.
  Flakiness is handled with retries. Result: it "reduces the total infrastructure cost of testing code changes by a factor of two" while reporting "over 95% of individual test failures and over 99.9% of faulty changes". — [arXiv:1810.05286](https://arxiv.org/abs/1810.05286) (§IV-A/B, §V, abstract)
- Google TAP: "milestone sizes—as large as 4.2 million tests as selected using reverse dependencies on changed source files since the previous milestone". AFFECTED test targets are those that "directly or indirectly depend on the modified files" via BUILD rules. Of 5.5M affected tests analysed, "only 63K ever failed". — [Memon et al., ICSE-SEIP 2017](https://research.google.com/pubs/pub45861.html) (text from [PDF copy](https://huang.isis.vanderbilt.edu/cs8395-f23/paper/google-testing-icse-seip-17.pdf), §I, §II)
- TAP on coverage: "We could not run a code instrumenter at each milestone on the massive codebase and collect code coverage numbers because this would impose too large an overhead". It "did not have tools that could instrument multiple programming languages … compatible across languages", and "code churn rates would quickly render the code coverage reports obsolete". Hence "we could not rely on the availability of fault and coverage matrices". — [Memon et al. 2017](https://research.google.com/pubs/pub45861.html) (§I)

### Inferences
- todd's setting (one Go module, single language, per-edit local runs) removes most of the scale and multi-language objections. Meta's soundness objection still applies: a coverage map from version N can miss tests whose control flow *would* reach the edited code at version N+1. Examples: a new call site, a changed condition, an interface dispatch, a package-level var init. So a safe Go scheme should pair coverage-based selection with a dependency-graph (import graph / type-checked reference) fallback for edits that can change control flow into new code.

### Gaps
- The PDF copies of both papers are third-party course mirrors; the text was extracted locally. Page and section numbers are approximate.
