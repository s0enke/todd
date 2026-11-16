# Refactoring through a broken build: may a production edit take green to amber?

Question (2026-11-16, for #643): today a production edit taking green to amber is denied (`refactor-breaks-tests`), and amber -> green by a production edit is denied (`amber-passes`). #643 proposes allowing green -> amber by a production edit, and judging the later amber -> green as a refactoring against the last green tree, as long as no test file changed since that green (otherwise deny: red first). How do other tools and the research treat refactorings that pass through a build that doesn't compile, and what loopholes does such a window open? Deep research run (106 agents, 24 sources fetched, 25 claims checked by three verifiers each: 19 confirmed, 6 refuted). The evidence is mostly Java/Eclipse academic work from 2009–2013 with small samples. Nothing was verified for Go or PHP specifics, or for the CLI refactoring tools.

**Short answer:**

- **The window is normal practice, so allowing it is supported.** Most refactorings are done by hand, and a common hand strategy is "chasing error messages" through a build that doesn't compile. The same study calls that strategy error-prone, so the window is where mistakes get in.
- **Judging only the two ends is established:** SafeRefactor and BERT compare the version before and after and ignore the steps in between. That is #643's design.
- **That end-to-end check isn't sound on its own.** Existing suites often cover little of the refactored code, so "the existing tests pass again" can't prove the window held only a refactoring. What closes it is a check, at the next green, of the lines changed since the last green: coverage of those lines plus mutants on them. Both are needed, because a mutation gate that mutates only covered lines never sees uncovered new logic.
- **Keep #643's "deny if a test file changed".** A refactoring that also rewrites its tests is judged by a different suite before and after. Renames and moves that touch tests should go through a type-checked tool (gopls rename) that rewrites both in one step.
- **Recognising a refactoring at edit time has direct prior art** (BeneFactor, WitchDoctor, both 2012). They diff text, not ASTs, because code in the middle of a refactoring often doesn't parse.

## Findings

### TDD conformance tools cut work at the next green (high)

- Besouro (Fucci et al., TSE 2017) and Zorro before it (Kou, Johnson, Erdogmus, ESE 2010) split a session into episodes that each end at a passing test run. Compile errors and failing runs inside an episode are normal steps; they only decide the episode's label.
- Zorro's standard TDD episode includes a compile error: test created, compile error, a production stub that compiles, more production edits, tests pass.
  - That is prior art for letting an episode pass through amber and judging it once, at the next green.
  - It is also looser than todd: Zorro accepts amber -> stub -> green as TDD, where todd's `amber-passes` rule and its stub step require red in between. The prior art doesn't show todd's rule is wrong, only that others draw the line elsewhere.

Sources: [Fucci et al. 2017](https://ar5iv.arxiv.org/html/1611.05994), [Zorro, ESE 2010](https://www.bohrium.com/paper-details/operational-definition-and-automated-inference-of-test-driven-development-with-zorro/811822560965558272-2605), [Zorro tech report](https://csdl.ics.hawaii.edu/techreports/2009/09-01/09-01.pdf).

### Refactoring is the ambiguous case for a conformance judge (medium)

- Zorro can't tell from a refactoring episode alone whether it was TDD. It looks at the neighbouring episodes and, when they are mixed, rules optimistically. Only half of its 22 episode types can be classified in isolation.
- A refactoring "can just as easily occur when a developer is doing … Test Last programming". A refactoring-shaped window can hide test-last work. So #643 needs a check of the content at the next green, not only the state transition.

Source: [Zorro, ESE 2010](https://www.bohrium.com/paper-details/operational-definition-and-automated-inference-of-test-driven-development-with-zorro/811822560965558272-2605).

### Amber is established kata-tool practice (medium)

- Cyber-Dojo uses the same three states: red (tests ran, at least one failed), amber (tests didn't run, e.g. a syntax error), green (all passed), plus a separate timeout state.
- One verifier recalled that Cyber-Dojo decides amber by matching test output against regexes. That wasn't confirmed, and todd shouldn't copy it either way (structured output first).

Source: [Cyber-Dojo traffic lights](https://blog.cyber-dojo.org/2014/10/cyber-dojo-traffic-lights.html?m=1).

### Only edit-level records see the steps (medium, 2-1)

- Negara et al. (ECOOP 2012): research on version-control data "is incomplete and imprecise", and linking code changes to test runs or refactorings "is impossible" from it. 37 % of code changes are shadowed by later ones and never reach a commit (24 developers, 1,652 hours, 314K test runs).
- This supports what todd already does: judge per edit from test-state events, and keep a per-edit record of the last green tree for #643. The paper doesn't discuss states that fail to compile; that part is inferred.

Source: [Negara et al. 2012](https://reprogrammer.github.io/publications/negara-et-al-2012-dangerous).

### Hand refactoring through compile errors is common and error-prone (medium, 2-1)

- Murphy-Hill, Parnin and Black (ICSE 2009) could link only 11 % of 145 tool-supported refactorings to a tool use. That sample was 4 Eclipse toolsmiths; Negara et al. (ECOOP 2013, 5,371 refactorings, 23 developers) found "more than half" done by hand.
- Ge, DuBose and Murphy-Hill (ICSE 2012, a small formative study): "relying on chasing error messages is an error-prone manual strategy".
- So green -> amber -> green is a normal part of real refactoring (for #643), and it is where mistakes enter (for a strict check at the next green, and for steering agents to tools).

Sources: [How we refactor, ICSE 2009](https://people.scs.carleton.ca/~jeanpier/Fall2021/Topic%204-%20About%20Smells%20and%20Refactoring/5-%20HowWeRefactor-icse09.pdf), [BeneFactor, ICSE 2012](https://researchr.org/publication/GeDM12).

### Test edits in the window weaken the check (high)

- Kashiwa et al. (ICSME 2021, Java): Rename Attribute and Rename Class are the refactoring types most likely to break test suites. (Their headline is that most refactorings seldom break tests; a claim that most never touch tests was refuted 0-3.)
- In Go, renaming an identifier a `_test.go` file uses doesn't compile until the test is edited.
- SafeRefactor's authors call it "undesirable" when a refactoring tool rewrites the tests: "the original and the refactored programs are checked against different test suites".
- For #643: keep the deny when a test file changed. The way through for renames and moves that span production and tests is a type-checked tool that rewrites both at once, not hand edits to tests during the window.

Sources: [Kashiwa et al. 2021](https://www.inf.usi.ch/lanza/Downloads/Kash2021a.pdf), [Soares et al.](https://dimap.ufrn.br/csbc2011/anais/eventos/contents/CTD/CTD_Sessao_3_Artigo_1_Soares.pdf).

### Two-snapshot checking is established, and not sound alone (high)

- **SafeRefactor** (Soares et al., IEEE Software 2010, TSE 2013): checks the result compiles, generates tests (Randoop) only for methods whose signature didn't change, runs the same tests on both versions, and reports a behaviour change if a result differs. **BERT** (Jin, Orso, Xie, ICST 2010) runs the same generated inputs on both versions. Neither looks at the steps in between; SafeRefactor stops when the result doesn't compile.
- **Not a proof:** "Our technique cannot, based on the absence of behavior changes, claim that a refactoring is correct." Generated suites reached 54–67 % statement coverage; existing suites "tend to exercise only a small subset". Rachatasumrit and Kim (ICSM 2012) found existing suites covering only 22 % of refactored methods and fields.
- For todd: "amber -> green with the existing suite passing" can't show the window held only a refactoring. Logic added in the window that no test covers would pass. The weak-suite numbers come from typical open-source Java and may overstate the risk in a codebase built under strict TDD with mutation gates.

Sources: [Soares et al. TSE](https://microsoft.com/en-us/research/uploads/prod/2020/08/tse12.pdf), [BERT](https://experts.illinois.edu/en/publications/automated-behavioral-regression-testing/).

### The next-green check needs coverage, not only mutants (medium, 2-1)

- Google's mutation system (Petrovic et al., TSE) mutates a node only "if it is covered by at least one test", and only on changed lines; coverage is shown as a separate signal. Uncovered lines get no mutants, so a survivor-only gate never sees them.
- PHP's Infection reports uncovered mutants separately (NotCovered), from a verifier's knowledge, not a fetched source.
- For #643: at the next green after an amber window, check coverage of every line changed since the last green, plus the mutants on them. todd's existing `untested-change` (unrun statements on changed lines) is that coverage half, if it is applied to the whole window rather than the last edit.

Source: [Petrovic et al.](https://arxiv.org/abs/2102.11378v1).

### Recognising a refactoring at edit time (high)

- **BeneFactor** (Ge, DuBose, Murphy-Hill, ICSE 2012, Eclipse/Java) "detects a developer's manual refactoring, reminds her that automatic refactoring is available, and can complete her refactoring automatically".
- **WitchDoctor** (Foster, Griswold, Lerner, ICSE 2012) detects "on the fly, when a programmer is hand-coding a refactoring", finishes it in the background with Eclipse's own engine and proposes the result. It diffs text (Myers), mapping changes to the AST only afterwards, because diffing two parsed snapshots fails when code mid-refactoring doesn't parse.
- For a pre-edit hook: classify from the edit's old and new text, use the AST and types only when both sides parse, and point the agent at the tool rather than finish the refactoring by hand. Both tools are unmaintained prototypes working on keystroke streams, not single-edit hooks.

Sources: [BeneFactor](https://researchr.org/publication/GeDM12), [WitchDoctor (dblp)](https://dblp.org/rec/conf/icse/FosterGL12), [WitchDoctor paper](https://cseweb.ucsd.edu/~lerner/papers/witch_doctor.pdf).

## Refuted (don't rely on)

- Besouro counts a test compile error as the red step (0-3).
- Besouro's refactoring label is close to #643's whole-window judgement (1-2).
- Cyber-Dojo auto-reverts to the last green (0-3).
- 98 % of refactorings fall in commits that also change behaviour (1-2).
- Kashiwa et al. show most refactorings never touch tests (0-3).
- Google's changed-lines mutation is the same gate todd would use at the next green (1-2): it skips uncovered lines.

## Not covered (no claim survived)

TCR, baby-steps timers, tdd-guard, gamification tools, parallel change, Mikado and Fowler's small steps, RefactoringMiner/RefDiff on uncommitted changes, Go vs PHP specifics (Go compile errors; PHP with no compile step and PHPStan as the "build"), and the CLI tool inventory (gopls codeactions, rf, `gofmt -r`, eg, Rector, phpactor, OpenRewrite, ts-morph, LibCST). For Go tools, see `research/deterministic-go-refactoring.md` and `research/refactoring-tools.md`.

## Open questions

- How often do agent-made Go refactorings pass through amber, and how many of those windows also touch `_test.go` files? That sets how often #643's test-file deny would fire on legitimate renames and moves.
- Is coverage plus changed-line mutants against the last green tree enough, given that lines a refactoring only moved could be scored as new code? How should a moved line map back to the last green tree?
- Which single-edit signals (old/new text, a `go/ast` diff when both sides parse, `go/types`) tell extract, inline, rename and move apart well enough to point the agent at gopls or rf? What is the PHP equivalent with Rector, phpactor and PHPStan?
- Should a window that ends green with test changes made only by a type-checked tool count as a refactoring, and how would todd tell the tool's changes from hand edits?
