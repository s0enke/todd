# todd

todd enforces strict TDD deterministically: every verdict follows from the project's files and test results, never from an LLM judge. First harness: AI coding agents (Claude Code); IDEs, git hooks and CI later.

## Test results

**Red**:
At least one test ran and failed on an assertion. Unlocks production edits that break no passing test (ADR 0008). A test that expects an error, exception or panic and does not get it fails on its own check: red. An error or panic the test did not expect is amber. A Go package that fails with no failed test of its own (TestMain after m.Run) is red with cause `package-failed`: no test carries that failure, so it never counts as pre-existing (#1214). With a failed test of its own it gets no cause (gap, Q120).
_Avoid_: failing (too broad)

**Amber**:
Tests broke without an assertion failure: compile error, panic, timeout, or zero tests ran. The "unreal red". Amber from broken code (the tests do not build, or a test crashed) allows test and production edits that do not end green, so a test may call code that does not exist yet. Amber where no test can say red (zero tests, a timeout) allows none.
_Avoid_: red, error, unscaffolded (merged into amber)

**Green**:
Every affected test ran and passed. CI's green is every test.
_Avoid_: pass (in prose)

**Broken test**:
A test that passed before an edit and, after it, fails, does not build, or has no result (an earlier test panicked, the run timed out). On a tree that isn't green, an edit that leaves a broken test is denied `breaks-passing-test`, or `breaks-build` when the broken test no longer builds (ADR 0008, Q124).
_Avoid_: failing test (that includes tests red before the edit), regression

**Pre-existing failure**:
A test that was failing at the last green, or at T0, and that no change since touches: neither its file nor the code it ran then. The rule about it is off since #1703: it counts toward the test result as each failing test does. #1705 removes the rule and this term. While the rule was on, it counted toward no test result: not red, and it did not stop green. A run amber from a panic stayed amber, since a panic is no test's result (Q120). Once a change touched it, it counted again; an edit's before-state was touched by the edit too.
_Avoid_: known failure, failing before, flaky test (that one fails by chance), broken test (that one passed before)

**Affected test**:
A test a change may break: a dirty test, or a test that ran a function the change touches at the last green. Where no test ran the changed code (a new function, code outside any function), every test in a package that imports the changed package.
_Avoid_: related test, impacted test

**Transition**:
The move from a base tree to a changed tree, and from the test result of one to the result of the other. An edit makes one: the tree as it is, then the tree with the edit. A checkpoint judges one: its base tree, then the tree it checks. Every verdict judges one transition. A result todd did not need for the verdict stays not run.
_Avoid_: state change, step (that is a scenario's word)

**Checkpoint**:
A moment todd judges a whole tree against a base tree, not one edit: before a commit, in CI, at a Stop. A checkpoint cannot see the order of the edits between the two trees.
_Avoid_: gate run, commit check

**Last green**:
The last tree a verdict found green after judging every change since the last green before it. A commit is not a last green, nor is a green no verdict saw. Before there is one, T0 stands in: the tree before the first transition todd judged. Everything changed since the last green is what the next green verdict judges, including changes no transition made. Code from before T0 is never judged.
_Avoid_: HEAD, last commit, baseline, cycle start

**Seen tree**:
The code files of the project as todd saw them at the end of its last edit check or Bash check. For an allowed edit: the tree on disk with the edit. For a denied edit: the tree on disk. If another file changes during the check, or the check ends at its deadline, the seen tree stays as it was. A Bash call that todd judges as an edit of one file writes the seen tree as an edit does. A Bash call that todd judges by its whole tree writes none before #1706.
_Avoid_: last green (that one needs a green verdict), working tree, snapshot

**Start**:
todd's own run of a tree that it has not seen, with the record and the map that it writes for that tree. A start has a result: green, red or amber.
_Avoid_: T0, baseline, cycle start

**Taken map**:
A coverage map together with the tree that it was taken of (`covermap.Taken`): the hash of each file, the shapes of the code and the environment of the run. Because it knows its tree, todd can say how far that tree is from the tree now (`covermap.Differing`) and which units must run again (package `staleness`). A kept map, a proven map and the last green's map are taken maps; they differ in who writes them and in what their results prove.
_Avoid_: cache, cached map (where a map is kept is a question for the store)

**Proven map**:
The coverage map of a tree that a production edit's check ran, saved after a complete run whatever the verdict (Q140). It holds the results of that run and, for the tests the edit did not affect, those of the map the check picked them against. It knows each test of that map that the tree still has: a run that leaves a top-level test it was asked for whole without any result, its own or one of a data set, is not complete. A data set without a result is noted in the map as missing, and each later check that uses the map runs its whole top-level test again, until the data set has a result or its test is gone. A check saves a proven map, and picks its affected tests against one, only when the edit is wide: it affects more than 1 in 100 of the units in the last green's map. The check of a wide edit then picks its affected tests against the last green's map or a proven map, each compared with its own tree, and takes the one that asks for the fewest. The clones of a project share their proven maps, and a check reads at most three of them: the nearest to the tree now by the number of differing files (Q176). Affected tests picked against a proven map are whole top-level tests, never a single data set. The map refresh starts from a proven map too, if the nearest kept map leaves more than 1 in 100 of its units stale and the proven map leaves fewer and notes no data set as missing: the refreshed map holds no notes, so the data set would be lost. It reruns stale data sets by name. The refreshed map then holds the proven map's coverage and results for the tests that are not stale. What a verdict judges stays on the last green.
_Avoid_: last green (that one needs a green verdict), kept map (the map refresh writes that one too, so its results are not proven for its tree)

**Skip base**:
The tree before the first production edit since the last full check that was allowed at its dirty run, its tests not building (Q119). The next production edit that runs the tests judges, against it, every failing test unchanged since. That edit's allow, or a green tree, drops it. In code: `base.SkipBase`.
_Avoid_: T0 (that is **Last green**'s stand-in), baseline, amber start

**Package of a test file**:
The package a language's units name for the tests of a file, given by the language with no test run and no coverage map, also for a file no build compiles (#1917). A language may answer "not known". The skip base's judgement asks for it where the coverage map does not place the file. In code: `lang.TestFilePackager`.
_Avoid_: test package (Go's `_test` package is another thing), dir (only toy's packages are named by their dir)

**Test file diff**:
What differs between two versions of one test file, given by the language: each function, marked as a test or not, is the same, added, changed or deleted, by the rule that decides "the same code" (Q85). A comment or format change is no difference. Where the language gives none, each test of the package counts as changed. The judging since the last green takes the changed tests from it (#1582). It does not report every change outside the functions, for example a swapped import. Whether the code of a whole file is the same is therefore a question of its own, `lang.SameCode` (#1584). In code: `lang.TestFileDiff`, read through `lang.DiffTestFile`.
_Avoid_: line diff (that one moves lines, Q121), test edit (the older fact `lang.TestFileEdit`, which other callers still read)

**Refactor step**:
A step that keeps the tests green before and after and changes only test code or only production code.
_Avoid_: cleanup, refactoring phase (todd never declares phases)

**Removal**:
A run of edits from the last green that only deletes code, by the language's tokens, until the next green. The tests it breaks must have run the deleted code, and only code inside them may be deleted afterwards.
_Avoid_: feature deletion, dead-code removal (that one breaks no test)

## Code

**Production code**:
A code file under a project root that is not a test file (Go: `*.go` not ending in `_test.go`) and not part of a testing helper. Only edits to production code need red.
_Avoid_: source, impl, prod files (in prose)

**Test file**:
A code file holding tests (Go: `*_test.go`).

**Testing helper**:
A package whose non-test files import `testing` (toy: a built, non-test `.toy` file in its dir has the exact line `#toy:testing`), that is no main package and that no production package builds against (Q104). Its files are test code in every check of one tree: the edit check, the checkpoint and the tree check. A file is test code where the language's dependency listing of the tree the check judges and the check's base (the edit check: the last green) both mark its dir (#1684). Its lines are not mutated.
_Avoid_: test package (Go's `_test` package is another thing), fixture package, fake (a fake may be production)

**Dirty test**:
A test in a test file changed since the last green, new test files included. On a tree that isn't green, the dirty and the affected tests run; the dirty tests tell red from amber.
_Avoid_: changed test (the test itself may be unchanged, its file is not), new test

Files that are neither (docs, config) are not gated.

**Code-unchanged edit**:
An edit to a code file after which its code is the same: only formatting, or comments the language does not act on, changed. A comment the language acts on (a directive, a build constraint) is code. todd ignores a code-unchanged edit, as it ignores a file that is neither: no test runs, whatever the tree's result.
_Avoid_: comment-only edit (formatting counts too), no-op edit

**Committed-content edit**:
An Edit or Write that gives a code file its content in HEAD, byte for byte, as git gives HEAD's blob (the index does not count, and no filter runs). todd judges it as any edit, and an allow stands. Where the check denies it, it is allowed anyway, cause `committed-content`, and the last green does not move: the last commit is a way out of each tree (ADR 0012, #1575). A file outside the project, or one the .toddignore hides, keeps its deny whatever its cause.
_Avoid_: revert (it goes back to HEAD, not to the last green), undo

**Unused test-code addition**:
An edit to a `_test.go` file that only adds test code — a helper function, a type or a const (and methods on an added type) — that no test in the file's package names. todd allows it at once, cause `unused-addition`, with no run, and it doesn't move the last green: nothing runs the added names, so the edit that later uses them is judged then. If the edit also adds anything that runs on its own — a var's initializer, an Example or a Fuzz, an alias that can give an old type a new method — it keeps the judged path, since that takes effect without a test naming it. Test-package code (#629) is imported from other dirs, where a use could hide, so only a `_test.go` file takes this path.
_Avoid_: unused helper (types and consts count too), dead code (the addition is new)

**Binding**:
A name as the code writes it, with the package that it comes from: `x.F` behind the import `x "m/good"` is the pair of `x.F` and `m/good`. A bare name from a dot import has a binding too. A name of the declaration's own package has none. The language adapter gives the bindings of each declaration of a tree (Go: from the type checker). The code of a declaration and its bindings together are its fingerprint: a changed import changes the fingerprint of the declarations that use it, and of no other (Q165). In code: `lang.Binding`, given through `lang.Binder`.
_Avoid_: import (one import can give many bindings, or none), reference, resolved name

## Mutation

**Mutant**:
A small change to production code (e.g. `+` to `-`) that the tests should notice.

**Covering test**:
A test that ran the line. A line no test can run itself is covered by the tests that ran a line standing for it. For a declaration (a constant, variable, type, field or interface method), those are the lines that use what it declares, also through other declarations, and the tests that name it directly. For code that only a data provider runs, those are the tests that take their data from that provider. An embedded file and its directive stand with the variable they are embedded into.
_Avoid_: reached (that is a test edit's word for the tests it can affect)

**Child process** (of a test):
A program that a test starts, often one it built itself. The coverage map says for each line a test ran whether a child process ran it (#1740).

**Detected**:
A mutant is detected when the tests fail or time out with it in place. A mutant that does not compile is detected too: no test can let it through (Q114). A timeout counts once a rerun alone times out too (Q77); in the mutation tool's own run it counts at once (#410).
_Avoid_: killed (go-mutesting's word for failing only)

**Detection map**:
For one state of what a package's tests can reach: the Go files they build with, and the non-Go files they read or a build could take in (Q94 lists what else counts, and when it is the whole tree): which test detected which mutant, and which mutants no covering test detected. A test is known by its code's shape, so it keeps its detections while its code stays the same; a deleted or changed test loses them. A mutant needs no run when an unchanged test detected it, or when no covering test did and none is new or changed. If the mutation tool does not name the test that detected a mutant, its answer holds only while the covering tests stay the same (Q94). If the adapter says which functions each test could call, an answer also has a **function key**: it then also holds after a change to the body of a function that its tests could not call (Q94 names the exceptions).
_Avoid_: kill map, mutant map, kill matrix (that one holds every detecting test; a detection map may hold only the first)

**Idle cut**:
Pass one ends a queued mutant run at its planned wall limit when the run has used almost no CPU time. The run reruns alone, and that rerun gives the verdict (Q146).
_Avoid_: idle timeout, idle limit (the wall limit is the limit; the cut only applies it early)

**Over-implemented**:
A red production edit that ends green, or a test edit that ends green by taking back the cycle's own tests (Q117), is over-implemented when a production line changed since the last green, in any file, is covered by no test or has a mutant that is not detected: the code does more than the tests demand. The deny lands on that last edit, the only moment todd can act. Cause of the deny (Q4 of the #7 grilling): the agent deletes the extra code or first writes a test that needs it.
_Avoid_: untested change (that is the refactor rules' word), gold plating

**Weakened test**:
A test change after which a mutant that was detected before is no longer detected.

**Code under inspection**:
The production code lines a verdict is about, and the only code todd mutates for it. For a test edit: the lines the changed tests cover (see covering test); for tests it adds, only those in the tests' own package. For a production edit or a checkpoint: the lines the change touched.
_Avoid_: target, package (the tool's unit, not the domain's), affected code

## Project

**Project root**:
The nearest folder above an edited file that holds a language manifest (`go.mod`; later `todd.yaml` first). todd's verdicts are always about one project root.
_Avoid_: repo, workspace, cwd

**Project** (as the owner of stored results):
The code base that a project root is a copy of. Two clones or worktrees of one repository hold the same project; two project roots in one repository are two projects. The VCS port names it (Q174).
_Avoid_: project root (that is the folder of one copy), repo, clone

**Clone** (of a project):
One copy of a project on the disk, known by the path of its project root. A worktree counts as a clone too. The clones of a project share stored answers and coverage maps (Q174, Q176). The metrics say of a shared answer or map whether the clone that asks saved it (**own**), another one did (**other**), or it is not known (`internal/savedby`, Q179).
_Avoid_: origin (that is a git remote), copy, workspace

**Language adapter**:
Everything todd knows about one language: test vs production files, project manifest, test command, result parsing (later mutation, coverage, linter). Built into todd.
_Avoid_: plugin, driver, runner

**Port**:
An interface that the core owns for one thing it asks of or tells the outside: a language's facts, the result of a run, a domain event. Adapters implement it, and core reaches an adapter only through its port. todd has more than one port; each has its own name (Q137).

**Language port**:
`internal/lang`: what core and a language adapter share. No logic: interfaces and boundary data only. An adapter imports nothing else of todd's, and core reaches an adapter only through it.
_Avoid_: the Port (that word is the kind, not this one port)

**VCS port**:
`internal/vcs`: what the core asks of the version control system, as two interfaces. `vcs.VCS` has one method per question: about commits (`Head`, `UpstreamBase`, `Knows`), the content at a revision (`Blobs`, `File`), what changed (`Changed`, `ChangedInRepo`, `ChangedIn`, `Differs`, `OffHead`, `Delivered`), the project's name (`Project`) and files (`Files`) and what is ignored (`Ignored`, `IgnoredBy`, `Excludes`). One of its methods is a command: `ReadTree` writes a tree's files into an empty dir and leaves the repository as it is (#978). `Changed`, `ChangedIn`, `Differs`, `File`, `Ignored` and `ReadTree` can fail: they answer with an error. `ChangedInRepo` and `Files` can fail too: they answer false. Three errors of `File` are answers and no failure: the revision has no such path, the path is no file there (`vcs.ErrNoFile`), and the repository does not have the commit (`vcs.ErrNoCommit`). A checkpoint in which `Changed`, `ChangedIn`, `Differs`, `File` or `Ignored` fails for the judged tree ends in `todd-error` (Q155). `vcs.Store` is the Bracket's store: it snapshots the tree before a Bash call, compares the tree after it, puts the call's code changes back and redoes them (#1667). It imports nothing else of todd's. The core gets it as a parameter, never from a package variable (Q138).
_Avoid_: git wrapper, git helpers (those are the Git adapter's insides)

**Git adapter**:
`internal/git`: the VCS port answered by git. `git.Adapter` answers `vcs.VCS`, `git.Store` answers `vcs.Store`; the package exports these two types and no function. In production code only the Configurator imports it; test files are exempt (lint rule `vcs`, Q138). Its rows of the port's contract run against real git; the in-memory adapter (`vcstest.Memory`) answers the same rows for unit tests, which then start no process.
_Avoid_: git client, VCS adapter (the port can get other adapters)

**Test run port**:
`internal/testrun`: what the core asks of the project's test runs (#1597). Its first question: the coverage map of a tree (`testrun.Maps`). The question names the tree (the root and the files set over it) and the units whose results the caller needs of this very tree; the answer says which units have a result of this tree, from a run now or a stored pass (Q98). The answer also names the tree that the run scanned (`MapA.Tree`, #2389). The wiring fills it, and the wired port and the adapter in memory pass the same contract for it (`testruntest.MapsRows`). A start also says that todd has not run this tree (`MapQ.Unseen`): the language adapter's run is then asked for also when no unit has to run, or when todd cannot read the tree for the map, and the units that failed in the kept map run again (Q152). Its second question: the results of units on a tree (`testrun.UnitsQ`, `testrun.UnitsA`), with the first-pass units that run after them (#418), asked through `testrun.Results`. Its third question, through the same interface: the results of tests by name, in whichever packages have them (`testrun.NamedQ`, `testrun.NamedA`); a run of them builds every package. Its fourth question, through `testrun.Outcomes`: the outcome of one whole run of units, with its cause, also with a mutant in place (`testrun.OutcomeQ`, `testrun.OutcomeA`, #1595). `Stored` asks only the store. `Outcome` runs the units if the check may take no stored outcome. `runner.Outcomes` wires its caching adapter (`cached.Outcomes`) over the real run. Its fifth question, through `testrun.Passes`: which packages have a stored pass of a mapped test on a tree (`testrun.PassesQ`, `testrun.PassesA`, the package pass, #415). Such a pass shows that the package built there. Only the tests with a stored pass get a result, the package itself gets none. Nothing runs. `runner.Passes` wires its caching adapter (`cached.PackagePasses`). The **plain adapter** of the maps (`internal/testrun/plain`) runs each unit that it is asked for and keeps no map (#1729). The wiring (`internal/runwire`) builds the chain for the maps: the caching adapter, then the step that stores each pass of a run through the cache of the check (`cached.PassesStored`, #1731), then the plain adapter. `runner.Results` still wires the adapters of the results: the caching one (`cached.Results`) over the plain run (#1598). The cache of a check (`cached.Check`) owns the rules about stored results of tests: a confirmation run (Q89) and a run that the caller times (Q136) take none, and another root's tree has none (#1295). The question by name has no rule for another root's tree (#1592): it takes and stores there too. Whether an answer comes from a kept map or a stored pass is the caching adapter's affair (`internal/testrun/cached`), which decorates the plain run; the answer does not say. The adapter asks its store (`cached.Store`) for the kept maps. The core asks for them through the port's other side, `testrun.KeptMaps` (#1726): the latest map, the nearest one, the map of a tree, the proven maps, the map of HEAD and the map of the last green. The file store (`cached.Files`) answers with files in the user's cache dir; `internal/cachedir` knows where they are. It is made with the name of the project, whose clones share the kept and the proven maps (Q176). The store in memory (`testruntest.KeptMaps`) is for unit tests. Both pass the same contract (`testruntest.KeptRows`). The depguard rule `core-files` keeps the file system and the cache dir out of the core (Q175). The rules `run-cached`, `run-plain`, `run-wiring` and `run-memory` keep the adapters and their wiring out of it (Q177). The rule `run-store` keeps the outcome store (`internal/outcomes`) inside the caching adapter; two files of the run package are still on its debt list (#1598). Known gaps: the rules see imports only; the core gets the store as a parameter from the Configurator (Q138), and only tests read the package variable `runwire.Kept` (#2388); the files on the debt list of `core-files` (`.golangci.yml`) still import the file system or `internal/cachedir`, for example for the record; `result.HeadMap` and `base.LastGreenMapped` ask the port for a map and then read the edges and the orders (`covermap.Taken`) from the map of the same tree that the adapter kept (`Of` of the store); the proven run (`internal/result/proven.go`) calls `runwire.CoverageRunIn`, the same chain in its own copy, as it needs the scanned tree; the core gets the port from the maps broker, but `runwire.MapOf` and `runwire.CoverageRunIn` still have callers in `internal/result` and `internal/base` (#1598); the answer's failures are those of the coverage run, and the core settles them with a plain run itself (#118: `result.settle`, `mutation.answered`). The in-memory adapters (`testruntest.Maps`, `testruntest.Results`) give a canned answer for unit tests, which then start no process.
_Avoid_: map cache, runner (that is the package that runs the tests)

**Maps broker**:
`runner.MapsBroker`: what the core asks for the coverage maps port (`testrun.Maps`) of a language and a run config (#1728, Q138). The Configurator builds it (`runwire.WiredBroker`, the real chain over the store of the kept maps) and hands it to the core as a parameter. A unit test of the core can pass a broker of its own that answers with maps in memory (`testruntest.Maps`). Most tests pass the package variable `runwire.Broker`, which stays for them (#2388).
_Avoid_: factory, map provider

**Domain event**:
A typed fact about one thing that happened while todd worked, for example that a mutant needed pass two. The core and adapters emit it through the Emitter; an adapter decides what becomes of it. todd may act on a domain event, never on what an adapter wrote from it. The types are in `internal/domainevent`, and only the types of that package are domain events (Q180).
_Avoid_: event (bare: a harness event, a test event and a stream event are other things), business event, log line, metric (those are what an adapter makes of it)

**Emitter**:
`domainevent.Emitter`: the port that core code emits domain events through (#1805). The run config implements it: `Emit` only hands the event and its origin to the Listener, if one is set. The log adapter (`internal/domainevent/logfile`) is a Listener and writes the line of the event. The Configurator sets it (#1888).
_Avoid_: domain event port, telemetry port, logger

**Listener**:
`domainevent.Listener`: the port that hears the domain events of a run config, each with its origin (#1886). An emitter does not know the origin, so the Emitter does not ask for it. The log adapter implements the Listener twice: `logfile.Files` writes the lines to the log, and `logfile.Lines` keeps them for the message of a hook (#1887). The recorder of the check and the in-memory adapter for unit tests (`domaineventtest.Memory`) implement it too.
_Avoid_: subscriber, handler, sink

**Origin** (of a domain event):
`domainevent.Origin`: the check and the route that a domain event comes from (#1886). The run config knows both and the event does not. The log adapter writes each at the end of the line, if there is one.
_Avoid_: envelope, context, source

**Unmutated result**:
For one test on one tree, with no mutant in place: whether the test passes, and how long it runs (time and CPU time). A mutant run needs it for each test that it will run: a failed one stops the run, and the times make the limits.
_Avoid_: baseline (that word is taken for the last green by some), test result (that is the colour of a whole tree: red, green or amber)

**Configurator**:
`cmd/todd/configurator.go`: the one place that builds the adapters and hands them to the core. Compile-time checks there (`var _ vcs.VCS = git.Adapter{}`, `var _ vcs.Store = git.Store{}`) pin that an adapter implements its port.
_Avoid_: container, wiring, main (main calls it)

**Language contract**:
The language-neutral facts the core reads from a language adapter, each with the reason the core needs it: the test result after a step, which mutants the tests detect, which files a test's build reads. A language adapter gives each fact or falls back; a fallback counts as "unknown", and the core then takes its most cautious path. The toy adapter gives every fact, so scenarios reach every path of the core.
_Avoid_: adapter API, capability list

**Harness adapter**:
Everything todd knows about one harness (Claude Code today; later other agents, git hooks, CI): when todd is called, what the change is, how a verdict is shown, and catching changes made around todd (e.g. shell writes).
_Avoid_: plugin (that is how the Claude harness adapter ships), integration

**Exec prefix**:
The command todd puts in front of every tool it runs (tests, mutation, coverage, linters), e.g. `docker compose run --rm -T app`. Empty means the host.
_Avoid_: runner, wrapper, container command

**Shadow copy**:
A temporary copy of the project root in which todd runs tests and mutants, so the project itself never changes. It holds what a run can see; files listed in `.toddignore` are left out.
_Avoid_: sandbox, temp dir, scratch copy

**Stream event**:
One line that the pass-one helper writes on its stdout while it runs: a JSON object with one key, which names the kind of the event (`verdict`, `progress` or `report`). todd reads each event when it arrives (Q148). The `report` is the last line of a run that exits 0.
_Avoid_: message, progress line (that is one kind only)

**.toddignore**:
A file in the project root that lists, in `.gitignore` syntax, files todd ignores completely, tracked or not: no shadow copy, no stored-outcome key, no coverage map. Independent of `.gitignore`.
_Avoid_: todd's gitignore, exclude list

**Bracket**:
The two snapshots todd takes of the project's tree around a Bash call, one before and one after, in a private git index and object store keyed by the call's `tool_use_id`. Comparing them names the paths the call changed (#1468).
_Avoid_: diff hook, file watcher

**Put back**:
Restoring the code files a Bash call changed to their state in the bracket's before-snapshot: modified and deleted files restored, added files removed. On a tree that isn't green, a Bash call's code changes are put back, since a code change there goes through Edit/Write (#1468). On a green tree, they are put back when the whole-tree check denies the tree after against the tree before (#1469).
_Avoid_: revert (that is git's word for a new commit), undo, rollback

## Proving todd

**Scenario**:
A named, language-neutral sequence of steps from a start state, each step with the verdict todd must give. One scenario covers every language it applies to (never one copy per language); a language that does not apply records why.
_Avoid_: scenario test (for tests of todd's plumbing), case

**Step**:
One change in a scenario (a file edited, written or deleted) plus its expected verdict and the expected test result of the tree after it (a denied step leaves the tree as it was).

**Fact**:
One entry of the language contract as a step states it: what the tree after the step must show, e.g. its test result or the mutants its tests detect. Every language adapter that gives the fact must show it for its fixture.

**Verdict**:
What todd decides about one step: allow or deny, always with a cause.

**Cause**:
The language-neutral reason for a verdict, from a fixed list (e.g. red, green, amber/compile-error, amber/panic). The same step gets the same cause in every language.
_Avoid_: reason (that is the prose todd shows around the cause)

**Fixture**:
One language's concrete files for a scenario: the start tree and the change of each step.
_Avoid_: example, sample

**Property test**:
The test that plays random stories and compares todd's stored state with a from-scratch run after each move (Q129).
_Avoid_: fuzz test

**Story**:
What one seed of the property test plays: the start tree of a fixture and the moves on it, in order (Q129).
_Avoid_: scenario (that one is written, with a verdict for each step)

**Move**:
One change in a story: the change of a fixture's step, played as an edit that todd checks or outside, with no check (Q129).

**From-scratch run**:
A run on a copy of the project that has todd's state and none of its caches. The property test takes its answers as the right ones (Q129).
