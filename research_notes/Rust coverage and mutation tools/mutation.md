# Rust mutation testing tools for a todd adapter (cargo-mutants first), as of 2026-11-05

Method note: besides the book (mutants.rs) and NEWS.md, I read cargo-mutants' source at `main` commit `6c720ae` (2026-10-19, the latest push per the GitHub API) to get the JSON field names and the exit-code and outcome logic, because the book does not list fields. Source-file links below point at `main`. Where I infer from code instead of reading docs, I say so.

## cargo-mutants: version, release pace, output directory, JSON schema and stability

### Takeaway
cargo-mutants 27.1.0 (2026-06-02) is current and actively maintained. It has had about 10 releases in the last 12 months and has an unreleased section on `main`. `mutants.out/` holds `mutants.json`, `outcomes.json`, per-outcome text lists, `diff/` and `logs/`. The JSON is structured enough for todd (file, line/col span, function name and span, genre, per-phase exit status), but it is explicitly **not** a stable schema.

### Cited Findings
- crates.io versions: 27.1.0 (2026-06-02), 27.0.0 (2026-03-07), 26.2.0 (2026-02-01), 26.1.0/26.1.1/26.1.2 (2026-01-15), 26.0.0 (2025-12-08), 25.3.0/25.3.1 (2025-08-10), 25.2.2 (2025-07-19). No release since 27.1.0 as of 2026-11-05 — [crates.io API](https://crates.io/api/v1/crates/cargo-mutants/versions)
- NEWS.md has an "Unreleased" section: `#[mutants::exclude_re("…")]` attribute (needs `mutants` crate 0.0.5+), `#[mutants::skip]` on `const`/`static`, and `--re`/`--exclude-re` applied to struct-field mutants — [NEWS.md](https://github.com/sourcefrog/cargo-mutants/blob/main/NEWS.md)
- Repo activity: last push 2026-10-19, about 1,388 stars, 113 open issues/PRs — [GitHub API](https://api.github.com/repos/sourcefrog/cargo-mutants)
- Major versions often bring default changes. 26.0.0 made source order the default (`--shuffle` brings back random order), made `slice` the default sharding, added `--cargo-test-arg`, added reflink copying, and added `start_time`, `end_time` and `cargo_mutants_version` to `outcomes.json`. 27.0.0 changed CLI filters to combine with config filters instead of replacing them. 26.1.0 added a `name` field to the mutant JSON and raised the MSRV to 1.88. 26.2.0 put diffs in `--list --json` and `mutants.json` — [NEWS.md](https://github.com/sourcefrog/cargo-mutants/blob/main/NEWS.md)
- `mutants.out/` contents: `lock.json` (an fs2 lock held during the run), `mutants.json` (all generated mutants, fully written before testing starts, each with the name of its diff file), `outcomes.json` (results of all tests, summary counts, version, the log file name for each mutant), `diff/` (one diff per mutant), `logs/` (one log per mutant plus the baseline, holding the diff and cargo output), `caught.txt`, `missed.txt`, `timeout.txt`, `unviable.txt`, and `previously_caught.txt` (with `--iterate`). Files update incrementally during the run. An existing `mutants.out` is renamed to `mutants.out.old`. The location is set by `--output`, `CARGO_MUTANTS_OUTPUT` or the config `output` key — [mutants.rs: mutants.out](https://mutants.rs/mutants-out.html)
- Stability: "the contents of the directory and the format of these files is subject to change in future versions" — [mutants.rs: mutants.out](https://mutants.rs/mutants-out.html). The stability page expects "Addition of new information to the JSON output files. Removal of existing files or fields will be avoided where possible", plus "Changes to the presentation of mutant names in the console and in JSON" — [mutants.rs: Stability](https://mutants.rs/stability.html). The limitations page says "json output formats, etc, may change from one release to the next" — [mutants.rs: Limitations](https://mutants.rs/limitations.html)
- The stability page still says "By default, the order in which mutants are tested is randomized". This conflicts with 26.0.0, which made deterministic source order the default. The stability page is stale on this point — [Stability](https://mutants.rs/stability.html) vs [NEWS.md 26.0.0](https://github.com/sourcefrog/cargo-mutants/blob/main/NEWS.md)
- A JSON schema can be emitted only for the **config** file (`--emit-schema=config`, since 25.1.0). I found no published schema for `outcomes.json` or `mutants.json` — [NEWS.md 25.1.0](https://github.com/sourcefrog/cargo-mutants/blob/main/NEWS.md)
- **Mutant JSON** (`--list --json` and `mutants.json`), from the custom `Serialize` impl: `name`, `package`, `file` (tree-relative, forward slashes), `function` (null or `{function_name, return_type, span}`), `span`, `replacement`, `genre`. `to_json()` adds `diff` for list output and `mutants.json` — [src/mutant.rs](https://github.com/sourcefrog/cargo-mutants/blob/main/src/mutant.rs)
  - `function_name` includes "any containing namespaces". `return_type` is a Rust syntax fragment with a leading `-> `, or empty. `function.span` is the span of the whole function. `function` is null for mutants outside functions, such as top-level consts — [src/mutant.rs](https://github.com/sourcefrog/cargo-mutants/blob/main/src/mutant.rs)
  - `span` = `{start:{line,column}, end:{line,column}}`. Lines are 1-based and columns are 1-based in chars. Start is inclusive and end is exclusive — [src/span.rs](https://github.com/sourcefrog/cargo-mutants/blob/main/src/span.rs)
  - `genre` ∈ `FnValue`, `BinaryOperator`, `UnaryOperator`, `MatchArm`, `MatchArmGuard`, `StructField` — [src/mutant.rs](https://github.com/sourcefrog/cargo-mutants/blob/main/src/mutant.rs)
  - The internal `Mutant` also holds `short_replaced` (the original text) and a structured `target`, but the custom serializer does **not** emit them — [src/mutant.rs](https://github.com/sourcefrog/cargo-mutants/blob/main/src/mutant.rs)
  - The `name` is precomputed and "used in CLI output, filtering, and JSON", so the same string is what `--re` matches — [src/mutant.rs](https://github.com/sourcefrog/cargo-mutants/blob/main/src/mutant.rs). Example name: `src/outcome.rs:157: replace <impl Serialize for ScenarioOutcome>::serialize -> Result<S::Ok, S::Error> with Ok(Default::default())` — [mutants.rs: Filtering](https://mutants.rs/filter_mutants.html)
- **outcomes.json** (`LabOutcome`): `outcomes[]`, `total_mutants`, `missed`, `caught`, `timeout`, `unviable`, `success`, `start_time`, `end_time`, `cargo_mutants_version` — [src/outcome.rs](https://github.com/sourcefrog/cargo-mutants/blob/main/src/outcome.rs)
  - Each `ScenarioOutcome` has `scenario`, `summary`, `log_path`, `diff_path` and `phase_results[]`. Each phase result has `phase` (`Check`/`Build`/`Test`), `duration` (float seconds), `process_status` and `argv` — [src/outcome.rs](https://github.com/sourcefrog/cargo-mutants/blob/main/src/outcome.rs)
  - `summary` ∈ `Success`, `CaughtMutant`, `MissedMutant`, `Unviable`, `Failure`, `Timeout` — [src/outcome.rs](https://github.com/sourcefrog/cargo-mutants/blob/main/src/outcome.rs)
  - `scenario` is the enum `Baseline` | `Mutant(Mutant)` with derived `Serialize` — [src/scenario.rs](https://github.com/sourcefrog/cargo-mutants/blob/main/src/scenario.rs)
  - `process_status` is the derived-`Serialize` enum `Success` | `Failure(i32)` | `Timeout` | `Signalled(i32)` (unix) | `Other` — [src/process.rs](https://github.com/sourcefrog/cargo-mutants/blob/main/src/process.rs)
- Classification for a mutant, in order: check/build failed → `Unviable`; any timeout → `Timeout`; last phase is Test and it failed → `CaughtMutant`; last phase is Test and it passed → `MissedMutant`; otherwise `Success`/`Failure` — [src/outcome.rs](https://github.com/sourcefrog/cargo-mutants/blob/main/src/outcome.rs)

### Inferences
- todd can map outcomes 1:1. killed = `CaughtMutant`, survived = `MissedMutant`, timeout = `Timeout`, unviable = `Unviable`. File, line and function come from `scenario.Mutant.file`, `.span.start.line` and `.function.function_name`. The mutation comes from `genre` + `replacement` (+ `diff` in `mutants.json`). No text parsing is needed.
- By serde's default (externally tagged) enum encoding, `scenario` should serialize as the string `"Baseline"` or as `{"Mutant": {...}}`, and `process_status` as `"Success"`, `{"Failure": 101}`, `"Timeout"`, and so on. I inferred this from the derives and did not verify it on real output. todd should pin a fixture from a real run.
- Because neither the schema nor mutant-name presentation is stable, todd should pin an exact cargo-mutants version in its Docker image (as it pins tools elsewhere) and keep a contract test on a fixture.
- `outcomes.json` mutants omit the `diff`. To apply a mutant's diff itself, todd should read `mutants.json`/`--list --json` (which include `diff`) or `diff_path`.

### Gaps
- The serialized format of `start_time`/`end_time` (the `Timestamp` type) was not checked.
- I did not run cargo-mutants to capture a real `outcomes.json`, so the enum encodings above are inferred.

## Scoping: can todd target named functions deterministically?

### Takeaway
No CLI flag selects mutants by function name or ID. The filters are `--file`/`--exclude` globs, `--re`/`--exclude-re` regex on the human-readable mutant name, `--in-diff` (line-span overlap with a unified diff), and `-p` packages. There are two deterministic routes. One is to synthesize a diff covering the changed functions' line ranges and pass `--in-diff`. The other is to list with `--list --json`, select by structured `function.function_name`/`function.span` in todd, and then either run each selected mutant via an anchored, escaped `--re '^<name>$'` or apply its `diff` itself.

### Cited Findings
- Filter options: `--file/-f` glob, `--exclude/-e` glob, `--re/-F` regex "matched against the names shown by `--list`", `--exclude-re/-E`, `--in-diff/-D`, `--iterate`, `--package/-p`, `--workspace`, `--skip-calls` — [src/main.rs](https://github.com/sourcefrog/cargo-mutants/blob/main/src/main.rs)
- `--re` matches any substring of the full name (file, line, trait, struct, function, replacement) and can be anchored with `^`/`$`. It uses `regex` crate syntax and is applied after file filters, with `--re` before `--exclude-re` — [mutants.rs: Filtering functions and mutants](https://mutants.rs/filter_mutants.html)
- `--list --json` prints the same format as `mutants.json`, and "Diffs are always included in JSON output". `--list-files` lists source files. `--check` runs `cargo check` on each mutant without tests — [mutants.rs: Listing](https://mutants.rs/list.html); [src/main.rs](https://github.com/sourcefrog/cargo-mutants/blob/main/src/main.rs)
- `--shard` with `--list` lists only that shard's mutants — [mutants.rs: Sharding](https://mutants.rs/shards.html)
- `--in-diff` semantics in code: it collects the "affected lines" of each patch (added lines, and for deletions the neighbouring lines), then keeps a mutant if **any line in `span.start.line..=span.end.line`** is affected — [src/in_diff.rs](https://github.com/sourcefrog/cargo-mutants/blob/main/src/in_diff.rs). It checks that the diff's new text matches the tree (exit 5 if not, exit 6 if the diff is invalid) — [mutants.rs: Exit codes](https://mutants.rs/exit-codes.html)
- `--in-diff`: the diff should use the `b/` prefix (as `git diff` produces) or none. Non-Rust files are ignored. The diff matches only code under test, not test code. It combines with `--package` — [mutants.rs: in-diff](https://mutants.rs/in-diff.html). An empty diff is not an error (24.7.1). Diffs with only git file moves are accepted (26.1.0). A non-empty diff that changes no Rust source gets a "clearer error" (25.3.0) — [NEWS.md](https://github.com/sourcefrog/cargo-mutants/blob/main/NEWS.md)
- `--Zmutate-file` (27.0.0) lists mutants for one source file, as text or JSON, without a package. It ignores the workspace and config and is "intended for debugging and testing mutant generation" — [src/main.rs](https://github.com/sourcefrog/cargo-mutants/blob/main/src/main.rs)
- `cfg`/`cfg_attr` predicates are not evaluated. `cfg(windows)` code is still mutated on Unix — [Stability](https://mutants.rs/stability.html); [Limitations](https://mutants.rs/limitations.html)

### Inferences
- **Synthetic diff + `--in-diff`** is the closest fit to "mutate only the changed functions". todd (which already knows the changed functions from AST/diff) can write a diff, or pass the real edit diff. One subtlety: an `FnValue` mutant's span is the whole function body, so any edited line inside a function selects its body-replacement mutants. Operator mutants are selected only if their own span touches an edited line. If todd wants *all* mutants of a changed function (as with mutago), it must make the diff "touch" every line of the function. Alternatively it can list the file and select by `function.span`/`function_name`.
- **List-then-select** keeps the selection fully deterministic. Run `cargo mutants --list --json -f <file>`, then filter in todd on `function.function_name` plus `function.span` (to tell apart same-named fns in different impls). Running exactly those mutants then needs either `--re` with `regex::escape(name)` anchored by `^…$` (todd builds the regex from a structured field, so no output parsing is involved, though it does rely on name uniqueness) or todd applying the `diff` itself (see the next section).
- Matching on `function_name` alone is ambiguous across impls and trait impls. Names include the impl path, such as `<impl Serialize for ScenarioOutcome>::serialize`, so matching by span is safer.

### Gaps
- I did not check whether two distinct mutants can share an identical `name`, which would break the exact `--re` approach.

## Test selection per mutant (pass 2), and applying a mutant's diff in todd

### Takeaway
By default cargo-mutants runs each mutant against **only the tests of the mutated package**. This matches todd's pass 1. It cannot give *different* test subsets to different mutants in one run, because test args apply to every mutant. For pass 2, todd should either run cargo-mutants once per survivor (`--re '^name$' --baseline=skip --timeout N -- <test filter>`) or, more simply and with full control, apply the mutant's `diff` in a scratch copy and run its own `cargo test`/`cargo nextest` command with its own timeout.

### Cited Findings
- "By default, each mutant runs only the tests from the package that's being mutated." `--test-workspace=true` runs all workspace tests. `--test-package` names packages tested for the baseline and all mutants. These become `--package`/`--workspace` args to `cargo test` — [mutants.rs: Workspaces and packages](https://mutants.rs/workspaces.html); [src/cargo.rs](https://github.com/sourcefrog/cargo-mutants/blob/main/src/cargo.rs)
- Args after `--` go to `cargo test` (or nextest). `--cargo-test-arg` can be repeated. The config key is `additional_cargo_test_args`. A second `--` passes args to the test binaries (for example `-- -- --test-threads 1`). `--cargo-arg` goes to all cargo invocations. "There is not yet a way to pass options only to `cargo build` but not to `cargo test`" — [mutants.rs: Passing options to Cargo](https://mutants.rs/cargo-args.html)
- `--test-tool=nextest` (or `test_tool = "nextest"`). Nextest args use the same options. Nextest fails fast by default but lets straggling tests finish. Nextest does not run doctests, so mutants caught only by doctests show as missed — [mutants.rs: nextest](https://mutants.rs/nextest.html)
- Build phase is `cargo test --no-run` or `cargo nextest run --no-run`. Test phase is `cargo test` or `cargo nextest run`, with `--verbose` and the package args — [src/cargo.rs](https://github.com/sourcefrog/cargo-mutants/blob/main/src/cargo.rs)
- **Caught = any non-zero test exit.** `mutant_caught()` is "last phase Test and failure" — [src/outcome.rs](https://github.com/sourcefrog/cargo-mutants/blob/main/src/outcome.rs). With nextest, `NO_TESTS_RUN`, `TEST_RUN_FAILED` and `BUILD_FAILED` are "allowed" codes "considered a mutation caught / ignored without a warning". Other non-zero codes only warn — [src/cargo.rs](https://github.com/sourcefrog/cargo-mutants/blob/main/src/cargo.rs)
- Mutations are applied textually (parsed with `syn`, then the file is patched). Each mutant is applied to the scratch tree, then `cargo test --no-run` (a failure means unviable), then `cargo test`, then the mutation is reverted — [mutants.rs: How it works](https://mutants.rs/how-it-works.html)
- `--in-place` mutates the source directory itself, is incompatible with `--jobs`, and leaves the marker `/* ~ changed by cargo-mutants ~ */` — [mutants.rs: Testing in place](https://mutants.rs/in-place.html)

### Inferences
- **Pitfall for pass 2 with nextest:** if todd's test filter matches zero tests, nextest exits `NO_TESTS_RUN`, and cargo-mutants counts that as **caught**, a false kill. With `cargo test`, a filter that matches nothing exits 0 and the mutant counts as **missed**. todd must ensure every pass-2 test set is non-empty and resolves to real tests. With nextest, `--no-tests=pass` could be considered, but it then flips the result to "missed".
- **Recommended split:** use cargo-mutants for pass 1 (list + run per package, read `outcomes.json`). For pass 2, apply the survivor's `diff` (from `mutants.json`) in a copy, run `cargo test --no-run` (non-zero → unviable), run the coverage-selected tests with todd's own timeout and read the exit code (non-zero → killed, 0 → survived, timer → timeout), then revert. This matches cargo-mutants' own algorithm and avoids depending on CLI test-filter plumbing. The diff is in the JSON, so nothing is parsed from text.
- Running cargo-mutants once per survivor also works. Use `--baseline=skip` plus an explicit `--timeout`, because the multiplier needs a baseline. Each call pays the copy cost and possibly a clean build (see the next section).

### Gaps
- How to express "exactly these N tests" for `cargo test` (libtest multiple filters plus `--exact`) versus nextest filtersets is the test-runner researcher's topic and was not checked here.

## Timeouts, speed, parallelism, caps

### Takeaway
The default test timeout is 5× the baseline test time with a 20 s floor. Without a baseline (`--baseline=skip` or `--in-place`), it is 300 s unless `--timeout` is set. There is no default build timeout. Each mutant costs one incremental build plus the package's tests. Projects report or estimate on the order of minutes per mutant on large crates. There is no per-run mutant cap, only `--shard` (sampling or partitioning) and `--iterate` (skip previously caught or unviable mutants).

### Cited Findings
- Default test timeout: "5 times the baseline test time, with a minimum of 20 seconds". `--minimum-test-timeout`/`CARGO_MUTANTS_MINIMUM_TEST_TIMEOUT` overrides the floor. `--timeout` is explicit, in seconds. `--timeout-multiplier` (config `timeout_multiplier`) applies only with a baseline and no `--timeout`. The multipliers can't be used with `--baseline=skip` or `--in-place`, and then the test timeout defaults to 300 s — [mutants.rs: Timeouts](https://mutants.rs/timeouts.html)
- Build timeouts (`--build-timeout`, `--build-timeout-multiplier`) are off by default since 24.7.1. Hangs in const evaluation are normally stopped by rustc's `long_running_const_eval` lint, and the mutant is then unviable — [Timeouts](https://mutants.rs/timeouts.html); [NEWS.md 24.7.1](https://github.com/sourcefrog/cargo-mutants/blob/main/NEWS.md). The CLI help for `-t/--timeout` reads "Maximum run time for all cargo commands, in seconds" — [src/main.rs](https://github.com/sourcefrog/cargo-mutants/blob/main/src/main.rs). This is slightly at odds with the book's separate build timeout. I did not resolve this.
- `--timeout` and `--timeout-multiplier` conflict — [NEWS.md 24.5.0](https://github.com/sourcefrog/cargo-mutants/blob/main/NEWS.md)
- The baseline can be skipped with `--baseline=skip` (no config key). Then "you should set `--timeout` manually", and the first mutant does a full build instead of an incremental one — [mutants.rs: Baseline tests](https://mutants.rs/baseline.html)
- The tree is copied to a temp dir once per job and reused across mutants for incremental builds. `target/` is excluded by default (`--copy-target=true` to include it). VCS dirs are excluded (`--copy-vcs`). Reflink copy has been attempted since 26.0.0 — [How it works](https://mutants.rs/how-it-works.html); [Copying the tree](https://mutants.rs/build-dirs.html); [NEWS.md](https://github.com/sourcefrog/cargo-mutants/blob/main/NEWS.md)
- With `--in-place`, the toolchain reuses earlier build products in `target`. After copying it "doesn't reuse build products" — [Testing in place](https://mutants.rs/in-place.html)
- `--jobs`: start at `-j2`/`-j3`. Higher values only help on very large machines. Each job has its own `target` (commonly 2 GB+). There may be spurious timeouts under high parallelism. A warning appears above 8 (25.0.1). A GNU jobserver is shared since 24.9.0 — [Parallelism](https://mutants.rs/parallelism.html); [NEWS.md](https://github.com/sourcefrog/cargo-mutants/blob/main/NEWS.md)
- Performance tips: skip doctests with `-- --all-targets`, use a `mutants` profile with `debug = "none"`, a ramdisk `TMPDIR`, and the Mold linker (about 20%) or Wild ("cut the time to run cargo-mutants by more than half" on one tree) — [mutants.rs: Performance](https://mutants.rs/performance.html)
- Sharding cost model: `SHARD_STARTUP + (CLEAN_BUILD + TEST) + (N_TOTAL_MUTANTS / N_SHARDS) * (INCREMENTAL_BUILD + TEST)`. `--shard 1/100` samples 1%. "No internal scaling constraints" — [mutants.rs: Sharding](https://mutants.rs/shards.html)
- `--iterate` skips mutants listed in `caught.txt`, `previously_caught.txt` and `unviable.txt` from the previous run, matched by file, line, column and description, so moved code is retested — [mutants.rs: Iterating](https://mutants.rs/iterate.html)
- Field numbers: CodingThrust/problem-reductions (issue opened 2026-04-15) measured 25,809 mutants and a baseline test time of about 1m43s. It *estimated* about 2 min per mutant, about 750 h for a full run, and 25–100 min for a 50–200-mutant PR diff at `-j4`. No measured PR timing — [problem-reductions#1053](https://github.com/CodingThrust/problem-reductions/issues/1053)
- A DataFusion contributor notes that diff-scoped runs are fine against fast unit tests but would take "hours to over a day" against the slower SQL logic test suite — [DataFusion discussion via mail-archive](https://www.mail-archive.com/github@datafusion.apache.org/msg154940.html) (secondary mirror; I did not open the original GitHub thread)
- Thoughtworks Radar (April 2026, Trial ring): the main drawback is that each mutant needs an incremental build. It advises targeting modules locally and running full suites asynchronously in CI — [Thoughtworks Radar: cargo-mutants](https://www.thoughtworks.com/radar/tools/cargo-mutants)

### Inferences
- For an on-edit guard, the expensive parts are (a) the clean build in a fresh copy on every invocation, since `target/` isn't copied, and (b) one incremental rebuild plus link per mutant. todd should keep a persistent scratch tree (or use `--in-place` in a disposable worktree, or `--copy-target=true`) so `target/` stays warm across edits. It should use a fast linker and `debug = "none"` in the Docker image.
- todd's coverage-derived timeout maps directly to `--timeout N` (with `--baseline=skip`), or to todd's own timer if it applies diffs itself. `--minimum-test-timeout` alone is not enough, because the auto timeout is derived from the *whole package's* baseline test time.
- Expect seconds to minutes per mutant, dominated by the incremental build and link. This is far slower than mutago's per-mutant cost in Go. Budget the number of mutants per edit carefully.

### Gaps
- I found no measured per-mutant time for a small or typical crate, and no measured in-diff PR run times from a public CI.

## Mutation operators, unviable and equivalent mutants, skip mechanisms

### Takeaway
There are six genres: function-body replacement by return type (`FnValue`), binary operator swaps, unary deletion, match-arm deletion, match-guard true/false, and struct-literal field deletion (only with `..base`). Unviable means the build of the mutated tree failed. Equivalent mutants are not detected. Skips are possible via `#[mutants::skip]`, `#[mutants::exclude_re]`, config `exclude_re`/`examine_re`, `skip_calls`, and file globs.

### Cited Findings
- `FnValue` replacements by return type: `()`; ints 0/1/-1; floats; bool; `String::new()`/`"xyzzy".into()`; `Ok(...)`; `Some(...)`/`None`; collections empty or with one element; `Box::leak(Box::new(...))` for `&T`; and `Default::default()` otherwise. Nested types recurse — [mutants.rs: Mutation patterns](https://mutants.rs/mutants.html)
- Binary operators: `==`↔`!=`, `&&`↔`||`, `<`→`==`,`>`, `+`→`-`,`*`, and so on, plus compound assignments. `&=`/`|=` no longer go to `^=`. Unary `-`/`!` are deleted. Match arms are deleted only when a wildcard arm exists. Guards are replaced with `true`/`false`. Struct fields are deleted only with a base expression — [Mutation patterns](https://mutants.rs/mutants.html). `>`→`>=` and `<`→`<=` were added in 25.1.0 — [NEWS.md](https://github.com/sourcefrog/cargo-mutants/blob/main/NEWS.md)
- Excluded automatically: `#[cfg(test)]` code, test functions (attributes ending in `test`), `#[mutants::skip]`, and `unsafe` fns — [Mutation patterns](https://mutants.rs/mutants.html)
- Unviable: "Run `cargo test --no-run`: if this fails, the mutant is unviable". These are counted but not printed by default (`--unviable`/`-V` prints them) — [How it works](https://mutants.rs/how-it-works.html); [Mutation patterns](https://mutants.rs/mutants.html). With strict lints, `--cap-lints=true` stops denied warnings from making mutants unviable — [src/main.rs](https://github.com/sourcefrog/cargo-mutants/blob/main/src/main.rs)
- Equivalent mutants: if tests pass, "that might mean test coverage was inadequate, or it might mean we accidentally generated a no-op mutation" — [How it works](https://mutants.rs/how-it-works.html). Teams "may need to filter out logically equivalent mutants" — [Thoughtworks Radar](https://www.thoughtworks.com/radar/tools/cargo-mutants)
- The AST is seen but types are not fully understood, so unviable mutants occur — [Limitations](https://mutants.rs/limitations.html)
- `#[mutants::skip]` (a normal dependency on the `mutants` crate ≥0.0.3) works on fns, impl, trait and mod blocks, files (`#![mutants::skip]`), const/static items, and expressions. `cfg_attr(…, mutants::skip)` is always honoured, because the condition isn't evaluated. `#[mutants::exclude_re("…")]` (≥0.0.5) is documented on `main` and listed under Unreleased in NEWS — [mutants.rs: attrs](https://mutants.rs/attrs.html); [NEWS.md](https://github.com/sourcefrog/cargo-mutants/blob/main/NEWS.md)
- Config `.cargo/mutants.toml`: `exclude_re`, `examine_re`, `skip_calls` (default `with_capacity`), `test_tool`, `test_package`, `test_workspace`, `timeout_multiplier`, `additional_cargo_args`, `additional_cargo_test_args`, `features`, `profile`, `copy_vcs`, `copy_target`, `gitignore`, `output`. `--no-config`/`--config` exist — [Filtering](https://mutants.rs/filter_mutants.html); [Passing options to Cargo](https://mutants.rs/cargo-args.html); [NEWS.md](https://github.com/sourcefrog/cargo-mutants/blob/main/NEWS.md)

### Inferences
- Unviable mutants cost a full incremental build each, with no test run. Their share is the main waste. todd should report them as unviable (not survived) and may cache them, as `--iterate` does.
- A repo's `.cargo/mutants.toml` affects todd's runs. Since 27.0.0, CLI filters combine with config filters. todd should decide explicitly between honouring the project config and passing `--no-config`.

### Gaps
- I found no published unviable rate for typical crates.

## Exit codes

### Takeaway
0 = all caught, 1 = usage, 2 = missed, 3 = timeouts, 4 = baseline failed, 5/6 = `--in-diff` mismatch/invalid, 70 = internal. The precedence is baseline > timeout > missed, so todd must read per-mutant outcomes from `outcomes.json` and treat the exit code only as a run-level signal.

### Cited Findings
- Codes: 0 "Every viable mutant that was tested was caught"; 1 usage error (also clap's value); 2 missed mutants; 3 "Some tests timed out"; 4 baseline failing or hanging; 5 the `--in-diff` new side doesn't match the tree; 6 `--in-diff` is not a valid diff; 70 internal error — [mutants.rs: Exit codes](https://mutants.rs/exit-codes.html); [src/exit_code.rs](https://github.com/sourcefrog/cargo-mutants/blob/main/src/exit_code.rs)
- `LabOutcome::exit_code()`: if any non-mutant (baseline) outcome failed → 4; else if `timeout > 0` → 3; else if `missed > 0` → 2; else 0 — [src/outcome.rs](https://github.com/sourcefrog/cargo-mutants/blob/main/src/outcome.rs)

### Inferences
- An exit code of 3 can hide missed mutants. A run with zero mutants (for example an empty `--in-diff`) should exit 0. todd should treat 0/2/3 as "parse outcomes.json", 4 as "baseline red" (not a guard verdict on the mutants), and 1/5/6/70 as tool errors.

### Gaps
- I did not verify the exit code for a run that selects zero mutants.

## Other Rust mutation tools

### Takeaway
None of the alternatives is a practical replacement as of November 2026. mutagen is abandoned. mutest-rs is an active research tool on a pinned nightly with no releases. Mull is an LLVM C/C++ tool, and I found no current evidence of Rust support.

### Cited Findings
- **mutagen** (llogiq): last crates.io release 0.1.2 on 2018-10-10. Last repo push 2023-05-29. The README says "this is an architecture-preview, not all components are there". It needs nightly and bakes all mutations into one build via a proc macro, selected at runtime by an env var, so mutations must compile — [crates.io API](https://crates.io/api/v1/crates/mutagen); [GitHub API](https://api.github.com/repos/llogiq/mutagen); [mutagen README](https://github.com/llogiq/mutagen)
- **mutest-rs** (Zalán Lévai, University of Sheffield): a rustc-driver-based tool that generates "runtime-swappable code mutants" with 18 operators (arithmetic, bitwise, logical, relational/range, `call_delete`, `arg_default_shadow`, `continue_break_swap`, and others). It is run as `cargo mutest run -p <PACKAGE>` and has `mutest::skip`/`mutest::ignore` attributes. It is described as "primarily a research tool" — [mutest-rs README](https://github.com/zalanlevai/mutest-rs)
  - It is pinned to toolchain `nightly-2026-07-18` with `rustc-dev` and `llvm-tools` — [rust-toolchain.toml](https://github.com/zalanlevai/mutest-rs/blob/main/rust-toolchain.toml)
  - It has no tags or releases. Last push 2026-10-08, 29 stars — [GitHub API](https://api.github.com/repos/zalanlevai/mutest-rs)
  - It has a `mutest-json` crate, but I found no documented format — [mutest-rs README](https://github.com/zalanlevai/mutest-rs)
  - Papers: ICST 2023 (DOI 10.1109/ICST57152.2023.00014, cited in the README); ICST 2026 tool demo "mutest-rs: Flexible, Efficient Mutation Analysis Tool for Rust Programs, using Extensive Static Analysis" (Lévai, Shin, McMinn) — [ICST 2026](https://conf.researchr.org/details/icst-2026/icst-2026-testing-tools-and-data-showcase/2/mutest-rs-Flexible-Efficient-Mutation-Analysis-Tool-for-Rust-Programs-using-Extens); TOSEM 35(10) 2026, "A comprehensive empirical and theoretical analysis of batching algorithms for efficient, safe, parallel mutation analysis in Rust". The TOSEM paper evaluates "mutation batching" of non-interacting mutants in one process on 22 Rust programs and reports up to 52.3% runtime reduction — [White Rose eprints](https://eprints.whiterose.ac.uk/id/eprint/236717)
- **Mull** (LLVM IR, JIT): the 2019 paper said it could work with any language that compiles to LLVM IR, "such as Rust", given test-framework adapters — [Mull it over (arXiv 1908.01540)](https://ar5iv.labs.arxiv.org/html/1908.01540). The current README does not mention Rust. The latest release is 0.37.0 (2026-11-02) — [mull README](https://github.com/mull-project/mull); [GitHub releases API](https://api.github.com/repos/mull-project/mull/releases/latest)

### Inferences
- mutest-rs's approach (compile once, switch mutants at runtime, batch them) could address cargo-mutants' main cost of one rebuild per mutant. But a pinned nightly, no releases, no documented JSON, and research-tool status make it a poor fit for todd's "pinned stable tool in Docker" model today. It is worth re-checking later.
- cargo-mutants is the only Rust mutation tool with stable-toolchain support, regular releases, JSON output and CI documentation.

### Gaps
- I did not find whether mutest-rs selects tests per mutant via its static/call-graph analysis, which would matter for todd's pass 2. The README and book intro don't say. Its CLI options for file or function targeting and its JSON schema were also not found.
- I found no reliable source on whether Mull still supports Rust.
- I found no other 2023–2026 academic Rust mutation tools beyond the mutest-rs papers (limited search).

## What todd would have to build around cargo-mutants (synthesis)

### Takeaway
cargo-mutants can fill todd's mutation role with a thin adapter: listing (`--list --json`), scoping (synthetic `--in-diff` or JSON selection), pass 1 (the default per-package test run), and parsing (`outcomes.json`). Pass 2 is best done by todd applying the JSON `diff` and running its own test command and timer. The costs are the unstable schema (so pin and fixture-test it) and slow per-mutant rebuilds.

### Cited Findings
- List: `cargo mutants --list --json [-f <glob>] [--in-diff <file>]` gives mutants with file, span, function and diff — [Listing](https://mutants.rs/list.html); [src/mutant.rs](https://github.com/sourcefrog/cargo-mutants/blob/main/src/mutant.rs)
- Run pass 1: `cargo mutants --in-diff <synthetic.diff> [--test-tool nextest] [--timeout N] [-j k] --no-shuffle`, then read `mutants.out/outcomes.json`. Each mutant is tested against its own package's tests by default — [Workspaces](https://mutants.rs/workspaces.html); [mutants.out](https://mutants.rs/mutants-out.html)
- Run one mutant against chosen tests: `--re '^<escaped name>$' --baseline=skip --timeout N -- <filter>`, or apply the diff and run `cargo test --no-run` followed by the test command (the same algorithm cargo-mutants uses) — [cargo-args](https://mutants.rs/cargo-args.html); [Baseline](https://mutants.rs/baseline.html); [How it works](https://mutants.rs/how-it-works.html)

### Inferences
- Pieces for todd to build:
  1. A function→line-range mapping, to make a synthetic diff or to match on `function.span`.
  2. A persistent warm scratch tree or `target/`, to avoid a clean build per edit.
  3. A pass-2 runner that applies the diff, builds, runs the tests with a timeout, and reverts.
  4. A guard against empty test sets (the nextest `NO_TESTS_RUN` exit counts as caught).
  5. A pinned version plus a fixture contract test for the JSON shape.
  6. A policy on honouring the repo's `.cargo/mutants.toml` versus `--no-config`.
  7. Handling of exit code 4 (baseline red) separately from verdicts.
- Determinism: everything listed above uses exit codes, JSON fields, or a regex that todd builds from a JSON field. Nothing requires regex on human-readable output, except that the exact `--re` route depends on the mutant `name` string, whose presentation the maintainer says may change between versions.

### Gaps
- There is no empirical per-mutant timing on a small crate inside todd's Docker setup. A quick spike would settle the time budget.
