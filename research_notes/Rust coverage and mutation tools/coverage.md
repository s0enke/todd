# Rust code coverage tools for per-test coverage (as of 2026-11-05)

Versions checked against the crates.io API on 2026-11-05: cargo-llvm-cov **0.9.1** (2026-09-06), cargo-nextest **0.9.151** (2026-11-03), grcov **0.10.7** (last publish 2026-03-03), cargo-tarpaulin **0.37.6** (crates.io `updated_at` 2026-11-05), cargo-affected **0.4.1** (2026-09-18), rustfilt **0.2.2** (2026-10-24). Source: crates.io API `https://crates.io/api/v1/crates/<name>`, queried directly. Recent downloads (90 days): cargo-llvm-cov ~1.9M, cargo-nextest ~1.8M, tarpaulin ~299k, grcov ~204k, cargo-affected 274.

## 1. rustc `-C instrument-coverage`, llvm-profdata and llvm-cov export JSON: stability and content

### Takeaway
`-C instrument-coverage` has been stable since Rust 1.60 (April 2022). Rust explicitly says the output format and the LLVM tools are not covered by its stability guarantees. `llvm-cov export --format=text` emits versioned JSON (`"type": "llvm.coverage.json.export"`, version 3.1.0 on current LLVM main) with per-function records: name, execution count, regions with line/column ranges and counts, branches, MC/DC records and filenames. Function names are **raw (v0-mangled) symbols, not demangled**, so todd has to demangle them itself.

