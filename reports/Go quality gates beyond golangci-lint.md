# Go quality gates beyond golangci-lint: rules inside it first, deadcode next

Most of what todd could still gate already ships in the golangci-lint v2.15.0 image that `make lint` runs. Two of those linters can carry architecture rules:
- **depguard** makes "package X must not import Y" a rule.
- **forbidigo** can forbid a type's field or method outside chosen paths, using type information.

Both report through golangci-lint's exit code and JSON, with no new image and no new pin. Outside golangci-lint, only one tool adds something todd lacks: `golang.org/x/tools/cmd/deadcode`. It finds exported functions that nothing reaches, and `unused` counts those as used. The dedicated architecture tools work, but for one module of about 30 packages they add a second config and image for rules depguard can already express:
- go-arch-lint is maintained, has an image and JSON, and exits 1.
- arch-go is maintained, but its JSON only goes to a file.

godepvis, the tool you named, is not a gate and not a dependency tool. It is a code-smell "roaster" that exits 0 on every finding, abandoned after two days of commits in May 2026, and golangci-lint covers most of its checks.

Two findings matter more than any new tool:
- **The current gate has a blind spot.** With `new-from-merge-base`, a function-level finding counts only if the line where the linter reports it changed. gocognit, gocyclo, cyclop, funlen, maintidx and interfacebloat all report at the declaration. So an edit that pushes an existing function past the threshold, without touching its `func` line, passes.
- **No tool here would have caught the 2026-12-05 modularity review's findings.** Both run through `lang` interfaces and strings, not through imports, and the three "package of a file" copies are a few lines each and differently shaped. The tools can freeze today's healthy import graph, and pin each fix once the refactor lands.

Research date 2026-12-05, primary sources only (repos at the bundled or latest tag, official docs). **Nothing was measured.** `docker run` was denied in this session, so finding counts and run times on todd are open. Claims marked *inference* follow from the source but were not run.

## What the review's findings would need

- **Issue 1, argv edits across `mutation` and the Go adapter.** `mutation` doesn't import `internal/lang/golang` at all. It reaches the adapter through `lang` interfaces (`Resolver`, `Preparer`, `Partitioner`) and edits `[]string` argv. No import rule or afferent/efferent count sees an edge that isn't an import (*inference* from the import lists). Only a symbol-level rule can pin the fix, after the typed run plan exists: forbidigo forbidding the old argv methods outside `golang` (below).
- **Issue 2, "which package owns a file" decided in three places.** The copies (`weakened.go:71`, `testedit.go:108`, `covcache.packageOf`) are one to twelve lines and differ in shape. dupl's threshold in golangci-lint is 150 AST nodes ([reference config L406](https://github.com/golangci/golangci-lint/blob/v2.15.0/.golangci.reference.yml#L406)), so no clone detector pairs them (*inference*). Once `PackageOf` exists, forbidigo can forbid reading `lang.CoverageMap.Packages` outside its owner.
- **What the tools can do:** freeze the shape the code already has. No rule protects it today. Read from the import blocks of a `git archive` of `origin/main` c6e3d36, by text search, not `go list`:
  - `cmd/todd` is the only package that imports the adapters (`cmd/failedtests` imports nothing internal);
  - `judge` imports only `lang`;
  - `lang` imports nothing internal.

## godepvis

