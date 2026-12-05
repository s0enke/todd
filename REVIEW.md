# Reviewing todd

todd is a deterministic TDD guard: it allows or denies each edit an AI agent
makes, from test runs, a coverage map and mutation testing. Most changes here
were written under todd's own guard: a red test first, and no surviving mutant
on the changed lines ([CONTRIBUTING.md](CONTRIBUTING.md)). Spend the review on
what the guard can't see.

Read before judging a design: [CLAUDE.md](CLAUDE.md) (working rules),
[CONTEXT.md](CONTEXT.md) (terms: last green, dirty test, amber, mutant …),
[docs/decisions.md](docs/decisions.md) (one row per decision, `Qnn`) and
[docs/adr/](docs/adr/). Don't restate them; cite the `Qnn` or ADR a change
breaks.

## Severity

todd's bugs are verdict bugs, so rate by the verdict's direction:

- **False allow** (todd lets an edit through unjudged, fails open): at least
  Medium when reachable. The worst bug a change can add.
- **False block** (todd denies a legitimate TDD step, fails closed; label
  `false-block`): Medium when reachable.
- Either one is Low while no production path reaches it yet.
- **Flake** (the same edit gets different verdicts): Medium.
- Formatting a CI linter enforces: at most Low, never a Fail on its own.

## Look for

- **Red tests that can't tell a wrong implementation apart.** Each new case
  should fail against the stub for the intended reason. For each plausible
  wrong green (a dropped filter, a swapped order, a skipped check, an ignored
  input), some case must fail. Name the mutant a missing case would leave
  alive: todd's rule is no new pass-2 mutants (CLAUDE.md). Flag partial
  comparisons (a subset of fields, `strings.Contains` on a prefix, a `len`
  check) where the whole value can be compared.
- **Discarded failure signals.** An ignored error, `ok` flag or problem string
  on a path that feeds a verdict, or code that reads every error as one
  meaning (any read error as "new file"). Say whether it fails open or closed.
  An error, a missing file, an unknown answer or a timeout must lead to the
  judged path or a `todd-error`, never to an allow (Q101). A mutant that timed
  out under load is not a kill (Q109).
- **Fast paths that aren't complete.** A shortcut that allows without a run
  must cover everything the edit does. Look for what rides along unchecked: a
  var initializer, an `Example` or `Fuzz` that go test runs, an alias that puts
  a method on an old type, a file outside the searched dir.
- **Incomplete search sets.** When code decides "nothing uses X" or "what
  changed", check that the set holds every case:
  - test packages imported from other dirs (Q93);
  - deleted files and packages, in a stored map too;
  - gitignored, embedded and non-code files;
  - the last green, not git HEAD
    ([ADR 0011](docs/adr/0011-last-green-instead-of-git-head.md)).
- **Unit identity.** A test unit is package plus name. Code that matches by
  name alone mixes up same-named tests in two packages.
- **Non-determinism.**
  - Output, argv or a cache key built in map iteration order (append, then sort,
    leaves a mutant that dies by chance; use `slices.Sorted(maps.Keys(…))`).
  - Fixed time bounds in tests, which flake on the loaded guard machine.
- **Matching on text** (tool output, error messages) where a structured source
  exists: exit codes, JSON events, AST or type information. If text is the
  only source, it must be recorded as debt in `docs/decisions.md`.
- **Host assumptions.** Tools run through the exec prefix (`TODD_EXEC`,
  Docker). Flag a host call to `go`, `php` or a tool the container should run.
- **Language knowledge in the core.** `check`, `judge` and the verdict
  packages stay language-neutral and reach adapters only through
  `internal/lang` interfaces. Flag:
  - Go or PHP facts outside `internal/lang/<adapter>`;
  - argv edits to an adapter's commands from other packages;
  - an empty selection that means "all" in one adapter and "none" in another;
  - one more place that decides which package owns a file (see the
    [modularity reviews](docs/modularity-review/)).
- **Cause codes.** Every verdict carries a code from Q54's list
  ([ADR 0002](docs/adr/0002-cause-codes-lead-deny-reasons.md)). A new code
  needs its Q54 entry. Code compares causes, never the prose.
- **Guard cost.** Work added to every check that matters only in rare states:
  an eager map load, an extra tool run or listing.
- **Tests coupled to the wrong thing.**
  - Expected verdicts live only in the corpus catalogue
    ([ADR 0003](docs/adr/0003-verdicts-only-in-the-catalogue.md)), not in hook
    or plumbing tests.
  - Tests above an adapter don't match its argv.
  - Real tools run only in each adapter's contract suite (Q100).
  - A new test brings its own fake instead of changing a shared one
    (CLAUDE.md).
  - A corpus scenario or wiring test must reach the path its intent names,
    and must not have passed before the change.
- **Docs that claim more than the code.** Check each claim in a new or amended
  `docs/decisions.md` row, doc comment, corpus intent or test name against the
  code. A known gap belongs next to the claim. A changed rule amends its `Qnn`
  row in the same PR; a new term goes in `CONTEXT.md`.

## Not findings here

- "Add a test for this line": the guard already demanded one. Ask only for a
  case that kills a named mutant or reaches a named path.
- Error handling, options or abstractions for cases that can't happen
  (CLAUDE.md: simplicity first). A `v, _ :=` is fine when the zero value fails
  closed and a comment says so.
- Work split into micro-steps: a red test, a stub, a prefactor or "not wired
  yet" is expected mid-branch. Judge whether the branch's last commit
  finishes it. A false allow already reachable is still a finding.
- A finding already raised on an earlier commit of this branch, when this
  commit neither touches its code nor makes it newly reachable: one line
  ("still open: … from <sha>"), not a new finding.
- A commit of gopls or rf output that landed outside the guard: CLAUDE.md asks
  for those tools.
- Duplication between tests: each new test gets its own fake on purpose.
- Long `docs/decisions.md` rows, and terse comments that cite an issue or `Qnn`.
- Large timeouts (`TODD_DEADLINE`, hook timeouts): sized for todd's own
  mutation runs (Q56).
- The shell wrapper around mutago and argv plumbing in pass one: known debt
  (#400). Flag new coupling there, not its existence.
- Commits without AI co-author lines: deliberate.
