# Ecosystem and type system: what a Rust todd would lose or gain

Scope: libraries and data formats todd depends on, Rust equivalents, Rust's type system for todd-like code, testing/tooling in Docker, and LLM-agent accuracy per language. Raw speed and rewrite history are out of scope (other researchers).

Local facts checked in the todd repo (2026-11-05, branch 376-cut-1), used as ground truth below:
- Production code is 5,916 lines (non-test `.go`). Stdlib Go-tooling imports in non-test code: `go/ast` (8 files), `go/parser` (8), `go/token` (8), `go/types` (2), `go/importer` (2), `go/printer` (1), `go/format` (1), `go/build/constraint` (1).
- **`go/types` and `go/importer` are used only under `poc/refactor/` (`astsame`, `newdecls`), not in `internal/`.** The production Go adapter uses syntax only (parser/ast/token/printer/format/constraint). The brief's "go/types with go/importer" therefore applies to proof-of-concept tools, not the shipped guard.
- mutago is not linked as a library. It is run as `go run github.com/quality-gates/mutago/v2/cmd/mutago@v2.10.37` inside the target's toolchain (`internal/lang/golang/mutation.go`), and todd reads only `report.json` (`type report struct{ Killed, Escaped, NotCovered []entry }`). The PHP adapter runs a pinned Infection PHAR (0.35.8) and reads its JSON log (`internal/lang/php/mutation.go`).
- The verdict type is string-typed: `type Verdict struct { Verdict string // allow or deny; Cause string; Reason string; After string }` (`internal/judge/judge.go`).
- The PHP adapter embeds a nil interface: `type PHP struct { lang.Language // ponytail: nil, so calling a method not defined here panics ... }` (`internal/lang/php/php.go`).

## Parsing and type-checking Go from Rust (tree-sitter-go, other Rust Go parsers, go/types equivalents, shelling out)

### Takeaway
Rust has syntax-level Go parsers (tree-sitter-go is the only mature one), but nothing at the quality of `go/types`, `go/printer`/`go/format` or `go/build/constraint`. Since todd's production code needs only syntax, tree-sitter-go could cover function-change detection and coverprofile-block mapping. Splitting test files (which reprints Go source) and reading build constraints would need new hand-written code, or a Go helper. Any type-aware work (today's poc/refactor tools) would have to shell out to Go. At that point the "Go adapter" is partly a Go program again.

