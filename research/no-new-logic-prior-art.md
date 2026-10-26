# No new logic on amber: prior art (#236)

Question: has anyone defined, measured or enforced "no new logic", "only
structural change" or "scaffolding vs logic", and how? #236's rule: on amber,
production edits may only scaffold (declarations, signatures, imports, stubs,
fixing callers) until red; todd counts mutation points per changed function in
the AST before and after the edit and denies any gain. Research run 2026-10-26,
primary sources (papers, docs, source code at the commit linked).

Short answer: the rule exists as **prose** (Uncle Bob's third law, TDD Guard's
LLM prompt), and the **parts** exist (parse-only mutant listing, per-function
complexity deltas, AST change taxonomies). Nothing found **enforces** "no new
logic while the build is broken", deterministically or not, and nothing uses a
mutation-point delta to classify an edit. The classifiers that looked at amber
all let any amount of logic through.

## Findings

### TDD canon: scaffolding yes, but no amber and no list

- **Martin, Three Rules**: "compilation failures are failures", and "As soon as
  the unit test code fails to compile, or fails an assertion, you must stop and
  write production code. But by rule 3 you can only write the production code
  that makes the test compile or pass, and no more."
  [butunclebob.com](http://butunclebob.com/ArticleS.UncleBob.TheThreeRulesOfTdd).
  Support for scaffolding-only, but the limit is "no more than sufficient", not
  a list of allowed constructs, and compile failure and red are the same state.
  [The Cycles of TDD](https://blog.cleancoder.com/uncle-bob/2014/12/17/TheCyclesOfTDD.html)
  says the same.
- **Bowling Game Kata** (Martin's slides) is a worked scaffold: empty
  `class Game {}`, empty `void roll(int pins) {}`, then `score() { return -1; }`
  to get a real red ("expected:<0> but was:<-1>"), then `return 0` for green.
  [slides](http://butunclebob.com/files/downloads/Bowling%20Game%20Kata.ppt)
- **Transformation Priority Premise**: "Transformations are simple operations
  that change the behavior of code", unlike refactorings. Even ({}→nil) and
  (nil→constant) are transformations: the failing stub `return null;` is
  ({}→nil), the `return "";` that passes is (nil→constant). On quantifying:
  "Can it be quantified? (I have no idea)".
  [TPP](https://blog.cleancoder.com/uncle-bob/2013/05/27/TheTransformationPriorityPremise.html).
  The only TPP-conformance tool found (Hammond, Auburn PhD 2019,
  [etd](https://etd.auburn.edu/handle/10415/6890)) could not be fetched; how it
  detects transformations is unknown.
- **Beck, TDD by Example**: "Red—Write a little test that doesn't work, and
  perhaps doesn't even compile at first" (Preface p. x). Fake It ("return true",
  ch. 3 p. 16) is the green step, not scaffolding.
  [Pearson sample](https://ptgmedia.pearsoncmg.com/images/9780321146533/samplepages/0321146530.pdf).
  [Canon TDD](https://newsletter.kentbeck.com/p/canon-tdd) puts "interface
  decisions" in the test step and says nothing on stubs or compiling.
- **TDD as if you meant it** (Braithwaite) goes the other way: no production
  declarations ahead of red; production code only appears by extract/move from
  passing test code.
  [SPA 2010](https://www.spaconference.org/spa2010/sessions/session255.html),
  [Adzic's write-up](https://gojko.net/2009/02/27/thought-provoking-tdd-exercise-at-the-software-craftsmanship-conference).

### TDD conformance research: amber licenses anything

- **Zorro / Besouro** take a production edit's `methodChange`,
  `statementChange`, `byteChange` from an Eclipse JDT visitor that counts only
  the **top-level** statements of each method body
  ([JavaStatementMeter.java L94-L111](https://github.com/brunopedroso/besouro/blob/master/src/besouro/measure/JavaStatementMeter.java#L94-L111)).
  Logic added inside an existing `if`, or a new condition or operator, leaves the
  count unchanged.
- Refactoring is `methodChange < 0` **or** `statementChange <= 0`; production-1
  is "likely to be a refactoring but we classify it as production"
  ([EpisodeClassifier.clp L211-L227, L377-L393](https://github.com/brunopedroso/besouro/blob/master/src/besouro/classification/besouro/EpisodeClassifier.clp)).
  Kou et al. call the 100-byte threshold "arbitrary" (ASE preprint p. 17,
  [09-01.pdf](https://csdl.ics.hawaii.edu/techreports/2009/09-01/09-01.pdf)).
- **Edits during a compile error are unconstrained**: test-first 2 is "Test
  creation → Test compilation error → Code editing → Test pass"
  ([09-01.pdf](https://csdl.ics.hawaii.edu/techreports/2009/09-01/09-01.pdf) Fig. 3 p. 16;
  EpisodeClassifier.clp L71-L83, L115-L129); no delta is checked. Compile errors
  are structured events (JDT problem markers, severity 2), not text.
- A statement count cannot tell a stub from logic: Kou & Johnson's log shows
  `isEmpty(){return true;}` as `SI=+1`, like any real statement
  ([06-02.pdf](https://csdl.ics.hawaii.edu/techreports/2006/06-02/06-02.pdf) Fig. 6).
- **TDD-Guide** (Mishali et al., XP 2008): a broken (non-compiling) test lifts
  the "never write code without a failing test" rule. v1 allowed moving to code
  to create "a missing declaration"; developers "continued to code in that
  state". v2 added a warning that the bar is red "due to a compilation error",
  which users ignored. [xp08.pdf](https://csaws.cs.technion.ac.il/~omishali/material/xp08.pdf) §3-4.
  The clearest evidence for the problem #236 targets.
- **WatchDog** (Beller et al., TSE 2019) has a "lenient" TDD automaton because
  developers "have to mix in the modification or creation of production code"
  during compile errors; no limit on that code
  ([preprint](https://inventitech.com/assets/publications/2017_beller_gousios_panichella_amann_proksch_zaidman_developer_testing_in_the_ide_patterns_beliefs_and_behavior.pdf) §3.5).
  **TDDViz** treats amber as red (`light_color == "red" || light_color == "amber"`,
  [calc_cycles.rake](https://github.com/MichaelHilton/TDDViz/blob/8a29ace/lib/tasks/calc_cycles.rake)).

### Agent guards: the rule as prompt text

- **TDD Guard** (LLM judge): "Create empty stub only"; "Reaching a Clean Red":
  stubs, signature changes or a "minimal form (empty, constant return…)". "No
  new logic is permitted at this step."
  [rules.ts L41-L51](https://github.com/nizos/tdd-guard/blob/108992dc/src/validation/prompts/rules.ts#L41-L51).
  The Go reporter turns a build failure into a failed test named
  `CompilationError`, so amber vs red is left to the LLM.
- **Probity** (LLM): a placeholder stub "must not implement the test's asserted
  behavior" ([enforce-tdd.ts L97-L113](https://github.com/nizos/probity/blob/a704112a/src/rules/enforce-tdd.ts#L97-L113)).
- **correctless**: stubs may hold "only zero-value returns or
  `panic("not implemented")`. NO implementation logic", but the hook only checks
  a `STUB:TDD` marker string, never the body
  ([ctdd-red.md L80-L82](https://github.com/joshft/correctless/blob/706181c7/agents/ctdd-red.md#L80-L82),
  [workflow-gate.sh L550-L597](https://github.com/joshft/correctless/blob/706181c7/hooks/workflow-gate.sh#L550-L597)).
- **tdd-enforcer** counts any non-zero exit as red and locks production files
  in red, so there is no scaffolding
  ([transition.ts L56-L65](https://github.com/Cyclone1070/tdd-enforcer/blob/d8a434c4/engine/transition.ts#L56-L65)).
  **red-green-mode**'s AST checks run after green and return `[]` on
  `SyntaxError` ([rgm_pointpatch.py L279-L371](https://github.com/hidevinliu/red-green-mode/blob/fb8289e1/tools/rgm_pointpatch.py#L279-L371)).
- **tdd-guardian-for-claude** (xiaolai; hooks only on Bash commit/push and
  TaskCompleted, never on edits) records a "red receipt" whose red must be an
  assertion failure; a missing module counts as an environment error: "Do not
  edit source to chase it" ([implement.md L47](https://github.com/xiaolai/tdd-guardian-for-claude/blob/188ee8c9/commands/implement.md#L47)).
  Red vs error is told by regexes on runner output
  ([exec.js L29-L53](https://github.com/xiaolai/tdd-guardian-for-claude/blob/188ee8c9/scripts/tdd-guardian/lib/exec.js#L29-L53)).
  No scaffolding concept, no measure of added logic.
- **interlinked-cli** is the nearest deterministic mechanism: at PreToolUse it
  projects the file after the edit and compares per-function cyclomatic
  complexity before and after (functions matched by name, anonymous ones not
  matchable), blocking only above a cap of 25, independent of TDD phase. A
  dropped "+2-per-edit slew … incentivized smaller patches or premature
  extraction".
  [complexity-write-guard.ts](https://github.com/QuentinCody/interlinked-cli/blob/b1978d3c/src/harness/evaluator/complexity-write-guard.ts)

### Counting points: mutation tools and complexity

- **Per-mutant listing from a parse, no build**: only cargo-mutants
  (`--list --json`, with `function` per mutant;
  [main.rs L601-L624](https://github.com/sourcefrog/cargo-mutants/blob/6c720ae/src/main.rs#L601-L624),
  [mutant.rs L335-L350](https://github.com/sourcefrog/cargo-mutants/blob/6c720ae/src/mutant.rs#L335-L350))
  and cosmic-ray (`init` + `dump`, parso with error recovery;
  [cli.py L84-L127](https://github.com/sixty-north/cosmic-ray/blob/f6550ad/src/cosmic_ray/cli.py#L84-L127)).
  PIT, Stryker.NET and mull need compiled code; Stryker JS and Infection need an
  initial test run.
- **Go tools**: gremlins discovers mutants parse-only, but `--dry-run` runs
  `go test -cover` first ([unleash.go L161-L176](https://github.com/go-gremlins/gremlins/blob/b48a4aa/cmd/unleash.go#L161-L176)).
  Its token → mutator table is a ready parse-only definition of a point
  ([mappings.go L27-L62](https://github.com/go-gremlins/gremlins/blob/b48a4aa/internal/engine/mappings.go#L27-L62)).
  go-mutesting type-checks and has no list mode.
- **mutago** loads the target package with `NeedTypes|NeedTypesInfo` and no
  `Tests` ([parse.go L61-L67](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/parser/parse.go#L61-L67)),
  and refuses on any package error: "cannot safely generate mutants without
  complete types" ([L102-L113](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/parser/parse.go#L102-L113)).
  So it fails when the production package doesn't type-check, though not when
  only the test files don't.
- **Diff-scoped mutation is per line, not per function**: Google mutates "only
  lines affected by the diff … that are covered and are not arid", one mutant
  per line ([SEIP 2018](https://storage.googleapis.com/gweb-research2023-media/pubtools/4203.pdf) §3).
  Arid nodes come from an expert list "curated manually for each programming
  language" (§4.1; Go examples: `make` capacity, variable declarations like
  `k := 3`). Google's analysis uses "full compiler information"
  ([arXiv 2102.11378](https://arxiv.org/abs/2102.11378) §3.2.5). cargo-mutants
  `--in-diff`, Arcmutate, Stryker.NET `since`, mull and Infection also scope by
  line. mutmut is per function, but only as a cache key
  ([README L514](https://github.com/boxed/mutmut/blob/c37062f/README.rst#L514)).
- **Cyclomatic complexity misses operators.** gocyclo adds 1 per `if`, `for`,
  `range`, non-default `case`/`comm`, `&&`, `||`
  ([complexity.go L16-L48](https://github.com/fzipp/gocyclo/blob/7b6c7c5/complexity.go#L16-L48)).
  `a+b` → `a+b*c` and `return 0` → `return x > y` are +0 cyclomatic, but +1 and
  +2 points in gremlins' table. gocyclo and gocognit parse without types;
  golangci-lint's cyclop does not run when there are `typecheck` errors
  ([FAQ](https://golangci-lint.run/docs/welcome/faq/)). No tool gates on a
  per-function delta in a TDD phase; CodeScene's "Code Health Decline" is per
  file ([docs](https://docs.enterprise.codescene.io/versions/4.5.0/guides/delta/automated-delta-analyses.html)).
- **go/parser on broken code**: type errors parse cleanly; syntax errors give a
  partial AST with `ast.Bad*` nodes
  ([interface.go L79-L84](https://github.com/golang/go/blob/dac9fe5ea9be/src/go/parser/interface.go#L79-L84)),
  but without `AllErrors` more than 10 errors bail out to an **empty** file, and
  an error in the package clause also gives an empty file
  ([parser.go L286-L296](https://github.com/golang/go/blob/dac9fe5ea9be/src/go/parser/parser.go#L286-L296),
  [L2875-L2878](https://github.com/golang/go/blob/dac9fe5ea9be/src/go/parser/parser.go#L2875-L2878)).

### Structural vs behaviour change from code alone

- **ChangeDistiller** (Fluri et al., TSE 2007) classifies AST edits into ~40
  change types with an `isBodyChange` flag and a significance level (NONE for
  comments/docs; statement insert/update LOW; condition change and else insert
  MEDIUM; parameter and return-type changes HIGH)
  ([ChangeType.java L51-L99](https://github.com/sealuzh/tools-changedistiller/blob/d7ceec136e94c6f55f417cb208896b8763b5ecef/src/main/java/ch/uzh/ifi/seal/changedistiller/model/classifiers/ChangeType.java#L51-L99)).
  The declaration/body split matches scaffolding vs logic, but significance is
  impact on other code, not behaviour. Parse-only (JDT, no bindings).
- **RefactoringMiner** parses without bindings and with statement recovery
  ([JavaFileProcessor.java L136-L166](https://github.com/tsantalis/RefactoringMiner/blob/767d3bc5250ec3e72eac3aa3fc06afb7556354d0/src/main/java/gr/uom/java/xmi/JavaFileProcessor.java#L136-L166));
  no Go. Matched statements carry typed replacements, among them `INFIX_OPERATOR`
  and `NUMBER_LITERAL`
  ([Replacement.java L94-L95](https://github.com/tsantalis/RefactoringMiner/blob/767d3bc5250ec3e72eac3aa3fc06afb7556354d0/src/main/java/gr/uom/java/xmi/decomposition/replacement/Replacement.java#L94-L95)):
  exactly the 1:1 swaps a count misses. **PurityChecker** (on top of it) calls
  a refactoring pure only if every replacement is excused by a named rule
  ([PurityChecker.java L182-L186](https://github.com/pedramnoori/RefactoringMiner/blob/a57365c3b953b021ee26a1afd7dfbe629adc4c8e/src/purity/PurityChecker.java#L182-L186)):
  an allow-list, the strictest "only structural" definition found.
- **RefDiff4Go** (Brito & Valente, SBCARS 2020) detects 13 refactorings with
  `go/parser` only, fails on syntax errors
  ([extract.go L82-L84](https://github.com/rodrigo-brito/refdiff-go/blob/ae7e48aece39fb8b3efb78df85921848c60fab12/parser/extract.go#L82-L84)),
  unmaintained since 2020. RefDiff does not model statements.
- **GumTree** gives a generic insert/delete/update/move edit script, no
  classification; its tree-sitter back-end (Go included) lets ERROR nodes
  through ([AbstractTreeSitterNgGenerator.java L50-L70](https://github.com/GumTreeDiff/gumtree/blob/6e9a863940d6805aa9455b97f404b43390e8079e/gen.treesitter-ng/src/main/java/com/github/gumtreediff/gen/treesitterng/AbstractTreeSitterNgGenerator.java#L50-L70)).
- **Non-essential changes** (Kawrykow & Robillard, ICSE 2011): "cosmetic …
  generally behavior-preserving" edits (renames, trivial type updates, local
  variable extraction, `this.`, whitespace); several need type resolution
  ([icse2011.pdf](https://www.cs.mcgill.ca/~martin/papers/icse2011.pdf) §3-4).
  Literal changes are not on the list.
- **Behaviour-preservation checks** (SafeRefactor's generated tests, regression
  verification, SymDiff) and untangling (Flexeme) all need compiling code.
  apidiff needs type-checked packages and says "No tool can detect behavioral
  changes" ([README](https://github.com/golang/exp/blob/f0251eb4aa3edefb2e1c158e57af104ae2de221a/apidiff/README.md)).
- **Literal-only change** (`return 0` → `return 42`): every source treats it as
  a change, not cosmetic (ChangeDistiller STATEMENT_UPDATE, PurityChecker
  `NUMBER_LITERAL` not excused, apidiff "value changed" incompatible for consts).

## What this means for todd

Adopt:

- **Parse only, per function.** go/parser with `AllErrors` (else >10 errors
  give an empty file and the "after" count drops to 0). mutago can't be the
  counter: it refuses when the production package doesn't type-check, which is
  exactly where a scaffold leaves the tree.
- **Count the whole subtree, and count operators.** Zorro's top-level statement
  count and cyclomatic complexity both miss new conditions and arithmetic.
  gremlins' token table plus branches and statements (Google's SBR) is a
  ready-made point definition. Align it with mutago's mutators so "point" means
  the same thing as at the over-implemented gate.
- **Zero gain, not a slew.** interlinked-cli dropped a "+2 per edit" budget
  because agents split patches; a zero-gain rule on amber has no budget to split.
- **Declaration vs body** (ChangeDistiller's `isBodyChange`) is the established
  name for the split #236 draws.

Avoid:

- Statement or byte counts as the measure (a stub and logic both log `SI=+1`;
  thresholds "arbitrary").
- Treating compile errors as red (Zorro, TDDViz, tdd-enforcer); TDD-Guide showed
  people keep coding in that state.
- A marker or comment as proof of a stub (correctless).

Open questions for #236:

1. **Literals in stubs.** Canon makes a failing literal the way to red (Bowling
   `return -1`) and a passing literal the green step (Fake It), and Martin calls
   both behaviour changes. Q55 already denies a scaffold that ends green, so
   counting a lone `return <literal>` as zero points looks safe. What about
   `return 0` → `return x` (TPP constant→scalar): zero points too?
2. **1:1 swaps.** Diff tools catch them as typed updates (RefactoringMiner
   `INFIX_OPERATOR`, GumTree update). A cheap middle ground: compare the
   per-function multiset of point kinds instead of the total (`+` → `*` gains a
   `*`). Worth it, or accept the gap as #236 says?
3. **Function identity.** Name matching (interlinked-cli, mutmut) turns a rename
   or move into "new function with N points". Deny that (moves wait for red or a
   refactoring tool), or compare per package?
4. **Code outside functions** (package-level `var` initialisers, closures
   assigned to variables, `init`): count them under a pseudo-function?
5. **Red → amber.** Canon has no amber; no prior art. Q67 already denies
   breaking a passing test; does the gain check also apply when the edit leaves
   red for amber?
6. **Syntax errors.** A partial AST with `Bad*` nodes counts fewer points; plain
   amber is denied anyway (`amber/syntax-error`), so the counter may only need
   type-broken, syntactically valid files.

## Gaps

Not verified: the Clean Code ch. 9 wording, Beck ch. 1 (the stubs passage), the
original 2010 TPP post, the Auburn dissertation, Fluri & Gall ICPC 2006, the
RefactoringMiner 2.0 and PurityChecker papers. GitHub code search was
rate-limited, so other agent guards may exist. Nothing found on SonarQube
new-code complexity deltas.
