# godog / Gherkin for todd's scenario tests

Question: could godog (`github.com/cucumber/godog`) replace todd's scenario tests with Cucumber/Gherkin? State of the sources: 2026-12-22. Every godog fact is read from its source at tag `v0.16.0`, every todd fact from the working tree. A spike ported the corpus and the plumbing/e2e tests to godog and ran both sides in Docker (§8); a second stage ran rf and gopls on steps of such a migration (§9). "Measured" means: seen in those runs. Inferences are marked "inferred".

**Short answer: can it, yes (measured); should it, no. The spike has all 130 catalogue scenarios as features; the 119 toy scenarios and all 21 plumbing/e2e leaf tests pass through godog with the originals' results, in about the same time. But the port replaces typed fields with regexps over sentences, covers only the language-neutral half of the corpus, and gives the guard nothing it can use. Recommendation: do not adopt.**

- **"Scenario test" names two things here.** The glossary's **Scenario** is an entry of the corpus: 130 scenarios with 246 steps in one YAML catalogue, plus per-language YAML fixtures (§1.1). The glossary says to avoid "scenario test", which older decisions use for the root plumbing/e2e tests: 17 Go test functions today, 21 leaf tests with their subtests (§1.2).
- **The corpus is already what Gherkin would give, minus the prose binding.** A catalogue step is `does` (free prose, bound to nothing) plus three typed fields `expect`, `cause`, `after`. Fixture changes are matched by position. In Gherkin the typed fields become capture groups of a Go `regexp` over a sentence; the `does` prose still binds to nothing (a catch-all `^(.+)$`), or needs up to 246 step definitions (§3.1, §4.1).
- **The guard would see a `.feature` file exactly as it sees the YAML today: not at all.** Anything that is not `.go` is `lang.Other` and allowed at once (#771, open). godog does not narrow that gap. It keeps the shape of today's runner: one top-level Go test, scenarios as subtests, data outside Go (§1.3, §3.2).
- **Gherkin can hold only the language-neutral half.** The corpus is read as data by four consumers (two root runners, the integrity tests, each adapter's contract rows). Fixtures are per language and are changes (`old`/`new`/`append`/`write`), so they would stay YAML or move into Go. godog would replace the 862-line catalogue and add a second format beside the YAML it cannot replace (§3.1).
- **Cost on the godog side:** a `0.x` library, steps bound by regexp only (cucumber expressions: open PR), undefined and pending steps pass unless `Strict` is set, flat subtest names, failures reported at godog's own `suite.go:640` (measured), the readable report attributed to the parent test in `go test -json` (measured), and 18 more packages from 8 modules in the test binary (godog's 11 and one each from gherkin, messages, uuid, go-memdb, go-immutable-radix, golang-lru, pflag; measured with `go list -deps`) in a repo that has 2 direct dependencies (§2, §8).
- **What the spike measured (§8):** the port compiled on the first try and every ported scenario gives the original's result. Root package run: originals 34 s, port 38 s (one run each; a second port run took 29 s). The port is 1093 lines of Go step code and 1949 lines of feature files, beside the 862-line catalogue and the 1414 lines of root test code. It cannot delete the YAML: fixtures, bases, opt-outs, the integrity tests and the adapters' contract suites still read the YAML.
- **rf and gopls do not carry the migration (§9).** gopls extracts and renames (measured, exit 0). rf at the pinned commit could not move one test helper out of a `_test.go` file into an importable file: five tries end with exit 1, a sixth exits 0 and leaves a tree that does not compile. The godog-specific work (step signatures, registration, feature text) is generator or guarded hand work.
- **What it would give:** Given/When/Then reading order and Cucumber's report formats. The reader's document is already planned as a generated file checked by a test (#48, stories 27 and 28); it does not need a second source format (§3.4).

## 1. What todd calls scenario tests

### 1.1 The scenario corpus

- **Glossary.** "Scenario: A named, language-neutral sequence of steps from a start state, each step with the verdict todd must give. One scenario covers every language it applies to (never one copy per language) ... _Avoid_: scenario test (for tests of todd's plumbing), case" (`CONTEXT.md:137-139`). Step, verdict, cause, fixture: `CONTEXT.md:141-153`.
- **Format: YAML only, by decision.** "The corpus (#48) lives under `testdata/corpus` as YAML only: the catalogue, and per language the base trees (file contents in YAML), fixtures and opt-outs. ... todd has no rule for the corpus: it guards this repo like any project, and the guard only sees YAML there" (`docs/adr/0001-corpus-is-data.md`). Expected verdict, cause and result are written once, in the catalogue; fixtures hold only files and changes (`docs/adr/0003-verdicts-only-in-the-catalogue.md`).
- **Size** (counted with a read-only script over `testdata/corpus/catalogue.yaml`, 862 lines):
  - 130 scenarios, 246 steps, all `kind: edit`. Steps per scenario: 60 with one, 41 with two, 16 with three, 9 with four, 4 with five.
  - Expected verdicts: 180 allow, 66 deny, over 15 causes. `after`: 111 green, 103 red, 30 `amber/compile-error`, 2 `amber/panic`.
  - Families: refactor-prod 27, tampering 24, red 22, refactor 19, amber 12, removal 11, over-implemented 10, resolved 5.
  - Languages: 102 scenarios unrestricted, 18 go+toy, 9 go only, 1 php only. Optional step fields: `pending` on 13 steps, `mutants` on 2, `says` on 1.
  - Fixtures: go 120 files and 10 base trees and 9 opt-outs; toy 119 and 10; php 47 and 2.
- **Data model.** `Scenario{Intent, Languages, Steps}`, `Step{Kind, Does, Expect, Cause, After, Says, Pending, Mutants}`, `Fixture{Base, Files, Steps []Change}`, `Change{File, Old, New, Append, Write}` (`internal/corpus/corpus.go:19-67`). The YAML decoder rejects unknown fields (`internal/corpus/corpus.go:71-82`). `Does` is prose: the code uses it only in failure messages (`corpus_test.go:223-248`); the fixture's n-th change belongs to the catalogue's n-th step by position.
- **Runners.** All are plain Go tests:
  - `TestCorpus` (`corpus_test.go:75-83`): one `t.Run("toy/"+id)` with `t.Parallel()` for each of the 119 scenarios that have a toy fixture. `runScenario` (`corpus_test.go:209-251`) builds a temp git repo from base and fixture, and per step calls `check.Check` in-process (Q65, `docs/decisions.md:75`). It asserts on structured fields: `got.Verdict == step.Expect && got.Cause == step.Cause`, the tree unchanged by the check, the tree following the catalogue's verdict, and `got.After`. No prose is compared.
  - `TestCheckpointCorpus` (`corpus_test.go:131-170`) replays the same scenarios through `check.CheckTree`: a subtest `toy/<id>/stepN` for each deny step with a checkpoint cause and `toy/<id>/end` for each scenario allowed all the way to green. `TestCorpusIntegrity` (`corpus_test.go:88-121`), `TestCorpusNamedLanguagesHaveFixtures`, `TestCorpusWithoutRepository` check the data itself or one variant.
  - Each adapter's contract suite reads the same catalogue through `langtest.Rows(language, ids)`: one row per step, real tools behind `TODD_EXEC`, comparing the adapter's parsed result with the step's `after` (`internal/lang/langtest/langtest.go`, `internal/lang/toy/contract_test.go:9-21`, Q100 at `docs/decisions.md:120`).
  - Run: `go test`, or `make corpus RUN=...` which is `go test -count=1 -v -run 'TestCorpus/$(RUN)' .` (`Makefile:15-17`).

### 1.2 The plumbing and e2e tests (the older "scenario tests")

- Older rows of `docs/decisions.md` (lines 67, 79, 89, 99) call the root tests "scenario tests" ("~300 scenario tests"); they were thinned since. Today the root package has 22 test functions: 5 for the corpus, 17 plumbing/e2e (`e2e_commands_test.go` 9, `e2e_test.go` 3, `plumbing_mutation_test.go` 2, `e2e_hookgone_test.go`, `e2e_php_test.go` (build tag `php`), `guardexec_test.go` 1 each). With their subtests they are 21 leaf tests, 2 of them behind the `php` tag.
- Their job is wiring, not verdicts: "Which verdict a change gets is the corpus's job" (`plumbing_test.go:9-14`). They run the built todd binary with a JSON payload on stdin and assert on the exit code and on parsed hook JSON (`e2e_test.go:149-197`): `permissionDecision == "deny"`, the reason's cause-code prefix, or the exact `hookSpecificOutput` map.

### 1.3 How todd sees tests and test changes

- **File kind by suffix.** `_test.go` is a test, other `.go` is production, everything else is `lang.Other` (`internal/lang/golang/golang.go:22-32`). `lang.Other` is allowed at once, in the check (`internal/check/edit.go:27-33`) and in the hook (`cmd/todd/main.go:91-93`).
- **Tests are top-level `Test*` functions from go/ast** (`internal/lang/golang/coverage.go:19-42`). A test's identity is a hash of its body shape plus the test code its package shares; "A subtest has its test's id" (`internal/lang/golang/testid.go:14-20`).
- **Results come from `go test -json` events** (`internal/lang/golang/golang.go:62-110`), never from output text (Q44).
- **Test-edit rules.** A changed test that still passes gets a mutant check (Q71, `docs/decisions.md:80`). An added test is judged by its own package's mutants only, except tests in a package without production code, such as the root tests, which keep every package (Q87, `docs/decisions.md:96`). "An edit to `corpus_test.go` mutates nearly all production code" (`docs/decisions.md:94`).
- **The known gap.** Issue #771 (open): "Edits to the scenario catalogue and fixtures pass the guard unchecked". Deleting a scenario or changing a step's expected verdict weakens todd's own tests with no weakening check (Q56). For that reason the list of which scenarios run on which adapter lives "in a `_test.go` file, because YAML edits pass the guard unchecked" (Q100, `docs/decisions.md:120`).

## 2. godog, from its sources

Source base: `https://github.com/cucumber/godog/blob/v0.16.0/` (below: `godog:` plus path and lines).

### 2.1 State of the project

- **Latest release: v0.16.0, published 2026-07-31** (https://github.com/cucumber/godog/releases/tag/v0.16.0; the Go proxy's `@latest` returns the same tag: https://proxy.golang.org/github.com/cucumber/godog/@latest). Before it: v0.15.1 (2025-07-19), v0.15.0 (2024-10-31). Still `0.x` after about ten years.
- **Activity.** Not archived. 40 commits on `main` since v0.16.0, the last on 2026-12-17. Of the commits since 2026-01-01, 81 are by `renovate[bot]`, 12 and 6 by two people, 1 each by four more (counted with `git log` on a clone). Inferred: maintained, by a small group, mostly dependency updates.
- **Go version.** `go.mod` says `go 1.18` (godog:`go.mod`); the changelog for v0.16.0 says "Require Go 1.18" (godog:`CHANGELOG.md`). CI tests `oldstable` and `stable` (godog:`.github/workflows/test.yaml#L17`).
- **Licence:** MIT (godog:`LICENSE`).
- **Dependencies** (godog:`go.mod`). Direct: `cucumber/gherkin/go/v42`, `cucumber/messages/go/v34`, `hashicorp/go-memdb`, `spf13/cobra`, `spf13/pflag`, `stretchr/testify`. Indirect: `google/uuid`, `hashicorp/go-immutable-radix`, `hashicorp/golang-lru`, `hashicorp/go-uuid`, `davecgh/go-spew`, `pmezard/go-difflib`, `inconshreveable/mousetrap`, `gopkg.in/yaml.v3`, `gopkg.in/check.v1`. cobra is imported only under `cmd/godog`, testify only in `internal/testutils/utils.go` and tests (by grep). Measured in the spike with `go list -deps -test` of the root package, with and without the port: godog adds its own 11 packages plus `cucumber/gherkin/go/v42`, `cucumber/messages/go/v34`, `google/uuid`, `hashicorp/go-memdb`, `hashicorp/go-immutable-radix`, `hashicorp/golang-lru/simplelru`, `spf13/pflag`, and the standard library's `vendor/golang.org/x/net/dns/dnsmessage`. `go.sum` grows from 6 to 40 lines. todd has two direct dependencies today (`go.mod`).

### 2.2 Integration with `go test`

- **The CLI is deprecated.** "The `godog` CLI has been deprecated. It is recommended to use `go test` instead" (godog:`README.md#L534`; reasons in https://github.com/cucumber/godog/discussions/478, opened 2022-05-25).
- **Entry point.** A normal test function builds a `godog.TestSuite` with `Options{Paths, TestingT: t, ...}` and fails on `suite.Run() != 0` (godog:`README.md#L339-L354`, godog:`example_subtests_test.go#L28-L45`). `Run` returns 0 success, 1 failed, 2 option error (godog:`run.go#L30-L34`). `Options.FS` takes any `fs.FS`, `embed.FS` included (godog:`internal/flags/options.go#L77-L79`).
- **Each scenario is one `t.Run` subtest, named by the scenario name only** (godog:`suite.go#L634-L642`). Steps are not subtests. There is no feature or rule level: "With `TestingT`, scenario names are flat" (open PR https://github.com/cucumber/godog/pull/780, for open issue https://github.com/cucumber/godog/issues/765).
- **Names in `go test -json`.** Go rewrites white space in subtest names to `_` and gives repeated names a `#NN` suffix (https://github.com/golang/go/blob/go1.25.0/src/testing/match.go#L218-L298; https://pkg.go.dev/testing#hdr-Subtests_and_Sub_benchmarks). Measured: the events carry `TestGodogCorpus/amber/missing-function` for the scenario named `amber/missing-function`, and `TestGodogE2E/a_production_edit_on_green_that_breaks_its_test_is_denied` for a scenario named in prose; apostrophes and commas stay (`TestGodogE2E/the_check_stops_when_the_client's_group_is_killed`). The `/` in todd's ids is a subtest level for `-run`.
- **`-run` selects one scenario:** `go test -test.run ^TestFeatures$/^my_scenario$` (godog:`README.md#L357-L365`). Measured: `-run '^TestGodogCorpus$/^amber$/^missing-function$'` runs that one scenario (2 s with container start, as the original's `-run '^TestCorpus$/^toy$/^amber$/^missing-function$'`). godog still prints every feature's header, and its summary counts the scenarios `-run` left out as undefined: "119 scenarios (1 passed, 118 undefined)", with exit 0 under `Strict`.
- **Scenario Outline rows.** Each Examples row becomes its own pickle, with `<placeholders>` replaced in step text, DocStrings, tables and the name (https://github.com/cucumber/gherkin/blob/main/go/pickles.go#L70-L132, read at `main`, not at the `v42` tag). Measured for outlines with a placeholder in the name: one subtest per row under the filled-in name (`TestGodogE2EPHP/check-tree_with_dieter_only`, `.../check-tree_with_every_suite`). Inferred, not run: rows of an outline whose name has no placeholder appear as `name`, `name#01`, `name#02`.
- **Parallelism is godog's, not `t.Parallel()`.** With `Options.Concurrency > 1` each scenario runs in its own goroutine that calls `t.Run` (godog:`run.go#L139-L147`); Go allows that ("Run may be called simultaneously from multiple goroutines", https://pkg.go.dev/testing#T.Run). The library never calls `t.Parallel()`, and the `godog.T(ctx)` shim has no `Parallel`, `TempDir`, `Helper` or `Cleanup` (godog:`testingt.go`). Inferred: `go test -parallel` does not limit scenarios; `Concurrency` does. Measured: with `Concurrency` 4 (GOMAXPROCS of the host) the 119 scenarios of a suite run side by side and pass; two suites in one package run one after the other unless their test functions call `t.Parallel()` themselves.
- **`-count`, `-race`, `-cover`.** The README runs the suite with `go test -v ... -race -coverprofile=coverage.txt -covermode=atomic` (godog:`README.md#L419-L420`). Scenarios run in-process in the test binary. Measured: `-count=1` and `-coverpkg=./... -coverprofile` work as for any Go test (§8: the port's profile differs from the original's only in the catalogue reader it no longer calls). `-race` was not run.
- **Process-global state.** `Run` sets the environment variables `GODOG_SEED` and `GODOG_TESTED_PACKAGE` with `os.Setenv` (godog:`run.go#L288-L297`).

### 2.3 Step definitions

- **Binding is Go `regexp` on the step's text.** `sc.Step(expr, fn)` takes a `*regexp.Regexp`, string or `[]byte`; strings go through `regexp.MustCompile` (godog:`test_context.go#L228-L354`). At run time godog loops over all registered definitions and calls `Expr.FindStringSubmatch(text)`; capture groups become the function's arguments (int, float, string, `[]byte`) with a `*godog.DocString` or `*godog.Table` last (godog:`suite.go#L511-L556`). `Given`/`When`/`Then` variants bind to the keyword too (godog:`test_context.go#L260-L282`).
- **Cucumber expressions are not supported** in v0.16.0: issue https://github.com/cucumber/godog/issues/544 (2023) and PR https://github.com/cucumber/godog/pull/774 (2026-10-26) are both open.
- **First match wins.** "If there are two definitions which may match the same step, then only the first matched handler will be applied" (godog:`test_context.go#L228-L258`). An ambiguity is an error only under `Strict` (godog:`suite.go#L548-L553`; changelog v0.15.0).
- **Undefined and pending steps pass by default.** `shouldFail` returns `s.strict` for `ErrUndefined` and `ErrPending` (godog:`suite.go#L591-L600`). Without `Options.Strict` a misspelled step line fails nothing; the steps after it are skipped. With `Strict` it fails the scenario and the suite ("Fail suite when there are pending or undefined or ambiguous steps", godog:`internal/flags/options.go#L41-L42`).
- **State and hooks.** State travels in a `context.Context` that starts empty per scenario (godog:`README.md#L252-L254`) or in a struct created in the `ScenarioInitializer`. Hooks: `ScenarioContext.Before/After`, `StepContext().Before/After`, suite-level `BeforeSuite/AfterSuite` (godog:`test_context.go#L117-L167`). Panics in steps are recovered into errors (godog:`suite.go#L131-L294`).

### 2.4 Gherkin features that would be used

Source: https://cucumber.io/docs/gherkin/reference/ (sections named in brackets).

- **Scenario Outline / Examples**: the steps are "a template which is never directly run"; one run per row [Scenario Outline].
- **Background**: steps before each scenario; one per `Feature` or `Rule` [Background].
- **Doc Strings**: text between `"""` or ```` ``` ```` lines, with an optional content type after the opening delimiter; "Each line of the Doc String will be dedented according to the opening `"""`" [Doc Strings]. This is how a file's content would be written.
- **Data Tables**: `|`-separated rows passed as the step's last argument; `\|` escapes a bar [Data Tables].
- **Tags**: `@name` above Feature, Scenario or Examples. godog filters with `Options.Tags` (`,` is or, `&&` is and, `~` negates; godog:`internal/tags/tag_filter.go`); full tag expressions are an open issue (https://github.com/cucumber/godog/issues/613).
- **Rule**: "part of Gherkin since v6" [Rule]. godog parses and prints rules (godog:`internal/models/feature.go#L16-L38`) but does not show them in subtest names (§2.2).
- **Keywords do not bind in Cucumber**: "Keywords are not taken into account when looking for a step definition" [Steps]. godog's keyword-bound `Given/When/Then` registration is its own addition.
- **Directory fixtures have no Gherkin form.** A tree would be one step with a DocString per file, or a step that names a directory the step definition loads.

### 2.5 Output and failure reporting

- **Formatters:** `pretty`, `progress`, `cucumber` (Cucumber JSON), `events` (JSON event stream), `junit` (godog:`internal/formatters/`). Several at once as `name:file,name:file` (godog:`run.go#L176-L217`).
- **Structured enough for a tool:** yes for `cucumber` and `events`. Cucumber JSON carries the feature line of each element and step, and `match.location` as the step definition's `file.go:line` (godog:`internal/formatters/fmt_cucumber.go#L263-L303`). Events carry `location` as `<feature>:<line>` and a `definition_id` (godog:`internal/formatters/fmt_events.go`). There is no Cucumber Messages (NDJSON) formatter: https://github.com/cucumber/godog/issues/341, open since 2020.
- **With format `events` the exit status is 0 even on failure** (godog:`run.go#L298-L301`).
- **What `go test` shows on a failure:** the scenario's error goes through `t.Errorf("%+v", err)` in godog's own code (godog:`suite.go#L640`), with no `t.Helper()` in that function. So the `file:line` prefix Go prints is `suite.go:640`, neither the feature nor the step. Measured: the failing subtest's only output is `suite.go:640: got allow "amber", want allow "red" (reason "")`; for an undefined step under `Strict` it is `suite.go:640: step is undefined: the moon is full` (§8). The `.feature` line and the Go step location are in the formatter output: `pretty` prints "--- Failed steps:" with the scenario's and the step's `feature:line` and the error (godog:`internal/formatters/fmt_pretty.go#L218-L245`), and the definition id after each step. A request for a `go test`-style format is open since 2020 (https://github.com/cucumber/godog/issues/267).
- Measured: formatter output arrives in `go test -json` as `output` events of the parent test, never of the scenario's subtest. The subtest `TestGodogCorpus/amber/missing-function` carries only its `=== RUN` and `--- PASS` lines; the lines `Scenario: amber/missing-function # features/corpus/amber.feature:19` and its steps carry `"Test":"TestGodogCorpus"`. In the port's full run 2297 output events belong to top-level tests and 538 to subtests (originals: 74 and 794). A tool that reads the events gets pass/fail per scenario, and the reason only as the one `suite.go:640` line; the feature line of a failure is in the parent's text.

## 3. Fit

### 3.1 The corpus

| Today | In Gherkin with godog | Fit |
|---|---|---|
| Scenario id, `intent` | `Scenario:` name, description text | clean |
| Family (id prefix) | one feature file per family, or a tag | clean |
| Step `does` (prose, bound to nothing) | `When <prose>`: a catch-all regexp, or one definition per distinct sentence | no gain: still positional, or 246 sentences to keep in step with Go |
| Step `expect`, `cause`, `after` (typed fields, unknown fields rejected) | `Then todd allows it with cause "amber" and the tests are "red"`: three capture groups of a regexp | worse: a typed field becomes text matching |
| `languages`, `pending: "#n"`, `mutants`, `says` | tags (`@go @toy`, `@pending-123`) or more sentence variants | workable; tags are free text with no schema |
| Fixture per language (`base`, `files`, changes with `old`/`new`/`append`/`write`) | no neutral form. Stays YAML, or DocStrings in one feature copy per language (against `CONTEXT.md:137-139` and ADR 0003) | does not translate |
| Opt-outs with a reason | stays YAML | does not translate |
| Catalogue read as data by `langtest.Rows`, `TestCheckpointCorpus`, integrity tests | each needs its own godog suite, or the gherkin parser used as a data reader plus the same regexps | extra layer |
| Subtest `TestCorpus/toy/<id>`, `t.Parallel()` | `TestFeatures/<id>`, `Options.Concurrency`; the language level needs one suite per language | workable |

- **Translates cleanly:** the catalogue's names and intents. Nothing else.
- **A DataTable variant keeps the fields typed-by-column** (one `When these steps run:` with a table `does | expect | cause | after`). That is the YAML flow mapping with bars for braces, read through a third-party parser. Inferred: no readability gain over `{kind: edit, does: ..., expect: allow, cause: amber, after: red}`.
- **The project's own rule decides this.** "Grep/regex/string matching on tool output is the last resort" (`CLAUDE.md`). The rule is written for tool output, not test specs, but godog's binding is the same mechanism: a sentence, a regexp, capture groups. The corpus was built so that "tests compare codes exactly and never depend on the wording of the prose" (#48, story 6).

### 3.2 The guard

- **Visibility: unchanged.** A `.feature` file is `lang.Other` like the YAML (§1.3). Deleting a scenario or flipping `allows` to `denies` in a feature file passes the guard unchecked, as in #771. godog does not help with #771 and does not block a fix for it; a fix that teaches todd to judge the corpus data would have to parse whichever format holds it.
- **Test identity: same shape as today.** `TestFeatures` would be one top-level test; its scenarios share its id, as `TestCorpus`'s subtests do. Inferred from `testid.go`: step definitions are package test code that every root test shares, so an edit to one counts as changing every test of the root package (Q71), over every package's mutants (the Q87 exception). The same is true of `runScenario` today; godog adds more such shared code (definitions, hooks, world struct).
- **Red test first: unchanged for production code.** A new failing scenario in a `.feature` file turns `TestFeatures` red through `go test -json` like a new YAML scenario turns `TestCorpus` red. Inferred, with one new risk: without `Strict: true`, a new scenario whose step text matches no definition passes (§2.3), so it gives no red.
- **Q100's list stays in Go.** Which scenarios run on which adapter could be tags, but tags live in the unguarded file; the reason for the `_test.go` list (`docs/decisions.md:120`) applies to them too.
- **Pending steps.** The catalogue's `pending` means "expected to fail, and the runner says when to remove the mark" (`corpus_test.go:226-229`). godog's `ErrPending` means "step not implemented" and passes unless strict. The corpus meaning would have to be rebuilt in a step definition or hook; godog's own retry and expected-failure support is absent (retry: open issue https://github.com/cucumber/godog/issues/658).
- **Speed.** Measured, one run each on a 4-core host (§8): root package originals 32.9 s, port 36.7 s (`go test`'s package time); corpus-only cover runs 35.6 s and 31.3 s; an earlier port run 29 s wall. No difference beyond run-to-run spread, as expected when "the corpus is 86 % of a root run, 97 % of it real toolchain work" (`docs/decisions.md:120`).

### 3.3 The plumbing and e2e tests

- They are 17 Go functions that assert on exit codes and parsed JSON. As features each needs file contents as DocStrings and a handful of step definitions around the helpers that exist (`toyFixture`, `hookPre`, `wantCause`). Measured in the spike: the 17 functions (991 lines with their helpers, in seven files) became 18 scenario blocks (21 runs with their outline rows) in 436 lines of feature files plus 569 lines of step code with 39 registered sentences, on top of the original helpers, which the steps still call. More lines and one more layer for the same assertions, and Q65 moved verdict behaviour out of them on purpose.
- CLAUDE.md asks for unit tests first, in the package of the code they pin. A godog suite is by construction an outside-in test in its own package.

### 3.4 What would be gained

- Reading order (Given/When/Then) and Cucumber report formats for people who know them.
- A shared vocabulary with `CONTEXT.md`: already there, since the catalogue's field names are the glossary's words (step, verdict, cause).
- Living documentation: #48 plans "a generated document listing every scenario by family with intent, languages, steps (verdict, cause, result after) and pending tickets" and "that document checked by a test" (stories 27, 28). I found no such document in the repo yet. Generating it from the catalogue gives the readable page without a second source format.

## 4. Two tests as features (from the spike, run and passing)

### 4.1 `amber/missing-function` (`testdata/corpus/catalogue.yaml:17-22`)

Today:

```yaml
amber/missing-function:
  intent: start a new function test-first
  steps:
    - {kind: edit, does: test calls a missing function, expect: allow, cause: amber, after: amber/compile-error}
    - {kind: edit, does: stub returns a literal, expect: allow, cause: amber, after: red}
    - {kind: edit, does: real implementation, expect: allow, cause: red, after: green}
```

As generated by the spike (`features/corpus/amber.feature`). The fixtures `testdata/corpus/{go,toy,php}/fixtures/amber/missing-function.yaml` stay as they are; the tags are copied from which fixtures exist:

```gherkin
Feature: amber

  @toy @go
  Scenario: amber/missing-function
    start a new function test-first

    When test calls a missing function
    Then todd allows it with cause "amber"
    And the tests are then "amber/compile-error"
    When stub returns a literal
    Then todd allows it with cause "amber"
    And the tests are then "red"
    When real implementation
    Then todd allows it with cause "red"
    And the tests are then "green"
```

Its step definitions (`godog_corpus_test.go` in the spike, shortened):

```go
const (
	reDoes    = `^(.+)$` // bound to When only: godog skips a When definition for a Then step
	reVerdict = `^todd (allows|denies) it with cause "([^"]*)"(?:, pending (#\d+))?$`
	reAfter   = `^the tests are then "([^"]*)"(?:, but todd says "([^"]*)")?$`
	reMutants = `^the changed lines' mutants are "([^"]*)"$`
)

func TestGodogCorpus(t *testing.T) {
	runSuite(t, "corpus", "@toy", func(sc *godog.ScenarioContext) {
		w := newCorpusWorld(t, sc) // Before hook: temp git repo from base + fixture YAML, by scenario name
		sc.When(reDoes, w.editIsChecked) // the n-th When applies the fixture's n-th change
		sc.Then(reVerdict, w.verdictMatches)
		sc.Then(reAfter, w.allowSaysAfter)
		sc.Then(reMutants, w.mutantsAreRead)
		w.afterScenario(sc, w.fixtureHasNoMoreSteps)
	}, corpusFeatures)
}
```

What it shows: the `When` text binds to nothing (one catch-all for 246 sentences), the typed fields are regexp groups, `pending` and `says` became optional tails of a sentence, and the fixture format is unchanged. One step of YAML is three lines of feature.

### 4.2 `TestProdEditDeniedWhileAllTestsPass` (`e2e_commands_test.go:25-40`)

As ported (`features/e2e/hook.feature` in the spike):

```gherkin
Feature: the pre hook judges an Edit through the todd binary

  # was: TestProdEditDeniedWhileAllTestsPass
  Scenario: a production edit on green that breaks its test is denied
    Given an empty file "toy.mod"
    And the file "calc.toy":
      """
      add() {
      	echo $(($1 + $2))
      }
      """
    And the file "calc_test.toy":
      """
      . ./calc.toy
      test_add() {
      	[ "$(add 2 3)" = 5 ]
      }
      """
    And the files are committed as a toy project
    And an Edit of "calc.toy" replacing "$1 + $2" with "$1 - $2"
    When the hook is asked about the Edit
    Then todd exits with 0
    And the hook denies the Edit with cause "refactor-breaks-tests"
```

Its step definitions (`godog_e2e_test.go` in the spike; each `w.` method calls the original helper: `toyFixture`, `testEditPayload`, `hookPre`, `wantCause`):

```go
sc.Step(`^an empty file "([^"]*)"$`, w.emptyFile)
sc.Step(`^the file "([^"]*)":$`, w.fileWith) // (name string, body *godog.DocString)
sc.Step(`^the files are committed as a (toy|Go) project$`, w.committed)
sc.Step(`^an Edit of "([^"]*)" replacing "([^"]*)" with "([^"]*)"$`, w.editReplacing)
sc.Step(`^the hook is asked about the Edit$`, w.hookIsAsked)
sc.Step(`^todd exits with (\d+)$`, w.exitsWith)
sc.Step(`^the hook denies the Edit with cause "([^"]*)"$`, w.hookDenies)
```

What it shows: 12 lines of Go become 20 lines of feature plus 7 sentences, their methods and a world struct. File contents work as DocStrings: the parser cuts the indent of the opening `"""`, keeps a tab after it and joins the lines with `\n` without a final newline (https://github.com/cucumber/gherkin/blob/go/v42.0.0/go/matcher.go#L281-L295), so the step adds the final newline. All 36 DocStrings of the port give the originals' strings (checked against the Go literals, and by the passing run).

## 5. Alternatives

- **Keep the YAML corpus (the fit today).** It already is a declarative, language-neutral spec with typed fields and exact code comparison, and prior art in `research/scenario-corpus-prior-art.md:44-52` took exactly Cucumber's split (neutral steps, per-implementation fixtures) without its syntax. The open problems (#771, fixture code in YAML strings) are not Gherkin's to solve.
- **testscript / txtar: a closer match for the binary-driven e2e tests than godog, but not worth a move.** testscript runs txtar scripts, each "a text archive" of commands followed by files unpacked into a fresh `$WORK`; "Each script defines a subtest"; commands such as `exec`, `stdin`, `stdout`, `cmp`, `!` for expected failure; custom commands through `Params.Cmds` (https://pkg.go.dev/github.com/rogpeppe/go-internal/testscript). The module is already a dependency (`go.mod`: `github.com/rogpeppe/go-internal v1.16.0`, used for its `cache` package in `internal/outcomes/store.go:9`). Its built-in `stdout` check is a regexp on output, so the JSON assertions would need a custom command. Inferred: for 17 tests with working helpers the move buys little, and `.txtar` files are `lang.Other` to the guard too.
- **txtar for base trees only.** txtar's stated goals are to "store trees of text files describing go command test cases" and "diff nicely in git history" (https://pkg.go.dev/golang.org/x/tools/txtar). It would hold a base tree's files as plain file bodies instead of YAML strings (the cost ADR 0001 names). It has no form for changes (`old`/`new`/`append`), so fixtures would stay YAML. A separate, small question.

## 6. Recommendation

Do not adopt godog. The spike shows it works, so the reason is not feasibility. For the corpus it swaps typed fields for regexps over prose, covers only the catalogue half, adds a `0.x` dependency tree, and leaves the guard as blind to the spec as it is now. For the plumbing/e2e tests it adds a layer (569 lines of step code, 39 sentences) over 17 short Go tests that the steps still call into. The migration itself would be mostly guarded hand edits in the package where every edit costs the most (§9.4). If the wish behind the question is a readable account of what todd is proven against, build #48's generated document from the catalogue. If the wish is that spec edits are guarded, that is #771, and it is independent of the file format.

## 7. Open questions for the maintainer

1. Which meaning of "scenario tests" was meant: the corpus, the root plumbing/e2e tests, or both?
2. Who is the reader that Gherkin would serve? If nobody outside the project reads the catalogue, is the generated document of #48 (stories 27, 28) enough?
3. Is #771 to be solved first? Its answer (judge corpus data, or move data into Go) changes what any format is worth.
4. Is a second spec format beside the fixture YAML acceptable, given "the catalogue and the per-language fixture YAMLs stay the one spec" (Q100)?
5. Is fixture code in YAML strings a pain today? If yes, txtar for base trees is the smaller step to look at.

## 8. Spike

- **Where.** [`research/godog-spike/`](godog-spike/README.md): the whole spike as one patch against `c64fb511` (31 files, 4201 lines, generated features included), and the measured results (`summary.md`). The spike ran in a scratch copy of the tree made with `git archive`, not in a checkout. Paths below that start with `spike/` or `features/` are paths in that copy, after the patch; the raw result files under `spike/results/` are not kept.
- **Run it** (needs Docker and host `python3` with PyYAML for the generator and the summary). Make the copy as the README says, then in it:

  ```sh
  sh run-spike.sh                      # stages 0 1 2 3 4 5 R; results in spike/results/, table in spike/results/summary.md
  SPIKE_STAGES="P" sh run-spike.sh     # the PHP entry-point test, service php
  docker compose -p todd-godog-spike down
  ```

  Every container runs as `docker compose -p todd-godog-spike run --build --quiet-build --rm -T <service> ...` in the copy. The port's Go files carry the build tag `godogspike`, so the originals run without godog in the binary.
- **Versions** (measured): go1.26.10, godog v0.16.0, gherkin/go/v42 v42.0.0, messages/go/v34 v34.2.0.

### 8.1 What was ported

| | ported | of | how |
|---|---|---|---|
| Catalogue scenarios as features | 130 | 130 (246 steps) | `spike/gen_features.py`: 8 files, one per family, 1513 lines; read back through the gherkin parser by `TestGodogFeaturesCarryTheCatalogue`, equal to the YAML |
| Toy scenarios run through `check.Check` | 119 | 119 | `TestGodogCorpus` (tag `@toy`) |
| Toy scenarios replayed through `check.CheckTree` | 119 | 119 | `TestGodogCheckpointCorpus` |
| `TestCorpusWithoutRepository` | 1 | 1 | `TestGodogCorpusWithoutRepository` (tag `@no-repository`) |
| Corpus test functions | 3 | 5 | see below |
| Plumbing/e2e test functions | 17 | 17 (21 leaf tests, 2 with `-tags php`) | by hand: 6 feature files, 18 scenario blocks, 436 lines; 39 registered sentences |

Not ported, each with its reason:

- `TestCorpusIntegrity` and `TestCorpusNamedLanguagesHaveFixtures`: they check the corpus files themselves (every fixture has a scenario, step counts agree, named languages have fixtures) and judge nothing. There is no behaviour to write as Given/When/Then.
- The adapters' contract suites (`langtest.Rows`, Q100): they read the catalogue as data. The spike only has the reader they would need (`featureCatalogue`, the gherkin parser plus the same four regexps); their rows were not moved.
- Fixtures, base trees and opt-outs: stay YAML (§3.1). The catalogue YAML therefore stays too in the spike; a real migration would have to point `internal/corpus` and its four consumers at the features.

Changes to the original tests in the copy: the root helpers take `testing.TB` instead of `*testing.T` (`spike/tb-helpers.sh`, one `sed`), so step definitions can call them through a small `testing.TB` wrapper that turns `Fatal`/`Error` into the step's error; godog's own `TestingT` has no `Helper`, `TempDir` or `Cleanup`.

### 8.2 Measured results

One run each; host with 4 cores; wall time includes the container start.

| run | exit | wall | `go test` package time | top-level tests | leaf tests | pass | fail | skip |
|---|---|---|---|---|---|---|---|---|
| originals, root package (`go test -json -count=1 .`) | 0 | 34 s | 32.9 s | 21 | 214 | 214 | 0 | 0 |
| godog port (`-tags godogspike -run '^TestGodog'`) | 0 | 38 s | 36.7 s | 6 | 260 | 259 | 0 | 1 |
| one scenario, port (`-run '^TestGodogCorpus$/^amber$/^missing-function$'`) | 0 | 2 s | 0.8 s | 1 | 1 | 1 | 0 | 0 |
| one scenario, original (`-run '^TestCorpus$/^toy$/^amber$/^missing-function$'`) | 0 | 2 s | 1.2 s | 1 | 1 | 1 | 0 | 0 |
| two scenarios failing on purpose | 1 | 1 s | 0.5 s | 1 | 2 | 0 | 2 | 0 |
| PHP, original (`-tags php -run '^TestCheckTreePicksPHP$'`, service `php`) | 0 | 155 s | 4.7 s | 1 | 2 | 2 | 0 | 0 |
| PHP, port (`-tags php,godogspike -run '^TestGodogE2EPHP$'`) | 0 | 11 s | 3.9 s | 1 | 2 | 2 | 0 | 0 |

The skip is the failing-on-purpose suite, which runs only with `GODOG_SPIKE_FAILING=1`. An earlier run of the port alone took 29 s wall. The first PHP run's 155 s wall against 4.7 s package time is inferred to be compose's image check and the first build of the test binary in that image.

- **Same results, scenario by scenario.** `TestCorpus/toy/<id>` against `TestGodogCorpus/<id>`: 119 and 119, same result for all, none on one side only. `TestCheckpointCorpus/toy/<id>/...` against `TestGodogCheckpointCorpus/<id>`: the original has subtests for 73 scenarios (only those with a checkpoint deny or an all-allowed end), the port one subtest for each of the 119; the 73 agree. All 17 plumbing/e2e functions pass on both sides. No ported scenario failed where its original passes; the port compiled and passed on its first run.
- **Names in the events.** Original: `TestCorpus/toy/amber/missing-function`, `TestCheckpointCorpus/toy/<id>/step1`, `TestProdEditDeniedWhileAllTestsPass`. Port: `TestGodogCorpus/amber/missing-function`, `TestGodogCheckpointCorpus/resolved/back-to-last-green`, `TestGodogE2E/a_production_edit_on_green_that_breaks_its_test_is_denied`. The feature file is not part of the name; the language level exists only as the suite (`@toy`).
- **The failure report** (`spike/results/3-failing-v.txt`, `Concurrency` 1). The subtest's own output:

  ```
  === RUN   TestGodogFailingScenario/amber/missing-function
      suite.go:640: got allow "amber", want allow "red" (reason "")
  --- FAIL: TestGodogFailingScenario/amber/missing-function (0.09s)
  === RUN   TestGodogFailingScenario/amber/two-stubs
      suite.go:640: step is undefined: the moon is full
  --- FAIL: TestGodogFailingScenario/amber/two-stubs (0.09s)
  ```

  The parent's output (the `pretty` formatter), where the feature line is:

  ```
    Scenario: amber/missing-function               # features/failing/failing.feature:8
      When test calls a missing function           # godog_corpus_test.go:363 -> *corpusWorld
      Then todd allows it with cause "red"         # godog_corpus_test.go:364 -> *corpusWorld
      got allow "amber", want allow "red" (reason "")

  --- Failed steps:

    Scenario: amber/missing-function # features/failing/failing.feature:8
      Then todd allows it with cause "red" # features/failing/failing.feature:12
        Error: got allow "amber", want allow "red" (reason "")

  2 scenarios (1 failed, 1 undefined)
  8 steps (2 passed, 1 failed, 1 undefined, 4 skipped)
  ```

  The Go location is the line that registers the sentence (`godog_corpus_test.go:364`), not the line of the failing check. The steps after the failed one are skipped: the original `runScenario` goes on after a wrong verdict and reports each step, the port stops at the first.
- **Coverage** (`-coverpkg=./... -coverprofile`, corpus tests only): original 3350 of 4797 statements (69.8 %), port 3328 (69.4 %). The 12 blocks only the original covers are all in `internal/corpus/corpus.go` (the catalogue reader); no block is covered by the port only. Production code is exercised the same.

### 8.3 What the port had to change or give up

- `does` binds through one catch-all `^(.+)$` (§4.1). Without the keyword-typed `sc.When` it would be ambiguous with every `Then` sentence under `Strict`.
- Per-step fields with a default (`pending`, `says`, `mutants`) became optional sentence tails or an extra sentence; `kind: edit` is implied.
- `languages` and "which language has a fixture" became tags. The tags are derived from the fixture files by the generator, so they are a second copy of a fact (against "the owning tool answers").
- A scenario's failure stops it at the first failing step (above).
- The three config tests (`TestProjectHooksMatchPluginHooks`, `TestPreHookBlocksOnFailure`, `TestGuardBuildsAtInstall`) are one sentence each over one Go function: there is nothing to say in steps about "the project hooks equal the plugin hooks".
- The three `TestHookGoneStopsTheCheck` rows became an outline whose row picks a Go function through a regexp alternation: the table is in the feature, the meaning still in Go.
- godog sets `GODOG_SEED` and `GODOG_TESTED_PACKAGE` in the test process's environment; the tests here pass a controlled environment to todd, so it did no harm in the run.

### 8.4 Not shown by the runs (inferred)

- How the guard classifies each step of a real migration (§9.2): the spike ran outside the guard.
- `-race`, `-count` above 1, and outline rows without a placeholder in the name.
- Whether the adapters' contract suites keep their mutation scoping when their rows come from features.

Side finding in the repo's data, seen by the generator's round-trip: YAML ends a plain scalar at ` #`, so 10 intents in `testdata/corpus/catalogue.yaml` are cut short where they name a ticket (lines 71, 184, 290, 306, 550, 555, 636, 711, 717, 805).

## 9. Can rf and gopls carry the migration?

**Verdict: no. gopls carries the two mechanical edges (extract a test body, rename); rf, as pinned, could not move a single test helper into an importable file; everything godog-specific is generator or guarded hand work.**

Sources: rf at the pinned commit, `https://github.com/rsc/rf/blob/85dbf8d53aee/` (below RF:), gopls at `https://github.com/golang/tools/blob/gopls/v0.24.0/` (below GT:), the earlier measured note `research/deterministic-go-refactoring.md`, and stage R of the spike (cases R0 to R8, each in a fresh tree at `c64fb511`, through the `refactor` service; results in `spike/results/R*`).

### 9.1 What the tools can do, from their sources

- **rf.** Commands: `add`, `sub`, `debug`, `ex`, `inject`, `inline`, `key`, `mv`, `rm`, `typeassert` (RF:`doc.go#L264-L423`). It loads `go list -e -json -compiled -test -deps ./...` (RF:`refactor/snap.go#L211`), type-checks, and writes nothing on errors (RF:`rf.go#L120-L126`). It has no build-tag flag (RF:`refactor/config.go#L97-L128`), so files behind `//go:build php` are not seen. Its target is the package in the current directory whose path does not end in `_test`, with the comment "Ideally we would include the p_test package, too" (RF:`refactor/snap.go#L619-L635`). `mv` never exports and does not ask whether source or destination is a test file (RF:`mvcode.go#L19-L69`, `#L266-L307`). `ex` rewrites expressions and types only (RF:`ex.go#L131-L136`).
- **gopls.** The CLI is "experimental ... not officially supported" (GT:`gopls/doc/command-line.md#L5-L10`). `codeaction -kind ... -exec` with `-diff`/`-write` (GT:`gopls/internal/cmd/codeaction.go#L19-L104`) reaches `refactor.extract.function`, which always names the result `newFunction` (GT:`gopls/internal/golang/extract.go#L1075-L1081`). `refactor.extract.toNewFile` stays in the package (GT:`gopls/internal/golang/extracttofile.go#L146-L156`); moving a declaration to another package is unfinished (GT:`gopls/doc/settings.md#L294-L312`). Rename cannot rename an `x_test` package (GT:`gopls/internal/golang/rename.go#L201-L204`). Change signature only removes or reorders parameters (GT:`gopls/internal/golang/change_signature.go#L131-L158`).

### 9.2 The steps of a migration

| Step | Tool | Measured | Guard |
|---|---|---|---|
| a. Move the root helpers (`gitRepo`, `git`, `write`, `snapshot`, ...) into an importable package | **guarded hand edit**. rf: no (R1, R2, R6c, R7, R8). gopls: no (9.1) | R1 as the tree is: `rf: gitRepo not found`, exit 1 (the tests are `package todd_test`). R2 after a hand prefactor to `package todd`: `refactoring diverged`, exit 1. R8 by way of a non-test file first: the same | changes test code that every root test shares: Q71 over every package's mutants (Q87's exception) |
| b. Extract a test's body into a named function | **gopls** | R3 `codeaction -kind=refactor.extract.function -exec -diff e2e_commands_test.go:27:2-38:47`: exit 0, 43-line diff, `TestProdEditDeniedWhileAllTestsPass` calls `newFunction(t)`. R4: `-write`, then `rename` to `prodEditDeniedWhileAllTestsPass`: exit 0 | output lands outside the guard; one `go test ./...` after |
| c. Rename or export a helper | **gopls** (or rf `mv old New`) | R5 `gopls rename -diff corpus_test.go:264:6 GitRepo`: exit 0, 22-line diff, in `package todd_test`. R6a rf `mv plainRuns PlainRuns` in a `_test.go` file: exit 0 | as b |
| d. Helper signatures `*testing.T` to `testing.TB` (so steps can call them) | **generator script** (`spike/tb-helpers.sh`, a `sed`); gopls: no (9.1); rf `ex` on a type: not tried | compiled and passed in the spike | guarded edit of shared test code, as a |
| e. Step functions `func(...) error`, the world struct, hooks, `sc.Step` registration, the suite functions | **guarded hand edit** | 1093 lines in four new `_test.go` files | new tests in the root package: Q87's exception, every package's mutants |
| f. Feature files for the corpus | **generator script** (`spike/gen_features.py`) | 130 of 130, read back equal | `.feature` is `lang.Other`: allowed unchecked (#771) |
| g. Feature files for the plumbing/e2e tests | **guarded hand edit** in name, unchecked in fact | 436 lines by hand | as f |
| h. `go.mod`, `go.sum` | `go get`, `go mod tidy` | 6 to 40 `go.sum` lines | `lang.Other` |
| i. Delete the original tests and the YAML catalogue | rf `rm` (not tried) or **guarded hand edit** | not run | removing tests is what the guard's removal and tampering rules judge; inferred: the hard step, see below |

### 9.3 rf on test helpers, case by case (measured)

rf here is `/usr/local/bin/rf`, the image's build of the pinned commit with go1.27.4.

| Case | Script | Exit | Result |
|---|---|---|---|
| R1 | `mv gitRepo git write snapshot github.com/s0enke/todd/internal/toddtest` in the root | 1 | `rf: gitRepo not found`: the root tests are `package todd_test`, which rf does not load as target |
| R2 | after hand prefactor (`package todd`, a `doc.go`, an empty `internal/toddtest/toddtest.go`): rename the four, then `mv GitRepo Git Write Snapshot .../internal/toddtest/toddtest.go` | 1 | `internal/toddtest/toddtest.go: refactoring diverged`, nothing written |
| R6a | in `internal/check`: `mv plainRuns PlainRuns` (helper in `amber_test.go`, `package check`) | 0 | correct rename |
| R6b, R6d, R6e | then `mv PlainRuns github.com/s0enke/todd/internal/fixture` (a package as destination) | 0 | rf puts it into a new `internal/fixture/amber_test.go`. Written, `go vet` then fails: `amber_test.go:41:17: undefined: fixture.PlainRuns`. **rf exits 0 on a tree that does not compile** |
| R6c | the same with `.../internal/fixture/fixture.go` as destination | 1 | `refactoring diverged` |
| R6f | `mv plainRuns helpers.go` (non-test file of the same package) | 0 | moves it; production code of `check` would then import `testing` |
| R7 | R6a, R6f and R6c as one script, written | 1 | `refactoring diverged`, nothing written (`go vet` of the untouched tree: 0) |
| R8 | the same route for the four root helpers after R2's prefactor | 1 | `refactoring diverged`, nothing written |

Inferred cause of "diverged": rf builds one snapshot per variant of the package graph and stops when they disagree on a file's new text (RF:`refactor/snap.go#L1000-L1056`); a declaration that only the test variant has gives two answers for the destination file. The earlier note measured rf moving declarations between packages for production code only; CLAUDE.md's "move shared test helpers into a package so rf can move the tests" is not what rf at this pin did here.

**The `refactor` service runs a stale rf on this host (R0, measured).** In the container `which -a rf` gives `/go/bin/rf` before `/usr/local/bin/rf`. `/go` is the shared `todd-go` volume, and it holds an `rf` built with go1.26.10 and a `gopls` built with go1.27.3; the image's own are built with go1.27.4. `compose.yaml` installs the tools "outside /go so the shared volume doesn't hide them", but `/go/bin` comes first on `PATH`, so a binary of the same name in the volume wins. The stale rf fails on any script: `panic: cannot decode "internal/goarch", export data version 5 is greater than maximum supported version 2`, exit 2. So `docker compose run --rm refactor rf ...`, as CLAUDE.md writes it, panics on this machine today. The volume's `gopls` is v0.24.0 too and worked. I did not remove the stale binaries: the volume is shared.

### 9.4 What this means for the size of a migration (inferred)

- The tools take the cheap part: per test one extract and one rename (b, c), 17 times for the plumbing/e2e tests. Their output is type-checked but lands outside the guard.
- The costly parts are guarded hand edits in the root package, where every edit is judged over every package's mutants: the helper move (a), the `testing.TB` change (d) and about 1100 lines of step code (e), then the deletion of the originals (i). "Hit a wall, tidy first" would turn each into an expand-contract series.
- Step i has no deterministic check on its side. The new spec is a `.feature` file the guard cannot see, so "the port covers what the deleted test covered" rests on mutation results of the Go step code and on a comparison like §8.2, which the migration would have to carry itself.
- The feature files are the only part that is free of the guard, for the reason that makes them worth little to it (#771).

## Gaps

- Timings are one run each (the port twice); differences of a few seconds are not a result.
- Not run: `-race`, `-count` above 1, outline rows without a placeholder in the name, the `cucumber`, `events` and `junit` formatters (read from source only), the guard on any migration step, rf `rm` and rf `ex`.
- The cause of rf's "refactoring diverged" is inferred from its source, not traced.
- The Go contract suites and the Go and PHP corpus fixtures were not run through godog: the port runs the toy corpus, as the root tests do.
- The pickle compiler was first read at `main` of cucumber/gherkin; `compileScenarioOutline` sits at the same lines in the `v42.0.0` module the spike built with.
- pkg.go.dev's page for godog was read through a summarising fetch that reported a "not the latest version" banner for v0.16.0; tags, GitHub releases and the Go proxy all give v0.16.0 as latest, and `go get github.com/cucumber/godog@v0.16.0` resolved in the spike.
- godog issue #490 (crash with `Rule` and the pretty formatter, reported on v0.12.5) is still open; the port uses no `Rule`, so the run says nothing about it.
- `docs/decisions.md` rows 54-150 were read by search, not in full; a decision there on spec formats could have been missed. A search of the repo's issues for cucumber, gherkin and godog found only #48 and the closed PR #56.
- The raw result files of the run (`go test -json` events, cover profiles, the tools' diffs) are not kept; `research/godog-spike/summary.md` is their summary (§8).
