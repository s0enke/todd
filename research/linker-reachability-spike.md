# Linker reachability spike: which no-op and selection rules can the linker replace?

The question, from the coordinator, follows [go-reachability-tools.md](go-reachability-tools.md). Take two checks the Go toolchain answers:
- **S (symbol):** is the symbol in the package's test binary, built with `-trimpath -gcflags=all=-l`?
- **I (identity):** is that test binary byte-identical to the one at the base (same content ID)?

Which of todd's no-op and selection rules would they replace? I ran 40 concrete edits:
- 32 on a copy of todd at `93f62ee`;
- 1 removal on top of one of them (`t-remove-method`);
- 7 on a small demo module whose tests give the ground truth for reflection.

For each edit, todd's verdict comes from todd's own rule code, called in a harness. No test ran on todd. The linker's verdict comes from all 30 test binaries, before and after.

| Rule | S | I | Class | Example edit | Notes |
|---|---|---|---|---|---|
| Q85 code-unchanged | no symbol to ask about | changes on any line shift (1 binary for a test comment, 14 for a production comment); blind to `//go:noinline` in `-l` builds (0 changed, 8 in plain builds) | **wider**; for directives in `-l` builds, **unsound** | `t-comment-mid`, `p-comment-mid`, `p-noinline` | Keep Q85: it costs two parses, no build |
| Q58 a new test that passes at once | present (`TestSpikeNew` 0→1) | changed | **same** (judged) | `t-new-test` | Q58's verdict (`test-added` or `test-redundant`) needs a mutation run; the linker adds nothing |
| Q112 unused-addition | helper absent; var, Example, Fuzz present; **no symbol for a type, a const, or a bare `init`/`var _ = f()`** (only the functions they call) | same only when appended at the end of the file | **replaces** the use search for functions, vars, Examples and Fuzz targets; no answer for types, consts and code that runs at init | `t-helper-mid`, `t-var-init`, `t-init`, `t-example`, `t-fuzz` | `Mentions` and todd's classification stay for those |
| Q112 alias method (#675) | absent | changed | **narrower** (no-op where Q112 judges) | `t-alias-method` | Sound only together with an assertion check (see Q113) |
| #1053 method on an old type → Decls | absent | changed | **narrower**, as Q113's fold | `t-method-old` | Same caveat |
| Q113 flip fold | present when called (`String`, `Plan` with `-l`); absent when only asserted (`Hook`) or read by `NumMethod` | changed | `String`, `Plan`: **same**. `Hook`: **unsound** (the flip judges, the test fails). `NumMethod`: both unsound | `t-method-String`, `d-plan`, `d-hook`, `d-planned` | S can't replace the flip; it can add to it |
| #1074 reflection in a dependency | present: testify keeps `TestB` and `Helper2` | changed | `TestB`: **safer** (the fold allows it, the new test fails). `Helper2`: **wider** | `d-suite-testb`, `d-suite-helper` | Keeps the fold in 30 of 30 todd binaries; #1074's syntax rule in 0 (naive) or 25 (`reflect`'s own packages excluded). But the syntax rule would catch `d-planned` (`NumMethod`), and S misses it: S adds to the syntax rule, it doesn't replace it |
| #1055 method ids per reaching test | per binary only | per binary only | **no per-test answer** | `t-method-old`: `Reached` says *whole* (74 of 74) | Three `var _ I = T{}` assertions count as "runs before every test"; without them, 8 of 74 (measured) |
| #1056 dirty per use | per binary only | per binary only | **no per-test answer** | `t-helper-body` | Per use needs coverage (`Reaching`); the map today reruns the package whole |
| #1051 unused production code | absent for unused funcs and methods: at the end, mid-file, in a new file, via an alias; present for `String()` | same only at the end of a file | **narrower** for functions; methods need the assertion check; `String`: **same** | `p-unused-end`, `p-unused-exported-mid`, `p-method-old`, `p-newfile-method`, `p-alias-method`, `p-method-String` | Unsound for code a test runs in a child process (`p-cmd-main`) |
| Fallback / StaleBy (by_dir, whole_pkgs) | – | changed binaries against todd's 15 importers (judge) or 16 (runner): const 14, var 16, field 15, tag 7, method 7, new file 14, build-tag file 0 | **same** or **narrower** for code linked into the test binary; **unsound** for child processes (#194) and other build tags | `p-const`, `p-var-init`, `p-field`, `p-tag`, `p-buildtag-file`, `p-cmd-main` | `p-cmd-main` changed only `cmd/todd`'s binary; root's e2e tests run the built `todd` |
| by_func (a changed body) | present in 7 binaries | 7 changed | **wider** (a package against the tests that ran it) | `p-body` | Coverage is per test |
| Standing lines (#853, #920) | – | const: 14 binaries; embedded file: 2 | **wider** than standing (per package, not per test); for embedded files, **safer at the edit gate** | `p-const`, `p-embed` | The gate allows an edit to a non-`.go` file as `other` (related: #327) |
| Q90 forget a deleted test | absent after | changed | **wider** (the linker reruns the package; Q90 forgets) | `t-delete-test` | |
| Q90 exception (remove a method) | absent before and after | changed | **narrower** | `t-remove-method` | Needs the assertion check for the removed method |
| Q95 exceptions (var, `init`, new import, blank import) | present (`spikeV`, `encoding/xml.Marshal`, `expvar.init`; for `init`, only the function it calls) | changed | **same**; for `init` the answer comes from todd's classification | `t-var-init`, `t-init`, `t-newfile-import`, `t-blank-import` | |

**Short answer:**
- **S is a good use oracle for functions, methods, vars, Examples and Fuzz targets, in code linked into the test binary.** It gave the right answer for every testify row: it fixes #1074's false allow. It misses a `NumMethod` read (`d-planned`), which #1074's syntax rule would catch, so it adds to that rule rather than replacing it. Against #1074's planned syntax rule it keeps the fold in 30 of 30 todd binaries; the syntax keeps it in 0 (naive) or 25 (with `reflect`'s own packages excluded).
- **S can't stand alone**, for four reasons:
  - It misses an interface assertion that never calls the method (`Hook`), and `NumMethod` reads.
  - It has no symbol for types and consts.
  - It works per test binary, not per test.
  - It is blind to code a test runs in a child process (`p-cmd-main`).
- **I rarely beats todd's syntactic rules.** Any line shift or new file changes the binary. In `-l` builds it is also blind to `//go:noinline`. Its one clear win is per-package selection where Fallback over-selects: a tag change touched 7 of judge's 15 importing test binaries, a build-tagged file 0. It is sound only for linked code.
- **Recommendation:** use S first for #1074, as a second gate next to the flip (fold only if noflip **and** symbol absent). Then use it as the use oracle for #1051's functions and methods, and for the Q112 alias and Q90 method cases. Keep Q85, Q112's `Mentions`, the flip (or the type rule), Q90/Q95, Fallback with its #194 coverage branch, and standing lines. Don't use I as a gate. #1055 and #1056 stay on naming and coverage. #1055 should first stop counting `var _ I = T{}` as "runs before every test": for `resolving` that takes its reach from all 74 tests to 8 (measured).

**Setup.** todd at `93f62ee` (that is `261c0fd` plus the earlier research file; the code is identical). Go 1.27.3 on the host with `CGO_ENABLED=0`; Docker was not used. The machine is 4 cores. Load was 1-2 for the base builds and 5-11 later, partly from a guard check running in the parent session; timings under load are marked. The code is in [linker-reachability-spike/](linker-reachability-spike/), with `results.txt` holding one row per edit.

## 1. How each verdict was taken

**todd's side** (`harness/spike_test.go`, a test in `internal/covcache`) calls the rule code itself:
- **The edit gate** as `check.checkEdit` calls it (`internal/check/edit.go` L27-L38 at `93f62ee`):
  - `cycle.CodeUnchangedBy` (Q85);
  - `testedit.UnusedAddition` (Q112, `internal/testedit/testedit.go` L142-L166);
  - `testedit.FlipUnused` (Q113, `internal/testedit/flipunused.go` L17). Its `noflip` map came from todd's shipped `flip/main.go`, built and run in the edited tree, as `runner.Flip` does in the shadow.
- **The coverage map's change rules:** covcache's `changes` and `Fallback` (`internal/covcache/covcache.go` L300-L389, L462-L472). The map had `Packages` from `go list` but no units, so by_dir and by_func name dirs and blocks, not tests.
- **`testedit.Reached`** without coverage. That is its naming half, which is #1055's planned reach.
- **"judged" means only that no shortcut fired.** For a production edit the gate then runs tests and mutants; the harness doesn't.

**The linker's side** (`linkcheck/main.go`, stdlib only):
- For each of the 30 packages with tests: `go test -c -trimpath -gcflags=all=-l`.
- The content ID is read from the binary's `.note.go.buildid` section, the symbols with `debug/elf`.
- S looks up the edit's added or changed names (a substring per symbol, given per edit). I compares content IDs with the base.
- S answers only for names todd's own declaration diff gives it. It can replace the **use search** (`Mentions`, the flip, the reflection match), not the classification of the edit.

**Ground truth** exists only for the demo rows, where `go test` ran. The todd rows' soundness classes are reasoned from what the binary can and can't hold.

## 2. Rule by rule

**Q85 (code-unchanged).** Q85 says a comment edit is a no-op. I disagrees whenever lines move: 1 binary for `t-comment-mid`, 14 for `p-comment-mid`. Line tables are observable (`runtime.Caller`), so I is not wrong there, just stricter than Q85's accepted gap. Q85 judges a `//go:noinline` added in place of a blank line (`p-noinline`). I in `-l` builds changed **0** binaries, because `-l` disables inlining already; plain builds changed 8. So an `-l` build can't serve as Q85's check for directives. Keep Q85.

**Q58.** A new test is a new symbol and a new binary (`t-new-test`). The no-op question is trivially "no". Q58's verdict needs the mutation run. Nothing to replace.

**Q112 (unused-addition).**
- `t-helper-mid`: Q112 no-op. S: `spikeHelper` absent. I: changed.
- `t-helper-end`: both say no-op; I is the same binary.
- `t-var-init`, `t-init`, `t-example` (`Example_spike` with `// Output:`) and `t-fuzz`: Q112 judges, and S finds `spikeV`/`spikeVal`, `spikeInit`, `Example_spike`, `FuzzSpike`. Same answers. But `spikeInit` is the helper the `init` calls, not the `init` itself. A bare `func init() { old() }` or a `var _ = f()` adds no name S can look up, so for those todd's classification stays the answer.
- **Types and consts have no symbol either.** Type descriptors are not separate symbols in the table: the base binary of `internal/mutation` has no `type:` symbol for any todd type, only `type:*` groups. `t-const-type-end` therefore rests on `Mentions` alone. I changed for it in both `-l` and plain builds; the cause was not investigated.

So S can replace Q112's use search for functions and for what runs on its own, not the Example/Fuzz/var/alias classification. Note also that the first `t-helper-mid` placement, between `resolving`'s doc comment and the type, moved the comment onto the helper. todd then counted `resolving` as changed. That is a rule detail (a declaration's comment belongs to it), not a linker one.

**Q112 alias, #1053, Q113, #1074.**
- `t-alias-method` and `t-method-old`: the method is absent from the `-l` binary. S says no-op. todd judges the alias case (`runsOnItsOwn`) and folds `t-method-old` (noflip).
- `t-method-String`: the flip says flip. `String` is in the binary: fmt keeps `Stringer.String` for interface-converted types. Same.
- The demo rows, with `go test` as the truth:

| Edit | Tests | todd | S |
|---|---|---|---|
| `Planned()` (read by `NumMethod`) | `TestCount` fails | no-op | absent: **both wrong** |
| `Plan()` (called through `Planner`) | `TestRun` fails | judged | present |
| `Hook()` (asserted, never called) | `TestHook` fails | judged | **absent: S wrong** |
| `String()` | `TestStr` fails | judged | present |
| `planned()` (unexported) | pass | no-op | absent |
| suite `TestB()` (fails) | `TestSuite/TestB` fails | **no-op: todd wrong (#1074)** | present |
| suite `Helper2()` | pass | no-op | present (wider) |

The testify row now goes through todd's gate functions, not just the flip binary: `UnusedAddition` false, `FlipUnused` true, verdict `unused-addition`. It is still not a full `todd check`.

**How #1074 should detect reflection.** #1074 proposes counting any `Method`, `NumMethod` or `MethodByName` call in any package of `go list -deps -test`. On todd that syntax matches in **30 of 30** test binaries' dependencies, because `reflect`, `internal/reflectlite` and `internal/abi` define and call them. Even with those three excluded it matches in **5 of 30**: `go/types` has its own `Method` and `NumMethod`, in `cmd/todd`, `internal/lang/golang`, `golang/contract`, `golang/standing` and `internal/testedit`. The linker's `<ReflectMethod>` mark (`-ldflags=-dumpdep`) is set in **0 of 30**. And an unused exported method on `resolving` is absent from the `-l` binary. So:
- **How many of todd's 30 test binaries keep the fold** (the check #1074's last acceptance box asks for): naive syntax 0; syntax with `reflect`, `internal/reflectlite` and `internal/abi` excluded 25, `internal/mutation` among them; the linker 30.
- So the refined syntax rule is workable. S's advantage is narrower than "the fold survives": no false hits from `go/types`' own `Method`/`NumMethod`, and a constant `MethodByName` keeps only the methods of that name (`R_USENAMEDMETHOD`, `cmd/compile/internal/walk/expr.go` `usemethod` and `cmd/link/internal/ld/deadcode.go` at go1.27.3; from the source, not run).
- S also answers per method (is this method kept), where both syntax and `<ReflectMethod>` answer per binary.

`NumMethod` is a gap for S and for today's flip (`d-planned`: both say no-op, `TestCount` fails). `Count` calls `NumMethod` in the package under test, so #1074's syntax rule would catch it (inferred from the issue's rule, not run). That rule is needed next to S.

**#1055 (method ids per reaching test).** S and I are per binary. They can't say which tests reach a type. todd's naming reach found **whole** for `resolving` (74 of 74 tests), because `Mentions` counts a var that names the type, or a type embedding it, as code that runs before every test (`internal/lang/golang/mentions.go` L10-L16). In `internal/mutation` three blank interface assertions do that:
- `var _ lang.Resolver = resolving{}` (`resolve_test.go` L28);
- `var _ lang.Partitioner = partResolving{}` (`wholeparts_test.go` L28), where `partResolving` embeds `resolving`;
- `var _ lang.Preparer = preparing{}` (`setpreamble_test.go` L30), where `preparing` embeds `shardResolving`, which embeds `resolving`.

Measured with the harness: with the first removed, still whole; with the second too, still whole; with all three removed, `Reached` finds **8 of 74** tests. Such a var has no initializer call, so it compiles to nothing at run time (reasoned, not checked in the binary). Exempting `var _ I = T{}` (blank name, a composite literal with no calls) is the change that lets #1055 narrow here.

**#1056 (dirty per use).** `t-helper-body` changes `reportIDs`, which tests use. The map reruns `internal/mutation` whole. `Reached`'s naming half finds 0 of 74 tests: helper callers come from coverage (`covcache.Reaching`), and the harness had none. The linker says "the package binary changed", which is today's per-package answer. Per use needs coverage, not the linker.

**#1051 (unused production code).** S was absent in every importing test binary for:
- an unused function at the end of `judge.go` (I: 0 binaries changed);
- an unused exported function mid-file (I: 14 changed);
- an unused method on `Verdict` at the end (I: 7 changed, from the type's method table);
- the same method in a new file (I: 14 changed);
- a method via an alias (I: 7 changed).

`String()` on `Verdict` was present in 7 binaries; fmt calls it. So S answers #1051's "does any test binary use it" for exported and unexported code alike. The gaps:
- **Assertion-only methods**, as in the test case.
- **Child processes.** `p-cmd-main` changed a string in `cmd/todd/main.go`. I changed only `cmd/todd`'s own test binary. But root's e2e tests build and run `./cmd/todd` (`e2e_test.go` L32), and S/I can't see code that runs in a child process. todd's `AffectedThrough` handles this through the coverage map (`covcache.go` L555-L559, #194).
- **Main packages.** A main package's test binary doesn't link `main.main`, so S can call code "unused" that the real program runs. This is reasoned from how test binaries are built.

**Fallback and StaleBy (by_dir, whole_pkgs).** todd widens a non-body change in `internal/judge` to the 15 packages whose `go list -deps -test` includes it, and `internal/runner` to 16.

| Edit | Binaries changed (I) | Note |
|---|---|---|
| `p-const` (`MaxListed` 10→11) | 14 | |
| `p-var-init` (`ErrCancelled` text) | 16 | |
| `p-field` (a field added to `Verdict`) | 15 | Includes `internal/lang/golang`, whose binary holds no `judge` symbol: the layout reached it through `mutation`/`base` |
| `p-tag` (a json tag) | 7 | A tag lives in the type descriptor, only where reflection can see the type |
| `p-method-old` | 7 | S: absent |
| `p-newfile-method` | 14 | S: absent |
| `p-buildtag-file` (`//go:build spike`) | 0 | |

So for linked code, I selects the same or fewer test binaries than Fallback, and the narrowing (tag, build tag, unused method) is sound **for the default build tags only**. Two misses:
- **Child processes**, as `p-cmd-main`. Fallback's #194 branch covers them through coverage.
- **Other build tag sets**: Q66's known gap, which the linker can't close either.

by_func (`p-body`) is coverage-precise, per test. The linker's 7 binaries are wider.

**Standing lines (#853, #920).** Not run; read only (Q102, Q105). Standing selects the tests that ran a line using a const or var. The linker selects every binary that changed: `p-const` 14, wider. For an embedded file (`p-embed`, `internal/lang/php/parse.php`), two binaries changed: `internal/lang/php` and `cmd/todd`. That is sound per package.

At the edit gate, though, the Go adapter classifies any non-`.go` file as `Other` (`internal/lang/golang/golang.go` L22-L32). So `checkEdit` allows the edit as `other` before any rule runs. The map's by_unseen path through standing reruns the tests later. The `whole=internal/lang/php` in `results.txt` is an artifact of the harness's empty `Map.Unseen`. The edit-gate side is close to open issue #327.

**Q90 and Q95.**
- `t-delete-test`: Q90 forgets the deleted test's units and reruns nothing. The gate judges the edit as a test edit. I changes the package binary, so the linker would rerun what Q90 rightly skips: wider.
- `t-remove-method` (the method `t-method-old` added, removed again): Q90 calls a method non-removable and reruns the package whole. S says it was never in the binary, so the removal can't change a test, except through an assertion. Narrower, with the same caveat.
- Q95's exceptions (`t-var-init`, `t-init`, `t-newfile-import`, `t-blank-import`) all put new code in the binary (`spikeV`, `encoding/xml.Marshal`, `expvar.init`). Same answer. For `t-init`, S finds only `spikeInit`, the helper the `init` calls; the `init` itself has no name S can look up, so todd's classification answers it.

## 3. Cost

| Build (host, 4 cores) | Wall |
|---|---|
| All 30 `-l` test binaries, cold build cache (load 1-2) | 35.1 s (one binary 27 s while it built the `-l` stdlib) |
| All 30 `-l`, warm, nothing changed (load 1-2) | 4.9 s (median 0.6 s per binary) |
| All 30 plain, with a cache cold for plain builds | 49.1 s |
| All 30 `-l` after a test-file edit (load 2-7) | 4.5-6.6 s; the edited package's own binary 2.3-2.6 s |
| All 30 `-l` after a production edit in `judge` or `runner` (load 5-9) | 9-18 s; the changed binaries summed to 19-36 s of 4-way parallel work |
| All 30 plain after `p-const` (load 9-11) | 10.6 s (13 binaries changed) |
| One `-cover -coverpkg=./... -l` binary of `internal/mutation` | 2.1 s, 1.4 s after an edit |
| One `-l` binary of `internal/mutation`, first build (from `go-reachability-tools.md` §6) | 8.1 s, 1.3 s after an edit |

- **The `-l` and plain builds are separate cache entries.** An `-l` check is a second compile of every changed package, on top of the plain build todd's test runs use. The per-binary seconds were taken with 4 builds in parallel.
- **One build can serve both questions for test-file edits.** S and I come from the same binary. For production edits, I is per binary and S is per symbol; both come from the same `-l` build of every importing test binary, which is where the 9-18 s goes.
- **Coverage builds and S.** todd's map builds `go test -c -cover -coverpkg=./...` (`internal/lang/golang/units/main.go` L164). A `-cover -l` build answers S the same way: `Zzunused`, `spikeHelper` and `spikeUnused` were absent and `TestB` present. Its I holds for test-file appends (same content ID as base for `t-helper-end`) but not for production additions, because counters change (`p-unused-end` changed). But the map's build is of another tree (the last green, or after a run), while the #1074 gate asks about the edited tree at a shortcut that otherwise builds nothing. So the gate always costs one `-l` build of the edited package: about 8 s for the first one (`internal/mutation`, measured in `go-reachability-tools.md` §6), 1.3-2.6 s after that. No todd test reads allocation counts or stack frames (no `AllocsPerRun` or `runtime.Caller` in `_test.go`), so `-l` should not change a verdict if it were also used for test runs. That is reasoned, not run.

## 4. Recommendation and order

1. **#1074 first, with S.** The planned syntax rule, refined to skip `reflect`'s own packages, keeps the fold in 25 of todd's 30 test binaries; naive, in 0. S keeps it in 30 and catches testify where it is linked. Use S as a second gate:
   - fold a methoded type only if the flip says noflip **and** none of the added methods is in the edited package's `-l` test binary;
   - otherwise unknown.

   Cost: one `-l` build of one test binary, 2-3 s warm. Read the symbols with `debug/elf`, or `debug/macho` on a Mac. It is structured output, no message text. It is still an embedded stdlib program run through `TODD_EXEC`, as the flip is. Keep the flip (or the type rule from `go-reachability-tools.md` §5) for assertion-only interfaces. Keep #1074's syntax rule as well, for `NumMethod` and non-constant `Method` reads (`d-planned`): with `reflect`'s own packages excluded it is the 25-of-30 rule, and S decides the rest. Alternatively record `NumMethod` as an accepted gap.
2. **#1055 next, unchanged in spirit:** naming reach. First exempt `var _ I = T{}` from "runs before every test". Without that, `resolving` stays whole (74 of 74); with it, 8 of 74. S can add one shortcut: a method that is absent and doesn't flip enters no id. That is the same decision as the fold.
3. **#1056: naming plus coverage.** The linker adds nothing per test.
4. **#1051: S as the use oracle** for unused production functions and methods, exported or not, mid-file or in new files. Two conditions:
   - add the assertion check for methods;
   - for main packages and code that tests exec (#194, #128), trust S only together with the map's cross-process coverage. Otherwise keep today's path.
5. **Keep the rest:**
   - **Q85:** cheaper, and the `-l` binary is blind to inlining directives.
   - **Q112's classification and `Mentions`:** types and consts have no symbol.
   - **Q90 and Q95:** I would undo Q90's forget rule.
   - **Fallback with its #194 branch:** I narrows only linked code under default tags.
   - **Standing lines:** per test, finer than any binary.
6. **Don't adopt I as a gate.** It is sound for linked code, but line shifts, new files and type method tables make it fire rarely. todd's syntactic rules already cover its wins more cheaply. Its one real gain, a narrower importer set for tag-only or method-only production changes, applies only without child-process tests. Revisit with rule B of `export-data-change-rule.md`.

## Limits

- No test ran on todd. The todd rows' soundness is reasoned from what the binary can hold. Only the demo rows have test results.
- The harness reproduces `checkEdit`'s shortcut gate and covcache's change rules, not a full `todd check` (no mutation run, no Before/After results, no #629 reclassification). The map had no units, so by_dir, by_func and `Reached`'s coverage half name dirs and blocks, not tests.
- **Not investigated:**
  - why `t-const-type-end` changed the binary in both builds, while the earlier plain demo kept the same binary for a const and a type appended separately;
  - why a new file with an unused function changes the binary.
- Child-process soundness (#194, #128) is reasoned from `e2e_test.go` L32 and `AffectedThrough`, not measured with a coverage map.
- Timings after the base builds were taken at load 5-11, partly from a guard check in the parent session. Use them as upper bounds.
- macOS (`debug/macho`) and Docker were not tried. Everything ran with go1.27.3 and `CGO_ENABLED=0`.

## See also

[go-reachability-tools.md](go-reachability-tools.md) (the tool survey this follows) · [export-data-change-rule.md](export-data-change-rule.md) (rule B for Fallback) · [linker-reachability-spike/README.md](linker-reachability-spike/README.md) (how to rerun)