### Cited Findings
- Rust 1.60.0: "Support for LLVM-based coverage instrumentation has been stabilized in rustc", enabled by "rebuilding your code with `-Cinstrument-coverage`". Caveat: "The baseline functionality is stable and will exist in some form in all future Rust releases, but the specific output format and LLVM tooling which produces it are subject to change". Also: "make sure that you use the same version for both the `llvm-tools-preview` and the rustc binary". — [Rust 1.60.0 announcement](https://blog.rust-lang.org/2022/04/07/Rust-1.60.0/)
- The rustc book says the `llvm-tools-preview` component's "specific tools available and their interface is not currently subject to Rust's usual stability guarantees". The flag needs the profiler runtime (on in rustup toolchains; source builds need `profiler = true`). — [rustc book: instrument-coverage](https://doc.rust-lang.org/rustc/instrument-coverage.html)
- Accepted flag values are `yes`/`no` (plus aliases) and `all`, which is currently an alias for `yes` and "not recommended". The flag also turns on `-C symbol-mangling-version=v0`. — [rustc book](https://doc.rust-lang.org/rustc/instrument-coverage.html)
- The rustc-dev-guide says v0 mangling is used because it gives "consistent and reversible name mangling", and that reports can "separate out the coverage counts of each unique instantiation of a generic function". — [rustc-dev-guide: LLVM coverage instrumentation](https://rustc-dev-guide.rust-lang.org/llvm-coverage-instrumentation.html)
- The workflow is to merge raw profiles with `llvm-profdata merge -sparse *.profraw -o x.profdata`, then read them with `llvm-cov report|show|export -instr-profile=x.profdata --object <bin> ...`. For tests: `RUSTFLAGS="-C instrument-coverage" cargo test --tests`, then pass each test binary with `--object`. The book suggests `cargo test --no-run --message-format=json` (structured) to list the binaries. — [rustc book](https://doc.rust-lang.org/rustc/instrument-coverage.html)
- `llvm-cov export` writes JSON (`-format=text`, which includes regions, functions, branches, expansions and summaries) or lcov (`-format=lcov`: lines, branches and summaries). Options include `-summary-only`, `-skip-expansions`, `-skip-functions`, `-show-mcdc-non-executed-vectors`, `-ignore-filename-regex`, `-num-threads`, `-empty-profile` (baseline with all-zero counts), `-check-binary-ids` and `-compilation-dir`. The docs do not describe the JSON schema. — [LLVM llvm-cov command guide](https://llvm.org/docs/CommandGuide/llvm-cov.html)
- Per its header comment, the JSON layout in `CoverageExporterJson.cpp` (LLVM main) is: Root → `data` (array of exports) → export has `files` (each with `segments`, `branches`, `mcdc_records`, `expansions`, `summary`), `functions` and `totals`. Each **function** has `name` (raw `F.Name`), `count`, `regions`, `branches`, `mcdc_records` and `filenames`. Each **region** is an 8-element array: `[LineStart, ColumnStart, LineEnd, ColumnEnd, ExecutionCount, FileID, ExpandedFileID, Kind]`. The file writes `F.Name` directly and makes no demangling call. — [CoverageExporterJson.cpp (LLVM main)](https://raw.githubusercontent.com/llvm/llvm-project/main/llvm/tools/llvm-cov/CoverageExporterJson.cpp)
- Schema version: current main defines `LLVM_COVERAGE_EXPORT_JSON_STR "3.1.0"` — [CoverageExporterJson.cpp (main)](https://raw.githubusercontent.com/llvm/llvm-project/main/llvm/tools/llvm-cov/CoverageExporterJson.cpp). LLVM 6.0 had "2.0.0" — [Debian llvm-toolchain-6.0 source](https://sources.debian.org/src/llvm-toolchain-6.0/1%3A6.0.1-10/tools/llvm-cov/CoverageExporterJson.cpp). The schema is versioned, and the version has changed over the years.
- cargo-llvm-cov's `--json` output is llvm-cov's JSON plus root-level fields `version` and `manifest_path` (cargo-llvm-cov context, added in 0.5.23). — [cargo-llvm-cov README](https://raw.githubusercontent.com/taiki-e/cargo-llvm-cov/main/README.md), [CHANGELOG](https://github.com/taiki-e/cargo-llvm-cov/blob/main/CHANGELOG.md)
- Line counts are not a separate field in the function record. Line-level data comes from the per-file `segments` (or lcov `DA:` lines), and per-function line extents come from the region ranges. — [CoverageExporterJson.cpp](https://raw.githubusercontent.com/llvm/llvm-project/main/llvm/tools/llvm-cov/CoverageExporterJson.cpp)

### Inferences
- For todd's "parser → functions covered": walk `data[].functions[]`, demangle `name` (v0, `_R...`) with the `rustc-demangle` crate or `rustfilt` (structured input/output, no regex on human text), and treat a function as covered if `count > 0`. Take the source span from the `regions` whose `FileID` maps to `filenames[0]` (the function's own file). The demangled path (e.g. `crate::module::Type::method::<T>`) gives a stable function identity.
- For todd's "statement lines per source file": collect the lines covered by code regions (Kind 0 = CodeRegion) from `functions[].regions`. An alternative is `-empty-profile`, which gives the full instrumented region set without running anything. Regions are the natural equivalent of Go's statement blocks.
- Pin the toolchain (rust-toolchain.toml / image tag) so rustc and llvm-tools always match. Check the JSON root `version` and refuse unknown major versions. This is deterministic and honours the golden rule.

### Gaps
- I did not find a changelog of what changed in the JSON schema between 2.0.0 and 3.1.0, or which LLVM release introduced each version. The likely additions are `branches` and `mcdc_records`, but that is not confirmed.
- I did not verify which LLVM major version the current stable rustc bundles (Nov 2026).

## 2. Getting coverage per test (LLVM_PROFILE_FILE, nextest process-per-test, cargo-llvm-cov nextest, prior art)

### Takeaway
LLVM writes one `.profraw` per process, named by `LLVM_PROFILE_FILE` patterns. nextest runs **every test in its own process** (`NEXTEST_EXECUTION_MODE` is always `process-per-test`) and exports `NEXTEST_BINARY_ID` and `NEXTEST_TEST_NAME` to each one. So per-test profiles come from a nextest *target runner / wrapper* that sets a per-test `LLVM_PROFILE_FILE` directory. cargo-llvm-cov has **no documented per-test mode**: it merges everything into one report. The tool **cargo-affected** (0.4.1, "extremely early") already builds exactly the per-test function map todd needs, using nextest + llvm-profdata + llvm-cov export JSON.

### Cited Findings
- `LLVM_PROFILE_FILE` patterns: `%p` (PID), `%h` (hostname), `%t` (TMPDIR), `%Nm` (binary signature with a pool of N raw profiles, N = 1..9; plain `%m` means N = 1), `%c` (continuous mode on some platforms). Missing directories are created. The default when unset is `default_%m_%p.profraw` (since 1.65). — [rustc book](https://doc.rust-lang.org/rustc/instrument-coverage.html)
- Env vars nextest sets per test process: `NEXTEST_TEST_NAME`, `NEXTEST_BINARY_ID`, `NEXTEST_RUN_ID`, `NEXTEST_EXECUTION_MODE` ("currently always `process-per-test`"), `NEXTEST_ATTEMPT`, `NEXTEST_ATTEMPT_ID`, `NEXTEST_WORKSPACE_ROOT` and others. — [nextest env vars](https://nexte.st/docs/configuration/env-vars/)
- nextest's coverage page only documents `cargo llvm-cov nextest` and merging with doctests (`cargo llvm-cov --no-report nextest`, `cargo llvm-cov --no-report --doc`, `cargo llvm-cov report --doctests --lcov ...`; nightly). It notes "Nextest doesn't currently support doctests". Coverage tools work through `RUSTFLAGS`/`RUSTC_WRAPPER`, which nextest's cargo build reads. — [nextest: test coverage](https://nexte.st/docs/integrations/test-coverage/)
- cargo-llvm-cov's `nextest` subcommand "internally calls `cargo nextest run`". The README lists no per-test or per-run profile options. `LLVM_PROFILE_FILE_NAME` overrides only the file-name component of the `LLVM_PROFILE_FILE` it sets. — [cargo-llvm-cov README](https://raw.githubusercontent.com/taiki-e/cargo-llvm-cov/main/README.md)
- The ktstr source notes that `cargo llvm-cov nextest` "manages `LLVM_PROFILE_FILE` itself", so setting your own may conflict. — [ktstr source (docs.rs)](https://docs.rs/crate/ktstr/latest/source/src/bin/cargo_ktstr/run_cargo.rs) (secondary source, a code comment)
- **cargo-affected 0.4.1** (2026-09-18), described as "Like pytest-testmon for Rust". Its `collect` step: `cargo nextest list`, then `llvm-cov export` once per test binary to map where the instrumented functions live ("the expensive part"), then `cargo nextest run` with `-C instrument-coverage` and a per-test `LLVM_PROFILE_FILE`, then `llvm-profdata` merges each test's profraw into the functions it ran. It stores function line spans in SQLite (`target/affected/coverage.db`), keyed by an environment fingerprint and the git HEAD sha. Selection is function-level: an edit inside a function selects every test that hit it. Structural edits (struct fields, derives, consts, `use`, `mod`) fall back to per-file. Crate-root edits rerun whole targets. Known misses: `include_str!` inputs, build.rs, toolchain/config changes, proc-macro edits. Its README calls it "extremely early", with schema changes without migration and no support promise. — [cargo-affected on docs.rs](https://docs.rs/crate/cargo-affected/latest)
- cargo-affected's 0.3.0 shim runs as nextest's target runner. It reads `NEXTEST_BINARY_ID` and `NEXTEST_TEST_NAME`; nextest sets both "for every per-test invocation since 0.9.116" (per the code comment). It runs without coverage during discovery (`--list`). It sets `LLVM_PROFILE_FILE=<base>/<binary_id>/<test_name>/%p-%m.profraw`. It spawns and **waits** for the test rather than exec-ing it, so it regains control after the runtime has flushed the profile. Then it runs `llvm-profdata merge --sparse ... -o coverage.profdata` and `llvm-cov export --format=text --instr-profile=coverage.profdata --ignore-filename-regex=... <binary>`, writes an atomic per-test JSON result (`Collected{ranges}` or `Skipped{reason}`) and deletes the profraw. A missing profraw counts as a soft `Skipped`. The tradeoff: extraction time counts against nextest's per-test timeout. — [cargo-affected 0.3.0 shim.rs](https://docs.rs/crate/cargo-affected/0.3.0/source/src/shim.rs)
- Bazel rules_rust runs one coverage collection per test *target* (merge all profraw, then export), not per test function. — [rules_rust collect_coverage.rs](https://pigweed.googlesource.com/third_party/github/bazelbuild/rules_rust/+/618c0916a358db1db5ac0ef608ff34d7d77ec303/util/collect_coverage/collect_coverage.rs)

### Inferences
- Two designs fit todd:
  (a) **nextest wrapper** (like cargo-affected): one `cargo nextest run` with a target-runner/wrapper script that sets `LLVM_PROFILE_FILE` per `NEXTEST_BINARY_ID`/`NEXTEST_TEST_NAME`. Afterwards, merge and export each directory. Test identity comes from nextest's env vars, not from parsing output.
  (b) **direct libtest**: for each test, run `<test-binary> --exact <name>` with its own `LLVM_PROFILE_FILE`. This is simpler, needs no nextest, and is also one process per test. Binary paths come from `cargo test --no-run --message-format=json` (structured `compiler-artifact` events with `executable` and `profile.test`).
- Running export after the run, not inside the shim, keeps profraw-to-profdata work out of nextest's timeout and lets todd export in parallel. Export per test is `llvm-profdata merge` + `llvm-cov export` against the test's binary. cargo-affected avoids reparsing the coverage map by exporting the map once per binary and reading only counters per test. todd could do the same by caching the function → region map per binary build-id.
- Per-test timing: nextest's structured output (JUnit / libtest-json, covered by another researcher) gives per-test duration without coverage.
- Mapping tests into todd's "affected tests" model works the same way as in Go: test identity is `(binary_id, test_name)`.

### Gaps
- No official cargo-llvm-cov or nextest docs describe a per-test profile mode. I found no issue confirming whether one is planned.
- I did not verify the "since 0.9.116" claim against the nextest changelog. It comes from cargo-affected's code comment.

## 3. cargo-llvm-cov: version, formats, report split, show-env, doctests, nextest, branch/MC/DC, `#[coverage(off)]`

### Takeaway
cargo-llvm-cov 0.9.1 (2026-09-06) is the de facto standard and actively maintained. It offers `--json`, `--lcov`, `--codecov`, `--cobertura`, `--text` and `--html`, a `--no-report` / `report` split, and `show-env` for external builds. `--branch` is nightly-only. `--mcdc` is effectively dead because rustc removed MC/DC support in August 2025. `#[coverage(off)]` is **still unstable** (nightly-only) as of Nov 2026.

### Cited Findings
- Recent releases: 0.9.1 (2026-09-06), 0.9.0 (2026-08-16; `--show-missing-lines` now aggregates line ranges, "a breaking change for users who were previously parsing the output programmatically"; `--workspace` for `report`), 0.8.7 (2026-05-13, `--coverage-host-only`), 0.8.6 (2026-05-09, Cargo's new `build-dir` layout, `--fail-under-file-lines`), 0.8.5 (2026-03-20, artifact attestations), 0.8.3 (2026-02-05, more `show-env` shells), 0.8.0 (2026-01-26, glob `--package`/`--exclude`; untested workspace members no longer implicitly in reports). Earlier: `--branch` in 0.6.8, `--mcdc` in 0.6.11/0.6.14, nextest `--archive-file` in 0.6.0, `nextest-archive` in 0.6.6, JSON enriched with context in 0.5.23. — [cargo-llvm-cov CHANGELOG](https://github.com/taiki-e/cargo-llvm-cov/blob/main/CHANGELOG.md)
- Formats: `--json`, `--lcov`, `--codecov` (region coverage on Codecov; lcov is line-only), `--cobertura` (converted from lcov), `--text`, `--html`. `--no-report` runs tests without a report, and `cargo llvm-cov report` generates one later (also for merging runs with different features). `--doctests` must also be passed to `report`. — [cargo-llvm-cov README](https://github.com/taiki-e/cargo-llvm-cov)
- `show-env` outputs "the environment set by cargo-llvm-cov to build Rust projects": `source <(cargo llvm-cov show-env --sh)`, then `cargo llvm-cov clean --workspace`, then build/run normally, then `report`. The README warns that subcommands other than `report` and `clean` may misbehave while these variables are set. — [cargo-llvm-cov README](https://github.com/taiki-e/cargo-llvm-cov)
- `--doctests` is "(unstable)" and needs nightly-only features (issue #2, rust-lang/rust#79417: wrong doctest line numbers). — [cargo-llvm-cov README](https://github.com/taiki-e/cargo-llvm-cov), [rustc book](https://doc.rust-lang.org/rustc/instrument-coverage.html)
- `--branch` is "Enable branch coverage. (unstable)" and requires nightly. `--mcdc` is "(unstable)". — [cargo-llvm-cov README](https://github.com/taiki-e/cargo-llvm-cov)
- rustc's `-Zcoverage-options` (Unstable Book, so nightly) currently lists only the levels `block` (default), `branch` and `condition`. There is no `mcdc`. — [Unstable Book: coverage-options](https://doc.rust-lang.org/nightly/unstable-book/compiler-flags/coverage-options.html)
- rust-lang/rust PR #144999 "coverage: Remove all unstable support for MC/DC instrumentation" (Zalathar, merged around August 2025) removed the `-Zcoverage-options=mcdc` implementation added in 2024. — [PR #144999](https://github.com/rust-lang/rust/pull/144999), [Fuchsia mirror rollup commit](https://fuchsia.googlesource.com/third_party/rust/+/562222b73765a326fa800a075814deaf627874df). A HackMD proposal suggests re-implementing MC/DC with AdaCore maintenance (proposal only). — [HackMD proposal](https://hackmd.io/JIntvBk_Ri63Sq2Tn63LQA)
- `#[coverage(off)]`: the feature gate is `coverage_attribute` (tracking #84605). Stabilization PR #130766 was merged by mistake and reverted (#134672). Stabilization is tracked in #134749. The stabilization PR was closed "for now" in Jan 2025, someone asked about progress on 2026-03-11 without a reply, and a help offer came on 2026-11-04. Still open: docs, T-lang/T-compiler sign-off and a new stabilization PR. **Nightly-only.** — [rust-lang/rust#134749](https://github.com/rust-lang/rust/issues/134749), [#84605](https://github.com/rust-lang/rust/issues/84605)
- cargo-llvm-cov sets `cfg(coverage)` (always) and `cfg(coverage_nightly)` (on nightly), so projects write `#[cfg_attr(coverage_nightly, coverage(off))]`. By default it excludes `tests/` directories and files named `tests.rs`, `*_tests.rs` and `*-tests.rs` from reports. — [cargo-llvm-cov README](https://github.com/taiki-e/cargo-llvm-cov)
- Install needs rustc 1.87+ to build it; it runs with Cargo 1.60+. Prebuilt binaries exist for Linux/macOS/Windows/FreeBSD. Also available via cargo-binstall and `taiki-e/install-action`. It needs the `llvm-tools-preview` component; `LLVM_COV`/`LLVM_PROFDATA` override the tool paths, and llvm-cov "must be compatible with rustc's LLVM version". Not supported: `x86_64-pc-windows-gnu` and `aarch64-pc-windows-msvc`. — [cargo-llvm-cov README](https://raw.githubusercontent.com/taiki-e/cargo-llvm-cov/main/README.md)

### Inferences
- todd can use cargo-llvm-cov for the *build* side (`show-env` gives exactly the RUSTFLAGS/target dir needed, as structured shell output) and drive llvm-profdata/llvm-cov itself for the per-test side. Or todd can skip cargo-llvm-cov and set `RUSTFLAGS=-C instrument-coverage` plus a separate `CARGO_TARGET_DIR` directly. Fewer moving parts.
- Everything todd needs (block/region coverage, per-function counts) works on **stable**. Branch coverage, doctests and `coverage(off)` need nightly. todd should not depend on them.

### Gaps
- `cargo llvm-cov show-env` output format options (e.g. a JSON form) were not confirmed beyond the shell variants (`--sh`, `--csh`, `--fish`, `--nu`, `--xonsh`, `--cmd`).

## 4. grcov and cargo-tarpaulin: maintenance, output, fitness for per-test use

### Takeaway
Both are maintained, but both are aggregate-report tools. grcov just post-processes the same LLVM profraw (it adds nothing for per-test use). Tarpaulin's default Linux ptrace engine is x86_64-only, slower, needs `seccomp=unconfined` in Docker, and has signal and accuracy caveats. Its LLVM engine is the same LLVM instrumentation with extra limitations. Neither offers per-test attribution. For todd, raw llvm-profdata/llvm-cov (optionally via cargo-llvm-cov) is the better base.

### Cited Findings
- grcov 0.10.7 (latest crates.io publish 2026-03-03). The repo is active, not archived (1,258 commits, 29 open PRs at the time I checked). Outputs: lcov (default), html, coveralls, coveralls+, covdir ("recursive JSON format"), ade, files, markdown, cobertura, cobertura-pretty. It reads source-based `.profraw` (needs `--binary-path`) and gcov `.gcda`. The `-Zprofile` gcov path is no longer supported. — [grcov repo](https://github.com/mozilla/grcov), crates.io API
- cargo-tarpaulin 0.37.6 (crates.io updated 2026-11-05). Engines: ptrace (Linux default, **x86_64 only**) and LLVM (`--engine llvm`, the default on macOS/Windows). Outputs: Json, Stdout, Xml, Html, Lcov. Branch coverage is "NOT IMPLEMENTED". Ptrace relies on SIGTRAP, so signal-using tests can break. The LLVM engine returns no coverage when a test exits non-zero, is thread-unsafe in places, lets fork overwrite profraw, and reports no coverage for `should_panic` doctests under `--no-fail-fast`. The README says LLVM is "generally ... far more accurate" than ptrace. The Docker image is `xd009642/tarpaulin` and needs `--security-opt seccomp=unconfined`. — [tarpaulin repo](https://github.com/xd009642/tarpaulin)
- Neither README describes per-test coverage attribution. — [grcov](https://github.com/mozilla/grcov), [tarpaulin](https://github.com/xd009642/tarpaulin)

### Inferences
- "No coverage when a test exits non-zero" (tarpaulin LLVM) is a problem for todd, which needs coverage from failing (red) tests too. With raw LLVM, the profile is written at normal process exit including a failed test (libtest exits 101 normally). A panic=abort or a signal-killed process loses data unless `%c` continuous mode is used (platform-dependent). This is an inference that needs a spike.
- Tarpaulin under ptrace in Docker needs relaxed seccomp, which is friction for todd's exec-prefix model.

### Gaps
- I did not verify the latest GitHub release dates for grcov and tarpaulin (both repo pages showed empty Releases sections, so I used crates.io dates).

## 5. Cost: build and run overhead, cache effects, one process per test

### Takeaway
Instrumented test runs cost roughly 1.1–1.9× the uninstrumented runtime in the only benchmark found. Changing `RUSTFLAGS` forces a full rebuild of the dependency graph, so tools put instrumented artifacts in a separate target dir (`target/llvm-cov-target`) so the normal cache stays intact. Process-per-test is cheap on Linux and slow on Windows/macOS. The real per-test cost is the llvm-profdata merge plus llvm-cov export done once per test.

### Cited Findings
- Ratios of execution time with and without coverage for 100/1,000/10,000 tests: llvm-cov 1.85 / 1.25 / 1.13, tarpaulin 2.62 / 1.84 / 1.67. This is a single example output in a README with no methodology or build-time numbers. — [EngineeringSoftware/rustlang-coverage-study](https://github.com/EngineeringSoftware/rustlang-coverage-study)
- cargo-llvm-cov places artifacts in `CARGO_LLVM_COV_TARGET_DIR`, default `<cargo_target_dir>/llvm-cov-target` (build dir the same). — [cargo-llvm-cov README](https://raw.githubusercontent.com/taiki-e/cargo-llvm-cov/main/README.md)
- Anki's docs: coverage runs rebuild the workspace with instrumentation and are slower than plain test runs (no figure). — [Anki dev docs](https://dev-docs.ankiweb.net/en/latest/_sources/testing-coverage.md)
- nextest: process creation is "very fast on Linux and most other Unix-like systems", "quite slow on Windows", and can be slow on macOS with anti-malware. No per-process figures given. — [nextest: why process-per-test](https://nexte.st/docs/design/why-process-per-test/)
- cargo-affected calls the per-binary `llvm-cov export` of the coverage map "the expensive part" and recommends recollecting periodically, not on every change. — [cargo-affected](https://docs.rs/crate/cargo-affected/latest)
- Unused functions are instrumented by default, including unused generics (they inflate the map). — [rustc book](https://doc.rust-lang.org/rustc/instrument-coverage.html)

### Inferences
- todd's Go pattern (coverage-map run once, affected tests re-run after edits) carries over. Keep a dedicated instrumented target dir (e.g. `CARGO_TARGET_DIR=target/todd-cov`) so plain `cargo test` builds stay warm. Incremental rebuilds within that dir work as usual, because RUSTFLAGS stay constant.
- Per-test export cost grows as N tests × binary map size. Mitigations: export the map once per binary (cargo-affected's approach), run exports in parallel, and only re-export tests whose binary changed.
- Since the bundled `llvm-cov` reads the whole binary's coverage map each time, a native Go parser of `.profdata`/`.profraw` would avoid a fork per test, but the format is undocumented and LLVM-version-bound. This is not recommended.

### Gaps
- I found no rigorous numbers on instrumented build-time overhead, or on per-test `llvm-cov export` latency for a mid-size crate. A spike is needed.

## 6. Mapping coverage to functions: generics, closures, async, macros, inlining

### Takeaway
Each monomorphised instantiation is a separate function record (distinct v0-mangled name). Unused functions, including unused generics, get zero-count records, so uninstantiated generics don't vanish (unlike Clang templates). Closures and async bodies become their own functions with their own mangled names. Macro-expanded code shows up as expansion regions (`ExpandedFileID`). todd should group records by demangled path with generic args stripped, or by source span.

### Cited Findings
- PR #83307: Rust generates coverage records with zero counts for all unused functions, including generics. Clang does not do this for uninstantiated templates. Unused generics appear with an unknown `_` substitution, and llvm-cov prints "Unexecuted instantiation" for them (FIXME #79651). — [rust-lang/rust#83307](https://github.com/rust-lang/rust/pull/83307), [tests/coverage/uses_crate.coverage](https://rust.googlesource.com/rust/+/HEAD/tests/coverage/uses_crate.coverage)
- A test comment mentions a past regression (#110393) where unused functions were not instrumented on Linux, which "seems to be fine now". — [used_crate.rs in rust tests](https://www.github.com/rust-lang/rust/blob/8b9ef3b99627b8469e48dbb237e4a1d604985457/tests/coverage/auxiliary/used_crate.rs)
- An older `-C instrument-coverage=except-unused-generics` option is mentioned in test comments. The current rustc book lists only `yes`/`no`/`all`, so it appears to be gone. — [rustc book](https://doc.rust-lang.org/rustc/instrument-coverage.html)
- If a covered function is optimised out, coverage tools may fail to process the results. Coverage requires references to real functions in LLVM IR. — [rustc book](https://doc.rust-lang.org/rustc/instrument-coverage.html)
- The JSON has `expansions` per file and `ExpandedFileID` per region (macro expansions). `-skip-expansions` omits them. — [llvm-cov docs](https://llvm.org/docs/CommandGuide/llvm-cov.html), [CoverageExporterJson.cpp](https://raw.githubusercontent.com/llvm/llvm-project/main/llvm/tools/llvm-cov/CoverageExporterJson.cpp)
- PR #144999 cites macro expansion regions as other coverage work that MC/DC blocked, so macro handling was still being improved as of 2025. — [PR #144999](https://github.com/rust-lang/rust/pull/144999)
- cargo-affected treats proc-macro source edits as a known false negative (it does not reselect downstream tests). — [cargo-affected](https://docs.rs/crate/cargo-affected/latest)

### Inferences
- For todd's "changed function → tests", key functions by **source span** (file + start line), or by demangled path minus generic args and the crate hash. A test then counts as covering `foo` if any instantiation of `foo` has `count > 0`. The same applies to closures: either attribute closure records to the enclosing fn by span containment, or keep them separate.
- Inlining is not a coverage-map problem at `-C opt-level=0` (the test profile default). Counters survive inlining in LLVM's instrumentation, but I did not find a Rust source confirming this. Treat it as unverified.
- Hard to see through coverage: `const` items, `derive` output, `include_str!` data and build scripts. Fall back to file-level, like cargo-affected.

### Gaps
- I found no authoritative doc on exactly how closures and `async fn` state machines are named and split in llvm-cov JSON. A spike with `rustc-demangle` on a sample is needed.
- I did not confirm whether `except-unused-generics` was formally removed, or in which version.

## 7. Docker setup

### Takeaway
No official or widely standard image bundles rustup + `llvm-tools-preview` + cargo-llvm-cov + nextest. The usual setup is the official `rust:<version>` image (rustup-based), then `rustup component add llvm-tools-preview` and binary installs of cargo-llvm-cov and cargo-nextest. Distro `apt` rustc can't add llvm-tools-preview.

### Cited Findings
- Example Dockerfiles install rustup + `llvm-tools-preview` and `cargo install` cargo-llvm-cov / cargo-nextest (MWATelescope Marlu, giant-squid, augmented-audio, a debian:trixie-slim example). Third-party CI images bundle them (paritytech/ink-ci-linux, ferris-ci). — [Marlu Dockerfile](https://github.com/MWATelescope/Marlu/blob/main/Dockerfile), [ink-ci-linux](https://hub.docker.com/r/paritytech/ink-ci-linux), [ferris-ci](https://github.com/pascalkuthe/ferris-ci), [tangled.org Rust.Dockerfile](https://tangled.org/releasecandidate.bsky.social/ci-docker-container/raw/main/Rust.Dockerfile)
- With Debian's apt `cargo`/`rustc` instead of rustup, `llvm-tools-preview` cannot be added and cargo-llvm-cov fails ("failed to find llvm-tools-preview"). The workaround is distro llvm + symlinks, via `LLVM_COV`/`LLVM_PROFDATA`, at the risk of an LLVM version mismatch. — [ContextualWisdomLab PR #1069](https://github.com/ContextualWisdomLab/.github/pull/1069), [cargo-llvm-cov README](https://raw.githubusercontent.com/taiki-e/cargo-llvm-cov/main/README.md)
- Prebuilt cargo-llvm-cov binaries (with attestations since 0.8.5) and cargo-binstall avoid compiling it in the image. — [cargo-llvm-cov README](https://github.com/taiki-e/cargo-llvm-cov), [CHANGELOG](https://github.com/taiki-e/cargo-llvm-cov/blob/main/CHANGELOG.md)
- Tarpaulin ships `xd009642/tarpaulin` but needs `--security-opt seccomp=unconfined` (ptrace). — [tarpaulin](https://github.com/xd009642/tarpaulin)

### Inferences
- For todd, a small `Dockerfile` would contain: `FROM rust:<pinned>`, `rustup component add llvm-tools-preview`, and prebuilt `cargo-nextest` (+ optionally `cargo-llvm-cov`). The llvm tools sit at `$(rustc --print sysroot)/lib/rustlib/<host>/bin/`. Users with docker compose would add the component to their own service. The pinned image keeps rustc and llvm-tools in lockstep, which addresses the JSON schema stability concern.
- Mount a cache volume for `CARGO_TARGET_DIR` (instrumented build) and `~/.cargo/registry`. Otherwise every `todd` run in a fresh container rebuilds all dependencies with instrumentation.

### Gaps
- I found no maintained official (rust-lang or taiki-e) Docker image with these tools preinstalled.
