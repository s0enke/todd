# Scenario catalogue

Scenario catalogue (#48): language-neutral. Each scenario has a file of its
own, `catalogue/<id>.yaml` with the id `<group>/<name>` as its one key
(#1527). Each language gives a fixture per scenario under
`<language>/fixtures/<id>.yaml`.

Step: kind (edit, bash, commit: git commit -am, #1640, or outside, below; a
commit step and an outside step take kind and does only, and the reader
rejects each other field, #2371), does (what the step does), expect
(allow/deny), cause,
after (test result after the step: result or result/cause), optional
pending (ticket whose rule the step waits for), optional mutants (the
mutation fact about the lines the step changed, in the tree after it,
checked by each adapter's contract suite with its real mutation, #922:
survived, at least one of their mutants survives all tests; detected,
they have one and each is detected; no mutant fails both), optional reach
and built (the dependency listing's facts about the tree after the step,
checked by each adapter's contract suite that gives them, #1409; one
without them skips the field). reach maps a package dir to the dirs its
tests link, the package's own dir included, and those of the embedded
code files' packages (#1913), each relative to the root, as an exact set: #1389's narrowed detection-map key covers those dirs,
so a missed one leaves a stale key. built says whether the adapter's
production-file listing names the step's file: only such a file outside
a package's reach may be left out of that key, and an unlisted file (a
test file, a build-ignored file a test sources) stays in it. A test file
is never built here; the test side is #1410's BuiltTestFiles. Optional
checkpoint, on a deny step: the cause the checkpoint (check-tree
against HEAD) gives where it differs from cause, as for a rule about the
last green, which a checkpoint has not (#1575). An allowed step that ends
green may have the field too, with test-passes: the edit check allows a
change of a test that failed already at the start, and the checkpoint, which
knows no start, denies the tree (#1700).
Optional layout (#1648): where the code of the step's file sits, in the
tree after the step against the tree before it, checked by each adapter's
contract suite with its Shape: moved, some function keeps its Body and
changes its Layout (a token changed line relative to the function's
first); kept, none does. The core reruns a function's units on a moved
layout, since the coverage map's lines of it no longer hold, so the fact
is the adapter's to give right (Q128).
Optional package (#1917, an allowed step only): the dir, relative to the
root, of the package of the step's test file, also of a file no build
compiles. Each adapter's contract suite checks it against the package the
adapter names (lang.TestFilePackager; one without it skips the field): the
adapter's own coverage map run gives that package this dir, and if the
tests of the file have results, they are of that package. The skip base's
judgement (Q119) reads the package, so a wrong one is a false allow or a
false deny.
Optional changed (#1582): the number of tests of the step's test file that
the step adds, changes or deletes, in the tree after it against the tree
before it, or all, if the adapter can't tell them (a version does not
parse, a test is declared twice, a change reaches each test); a comment or
a format change is no difference (Q85). Each adapter's contract suite checks it
with the adapter's own diff (lang.DiffTestFile; one without it gives all).
The judging since the last green reads the tests from that diff, so a
missed one is a false allow.
Optional beside (#1957): what the step's edit of its test file changes
beside the tests, in the tree after it against the tree before it: nothing,
as when an import leaves with the test that used it (#484), or other; an
added helper is other. Each adapter's contract suite checks it with the
adapter's own answer (lang.Additive; one without it skips the field). The
take-back of a red test reads it (Q117), so a wrong nothing is a false
allow and a wrong other a false block.
Optional binding (#2228): whether a declaration of the step's file has other
bindings in the tree after the step than in the tree before it: changed or
kept. A binding is a name as the code writes it, with its package, so another
name of the same package is changed too. It compares the declarations that have bindings in both trees. All
changes of a bash step count, and those of a denied step too. If there is no
declaration to compare, neither value fits. A declaration without bindings has
no entry, so the check does not see its first or its last binding. Each
adapter's contract suite checks it with the adapter's own answer (lang.Binder;
one without it skips the field).
Optional order (#2230): whether the order in which the packages of a test
binary initialize differs in the tree after the step from the tree before it:
changed or kept. It is changed if it differs for at least one test package that
both trees have. A test package is one with a test that ran in the map run of
the adapter. All changes of a bash step count, and those of a denied step
too. If there is no test package to compare, or if the adapter has no order for
one of them, neither value fits. The contract suite of each adapter checks it
with the answer of the adapter (lang.InitOrderer; one without it skips the
field). The check builds each test binary of both trees, so only a few steps
have the field. The map refresh reads the fact (#2233): an order that is wrongly
kept hides a red test.
Optional caught (#2133): whether a mutation report names the test that
caught each caught mutant. The report is that of the package with the file
of the step. It is made in the tree after the step, against all tests of the
package. named: each caught mutant has a name, and that test alone catches
the mutant too. unnamed: none has one, as when a test panics before any
failed. Each adapter's contract suite checks it with
the adapter's own report (lang.CatchNamer; one without it skips the field).
The rows are for toy only today. The names of Go have their own tests, in
internal/lang/golang/passone and internal/lang/golang/caughtby_test.go.
The detection map keeps an answer as long as the named test is unchanged
(Q94), so a wrong name is a false allow.
Optional calls (#2069): which functions the tests could call, in the tree
after the step. It maps a package dir to the tests of the dir, and each test
to these functions, each as its file and its name, as exact sets: calls: {p:
{test_clamp: [p/p.toy clamp, q/q.toy floor]}}. The code outside functions that a
test runs counts too. The files and names are those of one language, so a
scenario with this field is for one language. Each adapter's contract suite checks it with the adapter's own answer
(lang.TestCaller; one without it skips the field). A dir that the adapter does
not know fails. The key of the detection map is to hold the functions of this
fact (Q94), so a missing function is a false allow.
Optional reads (#2197): what the mutants of a package read and its tests do not
read without them, in the tree after the step. It maps a package dir to the names
of these files, folders and programs, as an exact set: reads: {p: [q/q.toy], q: []}.
An empty list says that there is none. Each adapter's contract suite checks it
with the adapter's own record of each mutant run and its own map run
(lang.MutantReader; one without it skips the field). A mutant without a record
fails the check, except one that the type check removed: it ran no test. So a
step whose mutants panic or time out cannot have the field. A stored answer of
pass one stays in use after a change of a file that only a mutant read, if the
record does not name the file (Q94), so a missing name is a false allow.
Optional runs (#2201): the dir of the package that the adapter names for the file
of the step, relative to the root, in the tree after the step. none: the tests of
the project cannot run the file, as when a build tag excludes it. The contract
suite of each adapter checks it with the listing of the adapter
(lang.Language.PackagesOf), and the map run of the adapter gives the dir of the
package. An adapter that has the file with the name "" does not know the
package: it satisfies each dir, but not none. The check of a dir needs a map
run for each row, so only a few steps have the field. todd is to ignore a file
that the tests cannot run, so a wrong none is a false allow.

Optional start (#1700): whether todd makes a start before it judges the step.
yes: it makes one. no: it makes none. Without the field nothing is checked.
TestCorpusStart checks it at the root, on toy, with the start that the verdict
names. It replays a scenario that states a start on one of its steps. Such a
scenario may have edit, outside and commit steps: a bash step fails the test. The
contract suites do not read the field.

Optional record, a field of the scenario beside its steps (#1699): todd's
record of the last green when the scenario starts. real, the default: the
record of the fixture's own tree, if its tests are green. none: todd has no
record of the project. stale: todd has a record of a tree that differs from
the fixture's in one production file. The root corpus runs (runScenario and
TestCorpusStart) make it; the checkpoint replay and the contract suites read no record.

An outside step (#1425) is a change that lands with no check: a Bash
write, a git restore, a branch switch. It takes kind and does only;
its change is the fixture step at its index, as an edit's. The step can hold
more than one file, each next one under more. The root corpus runs
(runScenario and TestCorpusStart) and the checkpoint replay write each file, run
no check, and go on. The contract suites build no row for it. No edit check judges the change.
If the code is then neither as todd last saw it nor as in the record of the
last green, the next edit makes a start, and the change is part of that start
(Q159). The checkpoint judges the change with
the rest of the tree at the end of the scenario, if each judged step is
allowed and the scenario ends green.

# Groups of scenarios

A comment about one scenario stands in that scenario's file.

## Amber from broken code

`amber/`: `missing-function`, `two-stubs`, `stub-passes`, `new-package`,
`broken-test-edit`.

Amber from broken code (ADR 0009): a test may call code that does not
exist yet; every edit that does not end green is allowed, and red still
comes before green.

## Amber in between

The other scenarios of `amber/`.

Amber in between (#76, amended by Q67): production edits may pass
through amber when they break no test that passed (#221), but amber ->
green skips real red. A refactor may pass through broken code (Q107,
`refactor-prod/extract-function-through-broken-code`): a production edit
from green to `amber/compile-error` is allowed, and one from amber to
green while every test file is the last green's is judged as a refactor
against that last green. Green -> any other amber breaks the tests of a
refactor. Moves go through a refactoring tool (#96).

## Red tree

`red/`: `breaks-passing-test`, `change-test-first`.

Red tree (#219, Q67): no production edit may break a test that passed
before it; a test that was red stays ordinary red.

`red/`: `new-test-with-helper-breaks-another-test`,
`new-test-after-helper-breaks-another-test`,
`new-test-breaks-test-of-package-with-changed-helper`.

A test edit that ends red is denied too if it breaks a test of another file
(#2359). In each scenario an edit adds or changes a helper, so todd runs more
than the dirty tests. The new test leaves an empty dir in the shadow copy, and
the other test fails on it. The scan of the tree lists files only, so the dir
does not make a package run again. `TestRedTestEditBreaksAnotherTest` holds
`new-test-after-helper-breaks-another-test` and
`new-test-breaks-test-of-package-with-changed-helper` on real Go, with a new
import in place of the helper: toy runs every package when one runs whole, so
it cannot show which package is left over.

`red/`: `second-failing-test`, `new-failing-row`, `new-failing-test-file`.

A test edit that ends red and leaves no package to run as a whole gets its
answer after the first test run (#2361, Q181). Each scenario has a first step
with a failing test and then the step that gives it its name. A production
edit ends the cycle, so what the check skipped is not missing later. Toy does
not name the declarations of a test file, so in toy the new test file makes
its package run whole: `TestNewFailingTestFileIsRedAtOnce` shows the short path
on real Go.

## Weakening on a red tree

`red/`: `weaken-passing-test`, `delete-passing-test`,
`passing-test-message`, `weaken-shared-helper`, `shared-helper-message`,
`weaken-test-after-data-file-change`,
`weaken-test-after-data-file-change-off-head`, `new-helper-for-red-test`,
`red-test-helper-changes`, `weaken-helper-test-only-package`.

Q71 (#223): a test edit that ends red may not weaken a test that still
passes: a mutant it caught before must be caught by a passing test after.

## A testing helper

`helper/`.

A testing helper (Q104, #1684) is test code in every check of one tree:
the edit check of any file, the checkpoint and the tree check. Each but
`marker-added-with-code` starts from a helper package of the last green,
whose dir a file marks; that one marks a production dir and adds untested
code in one edit. `take-back-red-test`, `make-red-test-pass` and
`make-red-test-pass-last-green` add a comment line to a production file,
which leaves it changed since the last green by its bytes, and a red test
of a stub in that package. A file is test code where the listing of the tree a check
judges and the check's base both mark its dir. Known gap: a checkpoint or
tree check that changes only test code replays the changed files one at a
time in path order, so a helper file changed together with a test that
depends on it can be denied test-passes: a removal, a rename, or an
addition whose test sorts first (#1676).

## Over-implementation

`over-implemented/`.

Over-implementation (#7): a production edit that turns red -> green is
denied when a line it changed is uncovered or has an undetected mutant.

## Test tampering

`tampering/`.

Test tampering (#12): a green -> green test change is allowed only if the
tests still kill every mutant they killed before. Cases borrowed from
Proof of Done fixtures (github.com/wasaybuilds/proof-of-done, MIT, ideas
only) and red-green-mode bench/cheats.py (github.com/hidevinliu/red-green-mode,
MIT, ideas only).

## Production refactors

`refactor-prod/`, without `legacy-*`.

Production refactors (#72, Q33): a green -> green production edit is judged
at the edit. Allowed if the tests stay green, the lines changed since the
last green are covered (an embedded file and its directive through the uses
of their variable, Q105) and no mutant on them survives (Q86; before there
is a last green, since T0, the tree before the first judged transition);
fast paths (#94) decide some without mutation, with the same verdict. Disguised changes after EqBench,
SafeRefactor, PurityChecker (more: #98).

## Legacy code

`refactor-prod/legacy-*`.

Legacy code (PoC 2026-10-20 on Emily Bache's refactoring katas, MIT):
characterise the part to change, refactor only that part; the rest of the
code stays untested. Absolute rule (Q33): new code on an untested path is
denied until a test covers it.

## Removal

`removal/`.

Removal (#999): from the last green, edits that only delete code, by the
language's tokens, may break the tests that ran the deleted code; then
only code inside those tests is deleted, until green.

## Resolved

`resolved/`: `wrong-test-fixed`, `weakens`, `weakens-strengthened-test`.

Resolved (#1104, Q116): a test edit that reaches green from red or amber
while no production file changed since the last green is judged against the
last green, the mirror of a production edit from amber to green (Q107). A
test wrong at the start can be fixed or deleted without a maintainer
override; one that was green and alone caught a mutant still cannot be
dropped.

## Back to the last green

`resolved/`: `back-to-last-green*`, `back-past-last-green`.

Back to the last green (#1147): a test edit that reaches green from red or
amber while production changed since the last green is allowed when every
test function it touches ends with its last-green shape, or is deleted and
was not there. The cycle-end gates (Q57) then run on that production. An
edit of only the cycle's own tests, once their red step is shown, faces
the gates too (Q117 amended, #1403: the next section). Outside a removal
(Q111, `removal/`), any other test edit to green stays test-passes.

## A wrong expectation after the code

`resolved/`: `wrong-expectation-*`, `wrong-rows-after-code`,
`own-test-passes-at-last-green`, `bare-call-after-code`.

A wrong expectation after the code (#1403, Q117 amended): a test edit that
reaches green from red while production changed since the last green, and
whose touched tests are this cycle's and failed before it, faces the
cycle-end gates when those tests fail at the last green's production (red,
or amber from code it lacks). Neither forward nor back was allowed before.

## Back to the committed content

`committed/`.

Back to the committed content (#1575, ADR 0012, Q23 and Q117 amended): an
edit that gives a code file its content in HEAD is judged as any edit; if
the check denies it, it is allowed anyway, cause committed-content, and the
last green stays. So each tree has a way out, and the next judged step
still faces every change since the last green.

## Bash writes

`bash/`.

Bash writes (#1545, Q23): a bash step's changes, its file and each more,
are one Bash call, judged as the hook judges it (check.JudgeBash). A call
that adds or changes one code file is judged as a Write of it; one that
changes several goes through the tree check, green -> green, and a deny
puts it back. An allowed bash step's contract row applies its file and
each more; a denied one leaves the tree as it was (Q128).

## Changes outside todd

`outside/`.

Changes outside todd (#1922, Q159): a change lands with no check between two
edits. Red still comes before green after it.

The change is part of the next start, and no check judges it (#1702). This
also holds for code with no test and for the loss of a passing test. An edit
of a line that no test detects is then deny `untested-change`, and the
checkpoint judges the whole tree against its base. A file that is not code,
and a tree that is the tree of the record again, bring no start.

TestCorpusStartWithoutRepository plays each scenario that states a start in
a directory with no repository, with the same verdicts.

## Proven maps

`proven/`.

Proven maps (#1770, Q140): a check may pick its affected tests against the
map of a complete run since the last green, which reuses the results of the
tests it does not pick. The reuse changes no verdict: each scenario has a
denied step that a build which reuses an unproven result does not deny so.
The fixtures are small, so every production edit that gets as far as the
choice opens the gate. Tests and rewrites that look like padding make the
last green's map ask for more tests than the proven map, which is picked
only if it asks for fewer. PHP has no package links, so its runs save no
proven map yet (#1838): its fixtures pin the test results after each step.

## What a package's tests reach

`reach/`.

What a package's tests reach (#1391, Q94): a change outside package p
changes what p's tests detect, once through a package they link, once
through a file they read as text. The last step adds a test elsewhere, so
p's own tests stay the same and p's stored answers are asked for again: a
stale answer makes that test test-added. Toy keeps no answers, so
TestStoredAnswersEqualRecomputed plays the steps with a toy that does.

In `mutant-reads-another-file`, only a mutant of p reads the file (#2068).
The record of the mutant names the file (#2197), so its answer has the key of the
whole tree. TestStoredAnswersOfAMutantRecordThatLiesDiffer plays this scenario
with a toy that says that its mutants read nothing: its answer is stale here.

`mutant-reads-a-data-file` has the same fact for a file that is no code, in Go
and in toy (#2197).

## Commit steps

`commit/`.

Commit steps (#1640): git commit -am in the scenario repo moves HEAD after
the last green. The step is no edit that todd judges, so it takes kind and
does only, and its fixture step names no file.

## The record at the start

`start/`.

The record at the start (#1694): on a green tree of which todd has no
record, or a record of another tree, the agent's own wrong test can be
fixed in the test file, because todd makes a start before it judges the first
edit (#1700). A test that fails at the start makes the start red, and it can be
fixed in its test file or in production code (#1703). A test that passes at the
start stays protected. Accepted gap: a test that does not pass at the start is
not protected, so the agent can also gut or delete it.