[aqylsoft/godepvis](https://github.com/aqylsoft/godepvis), read at v0.0.3:
- **What it does.** It is "Go static analyzer for code smells with MCP integration for AI assistants" (repo description). Despite the name, it draws no dependency graph. The FAQ says it "started as a Go dependency visualizer (go-dep-vis), but evolved into a code analyzer with attitude" ([README L216](https://github.com/aqylsoft/godepvis/blob/v0.0.3/README.md?plain=1#L216)).
- **Checks.** 25 smell types in the source ([sin.go](https://github.com/aqylsoft/godepvis/blob/v0.0.3/internal/domain/sin.go)); the README claims 26. Each file is parsed alone with `go/parser`, with no type information ([analyzer.go L46-L65](https://github.com/aqylsoft/godepvis/blob/v0.0.3/internal/analyzer/analyzer.go#L46-L65)).
  - Five checks are regexes over source lines: secrets, TODO, `SELECT *`, SQL concatenation, and string concatenation in loops ([L680-L684](https://github.com/aqylsoft/godepvis/blob/v0.0.3/internal/analyzer/analyzer.go#L680-L684)).
  - "In a loop" is decided by `strings.HasPrefix(trimmed, "for ")` ([L705](https://github.com/aqylsoft/godepvis/blob/v0.0.3/internal/analyzer/analyzer.go#L705)).
  - It skips any directory named `test`, `testdata` or `mocks` ([collector.go L46-L48](https://github.com/aqylsoft/godepvis/blob/v0.0.3/internal/collector/collector.go#L46-L48)).
- **Gate:** none. "Exit code is 0 even when sins are found (it's a roasting tool, not a linter)", and there is "no ignore mechanism" ([README L228-L236](https://github.com/aqylsoft/godepvis/blob/v0.0.3/README.md?plain=1#L228-L236)). The `--dry` path prints and returns ([main.go L66-L67](https://github.com/aqylsoft/godepvis/blob/v0.0.3/cmd/godepvis/main.go#L66-L67)).
- **Output.** The CLI prints emoji text only. Without `--dry`, it sends the findings to Anthropic, OpenAI or Ollama for prose "roasts", which is non-deterministic by design. `--mcp` serves two MCP tools over JSON-RPC.
- **Maintenance.** 4 commits and 3 tags (v0.0.1 to v0.0.3), all on 2026-05-14 and 2026-05-15, nothing since; 0 stars ([commits](https://github.com/aqylsoft/godepvis/commits/master), [tags](https://github.com/aqylsoft/godepvis/tags)). The README says MIT, but the repo has no LICENSE file, and GitHub reports no licence.
- **Overlap.** Most checks have a golangci-lint counterpart, for example funlen, nestif, interfacebloat, nakedret, gochecknoglobals, gochecknoinits, errcheck, gosec, godox and mnd. Not checked one by one for all 25 (`no_tests`, `time_equal`, `select_star` have no obvious match).

**Verdict:** it fails todd's rules: no exit-code gate, text output, regexes on source. It can be pinned to a tag (v0.0.3), but it was abandoned after two days. What it checks largely overlaps what todd's image already ships.

## Dependency and architecture rules

| | depguard (in golangci-lint) | forbidigo (in golangci-lint) | go-arch-lint | arch-go | go-cleanarch | goda |
|---|---|---|---|---|---|---|
| Version, date | v2.2.1 bundled (2025-03-06); v2.3.0 tagged 2026-10-27 | v2.3.1 bundled | v1.19.3, 2026-11-28 | v2.1.2, 2026-02-03 (pushes to 2026-11-24) | v1.2.1, 2021-02-18 | v0.10.2, 2026-10-13 |
| Rule unit | file glob → import path prefix | identifier, field or method (with `analyze-types`) + import path | component (package globs) → allowed components and vendors | package pattern → allowed or denied imports, contents, function limits, naming | fixed layer names (`domain`, `app`, `interfaces`, `infra`) | set expressions over the import graph |
| "X must not import Y" | yes, direct imports | no (symbols, not imports) | yes, plus DI injections (`deepScan`) | yes, direct imports | only between its four layers | can list it; no verdict |
| Gate | golangci-lint's exit code (default 1, configurable) | same | exit 0 / 1; 1 also on a system error | exit 1 on failure and on a config error | exit 1 if "architecture is not valid" ([README](https://github.com/roblaszczak/go-cleanarch)) | none |
| Structured output | golangci-lint JSON, SARIF, Checkstyle, JUnit… | same | `--json` on stdout | `--json` writes `.arch-go/report.json` | text | text, DOT, templates |
| Changed code only | yes: an import is reported on its import line, so `new-from-merge-base` catches every added import | yes: reported at the use | no | no | no | n/a |
| Docker, pin | todd's existing `golangci/golangci-lint:v2.15.0` | same | image `fe3dback/go-arch-lint:release-v1.19.3`, or `go run …@v1.19.3` | `go run github.com/arch-go/arch-go/v2@v2.1.2` | README says `go install …@latest`; v1.2.1 is the last tag | `go run github.com/loov/goda@v0.10.2` |

- **depguard** checks "if package imports are in a list of acceptable packages".
  - It reads each file's import specs and reports at the import ([depguard.go L67-L80](https://github.com/OpenPeeDeeP/depguard/blob/v2.2.1/depguard.go#L67-L80)). That makes it exact under `new-from-merge-base`: a new import is a changed line.
  - Rules pair file globs (`$test`, negation with `!`) with allow and deny lists of import path prefixes. A trailing `$` makes an entry exact. Globs need a `**/` prefix because "files are matched against absolute paths" ([README at v2.2.1](https://github.com/OpenPeeDeeP/depguard/blob/v2.2.1/README.md)).
  - Strict mode denies everything not allowed. Lax mode allows everything not denied.
  - **Watch out:** enabled without rules, it allows only `$gostd` ([reference L367](https://github.com/golangci/golangci-lint/blob/v2.15.0/.golangci.reference.yml#L367)). That would fail on todd's `yaml.v3` and `go-internal` imports.
  - It sees direct imports only.
- **forbidigo with `analyze-types: true`** rewrites expressions to `<package name>.<type name>.<field or method name>` and matches `pkg` against the full import path ([README at v2.3.1](https://github.com/ashanbrown/forbidigo/blob/v2.3.1/README.md#L37-L38), [reference L647](https://github.com/golangci/golangci-lint/blob/v2.15.0/.golangci.reference.yml#L647)). golangci-lint's `linters.exclusions.rules` takes `path` / `path-except` per linter ([reference L4671](https://github.com/golangci/golangci-lint/blob/v2.15.0/.golangci.reference.yml#L4671)). Together they give "only package X may read field F / call method M", the symbol-level rule both review findings need, type-checked and not text-matched.
- **Nested `internal/` directories** are enforced by the compiler: "Code in or below a directory named "internal" is importable only by code in the directory tree rooted at the parent of "internal"" ([cmd/go docs, go1.26.11](https://github.com/golang/go/blob/go1.26.11/src/cmd/go/alldocs.go#L2809-L2812)). Import cycles are illegal by the spec ([go_spec L8067](https://github.com/golang/go/blob/go1.26.11/doc/go_spec.html#L8067)), so cycle detection needs no tool. For Issue 1 this helps little: the leak runs through exported `lang` interface methods, not through a helper package (*inference*).
- **go-arch-lint** maps packages to components and diffs the import graph against `mayDependOn` / `canUse` ([README](https://github.com/fe3dback/go-arch-lint/blob/v1.19.3/README.md), [syntax](https://github.com/fe3dback/go-arch-lint/blob/v1.19.3/docs/syntax/README.md)).
  - Its JSON lists dependency warnings, files that match no component, and deepScan warnings ([opr_check.go](https://github.com/fe3dback/go-arch-lint/blob/v1.19.3/internal/models/opr_check.go)).
  - `deepScan` (on by default in schema v3) finds methods that take an interface and flags implementations injected from a component the receiver may not depend on ([checker_deepscan.go](https://github.com/fe3dback/go-arch-lint/blob/v1.19.3/internal/services/checker/checker_deepscan.go)). todd's ports-and-adapters wiring hands `golang.Go` to `check` from `cmd/todd`, so deepScan would likely flag that intended injection unless `check` may depend on the adapters (*inference*).
  - deepScan runs on one worker ("8 workers will scan with same speed that have 1", same file).
  - Exit 1 covers both found warnings and system errors ([cli.go](https://github.com/fe3dback/go-arch-lint/blob/v1.19.3/internal/app/cli.go#L27-L38)). Only the JSON tells them apart.
- **arch-go** has dependency, contents ("only interfaces"), function (max parameters, lines) and naming rules. It also has thresholds: the share of rules met, and the share of packages that at least one rule covers ([README at v2.1.2](https://github.com/arch-go/arch-go/blob/v2.1.2/README.md)).
  - It checks direct imports (`pkg.PackageData.Imports`, [verifications.go](https://github.com/arch-go/arch-go/blob/v2.1.2/internal/verifications/dependencies/verifications.go#L63-L96)).
  - It exits 1 on a failed check and also on a config error ([cmd/root.go L56-L92](https://github.com/arch-go/arch-go/blob/v2.1.2/cmd/root.go#L56-L92)).
  - `--json` writes into the project tree. In todd's container that file would be root-owned (*inference*).
- **go-cleanarch** needs layer directories with fixed names and has had no release since 2021 ([README](https://github.com/roblaszczak/go-cleanarch)). It doesn't fit todd's layout.
- **goda** is an analysis toolkit (graph, list, reach, cut, weight). Its README warns that "the exact syntax of the command line arguments has not yet been finalized" ([README](https://github.com/loov/goda/blob/v0.10.2/README.md)). It has no verdict, so a gate would test whether its text output is empty. For a graph, todd already prefers `go list -deps -json` (see [Architecture diagrams checked against the code](Architecture%20diagrams%20checked%20against%20the%20code.md)).
- **Also in golangci-lint:**
  - revive's `imports-blocklist` is a deny list with no file scoping ([RULES_DESCRIPTIONS at v1.17.1](https://github.com/mgechev/revive/blob/v1.17.1/RULES_DESCRIPTIONS.md#imports-blocklist)).
  - gomodguard guards modules, not packages. Its v1 is deprecated since v2.12.0 in favour of `gomodguard_v2` ([builder_linter.go L409-L417](https://github.com/golangci/golangci-lint/blob/v2.15.0/pkg/lint/lintersdb/builder_linter.go#L409-L417)). todd has two direct dependencies, so there is little to guard.
  - A todd-specific `go/analysis` check can be built into a custom binary with `golangci-lint custom` ([module plugins](https://github.com/golangci/golangci-lint/blob/v2.15.0/docs/content/docs/plugins/module-plugins.md)). That costs a build step and a second binary to pin.

## Coupling metrics

The only Go tool found for Martin's package metrics (Ca, Ce, instability, abstractness, distance from the main sequence) is [fdaines/spm-go](https://github.com/fdaines/spm-go):
- **Output:** JSON, CSV or console, but no threshold and no failing exit code.
- **Maintenance:** last commit 2023-06-16.
- **Abstractness:** it redefines it as "structs and interfaces" over "functions and methods".

go-arch-lint's `graph` and goda draw the graph but don't score it. For todd's findings these metrics would show nothing anyway: the coupling in question has no import edge. **Not a fit.**

## Complexity and smell linters in golangci-lint v2.15.0, not enabled yet

todd enables `dupl`, `gocognit` and `gocyclo` on top of the defaults (errcheck, govet, ineffassign, staticcheck, unused). Names, descriptions and versions below are from the [v2.15.0 linter registry](https://github.com/golangci/golangci-lint/blob/v2.15.0/pkg/lint/lintersdb/builder_linter.go) and [linters_info.json](https://github.com/golangci/golangci-lint/blob/v2.15.0/docs/data/linters_info.json).

| Linter | Catches | Default | Reports at | False positives, per its source |
|---|---|---|---|---|
| `unparam` | unused params and results, a param that always gets the same value, a result that is always the same | exported funcs skipped (`check-exported: false`) | the param or result ([check.go L608-L679](https://github.com/mvdan/unparam/blob/2fa3d841b0c8/check/check.go#L608-L679)) | ignores stubs, interface implementations and func-type matches; "False positives can still occur by design" ([README](https://github.com/mvdan/unparam)). The reference config says to set `check-exported` "if no external program/library imports your code" ([L4263](https://github.com/golangci/golangci-lint/blob/v2.15.0/.golangci.reference.yml#L4263)), which holds for todd's `internal/` |
| `iface` | interface pollution: `unused`, `unusedmethod`, `identical`, `opaque` (returns an interface but only one concrete type), `unexported` | only `identical` | `identical`: the interface declaration ([identical.go L142](https://github.com/uudashr/iface/blob/v1.5.3/identical/identical.go#L142)); the others not checked | per package only ([README](https://github.com/uudashr/iface)) |
| `nestif` | deeply nested `if`s, scored on the cognitive-complexity rules | 5 | the outermost `if` ([nestif.go L73](https://github.com/nakabonne/nestif/blob/v0.3.1/nestif.go#L73)) | not documented |
| `funlen` | lines and statements per function | 60 lines, 40 statements | the function name ([funlen.go L48-L55](https://github.com/ultraware/funlen/blob/v0.2.0/funlen.go#L48-L55)) | not documented |
| `cyclop` | cyclomatic complexity, plus an optional package average | 10; average off ([reference L306](https://github.com/golangci/golangci-lint/blob/v2.15.0/.golangci.reference.yml#L306)) | the function ([analyzer.go L70](https://github.com/bkielbasa/cyclop/blob/v1.2.3/pkg/analyzer/analyzer.go#L70)) | duplicates gocyclo except for the package average |
| `interfacebloat` | methods per interface | 10 | the interface ([analyzer.go L52](https://github.com/sashamelentyev/interfacebloat/blob/v1.1.0/pkg/analyzer/analyzer.go#L52)) | `lang.Language` has 22 methods (counted in the source), so it is flagged as debt |
| `maintidx` | maintainability index (cyclomatic, Halstead, lines) | under 20 | the function ([maintidx.go L44](https://github.com/yagipy/maintidx/blob/v1.0.0/maintidx.go#L44)) | "an experimental value, so don't expect too much from it" ([README](https://github.com/yagipy/maintidx)) |
| `nakedret` | naked returns in long functions | 30 lines | not checked | narrow |
| `ireturn` | functions returning interfaces | accepts `error`, empty, anonymous and stdlib interfaces | not checked | todd's adapters and fakes return `lang` interfaces by design, so expect noise (*inference*) ([README](https://github.com/butuzov/ireturn)) |
| `gocritic` | stable default set: mostly bug patterns (`dupBranchBody`, `dupSubExpr`, `badCond`…) plus style | the stable list ([reference L843](https://github.com/golangci/golangci-lint/blob/v2.15.0/.golangci.reference.yml#L843)) | the expression | experimental and opinionated checks are opt-in |
| `revive` | revive's own default rule set (golint-style); opt-in `argument-limit` (8), `function-result-limit` (3), `max-control-nesting` (5), `cognitive-complexity`, `function-length` | defaults only ([reference L2603](https://github.com/golangci/golangci-lint/blob/v2.15.0/.golangci.reference.yml#L2603)) | varies | its complexity rules overlap gocognit, gocyclo and funlen ([rules](https://github.com/mgechev/revive/blob/v1.17.1/RULES_DESCRIPTIONS.md)) |

**Cost.** No tool documents run times. The only cost signal is golangci-lint's own `isSlow` flag in `linters_info.json`, set for linters that need type information:
- **Slow:** unparam, iface, ireturn, gocritic, revive, forbidigo, and `unused`, which todd already runs.
- **Not slow (syntax only):** depguard, nestif, funlen, cyclop, interfacebloat, maintidx, nakedret, gocognit, gocyclo and dupl.

Since `unused` already loads types, the slow ones likely add analysis time but no second load (*inference*).

## The `new-from-merge-base` blind spot

- **How the filter works.** golangci-lint's diff processor keeps an issue only if `checker.IsNew(file, issue.Line())` ([diff.go](https://github.com/golangci/golangci-lint/blob/v2.15.0/pkg/result/processors/diff.go)). revgrep v0.8.0 returns true only when that exact line is in the diff, or for any line of a changed file with `WholeFiles` ([revgrep.go L65-L89](https://github.com/golangci/revgrep/blob/v0.8.0/revgrep.go#L65-L89)). The FAQ says the same: "If an issue is not reported as the same line as the changes then the issue will be skipped. … use the option `--whole-files`" ([faq.md](https://github.com/golangci/golangci-lint/blob/v2.15.0/docs/content/docs/welcome/faq.md)).
- **Where the linters report.** gocognit reports at `fn.Pos()`, the `func` keyword ([gocognit.go L117](https://github.com/uudashr/gocognit/blob/v1.3.0/gocognit.go#L117), used by golangci-lint at [gocognit.go L68](https://github.com/golangci/golangci-lint/blob/v2.15.0/pkg/golinters/gocognit/gocognit.go#L68)). So does gocyclo ([analyze.go L140](https://github.com/fzipp/gocyclo/blob/v0.6.0/analyze.go#L140)), and so do cyclop, funlen, maintidx and interfacebloat (links above).
- **Consequence (*inference*, not run).** Two edits pass todd's gate today:
  - an edit to the body of an existing function that lifts its cognitive complexity from 25 to 40;
  - a 23rd method on `lang.Language`.
- **The options:**
  - **`issues.whole-files: true`:** any touched file then reports all its findings. The seven gocognit debt functions in #625 would then block every edit to their files until each is refactored.
    - **Doc/source mismatch:** the reference config says `whole-files` "requires new-from-rev or new-from-patch" ([L4900](https://github.com/golangci/golangci-lint/blob/v2.15.0/.golangci.reference.yml#L4900)). But `diff.go` passes it to revgrep alongside `MergeBase`, and revgrep applies it to any changed file. So it should work with `new-from-merge-base` too (read from source, not run).
  - **Keep line mode and accept the gap.**
  - **Have todd widen the window itself.** It would keep an issue when the changed lines fall inside the function's span. The issue JSON has an optional `LineRange` ([issue.go L28-L30](https://github.com/golangci/golangci-lint/blob/v2.15.0/pkg/result/issue.go#L28-L30)), but the gocognit wrapper sets only `Pos`. So todd would likely need the span from its own AST.

## Dead code: `deadcode` vs `unused`

- **`unused`** (staticcheck v0.8.2, bundled) treats exported functions, types, variables and constants as used ([unused.go L49-L58](https://github.com/dominikh/go-tools/blob/v0.8.2/unused/unused.go#L46-L60)). In todd, almost every function that crosses a package boundary is exported from an `internal/` package, so an exported function no one calls is invisible to it.
- **`deadcode`** ([x/tools v0.53.0](https://github.com/golang/tools/blob/v0.53.0/cmd/deadcode/doc.go)) builds an RTA call graph from every `main` package. In todd those are `cmd/todd`, `cmd/failedtests`, `internal/lang/golang/units` and `internal/lang/golang/standing`. It reports unreachable functions only, not types, variables or constants.
  - **`-test`** adds test executables as roots. Without it, production functions only tests call are reported too, a direct "test-only production code" signal.
  - **Build configuration:** results hold for one GOOS/GOARCH/tags setting. todd's `php` tag is on test files only, so it matters only with `-test`.
  - **Output:** `-json` prints `[{Path, Funcs:[{Name, Position, Generated, Marker}]}]`.
  - **Exit code:** it exits 0 when it finds dead code; non-zero only on load errors, through `log.Fatal` ([deadcode.go](https://github.com/golang/tools/blob/v0.53.0/cmd/deadcode/deadcode.go)). The gate is therefore "the decoded JSON holds at least one package", a structured check, not a text match.
    - With no findings it likely prints `null`, not `[]`: the result is a nil `var packages []any` that only gets appended to ([L326-L370](https://github.com/golang/tools/blob/v0.53.0/cmd/deadcode/deadcode.go#L326-L370)). Decode it rather than compare strings.
  - **Scope:** no changed-code mode, but each entry has a position, so todd can filter by changed files.
  - **Docker:** x/tools v0.53.0 needs Go 1.26.0, which todd's `golang:1.26-bookworm` has. Run it as `go run golang.org/x/tools/cmd/deadcode@v0.53.0`, as `make vuln` runs govulncheck.
- **Why it matters here.** Q102 says "a declaration nothing uses is ignored … dead code is a linter's job". `unused` covers that job only for unexported code.

## What fits todd

1. **Decide on the blind spot in today's gate** (zero cost: one setting or an accepted gap). Either `whole-files: true` once the #625 debt is cleared, or record the gap as a known limit. It decides whether every function-level linter below means what it says.
2. **depguard rules for today's import graph** (zero new tools; a `.golangci.yml` edit).
   - The rules:
     - `cmd/todd` is the only importer of `lang/golang`, `lang/php` and `lang/toy` (non-test files);
     - `judge` allows only `$gostd` and `internal/lang$` (strict);
     - `lang` imports nothing from the module.
   - **Why it fits:** deterministic, configured as data, and it reports at the import line, so `new-from-merge-base` is exact for it. Exit code and JSON come through the pinned image.
   - **Untested:** the sketch hasn't run against todd. It covers the first two rules; the third is one more strict rule on `**/internal/lang/*.go` allowing only `$gostd` (`lang` has no third-party imports today).

   ```yaml
   linters:
     enable: [depguard]
     settings:
       depguard:
         rules:
           core-no-adapters:
             list-mode: lax
             files: ["**/internal/**/*.go", "!$test", "!**/internal/lang/golang/**", "!**/internal/lang/php/**", "!**/internal/lang/toy/**"]
             deny:
               - {pkg: github.com/s0enke/todd/internal/lang/golang, desc: core reaches adapters only through lang}
               - {pkg: github.com/s0enke/todd/internal/lang/php, desc: core reaches adapters only through lang}
               - {pkg: github.com/s0enke/todd/internal/lang/toy, desc: core reaches adapters only through lang}
           judge-only-lang:
             list-mode: strict
             files: ["**/internal/judge/*.go", "!$test"]
             allow: [$gostd, github.com/s0enke/todd/internal/lang$]
   ```
3. **forbidigo with `analyze-types` to pin each review fix as it lands**, not before.
   - **After `PackageOf`:** forbid `^lang\.CoverageMap\.Packages$` (`pkg: ^github.com/s0enke/todd/internal/lang$`) outside its owner and the adapters, using `exclusions.rules` by `path`.
   - **After the typed run plan:** forbid the argv-editing interface methods outside `internal/lang/golang`.
   - **Why it fits:** type information, not text; same image and exit code. It is the only candidate that sees symbol-level coupling.
   - **Caveat:** a text search finds `.Packages` reads in about ten production files, some of them deliberate dir-keyed uses. The exclusion list is a design decision.
4. **`deadcode -test -json` as its own make target** (one new `go run …@v0.53.0` pin; gate on a non-empty JSON array).
   - **Why it fits:** it covers the exported-dead-function gap Q102 hands to "a linter", which `unused` cannot see.
   - **Cost:** it has no new-code mode, so either start at zero findings or filter positions by changed files. Run time on todd is unmeasured; it type-checks and builds SSA for the whole program.
5. **`unparam` with `check-exported: true`, and `iface` with all five analyzers.**
   - **Why they fit:** they target speculative generality, the "no flexibility that wasn't requested" rule in CLAUDE.md: parameters that always get the same value, interfaces with one implementation or unused methods.
   - **Line mode is partial:** unparam reports at the parameter or result, so it fires when the signature line changes, not when a new call site makes a parameter constant. iface's `identical` reports at the interface declaration.
   - **Order:** enable them after a one-off count of their findings, which this session couldn't run.
6. **Optional:**
   - **`nestif`:** it reports at the outer `if`, so line mode catches a new nested block more often than a function-level linter does.
   - **`funlen`:** it carries information next to complexity (see the earlier research).
   - **Skip:** `cyclop` (duplicates gocyclo), `maintidx` (its own README calls it experimental), `ireturn` (fights the adapter design) and revive's complexity rules (duplicates).
7. **Not recommended:**
   - **godepvis:** no gate, LLM output, not maintained.
   - **go-cleanarch:** fixed layer names, 2021.
   - **spm-go:** no gate, 2023.
   - **goda:** no verdict, CLI not final.
   - **go-arch-lint / arch-go:** they work and gate. For one module, though, they duplicate depguard with a second config, pin and image. They become worth it if todd wants "every package must belong to a component or rule": go-arch-lint's unmatched-files list, or arch-go's package-coverage threshold. go-arch-lint is the better of the two: stdout JSON and an official pinned image.

## Gaps this closes, and what stays open

This report closes these gaps from [research/go-fitness-functions-dup-complexity.md](../research/go-fitness-functions-dup-complexity.md):
- import and architecture rules (depguard, go-arch-lint, arch-go, go-cleanarch, gomodguard, `internal/`);
- Martin's metrics: only spm-go, and it has no gate;
- cycle detection: the spec forbids import cycles;
- interfacebloat, nestif, funlen and maintidx;
- golangci-lint's `new-from-*` semantics: line-exact, plus `whole-files`.

Still open:
- **Counts and run times on todd:** findings per candidate linter, deadcode's list, and the cost of each tool on a cold and a warm cache. A run of the config above on a `git archive origin/main` copy, with JSON output and `max-issues-per-linter: 0` / `max-same-issues: 0`, settles them.
- **The blind spot needs one demonstration:** grow a function's body past the threshold on a scratch branch and run with and without `whole-files`.
- **forbidigo and composite literals:** whether it also matches `lang.CoverageMap{Packages: …}` composite-literal keys was not checked.
- **Evolutionary-architecture fitness functions** remain unaddressed.
