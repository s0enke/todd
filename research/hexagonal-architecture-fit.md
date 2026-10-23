# Is hexagonal architecture (ports and adapters) a good fit for todd?

**Short answer.** Partly. todd already has the core of the pattern: a pure rules core (`judge.Transition`, Q60), a named driving side ("Harness adapter") and a named driven side ("Language adapter", "Exec prefix") in `CONTEXT.md`. Adopting the full pattern would mean ports and test doubles for every driven dependency (toolchain, git, filesystem, clock). That fits todd badly: todd is mostly orchestration of real tools, and most of its bugs so far were in real tool behaviour that a double would have hidden (#128, #166/#171, ADR 0005). My judgement: draw a port only where a second implementation exists or is planned (languages, harnesses). Make the tool-run boundary one concrete module (#158), not an interface, and keep testing it against the real tools (#139 layer 2). Hexagonal gives no reason to unpark #158 early.

Sources say what the pattern claims. Everything under "Fit" and "Recommendation" is my judgement unless it cites a source.

## What the pattern claims (primary sources)

| Source | Claim |
|---|---|
| Cockburn, "Hexagonal architecture", HaT Technical Report 2005.02, v0.9, 2005-09-04 ([alistair.cockburn.us](https://alistair.cockburn.us/hexagonal-architecture/)) | Intent: the application can be "driven by users, programs, automated test or batch scripts" and can be developed and tested apart from its run-time devices and databases. |
| same | Driving vs driven: "A primary actor is an actor that drives the application". A secondary actor is one "that the application drives, either to get answers from or to merely notify". Primary ports go on the left, secondary ports on the right. |
| same | The app is "blissfully ignorant of the nature of the input device". |
| same | Testing through ports: "The natural test adapter to substitute for a primary actor is FIT", and "...for a secondary actor such as a database is a mock". |
| same | Port count is not fixed: "The hexagon is not a hexagon because the number six is important". "What exactly a port is and isn't is largely a matter of taste". He favours 2 to 4 ports. |
| same | The article names no costs and no cases where the pattern is not needed. |
| Cockburn & Garrido de Paz, *Hexagonal Architecture Explained* (Humans and Technology Press, 2024 preview; [listing](https://www.goodreads.com/en/book/show/213172609-hexagonal-architecture-explained)) | **Not accessed.** A figure caption in the public figures PDF reads "The configurator introduces the actors" ([search result](https://alistaircockburn.com/figs%20hexarch%20book.pdf)). Nothing from the body text is used here. |
| Palermo, "The Onion Architecture: part 1", 2008-07-29 ([jeffreypalermo.com](https://jeffreypalermo.com/2008/07/the-onion-architecture-part-1/)) | "all coupling is toward the center". "This architecture is not appropriate for small websites. It is appropriate for long-lived business applications as well as applications with complex behavior." |
| Martin, "The Clean Architecture", 2012-08-13 ([blog.cleancoder.com](https://blog.cleancoder.com/uncle-bob/2012/08/13/the-clean-architecture.html)) | Folds hexagonal, onion and others into one rule: "source code dependencies can only point inwards". Benefit: "The business rules can be tested without the UI, Database, Web Server, or any other external element." |
| Freeman, Mackinnon, Pryce, Walnes, "Mock Roles, not Objects", OOPSLA 2004 ([jmock.org/oopsla2004.pdf](http://jmock.org/oopsla2004.pdf)); Freeman & Pryce, *Growing Object-Oriented Software, Guided by Tests* (2009) | Heuristic "Only mock types you own": put an adapter around a third-party API, mock the adapter, and test the adapter with integration tests against the real thing. **Unverified wording:** the PDF could not be read here. The heuristic name and the wrapper advice come from [secondary summaries](https://markhneedham.com/blog/2009/12/13/tdd-only-mock-types-you-own/) and from [InfoQ on Freeman/Pryce](https://www.infoq.com/news/2008/08/Mock-Roles-Pryce-and-Freeman). GOOS's ports-and-adapters chapter is cited from memory, not re-checked. |

## Go-specific guidance

- **Interfaces belong to the consumer.** "Go interfaces generally belong in the package that uses values of the interface type, not the package that implements those values." Also: "Do not define interfaces on the implementor side of an API 'for mocking'", and "Do not define interfaces before they are used: without a realistic example of usage, it is too difficult to see whether an interface is even necessary" ([Go Code Review Comments, Interfaces](https://go.dev/wiki/CodeReviewComments#interfaces)).
- **Keep interfaces small.** "The bigger the interface, the weaker the abstraction." "A little copying is better than a little dependency." ([Go Proverbs](https://go-proverbs.github.io/), Rob Pike, Gopherfest 2015)
- **Layout.** Start with one file and split off supporting packages "as needed". "It's recommended to keep packages in `internal` as much as possible" ([go.dev/doc/modules/layout](https://go.dev/doc/modules/layout)). Go's guidance names no layers.

Taken together, Go's guidance argues against declaring ports up front. An interface earns its place when a consumer has a second implementation to switch between.

## todd mapped onto the pattern

### Core (inside the hexagon)

| Part | Where | State |
|---|---|---|
| Transition rules (red/green/amber/unscaffolded → verdict or next step) | `internal/judge/transition.go:31` | Pure, table-tested (Q60). Already a hexagonal core. |
| Gate verdicts from survivors | `internal/judge/judge.go:26` (`OverImplemented`), `:35` (`Refactor`) | Pure. |
| Change scope | `internal/cycle/scope.go` (`ScopeOf`) | Rules are mixed with driven calls: it runs `git` itself (`cycle.go:18`, `:34`, `:69`) and assumes Go's package = directory (`scope.go:41`). |
| Rules still in the driver | `cmd/todd/main.go:394-405` (`no-production-code`, no-tests fast path), `:426-435` (lost-mutant compare → `test-weakened`), `:139` and `:388` (per-mutant timeout formula, duplicated) | These are verdict rules outside `judge`. Q60 asks for "every rule that picks a verdict from test results" in judge. These rules pick from mutation results, so Q60 does not cover them yet. |

### Driving side (primary actors)

| Port (as Cockburn would name it) | Adapter today | Seam? |
|---|---|---|
| "Judge this file change" | `todd check <dir> <file>`, verdict JSON (`main.go:32-39`) | **Yes.** Q25 already made `check` the harness-free core entry, with the Claude hook as a "shim" around it (`main.go:64`). This is a driving port in all but name. |
| same | Claude PreToolUse hook: payload parsing at `main.go:49-90`, the Claude payload type and `applyTool` in `shadow.go:12-26` (next to `shadowCopy`, `shadow.go:61`), Claude output in `deny` (`main.go:800-813`) | Partial. It calls `check`, but it lives inside `main()` with no unit of its own. |
| "What is the tree's result" | `todd result <dir>` (`main.go:28-31`, `:609`) | Yes, as a CLI command. |
| Future | IDE (#35), git hooks, CI, `todd watch` (Q25, CONTEXT "Harness adapter") | Planned, none started. |

### Driven side (secondary actors)

| Port | Adapter today | Seam? |
|---|---|---|
| Language toolchain: classify, test run + parse, analysis, coverage, units map, mutation | `lang.Language` (`internal/lang/lang.go:78-132`, **18 methods**; #159 counted 17), one implementation `golang.Go` | An interface exists but is shallow: argv builders paired with parsers. `cmd/todd` knows each pair's protocol (#159). `golang.Go{}` is hardcoded at `main.go:29`, `:35`, `:65`. |
| Process runner + exec prefix + watchdog | `runWithin` (`main.go:740-777`), `run` (`:730`) | A **process-level** seam: `TODD_EXEC` swaps the runner, and tests already put stub scripts there (`scenario_test.go:609`, `:655`, `:1040`, `:1343`, `:1408`, `:1461`). There is no Go-level seam. |
| Config | `loadConfig` (`main.go:635`), called deep in helpers (`:254`, `:336`, `:514`, `:549`, `:591`) | Not a seam; #158 Q3 would read it once. |
| Shadow copy / filesystem | `shadowWith` (`main.go:308`), `shadowCopy` (`shadow.go:61`), plus direct `os.ReadFile` in rules (`main.go:390`, `:444`, `:479`) | No seam. #158 counts 8 shadow sites. |
| VCS | `exec.Command("git", ...)` in `internal/cycle` (`cycle.go:18`, `:34`, `:69`). Runs on the host, not through the exec prefix (ADR 0005). | No seam. |
| Clock / deadline | `time.Now` (`main.go:127`, `:371`), `time.After` (`:756`). No deadline per check (#82). | No seam. |

### Glossary vs the pattern

"Harness adapter" maps to primary adapters. "Language adapter" maps to a secondary adapter for one actor family (the toolchain). "Exec prefix" is a configurable secondary adapter at the process boundary. The glossary has no word for the port itself, and git, the filesystem and the clock have no glossary entry. CONTEXT says "Avoid: plugin, driver, runner" for the language adapter, which matches Cockburn's vocabulary.

## Fit: where it helps

- **More harnesses and languages are explicit goals.** CONTEXT names later agents, IDEs, git hooks and CI as harnesses. The decisions table names Python, PHP and TS as targets, with Q43 "one package per language". Those are real second implementations, which is what Go's guidance asks for before an interface.
- **Fast tests of the core.** Q60 moved transitions into `judge`, so "mutants there meet only judge's tests (ms) instead of `cmd/todd`'s (~5 s each)". The open slices of #139 push further the same way: pull rules out of the driver and test them without tools. That is Martin's "tested without ... any other external element".
- **The e2e cost is real.** TestCorpus is ~87% of test time (1258 of 1438 test-seconds) and was selected in 10 of 11 commits (#156 PoC comment). A guarded `cmd/todd` edit took 5m06s, with 137 s in coverage map plus pass 2 because `cmd/todd` had no tests of its own (#139 comment). More logic behind pure functions means fewer mutants go to the slow pass.
- **One tool-run boundary.** The 8 shadow sites, 6 deep `loadConfig()` calls and 4 failure-to-prose translations (#158) are what a secondary adapter is meant to absorb.

## Fit: where it costs or misleads

- **Doubles hide exactly the bugs todd has had.** Most fixes so far were about how real tools behave across processes and containers:
  - #128: stale PASS from Go's test cache under `-trimpath` (`research/test-result-cache.md`).
  - #166/#171: `GOCOVERDIR` leaking to child processes, now scrubbed in `runWithin` (`main.go:745`).
  - #63: build cache across shadow paths.
  - #65 and #59: compose project and network traps.
  - ADR 0005: git in shadow copies (ownership check, VCS stamping, `diff.noprefix`, gitlinks).

  A mocked runner or mocked git would pass in every one of these cases. GOOS's own answer, "only mock types you own" and integration-test the adapter, points to what #139 already decided: "Real mutago is kept per scenario ... Recorded or fake tool output alone would miss that."
- **Small app, small core.** `judge` is ~190 lines. The rest of todd is the driven side. Palermo limits onion to "long-lived business applications as well as applications with complex behavior", not small apps. Cockburn's article states no costs at all, so it gives no counterweight.
- **The project's own rules.** "No abstractions for single-use code" and "No 'flexibility' or 'configurability' that wasn't requested" (`~/CLAUDE.md`, §2; the user-level file, not the repo's). Go Code Review Comments says not to define interfaces before a realistic use. Ports for git, the filesystem or the clock have no second implementation in view.
- **A wide interface is not a port.** `lang.Language` already shows the failure mode: the interface is nearly as wide as the implementation (#159). That runs into "the bigger the interface, the weaker the abstraction". Adding more ports of that shape would make it worse.
- **Mocks turn into guarded tests.** Tests coupled to internals add friction, because todd's own test-weakened gate judges their refactors (#139, "What is lost").

### Decisions that already settle parts

| Decision | What it settles |
|---|---|
| Q24 and the "Principle" row | Core checks are harness-agnostic and work on file-system snapshots, with harness adapters added on top. This is the driving side of the hexagon, already decided. |
| Q25 | `todd check` is the core entry, and the Claude hook is a shim. |
| Q43 | A built-in language interface, one package per language, no runtime plugins; new capabilities are methods on it. Note: #159 proposes deep operations instead of more methods, which partly revises the second half. |
| Q41 | One exec prefix in front of every tool, run via `/bin/sh -c`. The process boundary is the adapter. |
| ADR 0005 | Git runs on the host, outside the shadow copy and the exec prefix. VCS is a separate driven actor with its own runtime. |
| Q60, #139 | Rules go into pure `judge`, the tool layer stays real, and the corpus stays the spec. |
| Repo CLAUDE.md | "Work test-first through the scenario tests (the todd binary is the seam)." #139 proposes to change this rule. |

## Recommendation (judgement)

**Partial: ports only where a second implementation exists or is planned. No full hexagonal.**

1. **Core.** Keep moving verdict rules out of `cmd/todd` into `judge`: the `test-weakened` compare, the `no-production-code` and no-tests rules, and the per-mutant timeout formula. This is #139's pure layer. Nothing new to name.
2. **First seam: the tool-run module (#158) as a concrete type, not an interface.** It is the secondary adapter for "run a tool on a variant of the tree": shadow copy, config, exec prefix, deadline (#82), typed failures. Test it against real processes with stub-script prefixes, as #158 Q4 proposes and `scenario_test.go` already does. That follows GOOS: the adapter is integration-tested, not mocked. #158 is parked as cleanup that is not on #156's path, and this note gives no reason to change that.
3. **Language port (#159): this is where an interface earns its place.** Python is the planned second language (decisions table, Q38), and #159 names a fake language for driver tests as the second implementation. Shrink it to a few deep operations on top of the #158 module, defined in the consuming package (Go Code Review Comments).
4. **Harness port: wait.** `todd check` already is the driving port (Q25). Extract a harness adapter type when a second harness (git hook, CI, IDE #35) starts. Until then, the Claude parts at `main.go:49-90`, `shadow.go:12-26` and `:800-813` could at most move into one file, a cosmetic change I am not recommending on its own.
5. **No ports for git, the filesystem or the clock.** Each has one implementation, and ADR 0005 shows git's trouble is real-world behaviour. The deadline (#82) belongs inside the #158 module, not behind a clock interface.

So "hexagonal" works as a lens: it confirms the existing glossary split and the #139 pyramid. It does not work as a target structure. The order the issues already give (#139 slices → #158 → #159) is the order this lens suggests too.

## Unverified

- The 2024 book's content (not accessed).
- The exact wording of "Only mock types you own" in the 2004 paper (PDF not readable here) and GOOS's ports-and-adapters chapter (from memory).
- The method count: `lang.go` has 18 methods today, while #159 counted 17. Not checked which method was added since.
