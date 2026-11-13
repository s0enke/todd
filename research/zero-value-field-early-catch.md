# Can tooling catch a newly read struct field that some callers never set, before the slow tests do?

Research run of 2026-11-13. Question: an edit makes a function read a struct field that some callers never set. Can a build, a static analysis or a smarter test order catch it early? The concrete case comes from #557 (branch `557-base-param`, `e3f1735`).
- `runner.Config` gained `Base string` (internal/runner/run.go L28-L30 on the branch). `check.Check` sets `c.Base = "HEAD"` (check.go L44).
- An edit made `result.Before` read `c.Base` instead of `"HEAD"`.
- `TestHeadMapIsOfTheCleanTree` (internal/check/covmap_test.go L19-L37) builds its config with `runner.LoadConfig()` and calls `result.Before` directly, with `Base == ""`. The build passed. The guard found the break only by running the affected tests of internal/check: 279 s of a 452 s check, verdict `refactor-breaks-tests`.

Already known and not repeated here: making `base` a parameter, `go test -failfast`, Q80 and #418. Already covered in other notes: test selection (`papers-test-selection-full-text.md`, `test-result-cache.md`), per-test coverage (`per-test-coverage-go.md`) and slow-test hints (`test-speed-hints.md`).

**Nothing was measured.** Docker was denied in this session, so the exhaustruct run on a small reproduction was not done. Claims about tool behaviour come from their source code and docs.

**Short answer:**

- **Go has no required fields, and the Go team has declined them several times.** The spec gives every variable and every omitted literal field its zero value. Proposals for required fields, non-nil types and default initialisers were closed (2018–2025). The advice each time was "use a constructor function", "don't export the fields", or "better suited to a static analysis tool".
- **Only a change to a signature makes a missed caller fail to build.** Possible signatures:
  - a function parameter;
  - a constructor parameter (`LoadConfig(base)`);
  - a distinct type that only a constructor can fill (`Before` takes a `Based` config).

  Each one breaks every call site that doesn't supply the value. None of them stops a caller from passing `""` or forwarding an unset field. Unexported fields plus a constructor don't help on their own, because `var c T` and `T{}` still compile.
- **No linter found catches this case.**
  - **exhaustruct** (v5.2.0, in golangci-lint v2.15.0) looks only at composite literals. It would flag the literal inside `ConfigFrom` and 7 test literals, but not the 96 `LoadConfig()`/`ConfigFrom()` call sites or the failing test.
  - **staticcheck, go vet and NilAway** have no check for "a field read here may be unset". NilAway tracks only nil values, not `""`.
  - **ruleguard or semgrep:** a rule written for this exact type, field and function, within one function body, would catch the failing test. It is heuristic, and someone has to know the bug to write it.
- **Prior art for "must be set before use" exists, but none of it is for Go:** Java definite assignment for `final` fields, the Checker Framework's Initialization and Called Methods checkers, C# `required`, Rust's E0063, and NilAway's struct-init mode (nil only). No Go tool was found that flags "a field newly read in F is unset at some call site that reaches F".
- **Test order is the cheapest catch that fits a guard, and it doesn't change verdicts.**
  - Run first the tests that reference the changed function. Only 5 tests reference `result.Before`. The one in internal/check is the failing test.
  - Published change-aware prioritisation finds most failures early. Echelon's first group of 6 out of 157 tests found 81 % of known defects. Lexical prioritisation cut the mean time to first failure from 14.3 s to 1.6 s on one Python project. It also beat coverage-based ordering on 6,618 real CI failures.
  - History-based ordering can't help, because a fresh break has no history.

## Findings

### 1. Language and type design

