# Export data or an API fingerprint as the Fallback rule

todd's line map can't see declarations. So `internal/covcache` keeps a hand-made list, `Fallback`, of changes that make a package rerun every importer's tests whole: a change outside functions, a new implicit function, a gone file. The maintainer asks whether prior art has a generic rule, so todd doesn't have to find every case itself. The hypothesis was to let the compiler decide (rule A): if a package's export data is unchanged, importers can only be affected through code they ran. Option B, added by the maintainer: todd computes its own API fingerprint from type information.

**Short answer:**
- **Go has no export-data short circuit.** cmd/go keys an importer's compile on the content ID of each dependency's whole archive, object code included. So any body edit recompiles the importers. Bazel's rules_go has the short circuit, through `-linkobj`.
- **Rule A is unsound as a sole gate and too coarse to help.** A change of `var Timeout = 5` leaves export data the same, touches no line a test ran, and still flips an importer's test (demo, §2). Export data also holds a line and column for every declaration. In the spike it changed for 163 of 206 changed packages (79%), 2.9× as often as todd's Fallback fires today (57).
- **Rule B works:** a per-declaration go/types fingerprint, without positions or bodies, gated together with the package's var initializers. It can leave out inline and generic bodies. Coverage already counts their lines in the package that defines them, even when inlined into an importer (code and demo, §3).
- **On todd's history B gives about what Fallback gives.** It widens 47 package changes where Fallback widens 57: it drops 17 and adds 7. The 7 are real misses today: a new file that adds a method to an old type, and changed method signatures. The gain is in being generic and in closing those holes, not in speed.
- **No prior art uses an API or ABI fingerprint to select tests.** Bazel, Gradle, Kotlin and GHC use one only to skip compiles; tests rerun on the full runtime artifacts. The nearest test-selection rule is HyRTS: fine-grained for body changes, coarse ("every test that touched the class") for header changes. That is todd's own in-package rule. Go needs one extra step, because a test can depend on a package without running any of its lines.

Go source links point to tag `go1.27.3`. The spike ran `golang:1.25` (go1.25.14), because todd's `go.mod` says `go 1.25`. The files cited here have the same roles in both versions; line-level equality between them was not checked.

## 1. Go: how cmd/go decides that an importer recompiles

**The action ID hashes the dependency's whole archive.** `buildActionID` hashes the compiler ID, flags, every input file and, for each dependency, `"import %s %s\n", p1.ImportPath, contentID(a1.buildID)` ([exec.go L264, L428-L436](https://github.com/golang/go/blob/go1.27.3/src/cmd/go/internal/work/exec.go#L428-L436)). The content ID is "a hash of the action output, namely the archive or binary itself" ([buildid.go L26-L57](https://github.com/golang/go/blob/go1.27.3/src/cmd/go/internal/work/buildid.go#L26-L57)). `updateBuildID` computes it over the whole target file ([L691-L701](https://github.com/golang/go/blob/go1.27.3/src/cmd/go/internal/work/buildid.go#L691-L701)). That archive holds both `__.PKGDEF` (export data) and `_go_.o` (object code) ([obj.go L36-L79](https://github.com/golang/go/blob/go1.27.3/src/cmd/compile/internal/gc/obj.go#L36-L79)). The compiler can write the two apart with `-linkobj`, "so in a distributed build setting it can be more efficient". cmd/go never passes it: the compile command is at [gc.go L136](https://github.com/golang/go/blob/go1.27.3/src/cmd/go/internal/work/gc.go#L136), and `linkobj` appears in `work` only as a cgo variable. Measured: a body-only edit to a non-inlinable function changed both halves of `go list -export -f '{{.BuildID}}'` (`7VDW…/dXDW…` → `dvjn…/vjIS…`), while the export data stayed byte-identical.

