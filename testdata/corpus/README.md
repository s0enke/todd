# Scenario catalogue

Scenario catalogue (#48): language-neutral. Each scenario has a file of its
own, `catalogue/<id>.yaml` with the id `<group>/<name>` as its one key
(#1527). Each language gives a fixture per scenario under
`<language>/fixtures/<id>.yaml`.

Step: kind (edit, bash, commit: git commit -am with no expect, cause or
after, #1640, or outside, below), does (what the step does), expect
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
tests link, the package's own dir included, each relative to the root,
as an exact set: #1389's narrowed detection-map key covers those dirs,
so a missed one leaves a stale key. built says whether the adapter's
production-file listing names the step's file: only such a file outside
a package's reach may be left out of that key, and an unlisted file (a
test file, a build-ignored file a test sources) stays in it. A test file
is never built here; the test side is #1410's BuiltTestFiles. Optional
checkpoint (a deny step only): the cause the checkpoint (check-tree
against HEAD) gives where it differs from cause, as for a rule about the
last green, which a checkpoint has not (#1575).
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

An outside step (#1425) is a change that lands with no check: a Bash
write, a git restore, a branch switch. It has no expect, cause or after;
its change is the fixture step at its index, as an edit's. The checkpoint
replay writes it and moves on, and the contract suites build no row for
it; the root corpus run (runScenario) takes none yet. It needs no
git: todd compares the files with the last green's record at every
check, so the next edit's check judges it (Q86, ADR 0011).