- **Zero value by spec** (high). "When storage is allocated for a variable … and no explicit initialization is provided, the variable or value is given a default value. Each element … is set to the zero value for its type: … `""` for strings". For keyed struct literals: "The element list does not need to have an element for each struct field. Omitted fields get the zero value for that field." ([Go spec, go1.27, The zero value / Composite literals](https://go.dev/ref/spec#The_zero_value))
- **Required fields declined** (high).
  - [#28348](https://github.com/golang/go/issues/28348#issuecomment-442250333) (2018): "Use a constructor function. For extra safety, don't export the fields. This isn't something we need in the language."
  - [#42940](https://github.com/golang/go/issues/42940#issuecomment-737325869) (2020, "ensure exhaustive struct filling"): "better suited to a static analysis tool than to a language change".
  - [#75089](https://github.com/golang/go/issues/75089) (2025, closed as a duplicate): "Go in general has a lot of ways to create the zero values of types. That is incompatible with anything like required fields."
  - [#52100](https://github.com/golang/go/issues/52100) was closed as a duplicate of #28348.
- **Defaults and non-nil types declined** (high).
  - [#32076](https://github.com/golang/go/issues/32076#issuecomment-496694903), default initialisers: a reader "could not rely anymore on the fact that a composite literal `T{}` represents the zero value"; "The conventional way to get a default value for a `T` is to call an initialization function".
  - [#33078](https://github.com/golang/go/issues/33078#issuecomment-542420121), "filled types": a likely decline, with "There is probably something we can do in this area, based on static checking, and perhaps annotations and dynamic checking."
  - [#30177](https://github.com/golang/go/issues/30177) and [#49202](https://github.com/golang/go/issues/49202), nillability: both declined.
- **Composite literal strictness, open** (medium). [#73953](https://github.com/golang/go/issues/73953) asks `vet composite` to require keys for same-package types. A maintainer suggested a per-struct directive instead. It is about keys, not about every field being set.
- **Unexported fields plus a constructor** (inference from the spec). Another package can't name an unexported field. It can still write `var c T`, `T{}` or `new(T)`, and they compile. So this pattern makes a value harder to get wrong, but no compiler stops a zero value. It would also not have caught this case: `LoadConfig()` is the constructor, and it doesn't set `Base`.
- **Making a signature change catch it** (inference). Three designs make a missed caller fail to build:
  - a parameter on `Before`;
  - a parameter on the constructor (`LoadConfig(base string)`), which breaks all 96 call sites in 30 files on the branch;
  - a separate type that `Before` accepts and only a function like `c.At(base)` returns.

  All three are compile-time and cost nothing per check. All three are unsound against an explicit `""`, and against forwarding a field that is still unset (`Before(l, c.Base, root)` moves the hole to the caller). The 8 `runner.Config{…}` literals on the branch would bypass a constructor parameter. exhaustruct could cover those.
- **Functional options don't apply** (medium). Options are for values most callers skip: "Most callers will not need to specify any options" ([Google Go style, variadic options](https://google.github.io/styleguide/go/best-practices)). A required value doesn't fit that pattern (inference).
- **Guaranteed early failure** (inference, with prior art). Several designs fail at the first use with a clear message: `Before` returns a problem `"Base unset"`, or a `Base` type whose zero value panics on use. Kotlin's `lateinit` is the same idea in a language: access before set "throws a specific exception that identifies the uninitialized property" ([Kotlin docs](https://kotlinlang.org/docs/properties.html)). This gives a clearer red reason but not an earlier one. The test still has to run.

### 2. Linters and static analysis

- **exhaustruct only checks composite literals** (high).
  - The visitor registers for `(*ast.CompositeLit)(nil)` only ([missing-fields-visitor.go L41, v5.2.0](https://github.com/GaijinEntertainment/go-exhaustruct/blob/v5.2.0/analyzer/missing-fields-visitor.go#L41)). The README says it "inspects struct literals".
  - It can make just one field required: `-enforce-rx 'pkg\.Config#Base'`, a `//exhaustruct:enforce` directive, or explicit mode.
  - Empty literals are allowed in returns that come with a non-nil error ([README v5.2.0](https://github.com/GaijinEntertainment/go-exhaustruct/blob/v5.2.0/README.md)).
  - Status: v5.2.0 (2026-09-04), active, 213 stars. golangci-lint v2.15.0 bundles `exhaustruct/v5 v5.2.0` ([go.mod](https://github.com/golangci/golangci-lint/blob/v2.15.0/go.mod)).
- **exhaustruct on this case** (high for what it inspects; an inference that was not run). Nothing is built here with a literal at the call site, so it can't see the bug.
  - On the branch it would flag the literal in `ConfigFrom` (run.go L91) and 7 test literals (`internal/mutation`, `internal/testedit`, `internal/runner`). As far as reading shows, none of them reaches `result.Before`.
  - It would not flag `c := runner.LoadConfig()` at covmap_test.go L29.
  - The fix it would push for, setting `Base` in `ConfigFrom`, would hide the bug by choosing a default.
  - Cost: one analysis pass, seconds.
- **staticcheck** (high). No check reports a field read that may be unset on some path. The nearest checks are SA4005 ("Field assignment that will never be observed") and SA5000 (nil map) ([checks list](https://staticcheck.dev/docs/checks/); golangci-lint bundles `honnef.co/go/tools v0.8.2`).
- **go vet** (high). `composite` "checks for unkeyed composite literals" ([pkg doc, x/tools v0.52.0](https://pkg.go.dev/golang.org/x/tools/go/analysis/passes/composite)). `unusedwrite` reports field writes that are never read, the opposite direction ([pkg doc](https://pkg.go.dev/golang.org/x/tools/go/analysis/passes/unusedwrite), medium: checked through its doc summary only).
- **NilAway** (high for scope; low for the trick at the end).
  - It "seeks to help developers avoid nil panics". It is "under active development: false positives and breaking changes can happen" ([README @ccd0056](https://github.com/uber-go/nilaway/blob/ccd005690d1efe88de5ed90d4f51d43e1054c9be/README.md)).
  - `experimental-struct-init` tracks fields across "initializing an empty struct and then calling a function to populate the fields", with "performance penalties and false positives" ([configurations.md](https://github.com/uber-go/nilaway/blob/ccd005690d1efe88de5ed90d4f51d43e1054c9be/docs/configurations.md)). A v2 builds per-package summaries of "parameter reads and writes, result fields consumed by callers" ([structfieldeffects/analyzer.go](https://github.com/uber-go/nilaway/blob/ccd005690d1efe88de5ed90d4f51d43e1054c9be/assertion/function/structfieldeffects/analyzer.go)).
  - This is the closest Go prior art for the needed analysis, but only for nil. A `string` field is outside its scope.
  - Whether a pointer-typed `Base *string` would be caught is an untested inference.
- **go-ruleguard** (medium).
  - It matches gogrep-style patterns with type filters ([README](https://github.com/quasilyte/go-ruleguard)). `Var.Contains` runs a sub-search inside a captured node and is marked "Experimental" ([dsl.go L171-L179](https://github.com/quasilyte/go-ruleguard/blob/711735fb6d1b8f9b07022faae848fad9e091c02f/dsl/dsl.go#L171-L179)).
  - It has no dataflow. Version v0.4.5 (2025-09) ships in golangci-lint.
  - Inference: a rule could match "`$c := runner.LoadConfig()` … `result.Before(…, $c, …)` with no `$c.Base =` between them" in one block. That catches this test. It misses the same config arriving through a helper, as in `headMap` below.
- **Semgrep** (high for scope). Community Edition "can only analyze interactions within a single function". Cross-function analysis is in the paid product ([docs](https://docs.semgrep.dev/semgrep-code/semgrep-pro-engine-intro)). So it can do the same as ruleguard, at the same reach.
- **CodeQL** (medium). Global data flow crosses function boundaries and is "less precise than local data flow" and costlier ([Go data flow guide](https://codeql.github.com/docs/codeql-language-guides/analyzing-data-flow-in-go/)). The page doesn't say whether it tracks struct fields. Building the database needs a full build, which is minutes, not seconds (inference).
- **A custom `go/analysis` pass** (inference; building blocks are high).
  - `buildssa` gives SSA per package ([buildssa.go, v0.52.0](https://github.com/golang/tools/blob/v0.52.0/go/analysis/passes/buildssa/buildssa.go)). Facts can carry per-function summaries across packages, as NilAway does.
  - The pass would compute, for each function returning or taking a `Config`, whether `Base` is definitely written. Then it would check that each value reaching `Before` has it.
  - Known failure modes: fields set conditionally, values stored in maps or interfaces, and reflection. It is unsound or noisy in the way NilAway documents.
  - Build effort: high. Run cost: unknown. No ready-made tool was found.
- **Prior art in other languages** (high).
  - **Java:** "every blank `final` field … must be definitely assigned before the access, or a compile-time error occurs" ([JLS 21 §16](https://docs.oracle.com/javase/specs/jls/se21/html/jls-16.html)).
  - **Checker Framework 4.4.0:**
    - The Initialization Checker "issues an error if the constructor fails to initialize any `@NonNull` field". It "does not currently ensure that primitives or `@Nullable` fields are initialized".
    - The Called Methods Checker "verifies at compile time that your code correctly uses the builder pattern, never omitting a required argument", with built-in Lombok and AutoValue support ([manual](https://checkerframework.org/manual/#initialization-checker)).
    - The builder check was evaluated on over 9 M lines of code, with "a low false positive rate" ([Kellogg et al., ICSE 2020](https://homes.cs.washington.edu/~mernst/pubs/object-construction-icse2020-abstract.html)).
  - **C# 11 `required`:** "The compiler issues an error if the member isn't initialized at all". `[SetsRequiredMembers]` on a constructor turns the check off and is not verified ([docs](https://learn.microsoft.com/en-us/dotnet/csharp/language-reference/keywords/required)).
  - **Rust:** E0063, "A struct's … field was not provided" ([error index](https://doc.rust-lang.org/error_codes/E0063.html)). The `..base` update syntax copies the remaining fields from another value ([reference](https://doc.rust-lang.org/reference/expressions/struct-expr.html)), which is the same hole as a constructor plus assignments (inference).

  All of these check at construction. None follows a value built by a constructor and then changed by assignments to a later use, except the Called Methods Checker. Its "accumulation" of called setters is the nearest model for "`Base` was assigned on every path before `Before`" (inference).

### 3. Test order

- **Change-aware, coverage-based: Echelon** (high, one industrial report). It orders tests into groups that each cover as much of the changed binary blocks as possible.
  - On one Microsoft binary with known defects, it put 157 tests into groups. The first group had 6 tests and "detected 81% of the defects". 13 % were detected by no test.
  - On a large binary (31k functions, 3,128 tests that take 4 days), the analysis took 210 s ([Srivastava & Thiagarajan, ISSTA 2002, MSR-TR-2002-15](https://www.microsoft.com/en-us/research/wp-content/uploads/2016/02/tr-2002-15.pdf)).
- **Change-aware, lexical: Mattis & Hirschfeld** (high for the numbers; faults are seeded). Tests are ranked by the vocabulary they share with the change, on four Python projects.
  - Mean APFD rose from 43.8–63.8 % (untreated order) to 58.6–82.9 % (BM25) and 60.9–84.4 % (precision weighting) (Table 3).
  - Mean time to detect the fault on Requests fell from 14.26 s to 1.55 s with BM25 (Figure 6).
  - "None of our newly proposed strategies outperform tf-idf with respect to the time it takes to find the first failure" ([Programming 2020, 4(3):12](https://programming-journal.org/2020/4/12/)).
- **Change-aware, lexical, real failures: Peng, Shi & Zhang** (high). The data: 2,980 Travis CI jobs with 6,618 real test failures in 123 Java projects.
  - Lexical (IR) ordering "is significantly better than traditional coverage-based techniques". It came close to shortest-test-first on APFDc, the cost-aware metric.
  - Hybrids that add test time and failure history did best.
  - "flaky tests have a substantial impact".
  - The best IR setting had mean APFD 0.752, median 0.844 (Table 2).
  - Coverage was compared only on 565 jobs ([ISSTA 2020](https://par.nsf.gov/servlets/purl/10175526)).
- **Static call graph, change-unaware: Luo et al.** (high; faults are mutants). They ranked tests by how many methods each test reaches in a static call graph, on 58 Java programs.
  - Test-class level: mean APFD 0.790 (additional), against 0.769 for the best dynamic technique.
  - Test-method level: 0.818, against 0.898.
  - "the static techniques outperform the dynamic ones at test-class level" ([TSE 2018, arXiv 1806.09774](https://arxiv.org/abs/1806.09774), Tables V–VI).
  - This ranking ignores the change, so it is not the "callers of F first" idea.
- **History-based: Elbaum, Rothermel & Penix** (high). At Google, a test suite gets priority 1 if it failed within a failure window, was not run within an execution window, or is new ([FSE 2014](https://research.google/pubs/techniques-for-improving-regression-testing-in-continuous-integration-development-environments/)). Inference: `TestHeadMapIsOfTheCleanTree` was neither new nor recently red, so this ordering would not have raised it.
- **todd's lexical option is string matching** (inference). IR ranking compares identifier text. Under the repo's rule (deterministic sources first), it ranks below type-based references and coverage.

### 4. Change impact and affected callers

- **gopls** (high). References "returns the locations of all identifiers that refer to the symbol". It is limited to one build configuration. Call hierarchy excludes dynamic calls, "because it is not analytically practical to detect them". CLI: `gopls references file.go:#offset`, `gopls call_hierarchy` ([navigation docs](https://go.dev/gopls/features/navigation); latest release gopls/v0.24.0).
- **callgraph and VTA** (high). `cmd/callgraph -algo=static|cha|rta|vta -test`. `static` is "static calls only (unsound)", and the algorithms are ordered "by increasing precision" ([main.go L66-L82, v0.52.0](https://github.com/golang/tools/blob/v0.52.0/cmd/callgraph/main.go#L66-L82)). VTA is "sound, modulo use of reflection and unsafe, if the initial call graph is sound" and is "in experimental phase" ([vta pkg doc](https://pkg.go.dev/golang.org/x/tools/go/callgraph/vta)).
- **What references find in this case** (high, by reading the branch). `result.Before` has 10 call sites.
  - **Production, 3 sites:** check.go L154 in `headMap`, check.go L278, and edit.go L27.
  - **Tests, 7 sites, in 5 tests:**
    - in internal/check, only covmap_test.go L37 (`TestHeadMapIsOfTheCleanTree`);
    - in internal/result, `TestStateAffected`, `TestBefore`, `TestBeforeMapFailsOverOlderMap` and `TestBeforeMapTimesOut`. All four get `Base` from the `config()` helper (result_test.go L97-L102).
  - **So "tests that reference the changed function, first"** makes the failing test the only such test in internal/check, and one of 5 overall.
  - **Through `headMap`:** `TestCheckpointHeadMapHasIgnoredFiles` (L110) and `TestCheckpointKeepsHeadMap` (L130) also pass `runner.LoadConfig()` into `headMap`, which calls `Before`. Whether they also failed was not checked. A walk one call level up finds them; a call graph from the test roots finds both groups.
- **"Tests that construct the changed type" is too broad here** (high). There are 96 `LoadConfig()`/`ConfigFrom()` calls in 30 files.
- **No tool found** flags "field newly read in F, unset at a call site that reaches F" (low: absence of evidence after searching golang/go issues, golangci-lint's bundled linters, NilAway, staticcheck, semgrep and CodeQL docs).

## Against this case

| approach | catches this case? | when | cost per check | sound? |
|---|---|---|---|---|
| parameter or constructor parameter or typed config | yes | build | none | for call sites; not for `""` or forwarding |
| exhaustruct (`Config#Base` required) | no; flags 8 other literals | lint | seconds | literals only |
| staticcheck, vet, NilAway | no | lint | seconds | n/a (scope) |
| ruleguard or semgrep rule for this exact case | yes, the direct test; misses via `headMap` | lint | seconds | heuristic, written after the fact |
| custom SSA must-set analysis | likely | lint | unknown | aims for sound, none exists |
| tests referencing the changed function first | yes, 1 of 5 tests (the only one in internal/check) | test | one type-check (inference) | verdict-neutral |
| tests covering the changed function first (HEAD map) | yes, among many check tests | test | none, map exists | verdict-neutral |
| history-based order | no | test | none | verdict-neutral |
| runtime check in `Before` | same time, clearer message | test | none | n/a |

## For todd

Ranked by catch rate against cost for a per-edit guard. All of the test-order items change only how fast a red is found, never the verdict (the allow path still runs every test).

1. **In the after run, start with the tests that reference the changed functions, and stop at the first failure where Q80 allows it.**
   - Deterministic: type information (`types.Info.Uses` over `_test.go` files, or `gopls references`), not text.
   - Here it puts the failing test first in internal/check, instead of somewhere in the whole run.
   - Going one or two call levels up (through `headMap`) widens it cheaply.
   - Measure first: the run time of `TestHeadMapIsOfTheCleanTree` alone against the 279 s.
2. **Then the tests that cover the changed functions in the HEAD per-test map, shortest first.** This is Echelon's idea, and the data already exists (#118). It is less sharp here, because most check tests reach `Before` through `Check`. Peng et al. say to add test time as a tie-breaker.
3. **For todd's own code (prefactors like #557), prefer signatures that break callers over new fields read deep inside.**
   - Use a parameter, a constructor parameter, or a type only one function returns.
   - It is free and found at build time, but it's a coding rule, not a guard feature.
   - #557 itself went parameter-first (`27a0aab`, `eb237e5`) before `Config.Base`.
4. **When a new field must stay, fail loudly at the first read.** For example, `Before` returns a problem "config has no Base". This doesn't make the failure earlier, but the red reason names the cause instead of a git error.
5. **Not worth it now:**
   - exhaustruct as a gate: it misses this case and flags unrelated literals.
   - Per-case ruleguard or semgrep rules.
   - History-based or ML ordering: no history for a fresh break.
   - Lexical IR ranking: string matching.
   - A home-made interprocedural must-set analyzer: high effort, no prior Go tool, precision unknown.

## Open questions

- How long does `TestHeadMapIsOfTheCleanTree` take alone, and how long does it take to type-check internal/check's tests to find the referencing tests? Together they bound the gain of item 1.
- Did `TestCheckpointHeadMapHasIgnoredFiles` and `TestCheckpointKeepsHeadMap` fail too in the 279 s run?
- Across todd's past `refactor-breaks-tests` and `breaks-passing-test` denies, how often was a failing test one that references a changed function directly, or within one or two call levels? That is the catch rate of item 1, minable from the metrics log.
- Does exhaustruct v5.2.0 with `-enforce-rx '…runner\.Config#Base'` report exactly the 8 literals predicted here? This is a cheap Docker run that was blocked in this session.
- Would NilAway's struct-init v2 catch the case if `Base` were a pointer or an interface, and at what cost per package?

Related: #557, #418, Q80, #458, #118, `per-test-coverage-go.md`, `test-result-cache.md`, `papers-test-selection-full-text.md`.
