# Cache keys and invalidation in static analysis / incremental compilers, and AST fingerprints for a per-test coverage map

Scope: how Go tools (go build/vet, gopls, golangci-lint, staticcheck), salsa/rust-analyzer, rustc, TypeScript and RTS tools (pytest-testmon, Ekstazi) key their caches. The question is whether a per-function normalized-AST hash is a sound "this code changed" signal for todd's coverage map (test → {file, fromLine, toLine}).
Source code was read at `master`/`main` HEAD on 2026-10-23 unless noted. Line numbers are from that snapshot and will drift.

## Go build cache and go vet / unitchecker: action IDs, export data, facts

### Takeaway
The Go build cache keys each compile on the hashes of the package's own files plus the *export-data content ID* of each direct dependency. If an edit leaves a dependency's export data byte-identical, its importers get a cache hit and are not recompiled. `go vet` works the same way, but it keys on the hash of each dependency's `.vetx` file (export data plus analysis facts) instead of on export data.

### Cited Findings
- Build IDs have the form `actionID/contentID(export)/contentID(object)`. "the action ID, which is a hash of the inputs to the action … and their content IDs which are hashes of the action outputs. The content IDs are hashes of the export and object files in the case of gc package builds" — [cmd/go/internal/work/buildid.go, header comment (lines ~28–48)](https://github.com/golang/go/blob/master/src/cmd/go/internal/work/buildid.go)
- Using content IDs rather than input action IDs is deliberate: "we use the content IDs to compute the next action ID, and because the content IDs converge, so too do the action IDs" (reproducible builds) — [buildid.go header comment](https://github.com/golang/go/blob/master/src/cmd/go/internal/work/buildid.go)
- `buildActionID` hashes every input file by content (`fmt.Fprintf(h, "file %s %s\n", file, b.fileHash(...))`). For each dependency it hashes only the export ID: `fmt.Fprintf(h, "import %s %s\n", p1.ImportPath, buildExportID(a1.buildID))`. So a dependent's compile key depends on the dependency's export data, not on its object code — [cmd/go/internal/work/exec.go `buildActionID` (~lines 265–380)](https://github.com/golang/go/blob/master/src/cmd/go/internal/work/exec.go)
- The link step is keyed on the *object* content ID: "contentID(main.a object) only includes the hash of main.a's object files but not its export data" — [buildid.go comment ~line 84–87](https://github.com/golang/go/blob/master/src/cmd/go/internal/work/buildid.go). A body-only change therefore re-links but does not recompile importers, provided export data is unchanged.
- The vet action ID hashes the vet tool ID, `vetxonly`, the vet flags, the compile action ID of the package (`pkg %q` = `a.Deps[0].actionID`), and `vetout <importpath> <fileHash(dep .vetx)>` for each dependency. The result is stored as the `.vetx` file in the cache — [exec.go vet action (~lines 1698–1820)](https://github.com/golang/go/blob/master/src/cmd/go/internal/work/exec.go)
- unitchecker: the `VetxOutput` file holds "the export data and facts of this unit". Importers read "all direct imports' vetx files (for types and facts)". In `VetxOnly` mode only fact-producing analyzers run — [x/tools go/analysis/unitchecker/unitchecker.go (~lines 150–165, 264, 393, 441)](https://github.com/golang/tools/blob/master/go/analysis/unitchecker/unitchecker.go)

### Inferences
- Go's "early cutoff" works at package granularity, and the cutoff value is the export data. The cache never decides at function level. Function bodies only matter through the file hash of their own package.
- Unverified: gc export data includes source positions of exported objects and the bodies of inlinable functions. If so, an edit that shifts lines, or that changes a small inlinable function, changes export data and recompiles importers. gopls's own comments (next section) back the position part.

### Gaps
- I did not read the gc export-data writer (`cmd/compile/internal/noder` unified IR), so whether positions and inline bodies are in the export hash is unconfirmed from source.

## gopls: package keys, "precise pruning", analysis facts cache

### Takeaway
gopls keys type-checked packages on a hash of: package identity, Go version, import map, file identities, sizes and view settings, plus the keys of dependencies that are *reachable through a symbol reference graph*. Analysis results are keyed on the package key plus a "summary hash" (facts hash) of each dependency. Diagnostics are left out of that summary because they have no downstream effect. Everything is per package; nothing is per function. gopls's own comments admit that a body edit usually changes positions and so invalidates importers' types.

### Cited Findings
- Blog: "If you make a small change in one file, we have to recompile its package … If the change does not affect the import summary, we don't have to compile any other packages". Pruning carries on transitively: if direct importers' summaries are also unchanged, "the effect is still pruned and avoids recompiling indirect importers". v0.12 keeps "a simplified graph of symbol references in memory" to decide "whether a change in package c can possibly affect package a." Summaries are kept in a file-based cache that persists across processes — [go.dev/blog/gopls-scalability (2023)](https://go.dev/blog/gopls-scalability)
- Package key inputs (`localPackageKey`): `package: id name pkgPath`, `go <version>`, `import <impPath> <depID>`, the counts and `Identity()` of compiledGoFiles, goFiles and asmFiles, `sizes`, `relatedInformation`, `linkTarget`, `viewType`. The comment reads: "In principle, a key must be the hash of an unambiguous encoding of all the relevant data. If it's ambiguous, we risk collisions." — [gopls/internal/cache/check.go ~lines 1545–1585](https://github.com/golang/tools/blob/master/gopls/internal/cache/check.go)
- Invalidation states: parsed trees and the symbol reference graph are "invalidated by a change to any file in the package". Type information "is invalidated by any change to the package itself, or to any dependency that is transitively reachable through the SRG … what we sometimes refer to as 'precise pruning', or fine-grained invalidation". "if the cache key did not change, the pkgData field (if set) remains valid" — [check.go ~lines 836–870](https://github.com/golang/tools/blob/master/gopls/internal/cache/check.go)
- **Positions break body-edit cutoff**: "If I type in a function body of D, I will probably invalidate types in D that C uses, because positions change, and therefore the package key of C will change. But B probably doesn't reach any types in D, and therefore the package key of B will not change." — [check.go ~lines 1294–1302](https://github.com/golang/tools/blob/master/gopls/internal/cache/check.go)
- Analysis cache key (`analysisNode.cacheKey`): the analyzer names, `package: <ph.key>`, the count of metadata errors, and the `summaryHash()` of every dependency in PackageID order — [gopls/internal/cache/analysis.go ~lines 580–608](https://github.com/golang/tools/blob/master/gopls/internal/cache/analysis.go)
- `summaryHash` = pkgPath + `compiles` + for each action `error` or `facts <FactsHash>`. "We can safely omit summary.diagnostics from the key since they have no downstream effect." — [analysis.go ~lines 476–496](https://github.com/golang/tools/blob/master/gopls/internal/cache/analysis.go)

### Inferences
- gopls's two-level design maps directly onto todd. A local key (file contents) invalidates "local" derived data. A dependency key is a *summary of what dependents can observe* (export data, facts) and is the only thing propagated. For todd, the "observable summary" of a function could be its signature plus everything outside function bodies.
- The positions remark is the main lesson. Any key that contains absolute positions loses the cutoff on every edit above the item. todd's `{file, fromLine, toLine}` blocks have exactly this problem.

### Gaps
- I did not trace where gopls hashes export data (the `depKeys` / reachability path) in detail.

## golangci-lint and staticcheck caches

### Takeaway
Both copy the Go build cache design: action IDs over package file content hashes plus dependency hashes plus config. Granularity is the package. Neither works at function or AST level.

### Cited Findings
- golangci-lint `computePkgHash`: "The hash is based on all Go files that make up the package, as well as the hashes of imported packages." It writes `pkgpath`, then `file <f> <hash>` per file. It produces three modes: `HashModeNeedOnlySelf`, `HashModeNeedDirectDeps`, `HashModeNeedAllDeps` (deps recurse with `import <path> <depHash>`). The cache action ID = `pkgpath` + `pkghash` for the analyzer's needed mode — [golangci-lint internal/cache/cache.go ~lines 22–27, 113–217](https://github.com/golangci/golangci-lint/blob/main/internal/cache/cache.go)
- staticcheck: "content-addressable cache that is designed after Go's own cache". The action hash = `cfg %#v` (with Checks nil), `pkg %x` (`Package.Hash`), the analyzer names, the Go version, `GODEBUG`, and `vetout <dep> <hash of dep.vetx>` per dependency. It does not hash its own version; per the comment, it relies on the binary hash instead — [dominikh/go-tools lintcmd/runner/runner.go ~lines 62, 522–562](https://github.com/dominikh/go-tools/blob/master/lintcmd/runner/runner.go)

### Inferences
- golangci-lint hashes all dependencies by *file content* (not export data), so there is no early cutoff: any upstream file edit invalidates downstream lint results. That is coarse but obviously sound. staticcheck cuts off at the dependency's `.vetx` (facts + export data), like `go vet`.

### Gaps
- I did not check how golangci-lint maps each linter to a HashMode.

## salsa / rust-analyzer: red-green, backdating, firewall (ItemTree), durability

### Takeaway
salsa records the revision at which each input last changed and the dependencies of each derived query. It re-executes a query only when an input may have changed, and "backdates" when the new result equals the old one (early cutoff). rust-analyzer adds a firewall: `ItemTree`, a per-file summary that ignores function bodies, so "typing inside a function's body never invalidates global derived data". Spans are stored relative to the enclosing item.

### Cited Findings
- "For each input, we also track the revision in which it was last changed" and, for tracked functions, "what other tracked functions it depends on, and the revisions when their value last changed". On re-execution: "If it's the same as last time, we can backdate the result … even though the inputs changed, the output didn't." — [salsa book, "The red-green algorithm"](https://salsa-rs.github.io/salsa/reference/algorithm.html)
- Durability: each durability level tracks the last revision in which an input of that level changed. A function depending only on high-durability inputs can be validated without walking its edges — [salsa book, algorithm page](https://salsa-rs.github.io/salsa/reference/algorithm.html)
- "`ItemTree` condenses a single `SyntaxTree` into a 'summary' data structure, which is stable over modifications to function bodies." "The core invariant we maintain is 'typing inside a function's body never invalidates global derived data' … if you change the body of `foo`, all facts about `bar` should remain intact." "A span is effectively a text range relative to some item in a file" — [rust-analyzer architecture.md](https://rust-analyzer.github.io/book/contributing/architecture.html)

### Inferences
- rust-analyzer's design is the closest model for todd: a per-file "item summary" without bodies (signature-level), plus per-item body queries, with positions relative to the item. A body edit then touches only that item, and an edit outside bodies changes the summary.

### Gaps
- I did not fetch the rust-analyzer `AstId` / `AstIdMap` source, which is how items get IDs that survive edits. The relative-span quote is the only primary evidence here.

## rustc incremental compilation

### Takeaway
rustc stores a dependency graph of queries with a 128-bit stable-hash fingerprint for each result. "try-mark-green" reuses results when inputs are proven unchanged. Re-executed results that produce the same fingerprint stop propagation. Projection queries act as firewalls. Stable `DefPath`s and owner-relative `LocalId`s keep identity across edits. The guide says plainly that span information is "very volatile".

### Cited Findings
- A node is green "if we were able to prove that its cached result is still valid". After re-evaluating, "we can check if a result has *actually* changed" — [rustc-dev-guide, Incremental compilation in detail](https://rustc-dev-guide.rust-lang.org/queries/incremental-compilation-in-detail.html)
- "Each time a new query result is computed, the query engine will compute a 128 bit hash value of the result", hashed "in a stable way" so that sessions can be compared. "There is a small possibility of hash collisions". "Computing fingerprints is quite costly" — [same page, "StableHash and Fingerprints", "Shortcomings"](https://rustc-dev-guide.rust-lang.org/queries/incremental-compilation-in-detail.html)
- "projection queries allow for building change propagation 'firewalls'". `no_hash` queries are always re-executed by their dependents — [same page, "The projection query pattern", "Query modifiers"](https://rustc-dev-guide.rust-lang.org/queries/incremental-compilation-in-detail.html)
- "A `DefPath` is 'stable' across changes made to the source code while a `DefId` isn't." "If the owner is moved around, the `LocalId`s within it are still the same." "'span' information is very volatile" — [same page, "A Question Of Stability"](https://rustc-dev-guide.rust-lang.org/queries/incremental-compilation-in-detail.html)

### Inferences
- For todd, the equivalent of a `DefPath` is `pkgpath.Recv.Func`. The equivalent of owner-relative ids is block offsets relative to the function start. That is what keeps keys stable when lines shift.

### Gaps
- The page does not say how rustc hashes spans (for example, whether HIR hashing includes spans relative to the owner). I did not verify the details.

## TypeScript `.tsbuildinfo` and Kotlin ABI incremental compilation

### Takeaway
TypeScript stores a `version` and a `signature` per file. The signature is a hash of the emitted `.d.ts` (or the file version as a fallback). Importers count as affected only if the "shape" signature changed. I could not fetch a primary source for Kotlin.

### Cited Findings
- `FileInfo { version; signature; affectsGlobalScope; impliedFormat }`, described as "Information about the source file: Its version and optional signature from last emit" — [TypeScript release-5.8 src/compiler/builderState.ts ~lines 100–110](https://github.com/microsoft/TypeScript/blob/release-5.8/src/compiler/builderState.ts)
- `updateShapeSignature` "Returns if the shape of the signature has changed since last emit". It runs `computeDtsSignature` (a hash of the declaration output), falls back to `sourceFile.version` ("Default is to use file version as signature"), and returns `latestSignature !== prevSignature` — [builderState.ts ~lines 428–460](https://github.com/microsoft/TypeScript/blob/release-5.8/src/compiler/builderState.ts)
- `useFileVersionAsSignature` "helps in delaying the calculation of the d.ts hash" — [builderState.ts ~line 74](https://github.com/microsoft/TypeScript/blob/release-5.8/src/compiler/builderState.ts)

### Inferences
- TS, Go export data, Kotlin ABI and rust-analyzer ItemTree all use the same pattern: split each unit into an "interface" hash and an "implementation" hash, and propagate only interface changes. For a coverage map the analogous split is the hash of the non-body declarations (types, consts, vars, signatures) versus the per-function body hash.

### Gaps
- Kotlin/Gradle ABI snapshots: the JetBrains blog returned 403 and I fetched no other primary source, so no Kotlin claims are made here. The `main` branch path of builderState.ts returned 404; TS `main` is presumably restructured (perhaps the Go port), but I did not verify that.

## AST fingerprints for test selection: pytest-testmon, Ekstazi; soundness

### Takeaway
pytest-testmon does almost exactly what todd is considering, verified from source. It parses the Python AST and emits one block per function body, plus a module-level block in which every function body is replaced by the placeholder `transformed_into_block`. Each block is the CRC32 of an `ast.dump`-like string without attributes, so comments, whitespace and line numbers are ignored. A test's fingerprint is the set of checksums of the blocks it executed. Ekstazi works at class-file level and strips debug info before hashing (its "smart checksum"). The "module skeleton" block is what makes the scheme sound for changes outside function bodies.

### Cited Findings
- testmon `dump_and_block`: "return a representation of python source code where all of the bodies of functions are replaced with 'transformed_into_block' string. The rest of the syntax tree is represented in the same way as in ast.dump(tree, annotate_fields=False) … the bodies of functions … are transformed into Block() objects". Block bodies are taken for `FunctionDef`, `AsyncFunctionDef` and `Module` `body` fields — [pytest-testmon testmon/process_code.py ~lines 134–189](https://github.com/tarpas/pytest-testmon/blob/main/testmon/process_code.py)
- The serialization walks `ast.iter_fields` (fields only, not `lineno`/`col_offset` attributes). A block's `code` is `str(self.counter) + ":" + ...`, and the checksum is `zlib.crc32(block.encode("UTF-8"))` — [process_code.py lines ~34–39, 60–70, 145–186](https://github.com/tarpas/pytest-testmon/blob/main/testmon/process_code.py)
- Files that do not parse yield no blocks ("no tests depending on this file will ever get executed"). Non-`.py` files become one whole-file block — [process_code.py ~lines 195–210](https://github.com/tarpas/pytest-testmon/blob/main/testmon/process_code.py)
- File-level pre-checks run `mtime`, then `fsha` (SHA-1 of the file), then the fingerprint (block checksums) — [testmon/testmon_core.py ~lines 71–130](https://github.com/tarpas/pytest-testmon/blob/main/testmon/testmon_core.py)
- testmon on its own design: "There is no heuristics involved." "unexecuted line of code doesn't influence the outcome of execution of the surrounding code". "The limits and reliability of this method are pretty much the same as limits of coverage.py" — [testmon.org, Determining affected tests](https://testmon.org/blog/determining-affected-tests/)
- Ekstazi hashing: in `Hasher`, "Remove debug info from classfiles. bytes = BytecodeCleaner.removeDebugInfo(bytes);" (debug info includes line-number tables, so line shifts do not count as changes) — [gliga/ekstazi org.ekstazi.core/.../hash/Hasher.java ~line 218](https://github.com/gliga/ekstazi/blob/master/org.ekstazi.core/src/main/java/org/ekstazi/hash/Hasher.java). Paper: [Gligoric, Eloussi, Marinov, "Practical Regression Test Selection with Dynamic File Dependencies", ISSTA 2015](https://users.ece.utexas.edu/~gligoric/papers/GligoricETAL15Ekstazi.pdf) (linked from the Ekstazi README; I did not read the PDF).

### Inferences
- testmon's counter prefix puts the block's ordinal into its checksum. Inserting a function before others therefore changes the checksums of all later blocks, which over-invalidates (safe, but imprecise). Keying by qualified name instead of ordinal avoids this.
- **Where a pure per-function body hash is unsound** (each of these changes behaviour without changing any executed body). The module/package-skeleton block covers them only if every test that touches the file or package depends on that block:
  - package-level `const`/`var` values and initializer expressions (a body references `maxRetries`; its value changes outside the body);
  - type declarations: struct fields, tags (reflection/JSON), embedded types, method sets. Adding a method can make a type satisfy an interface and change dynamic dispatch or type switches;
  - `init()` functions and package-var initialization order (several `init` per file and package; ordering depends on file order and dependencies);
  - *new* functions that no test has executed yet (a new method that wins an interface or embedding promotion; a new `init`);
  - deleted or renamed functions;
  - build constraints, `//go:embed` patterns and embedded files, `//go:linkname`, `//go:generate` output, cgo preambles. Some of these live in comments, so a "comments ignored" normalization must keep directives;
  - non-Go inputs (testdata files, fixtures, go.mod/go.sum, environment).
  - cross-package effects: a test in package A that runs code in package B depends on B's package-level declarations too.
- Hash collisions (CRC32 in testmon) are an accepted risk; rustc uses 128 bits for this reason. A Go tool should use SHA-256 (the Go caches use `cache.NewHash`/SHA-256).

### Gaps
- I did not read testmon's `create_fingerprint`/`match_fingerprint` bodies, so whether the module block is always included in each test's fingerprint is inferred, not verified. It is implied by every test executing the module-level lines at import.
- I did not read an RTS paper on AST-diff based selection beyond Ekstazi, and I have no primary source on Unison's content-addressed definitions.

## Go-specific: can go/ast + go/types give per-function keys that coverage blocks map onto?

### Takeaway
Yes, mechanically. Every `go test -cover` block has a file and a start/end line.column, and each block can be mapped to its enclosing `*ast.FuncDecl` (or `FuncLit` in a package-level `var`) through the `token.FileSet`. The function then gets a stable key such as `importpath + recvTypeName + funcName` (with an ordinal for `init` and `_`), and the block offsets can be stored relative to the function start. Soundness depends on adding a per-file or per-package "skeleton" hash (everything outside function bodies, directives kept) that every covering test depends on. This is the testmon / rust-analyzer ItemTree pattern.

### Cited Findings
- The prior art for each part is cited above: owner-relative ids ([rustc-dev-guide](https://rustc-dev-guide.rust-lang.org/queries/incremental-compilation-in-detail.html)), item-relative spans and body-insensitive item summaries ([rust-analyzer architecture](https://rust-analyzer.github.io/book/contributing/architecture.html)), body-replaced module block plus per-function blocks ([testmon process_code.py](https://github.com/tarpas/pytest-testmon/blob/main/testmon/process_code.py)), and the warning that positions in keys defeat cutoff ([gopls check.go](https://github.com/golang/tools/blob/master/gopls/internal/cache/check.go)).

### Inferences (from Go API knowledge; not fetched this session, so unverified)
- The `go tool cover` profile format is `file:startLine.startCol,endLine.endCol numStmts count` ([golang.org/x/tools/cover](https://pkg.go.dev/golang.org/x/tools/cover)). Blocks are emitted for statements inside function bodies, including function literals.
- `go/ast`: `FuncDecl{Recv, Name, Type, Body}`. The receiver type name comes from `Recv.List[0].Type`, after stripping `*`, `IndexExpr`/`IndexListExpr` for generics. `fset.Position(fd.Body.Lbrace)` gives the start line used as the relative origin ([pkg.go.dev/go/ast](https://pkg.go.dev/go/ast)).
- Body hash without positions or comments: walk `fd.Body` and write node kinds, identifiers, operators and literal values, never `token.Pos`. Go's equivalent of testmon's `ast.dump` without attributes. Because todd's codebases are gofmt'd, a cheaper approximation is to hash `go/printer` output of the body with comments dropped. That approach still depends on the printer's layout, whereas the AST walk does not.
- `go/types` helps only to resolve what a body references. The full body hash already catches identifier changes inside the body. Signatures are probably better kept in the skeleton hash.
- A hybrid design: (a) the file's SHA-256 is unchanged ⇒ nothing to do (fast path, like testmon's mtime/fsha); (b) skeleton hash changed ⇒ invalidate every test that covered any block in that file (or package); (c) otherwise invalidate only the tests whose covered blocks lie in functions whose body hash changed, and re-anchor the other functions' blocks by their new start line. New or deleted functions change the skeleton (signatures are part of it), so they fall into (b).

### Gaps
- No primary source was found for an existing Go tool doing per-function coverage-keyed test selection.
- Edge cases not checked against the cover tool source: whether `cover` instruments `FuncLit`s in package-level `var` initializers, and what happens to blocks inside generated or `//line`-directive files.