### Cited Findings
- tree-sitter-go is the official tree-sitter Go grammar ("Go grammar for tree-sitter", linked to the Go spec). It has 422 stars and 401 commits, and its page states no version support or limitations — [tree-sitter/tree-sitter-go](https://github.com/tree-sitter/tree-sitter-go)
- Tree-sitter reports positions as a byte offset plus a 0-based row and a byte-based column. Columns are bytes, not characters — [docs.rs solidity-language-server byte_column_to_position](https://docs.rs/solidity-language-server/0.1.37/solidity_language_server/utils/fn.byte_column_to_position.html). (`go/token.Position` is a byte offset with a 1-based line and a 1-based byte column. Mapping between the two is a +1 adjustment. That rests on general knowledge of the `go/token` docs and was not fetched in this session.)
- Tree-sitter parses recover from errors. Syntax errors become ERROR nodes, "parts of the code that could not be incorporated into a valid syntax tree" — [pkg.go.dev gotreesitter](https://pkg.go.dev/github.com/odvcencio/gotreesitter@v0.27.0). This differs from `go/parser`, which returns a typed error.
- `treesitter-types-go` 0.2.0 generates strongly typed Rust AST types over tree-sitter-go. Its codegen was validated against real repositories, golang/go among them — [docs.rs treesitter-types-go](https://docs.rs/crate/treesitter-types-go/latest)
- `go-parser` (Goscript project, maintainer oxfeeefeee) gives an AST modelled on `go/ast`. Latest version 0.1.5 (2023-09-12), with borsh as its only dependency — [docs.rs go-parser](https://docs.rs/crate/go-parser/latest); [docs.rs go-parser 0.1.0](https://docs.rs/go-parser/0.1.0/go_parser/all.html). No sign of maintenance since 2023, and no stated Go version (so generics support is unclear).
- `wootype` 0.1.0 calls itself a "Rust-powered Go type checker for AI Agents". It is a 0.1.0 release and its completeness is undocumented — [docs.rs wootype](https://docs.rs/crate/wootype/0.1.0/source/src/parser/mod.rs)
- Other crates (`amalgam-parser`, `agentic-codebase`, `cha-parser`) give simplified Go models or tree-sitter extraction for code analysis, not full ASTs or type checking — [amalgam-parser](https://docs.rs/amalgam-parser/latest/amalgam_parser/go/index.html); [agentic-codebase](https://docs.rs/agentic-codebase/latest/agentic_codebase/parse/go/)

### Inferences
- **Function-change detection and coverprofile-block-to-function mapping** need function declaration nodes with line/column ranges and receiver names. tree-sitter-go supplies these (`function_declaration`, `method_declaration`, byte ranges, rows/cols). Feasible in Rust, at the cost of comparing untyped CST node kinds by name strings where `*ast.FuncDecl` is a type check today. `treesitter-types-go` would restore typed nodes, but it is a young crate.
- **"AST equal since HEAD" semantics change.** `go/ast` drops trivia, while tree-sitter keeps comments as nodes. Today's comparisons would need reimplementing and retesting, and corpus tests are the guard for that.
- **Test-file splitting** uses `go/printer`/`go/format` to emit valid Go. Rust has no Go pretty-printer. Options: byte-range splicing on tree-sitter offsets (feasible but new code), or running `gofmt` through `TODD_EXEC`. The Go toolchain is always present in the target container, since tests run there.
- **Build constraints** (`go/build/constraint`): no Rust crate was found (see Gaps). The `//go:build` expression grammar is small, but it would be a hand-written parser, which is exactly the kind of re-derivation the "deterministic sources first" rule prefers to avoid.
- **Type information:** no production-grade Rust `go/types` exists. Any future need (the poc/refactor work, gopls-like semantics) would mean a Go helper binary, or calling `gopls`/`go vet -json` through `TODD_EXEC`. A helper would bring back a Go build step, two languages, and a JSON protocol between them. Most of what makes the Go adapter accurate today would then live in the Go helper, and the Rust side would carry orchestration only.
- **Fidelity risk:** `go/parser` is the reference implementation that ships with each Go release. A Rust todd's grammar would lag new Go syntax releases (tree-sitter-go states no supported Go version).

### Gaps
- No source confirmed which Go version's syntax tree-sitter-go fully supports (generics, range-over-func, generic type aliases), or its release cadence.
- No Rust crate for `//go:build` constraint expressions was found. A crates.io search was not done directly.
- Goscript reportedly has a type-checker crate as well. Not verified in this session.
- No benchmark of tree-sitter-go fidelity vs `go/parser` on real repositories was found.

## Go coverprofile and `go test -json` (test2json) formats: specified, stable, Rust parsers?

### Takeaway
Both formats are documented by the Go project, but only loosely specified. The coverprofile's spec is the parser source in `golang.org/x/tools/cover`. test2json has a documented struct and Action list that has grown over releases (Go 1.24 added build events). No Rust parser crates exist for either, but both are small enough that serde plus a line parser is trivial. The loss is the reference parser kept in lockstep with the toolchain, not capability.

### Cited Findings
- test2json `TestEvent` today (pkg.go.dev shows go1.27.3) has fields `Time`, `Action`, `Package`, `Test`, `Elapsed`, `Output`, `OutputType`, `FailedBuild`. Actions: start, run, pause, cont, pass, bench, fail, output, skip. "FailedBuild ... is set for Action == "fail" if the test failure was caused by a build failure" and matches `go list`'s ImportPath — [pkg.go.dev cmd/test2json](https://pkg.go.dev/cmd/test2json)
- The Action set has grown. The Go 1.16 docs list run, pause, cont, pass, bench, fail, output. Later docs add skip and a guaranteed initial "start" event — [test2json go1.16](https://pkg.go.dev/cmd/test2json@go1.16); [test2json go1.18](https://pkg.go.dev/cmd/test2json@go1.18)
- The test2json page makes no explicit compatibility promise for the format — [pkg.go.dev cmd/test2json](https://pkg.go.dev/cmd/test2json)
- Go 1.24: "`go test -json` now reports build output and failures in JSON, interleaved with test result JSON. These are distinguished by new `Action` types". It can be reverted with `GODEBUG=gotestjsonbuildtext=1`. The format of the `go build -json` output is in `go help buildjson` — [Go 1.24 release notes](https://go.dev/doc/go1.24)
- Coverprofile: the first line is `mode: set|count|atomic`, then `name.go:line.column,line.column numberOfStatements count`. Blocks at the same location are merged, and differing statement counts are an error. The reference parser is `golang.org/x/tools/cover` (`ParseProfiles`, `ParseProfilesFromReader`) — [x/tools cover/profile.go](https://go.googlesource.com/tools/+/master/cover/profile.go); [cmd/cover profile.go](https://go.googlesource.com/go/+/refs/heads/dev.go2go/src/cmd/cover/profile.go?autodive=0%2F)
- No Rust crate parsing `go test -json` or Go coverprofiles turned up. Converters such as gcov2lcov and covpeek are Go CLIs. The Rust coverage crates (`llvm-cov-json`) handle LLVM coverage only — [gcov2lcov](https://awesome.ecosyste.ms/projects/github.com%2Fjandelgado%2Fgcov2lcov); [covpeek](https://awesome.ecosyste.ms/projects/github.com%2Fchapati-systems%2Fcovpeek); [llvm-cov-json](https://lib.rs/crates/llvm-cov-json)

### Inferences
- Both formats would be easy in Rust: a `#[derive(Deserialize)]` struct for test2json, and a ~30-line parser for coverprofile lines. Rust's `Option<String>` makes absent fields explicit (e.g. `FailedBuild`), and `#[serde(other)]` on an Action enum can catch unknown future actions explicitly. Go's string-typed Action silently accepts them. That is a mild Rust gain.
- What is lost: in Go, todd can import `golang.org/x/tools/cover`, the parser kept by the format's owners. Today todd does not list x/tools in go.mod (deps are only yaml.v3 and go-internal), so it already hand-parses, or uses stdlib. The loss is therefore close to zero for the current code.
- Neither format has a stability promise. The Go 1.24 change shows it evolves additively, with a GODEBUG escape hatch. That risk is the same whichever language todd is written in.

### Gaps
- No formal, versioned specification of the coverprofile format was found. The parser source is the de facto spec.
- Whether a crates.io crate exists for test2json was not checked directly (search only).

## Mutation testing: Go tools (mutago, go-mutesting, Gremlins, Ooze), Rust tools (cargo-mutants, mutagen), effect on todd

### Takeaway
todd's mutation support is external. It runs mutago through `go run` and Infection as a PHAR in the target's container, and reads their JSON reports. A rewrite language changes nothing about which mutation tools are available for Go or PHP projects. Guarding Rust projects would use cargo-mutants, a mature tool with diff-based runs, through a new adapter, and that adapter can be written in Go as easily as in Rust. A Rust rewrite gives no mutation-testing advantage.

### Cited Findings
- mutago (quality-gates) supports a minimum score gate (`--min-msi`), coverage-aware scoring (`--coverage`), baselines that fail only on newly escaped mutants, and git-diff filtering to mutate only changed lines. Mutators include arithmetic, bitwise, compound-assignment and goroutine. Installed via `go install github.com/quality-gates/mutago/v2/cmd/mutago@latest` — [mutago docs](https://quality-gates.github.io/mutago/); [mutago mutators](https://quality-gates.github.io/mutago/mutators/)
- Gremlins is "still in its 0.x.x release, which, as per SemVer, doesn't guarantee backward compatibility", and "only the current minor release will be maintained" — [go-gremlins/gremlins](https://github.com/go-gremlins/gremlins). It is optimized for small-to-medium modules, can take hours on large ones, and supports testing mutants only within PR changes — [Gremlins docs index](https://docsearch.algolia.com/mcp/docs/repo/go-gremlins/gremlins)
- go-mutesting's mutators are mostly structural (branch emptying, statement removal), with fewer arithmetic and logical mutators than Gremlins — [cervo-mutants comparison harness](https://github.com/cervantesh/cervo-mutants/wiki/Comparison-Harness)
- Ooze (gtramontina, MIT) runs as a Go test (`ooze.Release(t)` behind a `mutation` build tag). About 268 stars, last pushed January 2025 according to a third-party index — [gtramontina/ooze](https://github.com/gtramontina/ooze); [ecosyste.ms ooze](https://awesome.ecosyste.ms/projects/github.com%2Fgtramontina%2Fooze)
- cargo-mutants parses with `syn`, generates mutations per function by return type, applies them textually (keeping formatting and line numbers), builds (a failed build means unviable), then runs tests. It reuses one scratch directory for incremental builds — [How cargo-mutants works](https://mutants.rs/how-it-works.html). It offers `--in-diff` for mutants overlapping a diff, which "are not a substitute for a full test run" — [mutants.rs in-diff](https://mutants.rs/in-diff.html)
- cargo-mutants self-test: 575 mutants in about 15 minutes, thanks to incremental builds and parallelism (LWN, maintainer talk). Thoughtworks Radar names the main cost as each mutant needing an incremental build — [LWN](https://lwn.net/Articles/995276); [Thoughtworks Radar cargo-mutants](https://www.thoughtworks.com/radar/tools/cargo-mutants)
- mutagen (the older Rust tool) was not researched in this session (see Gaps).

### Inferences
- **Go/PHP support in a Rust todd:** not harder. The only interface is a CLI invocation plus `report.json` (mutago) and the Infection JSON log, and serde handles both. The mutation tools keep running in the target's toolchain container, independent of todd's language.
- **Rust-project guarding:** the work is a new adapter. It would run `cargo test` (or nextest), collect coverage via `cargo llvm-cov` / llvm-cov JSON, and run `cargo mutants --in-diff` with its JSON outcomes. Writing that adapter in Go costs about the same as in Rust: shell out and parse JSON. If the adapter needed to *parse Rust source* (to find changed functions), a Rust implementation could use `syn` directly. A Go implementation would need tree-sitter-rust bindings, or a Rust helper. That mirrors the Go-parsing loss above in reverse, and is the only concrete Rust-side gain found.
- Rust's mutation step is costlier per mutant (an incremental compile per mutant), which affects judging latency for Rust targets whatever language todd is written in.

### Gaps
- mutagen's (llogiq/mutagen) maintenance status was not checked.
- cargo-mutants output formats (`mutants.out/outcomes.json`) were not confirmed from a fetched page. The how-it-works page does not mention them.
- No head-to-head benchmark of mutation scores between mutago, Gremlins, go-mutesting and Ooze was found.

## Rust's type system for todd-like code: evidence and counterpoints

### Takeaway
Rust would give concrete, checkable gains at two known weak spots in todd. Verdict and cause are strings, and exhaustive `match` over a data-carrying enum would make an unhandled cause a compile error. The PHP adapter embeds a nil interface, and Rust has no nil, and a trait impl must define every method that has no default. Large-scale evidence (Google) shows Rust beating C++ on rollbacks and review time, and Go-to-Rust rewrites cost the same effort as building in Go. There is no evidence that Rust cuts logic bugs relative to Go specifically. Go linters (exhaustive, go-check-sumtype, NilAway) close much of the gap without a rewrite.

### Cited Findings
- Google Android (Nov 13, 2025): for medium and large changes, the Rust rollback rate is about 4x lower than C++. Rust changes spend about 25% less time in code review and need about 20% fewer revisions. Memory-safety vulnerabilities fell below 20% of the total for the first time. These are Google's internal figures, and Google attributes part of the 2023→2024 shift to growing Rust expertise — [Google Security blog, "Rust in Android: move fast and fix things"](https://blog.google/security/rust-in-android-move-fast-fix-things/)
- Lars Bergstrom (Google, Rust Nation UK, March 2024, older than 2025): "When we've rewritten systems from Go into Rust, we've found that it takes about the same size team about the same amount of time to build it." Against C++, effort fell by more than 2x — [The Register](https://www.theregister.com/2024/03/31/rust_google_c); [ITPro](https://www.itpro.com/software/development/google-devs-ditched-c-for-rust-heres-what-happened). A commenter disputes the C++ baseline as legacy-heavy — [r/rust thread](https://redlib.ssps.io/r/rust/comments/1bpwmud/media_lars_bergstrom_google_director_of/kwznfda/?context=3)
- Qin et al. (IEEE TSE 2024) studied 70 memory bugs, 100 concurrency bugs and 110 panic-causing programming errors in Rust. All memory-safety bugs involve unsafe code. Panics remain a real bug class in safe Rust — [arXiv 2401.08264](https://bohrium.dp.tech/paper/arxiv/2401.08264)
- "Beyond Memory Safety" (2024) classified 790 bug fixes from six Rust projects and std into 15 root causes, showing a large non-memory bug population in Rust programs — [IEEE record](https://vufind-test.katalog.k.utb.cz/SummonRecord/FETCH-ieee_primary_106846743)
- An earlier Rust CVE study (2020, older) found Rust buffer-overflow culprits similar to C/C++: logic errors plus pointer operations only possible in unsafe Rust — [arXiv 2003.03296](https://arxiv.org/abs/2003.03296v3)
- Go counterpoints. `nishanths/exhaustive` checks enum switch exhaustiveness — [pkg.go.dev exhaustive](https://pkg.go.dev/github.com/nishanths/exhaustive). `go-check-sumtype` checks exhaustiveness for interface-based sum types — [go-check-sumtype](https://awesome.ecosyste.ms/projects/github.com%2Falecthomas%2Fgo-check-sumtype). `sumlint` (Nov 2025) does the same through go vet — [sumlint](https://pkg.go.dev/github.com/gomoni/sumlint). Go language proposal #36387 (exhaustive switch, 2020) and sum-type discussions exist, but no accepted language feature was found — [golang/go#36387](https://gb.xjqchip.workers.dev/golang/go/issues/36387); [golang-nuts Sept 2025](https://groups.google.com/g/golang-nuts/c/cVeeUO84gQo)
- NilAway (Uber, 2023, Apache-2.0) does interprocedural nil-flow analysis across packages. Uber built it after nil-panic production incidents in its Go monorepo, and it runs standalone, in golangci-lint, or as a Bazel nogo analyzer. Go's built-in `nilness` only catches obvious dereferences — [uber-go/nilaway](https://github.com/uber-go/nilaway); [pkg.go.dev nilaway](https://pkg.go.dev/go.uber.org/nilaway)
- Rust compile-time cost. The 2025 Rust Compiler Performance Survey (over 3,700 responses) says long compile times are "frequently being cited as one of the biggest challenges limiting the productivity of Rust developers". About 45% of respondents who stopped using Rust named compile times as at least one reason. Linking is a frequent pain point — [Rust blog survey results, 2025-09-10](https://blog.rust-lang.org/2025/09/10/rust-compiler-performance-survey-2025-results); [survey launch](https://blog.rust-lang.org/2025/06/16/rust-compiler-performance-survey-2025)

### Inferences
- **Verdicts and causes.** `Verdict{Verdict string; Cause string}` lets any string through, and a new deny cause must be handled everywhere by convention and tests. In Rust, `enum Verdict { Allow { after: Option<After> }, Deny(Cause) }` with `enum Cause { ... }` plus `match` makes a missing case a compile error, and data per variant (e.g. survivor list only on a mutation deny) can't be wrong. In Go, the same can be had with typed constants plus the `exhaustive` linter, or a sealed interface plus go-check-sumtype. Both are opt-in and weaker (no payload-per-variant guarantee), but need no rewrite.
- **Nil interface embedding in `PHP`.** Rust has no partial trait implementation by embedding. Every method without a default must be written, even if only as `todo!()` (still a runtime panic, but visible and greppable at the definition site). This removes the "silent nil embed" pattern. In Go, NilAway or a `var _ lang.Language = PHP{}` check does not catch a nil embedded field. Removing the embed once all 22 methods exist (as the code comment plans) gives the same safety.
- **Result vs error values.** `Result` plus `?` with `#[must_use]` forces handling. Go's `errcheck` linter covers ignored errors. Note that todd's own `New` ignores the `exec.Command(...).Output()` error on purpose (`out, _ :=`). In Rust this is still possible (`.ok()`, `unwrap_or_default()`), just explicit.
- **Ownership** brings little for todd. It is a short-lived CLI with little shared mutable state, so memory/thread-safety gains are mostly irrelevant. Google's memory-safety evidence is against C++, not Go (which is already memory-safe, apart from data races).
- **Net:** the evidence supports "Rust ≈ Go in effort, both far better than C++". It does not support "Rust cuts bugs vs Go" for application code like todd. The specific gains (exhaustive enums, no nil) are real but small, and largely reachable in Go with linters.

### Gaps
- No empirical study found that compares defect rates of Go vs Rust code directly (all strong evidence is Rust vs C/C++).
- NilAway's published precision/recall or bug counts from Uber's rollout were not found (the Uber blog URL returned 404).
- The current status of Go proposal #36387 was not confirmed.

## Testing and tooling in Docker: Go testing/testscript/build cache vs cargo test, nextest, insta, trycmd; compile times and image sizes

### Takeaway
Rust has workable equivalents: `cargo test`, cargo-nextest as a runner, insta/snapbox/trycmd for snapshot and CLI-case testing (trycmd is the closest to testscript). Go's build and test caches, fast compiles and `go test -json` are a better fit for todd's "run as little as possible" and edit-check loop. Rust's compile and link times are the most-cited productivity problem in Rust's own survey. Docker image sizes are a wash: both produce small static binaries.

### Cited Findings
- trycmd: "Snapshot testing for a herd of CLI tests". One integration test globs case files (`trycmd::TestCases::new().case("tests/cmd/*.trycmd")`), and `TRYCMD=overwrite cargo test` regenerates expected output. It recommends insta as an alternative for value snapshots — [docs.rs trycmd](https://docs.rs/trycmd/latest/src/trycmd/lib.rs.html)
- snapbox, the lower-level toolbox, verifies return values, CLI stdout/stderr and filesystem changes, with in-source (`str!`) or file (`file!`) snapshots — [snapbox](https://docsearch.algolia.com/mcp/docs/repo/assert-rs/snapbox)
- Rust Docker images: 878 kB from scratch with cargo-chef vs 25.4 MB on distroless (LogRocket). A scratch build took 34 s longer than the standard image because it needs a static build — [LogRocket: optimizing CI/CD for Rust](https://blog.logrocket.com/optimizing-ci-cd-pipelines-rust-projects). cargo-chef caches the dependency tree separately, and one guide states dependencies are about 90% of build time — [depot.dev Rust Dockerfile best practices](https://depot.dev/blog/rust-dockerfile-best-practices.md)
- A rough (unsourced) table gives 10–50 MB for Go and 5–30 MB for Rust on scratch/alpine — [rust-mcp-sdk course](https://paiml.github.io/rust-mcp-sdk/course/part3-deployment/ch10-01-containers.html)
- Rust compile time is a top productivity issue (2025 survey, see above) — [Rust blog](https://blog.rust-lang.org/2025/09/10/rust-compiler-performance-survey-2025-results)

### Inferences
- **testscript → trycmd/snapbox:** todd's e2e tests use rogpeppe/go-internal testscript (txtar scripts, with commands, env and file assertions in one script). trycmd covers command-and-output cases. testscript's custom commands and conditions map less directly and would need snapbox code. Migrating todd's e2e scripts is real porting work.
- **todd's own guard on itself.** todd guards its own repo and runs affected tests per edit. Go's test cache plus fast incremental compiles keep that loop short. In Rust, each guarded edit pays an incremental compile plus link, and the mutation step pays one per mutant. In Docker this needs a persisted `target/` volume or sccache, or every check starts cold. cargo-chef helps image builds, not per-edit checks.
- **Per-test coverage** in Rust (`cargo llvm-cov`) needs instrumented builds. That only matters if todd guarded itself in Rust, since todd's own coverage map comes from the target language's tooling.
- **Image size** doesn't separate the two: both ship as small static binaries.

### Gaps
- No measured head-to-head of Go vs Rust build times in Docker for a ~6k-line CLI was found. The direction is clear (Go faster), but there is no number.
- cargo-nextest specifics (JSON/JUnit output, per-test process model) were not fetched in this session.
- No Rust equivalent of `go test -json` with a stable event stream was verified (libtest JSON output is unstable/nightly-only as far as I know, so treat that as unverified).

## LLM coding agents: Go vs Rust accuracy

### Takeaway
The evidence is mixed and benchmark-dependent. On SWE-bench Multilingual, Rust had the highest resolution rate (58%) and Go one of the lowest (31%). On Multi-SWE-bench, Go and Rust were both low and "inconsistent across models". Generation studies find Rust has the highest share of non-compiling first attempts, while compiler feedback helps Rust a lot. No benchmark measures matched Go-vs-Rust compile-error rates for agents working under a guard like todd's.

### Cited Findings
- SWE-bench Multilingual (Claude 3.7 Sonnet + SWE-agent, 300 tasks): Rust 58.14% (highest, 43 tasks: tokio, axum, ripgrep, bat, ruff, nushell, coreutils), Java 53.49%, PHP 48.84%, Go 30.95% (42 tasks: caddy, hugo, gin, prometheus, terraform), C/C++ 28.57%. Per-repo spread is wide (Go 14.3% caddy to 60.0% terraform) — [swebench.com/multilingual](https://www.swebench.com/multilingual)
- Multi-SWE-bench (arXiv 2504.02605, Apr 2025), Claude 3.7 Sonnet resolved %, Go / Rust: MagentLess 5.84 / 5.44, MSWE-agent 5.37 / 6.69, MopenHands 7.48 / 15.90 (Java 14–23%). The authors write: "Go and Rust exhibit inconsistent performance across models, generally outperforming TS and JS but falling behind Java" — [Multi-SWE-bench HTML](https://arxiv.org/html/2504.02605)
- PROBE (Empirical Software Engineering, 2026): "Rust shows the highest proportion of non-compilation outcomes", attributed to stricter syntactic and type constraints — [Springer PROBE](https://link.springer.com/article/10.1007/s10664-026-10904-5)
- Neurocomputing study: Rust had the lowest code correctness rate (0.4) and Pass@1 (0.3) before feedback, rising to 0.61 / 0.46 with Rust compiler feedback — [ScienceDirect](https://www.sciencedirect.com/science/article/pii/S0925231225021332)
- Aider polyglot covers 225 Exercism problems in C++, Go, Java, JS, Python and Rust — [Epoch AI](https://epoch.ai/benchmarks/aider-polyglot). Single-model per-language run (DeepSeek R1, one blog): Go 41.0% → 66.7% after the second attempt (39 cases), Rust 50.0% → 63.3% (30 cases). Indicative only — [kracekumar blog](https://hn.jakechampion.name/reader/https://kracekumar.com/post/deepseek_r1_aider_benchmark)
- Practitioner opinion (Geoffrey Huntley, 2025): Rust's compiler gives a more precise feedback loop to the LLM, but slow compiles mean more costly loops. Go "tends to just accept it", so steering happens through race detector, staticcheck and tests — [X post](https://x.com/GeoffreyHuntley/status/1901823665190449609)
- An unsourced blog claims Go has higher first-pass compile rates than Rust. Treat as unverified — [programmerscareer.com](https://programmerscareer.com/go-best-language-for-llm/)

### Inferences
- Benchmark task difficulty depends on the repository more than the language (Go per-repo spread 14–60%). The SWE-bench Multilingual Go/Rust gap should not be read as a language effect.
- For todd's workflow (agents editing under a TDD guard that runs tests per edit), Rust trades more first-attempt compile failures for compiler errors that catch mistakes before tests run. Each loop costs more compile time, though. todd already turns test and mutation results into the agent's feedback loop, so Rust's extra compile-time checking overlaps with what the guard provides.
- Switching would also reset the corpus of agent-written, guard-verified Go code and the conventions in CLAUDE.md/CONTRIBUTING.md. That cost is not captured by any benchmark.

### Gaps
- No benchmark reports matched Go-vs-Rust compile-error rates for the same agent and task set.
- Official Aider polyglot per-language breakdowns for current (2026) models were not found.
- No study measures LLM agents maintaining an existing codebase over time in Go vs Rust (as opposed to one-off issue resolution).
