# Rust test runners' structured output and Rust source analysis for a todd adapter (as of 2026-11-05)

Context: todd needs to (a) run all tests or named tests with a timeout, (b) parse per-test results from structured output, (c) tell timeout and panic/crash apart from an ordinary failure, (d) list tests, (e) tell a compile error from a test failure, (f) map files to crates and targets, (g) map changed lines to functions and statement lines, (h) split test code from production code. Golden rule: exit codes, JSON, AST. No regex on human text.

Versions found: Rust stable 1.99.1 (2026-10-15; 1.99.0 on 2026-10-01) — [Rust blog releases](https://blog.rust-lang.org/releases). cargo-nextest 0.9.151 (2026-11-02) — [nextest changelog](https://nexte.st/changelog/). nextest-metadata 0.15.0 — [docs.rs](https://docs.rs/nextest-metadata/latest/nextest_metadata/enum.NextestExitCode.html). syn 3.0.9 (2026-10-12) — [docs.rs syn](https://docs.rs/syn/latest/syn/). gotreesitter v0.53.0 (2026-09-19) — [pkg.go.dev](https://pkg.go.dev/github.com/odvcencio/gotreesitter@v0.53.0).

## 1. libtest JSON (`cargo test -- --format json -Z unstable-options`): still nightly-only? Stabilisation status? Event contents?

### Takeaway
Yes, libtest JSON is still unstable in November 2026. Since Rust 1.70 (2023) the stable libtest rejects `-Zunstable-options`; only the unsupported `RUSTC_BOOTSTRAP=1` loophole remains. The 2026 project goal "Finish the libtest json experiment" (owner epage) is open, has no champion, and has posted no 2026 progress. The format itself is rich: ok/failed/ignored per test, `exec_time`, plus newer `discovered` events with source locations. It has no kill timeout and no structured cause for a failure.

### Cited Findings
- PR rust-lang/rust#109044 (merged 2023-03-17, shipped in Rust 1.70.0) stopped stable libtest from honouring `-Zunstable-options`. Gated options: `--format json`, `--format junit`, `--report-time`, `--ensure-time`, `--shuffle`, `--shuffle-seed`, `--force-run-in-process`, `--exclude-should-panic`. A "`RUSTC_BOOTSTRAP=1`-shaped loophole remains" (not officially supported). The change broke cargo2junit, the IntelliJ Rust runner and a VS Code adapter — [rust#109044](https://github.com/rust-lang/rust/pull/109044)
- Rust project goal rust-lang/goals#255, "Finish the libtest json output experiment": teams cargo, libs and testing-devex; contact epage; carried into 2026 (labelled ex-2025h2 on 2026-05-11). Last substantive update 2025-11-21: libtest2 gained `#[test]`, `should_panic` and `ignore`, "Blockers: None", help wanted to "round out libtest compatibility". Earlier updates: JSON support split into its own crate (libtest2#94, 2025-07-28); crates moved to crate-ci/libtest2 (2025-05-21); work paused for cargo-script (2025-02); libtest env variables deprecated (rust#145269, 2025-09-16). No 2026 progress updates — [goals#255](https://github.com/rust-lang/goals/issues/255)
- The 2026 goals list carries the libtest JSON goal as small, with no champion / "needs help" — [Rust 2026 goals](https://goals.rust-lang.org/2026/goals.html); [RFC 3935 Project Goals 2026](https://rust-lang.github.io/rfcs/3935-Project-Goals-2026.html)
- RFC 3558 is an *experimental* RFC (eRFC, started 2024-01-18). Plan: build an experimental harness where each `--format` is a view over one serde structure, move libtest onto it, then ask T-libs-api to stabilise and have Cargo build its UX on top. It calls the current format "complex, underspecified" and says it overloads `type`. It lists missing suite/child relations, suite names, a `rendered` field and an ignore reason. Evaluation needs include multiple failures, parameterised tests, doctests, test location and elapsed time — [RFC 3558](https://rust-lang.github.io/rfcs/3558-libtest-json.html)
- A third-party note (July 2026) says the format is "still unstable mid-2026", RFC 3558 has "stalled" and the 2026 goal is unowned (secondary source) — [tailrocks/parallax research note](https://github.com/tailrocks/parallax/blob/main/docs/research/market/test-reporting-ecosystem.md)
- Current libtest JSON events (rust master, `library/test/src/formatters/json.rs`):
  - suite `discovery`
  - `discovered` events with `name`, `ignore`, `ignore_message`, `source_path`, `start_line`, `start_col`, `end_line`, `end_col`
  - suite `completed` with `tests`, `benchmarks`, `total`, `ignored`
  - suite `started` with `test_count` and optional `shuffle_seed`
  - test `started`
  - test `ok`/`failed`/`ignored` with `name`, optional `exec_time` and `stdout`. `failed` carries either `"reason": "time limit exceeded"` (from `--ensure-time`) or `"message"`.
  - test `timeout` with `name`
  - suite `ok`/`failed` with `passed`, `failed`, `ignored`, `measured`, `filtered_out` and optional `exec_time`
  - `bench`
  - a `report` event with `total_time` and `compilation_time` for merged doctests

  — [json.rs](https://raw.githubusercontent.com/rust-lang/rust/master/library/test/src/formatters/json.rs)

### Inferences
- On stable Rust, todd could get libtest JSON only through `RUSTC_BOOTSTRAP=1`. That is unsupported and changes compiler behaviour, so it is a poor base for a "deterministic" guard. The other option is to require a nightly toolchain image.
- The libtest `timeout` event most likely comes from libtest's warning that a test has run for over 60 s. It does not kill the test. libtest has no per-test kill timeout; `--ensure-time` only marks over-long tests as failed after they finish. This rests on general knowledge of libtest plus the event list above. The source fetch did not confirm the trigger.
- A Rust test fails by panicking (assert!/unwrap) or by returning `Err`. libtest JSON gives only a `message` text, with no structured split between panic and Err. An abort or signal (stack overflow, SIGSEGV, `std::process::abort`) kills the whole test binary under `cargo test`, so later tests in that binary never report. A truncated event stream (no suite `ok`/`failed`) plus a non-zero exit is the only structured signal.
- The `discovered` events with source spans would be valuable for mapping tests to files and lines, but they are nightly-only.

### Gaps
- No primary source gives a target date or a stabilisation report for libtest JSON. No 2026 progress posts were found.
- Whether `cargo test` itself will gain a stable `--message-format json` for test results (the Cargo side of RFC 3558) is not documented anywhere I found.
- The exact trigger and semantics of libtest's `timeout` JSON event were not confirmed from source text.

## 2. cargo-nextest: version, machine-readable output, timeouts, panics/signals/leaks, filtersets, process-per-test, archives

### Takeaway
nextest 0.9.151 (2026-11-02) is the most deterministic stable-toolchain runner. Its stable outputs are JUnit XML for results and `list --message-format json` for discovery. Its NDJSON-like `libtest-json` / `libtest-json-plus` output is still **experimental** (`NEXTEST_EXPERIMENTAL_LIBTEST_JSON=1`), "not full-fidelity" and has no written spec. A first-class JSON event stream (issue #20) is still future work. Its internal run-recording event log is explicitly not a public interface. nextest runs one process per test, has real kill timeouts and detects leaked handles. It does **not** run doctests.

### Cited Findings
- **Latest version:** 0.9.151 (2026-11-02), a fix for archive/binaries-metadata reuse on custom targets. 0.9.150 (2026-10-26) moved run recording to store format 3.0, and older recordings can no longer be replayed. In 0.9.148 (2026-10-07), stress runs exit non-zero if any iteration fails, the global timeout is reported as the cancellation reason, the leak timeout is no longer restarted by output, and a timed-out setup script always fails the run — [nextest changelog](https://nexte.st/changelog/)
- **libtest JSON output:**
  - Status: "Experimental: This feature is not yet stable". Added in 0.9.66, tracked in nextest#1152. Enabled with `NEXTEST_EXPERIMENTAL_LIBTEST_JSON=1` plus `--message-format libtest-json` or `libtest-json-plus` (the latter adds a `nextest` field).
  - Versioning: `--message-format-version` has only `0.1`, "the unstable libtest JSON format as of 2023-12". After stabilisation the format will be version `1`.
  - Spec: the format specification section says "TODO" — [nextest libtest JSON](https://nexte.st/docs/machine-readable/libtest-json/)
- **Machine-readable overview:** JUnit XML is "the main mechanism available" for test runs. Libtest-like JSON is experimental and "not currently full-fidelity". A first-class newline-delimited JSON format for runs (issue #20) is listed as future work — [nextest machine-readable](https://nexte.st/docs/machine-readable/)
- **JUnit:**
  - Failures and retries: `<failure type="test failure">` carries the failure text; each retry is a `<rerunFailure>`; flaky tests get `<flakyFailure>`/`<flakyError>` (`flaky-fail-status`, 0.9.131).
  - Skipped tests: `<skipped>` (`report-skipped`, 0.9.143).
  - Timing: `time` and `timestamp` per testcase, in seconds.
  - Output: stdout/stderr stored for failures (`store-failure-output` defaults to true, `store-success-output` to false).
  - The page does not document how timeouts, signals or leaks appear in JUnit — [nextest JUnit](https://nexte.st/docs/machine-readable/junit/)
- **Test list JSON** (`cargo nextest list --message-format json|json-pretty`):
  - Top level: `rust-build-meta` (target-directory, base-output-directories, non-test-binaries, build-script-out-dirs, linked-paths, platforms), `test-count`, `rust-suites`.
  - Per suite: `package-name`, `binary-id`, `binary-name`, `package-id` (matches `cargo metadata` IDs), `kind`, `binary-path`, `build-platform`, `cwd`, `status`, `testcases`.
  - Per testcase: `ignored` and `filter-match.status`.
  - `--list-type binaries-only` outputs `rust-binaries`.
  - No formal schema yet ("planned"). The `nextest-metadata` crate's `TestListSummary` "will always be in sync" — [nextest list JSON](https://nexte.st/docs/machine-readable/list/); [nextest listing](https://nexte.st/docs/listing/)
- **Timeouts:**
  - `slow-timeout` marks a test SLOW (default 60 s). `terminate-after = N` kills the test after N periods. Example: `slow-timeout = { period = "30s", terminate-after = 4 }`.
  - On Unix: SIGTERM to the process group, then SIGKILL after `grace-period` (default 10 s; `"0s"` sends SIGKILL at once).
  - `on-timeout = "pass"` (0.9.115) marks TMPASS. `global-timeout` (0.9.100) limits the whole run.
  - A killed test shows TERMINATING then a TIMEOUT status — [nextest slow tests](https://nexte.st/docs/features/slow-tests/)
- **Leaky tests:** nextest detects subprocesses that inherit the test's stdout/stderr and are still holding them after the test exits. The default `leak-timeout` is 100 ms. Such tests are reported LEAK and count as passed. With `leak-timeout = { period = "500ms", result = "fail" }` (0.9.95) they are reported LEAK-FAIL and count as failed — [nextest leaky tests](https://nexte.st/docs/features/leaky-tests/)
- **Filtersets:**
  - `test()` matchers: `=exact`, `~contains` (default for `test()`), `/regex/`, `#glob`. The docs say programmatic callers should always use a prefix.
  - Other predicates: `binary()`, `package()` (glob default) and `kind()` (lib/test/bench/proc-macro/bin/example, equality default).
  - Operators: `and`/`&`, `or`/`|`/`+`, `not`/`!`, `-`, `()`. Pass a filterset with `-E`. An invalid filterset exits 94 — [nextest filterset reference](https://nexte.st/docs/filtersets/reference/); [NextestExitCode](https://docs.rs/nextest-metadata/latest/nextest_metadata/enum.NextestExitCode.html)
- **Process per test:** "Each test lives in its own process". Isolation lets the runner use signals and job objects to monitor and time out tests. Process creation is slow on Windows and can be slow on macOS — [why process per test](https://nexte.st/docs/design/why-process-per-test/)
- **Doctests:** "Doctests are currently not supported because of limitations in stable Rust… use cargo test --doc" — [nextest book](https://nexte.st/book/usage.html); [nexte.st](https://nexte.st)
- **Run recording:** the per-run event log is Zstandard-compressed JSON Lines plus a `store.zip` of outputs. `cargo nextest store list`, `replay` and `run --rerun <id>` work on it. The event serialisation "is an internal implementation detail that we can change over time… unlikely to be exposed in this form as a public interface" — [nextest recording-runs design](https://nexte.st/docs/design/architecture/recording-runs/); [nextest-runner record module](https://nexte.st/rustdoc/nextest_runner/record/)
- **Archives:** 0.9.151 fixes reuse of builds via `--archive-file` / `--binaries-metadata`, so build-once/run-elsewhere archives are a supported, maintained path — [nextest changelog](https://nexte.st/changelog/)

### Inferences
- The best stable-toolchain option for todd today: run `cargo nextest run` with a JUnit profile and read per-test results from the XML (structured, stable enough). Use `cargo nextest list --message-format json` for discovery and `-E 'test(=mod::path::name)'` for exact named runs. Read the run-level verdict from the exit code (section 3). JUnit is XML, not regex, so it meets the golden rule.
- Telling TIMEOUT from a plain failure in JUnit is not documented. If the JUnit `<failure>` only carries `type="test failure"` and message text, the timeout/signal distinction would come down to message text: **debt**. `libtest-json-plus`'s extra `nextest` field may carry a structured status, but it is experimental and has no spec.
- Process-per-test means one crashing test (abort, SIGSEGV, stack overflow) does not hide the results of other tests. That is a real advantage over `cargo test` for a guard.
- The doctest gap means todd would need a second runner (`cargo test --doc`) with weaker output.

### Gaps
- Exactly how TIMEOUT, SIGSEGV/abort (signal) and LEAK-FAIL appear in JUnit (`type` attribute values, message) was not found in the docs.
- The schema of the `nextest` field in `libtest-json-plus` is not documented ("TODO").
- The archive docs page itself (`cargo nextest archive`, `--workspace-remap`) was not fetched. Only the changelog confirms the feature is maintained.

## 3. Exit codes of `cargo test` and `cargo nextest run` (test failure, build failure, timeout)

### Takeaway
nextest documents distinct exit codes: 100 test failed, 101 build failed, 102 cargo metadata failed, 104 test list creation failed, 4 no tests run, 94 invalid filterset, 1 unknown. That separates build failure from test failure deterministically. `cargo test` does not: with `--no-fail-fast` it always exits 101 on any error, and a compile error is also 101.

### Cited Findings
- `NextestExitCode` (nextest-metadata 0.15.0) codes:

  | Code | Constant |
  |---|---|
  | 0 | OK |
  | 4 | NO_TESTS_RUN |
  | 5 | RERUN_TESTS_OUTSTANDING |
  | 10 | RECOMMENDED_VERSION_NOT_MET |
  | 70 | DOUBLE_SPAWN_ERROR |
  | 80–82, 90, 93 | update-related codes |
  | 92 | REQUIRED_VERSION_NOT_MET |
  | 94 | INVALID_FILTERSET |
  | 95 | EXPERIMENTAL_FEATURE_NOT_ENABLED |
  | 96 | SETUP_ERROR |
  | 100 | TEST_RUN_FAILED |
  | 101 | BUILD_FAILED |
  | 102 | CARGO_METADATA_FAILED |
  | 103 | ARCHIVE_CREATION_FAILED |
  | 104 | TEST_LIST_CREATION_FAILED |
  | 105 | SETUP_SCRIPT_FAILED |
  | 106 | INCOMPLETE_RUN |
  | 110 | WRITE_OUTPUT_ERROR |

  "Unknown or unexpected failures always exit with code 1" — [NextestExitCode](https://docs.rs/nextest-metadata/latest/nextest_metadata/enum.NextestExitCode.html)
- `--no-tests=fail` (the default) exits 4; `pass`/`warn` exit 0 — [nextest running](https://nexte.st/docs/running/#exit-codes)
- Cargo's `fail_fast_code`: without `--no-fail-fast` cargo passes through the failing test process's own exit code; for errors outside the test process, and always under `--no-fail-fast`, it exits 101 — [cargo fail_fast_code](https://doc.rust-lang.org/nightly-rustc/cargo/ops/cargo_test/fn.fail_fast_code.html)
- In 0.9.148, nextest stress runs exit non-zero if any iteration failed, and a timed-out setup script always fails the run — [nextest changelog](https://nexte.st/changelog/)

### Inferences
- A timed-out test in nextest counts as a failed test, so the run exits 100 unless `on-timeout = "pass"` is set. The exit code alone cannot separate "timeout" from "assertion failure"; that needs per-test status from JUnit or libtest-json-plus.
- For `cargo test`: libtest exits 101 on test failure, and rustc/cargo exit 101 on compile errors, so the exit code is ambiguous. Use the build JSON stream (section 4) or a separate `cargo test --no-run --message-format=json` step.
- A whole-run timeout imposed by todd (e.g. `timeout` in the exec prefix) gives 124/137-style codes that come from the wrapper, not cargo. nextest's `global-timeout` (0.9.100) is the cargo-native option.

### Gaps
- No source states nextest's exit code when a test times out. 100 is inferred from TIMEOUT being a failure.
- The libtest (test binary) exit code for test failure (101) comes from general knowledge, not a fetched primary source.

## 4. Telling a compile error from a test failure: `cargo build --message-format=json`

### Takeaway
This is fully deterministic and stable. Build first with `cargo test --no-run --message-format=json` (or let nextest build: exit 101 means BUILD_FAILED). Read the NDJSON: `reason: compiler-message` carries rustc diagnostics with `level`, `code` and `spans`; `compiler-artifact` carries `executable` and `profile.test`; `build-finished` carries `success: bool`.

### Cited Findings
- With `--message-format=json` cargo writes one JSON object per line. The `reason` values are `compiler-message`, `compiler-artifact`, `build-script-executed` and `build-finished` (`{"reason":"build-finished","success":true}`). `build-finished` means no more JSON follows — [Cargo external tools](https://doc.rust-lang.org/cargo/reference/external-tools.html)
- Fields of `compiler-message` and `compiler-artifact`:
  - Both carry `package_id`, `manifest_path` and `target` (`kind`, `crate_types`, `name`, `src_path`, `edition`, `doc`, `doctest`, `test`).
  - `compiler-message` carries `message`: rustc diagnostic JSON, per the rustc JSON chapter.
  - `compiler-artifact` adds `profile.test` ("whether or not the `--test` flag is used"), `filenames`, `executable` and `fresh`.

  — [Cargo external tools](https://doc.rust-lang.org/cargo/reference/external-tools.html)
- Caveat: "`--message-format=json` only controls Cargo and Rustc's output… arbitrary output from procedural macros" can interleave. Cargo suggests only reading lines that start with `{` — [Cargo external tools](https://doc.rust-lang.org/cargo/reference/external-tools.html)

### Inferences
- `compiler-artifact` events with `profile.test == true` and a non-null `executable` list exactly the test binaries built. todd can then run them itself, or let nextest run them.
- The "lines starting with `{`" rule is a framing rule, not a heuristic on message content. It is arguably acceptable but should be noted in the decisions record.
- rustc diagnostic `code` (e.g. E0425) plus `spans[].file_name/line_start` give deterministic compile-error locations.

### Gaps
- The rustc JSON diagnostic schema page (doc.rust-lang.org/rustc/json.html) was not fetched. Field names come from general knowledge.

## 5. Dependencies and packages: `cargo metadata --format-version 1`; which crate and target owns a file?

### Takeaway
`cargo metadata --format-version 1` is stable and versioned. It gives packages, targets (`kind`, `src_path`, `test`, `doctest`), workspace members and the resolved dependency graph. It only knows each target's *root* file, so "which target owns file X" needs either the module tree or the compiler's dep-info.

### Cited Findings
- "The format is stable and versioned. When calling `cargo metadata`, you should pass `--format-version` flag explicitly". The `cargo_metadata` crate is recommended for Rust consumers — [Cargo external tools](https://doc.rust-lang.org/cargo/reference/external-tools.html)
- Target fields `kind`, `src_path` ("Absolute path to the root source file of the target"), `test` and `doctest` appear in cargo JSON — [Cargo external tools](https://doc.rust-lang.org/cargo/reference/external-tools.html)
- nextest's list JSON `package-id` matches `cargo metadata` IDs, so suites join to packages — [nextest list JSON](https://nexte.st/docs/machine-readable/list/)

### Inferences
- File-to-target mapping options, from most to least deterministic:
  1. rustc dep-info (`.d` files in `target/debug/deps/`, the Makefile-style list of every source file each crate compiled). This is a compiler artefact, though its format is text Makefile syntax.
  2. Walk `mod` declarations from each target's `src_path` with an AST (tree-sitter/syn), resolving `#[path]` attributes.
  3. Longest prefix of the target root directory (heuristic; wrong for shared modules).
- `tests/*.rs` integration tests are separate targets with `kind: ["test"]` in metadata, so they are production-free by construction.
- Top-level keys (`packages`, `workspace_members`, `resolve`, `workspace_root`, `target_directory`) come from general knowledge; the fetched page did not list them.

### Gaps
- The `cargo metadata` reference page was not fetched. The rustc dep-info format and its stability were not verified.

## 6. Source analysis: changed functions and statement lines (syn, ra_ap_syntax / SCIP, tree-sitter-rust from Go)

### Takeaway
todd can avoid a Rust helper by using tree-sitter-rust from Go. The options are cgo bindings or pure-Go runtimes (gotreesitter v0.53.0, MIT, pre-1.0; it lists `rust`). This gives a concrete syntax tree with byte and line spans for `function_item`, `impl_item`, `trait_item` (default methods are `function_item` inside the trait's `declaration_list`), `mod_item`, `closure_expression`, `attribute_item`, statements and `let_declaration`. All three options (tree-sitter, syn, ra_ap_syntax) are syntax-only. None expands macros: functions generated by `macro_rules!` or proc-macros (e.g. `#[tokio::test]`, rstest) are opaque `token_tree`s. rust-analyzer's `scip` output resolves semantics and gives an `enclosing_range` per definition, but costs a full analysis.

### Cited Findings
- tree-sitter-rust grammar:
  - `function_item` has name, type_parameters, parameters, return_type, where_clause and a `block` body. `function_signature_item` has no body.
  - `impl_item` has `trait` and `type` fields and a `declaration_list`. `trait_item` and `mod_item` have a `declaration_list` (or `;` for out-of-line mods).
  - `closure_expression` has parameters and a body.
  - `attribute_item` / `inner_attribute_item` wrap an `attribute`, with a path plus a value or a `token_tree`.
  - Statements: `expression_statement` and `let_declaration`.
  - Macro invocation bodies and attribute arguments are opaque `token_tree`s.

  — [tree-sitter-rust grammar.js](https://raw.githubusercontent.com/tree-sitter/tree-sitter-rust/master/grammar.js)
- gotreesitter: "Pure-Go tree-sitter runtime. No CGo, no C toolchain". v0.53.0 (2026-09-19), MIT, not v1.
  - Grammars: 206, including `rust`, each rated `full`, `partial` (missing external scanner) or `none`. "All 206 produce error-free parse trees on smoke samples".
  - Parsing: ~2.7–4.9× slower than C.
  - Callers should check `HasError()`, since safety limits can turn very large or deeply nested input into syntax errors.

  — [gotreesitter](https://pkg.go.dev/github.com/odvcencio/gotreesitter@v0.53.0)
- Another pure-Go runtime, wow-look-at-my/go-tree-sitter (no cgo, lists Rust), was published 2026-10-17 — [pkg.go.dev](https://pkg.go.dev/github.com/wow-look-at-my/go-tree-sitter)
- syn 3.0.9 (2026-10-12): `ItemFn`/`ImplItem` need the `full` feature. Every token has a `Span` tracking line and column. Macro invocations are syntax nodes (`ExprMacro`, `ItemMacro`), i.e. parsed, not expanded — [docs.rs syn](https://docs.rs/syn/latest/syn/)
- ra_ap_syntax (rust-analyzer's lossless parser, published as library crates) is at versions 0.0.29x–0.0.30x+ on docs.rs. The search results conflicted on which is latest — [docs.rs ra_ap_syntax 0.0.304](https://docs.rs/ra_ap_syntax/0.0.304/i686-pc-windows-msvc/ra_ap_syntax/syntax_node/enum.RustLanguage.html); [docs.rs latest source (0.0.293)](https://docs.rs/crate/ra_ap_syntax/latest/source)
- rust-analyzer CLI has a `scip` subcommand writing `index.scip` (`--output`). A third-party integration says rust-analyzer populates `enclosing_range` on every Definition, and the definition occurrence range is just the identifier token. A discussion reports some references (operator calls) missing from the output — [ra_ap_rust-analyzer flags.rs](https://docs.rs/crate/ra_ap_rust-analyzer/latest/source/src/cli/flags.rs); [hypergumbo-lang-rust-analyzer](https://pypi.org/project/hypergumbo-lang-rust-analyzer/9.1.0/); [rust-analyzer discussion #21124](https://github.com/rust-lang/rust-analyzer/discussions/21124)

### Inferences
- For todd's needs (which function contains changed line L, and which lines are statements), a CST is enough: take the innermost enclosing `function_item` and qualify it by its parent `impl_item`/`trait_item` type and trait plus `mod_item` names. Closures should map to their enclosing fn. A good statement-line set is the children of `block` that are `expression_statement`, `let_declaration` or a tail expression.
- Test/production split from the CST, all deterministic:
  - `attribute_item` with path `test` or `cfg(test)` on a `mod_item` or `function_item`. The `cfg(test)` argument is a `token_tree` but simple to walk token by token.
  - Files under `tests/` (target kind `test` in cargo metadata).
  - Doctests live in `///` / `//!` doc comments (`line_comment`/`block_comment` nodes with the outer/inner doc marker), so code lines inside doc comments are test code by construction.
  - Hard cases: `#[cfg(test)] mod tests;` pointing to a separate file, and custom test attributes (`#[tokio::test]`, `#[rstest]`, `#[test_case]`). Those last ones are attribute paths; a list of known test attributes is a name list, not a regex on tool output, but it is incomplete by design.
- Macro-generated functions (`macro_rules!` expansions, proc-macro output) are invisible to all syntax-level tools. Only rustc (`-Zunpretty=expanded`, nightly) or rust-analyzer semantic analysis sees them. Record as an accepted gap.
- Pure-Go tree-sitter avoids cgo, keeps todd a static Go binary and needs no Rust helper. Its pre-1.0 status and the `partial` quality levels for grammars with external scanners are a risk; tree-sitter-rust has an external scanner (for raw strings and block comments, from general knowledge). The cgo route (official go-tree-sitter bindings) is mature but needs a C toolchain at build time.
- A syn-based helper binary would give precise spans and parse errors identical to rustc's parser rules. It would have to be built and run in Docker through `TODD_EXEC` like any other tool.

### Gaps
- Whether gotreesitter rates its Rust grammar `full` or `partial` was not confirmed (the page was truncated).
- Official go-tree-sitter (github.com/tree-sitter/go-tree-sitter) version and tree-sitter-rust release version for 2026 were not fetched.
- No measured accuracy of tree-sitter-rust against rustc on real crates was found.

## 7. Test discovery: `cargo test -- --list --format terse` vs `cargo nextest list --message-format json`; doctests

### Takeaway
On stable, only `cargo nextest list --message-format json` gives structured test discovery: suites, binary-id, kind, package-id, per-test `ignored`. `cargo test -- --list` prints text lines (`name: test`), and parsing them is text parsing (debt). Nightly libtest JSON `discovered` events add source spans. Doctests are not listed or run by nextest at all, so they need `cargo test --doc`, whose output is human text on stable.

### Cited Findings
- nextest list JSON schema and the `nextest-metadata` `TestListSummary` type — [nextest list JSON](https://nexte.st/docs/machine-readable/list/)
- libtest's nightly JSON `discovered` event carries `name`, `ignore`, `ignore_message`, `source_path` and start/end line/col. The `report` event carries merged-doctest timing — [json.rs](https://raw.githubusercontent.com/rust-lang/rust/master/library/test/src/formatters/json.rs)
- nextest does not support doctests; use `cargo test --doc` — [nextest book](https://nexte.st/book/usage.html)
- `--format json` for libtest (including with `--list`) needs `-Zunstable-options`, which stable rejects since 1.70 — [rust#109044](https://github.com/rust-lang/rust/pull/109044)

### Inferences
- Doctest names have the form `path/to/file.rs - item::path (line N)` (general knowledge). A single doctest can be run with `cargo test --doc -- --exact '<name>'`. Edition 2024 merges doctests into one binary (hinted by the `report` merged-doctest timing event), which affects isolation.
- todd could treat doctests as an accepted gap at first, since they cannot be guarded deterministically on stable. Alternatively it could run `cargo test --doc` and read only its exit code (pass/fail for the whole doc suite, no per-test detail).
- Named runs: nextest `-E 'test(=full::path)'` (optionally `& binary_id(...)`) is exact. With `cargo test`, `-- --exact name` is the stable equivalent, but the results come back as text.

### Gaps
- No primary source fetched for the doctest name format or for `--exact` semantics.
- Whether `cargo test -- --list --format terse` output format is documented as stable was not verified.

## 8. Docker: official `rust` images, build caches, compile times

### Takeaway
Little primary data was gathered here. The official `rust` image tracks stable (1.99.x as of 2026-11). Docker image tag names and cache practice come from general knowledge; caching `~/.cargo/registry` and `target/` in named volumes (or sccache) is standard. No reliable cold/warm compile-time figures were found.

### Cited Findings
- Rust stable is 1.99.1 (2026-10-15), with releases every six weeks (1.98.0 on 2026-08-20, 1.99.0 on 2026-10-01) — [Rust blog releases](https://blog.rust-lang.org/releases)
- nextest archives (`--archive-file`, `--binaries-metadata`) let one container build and another run. This is maintained: a reuse bug was fixed in 0.9.151 — [nextest changelog](https://nexte.st/changelog/)

### Inferences
- Rust test runs are compile-dominated. A guard that re-runs tests on every edit pays incremental compile time (seconds to tens of seconds for a mid-size crate when warm; minutes cold, general knowledge). This makes a persistent `target/` volume per worktree essential, which is a stronger requirement than for Go.
- nextest must be installed in the image (e.g. a pinned `cargo-nextest` release binary). The stock `rust` image does not include it (general knowledge).

### Gaps
- No primary benchmark for cold vs warm `cargo test` / `cargo nextest run` times in Docker was found.
- The official Docker Hub `rust` image tags, sccache configuration docs and the "Rust 2024 cargo build cache" guidance were not fetched.
