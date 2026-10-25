# Human-facing enforcement of test-first / red-green-refactor (pre-AI prior art)

Scope note: this complements `reports/TDD conformance and agent guards.md`, which already covers Zorro, Besouro, TDD-Guide (Mishali 2008, the only academic tool that could block), TDDViz, Borle et al. and the 2025-26 agent guards. Those are not repeated here except where re-verified. Search budget was ~20 tool calls, so coverage is broad but not exhaustive (see Gaps).

## Which human-facing tools block or flag edits/commits that break TDD order, and how do they decide?

### Takeaway
Pre-AI enforcement for humans falls into three families: (1) **revert-based workflows** (TCR and the IntelliJ auto-revert plugin), which act on the *outcome* of a test run or a timer and delete work after the fact; (2) **kata platforms** (cyber-dojo), which record a red/amber/green light per run and only report; (3) **autograders** (Web-CAT and descendants), which grade test validity and coverage (later mutation score) at submission time and do not check order. None judges a single proposed edit *before* it lands, and none ties the red→green step to a mutation check on the changed lines.

### Cited Findings

**TCR – test && commit || revert (2018, practitioner workflow, still in use)**
- Kent Beck introduced "test && commit" as part of the "Limbo on the Cheap" experiment; the *revert* half was suggested by Oddmund Strømme: "I introduced 'test && commit', where every time the tests run correctly the code is committed. Oddmund Strømme… suggested that if the tests failed the code should be reverted. I hated the idea so I had to try it." — [Beck, test && commit || revert (search snippet of Medium post)](https://medium.com/@kentbeck_7670/test-commit-revert-870bbd756864); companion post [Limbo on the Cheap](https://medium.com/@kentbeck_7670/limbo-on-the-cheap-e4cfae840330). The post dates from September 2018 per the search summary (Medium returned 403 to direct fetch; mirror read via [readmedium](https://readmedium.com/test-commit-revert-870bbd756864)).
- Decision signal: the test command's exit status. Effect: on any failure the working change is reverted ("kind of nice to have incorrect code instantly deleted"; changes that violate the strategy are "instantly reverted", which forces small diffs) — [readmedium mirror of Beck's post](https://readmedium.com/test-commit-revert-870bbd756864).
- Known flaw in the naive command: a non-compiling project is reverted too, and a newly written failing test gets deleted — Thomas Deniffel, "TCR variants" (2018), as quoted in search results ("As soon as your project does not compile it reverts and as soon as the current test fails, the test gets deleted.") — [Deniffel, TCR variants](https://medium.com/@tom-010/tcr-variants-test-commit-revert-bf6bd84b17d3) (403 on direct fetch; claim from search snippet only).
- A variant that splits test from production: kjetiljd/tcr "compiles, verifies, commits on a green run, and notifies plus reverts **production-code** changes on a red run"; `revertIt` "preserves non-production changes" and uses `TCR_PROD_PATH` (a path prefix) to identify production code. Created 2021, last push 2026-07 — [kjetiljd/tcr README](https://github.com/kjetiljd/tcr) (repo metadata via GitHub API).
- Elixir "Limbo" package: basic mode commits on green and otherwise does nothing; advanced mode commits on green, else reverts — [hex.pm limbo files](https://hex.pm/packages/limbo/0.1.3/files) (search summary).

**IntelliJ auto-revert-plugin (Dmitry Kandalov, 2012–2025)**
- Three parts: (a) **auto-revert**: a timer starts when VCS changes appear, resets on commit/revert, and reverts all changes at zero — timeout-based, not test-based; (b) **change-size watchdog** (~2015): notifies when the changelist exceeds a line threshold and can **block the commit dialog** until the change is smaller; (c) **TCR mode** (after Beck's 2018 talk): cannot commit without running a test; failing test reverts the changelist, passing test commits. Idea from a 2012 London meetup / code retreats with a 5-minute timeout, credits Strømme, Barlindhaug and Tjensvoll Johannessen for TCR — [dkandalov/auto-revert-plugin](https://github.com/dkandalov/auto-revert-plugin).
- Repo created 2012-06, last push 2025-11, 112 stars, not archived — GitHub API on [the repo](https://github.com/dkandalov/auto-revert-plugin).

**cyber-dojo (kata platform, 2010s–today, maintained)**
- Each test run produces one traffic light: red = "tests ran but one or more failed"; amber = "tests did not run, eg syntax error"; green = "tests ran and all passed"; plus a timeout light — [cyber-dojo blog, traffic lights (2014)](https://blog.cyber-dojo.org/2014/10/cyber-dojo-traffic-lights.html).
- An optional **test prediction** setting lets the learner predict the colour before running; lights then show correct/incorrect predictions, and a revert icon marks an "auto-revert back to green" — [same post](https://blog.cyber-dojo.org/2014/10/cyber-dojo-traffic-lights.html). (The post's archive date is 2014; when prediction/auto-revert were added is not stated.)
- **How colour is decided: per-language Ruby lambdas that regex-match stdout+stderr.** Example (javascript-cucumber-mocha): `return :amber if /SyntaxError/.match(output)`, `/ReferenceError/` → amber, progress-line patterns with `F`/`P` → red, otherwise `:green` — [red_amber_green.rb](https://github.com/cyber-dojo-languages/javascript-cucumber-mocha/blob/5a9563eaad9f1adaf316cc00591d8b86884a639f/docker/red_amber_green.rb). The same file is copied into many language images (csharp-nunit, javascript-jasmine, clojure-midje, …) — GitHub code search over [cyber-dojo-languages](https://github.com/cyber-dojo-languages).
- Maintenance: cyber-dojo/web last push 2026-10-12 — GitHub API on [cyber-dojo/web](https://github.com/cyber-dojo/web).

**Web-CAT and test-first autograding (Edwards, Virginia Tech, 2003– , maintained)**
- Edwards' approach ("Teaching Software Testing: Automatic Grading Meets Test-first Coding") grades students' *own tests*: validity (run student tests against a correct reference implementation), completeness (coverage), plus instructor tests — [Edwards, teaching-testing.pdf](https://www.cs.tufts.edu/~nr/cs257/archive/stephen-edwards/teaching-testing.pdf) (via search summary).
- Scale reported by the developer: 1,642 course sections, 39 universities, 4,368,856 submissions from 49,758 students as of Sept 2020 — [Edwards homepage](https://people.cs.vt.edu/~edwards/) (search summary; self-reported).
- Buffardi & Edwards (SPLASH-E 2013) analysed 6,953 submissions to model incremental testing and students' reaction to an *adaptive feedback/reward* system — i.e. reinforcement, not blocking — [Buffardi & Edwards, Toward Effectively Reinforcing TDD](https://cs.pomona.edu/splashe/SPLASH-E2013/SPLASH-E_2013_files/buffardi-TDDpanel.pdf) (search summary; direct fetch failed on certificate). A TDD-focused paper in the same results states there are "no practical means for evaluating test-first development on programming assignments since tests without their corresponding solutions would be unreasonable to evaluate" — same search; exact attribution to this PDF not verified.
- Related: Buffardi & Edwards, "Exploring influences on student adherence to test-driven development", ITiCSE 2012 — cited in search results only.

**JetBrains "Red Green Refactor – Learn TDD Cycle" plugin (~2021)**
- Exists on the Marketplace ([plugin 13784](https://plugins.jetbrains.com/plugin/13784-red-green-refactor--learn-tdd-cycle)); search summary describes it as visualising the cycle starting from a failing test. Page content could not be fetched, so whether it blocks anything is unverified.

### Inferences
- Decision sources, by family: TCR = exit code of the whole test command after the change; auto-revert = wall-clock timer and changelist size; cyber-dojo = regex over test output per language; Web-CAT = coverage + reference-implementation runs at submission. None uses AST/type information to separate "doesn't compile" from "assertion failed"; cyber-dojo's amber comes closest in intent but is a string heuristic — exactly what todd's rules forbid.
- TCR is the mirror image of todd: TCR acts **after** the change and reverts on **red** (so it can't hold a deliberate red, unless a variant spares test files); todd acts **before** the change lands and requires red for production edits. The kjetiljd prod-only revert variant is the nearest human tool to todd's test/production split, but it classifies by path prefix.
- Only the IntelliJ watchdog *blocks* a commit (on size), and only TCR/auto-revert *undo* work. Kata platforms and autograders report.

### Gaps
- Could not verify (no primary source found within budget): Pairwith.us, "TDD Mentor", Infinitest / JUnit Max / NCrunch / Wallaby (believed to be continuous runners that report only — unconfirmed here), Codewars/Exercism (no evidence of order checks found), Marmoset, Test My Code (Helsinki).
- No pre-2023 Eclipse/VS Code plugin that blocks production edits until a test is red was found besides TDD-Guide (already in the existing report).
- When cyber-dojo's prediction/auto-revert feature was added, and its exact revert semantics, are not documented in the post read.

## Does any of them look at code minimality or test strength (mutation)?

### Takeaway
Test strength via mutation is well established in *grading* (Aaltonen et al. 2010 onward) and in XP tooling (Jester, 2001), and minimality is a well-known *method* (Uncle Bob's Transformation Priority Premise, "fake it"). But no tool found turns "a mutant on the changed lines survives" into a gate on a red→green step, nor checks that a test edit keeps every killed mutant.

### Cited Findings
- **Jester** (Ivan Moore, presented at XP 2001): mutation tool for Java/JUnit that "finds code that is not covered by tests"; it changes the code, runs the tests, and reports the change if tests still pass; meant to complement coverage — [jester.sourceforge.net](https://jester.sourceforge.net/); XP 2001 date per [Bogacki & Walter, IFIP SET 2006](https://dl.ifip.org/index.html/db/conf/ifip2/set2006/BogackiW06.pdf) (search summary). Described as slow, little adopted, and no longer developed — [Fowler, MutationTesting](https://martinfowler.com/bliki/MutationTesting.html); [PIT comparison](https://pitest.org/java_mutation_testing_systems/).
- **Aaltonen, Ihantola & Seppälä (2010)**, "Mutation analysis vs. code coverage in automated assessment of students' testing skills": on Web-CAT, most students got full coverage points while mutation scores spread widely — coverage cannot separate weak from strong student test suites — [slides](https://www.slideshare.net/slideshow/mutation-analysis-vs-code-coverage-in-automated-assessment-of-students-testing-skills/5807822) (search summary).
- **Mansur et al., SIGCSE 2024**: students using mutation testing feedback wrote higher-quality test suites and better solution code than students with coverage feedback; mutation cost (server load) limited course use — [par.nsf.gov](https://par.nsf.gov/servlets/purl/10554575); [OpenDSA mutation testing tutorial](https://opendsa.cs.vt.edu/ODSA/Books/vt/cs3114/fall-2022/OpenDSATest/html/mutationtesting.html) (search summary).
- **Transformation Priority Premise** (Robert C. Martin, 2013): an ordered list of code transformations; Martin says he invented it to stop TDD students "writing production code that mirrored the tests" — a method rule, no tool — [Clean Coder blog](https://blog.cleancoder.com/uncle-bob/2013/05/27/TheTransformationPriorityPremise.html) (search summary).
- Mark Seemann (2025) shows a degenerate implementation that passes every kata test but is wrong per the kata description — the over-implementation/under-specification problem stated without a tool — [ploeh, greyscale-box TDD](https://blog.ploeh.dk/2025/09/15/greyscale-box-test-driven-development/) (search summary).
- Search for a tool combining mutation feedback with TDD katas to flag over-implementation returned nothing relevant (query documented above; results were TPP background only).

### Inferences
- The *idea* that a surviving mutant means "code not demanded by the tests" is 25 years old (Jester's framing). What is new in todd is applying it **per step, at the red→green transition, restricted to changed lines, as a deny** — and the converse rule that a green→green test edit may not lose a killed mutant (a mutation-based guard against test weakening). Autograders use mutation to score the *test suite* at the end, not to judge each implementation step.
- The academic minimality heuristics (Zorro/Besouro size counts, TPP) are static; todd's mutation check is dynamic and is the instrument Fucci et al. said was missing (see existing report).

### Gaps
- Code Defenders and other mutation games were not checked within budget.
- No source found for any IDE plugin that ran mutation analysis on save.

## Which comes closest to todd, and what does todd do that none of them does? ("No one tried that before" — tested)

### Takeaway
Closest human-era relatives: **TCR with a prod-only revert** (deterministic, per-change test run, test/prod split, automatic consequence), **cyber-dojo** (same red/amber/green vocabulary, red distinguished from "didn't run"), **TDD-Guide 2008** (only one that blocked; see existing report) and **Jester** (surviving mutant = untested code). Each piece of todd has prior art; the combination — pre-landing judgement of each individual edit in a shadow copy, AST-based amber vs red, scaffolding exemption, mutation-gated red→green, and mutation-preserving test edits — was not found anywhere. "No one tried that before" is defensible for the combination and the mutation gate on each step, not for the individual ideas.

### Cited Findings
- TCR acts after the change, on exit code, reverting on red — [Beck via readmedium](https://readmedium.com/test-commit-revert-870bbd756864); prod-only variant by path — [kjetiljd/tcr](https://github.com/kjetiljd/tcr).
- cyber-dojo uses red/amber/green, with amber = "tests did not run", but decides by regex on output — [blog](https://blog.cyber-dojo.org/2014/10/cyber-dojo-traffic-lights.html); [red_amber_green.rb](https://github.com/cyber-dojo-languages/javascript-cucumber-mocha/blob/5a9563eaad9f1adaf316cc00591d8b86884a639f/docker/red_amber_green.rb).
- Mutation as "code not covered by tests" — [Jester](https://jester.sourceforge.net/); mutation for grading student tests — [Aaltonen et al. slides](https://www.slideshare.net/slideshow/mutation-analysis-vs-code-coverage-in-automated-assessment-of-students-testing-skills/5807822).

### Inferences
| | Moment | Signal | Effect | Red vs not-run | Minimality / test strength |
|---|---|---|---|---|---|
| TCR (2018) | after change | exit code | commit or revert | no (compile error reverts) | no |
| TCR prod-only (kjetiljd) | after change | exit code, path prefix | revert prod only | no | no |
| auto-revert plugin | timer / commit | wall clock, diff size | revert; block commit on size | no | size only |
| cyber-dojo | each run | regex on output | light + optional prediction | yes (amber), string-based | no |
| Web-CAT | submission | coverage, reference impl, later mutation | grade/feedback | n/a | test strength at end |
| Jester | on demand | surviving mutants | report | n/a | yes, whole-program report |
| todd | **before each edit lands** | structured results + AST/types | **deny** | **yes, AST-based** | **mutation on changed lines per step; killed-mutant set preserved on test edits** |

- What todd does that none of the found tools does: (1) judges a *proposed* edit in a shadow copy before it is applied (all others act after the fact or at submission); (2) classifies each edit as test/production/other and applies different rules; (3) tells compile-broken (amber) from assertion-red with AST/type information and allows declaration-only stubs ("unscaffolded"); (4) denies a red→green production edit when a mutant on the changed lines survives; (5) denies a green→green test edit that loses a killed mutant.
- Caveat for honesty: the reason humans never got (4)/(5) is plausibly cost — per-step mutation was too slow for interactive human editing (Jester's slowness; autograder server load), whereas an agent's tool-call cadence tolerates it. This is an inference, not a cited finding.

### Gaps
- The search was limited (~20 calls); obscure university plugins or conference demos (XP/Agile/SPLASH-E) may exist that check per-save order. A targeted ACM DL / IEEE Xplore search on "test-first enforcement plugin" was not done.
- Not verified whether cyber-dojo's auto-revert is triggered by wrong predictions or something else.
