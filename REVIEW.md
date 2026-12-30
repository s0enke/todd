# Reviewing todd

todd is a deterministic TDD guard: it allows or denies each edit an AI agent
makes, from test runs, a coverage map, stored results and mutation testing.
Most changes here were written under todd's own guard: a red test first
([CONTRIBUTING.md](CONTRIBUTING.md)). The guard of this repo runs no mutant
(Q163). The CI job `mutants` checks that no mutant survives on the changed
production lines. No job finds a weakened test yet (#142).
Spend the review on what the guard can't see.

Read before judging a design: [CLAUDE.md](CLAUDE.md) (working rules),
[GLOSSARY.md](GLOSSARY.md) (terms: last green, dirty test, amber, mutant,
detection map …), [docs/decisions.md](docs/decisions.md) (one row per
decision, `Qnn`) and [docs/adr/](docs/adr/). Don't restate them; cite the
`Qnn` or ADR a change breaks. Ticket numbers below (#nnn) are history; the
sentence next to each one is the rule.

The agent whose edits todd judges is the adversary. For every change, ask:
can an edit now get through without the judgement it needs?

## Severity

todd's bugs are verdict bugs, so rate by the verdict's direction. Use
roborev's levels. Report every real finding at its honest level: the
pass/fail threshold is set outside this file.

- **high: a reachable false allow** (fails open: an edit goes through
  unjudged, or judged on wrong facts). The worst bug a change can add.
  From history: a mutation report with no summary read as "0 mutants,
  allow"; errored mutants read as a clean run (Q101); a two-step path
  around a gate (green → amber → green with changed behaviour, Q107).
- **high: a verdict that changes when a cache is wiped**, when the stored
  answer allows. A cache may only cost time; the last-green record is state
  ([ADR 0011](docs/adr/0011-last-green-instead-of-git-head.md); #1422
  measured verdicts that flip when one stored map is deleted).
- **medium: a reachable false block** (fails closed; label `false-block`),
  including a `todd-error` that blocks a legitimate step (Q127).
- **medium: a flake** (the same edit gets different verdicts).
- **medium: a red test that can't tell a wrong implementation apart** (it
  leaves a named mutant for pass 2).
- **low:** any of the above while no production path reaches it yet;
  misleading docs, names, logs or metrics; cost on a rare path.
- A fix that trades a false block for a false allow is a high finding, even
  if the block was real.

Say in each finding whether it fails open or closed, and give the edit
sequence that reaches it.

## Look for (ranked by harm)

**1. Failure signals turned into an allow.** An ignored error, `ok` flag or
problem string on a path that feeds a verdict.
- Why: an error, a missing file, an unknown answer or a timeout must lead to
  the judged path or a `todd-error`, never to an allow (Q101). An adapter
  fallback counts as unknown and takes the most cautious path (Q128).
- Smells like: `ran, _ := removedSince(…)`; any read error read as "new
  file"; an unreadable file hashed as empty, so its change goes unseen; a
  list that skips files it can't read, a deleted one among them.

**2. Fast paths that aren't complete.** A shortcut that allows without a run
must cover everything the edit does.
- Why: each shortcut so far missed something that rode along unchecked
  (Q85, Q112, Q113).
- Smells like: a var initializer; an `Example` or `Fuzz` that go test runs; a comment that is a directive (`//go:build`, `//go:linkname`,
  `// +build`, a cgo preamble); an alias that puts a method on an old type;
  a type whose definition changed too; reflection that runs methods (a
  testify suite); an edit to `.toddignore` or a build tag that hides code
  from the guard; a non-code file (`go.mod`, `testdata/`, an embedded file).

**3. Stored facts that don't match the tree they claim.** The record, the
coverage map, the detection map and stored outcomes each belong to one tree.
- Why: the verdict bugs users hit in mid-December were here, not in the
  rules. A green test edit moves the record but not the map, so the map can
  be older than the record (#1315, #1382); a step that should move the last
  green and doesn't blocks later steps (#1384); a run in another root,
  stored as the check's tree, hands wrong outcomes to a later check (#1295).
- Check: which tree each stored fact is of, who moves it, and what every
  reader assumes. A map moved through deletions can under-list: a deleted
  guard or early return makes kept code run lines the map lacks (Q111
  reruns those tests' coverage).
  A stored pass of one test says nothing of its package's other tests (Q67,
  #415 amendment). A confirmation run must bypass the store (Q89).
- Flag a new consumer that checks "is this map still the record's?" with
  its own rule: `base.GreenMap` answers that (#1331,
  [modularity review 2026-12-15](docs/modularity-review/2026-12-15/modularity-review.md),
  issue 2).

**4. A narrowed check that now lets something through.** A false-block fix
usually narrows a check.
- Why: the #1315 fix (check fewer files) opened a fail-open gap that review
  caught before merge.
- Check: the fix keeps a test that still gets the problem (the deny side)
  next to the new test for the allow side.

**5. Failures counted as detection.** A mutant is detected only when a test
that passes without it fails with it.
- Why: a test that already fails "detects" every mutant (Q71: a red test
  catches none); a timeout under load is not a kill until it repeats alone
  (Q77, Q109); a chance failure under load is not a kill until confirmed
  (Q89); parallel pass-one runs flipped survivors to kills (Q106). A
  failure the last green kept must be left out of a run that decides kills.

**6. Test selection and limits outside `mutation.Selection`.** Every
mutation run's tests come from `Selection.For` (Q126).
- Why: seven call sites built the choice four ways, and three timeouts came
  from paths that set no limit.
- Smells like: a new call site that picks tests itself; nil and empty mixed
  up (`Passing` nil: every unit may run; empty, non-nil: none passes,
  `PassesNone`; `funcs` nil: the whole package); a runner that reads "no
  names" as "run every test"; a chosen test with no limit.

**7. Unit identity and names.** A unit is package plus name, and `A/b` is a
subtest of `A`.
- Why: same-named tests in two packages got mixed up, and the hand-parsed
  `Test/sub` rule broke four times (modularity review 2026-12-15, issue 3).
- Smells like: matching by name alone; `strings.HasPrefix(u.Test, name)`
  without the `/`, so `test_ab` counts as `test_a`; a raw test name put into
  a `-run` regexp without quoting each level; a hand-rolled `strings.Cut` on
  `/` where `lang.TopTest` exists.

**8. Incomplete search sets.** When code decides "nothing uses X" or "what
changed", check that the set holds every case:
- test packages imported from other dirs (Q93);
- tests that use a changed declaration through other lines (Q102, Q115);
- deleted files and packages, in a stored map too; a rename's old path;
- a test file new since the last green or the map (a new `TestMain` or
  `init` can change old tests);
- gitignored, `.toddignore`d, vendored, embedded and non-code files;
- files the default build leaves out (build tags) or no test build compiles;
- the last green, not git HEAD (Q86, ADR 0011).

**9. Red tests that can't tell a wrong implementation apart.** Each new case
must fail against the stub for the intended reason.
- Why: CLAUDE.md allows no new pass-2 mutants.
- Check: for each plausible wrong green (a dropped filter, a swapped order,
  a skipped check, an ignored input), some case fails. Name the mutant a
  missing case leaves alive. Flag partial comparisons (a subset of fields,
  `strings.Contains`, a `len` check) where the whole value can be compared,
  and a test name or comment that claims more than the test enforces.

**10. Non-determinism.**
- Output, argv or a cache key built in map iteration order. Append-then-sort
  leaves a mutant that dies by chance; use `slices.Sorted(maps.Keys(…))`.
- Fixed time bounds in tests: they flake on the loaded guard machine.
- Tests that can reach the real user cache: `os.UserCacheDir` ignores
  `XDG_CACHE_HOME` on macOS, so set `HOME` too.

**11. Copies of a tool's rules, and matching on text.** Take a fact from the
tool that computes it (CLAUDE.md: the owning tool answers).
- Why: a hand-written copy (which lines cover counts, how gitignore
  matches, go test's test-name rule) drifts unseen (#331, #1088).
- Flag text matching on tool output or error messages where exit codes,
  JSON events, AST or type information exist. If text is the only source,
  it must be recorded as debt in `docs/decisions.md`.

**12. Language knowledge in the core.** `check`, `judge` and the verdict
packages stay language-neutral and reach adapters only through
`internal/lang`. Flag Go or PHP facts outside `internal/lang/<adapter>`,
argv edits to an adapter's commands from other packages, and one more place
that decides which package owns a file. (Imports are depguard's job.)

**13. Host assumptions.** Tools run through the exec prefix (`TODD_EXEC`,
Docker). Flag a host call to `go`, `php` or a tool the container should run.

**14. Cause codes.** Every verdict carries a code from Q54's list
([ADR 0002](docs/adr/0002-cause-codes-lead-deny-reasons.md)). A new code
needs its Q54 entry; code and tests compare causes, never the prose. Check
that the cause fits the case (Q124: `breaks-build` only when tests that
built before stop building).

**15. Guard cost.** Work added to every check that matters only in rare
states: an eager map load, an extra tool run or listing, typing the same
package twice.

**16. Debris after a removal or a move.** Functions with no caller left;
docs and decision rows that still name a deleted function; a doc comment
that names the wrong function; a commit that leaves out its own red test.
Low, but cheap to fix.

## Which test pins which bug

Flag a change whose test sits at the wrong level, or is missing at one:

- **Verdict bug a user saw** (false allow, false block, blocking
  `todd-error`): a catalogue scenario of the user's edit sequence in
  `testdata/corpus/catalogue/<group>/<name>.yaml`, plus unit tests where the
  cause's logic lives. Both fail before the fix (Q127). A fix pinned by unit tests alone
  is incomplete. No hand-written `check.Check(golang.Go{}, …)` test (Q127).
- **Scenario (corpus):** the verdict, run at root on the toy adapter
  through `check.Check` (Q53, Q100). Expected verdicts live only in the
  catalogue ([ADR 0003](docs/adr/0003-verdicts-only-in-the-catalogue.md)).
  The scenario must reach the path its intent names and must not have
  passed before the change.
- **Contract (`langtest.Rows`):** an adapter's facts (today `after` and
  `mutants:`) checked on its fixture with the real toolchain, the only place
  that runs it (Q100). A fact the rows don't compare yet (coverage, test
  ids, the listing, deletion tokens) gets a field first (Q127, Q128).
- **Unit:** logic, in the package of the code it pins, with fakes. A new
  `lang` capability's fallback is pinned by a fake that lacks it (Q128). A
  new test gets its own fake instead of changing a shared one (CLAUDE.md).
- **Plumbing (`plumbing_test.go`):** one wiring test per new path through
  `check.Check`, on a toy fixture with real processes: runs, timeouts,
  `TODD_EXEC`, mutation passes (Q65).
- **e2e (`e2e_test.go`):** only the hook, the CLI and `todd result` through
  the binary (Q65, Q70).
- **Tests above an adapter** don't match its argv.
- **Deleted or ported tests:** each deleted test's behaviour is pinned
  elsewhere (named in the commit message), or its deletion is the point.

## Docs that claim more than the code

Check each claim in a new or amended `docs/decisions.md` row, doc comment,
corpus intent or test name against the code. A known gap belongs next to
the claim. A new term goes in `GLOSSARY.md`. A changed rule needs its `Qnn`
row amended, in the same PR or in a docs PR the commit message names.

## Don't flag

- **What CI's linters enforce:** gofmt, depguard (adapter imports),
  gocognit, gocyclo, dupl (`make check`, new code only). Never a finding on
  its own.
- **"Add a test for this line":** the guard already demanded one. Ask only
  for a case that kills a named mutant or reaches a named path. Not a
  finding: a mutant mutago doesn't make (removing a used declaration
  doesn't compile), or one another test already kills in pass 1.
- **Errors that can't happen** (CLAUDE.md: simplicity first). A `v, _ :=`
  is fine when the zero value fails closed and a comment says so, or when
  the same input was already parsed without error upstream.
- **A path that only runs more than needed:** a cost, not a verdict bug.
  At most low, unless it runs on every check.
- **A reopened decision:** a finding that argues a rule a `Qnn` row records
  is wrong, or that reports a gap already recorded next to its claim (a
  "Gap" or "Debt" note in the row). A change that *breaks* a recorded rule
  is still a finding: cite the row.
- **Out of scope:** something this change neither adds nor makes newly
  reachable. An open ticket doesn't excuse a problem this change introduces
  or makes reachable; cite the ticket in the finding instead. One line at
  most.
- **Work split into micro-steps:** a red test, a stub, a prefactor (expand,
  migrate, contract) or "not wired yet" is expected mid-branch. Judge
  whether the branch's last commit finishes it. A false allow already
  reachable is still a finding.
- **A finding already raised on an earlier commit of this branch,** when
  this commit neither touches its code nor makes it newly reachable: one
  line ("still open: … from <sha>"), not a new finding.
- **gopls or rf output** that landed outside the guard: CLAUDE.md asks for
  those tools.
- **Duplication between tests:** each new test gets its own fake on purpose.
- **Long `docs/decisions.md` rows,** and terse comments that cite an issue
  or `Qnn`.
- **Large timeouts** (`TODD_DEADLINE`, hook timeouts): sized for todd's own
  mutation runs (Q56).
- **The shell wrapper around mutago and argv plumbing in pass one:** known
  debt (#400). Flag new coupling there, not its existence.
- **Commits without AI co-author lines:** deliberate.
