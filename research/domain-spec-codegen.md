# Specifying todd's domain and generating code: Weltenwanderer and the alternatives

The maintainer asked: "Can we use stuff like weltenwanderer to specify our domain and generate the code?" This note says what Weltenwanderer is, tries it on a piece of todd's verdict logic, and compares it with other tools that turn a spec into Go code or tests. It then checks each option against the repo rules and against #139 (the verdict as a pure function, scenarios one layer below `main`).

**Short answer:**

**What Weltenwanderer is.**
- It is a DSL and compiler for event-sourced domain models by Tobias Brennecke ([weltenwanderer.dev](https://www.weltenwanderer.dev/)). The source is on Codeberg, not GitHub.
- You write `.ddd` files. Each file declares commands, events and a *decider*: a set of states, `decide(Command, State) -> [Events] | rejection` and `evolve(State, Event) -> State`.
- The compiler checks the model: every (command, state) pair is decided, `evolve` is total, guards do not contradict each other, and postconditions follow from the code.
- It generates **TypeScript only**: [Emmett](https://event-driven-io.github.io/emmett/) deciders, types and wiring. There is **no Go target**, and no Go target is planned (the deferred "extended targets" are Axon, PostgreSQL, SQLite, DuckDB and WASM).
- It generates **no tests**. Its "snapshot tests" test the generator itself.
- It is young and unreleased: 0 stars, no release or package, "Phase 3 — no released version yet", AGPL-3.0. 342 of its 355 commits are from February 2026.

**Does it fit todd?** No, neither as a code generator nor as a model.
- **No Go output.** It cannot generate todd's code.
- **The model does not fit.** A decider is a stateful aggregate: it folds events into state. todd is stateless (Q24): every verdict is f(before tree, after tree). The inputs that decide a verdict (the result after the edit, survivors, kill sets, coverage) come from running tools. In `.ddd` they would have to become command fields. `evolve` cannot take the next state from data, because its target state is a fixed name in the grammar.
- **Measured.** I wrote todd's four production-edit rules as a 50-line `.ddd` file. The validator caught a deleted `(EditProduction, Amber)` clause. The generated TypeScript (10 files, 224 lines) did not compile: my type `Result` clashed with the generator's own `Result` (TS2300). Building it needed both bun and Node images.

**What to borrow instead.** Borrow the one good idea, a checked-complete table of (edit kind × result before × result after) → verdict + cause. todd can have that in Go without a DSL:
1. Give the pure verdict function from #139 typed inputs (`lang.Kind`, `lang.Result`, plus the mutation outcome) and a typed cause.
2. Write one hand-written table test that walks the whole cross product, so every cell has an expected cause from Q54's list.
3. Optionally, turn on golangci-lint's `exhaustive` linter, so a `switch` over `lang.Result` that misses a value fails `make lint`.

**Does `catalogue.yaml` already act as the spec?** For the *expected outputs*, yes. ADR 0003 makes it the only place where verdicts live. But it cannot drive table tests for the pure function on its own, because it does not hold the function's *inputs*:
- The edit kind is in the fixture, not in the catalogue.
- On a denied step, `after` is the unchanged tree. The result of the rejected edit in the shadow copy is not recorded.
- Survivors, kill sets and coverage are never recorded.

So the catalogue keeps driving layer 2 (fixtures with real tools). Layer 1 gets a small hand-written Go table, about 15 rows today. That is less code than any generator.

Sources: Weltenwanderer at commit [`edeb078`](https://codeberg.org/weltenwanderer/weltenwanderer/src/commit/edeb078cb992067bd02ef2d135c1e346466a4ea1) (2026-10-01, the newest), read from a clone. Other tools at the tags in the table, read through the GitHub API. todd at `9ab733b` (branch `118-slice2-coverage-map`), with links relative to this file. "Measured" marks a `docker run --rm` experiment (`oven/bun:1.3.9-slim`, `node:22-slim`) in a scratch directory. Everything else is from docs, from source, or marked as inference.

## Comparison

Columns: **Spec** is what you write. **Go code** asks whether it generates Go. **Tests** asks whether it generates tests or test data. **Checks spec** asks whether it checks the spec for consistency or completeness. **Maturity** gives stars, latest tag and license from the GitHub/Codeberg API on 2026-10-22.

| Tool (tag) | Spec | Go code | Tests | Checks spec | Maturity |
|---|---|---|---|---|---|
| **Weltenwanderer** (`edeb078`) | `.ddd` deciders: commands, events, states, decide/evolve, guards | **no**: TypeScript/Emmett only | no (snapshot tests are for the generator) | **yes**: exhaustiveness, evolve totality, guard consistency, postconditions | 0 stars, no release, AGPL-3.0, Langium 4.2 |
| **CUE** v0.17.1 | schemas and constraints over data | **types only**: `cue exp gengotypes` (experimental) | no | **yes**: `cue vet` checks YAML against a schema | 6.3k stars, Apache-2.0 |
| **godog** v0.16.0 | Gherkin scenarios | step stubs (`return godog.ErrPending`) | runs scenarios as tests; step code hand-written | no | 2.7k stars, MIT |
| **Quint** v0.33.0 | state-machine spec (TLA+ semantics) | no | **trace data**: `quint run --mbt --out-itf`; the Go driver is hand-written | **yes**: simulator, `quint verify` (Apalache or TLC) | 1.9k stars, Apache-2.0; Go trace reader `itf-go`: 2 stars, README example "TODO" |
| **PGo** (main `401674a`) | Modular PlusCal | **yes**, plus a `distsys` runtime | no | yes, via TLA+ and TLC | 211 stars, no release, research tool for distributed systems |
| **rapid** v1.3.0 | the model is Go code (actions map) | n/a | **yes**: random state-machine runs (`T.Repeat`) | no; finds failing sequences | 903 stars, MPL-2.0 |
| **PICT** v3.7.4 | parameters + `IF … THEN` constraints | no | **rows**: pairwise up to exhaustive combinations (TSV) | constraints only | 1.5k stars, last release 2022 |
| **gotests** v1.9.0 | Go function signatures | no | table-test skeletons; rows hand-written | no | 5.3k stars, Apache-2.0 |
| **exhaustive** (in golangci-lint v2.15.0) | Go enums (typed consts) | n/a | n/a | **yes**: missing enum cases in a `switch` | 350 stars; already in todd's linter image |
| DMN decision tables (Go: zenbpm) | decision tables | **no** Go code generator found; zenbpm is a BPMN/DMN execution server | no | not checked | zenbpm 32 stars |
| Go FSM libraries (qmuntal/stateless, looplab/fsm) | transitions as Go data at runtime | no codegen | no | no (runtime checks) | 1.4k / 3.4k stars |
| TypeSpec, Smithy (smithy-go) | APIs (HTTP, RPC) | clients and servers | no | API shape only | API-focused; does not fit todd's domain |
| Langium, Xtext | your own DSL grammar | you write the generator | you write them | what you write | Langium: TS (Weltenwanderer uses it); Xtext: Java/EPL-2.0 |

Two things are not in the table. TLA+ and Alloy check a spec but generate no code. A GitHub search for "state machine code generator" in Go found only small or runtime-only projects: `matthewjberger/stateless-go` is a runtime library despite its description.

## Weltenwanderer

Base: `https://codeberg.org/weltenwanderer/weltenwanderer/src/commit/edeb078cb992067bd02ef2d135c1e346466a4ea1/` (written `WW/` below).

**Which "weltenwanderer".** GitHub search found no matching repo. `tbsvttr/weltenwanderer2` is an unrelated Rust repo with no description. All other code hits are game or blog strings. The DCB Events notation page names the tool and links to weltenwanderer.dev: "a specification language for domain models that compiles to verified TypeScript, organised around *deciders*" ([dcb-events.github.io `ffb2615` docs/notation/index.md L699](https://github.com/dcb-events/dcb-events.github.io/blob/ffb2615a8f591e3e222bffebd776e7ce45e8be31/docs/notation/index.md#L699)). The maintainer confirmed this is the one.

**What you write.**
- A `context` holds `type`, `command`, `event` and `decider` ([WW/packages/language/src/weltenwanderer.langium L14-L20](https://codeberg.org/weltenwanderer/weltenwanderer/src/commit/edeb078cb992067bd02ef2d135c1e346466a4ea1/packages/language/src/weltenwanderer.langium#L14-L20)).
- A decider lists its commands, events, states, initial state and terminal states ([L66-L74](https://codeberg.org/weltenwanderer/weltenwanderer/src/commit/edeb078cb992067bd02ef2d135c1e346466a4ea1/packages/language/src/weltenwanderer.langium#L66-L74)).
- A `decide(Command, State)` clause either emits events, or rejects with `already`, `forbidden` or `impossible` and a message ([L103-L114](https://codeberg.org/weltenwanderer/weltenwanderer/src/commit/edeb078cb992067bd02ef2d135c1e346466a4ea1/packages/language/src/weltenwanderer.langium#L103-L114)). Its body may hold `require … else reject` guards, a `match` and `ensure` postconditions ([L116-L148](https://codeberg.org/weltenwanderer/weltenwanderer/src/commit/edeb078cb992067bd02ef2d135c1e346466a4ea1/packages/language/src/weltenwanderer.langium#L116-L148)).
- `evolve(State, Event) -> State` names a **fixed** target state, with optional field assignments ([L160-L162](https://codeberg.org/weltenwanderer/weltenwanderer/src/commit/edeb078cb992067bd02ef2d135c1e346466a4ea1/packages/language/src/weltenwanderer.langium#L160-L162)).
- A worked example is [WW/examples/minimal/registration.ddd](https://codeberg.org/weltenwanderer/weltenwanderer/src/commit/edeb078cb992067bd02ef2d135c1e346466a4ea1/examples/minimal/registration.ddd).

**What it checks.** There are eight validators under [WW/packages/language/src/validation/](https://codeberg.org/weltenwanderer/weltenwanderer/src/commit/edeb078cb992067bd02ef2d135c1e346466a4ea1/packages/language/src/validation): exhaustiveness, totality, guard consistency, postcondition derivability, dead code, initial state, terminal states, and an abstract domain they use.
- Exhaustiveness walks every command × non-terminal state and reports each missing `decide` ([exhaustiveness.ts L35-L45](https://codeberg.org/weltenwanderer/weltenwanderer/src/commit/edeb078cb992067bd02ef2d135c1e346466a4ea1/packages/language/src/validation/exhaustiveness.ts#L35-L45)).
- Guard consistency reports guards that contradict each other inside one clause (error), and overlapping clauses for one pair (warning) ([guard-consistency.ts L1-L9](https://codeberg.org/weltenwanderer/weltenwanderer/src/commit/edeb078cb992067bd02ef2d135c1e346466a4ea1/packages/language/src/validation/guard-consistency.ts#L1-L9)).
- The README says: "if it accepts a file, the stated properties hold without runtime checks" ([WW/README.md L9](https://codeberg.org/weltenwanderer/weltenwanderer/src/commit/edeb078cb992067bd02ef2d135c1e346466a4ea1/README.md#L9)). The website's static-verification sign-up suggests that part has not fully shipped (from docs, [weltenwanderer.dev](https://www.weltenwanderer.dev/)).

**What it generates.**
- The CLI has one target: `--target <target> … (default: emmett)`. Anything else is an error: "unknown target … Supported targets: emmett" ([WW/packages/cli/src/main.ts L40](https://codeberg.org/weltenwanderer/weltenwanderer/src/commit/edeb078cb992067bd02ef2d135c1e346466a4ea1/packages/cli/src/main.ts#L40), [L172-L173](https://codeberg.org/weltenwanderer/weltenwanderer/src/commit/edeb078cb992067bd02ef2d135c1e346466a4ea1/packages/cli/src/main.ts#L172-L173)).
- The generators write a TypeScript decider, state and event unions, branded types, smart constructors and Emmett wiring ([WW/packages/generator-emmett/src/generators/](https://codeberg.org/weltenwanderer/weltenwanderer/src/commit/edeb078cb992067bd02ef2d135c1e346466a4ea1/packages/generator-emmett/src/generators)).
- Planned targets are "Axon 5, PostgreSQL, SQLite, DuckDB, and WASM", with status `deferred` ([WW/website/src/data/roadmap.yaml L428-L434](https://codeberg.org/weltenwanderer/weltenwanderer/src/commit/edeb078cb992067bd02ef2d135c1e346466a4ea1/website/src/data/roadmap.yaml#L428-L434)). Go is not among them.
- "Generator snapshot tests" compare `.ddd` input to the expected `.ts` output ([L220-L226](https://codeberg.org/weltenwanderer/weltenwanderer/src/commit/edeb078cb992067bd02ef2d135c1e346466a4ea1/website/src/data/roadmap.yaml#L220-L226)). They are the generator's own tests. "DSL mutation testing" is deferred ([L397-L405](https://codeberg.org/weltenwanderer/weltenwanderer/src/commit/edeb078cb992067bd02ef2d135c1e346466a4ea1/website/src/data/roadmap.yaml#L397-L405)).

**Maturity.**
- The README says "Phase 3 — no released version yet" ([L17](https://codeberg.org/weltenwanderer/weltenwanderer/src/commit/edeb078cb992067bd02ef2d135c1e346466a4ea1/README.md#L17)). The license is AGPL-3.0-or-later ([L44-L46](https://codeberg.org/weltenwanderer/weltenwanderer/src/commit/edeb078cb992067bd02ef2d135c1e346466a4ea1/README.md#L44-L46)).
- From the Codeberg API on 2026-10-22: 0 stars, 0 forks, 65 open issues, no releases. Tags go up to `release/v0.23.1` (2026-02-23), no package is in the Codeberg registry, and `@weltenwanderer/cli` is not on npm (404). The CLI's `package.json` says version `0.0.0` ([WW/packages/cli/package.json L3](https://codeberg.org/weltenwanderer/weltenwanderer/src/commit/edeb078cb992067bd02ef2d135c1e346466a4ea1/packages/cli/package.json#L3)).
- Measured from `git log`: 355 commits. 342 are from February 2026 (the repo was created 2026-02-18), then 2 in March, 8 in May and 3 in October.
- Weltenwanderer specifies its own compiler in separate `.allium` files ([WW/specs/](https://codeberg.org/weltenwanderer/weltenwanderer/src/commit/edeb078cb992067bd02ef2d135c1e346466a4ea1/specs)). I did not research that format.

### Measured: todd's production-edit rules as a decider

Setup:
- I used a copy of `packages/{language,generator-emmett,cli}` at `edeb078`, with the website and release tooling removed from the workspace.
- `bun install` in `oven/bun:1.3.9-slim` failed in the postinstall step `langium generate`, with `TypeError: "/undefined#/$defs/languageItem" cannot be parsed as a URL`, from `jsonschema@1.5.0`. It failed the same way with the project's own `bun.lock`.
- Running the same `langium.js generate` and `tsc -b` under `node:22-slim` worked. The CLI then ran under bun.
- So building it took two toolchain images.

The spec: state = result before the edit (`Green | Red | Unscaffolded | Amber`). Command = `EditProduction { after: Result, survivors: Int }`. Events = `Allowed { cause }` and `Denied { cause }`. Four `decide` clauses copy `check`, `checkRed`, `checkScaffold` and `checkAmber` in simplified form ([../cmd/todd/main.go L103-L127](../cmd/todd/main.go#L103-L127), [L132-L191](../cmd/todd/main.go#L132-L191), [L403-L414](../cmd/todd/main.go#L403-L414), [L418-L429](../cmd/todd/main.go#L418-L429)):

```
decide(EditProduction, Green) -> [Denied { cause: "green" }]
decide(EditProduction, Red) {
  match after == "green" && survivors > 0 {
    true -> [Denied { cause: "over-implemented" }]
    _ -> [Allowed { cause: "red" }]
  }
}
```

Results:

| Run | Command | Outcome |
|---|---|---|
| validate the full spec | `bun …/cli/src/main.ts validate todd.ddd` | `✓`, exit 0 |
| validate with the Amber clause deleted | `… validate missing.ddd` | exit 1: `Missing decide clause for (EditProduction, Amber) in decider ProductionEdit` |
| generate | `… generate todd.ddd --output out` | 10 files, 224 lines of TypeScript; `decide` is a `switch` over the command and the state, as written |
| type-check the generated decider | `tsc --noEmit --strict …/production-edit-decider.ts` | `TS2300: Duplicate identifier 'Result'`: the user type `Result` and the generator's `Result<T,E>` are both imported. (Missing `@event-driven-io/emmett` errors were expected and ignored.) |

What the run shows:
- **The exhaustiveness check is useful.** It is the one property todd's Go switches do not get for free.
- **todd's data does not fit the model.**
  - "The tree after the edit" has to be a command field (a string here, since commands have only plain fields), not a state.
  - The next state cannot follow `after`. Every `evolve` had to map back to the same state, so the decider's state machine is empty.
  - The real `checkRed` also needs uncovered lines and the two mutation passes, and `checkRefactor` needs two kill sets to compare ([L488-L550](../cmd/todd/main.go#L488-L550)). In `.ddd` those would be more opaque command fields, and the hand-written tool layer would compute them anyway.
- **It is immature.** A generated file that does not compile from a three-word type alias says as much.

## todd's domain, as the code and docs state it

- **Stateless.** "Every check = f(before tree, after tree)" (Q24, [00-decisions.md L34](../docs/decisions.md#L34)).
- **Inputs.** The edit kind comes from `Classify`: every `*.go` that is not `_test.go` is production ([../internal/lang/golang/golang.go L17-L25](../internal/lang/golang/golang.go#L17-L25)). Test results are the enum `Green, Red, Amber, Unscaffolded` ([../internal/lang/lang.go L16-L24](../internal/lang/lang.go#L16-L24)) plus an amber cause. Mutation and coverage results come in through the tool layer.
- **Output.** `verdict{allow|deny, cause, reason}` ([../cmd/todd/main.go L98-L99](../cmd/todd/main.go#L98-L99)). The cause comes from Q54's fixed list ([00-decisions.md L63](../docs/decisions.md#L63)), and tools compare the code, never the prose ([ADR 0002](../docs/adr/0002-cause-codes-lead-deny-reasons.md)).
- **Rules today.**
  - Production edits: `check` dispatches on the result before. Then `checkRed`, `checkScaffold` and `checkAmber` dispatch on the result after, plus survivors.
  - Test edits: `checkTest` dispatches on the result after ([L470-L483](../cmd/todd/main.go#L470-L483)). `checkRefactor` decides `test-passes`, `refactor`, `no-production-code` or `test-weakened` ([L488-L550](../cmd/todd/main.go#L488-L550)).
  - That is about 15 (kind, before, after, mutation outcome) → cause rows. `refactor-breaks-tests` and `untested-change` are in the catalogue but still pending #72 (none of `cmd/todd` returns them).
- **The plan in #139.** The tool layer (`runTests`, `mutantSet`, `testUnits`, `covered`, `shadowWith`) stays hand-written. A pure layer holds the verdict "for given results (red/green/amber before and after, survivors, kill sets, coverage map)", with unit tests on fixed inputs.

So the part a generator could produce is small: a pure function of about 15 rows over three small enums and two sets. The large and risky part is the tool layer: Docker, the exec prefix, mutago, coverage, shadow copies. No spec tool generates that.

## What would be generated, and what stays hand-written

Inference, for any spec → Go generator, Weltenwanderer included if it had a Go target.

| Part | Generated? |
|---|---|
| Enums for result, edit kind and cause (Q54) | could be (CUE `gengotypes`, or `stringer`-style `go generate`) |
| The pure verdict function (#139) | could be, from a decision table or decider |
| Its table test | could be, from the same spec. But a test generated from the same spec as the code checks only the generator, not the rules (inference) |
| Tool adapters (`go test -json` parsing, unscaffolded helper), mutago runs, coverage map, shadow copies, exec prefix, Docker | **hand-written**: no tool in the table models them |
| Catalogue, fixtures, corpus runner | hand-written, as today (ADR 0001, 0003) |

## Fit with the repo rules

**Deterministic sources first (Q49, [L58](../docs/decisions.md#L58)).** Every tool here is deterministic. This rule is about reading tool output, and it does not rule any of them out. Only the Weltenwanderer CLI's validator output is text: its exit code (0/1, measured) is structured, the message is not.

**Docker first-class (Q41).**
- Weltenwanderer needs bun, and in my run also Node.
- Quint needs Node and a JVM for Apalache.
- CUE, godog, gotests and rapid are Go, and would run in todd's existing `go` service.
- `exhaustive` already ships in the `golangci/golangci-lint:v2.15.0` image that `make lint` uses ([../compose.yaml L15-L17](../compose.yaml)). It is not enabled in [../.golangci.yml](../.golangci.yml), which keeps the default linters.

**Test-first through a red test, and the guard.**
- **Generated Go files are production code to todd.** `Classify` has no exception for `// Code generated … DO NOT EDIT.` headers ([golang.go L17-L25](../internal/lang/golang/golang.go#L17-L25); a grep for "generated" in `internal/` and `cmd/` finds nothing). So a regenerated file needs a red test before it is written.
- **The guard blocks the generator itself.** The generator writes through Bash, not Edit/Write. Q23 counts a code change by a non-write tool as a bypass, to be reverted unless its command prefix is allowed in `todd.yaml` ([00-decisions.md L31](../docs/decisions.md#L31)). `todd.yaml` does not exist yet (Q20, Q28). So today a generator run would be denied or reverted. Checked against Q23's text, not run.
- **The over-implemented gate judges generated lines like any other (Q57, [L66](../docs/decisions.md#L66)).** The cycle's changed lines include every changed production file, so each generated line must be covered and every mutant on it detected. Generators tend to emit defensive code no test demands, such as the `return Ok([])` after an exhaustive `if` in the measured output. Under Q57 and Q26 (no arid exceptions) that is a deny (inference). I found no skip for generated files in mutago v2.10.37: a code search for "generated" in `quality-gates/mutago` returned no hit, which is weak evidence.
- **Net effect.** A generator adds a third kind of change: a spec edit with generated production code. todd has no rule for it today. The spec file would be "other" (not gated), and the generated code would be gated as if hand-written. Adding a rule just for that would go against ADR 0001's stance: only rules every project needs.

## Can `catalogue.yaml` be the spec instead?

**What it holds.** Per step: `kind`, `does`, `expect`, `cause`, `after`, and optional `pending` ([testdata/corpus/catalogue.yaml L1-L6 at 1d07a51a](https://github.com/s0enke/todd/blob/1d07a51a/testdata/corpus/catalogue.yaml#L1-L6); type in [corpus_test.go L31-L44 at 1d07a51a](https://github.com/s0enke/todd/blob/1d07a51a/corpus_test.go#L31-L44)). It has 81 scenarios and 134 steps, all `kind: edit` (measured with `grep`). By ADR 0003 it is the single source of expected verdicts ([ADR 0003](../docs/adr/0003-verdicts-only-in-the-catalogue.md)). In that sense it already *is* the domain spec, written as examples.

**Why it cannot drive the pure function's table tests directly:**
- **The edit kind is missing.** Whether a step edits a test or production file is in the per-language fixture, not the catalogue.
- **The result of a rejected edit is missing.** A denied step "leaves the tree as it was" (CONTEXT.md, *Step*), so `after` is the old result. The shadow-copy result that caused the deny is not written down.
- **Mutation and coverage outcomes are missing.** These are what tell `over-implemented`, `test-weakened` and `refactor` apart, and the catalogue never states them.
- **The before result is only implicit.** It is the previous step's `after`, or the base tree's result for step 1.

**What would work without a new DSL (inference):**
1. **Layer 1 (pure):** one hand-written Go table over (kind, before, after, mutation outcome) → (allow/deny, cause). It covers the full cross product of the enums, so it gives the exhaustiveness check Weltenwanderer showed. Each row cites a catalogue scenario where one exists. At about 15 rows, that is less code than a generator plus its build.
2. **Layer 2 (real tools):** the catalogue and fixtures stay as they are and drive in-process scenario runs (#139). If a layer-2 run also recorded the inputs it passed to the pure function, a test could check that every catalogue step maps to a layer-1 row with the same cause. That ties the two layers together without generating code.
3. **A cause-list check:** the Q54 causes become Go constants, and a test checks that every `cause:` in the catalogue is one of them. That is cheap and deterministic. A CUE schema with `cue vet` ([cmd/cue/cmd/vet.go L25-L60 at v0.17.1](https://github.com/cue-lang/cue/blob/v0.17.1/cmd/cue/cmd/vet.go#L25-L60)) could do the same, but it adds a tool for one enum.
4. **Optional:** turn on `exhaustive` in golangci-lint, so a new `lang.Result` value cannot be missed in a `switch` ([nishanths/exhaustive README L5](https://github.com/nishanths/exhaustive/blob/v0.12.0/README.md#L5); in golangci-lint since v1.28.0, [builder_linter.go L253-L256 at v2.15.0](https://github.com/golangci/golangci-lint/blob/v2.15.0/pkg/lint/lintersdb/builder_linter.go#L253-L256)).

## The alternatives, with sources

**CUE v0.17.1.**
- `cue exp gengotypes` "generates Go type definitions from exported CUE definitions". It is marked "WARNING: THIS COMMAND IS EXPERIMENTAL" ([cmd/cue/cmd/exp.go L72-L87](https://github.com/cue-lang/cue/blob/v0.17.1/cmd/cue/cmd/exp.go#L72-L87)). It makes types, not logic.
- `cue vet` validates YAML files against a schema ([vet.go L35-L55](https://github.com/cue-lang/cue/blob/v0.17.1/cmd/cue/cmd/vet.go#L35-L55)).
- Fit: it could check the catalogue's shape and cause list. It cannot express or generate the verdict logic.

**godog v0.16.0.**
- For undefined steps, godog prints Go stubs that `return godog.ErrPending` ([internal/formatters/undefined_snippets_gen.go L27](https://github.com/cucumber/godog/blob/v0.16.0/internal/formatters/undefined_snippets_gen.go#L27)). The step code is hand-written.
- Fit: the catalogue is already a scenario format with a Go runner (Q53). Gherkin would replace YAML with prose steps and add a matching layer. That conflicts with ADR 0001 ("corpus is data") for no gain (inference).

**Quint v0.33.0 (model-based testing).**
- `quint run bank.qnt --mbt --n-traces=10000 --out-itf=…` writes traces with `mbt::actionTaken` and `mbt::nondetPicks` ([docs/content/docs/model-based-testing.mdx L65-L77](https://github.com/quint-co/quint/blob/v0.33.0/docs/content/docs/model-based-testing.mdx#L65-L77)).
- The supported driver library is Rust (Quint Connect). For other languages the docs say "you might want to consider building a version of Quint Connect for your language" ([L7](https://github.com/quint-co/quint/blob/v0.33.0/docs/content/docs/model-based-testing.mdx#L7), [L56](https://github.com/quint-co/quint/blob/v0.33.0/docs/content/docs/model-based-testing.mdx#L56), [L84](https://github.com/quint-co/quint/blob/v0.33.0/docs/content/docs/model-based-testing.mdx#L84)).
- The docs themselves call code generation from a spec something that "gets weird in many ways" ([L20](https://github.com/quint-co/quint/blob/v0.33.0/docs/content/docs/model-based-testing.mdx#L20)).
- `quint verify` model-checks with Apalache or TLC ([docs/content/docs/quint.md L347-L353](https://github.com/quint-co/quint/blob/v0.33.0/docs/content/docs/quint.md#L347-L353)).
- The Go ITF reader `informalsystems/itf-go` has 2 stars, a last push in 2023, and a README whose example is "TODO" ([README](https://github.com/informalsystems/itf-go/blob/main/README.md)).
- Fit: todd's verdict has no interesting state over time (Q24). The value of model checking is low for a 15-row table (inference).

**PGo.**
- "a source to source compiler that translates Modular PlusCal … into Go programs", with a `distsys` runtime library ([README.md L3-L9 at `401674a`](https://github.com/DistCompiler/pgo/blob/401674a6901d6d306ce4ca22566880e876f2708f/README.md#L3-L9)).
- It is the only spec → Go *logic* generator found that also has a model checker. But it targets distributed processes, has no release, and brings its own runtime. It does not fit a pure function.

**rapid v1.3.0.** `T.Repeat` "executes a random sequence of actions (often called a 'state machine' test)" ([statemachine.go L22-L29](https://github.com/flyingmutant/rapid/blob/v1.3.0/statemachine.go#L22-L29)). The model is Go code, so there is no generator. Fit: property tests over the pure function, such as "an after-result of green from amber is never allowed". It stays in Go. Its random inputs are seeded and replayable, but each run is a new sample, and todd wants exact, listed cases (inference).

**PICT v3.7.4.** A model file lists parameters, then `IF … THEN` constraints. `/o:N` sets the combination order, and the order equal to the number of parameters gives an exhaustive suite ([doc/pict.md L29](https://github.com/microsoft/pict/blob/v3.7.4/doc/pict.md#L29), [L38-L46](https://github.com/microsoft/pict/blob/v3.7.4/doc/pict.md#L38-L46), [L67](https://github.com/microsoft/pict/blob/v3.7.4/doc/pict.md#L67), [L75-L87](https://github.com/microsoft/pict/blob/v3.7.4/doc/pict.md#L75-L87)). Fit: it would list input rows for layer 1, but todd's cross product is small enough to write by hand. It is a C++ binary with its last release in 2022.

**gotests v1.9.0.** "automatically creates table-driven tests from your source code". It writes the skeleton, and the rows are yours ([README.md L3](https://github.com/cweill/gotests/blob/v1.9.0/README.md#L3)). Fit: a one-time scaffold at most.

**DMN in Go.** GitHub search (`dmn`, `decision table`, language Go) found execution engines and small libraries. Examples are `pbinitiative/zenbpm` ("A high available BPMN process and DMN decisions execution server", 32 stars), `global-soft-ba/decisionTable` (archived) and `baor/decisiontable` (last push 2022). None generates Go code. A runtime rules engine would move todd's verdict out of typed Go into data read at runtime. The compiler and linters would no longer see the rules, and todd would gain a dependency for 15 rows (inference).

**Langium / Xtext.** These are workbenches for writing your own DSL. Weltenwanderer is built on Langium 4.2 ([WW/packages/cli/package.json L17](https://codeberg.org/weltenwanderer/weltenwanderer/src/commit/edeb078cb992067bd02ef2d135c1e346466a4ea1/packages/cli/package.json#L17)). A todd DSL on one of them means writing the grammar, the validator and a Go generator ourselves, in TypeScript or Java. That is far more code than the verdict function.

## Open questions

1. Should the pure verdict function from #139 take one input struct (kind, before, after, amber cause, survivors on changed lines, lost kill-set entries, uncovered lines) whose fields are exactly what the tool layer measures? That shape decides whether a layer-1 table can be written at all.
2. Should layer 2 record those inputs per catalogue step, so a test can check that the catalogue and the layer-1 table agree (point 2 above)? Or is the shared cause list enough?
3. Should `exhaustive` be turned on in `.golangci.yml`? It is the Go-native form of the one Weltenwanderer check that helped in the trial.
4. If todd ever ships generated code (for example `stringer` for causes), how does Q23's prefix exception in `todd.yaml` cover `go generate`? And does the over-implemented gate need a deterministic rule for `// Code generated … DO NOT EDIT.` files (the header is a Go convention, but reading it is a text match on source, not tool output)?