**rules_go does have the short circuit.** Its builder compiles with `-o <export-only archive>` and `-linkobj <full archive>` ([compilepkg.go L69-L70, L579-L580](https://github.com/bazel-contrib/rules_go/blob/fb591bc876354b939ef767887e772c15f679a283/go/tools/builders/compilepkg.go#L579-L580)). Dependents compile against each dependency's `export_file` (`.x`) ([compilepkg.bzl L22-L30, L243](https://github.com/bazel-contrib/rules_go/blob/fb591bc876354b939ef767887e772c15f679a283/go/private/actions/compilepkg.bzl#L22-L30); [archive.bzl L59](https://github.com/bazel-contrib/rules_go/blob/fb591bc876354b939ef767887e772c15f679a283/go/private/actions/archive.bzl#L59)). With Bazel's action cache, an unchanged `.x` skips the importer's compile. That last step is an inference; it was not run.

**What export data (unified IR) holds:**
- A header: `go object …`, then `build id "…"`, then a blank line ([obj.go L81-L90](https://github.com/golang/go/blob/go1.27.3/src/cmd/compile/internal/gc/obj.go#L81-L90)). Then `$$B`, `u`, and the data ([export.go L16-L24](https://github.com/golang/go/blob/go1.27.3/src/cmd/compile/internal/noder/export.go#L16-L24)).
- The public root lists the package's exported objects ([unified.go L514](https://github.com/golang/go/blob/go1.27.3/src/cmd/compile/internal/noder/unified.go#L514)). It also lists every declaration the "linker" pulled in, including unexported ones an inline body names ([L524](https://github.com/golang/go/blob/go1.27.3/src/cmd/compile/internal/noder/unified.go#L524)). This shows in `go/types`: under `-cover`, the scope of `internal/lang` held `goCover_…` vars.
- Types with all their methods, struct fields with tags ([writer.go L649-L652](https://github.com/golang/go/blob/go1.27.3/src/cmd/compile/internal/noder/writer.go#L649-L652)), and constants with their values.
- **Bodies of inlinable functions and methods**, local or re-exported ([linker.go L195-L251](https://github.com/golang/go/blob/go1.27.3/src/cmd/compile/internal/noder/linker.go#L195-L251)). These are listed in the private root ([unified.go L563-L575](https://github.com/golang/go/blob/go1.27.3/src/cmd/compile/internal/noder/unified.go#L563-L575)). Non-inlinable bodies are pruned: "downstream importers only care about inlinable functions" ([unified.go L156-L168](https://github.com/golang/go/blob/go1.27.3/src/cmd/compile/internal/noder/unified.go#L156-L168)). Generic bodies are in the export data too: the demo's generic `Max` is instantiated and inlined in the importer, and its body edit changed the export data.
- **Compiler extension data:** pragmas, linkname, ABI, escape-analysis notes per parameter, inline cost ([linker.go L267-L310](https://github.com/golang/go/blob/go1.27.3/src/cmd/compile/internal/noder/linker.go#L267-L310)), and object-file symbol indexes of type descriptors ([L312-L355](https://github.com/golang/go/blob/go1.27.3/src/cmd/compile/internal/noder/linker.go#L312-L355)).
- **Positions:** a base file plus line and column for every declaration and node ([writer.go L391-L404](https://github.com/golang/go/blob/go1.27.3/src/cmd/compile/internal/noder/writer.go#L391-L404)).
- It ends with an 8-byte sha256 fingerprint of itself, which the linker checks too ([encoder.go L55-L106](https://github.com/golang/go/blob/go1.27.3/src/internal/pkgbits/encoder.go#L55-L106); [unified.go L578](https://github.com/golang/go/blob/go1.27.3/src/cmd/compile/internal/noder/unified.go#L578)).

**A stable per-package hash from the CLI.** `go list -export -json` sets `Export` to "a file containing up-to-date export information" ([list.go L195-L197](https://github.com/golang/go/blob/go1.27.3/src/cmd/go/internal/list/list.go#L195-L197)). In practice that file is the full archive. `BuildID` doesn't work as the hash: both halves change on body edits (above). What works is to read the `__.PKGDEF` member, cut the header up to the first blank line (it holds the build ID), and hash the rest. That is rule A in the spike (`fp/main.go`, `pkgdef`). The compiler's own 8-byte fingerprint sits at the end of the same data.

**Deterministic across shadow copies, with `-trimpath`.** The same commit was built in two clones at different paths with `-a` (forced rebuild): A and B were identical for all 22 packages that have export data. Without `-trimpath`, A differed for 20 of them, because positions carry the absolute file path.

**`-cover` changes it.** Under `-cover -coverpkg=./...` the export data differs for every package with code. cmd/go names the counter vars after the import path ([exec.go L695-L707](https://github.com/golang/go/blob/go1.27.3/src/cmd/go/internal/work/exec.go#L695-L707)). cmd/cover numbers one counter array per function ([cover.go L627-L629, L1283-L1289](https://github.com/golang/go/blob/go1.27.3/src/cmd/cover/cover.go#L1283-L1289)). Instrumented inline bodies name those arrays, so adding a function shifts the indexes that later inline bodies name. In the spike the cover-build hash changed in exactly the same package changes as the plain one (163 of 206 and 73 of 105). B was the same in all three builds (plain, `-l`, cover) for all 22 packages at HEAD.

## 2. Soundness of rule A

### Importers affected with export data unchanged and no ran line touched

Demo: `demo/p` plus a test package `demo/q`, one edit per variant. Each variant records A, B and q's test result.

| Edit in `p` | A | B | q's tests | Who catches it |
|---|---|---|---|---|
| body of non-inlinable `Big` | same | same | pass | line map |
| `const limit = 3→4` (unexported, used only in `Big`) | same | same | pass (no test runs `Big`) | todd's in-package rule (units that ran `p`'s code) |
| **`var Timeout = 5→6`** (exported, read directly by q's test) | **same** | **same** | **FAIL** | only a rule about var initializers. No line of `p` ran: a constant initializer is static data, and cmd/cover instruments only function bodies and top-level func literals ([cover.go L457, L550, L599](https://github.com/golang/go/blob/go1.27.3/src/cmd/cover/cover.go#L550)) |
| new method `WriteTo` on unexported `impl`, returned as `io.Reader` | changed, only because `New` is inlinable and names `impl` | **same** | **FAIL** (`io.WriterTo` assertion) | todd's in-package rule (the test ran `New`) |
| body of inlinable `Small` | changed | same | FAIL | line map (§3) |
| body of generic `Max` | changed | same | pass | line map (§3) |
| blank line above `Small` | changed | same | pass | nothing needed |
| new exported `func Extra()` | changed | changed | pass | nothing needed |

The full list of ways around rule A follows. Items 1 and 2 were run; the rest is inference from the code above.
1. **Package-level var initializers**, including `var _ = register(…)` side effects and flag defaults. Their values are object code, not export data, and no counter covers them.
2. **Unexported consts, types and vars used inside the package's bodies.** Only tests that ran the package's code see them, but none of their lines changed.
3. **Method set changes on types outside the export data:** a new, removed or re-signatured method on an unexported type that escapes behind an interface. This is Chianti's "lookup change" (§5).
4. **Init order and the set of linked packages**, when imports change. todd's `ImportsChanged`/relink check already handles this.
5. **Directives:** `//go:linkname`, `//go:embed` patterns, build constraints. They are outside bodies; push-linkname data sits in extension data only for objects that are exported anyway. Embedded file content is never in export data; todd's `Embedded` rule reruns everything.
6. **cgo and assembly:** C and `.s` bodies are in neither export data nor coverage. This is a gap for any line-based selection, todd's included.
7. **Reflection on unexported names:** fields of exported structs are in export data with tags. Unexported types are reached only through values the package's code built (item 3).
8. **Escape analysis and inlining decisions** are observable through `testing.AllocsPerRun` and `runtime.Callers`. Export data holds them; B does not. They change only when a body changes, usually one the test ran. Rare; marked unverified.

### Export data changes while no importer can behave differently

These are A's precision losses:
- **Positions.** Any edit that adds or removes lines shifts every later declaration. Of the 83 package changes where A changed and B didn't (merge commits), 79 had a hunk with unequal `-`/`+` line counts. Among the non-merge commits it was 41 of 42.
- **Inline and generic bodies.** Behaviour changes only where they run, and coverage sees that (§3).
- **Extension data:** inline cost, escape notes, symbol indexes, pragmas.
- **Unexported helpers** named only by inline bodies.
- **Pure additions** of exported names (B has this loss too). Old importers can't name a new identifier. A clash through a dot-import is a compile error, which is loud.
- **Under `-cover`:** counter array names and lengths.

Can the spike tell how many A changes came from inline bodies alone? It tried, by building again with `-gcflags=<module>/...=-l` (no inlining, hence no exported bodies). In **0** of the 125 A-changed, B-same cases did the `-l` hash stay the same. Positions changed along with the bodies in every one, so inline bodies were never the only cause.

## 3. Option B: todd's own API fingerprint

**What it must cover** to be sound for what an importer's *compiled code* sees, i.e. everything except bodies:
- Every exported const with its exact value (importers fold constants), every exported var's type, every exported func's signature, and aliases.
- Every type reachable from those, exported or not, with:
  - its type parameters and constraints;
  - its underlying type, struct fields with names, embedding and tags;
  - its layout (`Sizeof`/`Alignof`/`Offsetsof` for gc/amd64, for `unsafe` and reflection);
  - the method sets of `T` and `*T` from `types.NewMethodSet`. That includes promoted methods through embedded (also unexported) types, unexported methods (they decide whether a type satisfies the package's interfaces), and each selection's index path.
- Type identity is printed with full package paths. A type re-exported from another package changes this package's fingerprint when its source changes, which is conservative.

The spike implements exactly this in about 150 lines (`fp/main.go`, `typesPrint`). It feeds `go/importer.ForCompiler(fset, "gc", lookup)` with the `Export` files from `go list -export -deps -json`. `golang.org/x/tools/go/packages` or `gcexportdata` would do the same job. One trap was found: the export data's scope also lists unexported objects that only inline bodies name. B must skip them (`if !obj.Exported()`), or inline-body edits leak into it again. The first spike run showed this through the `goCover_…` vars under `-cover`.

**What B must *not* be trusted with, so the rule needs two more parts:**
- **An init fingerprint:** the package-level var specs that have values, plus gone files that had any. A change there widens to importers too (demo `Timeout`). In the spike this is `varInits` in `cmd/fbspike` (go/printer of each `ValueSpec` with values).
- **The in-package rule todd already has:** any change outside function bodies, including method set changes of unexported types, reruns every unit that ran code of that package (`ranIn` over `dirs`). This is HyRTS's class-level step (§5). B doesn't replace it; it only decides whether the change also widens to importers.

**Inline bodies can be left out.** Coverage counts an inlined body's lines against the defining package's file:
- cmd/cover rewrites the defining package's source. Each function gets its own package-level counter array in that package ([cover.go L1283-L1289](https://github.com/golang/go/blob/go1.27.3/src/cmd/cover/cover.go#L1283-L1289)).
- The inliner deliberately keeps instrumented functions inlinable. It counts counter updates as zero cost ([inl.go L535-L547, L794-L807](https://github.com/golang/go/blob/go1.27.3/src/cmd/compile/internal/inline/inl.go#L794-L807)).
- So an inlined copy updates the defining package's counter array.

Demo with `-gcflags=demo/q=-m -coverpkg=./...`: the compiler printed `inlining call to p.Small` and `inlining call to p.Max[go.shape.int]` in q's test. The profile then showed `demo/p/p.go:13.23,13.39 1 1` (`Small`) and `p.go:32.37,33.11 1 1` / `36.2,36.10 1 1` (`Max`) as covered. Generic bodies work the same way: the instantiation in the importer counts against `p.go`.

**Prior art for API fingerprints in test selection:** none found. Bazel ijar/Turbine, Gradle compile avoidance, Kotlin's classpath snapshots ("only contain the class ABI hash", [Kotlin docs](https://kotlinlang.org/docs/gradle-compilation-and-caches.html)) and GHC's interface fingerprints ([recompilation checker](https://downloads.haskell.org/ghc/9.10.1/docs/users_guide/separate_compilation.html)) all decide recompilation only. Cargo propagates "dirty" to every dependent ([fingerprint/mod.rs L18-L19, 0.84.0](https://github.com/rust-lang/cargo/blob/0.84.0/src/cargo/core/compiler/fingerprint/mod.rs#L18-L19)). Searched: Pants, Develocity PTS (ML, unsound by design), Cargo. Not checked: Buck2, Nx, dune `.cmi`, Swift.

## 4. Java: ijar, Turbine and Gradle avoid compiles, not test runs

These findings were gathered by a subagent from the sources linked. Spot-checked for consistency, not re-read in full.
- **ijar** drops "All executable method code", private methods and fields, class initializers and debug info. It keeps package-private members and `ConstantValue`, "required for compile-time constant propagation" ([README L41-L49, L93-L97](https://github.com/bazelbuild/bazel/blob/7.4.1/third_party/ijar/README.txt#L41-L49); [classfile.cc L1013-L1014](https://github.com/bazelbuild/bazel/blob/7.4.1/third_party/ijar/classfile.cc#L1013-L1014)).
- **Turbine** emits no `Code`, skips private methods, and keeps field constant values ([Lower.java L315-L330, L478-L479](https://github.com/google/turbine/blob/v0.10.0/java/com/google/turbine/lower/Lower.java#L315-L330)).
- **Bazel tests run on full jars.** rules_java's `compile_jar` is the header or ijar, but `direct_runtime_jars = [output]` is the full jar. `java_test`'s runfiles take the runtime classpath ([java_common_internal.bzl L201-L233, L292](https://github.com/bazelbuild/rules_java/blob/8.6.1/java/private/java_common_internal.bzl#L201-L233); [java_binary_impl.bzl L123-L126, L209-L217](https://github.com/bazelbuild/rules_java/blob/8.6.1/java/common/rules/impl/java_binary_impl.bzl#L123-L126)). Bazel reruns a test when it "detects changes in the test or its dependencies" ([user manual](https://bazel.build/docs/user-manual#cache-test-results)). So a body-only change skips the dependents' compile but reruns the tests. That the test action's inputs are exactly the runfiles is inferred, not read in Bazel's source.
- **Gradle** compile avoidance ignores "Changing a method body", private members, and "static initializers and field initializers (except for constants)" ([java_plugin](https://docs.gradle.org/8.11/userguide/java_plugin.html), [incremental_build](https://docs.gradle.org/8.11/userguide/incremental_build.html)). The `Test` task's classpath is a plain `@Classpath` runtime classpath ([Test.java L1127-L1128](https://github.com/gradle/gradle/blob/v8.11.0/platforms/jvm/testing-jvm/src/main/java/org/gradle/api/tasks/testing/Test.java#L1127-L1128)). So tests rerun on any implementation change.

**Lesson for todd:** Gradle's ABI drops "field initializers (except for constants)" only because it never uses the ABI for tests. A test-selection rule must add them back (the `Timeout` demo).

## 5. Test selection that mixes granularities

| Tool | New method | Changed declaration | Dispatch change | Source |
|---|---|---|---|---|
| **HyRTS** (Zhang, ICSE 2018) | Lookup change (LC); HyRTS-F turns added and deleted instance methods into file-level changes | "Change file head" (CH: interface, super class) → "any test executing the corresponding class files"; field changes show up as initializer changes | LC | [§3.1.1, Table 2, §3.2.3, Thm 3.1](https://lingming.cs.illinois.edu/publications/icse2018.pdf) |
| **Chianti** (Ren, Shah, Tip, Ryder, Chesley, OOPSLA 2004; not Lhoták) | AM affects nothing by itself, only through LC | CFI/CSFI/CI/CSI become changes to constructors and `<clinit>` | LC: "addition of methods, … inheritance relations, … access control modifiers" | [Table 1, Fig. 2, §2-3](https://prolangs.cs.vt.edu/refs/docs/oopsla04.pdf) |
| **Ekstazi** | Class level by design: method-level coverage is unsafe because "the new revision could add a method m in class D (that overrides C.m)" | Class checksum without debug info | A test depends on all superclasses of what it used | [Gligoric PhD thesis pp. 36-37, 44](https://users.ece.utexas.edu/~gligoric/papers/Gligoric15PhD.pdf) |
| **STARTS** | Static class firewall (use plus inheritance edges, transitive) | Ekstazi smart checksums | Through subtype edges | [FSE 2016 §2.1, §3](https://mir.cs.illinois.edu/~marinov/publications/LegunsenETAL16StaticRTS.pdf) |
| **pytest-testmon** | Changes the `<module>` block | Everything outside function bodies is in the module block; a test depends on every block that holds a line it ran | Not modelled apart | [process_code.py L137-L189, L298-L313 @ v2.3.0](https://github.com/tarpas/pytest-testmon/blob/v2.3.0/testmon/process_code.py#L137-L189) |

**Closest to todd:**
- **testmon** is closest to todd's in-package rule: a line map, plus a file-level block for everything outside functions.
- **HyRTS** has the cleanest generic rule: fine-grained for body changes, and for any header change, coarse to "tests that touched the class".
- **Neither escalates to importers**, because on the JVM a test that depends on a class *loads* it. HyRTS's safety argument relies on exactly that: "A is accessed by T, and simply recording file A as changed will be sufficient" (§3.2.3).

**Go has no such access event.** A Go test can depend on a package without running one of its lines: it can read an exported var or const, rely on a type's layout or method set, or call an inlined body (which does count). The only static stand-in is "the test binary links the package". todd's importer widening is exactly that.

**So the generic rule for Go has three parts:**
1. A body change reruns the units that ran its lines.
2. Any change outside bodies reruns every unit that ran code of the package. This is HyRTS's and testmon's coarse level.
3. A change to what an importer can see without running code widens to everything that links the package. That is the API (B) plus the init fingerprint.

Part 3 is the step the JVM tools don't need.

## 6. Spike

**Method.** The scripts are in `/tmp/claude-1000/-home-user-projects-todd/d3cb65fb-3273-48e8-a9cb-ad4fcae78edf/scratchpad/exporthash/`.
- **Inputs:** a scratch clone of todd-main at `c026cde`. The commits were the last 100 first-parent commits on main that change non-test, built `.go` files (`fp-commits.txt`, merge commits back to 2026-11-03). For a view closer to single edits, also the last 100 non-merge commits (`nm-commits.txt`, back to 2026-11-14). Together that made 281 revisions with their parents.
- **Fingerprints:** for each revision, in `golang:1.25` with a cache volume, `rev.sh` ran `go list -e -export -deps -json -trimpath ./...` three times: plain, with `-gcflags=github.com/s0enke/todd/...=-l`, and with `-cover -coverpkg=./...`. `fp`/`fp2` turned each run into A (hash of `__.PKGDEF` without its header) and B (the go/types print, whole and per declaration).
- **todd's Fallback:** `cmd/fbspike`, added in a second scratch clone, ran todd's own `golang.Go{}.Shape` on each changed file. It recorded todd's Fallback reasons and changes to var initializers.
- **Analysis:** `analyze.py`, `analyze2.py` and `shift.py` classify each changed package. The run took about 50 minutes cold. A warm `go list -export` plus `fp2` over the whole module took about 0.28 s while other jobs were running.

**Per changed package:**

| | merge commits (100) | non-merge commits (100) |
|---|---|---|
| changed packages | 206 | 105 |
| new packages | 11 | 2 |
| A same (body-only for importers) | 32 (16%) | 30 (29%) |
| A changed, B same | 83 (40%) | 42 (40%) |
| … of which a line-shifting edit | 79 | 41 |
| … of which inline bodies only (`-l` build unchanged) | 0 | 0 |
| A changed, B changed | 80 (39%) | 31 (30%) |
| … B: only additions of exported names | 32 | 15 |
| … B: only func signatures changed or removed | 10 | 7 |
| … B: a type, const or var changed or removed, incl. method sets | 38 | 9 |
| cover-build A agrees with plain A | 195/195 | 103/103 |

**Which changes widen to importers.** Today: todd's Fallback, i.e. outside functions, a new implicit function in a modified file, or a gone file. Proposed: B changed or removed a non-func declaration (incl. method sets), or var initializers changed, or a file was gone.

| per changed package | merge | non-merge |
|---|---|---|
| neither widens | 142 | 89 |
| both widen | 40 | 8 |
| todd only (API same or additions only; unexported types, new exported names) | 17 | 5 |
| proposed only | 7 | 3 |
| **per commit:** todd widens / proposed widens | 35 / 33 | 13 / 11 |
| rule A would widen (A changed) | 163 | 73 |

**The "proposed only" rows are todd misses today:**
- **A new production file that adds a method to an existing type.** `type Go` got `Decls` and `TestIDs` this way, and `type Check` got `Production`. `changes()` handles a new production file only by its directory (covcache.go L294-L301). A probe test in the scratch clone confirmed it: a new file with a method on an old type, an `init`, or a var initializer gives `stale=[]` and `fallback=[]` from `Stale`/`Fallback`. Whether a layer above covcache catches it was not checked.
- **A changed method signature** (3fe99ff, `Recorded.UnitsCommand`). todd hashes a method's signature with its body, so this counts as a body change. Yet it changes the method set, and with it interface satisfaction, without any line running. In todd's own history the interface in `internal/lang` changed in the same commit, so Fallback fired there anyway.

## 7. Recommendation for todd

1. **Don't adopt rule A.** It misses var initializers (`Timeout`). It would widen to importers on 79% of package changes against Fallback's 28%, mostly because of line shifts. Even the inline-only share is not separable from positions.
2. **Adopt rule B as the importer gate, at declaration granularity, with an init part.** Widen a package to everything that links it when one of these holds:
   - a pre-existing exported const, var or type, or a type reachable from them, changed or is gone, including struct layout, tags, type parameters and the method sets of `T`/`*T` (promoted and unexported methods included);
   - the package-level var initializers changed;
   - a file with any of the above is gone.

   Don't widen for:
   - **New exported names:** old importers can't name them.
   - **Changed or removed exported func signatures:** callers either fail to compile or ran the function's lines.
   - **Inline or generic bodies:** coverage already counts them.
   - **Positions.**

   Compute B from `go/types` over the export data of the build todd already runs, or with `go/packages`. Hash it canonically per declaration; it is the same in plain, `-l` and cover builds, and across shadow paths under `-trimpath`. Keep it in the adapter: it is Go-specific, like `Shape`.
3. **Keep the in-package rule as it is**: any change outside bodies reruns units that ran the package's code. Widen its trigger from "new implicit function in a modified file" to **any change to any type's method set, exported or not**, and to **new files** (method on an old type, `init`, var initializers). Both are holes today (§6).
4. **Known gaps that stay:**
   - cgo and assembly bodies;
   - escape and inlining effects observed through allocation counts or stack frames when the changed body didn't run (unverified, rare);
   - values of unexported types made without running any of the package's code (none found);
   - Ekstazi's general caveats about anything outside the process (see `test-result-cache.md`).

   The self-correction from #118 (selection errors cost time, not correctness, because survivors are rechecked) still covers the mutant side.
5. **Expect clarity, not speed.** On todd's history the proposed rule widens about as often as Fallback does (33 vs 35 merge commits, 11 vs 13 single commits). Its value is that it is derived from the compiler's view instead of from a case list, and that it closes two holes.

## Unverified or limited

- That Bazel's action cache skips an importer compile when only the `.x` is unchanged (inferred from rules_go's inputs). That Bazel test action inputs are exactly the runfiles.
- The Java and RTS findings in §4-§5 come from a subagent reading the pinned sources and PDFs. The HyRTS safety claim is a proof (Theorem 3.1), not a measurement. The ISSTA'15 Ekstazi paper itself was checked on 2026-12-22: its §2 has the same new-method example as the thesis, and adds a changed "final field accessed from the existing method" as a second case ([paper](https://users.ece.utexas.edu/~gligoric/papers/GligoricETAL15Ekstazi.pdf)). Not checked: whether testmon counts module-level lines run at import, and Buck2, Nx, dune and Swift.
- Gap item 8 in §2 (escape and inlining effects) is reasoned from the code, not demonstrated.
- The spike's B prints sizes for gc/amd64 only, and its init part looks only at var specs with values in modified and new files. Gone files are counted as widening without being inspected.
- The spike used go1.25.14; the source reading used go1.27.3.
- Whether todd's check layer above `covcache` catches the new-file holes in §6.

## See also

[test-result-cache.md](test-result-cache.md) (Go's test cache key, the four cache families) · [papers-test-selection-full-text.md](papers-test-selection-full-text.md) (Ekstazi, STARTS, RTSLinux, TAP, Meta PTS) · [cross-process-coverage.md](cross-process-coverage.md) · [per-test-coverage-go.md](per-test-coverage-go.md) · [incremental-verification-baseline.md](incremental-verification-baseline.md) · [mutation-cache-key.md](mutation-cache-key.md)
