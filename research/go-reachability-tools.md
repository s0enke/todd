# Reachability tools for the no-op decision

todd allows an edit without running tests when the edit can't change what any test does. Today a growing, hand-made allow-list decides that: Q85, Q58, Q112, #1053, the interface flip of Q113/#1054, #1055's planned reach rule, covcache's `Fallback`, and standing lines. The maintainer asks whether existing tooling answers the general question generically, deterministically and soundly: "is the code this edit adds or changes reachable from any test (or from a given test)?", counting interface dispatch, reflection, init, package vars, `go:linkname` and templates.

**Short answer:**
- **No tool answers the general question soundly.** Every static call-graph tool in x/tools says in its own doc that it is unsound for reflection, `unsafe` or `go:linkname`. RTA keeps every exported method of every type that reaches an interface, so it calls `Planned` live (§3, §4). The one Go tool that selects tests by call graph documents missed tests through reflection (§9).
- **The toolchain has a sound "nothing changed" oracle, but it rarely fires.** cmd/go reuses a cached test result when the linked test binary is byte-identical, whatever changed in the source (§8). Measured with `go test -c -trimpath` and `go tool buildid`:
  - Same binary: a comment, an unused helper, or an unused production function (exported or not) **appended at the end of a file**. On todd's `internal/mutation` an appended helper kept the content ID, and the build took 1.6 s warm.
  - Changed binary: the same edits **mid-file** (line shifts reach the binary's line tables, which code can read), a **new file** with an unused function, and any method on an old type, even an unused unexported one.
  - The oracle fails closed and works per package. It is a backstop, not a replacement for Q112.
- **The #1054 flip analysis has a false allow that is not an accepted gap: reflection by index outside the edited package.** testify's `suite.Run` finds test methods through `reflect.Type.Method(i)`. A new failing `func (s *S) TestB()` gets `noflip` from todd's shipped `flip/main.go`. #1054's decision counts as unknown only "reflection by method name or `text/template`/`html/template`" in the test package. The demo also shows a plain `reflect.TypeOf(x).NumMethod()` case (§2). The linker sees the testify case: it marks `suite.Run` `<ReflectMethod>` and keeps the method (§6).
- **The linker's dead-code pass is the toolchain's own answer to "may this method be called?".** It handles interface calls (anonymous interfaces too), reflection by name or by index, and linkname. But a method the linker drops can still change a test: a type assertion with no call (`_, ok := x.(interface{ Hook() })`) changes `ok` and keeps no symbol. Inlining after devirtualization also hides a method that does run, unless the build uses `-l` (§2, §6).
- **Stdlib-only type checking works and is cheap, but `importer.ForCompiler(fset, "source", nil)` is the wrong tool.** The source importer skips function bodies (`IgnoreFuncBodies: true`), so it can't see `errors.Is`'s interface. A spike lists packages with `go list -deps -test -compiled -json` and type-checks every one with bodies. That took 0.8 s for `internal/mutation`'s test binary (151 packages) and 1.3 s for all of todd's (234), at about 300 MB. As `go run` in the tree it took 1.0 s warm and 8.7 s with a cold build cache. Against the name rule it gained no precision on todd: 294 of 303 test-type methods flip under both rules (§5).
- **gopls doesn't help.** Its implementation index "does not index anonymous interface types, even outside function bodies" (§7).
- **The linker's view works on todd's motivating case.** None of todd's 30 test binaries has a `<ReflectMethod>` function. An unused exported method appended to the `resolving` fake in `internal/mutation` is not in the `-l` test binary (§6). So the linker check would still let #400 step 2 through, while catching the testify case.
- **Recommendation:**
  - Make the flip type-based (#1050 story 12).
  - Close its reflection hole with the linker's view: whether the method's symbol is in a `-l` build.
  - Keep naming-based reach for #1055 and #1056.
  - Keep rule B of `export-data-change-rule.md` for `Fallback`.
  - The binary-identity gate is optional: sound, but it fires only on appends at the end of a file (§11).

**Versions.** Go source links point to tag `go1.27.3`, x/tools to `v0.53.0` (commit `611c7a4`), gopls to `gopls/v0.24.0`. Everything ran with go1.27.3, fetched from the module proxy as `golang.org/toolchain@v0.0.1-go1.27.3.<os>-<arch>`. It ran on the host with `CGO_ENABLED=0`, not in Docker, because `docker run` was not permitted in this session. Go 1.25 (todd's `go` line) was not measured. todd's rules are cited at `origin/main` `261c0fd`. The branch checked out locally lacks Q110 to Q113 and the flip source.

## 1. What todd decides today

| Rule | What it allows or widens | Source at `261c0fd` |
|---|---|---|
| Q85 `code-unchanged` | Same shape (comments aside) → allow, no run | `docs/decisions.md` row Q85 |
| Q58 | A new test that passes at once is allowed (`test-added` or `test-redundant`) | row Q58 |
| Q95 only-adds | A test file that only adds reruns only new and changed tests. A method on an old type keeps the package whole | row Q95 |
| Q112 `unused-addition` | Added helper, type or const that no test in the dir names → allow, no run | row Q112 |
| #1053 | A method on an old type (or via an alias) is a changed decl | `internal/lang/golang/onlyadds.go` L100-L103 |
| Q113 / #1054 flip | A method-only edit is folded into Q112 when no added name appears in any interface literal of `go list -deps -test`, and the edited package's test files neither call `MethodByName` nor import a template package | `internal/lang/golang/flip/main.go` L98-L180 |
| Q110 / #1055 | A test id hashes the test code it reaches by `Uses`. Methods go into every id today; #1055 narrows that to the tests that reach the receiver | row Q110 |
| `Fallback` | A change outside functions, a new implicit function, or a gone file reruns every importer's tests | `internal/covcache/covcache.go` L458-L472 |

The flip analyzer reads interface names from each listed package's `GoFiles` and `CgoFiles` (L98-L113). For a test variant (`p [p.test]`) `GoFiles` also holds the test files: 54 = 6 + 48 for `internal/mutation`. It looks for dynamic calls **only in the edited package's own test files** (L115-L132): a `MethodByName` selector, or an import of `text/template` or `html/template` (L160-L180). todd runs it as `go run ./.todd-flip/main.go` in the shadow (`internal/lang/golang/flip.go` L22-L23).

## 2. Demo: eight method edits, four oracles

A scratch module `demo`. Package `p` has a named interface `Planner` that `Run` calls. `HasHook` asserts `interface{ Hook() }` and never calls it. `Count` returns `reflect.TypeOf(x).NumMethod()`. `p_test.go` has a fake with one method, `Name`, and four tests on it: `TestRun`, `TestHook`, `TestCount`, and `TestStr` (`fmt.Sprint`). Package `s` has a testify suite `S` with `TestA`. Each row but the last appends one method to the old type, at the end of the test file; the last row is the non-method appends for comparison. The columns:
- the test result;
- todd's `flip/main.go` at `261c0fd`, built as is;
- whether the method's symbol is in the test binary (`go tool nm`), default build and with `-gcflags=all=-l`;
- whether the Go test cache hits (§8).

| Edit | Tests | flip (todd) | symbol kept / with `-l` | cache hit |
|---|---|---|---|---|
| `Planned() int` (no interface has it) | **`TestCount` fails** | **noflip** | 0 / 0 | no (binary changed) |
| `planned() int` (unexported) | pass | noflip | 0 / 0 | no (binary changed) |
| `Plan() int` (`Planner`, called) | `TestRun`, `TestCount` fail | flip | **0** / 2 | – |
| `Hook()` (anonymous, asserted, never called) | `TestHook`, `TestCount` fail | flip | **0 / 0** | – |
| `String() string` (`fmt.Stringer`) | `TestStr`, `TestCount` fail | flip | 2 / 2 | – |
| `Error() string` (predeclared `error`) | `TestStr`, `TestCount` fail | flip | 2 / 2 | – |
| suite `TestB()` that fails | **`TestSuite/TestB` fails** | **noflip** | 1 / 1 | – |
| suite `Helper2() int` (unused) | pass | noflip | 1 / 1 | – |
| (test file) unused helper, const, type, comment at end | pass | – | – | **yes** |

What the rows show:
- **todd's flip falsely says noflip twice.** The testify case is realistic. `suite.Run` loops `methodFinder.NumMethod()` and `Method(i)` and runs every method whose name starts with `Test` ([testify suite.go L155-L158 @ v1.12.1](https://github.com/stretchr/testify/blob/v1.12.1/suite/suite.go#L155-L158)). That reflection sits in testify, not in the edited test file, so `editedDynamic` never sees it. The `NumMethod` row is contrived, but it shows that reflection on a method set needs no method name at all. Both false allows are the flip binary's verdicts. That `todd check` then allows `unused-addition` is an inference from Q113's wiring; `todd check` was not run.
- **The linker keeps a method only when it may be called.** `Hook` is never kept: the assertion succeeds and `ok` changes without the method's code. `Plan` was devirtualized and inlined (`-m=2`: "devirtualizing p.Plan to fake", "inlining call to fake.Plan"). Its body ran, yet its symbol was gone, until `-l` turned inlining off.
- **The linker sees reflection anywhere in the binary.** Both suite methods are kept, because testify's `Method(i)` marks the binary (§6).

## 3. cmd/deadcode (RTA from the test mains)

**What it reports.** Functions not reachable from any `main` package's `init` and `main` ([doc.go L10-L13](https://github.com/golang/tools/blob/v0.53.0/cmd/deadcode/doc.go#L10-L13); roots at [deadcode.go L163-L166](https://github.com/golang/tools/blob/v0.53.0/cmd/deadcode/deadcode.go#L163-L166)). `-test` adds the test executables ([doc.go L20-L25](https://github.com/golang/tools/blob/v0.53.0/cmd/deadcode/doc.go#L20-L25)). It reports functions only: no types, vars or consts. A function live in any test variant counts as live everywhere ([deadcode.go L224-L240](https://github.com/golang/tools/blob/v0.53.0/cmd/deadcode/deadcode.go#L224-L240)). So the answer is per module, not per binary or per test.

**Soundness, in its own words.** "The analysis can soundly analyze dynamic calls though func values, interface methods, and reflection. However, it does not currently understand the aliasing created by //go:linkname directives" ([doc.go L35-L40](https://github.com/golang/tools/blob/v0.53.0/cmd/deadcode/doc.go#L35-L40)). It is "valid only for a single GOOS/GOARCH/-tags configuration" ([L59-L61](https://github.com/golang/tools/blob/v0.53.0/cmd/deadcode/doc.go#L59-L61)). It builds SSA with `InstantiateGenerics` ([deadcode.go L157](https://github.com/golang/tools/blob/v0.53.0/cmd/deadcode/deadcode.go#L157)).

**How it is sound for reflection: by giving up on exported methods.** RTA marks "all exported methods of any runtime type" reachable, "since they may be called via reflection" ([rta.go L30-L32](https://github.com/golang/tools/blob/v0.53.0/go/callgraph/rta/rta.go#L30-L32), code at [L437-L450](https://github.com/golang/tools/blob/v0.53.0/go/callgraph/rta/rta.go#L437-L450)). A runtime type is any type converted to an interface. Test fakes almost always are. So:
- On the demo it reported only the unexported `fake.planned` as dead. `Planned`, `Hook` and `Helper2` all came out live.
- For #1054's case (an exported method on a fake) it always answers "live". It can't replace the flip.
- Its call graph has no reflection edges at all: "It does not include edges for calls made via reflection" ([rta.go L53-L56](https://github.com/golang/tools/blob/v0.53.0/go/callgraph/rta/rta.go#L53-L56)). `-whylive` says so when a function is reachable only that way ([deadcode.go L280-L282](https://github.com/golang/tools/blob/v0.53.0/cmd/deadcode/deadcode.go#L280-L282)).

**On todd.** `deadcode -test ./...` took 2.55 s wall (5.5 s CPU) and reported **no** dead function. A planted unexported `plantedDead` in `internal/mutation` was reported, so the analysis did run.

**Under todd's constraints.** It needs x/tools, and x/tools v0.53.0's `go.mod` says `go 1.26.0` ([go.mod L3](https://github.com/golang/tools/blob/v0.53.0/go.mod#L3)). A pinned build can be baked into the image. Or it can run as `go run golang.org/x/tools/cmd/deadcode@v0.53.0`: with a version suffix, `go run` builds "ignoring the go.mod file in the current directory" ([run.go L31-L34](https://github.com/golang/go/blob/go1.27.3/src/cmd/go/internal/run/run.go#L31-L34)). That needs the module cache or the proxy, and a toolchain at 1.26 or later. Under a 1.25 toolchain this is an inference: `GOTOOLCHAIN` would have to switch, which means a download.

**Cost of being wrong.** For methods it fails closed, because it over-approximates. Through linkname it fails toward "dead" (doc L37-L40), so a no-op rule built on it would fail open there.

## 4. x/tools go/callgraph and go/ssa

| Algorithm | Claim in its doc | Run on `internal/mutation` (`callgraph -test`) | `./...` |
|---|---|---|---|
| static | "only static call edges" ([static.go L5-L6](https://github.com/golang/tools/blob/v0.53.0/go/callgraph/static/static.go#L5-L6)): unsound for any dynamic call | 1.4 s, 33,562 edges | – |
| cha | Assumes "all functions are address-taken and all concrete types are put into interfaces", so "sound to run on partial programs" ([cha.go L20-L22](https://github.com/golang/tools/blob/v0.53.0/go/callgraph/cha/cha.go#L20-L22)) | 2.2 s, 106,946 | – |
| rta | As §3; reflection is covered only by keeping exported methods and address-taken funcs ([rta.go L190-L215](https://github.com/golang/tools/blob/v0.53.0/go/callgraph/rta/rta.go#L190-L215)) | 1.8 s, 46,712 | 16.4 s |
| vta | "sound, modulo use of reflection and unsafe, if the initial call graph is sound"; "experimental phase" ([vta.go L11-L12, L73-L75](https://github.com/golang/tools/blob/v0.53.0/go/callgraph/vta/vta.go#L73-L75)) | 2.2 s, 43,692 | 4.4 s |

- The package defines SOUND as "overapproximates the dynamic calling behaviors of the program in all possible executions" ([callgraph.go L21-L24](https://github.com/golang/tools/blob/v0.53.0/go/callgraph/callgraph.go#L21-L24)).
- In SSA, a function with no body (assembly, a linkname stub) is "an external function" with `Blocks == nil` ([ssa.go L276-L279](https://github.com/golang/tools/blob/v0.53.0/go/ssa/ssa.go#L276-L279)). No graph edges leave it. None of the four algorithms follows linkname.
- `callgraph -algo=rta ./...` (16.4 s) is slower than deadcode (2.5 s), though both run RTA. `cmd/callgraph` asks RTA to build the call graph ([main.go L248](https://github.com/golang/tools/blob/v0.53.0/cmd/callgraph/main.go#L248)) and prints 114,814 edges; deadcode passes `false` unless `-whylive` ([deadcode.go L222](https://github.com/golang/tools/blob/v0.53.0/cmd/deadcode/deadcode.go#L222)). That this explains the gap is an inference; it was not profiled.
- Timings are wall time on the 4-core host with load around 1-2.

**What a call graph could replace.** Per-test roots would answer #1055's and #1056's "which tests reach this", including dispatch through production code. No x/tools command takes per-test roots; it would be a todd program on x/tools. **Gaps:** reflection (VTA's own caveat; RTA's exported-method rule turns into imprecision), linkname, assembly, assertion-only interface checks, build tags. Interface satisfaction is not a call, so a graph has no edge for the `Hook` case. **Running it:** not stdlib, so a pinned tool in the image or `go run pkg@version` (§3). **Wrong:** fails open on reflection, linkname and assertions.

## 5. Stdlib go/types over the whole test binary

**The source importer is not enough.** `go/importer.ForCompiler(fset, "source", nil)` uses `go/internal/srcimporter`. It finds packages through `build.Context.Import` ([srcimporter.go L71](https://github.com/golang/go/blob/go1.27.3/src/go/internal/srcimporter/srcimporter.go#L71)) and type-checks them with `IgnoreFuncBodies: true` ([L120](https://github.com/golang/go/blob/go1.27.3/src/go/internal/srcimporter/srcimporter.go#L120)). So the interfaces inside a dependency's function bodies (`errors.Is`, `errors.As`) are never typed. It also knows no test variants and no `ImportMap`, its cgo support shells out to `go tool cgo` ([L130-L139](https://github.com/golang/go/blob/go1.27.3/src/go/internal/srcimporter/srcimporter.go#L130-L139)), and the importer can't take a lookup function ([importer.go L68-L71](https://github.com/golang/go/blob/go1.27.3/src/go/importer/importer.go#L68-L71)). Export data (the "gc" importer) drops function-local interfaces too. That was #1054's reason for name matching.

**What works: list, then check every package with bodies.** Spike `typeflip`, about 250 lines of stdlib Go (kept in the scratch dir):
1. `go list -e -deps -test -compiled -json <patterns>`. Dependencies come before dependents. Test variants carry their test files in `GoFiles` and `CompiledGoFiles`, and `ImportMap` maps each import to its variant.
2. Parse and `types.Config.Check` each package in that order, with bodies. The importer returns the already-checked package by `ImportMap`. The generated testmain is skipped: `CompiledGoFiles` is empty, the file is not on disk.
3. Collect every interface with methods: the `Underlying()` of every type expression in `Info.Types`. That covers named interfaces, anonymous ones in function bodies, and instances such as `Getter[int]`.
4. A test type's method `m` flips if some interface of its binary has a method named `m` and `T` or `*T` implements it (`types.Implements`).

**Two traps the spike hit:**
- **The predeclared `error`** has no source literal in any package. The first version missed `brokenError.Error` (`internal/runner/copyfs_test.go` L12-L14) for that reason. Taking `Underlying()` of every type expression fixed it, because the code writes `error` as a type. A real implementation should add `types.Universe.Lookup("error")` explicitly. todd's name rule caught `Error` on the demo only because some package of the binary declares an interface literal with an `Error` method. It does not check for that.
- **Generic interfaces** are only matched after instantiation. Taking `Underlying()` of each type expression does that. A literal-only scan tests the generic, uninstantiated form.

**The rule must not be "newly satisfies".** A new `T.M` can shadow a method promoted from an embedded field, and it is promoted itself into every struct that embeds `T`. A before/after diff of satisfaction would miss the shadowing case: `T` satisfied the interface before too, but the call now runs other code. The sound wording: "T, `*T`, or a type that embeds T, implements an interface that has a method named m". This is reasoned, not run.

**Measured cost** (host, warm build cache, go1.27.3):

| Scope | Packages checked | Files | Check time | Heap total / sys | Interface expressions |
|---|---|---|---|---|---|
| `./internal/mutation` | 151 | 994 | 0.77 s | 295 / 195 MB | – |
| `./...` (30 packages, 919 top-level Test/Example/Fuzz functions) | 234 | 1,832 | 1.28 s | 475 / 281 MB | 116,014 over 30 binaries |
| as `go run -trimpath ./.todd-typeflip/main.go ./internal/mutation` | | | 0.99 s warm, 8.7 s cold build cache | | |
| todd's `flip` the same way | | | 0.60 s warm | | |

The task says about 2,300 test units. The 919 here are top-level functions found by `^func (Test|Example|Fuzz)` in `_test.go` files. Subtests and data sets are what make up the difference; that was not checked against todd's map.

**Precision against the name rule, on todd.** For each method declared on a named test type, per test binary: 303 pairs. 294 flip by name, 294 by type (after the `error` fix). Most existing methods on fakes exist to satisfy an interface, so the two rules agree. The gain for a new, unrelated method (`Planned`) is only on name collisions with common names (`Name`, `Close`, `Run`): `fake.Name` in the demo flips by name (`os.FileInfo` has `Name`) but not by type. So the type rule buys determinism from type information (#1050 story 12), not speed.

**What it replaces.** The name match in Q113, made signature-exact. The same pass can answer #1051's method question for production types. **Gaps:** the same reflection hole as today (`Method(i)`, `NumMethod`, non-constant `MethodByName` in any dependency, templates run by production code); cgo (the spike ran with `CGO_ENABLED=0`; with cgo, `-compiled` points `CompiledGoFiles` at cgo's generated files, which needs a cgo build; not measured); build tags other than the ones listed. **Running it:** exactly like `flip/main.go`: embedded, written into the shadow, `go run` through `TODD_EXEC`. **Wrong:** fails open only through reflection; an unknown or failed run maps to flip, as today.

## 6. The linker's dead-code pass

The Go linker decides, for the actual binary, which methods may run. Its doc lists three ways to invoke a method of a reachable type: a direct call, a reachable interface call, and `reflect.Value.Method`/`MethodByName` or `reflect.Type.Method`/`MethodByName` ([deadcode.go L404-L442](https://github.com/golang/go/blob/go1.27.3/src/cmd/link/internal/ld/deadcode.go#L404-L442)):
- **Interface calls:** the compiler marks each interface call site with `R_USEIFACEMETHOD` ([reflect.go L1443-L1445](https://github.com/golang/go/blob/go1.27.3/src/cmd/compile/internal/reflectdata/reflect.go#L1443-L1445)). The linker keeps a method of an interface-converted type when a reached call matches its name and signature ([deadcode.go L232-L247, L455-L468](https://github.com/golang/go/blob/go1.27.3/src/cmd/link/internal/ld/deadcode.go#L455-L468)). Anonymous interfaces count: the mark is on the call, not on a declared type.
- **Reflection:** "If we find a REFLECTMETHOD, we give up on static analysis, and mark all exported methods of all reachable types as reachable." A constant `MethodByName` argument keeps only that name (L434-L440, L248-L254).
- **Linkname** resolves by symbol name in the linker, so it is not a blind spot here. That is reasoned from how linking works; no linkname case was run.

**Soundness comes from the runtime.** A dropped method's table entry is `-1`, which `textOff` turns into `runtime.unreachableMethod` ([type.go L371-L376](https://github.com/golang/go/blob/go1.27.3/src/runtime/type.go#L371-L376)). That function throws "unreachable method called. linker bug?" ([iface.go L725-L730](https://github.com/golang/go/blob/go1.27.3/src/runtime/iface.go#L725-L730)). So a wrong drop would crash the test, not pass it silently.

**But "may be called" is narrower than "may change a test":**
- **Assertion-only interface checks.** The method stays in the type's method table, so the itab is built and `ok` turns true. The code is never called, so the linker drops it (demo `Hook`: 0 symbols, also with `-l`).
- **Inlining after devirtualization.** The body runs inside the caller and no symbol is left (demo `Plan`: 0 symbols, 2 with `-gcflags=all=-l`).
- **`NumMethod`** is not a REFLECTMETHOD (demo `Planned`: dropped, yet `TestCount` fails).

**On todd's motivating case it keeps the shortcut.** None of todd's 30 packages' test binaries has a `<ReflectMethod>` function (`-ldflags=-dumpdep`, counted per package). An unused exported method `Zzunused` appended to the `resolving` fake (`internal/mutation/resolve_test.go`) was not in the `-gcflags=all=-l` test binary. So a "symbol kept" rule would still allow a #400 step 2 edit. It would flip a type in any binary that links a `<ReflectMethod>` function, e.g. through testify's suite or `text/template`: there every exported method of an interface-converted type is kept. That is the price of soundness there, and it fails closed.

**Two structured ways to read it:**
- **The symbol table of a `-l` test binary**, through stdlib `debug/elf` or `debug/macho`. Is `pkg.T.M` or `pkg.(*T).M` in it? The demo used `go tool nm`. Cost on `internal/mutation`: 8.1 s for the first `-l` build, 1.3 s after an edit.
- **`-ldflags=-dumpdep`** ("dump symbol dependency graph", [main.go L76](https://github.com/golang/go/blob/go1.27.3/src/cmd/link/internal/ld/main.go#L76)) tags functions `<ReflectMethod>`. The testify binary had 34 such lines, starting with `demo/s.TestSuite -> github.com/stretchr/testify/suite.Run <ReflectMethod>`; `demo/p` had 0. This is debug text, so under todd's rules it is parsing tool text and would be recorded as debt.

**What it could replace.** The `MethodByName`/template name match in Q113. "The method's symbol is in the `-l` binary" means it may be called directly, through an interface, or through reflection anywhere in the binary, testify included. Combined with §5's type rule for assertion-only flips, this closes the demo's testify row. `NumMethod` and other method-set reads stay open: no tool covers them.

**Wrong:** alone it fails open (`Hook`, and `Plan` without `-l`). Only as a second signal next to the type rule does it fail closed.

## 7. gopls

- The global implementation index is method-set based and "does not index anonymous interface types, even outside function bodies" ([methodsets.go L5-L22](https://github.com/golang/tools/blob/gopls/v0.24.0/gopls/internal/cache/methodsets/methodsets.go#L5-L22)).
- The local search type-checks the declaring package and scans only `*ast.TypeSpec`s ([implementation.go L141-L144, L436-L449](https://github.com/golang/tools/blob/gopls/v0.24.0/gopls/internal/golang/implementation.go#L436-L449)). Those are named types, including ones local to a function, but not interface literals.
- Its own TODO lists "method of unnamed interface type (e.g. var x interface { f() })" as untested ([L40-L49](https://github.com/golang/tools/blob/gopls/v0.24.0/gopls/internal/golang/implementation.go#L40-L49)).
- `references` on a method widens through the same methodsets index ([references.go L498-L545](https://github.com/golang/tools/blob/gopls/v0.24.0/gopls/internal/golang/references.go#L498-L545)).

So gopls misses exactly the `errors.Is` case that made #1054 choose names. It is also a large, stateful server with no reflection model. The CLI (`gopls implementation <pos>`) was not run; this is from source. **Not recommended.**

## 8. Go's test cache: the binary as the oracle

**How cmd/go keys a test result:**
- The documented rule: "the run involves the same test binary and the flags on the command line come entirely from a restricted set of 'cacheable' test flags". Files opened and env vars read must also be unchanged ([test.go L120-L140](https://github.com/golang/go/blob/go1.27.3/src/cmd/go/internal/test/test.go#L120-L140)).
- The lookup has two levels. The test ID is `"test binary %s args %q execcmd %q"` over the binary's ID and the cacheable args ([L1882-L1909](https://github.com/golang/go/blob/go1.27.3/src/cmd/go/internal/test/test.go#L1882-L1909)). It is tried first with the link action ID, then, after linking, with the binary's **content ID**: "if we have different link inputs but the same final binary, we still reuse the cached test result" ([L1570-L1580](https://github.com/golang/go/blob/go1.27.3/src/cmd/go/internal/test/test.go#L1570-L1580)).
- The second level hashes the inputs the last run logged through testlog: `getenv`, `chdir`, `stat` and `open` inside the module root, plus `GODEBUG` ([L2018-L2060](https://github.com/golang/go/blob/go1.27.3/src/cmd/go/internal/test/test.go#L2018-L2060)).
- `-run` and `-skip` are in the key ([L1851-L1866](https://github.com/golang/go/blob/go1.27.3/src/cmd/go/internal/test/test.go#L1851-L1866)), so a result is cached per test-name pattern. The binary is still the whole package's.

**Measured, through the cache.** `go test ./p` was warmed, one edit appended, and the run repeated with `GODEBUG=gocachetest=1`. "Hit" means `(cached)`:

| Edit appended to `p_test.go` (`TestCount` removed so all pass) | plain | `-cover -coverpkg=./...` |
|---|---|---|
| unused helper func, const, type | hit | hit |
| comment at end of file | miss, unexplained (see below) | miss, unexplained |
| unused unexported method on the old fake | miss | miss |
| unused exported method on the old fake | miss | miss |

The comment row: its second-level lookup ID (`504e6b39` plain, `35726362` cover) equals the helper, const and type rows'. So the binary was the same, and the lookup still missed. Two later runs of the comment edit hit, but at the first-level ID, because that exact source had already run; they say nothing about the binary. The miss was not investigated.

**Measured, as the oracle would run** (`go test -c -trimpath` + `go tool buildid`, content ID compared with the unedited demo):

| Edit | Content ID |
|---|---|
| test file: comment at end; helper at end | same |
| test file: comment mid-file; helper mid-file (two places) | **changed** |
| production `p.go`: unused exported func at end; unused unexported func at end | same |
| production: unused exported func mid-file | **changed** |
| production: a new file `extra.go` with an unused exported func | **changed** (cause not investigated) |

On todd itself, an unused helper appended to an `internal/mutation` test file left the content ID unchanged (`8Z3CHQNRahVIe14BJHmE` before and after); the build took 1.64 s warm. A `-trimpath -ldflags='-s -w'` build of the demo was byte-identical across two directories, so the binary does not depend on the shadow path.

**Why it misses so often** (inference):
- The type's descriptor lists every method, with dropped ones at `-1` (§6), so any method changes the binary even when it is dead.
- An edit that shifts lines changes the pc-line tables. Those are observable at run time (`runtime.Caller`, stack traces), so a changed binary is the honest answer there. Q85 accepts this gap on purpose.

**As an oracle.** "Same test binary content ID as at the last green, and the binary reads no different files or env" implies every test of that package behaves the same, up to nondeterminism. That is the strongest guarantee in this report, because cmd/go relies on it for correctness. Limits:
- **Granularity is one test binary.** The oracle says "nothing changed", never "which tests".
- **It misses on line shifts, new files and any method on an old type.** So it can't replace #1054. It covers Q85 and Q112 only for appends at the end of a file, and the same for unused production functions. Under `-cover`, a production function's counters would change the cover binary (inference), so compare the plain binary.
- **Tests that exec a binary built from the module.** todd disables the cache for exactly this reason: "-count=1: no cached test results, they go stale when a test runs a binary built from the module (#128)" (`internal/lang/golang/golang.go` L58-L63 at `261c0fd`). The oracle must include those binaries or keep #128's rule for such packages.
- **testlog inputs.** Files and env a test reads are not in the binary. cmd/go rechecks them from the last run's log; todd would need that log or a rule of its own.

**Running it:** `go test -c -trimpath -o <tmp> ./pkg` through `TODD_EXEC`, then `go tool buildid` (or a stdlib reader of the build ID note). No new tool. Cost: about 1.3-1.6 s per binary warm on the host. For a production edit, one link per importing test binary; that cost was not measured. **Wrong:** fails closed for everything except testlog inputs and #128 binaries.

## 9. Prior art: call-graph test selection for Go

- **whichtests** (v1.2.0, alpha, commit `9a29756`), "Symbol-level test impact analysis for Go". It roots RTA at every `Test`/`Benchmark`/`Fuzz`/`Example` plus package `init`s, refines with VTA, and walks back from the changed symbols ([README L119-L128](https://github.com/BlackBuck/whichtests/blob/v1.2.0/README.md#L119-L128)). Its own findings:
  - Reflection is handled only "partially". `go:linkname` "is invisible and has no fallback". Build tags must match ([L164-L187](https://github.com/BlackBuck/whichtests/blob/v1.2.0/README.md#L164-L187)).
  - Real misses: `(DiscussionActor).Export`, reached through `reflect.ValueOf`, selected zero tests while `view.TestViewRun` failed. `(gin.H).MarshalXML` was reached by `encoding/xml` through a pointer-receiver wrapper ([L281-L294](https://github.com/BlackBuck/whichtests/blob/v1.2.0/README.md#L281-L294)).
  - Against a warm `go test` cache it is "0–32% better, never dramatically better". It says `go test` "keys its cache on the compiled test binary, so it is already package-level test impact analysis" ([L40-L55](https://github.com/BlackBuck/whichtests/blob/v1.2.0/README.md#L40-L55)).
  - Analysis is about 4-5 s on cli/cli and 2 min 51 s on kubernetes.
- **gtr** (v0.3.0): pointer, static, CHA or RTA analysis, or coverage. Its README says it "May not find all affected tests" and "Reflection operations are not supported" ([README](https://github.com/mmirolim/gtr/blob/v0.3.0/README.md)).
- **go-graft** (`aebe151`), a mutation tool. It selects tests per mutant with `rta -> cha -> ast` and "falls back to all discovered tests when reachability returns none" ([docs/selection.md L31-L44](https://github.com/Warashi/go-graft/blob/aebe1519707e/docs/selection.md#L31-L44)).
- **govulncheck** (`x/vuln` v1.10.0) is the first-party reachability tool. It builds CHA, then VTA ([utils.go L72-L78](https://github.com/golang/vuln/blob/v1.10.0/internal/vulncheck/utils.go#L72-L78)). Its documented limits: "Calls to functions made using package reflect are not visible to static analysis… use of the unsafe package may result in false negatives" ([doc.go L82-L94](https://github.com/golang/vuln/blob/v1.10.0/cmd/govulncheck/doc.go#L82-L94)).
- **gta** (DigitalOcean, v0.2.0) selects whole packages from git changes and the import graph ([README L37-L40](https://github.com/digitalocean/gta/blob/v0.2.0/README.md#L37-L40)). It uses no call graph.
- **Java evidence, already verified in this repo:** STARTS measured method-level static RTS (a call graph) as unsafe in 10.6% of revisions, against 0.2% for class-level, with reflection as the concrete miss ([papers-test-selection-full-text.md](papers-test-selection-full-text.md); [Legunsen et al., FSE 2016](https://mir.cs.illinois.edu/~marinov/publications/LegunsenETAL16StaticRTS.pdf)).
- **Searched:** a web search for Go RTS with call graphs (no Go-specific paper found), and pkg.go.dev's 216 importers of `callgraph/rta`. Among them only whichtests, gtr and go-graft select tests. Not checked: importers of `callgraph/vta`, and Bazel or Please plugins.

## 10. What this means for #1055, #1056 and #1051

**#1055 (a method enters only the ids of tests that reach its receiver type).**
- A value of a test type can only come from test code that names the type (directly or through a helper Q110 already follows), or from a package var or `init`, which Q110 puts in every id. Production code can't name a `_test.go` type. So naming-based reach is the sound per-test answer for test types, and the tools in §3-§4 add nothing but unsoundness. This is an inference from Go's scoping, not a run.
- The testify row shows that one id must change: `TestSuite` names `S`, and its id changes when `S` gets a method. That is what #1055 plans.
- The open hole is upstream, in Q113's fold, not in #1055.

**#1056 (dirty tests per use).**
- Same reach, same argument: per-use dirtiness by `Uses` is sound for test code.
- The binary oracle adds a cheap, sound shortcut at package granularity. If the package's test binary has the same content ID as at the last green (and #128 doesn't apply), no test of that package is dirty from this edit.
- It can't split a package.

**#1051 (unused production additions).**
- **Exported vs unexported doesn't matter to the binary.** An unused exported and an unused unexported function appended to `p.go` both left the test binary's content ID unchanged (§8). So "used outside the module" stays the only reason to restrict to unexported names. It is a question about other modules, not about todd's verdicts.
- **A method on a production type needs §5's type rule over every test binary that links the package.** Spike cost for all of todd: 1.3 s. It also needs the §6 linker signal, because reflection in any importer's binary can reach it.
- **An unused production function appended at the end of a file** can be proven a no-op by the binary oracle on each importing test binary. Mid-file or in a new file it fails closed (§8), so #1051 still needs a use search (as Q112 does for tests) for the common case.

## Unverified or limited

- `docker run` was not permitted. All runs used go1.27.3 on the host with `CGO_ENABLED=0`, not the container, and not Go 1.25. Costs exclude the exec prefix and the shadow copy.
- The two false allows are verdicts of todd's flip binary. The end-to-end `todd check` verdict (`unused-addition`) is inferred from Q113's wiring.
- That linkname is resolved by the linker's symbol lookup is reasoned, not demonstrated.
- The embedding/shadowing rule (§5) and the scoping argument for #1055 (§10) are reasoned, not run.
- Why a new production file with an unused function changes the binary, and why the end-of-file comment missed the cache, were not investigated. Production files were measured only in the demo, not in todd.
- The `-dumpdep` format is linker debug output and has no stability promise. Only the presence or absence of `<ReflectMethod>` was used.
- whichtests, gtr and go-graft were read from their READMEs and docs at the cited versions, not run. whichtests' numbers are its own measurements.
- The gopls CLI was not run; §7 is from source.
- The 16 s vs 2.5 s RTA gap is attributed to call-graph construction and printing without profiling.
- **Standing lines (Q102)** answer "which code uses a declaration" (`internal/lang/golang/standing/main.go` L1-L6 at `261c0fd`). None of the reachability tools answers that, so none replaces them. Whether §5's type-check pass could share its work with the standing program was not examined.

## 11. Recommendation

1. **Make Q113's flip type-based** with the §5 program (stdlib, embedded, same wiring as `flip/main.go`). Add `error` explicitly, use the embedding-aware wording, and take every type expression's `Underlying()`. It costs about 0.4 s more than today's flip and satisfies #1050 story 12. #1054's own decision left this open: "Exactness via `types.Implements` can come later" (coordinator comment on #1054).
2. **Close the reflection hole.** Today's flip allows a new testify suite test without running it. Two options:
   - **From the toolchain (preferred):** treat a method whose symbol is present in a `-gcflags=all=-l` test binary as used. Read it from the binary's symbol table with `debug/elf` or `debug/macho`. On todd it keeps #400 step 2 a no-op (§6). The assertion-only case stays with (1). Cost: one `-l` link, 1.3 s warm.
   - **Cheap:** extend `editedDynamic` to every package of the binary (non-test and test files) and to `Method(`/`NumMethod(`. That is still syntax, and it would flag every binary that links `text/template` or testify.
   - Either way, `NumMethod` on a test type passed to production code remains a gap. Record it.
3. **Binary identity: optional, low priority.** It is generic, fail-closed and the toolchain's own rule: equal content ID (and no #128 binary, no changed testlog input) → no-op. But it fires only for appends at the end of a file. Q112 already allows those faster. Adopt it only if a measurement on the guard host shows edits that only it catches.
4. **Don't adopt x/tools call graphs or deadcode for the no-op decision.** They need a non-stdlib, Go ≥ 1.26 tool, are unsound exactly where todd's rules are hard (reflection, linkname, assertions), and RTA can't say "unused" for an exported method.
5. **Keep rule B** of [export-data-change-rule.md](export-data-change-rule.md) as the generic replacement for `Fallback`. Nothing here gives per-importer selection more soundly.

| Tool | Rules it replaces or makes exact | Gaps | How to run | Cost per check (measured on host unless marked) |
|---|---|---|---|---|
| Test binary content ID (cmd/go's cache key) | Q85 and Q112 only for appends at the end of a file; the same for unused production functions (#1051) | One test binary; mid-file edits, new files and any method miss (fail closed); #128 exec'd binaries; testlog files and env | `go test -c -trimpath` + `go tool buildid` via `TODD_EXEC`; no new tool | ~1.3-1.6 s per binary warm |
| stdlib go/types flip (§5 spike) | Q113's name match → type-exact; #1051's method question | Reflection (as today), `NumMethod`, cgo (not measured), other tags | Embedded stdlib program, `go run` in shadow, like `flip/main.go` | 1.0 s warm `go run` (8.7 s cold), ~300 MB; 1.3 s check for all of todd |
| Linker symbol in `-l` test binary | Q113's `MethodByName`/template heuristic; reflection anywhere in the binary | Assertion-only (pair with go/types), `NumMethod`; alone fails open | `go test -c -gcflags=all=-l`, read symtab with `debug/elf`/`debug/macho` | 8.1 s first `-l` build, 1.3 s after an edit |
| Linker `-dumpdep` `<ReflectMethod>` | Same as above, as a yes/no per binary | Debug text (debt under todd's rules) | `go test -c -ldflags=-dumpdep` | one link (not timed apart) |
| cmd/deadcode (RTA) | Unused **unexported** functions and methods only | Exported methods always live; linkname; per module, not per test | Pinned x/tools in image or `go run …/deadcode@v0.53.0` (Go ≥ 1.26) | 2.6 s for todd `./...` |
| callgraph rta/vta per test | Could answer #1055/#1056 per test | Reflection, unsafe, linkname, assertions; fails open | Own x/tools program, pinned | 1.8-2.2 s per binary, 4.4-16 s module (graph only) |
| gopls implementation/references | Nothing | No anonymous interfaces; server | Pinned gopls | not run |
| `importer.ForCompiler("source")` | Nothing | No function bodies, no test variants | stdlib | not run |

## See also

[export-data-change-rule.md](export-data-change-rule.md) (rule B for `Fallback`) · [test-result-cache.md](test-result-cache.md) · [papers-test-selection-full-text.md](papers-test-selection-full-text.md) (STARTS method-level unsafety) · [sound-mutant-filters.md](sound-mutant-filters.md)
