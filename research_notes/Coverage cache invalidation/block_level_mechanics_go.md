# Block-level mechanics of keeping a Go per-test coverage map valid across edits

Source basis: Go source read locally from the go1.24 SDK (`~/sdk/go1.24/src`) and a go1.27.3 toolchain tree, cross-checked against the upstream paths on go.googlesource.com. Line numbers below are go1.24 unless marked 1.27. Web sources are linked inline.

## (a) How Go coverage blocks are defined and identified

### Takeaway
A coverage block ("coverable unit") is a syntactic run of statements inside a function body. It ends at any control-flow statement, label, `panic(x)` call, or statement that contains a func literal. With `GOCOVERDIR`/pkgcfg instrumentation (Go 1.20+), every unit belongs to a `FuncDesc` that carries a function name, a source file and a literal flag. So keying by function plus relative offset is possible in principle. However, `go tool covdata textfmt` throws the function name away, and the name of a package-level func literal itself contains an absolute line number. From Go 1.27, blocks are also split at blank lines and comment-only lines, so block boundaries move under edits that change no code.

### Cited Findings
- **Splitting rule.** `addCounters` walks a statement list and closes a basic block at the first statement for which `endsBasicSourceBlock` is true. That is true for `BlockStmt`, `BranchStmt`, `For`, `If`, `LabeledStmt` ("A goto may branch here"), `Range`, `Switch`, `Select`, `TypeSwitch`, an `ExprStmt` that calls an identifier named `panic` with 1 argument (syntactic only: "without type checking we can't"), and any statement containing a func literal. — [cmd/cover/cover.go `addCounters` L754–817, `endsBasicSourceBlock` L906–940](https://go.googlesource.com/go/+/refs/heads/master/src/cmd/cover/cover.go)
- **Where a block ends.** `statementBoundary` sets the end of a block at the `{` of an if/for/switch/range/select body, or at the `{` of the first func literal in the statement. So the `if`/`for` header line belongs to the *preceding* block, and a closure's body is cut out of the enclosing block. — cover.go L835–901
- **Per-clause blocks.** Each switch `case` and select `comm` clause body is its own block, starting after the `:`. — cover.go `Visit` L308–326
- **else-if.** The tool injects a hidden `{ }` around an `else if` so that the inner `if` gets a counter. — cover.go L336–373
- **Empty blocks.** An empty block still gets a 0-statement counter. — L757–759. **Bodyless functions** (asm stubs) and functions named `_` get no counters. — L400–404
- **Closures.** A func literal *inside* a function is "glommed" into the enclosing function's units ("For function literals enclosed in functions, just glom the code for the literal in with the enclosing function (for now)"). A func literal at *package level* (e.g. `var f = func(){…}`) gets its own `FuncDesc` named `fmt.Sprintf("func.L%d.C%d", line, col)` with `Lit: true`. — cover.go L448–471. *(Implication: that name changes whenever the literal's line moves, so it is not a stable key.)*
- **Method naming.** The receiver type is prefixed as `T.M` or `*T.M`, but only when the receiver type is a plain `*ast.Ident`. — L422–432. *(From reading the source, not tested: for a generic receiver `func (s *Set[T]) Add`, the type is an `IndexExpr`, so the recorded name is just `Add`. It can then collide with a package function or another type's `Add` in the same package. Function name alone is therefore not a unique key; it has to be file + name, plus ordinal or position.)*
- **New-format metadata.** In pkgcfg mode (the mode used by `go test -cover` from 1.20), `postFunc` builds `coverage.FuncDesc{Funcname, Srcfile, Units, Lit}` and registers it with the meta-data builder, which returns a `funcId`. — cover.go L533–539
- **Prologue.** The function prologue writes `counterVar[0]=numUnits; [1]=pkgId; [2]=funcId`. — L551–561
- **Unit record.** Each unit is a `CoverableUnit{StLine, StCol, EnLine, EnCol, NxStmts, Parent}`. — [internal/coverage/defs.go L161–194](https://go.googlesource.com/go/+/refs/heads/master/src/internal/coverage/defs.go)
- **Srcfile.** It is `pkgpath + "/" + basename`, or the full file name when `go test` is given local paths (issue #56433). — cover.go L516–530
- **Granularity.** Two modes exist: `perblock` (default) and `perfunc` (`CtrGranularityPerFunc`; one counter per function at its start). — defs.go L244–262; cover.go L436, L506–510
- **Design doc.** Each function is divided into "coverable units", each roughly a basic block with one counter. A function descriptor holds the name (a string-table index), the number of units and the unit entries (file index, start, end, statement count). Counters are per-function BSS arrays laid out as `numCtrs, pkgId, funcId, counters…`. Meta and counter files are tied together by the meta-data hash (`covmeta.<hash>`, `covcounters.<hash>.<pid>.<nanotime>`). Function-level coverage and "Source file directives" are listed under future work/limitations. — [Design 51430, "New instrumentation strategy", "Details on package meta-data symbol format", "Coverage data file format", "Possible Extensions…"](https://go.googlesource.com/proposal/+/master/design/51430-revamp-code-coverage.md)
- **textfmt drops the function.** `cformat.Formatter.AddUnit(file, fname, isfnlit, unit, count)` keys units internally by `(fnfile{file,fname,lit}, unit)`. `EmitTextual` prints only `%s:%d.%d,%d.%d %d %d` (file, positions, statements, count). Function name and literal flag are lost. — [internal/coverage/cformat/format.go L57–80, L113–135, L173–200](https://go.googlesource.com/go/+/refs/heads/master/src/internal/coverage/cformat/format.go)
- **debugdump keeps it.** `go tool covdata debugdump` prints `Func:`, `Srcfile:`, `Literal:` and then each unit as `i: L..:C.. -- L..:C.. NS=n = count`. The command is documented as "dump data in human-readable format for debugging purposes". — [cmd/covdata/dump.go L280–320; covdata.go L86](https://go.googlesource.com/go/+/refs/heads/master/src/cmd/covdata/dump.go). `go tool covdata func` gives per-function percentages (covdata.go `funcMode`).
- **Go 1.27: blocks split at non-code lines.** cmd/cover gains `codeRanges`. It scans each block with `go/scanner` and starts a new range when the next token is more than one line past the last code line, i.e. after any blank or comment-only line. `mergeRangesWithinStatements` merges ranges back when a gap falls inside one statement, such as a multi-line const block or a literal. `addCounters` now emits one counter per range. — go1.27.3 `src/cmd/cover/cover.go` (`codeRanges`, `mergeRangesWithinStatements`, `addCounters`). This is the upstream change "cmd/cover: exclude commented-out code from coverage instrumentation", fixing [#22545](https://golang.org/issue/22545), merged Feb 13 2026 ([PR #76692](https://github.com/golang/go/pull/76692)). The [Go 1.27 release notes](https://go.dev/doc/go1.27) do not mention it. The version attribution comes from comparing go1.24 and go1.27.3 sources; the 1.26 tree was not checked.
- **Go 1.27: physical positions.** Units record *physical* positions: `f.position(pos)` = `fset.PositionFor(pos, false)` ("Physical positions, ignoring //line directives"). Go 1.24 used `fset.Position`, which honours `//line`. — go1.27.3 cover.go `newCounter`, `position`. The 1.27 notes separately change how the compiler resolves relative `//line` filenames ([#70478](https://go.dev/doc/go1.27)).

### Inferences
- **Function + offset keys are workable but need your own join.** textfmt output has no function names, so todd can either (1) parse `debugdump` (text meant for humans; under the repo rule this is string-matching debt), (2) re-parse the old revision's AST and map each `{file, line range}` to its enclosing `FuncDecl`, or (3) read the binary meta/counter files (the format is internal, `internal/coverage`, so not importable). Option (2) uses only structured data todd already has: the AST of the revision that produced the map.
- **Pin how block boundaries are computed.** In Go ≥1.27, inserting a blank line or comment *inside* a block splits it into two blocks at the next run. A cached map from an older run then has one block where the new instrumentation has two. Invalidation should compare line ranges (does a changed line fall in `[fromLine, toLine]`?) and never compare block identity across runs.
- **Header lines.** The condition of an `if` or the header of a `for` sits in the preceding block (its end is the body's `{`). A test that executes the preceding block has therefore "run" the condition line, which is correct for invalidation.
- **Gaps between blocks.** Lines can be inside a function body but in no block: the closing `}`, and in 1.27 blank or comment lines. An edit touching only such lines (e.g. adding a statement on a new line in a gap) must be attributed to the nearest enclosing function, not dropped. Rule: changed line inside a function body but not inside any recorded block → fall back to function scope (every test that ran any block of that function).

### Gaps
- No Go 1.26 tree was checked, so the 1.27 attribution of the comment/blank-line split is inferred from merge date plus the 1.24/1.27 source comparison.
- The generic-receiver naming collision is a reading of the source and has not been confirmed by running it.

## (b) Carrying block-level coverage across an edit

### Takeaway
No primary source describes a coverage service that remaps line-level coverage through a diff. Codecov's carryforward copies the last uploaded coverage per flag and documents nothing about line adjustment. The research technique for this is line-location tracking (ldiff, LHDiff), which is heuristic and language-independent. For todd's purpose (deciding whether a test ran a changed line), remapping is mostly unnecessary. Evaluate the diff against the **old** revision's line numbers, which are the ones the map was recorded in, and after the re-run replace the entries with fresh ones.

### Cited Findings
- **Codecov carryforward.** For a flag with no upload on the current commit, Codecov "reaches back to Commit 0 to carry forward the coverage for all files covered by the `unit` flag", and that coverage is "equivalent to Commit 0". The docs do not say whether line numbers are adjusted for intervening diffs. — [Codecov docs, Carryforward Flags](https://docs.codecov.com/docs/carryforward-flags). *(Unverified: whether Codecov shifts lines internally.)*
- **LHDiff.** Asaduzzaman, Roy, Schneider, Di Penta, "LHDiff: A language-independent hybrid approach for tracking source code lines", ICSM 2013, pp. 230–239, DOI 10.1109/ICSM.2013.34. It runs Unix diff, then maps the remaining lines with simhash of content and context plus heuristics. It detects changed and moved lines and line splits. The authors report it as "more effective than language-independent approaches and no worse than some language-dependent techniques". It builds on Canfora et al.'s ldiff (diff, then set- and sequence-based metrics). A Go implementation exists (github.com/smartbear/lhdiff, MIT). — [preprint](https://www.cs.usask.ca/~croy/papers/2013/LHDiffFullPaper-preprint.pdf), [tool paper](https://www.cs.usask.ca/~croy/papers/2013/LHDiffParvezToolICSM2013.pdf). The PDFs could not be text-extracted here; the summary comes from abstracts and search snippets, and accuracy figures and section numbers are not verified.
- **Newer work.** CodeMapper (arXiv 2511.05205, 2025) is a "Language-Agnostic Approach to Mapping Code Regions Across Commits". Only the title was seen. — [arXiv](https://arxiv.org/pdf/2511.05205)
- **What the identity data looks like.** Go coverage identity is (pkg meta hash, funcId, unit index) inside one build, with positions in `CoverableUnit`. The meta hash changes whenever the package changes, so counter files from an old build cannot be matched to a new build's metadata. — design 51430 "Coverage data file format"; defs.go.

### Inferences
- **Recommended mechanics, using data todd already has:**
  1. Store per test: `{file, fromLine, toLine}` in **old-revision** coordinates, plus the commit or content hash of each file at record time.
  2. On an edit, `git diff --unified=0 <recorded-rev>` gives old-side hunks `-a,b`. A test is affected iff some old-side changed range intersects one of its blocks. A pure insertion (`b=0`) sits *between* old lines a and a+1. Treat it as touching both neighbours, or better, the enclosing AST function (insertion into a gap; see (a)). This needs no remapping at all.
  3. After any re-run, replace that test's entries with fresh coverage. For tests *not* re-run, either keep old coordinates plus the old rev (and diff against that rev next time; the diffs accumulate), or shift the lines through the hunk offsets. A line shift is exact for lines outside hunks, because `--unified=0` hunks give the offset mapping directly. Lines inside hunks belong to tests that were re-run anyway.
- **Function-relative offsets.** Robust against edits *above* a function, which shift the whole function. They break when code moves inside the function. They also need a stable function key (`file` + receiver-qualified name). Cover's own names are unreliable for that: package-level literals are line-named and generic receivers lose their type name, so derive the key from todd's own AST walk (e.g. `go/types` object path). This buys little over the diff-offset shift in step 3. Its real value is for **moved code** (a function moved within or across files, or a file rename via `git diff -M`). A pure move with an unchanged function body (same body hash) can keep its coverage without re-running.
- **Renames.** A renamed function is itself an edit to its declaration line, which lies in no block (the signature is outside the body's blocks). Callers change too. Handle it as a declaration-level change: fall back to function or file scope, see (c).
- LHDiff-style fuzzy mapping risks false negatives, a safety problem for a guard. It should only be used, if ever, to *carry* coverage for tests that the exact rule already cleared, never to decide whether a test is affected.

### Gaps
- No primary source was found for any Go-specific tool that does incremental per-test coverage remapping.
- Codecov's internal line-shifting behaviour is undocumented.

## (c) Behaviour-relevant Go constructs outside any coverage block

### Takeaway
Only statements inside function bodies (FuncDecl and package-level FuncLit bodies) in non-test `GoFiles`/`CgoFiles` get counters. Everything below changes behaviour without ever appearing in a block, so an edit there must fall back to a coarser scope (file, package, importers, or everything).

### Cited Findings
- **Which files are instrumented.** `cmd/go` instruments `p.GoFiles` + `p.CgoFiles` only. — [cmd/go/internal/load/pkg.go L3579–3582](https://go.googlesource.com/go/+/refs/heads/master/src/cmd/go/internal/load/pkg.go). Test files are skipped (`if base.IsTestFile(file) { continue // Not covering this file. }`), and cgo files are instrumented on their `.cgo1.go` form. — [cmd/go/internal/work/exec.go L639–678](https://go.googlesource.com/go/+/refs/heads/master/src/cmd/go/internal/work/exec.go)
- **Only function bodies are instrumented.** `Visit` instruments `FuncDecl` bodies and FuncLit bodies; `GenDecl` (var/const/type/import) is never given counters. — cover.go `Visit` L306–474
- **Function bodies that are covered:**
  - `init()`: an ordinary `FuncDecl` with a body.
  - Package-level `var x = func(){…}` bodies: their own `FuncDesc`.
  - Generic functions: source-level instrumentation, so all instantiations share one set of counters. *(Inferred from source-to-source instrumentation, not tested.)*

Construct table. "Covered?" refers to the go1.24 source unless noted; most entries are inferred from the rules cited above.

| Construct | In a block? | Fallback scope |
|---|---|---|
| Package-level `var` initializer expressions (non-func-literal), e.g. `var re = regexp.MustCompile(...)`, `var x = f()` | No (GenDecl). Functions *called* by the initializer are covered, but the initializer itself is not. | Package (runs at init for every test binary of the package and its importers' tests) |
| `const`, iota blocks | No | Package plus reverse dependencies (constants are inlined at compile time) |
| `type` decls, struct fields, struct tags (`json:"x"`, read via reflect) | No | Package plus reverse dependencies |
| Method sets / interface satisfaction (adding or removing a method, pointer vs value receiver), embedded fields | Signature lines are outside blocks; dynamic dispatch can change which body runs | Package plus reverse dependencies |
| Function signatures (params, results, named results, defer/recover semantics outside the body start) | Signature line not in any block | Function → its callers' packages; simplest: package |
| `init()` bodies | Yes (blocks) | Block-level is fine, but every test of the package runs them, so effectively package |
| `//go:embed` + embedded files | The var decl is not in a block; the embedded file is not Go | Package (track embed patterns via `go list -json` `EmbedFiles`) |
| Build constraints `//go:build`, `_GOOS/_GOARCH` file suffixes | File-level; excluded files are not in `GoFiles`, so never instrumented | Package (the set of compiled files changes) |
| `//go:generate` | Not executed by `go test` | None for tests; the generated output is a normal file edit |
| Other `//go:` directives (`go:linkname`, `go:noinline`, `go:nosplit`) | No | Package (linkname: also the target package) |
| cgo preamble (C code in comments), `.c/.h` files | No; only the Go side of cgo files is instrumented | Package |
| Assembly `.s` files, bodyless Go func decls | No (`n.Body == nil` skipped) | Package |
| `_test.go` files (test helpers, TestMain) | Not instrumented | Tests in that package (helpers can be mapped via test-name AST, not coverage) |
| `go.mod`, `go.sum`, `go.work`, vendor, toolchain/`go` directive version | Not code | Everything (or the packages importing the changed module, via `go list -deps`) |
| testdata/ and files read at runtime, env vars, network, clock | Not code | Not visible to coverage at all; needs separate tracking (`go test` already records opened files and env for its test cache, see note) |

- **The `go test` cache already tracks these inputs.** The test result cache records the test binary plus the env vars and files the test consults: "The rule for a match in the cache is that the run involves the same test binary and the flags on the command line come entirely from a restricted set of 'cacheable' test flags… and that the files and environment variables consulted by the test have not changed." — `go help test` / [cmd/go docs "Test caching"](https://pkg.go.dev/cmd/go#hdr-Test_packages). *(Quoted from memory of the cmd/go docs; not re-fetched in this session. Verify the exact wording.)*

### Inferences
- **Practical rule for todd.** Use the AST to classify each changed old- or new-side line:
  - inside a `FuncDecl.Body` or `FuncLit.Body` → block test (with a function fallback for gap lines, see (a));
  - inside a `FuncDecl` but outside its body (doc comment excluded, signature included) → package;
  - any `GenDecl` → package;
  - imports → package;
  - file added, deleted or renamed, or a build-constraint line changed → package;
  - non-`.go` file under a package dir (`.s`, `.c`, embed targets, testdata) → package;
  - `go.mod`/`go.sum` → all.
  
  Pure comment changes outside bodies could be skipped, except for `//go:` directives and cgo preambles. Detect those via `ast.CommentGroup` position plus the `//go:` prefix; that prefix check is a syntactic rule from the Go spec, not tool-output parsing.
- **Callers outside the package.** Type, const and signature changes affect callers in other packages. Package scope must include the reverse dependencies within the module (`go list -deps -test -json` gives structured data). Otherwise a type change in package A that breaks or alters package B's tests is missed.
- **Generics.** A changed *type argument* at a call site lies in the caller's block, so it is covered. A changed type constraint in the generic's signature is outside blocks → package.

### Gaps
- No primary doc lists all of these constructs; the table is derived from the cover.go/cmd/go source rules above.
- The `go test` cache wording should be re-verified against the current `go help test`.

## (d) Non-determinism: per-test coverage that varies between runs

### Takeaway
Per-test coverage is not stable for tests that depend on scheduling, timing or randomness, and research on mutation testing and RTS treats that as a known threat. The documented mitigation is to rerun and take the union of coverage, or to flag such elements. For a guard, the safe direction is the union: a block seen in *any* run counts as run by the test.

### Cited Findings
- **Shi, Bell, Marinov, "Mitigating the Effects of Flaky Tests on Mutation Testing", ISSTA 2019.** "Traditional mutation testing assumes tests to exhibit deterministic behavior, in terms of their coverage and the outcome." Mutation scores varied by about 5 percentage points between repeated runs. Their modified PIT nearly eliminated "unknown" mutants across 30 projects. — [ISSTA 2019 listing](https://conf.researchr.org/details/issta-2019/issta-2019-Technical-Papers/9/Mitigating-the-Effects-of-Flaky-Tests-on-Mutation-Testing). The full text (par.nsf.gov/servlets/purl/10104340) could not be extracted, so the paper's coverage-variance numbers and mitigation details (rerunning to collect coverage multiple times) are unverified here.
- **Vysali, McIntosh, Adams, "Quantifying, Characterizing, and Mitigating Flakily Covered Program Elements", IEEE TSE 2020.** About 5% (Nova) and 10% (Neutron) of covered statements are flakily covered; Cinder is under 1%. Code characteristics (dispersion, ownership, activity) do not explain where they occur. The paper proposes GreedyFlake prioritisation. — [SWAG Waterloo](https://swag.uwaterloo.ca/publications/quantifying-characterizing-and-mitigating-flakily-covered-program-elements.html)
- **Flaky tests and coverage.** One study found that 80.3% of flaky tests had at least two distinct coverage behaviours. — [arXiv 2305.04735, "Debugging Flaky Tests using Spectrum-based Fault Localization"](https://arxiv.org/pdf/2305.04735). Taken from a search snippet; not verified in full text.
- **Go-specific nondeterminism.** Map iteration order is randomized, `select` chooses among ready cases pseudo-randomly, and goroutine scheduling is nondeterministic. The cover tool instruments each `CommClause` as its own block (cover.go L318–323), so a test can hit different select clauses on different runs. *(Map and select semantics are from the Go spec, not re-fetched.)*
- **Count modes.** `-covermode=set` vs `count`/`atomic`: atomic is needed for exact counts with concurrency. For set membership (what invalidation needs), races on counters can only lose increments, never turn a 0 into nonzero. *(Inference from counter semantics.)*

### Inferences
- **Store the union.** For each test, store the union of blocks over all observed runs and never shrink it from a single run without evidence. Optionally run new or changed tests N times at record time; the cost is linear in N.
- **Skipping is the dangerous case.** A block run in run 1 but not run 2 is a block whose edit *could* change the test. Dropping it causes a false skip. Including extra blocks only causes extra re-runs, which is safe.
- **Package-wide fallbacks.** Tests that spawn goroutines, use `t.Parallel`, or read `time`/`math/rand` are the likely sources. A conservative option is to mark tests whose coverage differed across runs as "unstable" and widen them to package scope.
- **What todd can observe.** Coverage that the test *process* reaches outside the test function's dynamic extent (background goroutines still running when the per-test counter snapshot is taken) is attributed to whichever test is active at snapshot time. This is a per-test attribution problem specific to collecting per-test coverage from one process.

### Gaps
- The full texts of Shi et al. 2019 and LHDiff could not be extracted (PDF text tools were not available), so exact section numbers and figures are missing.
- No primary source was found on how Ekstazi/STARTS-style RTS tools handle nondeterministic per-test dependencies; Ekstazi is not covered here.
