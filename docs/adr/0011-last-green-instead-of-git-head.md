---
status: accepted (Q86, 2026-11-12); built by spec #554, tickets #555–#562
---

# todd judges against the last green it verified, not against git HEAD

Until now todd took git HEAD as the base of every check: committed code counted as green (Q57), changed lines came from git (0005), dirty tests were test files that differ from HEAD (Q59), and affected tests came from the map of HEAD (0007). That premise breaks when a project is not "committed and green":
- **Without git** the over-implemented gate lets code through. The PoC measured 15 of 108 corpus verdicts wrong, among them a false allow.
- **An uncommitted start** judges code from before todd ran (3 of 108 wrong).
- **A red or amber start** keeps the gate shut, or decides verdicts the agent's work has nothing to do with.
- **A `git commit`** mid-work silently drops everything before it from the gate.

So todd now judges against the **last green**: the last tree a verdict found green after judging every change since the last green before it. Before there is one, **T0** (the tree before the first transition todd judged) stands in, and code from before T0 is never judged. Git is a tool only: a commit, checkout or reset moves no base, and the hook's verdicts need no repository.

- **A record per project root holds the last green:** each file's hash, the production files' contents, the coverage map of that tree, and the tests failing there. Every check compares the real files with it, so changes no transition made (an editor, a pull, a Bash write) are judged too.
- **The record moves only on a green verdict** that judged every change since the record. A denied step never moves it.
- **A pre-existing failure** (failing at the last green or T0, untouched since) counts toward no result. Superseded by #1703: each failing test counts toward the result (Q120 in `docs/decisions.md`).
- **Changed lines come from an in-process line diff** against the record's contents, plus the adapter's shape (#271) for comment- or format-only changes.

The PoC without todd: with the last green as base, 0 of 108 corpus verdicts change.

## Considered Options

- **Keep HEAD as the base:** simple, and todd's own repo commits at every green, so HEAD is usually close to the last green. Wrong for projects without git, uncommitted starts and mid-work commits (above).
- **An AST diff tool for changed lines** (difftastic 0.72, GumTree 4.1): neither beat the line diff on a line that can hold a mutant. GumTree drops PHP docblocks and gives only character offsets, and difftastic falls back to a line diff on parse errors.
- **Statement fingerprints instead of a diff:** dropped, because a reorder escapes them.
- **Protecting the record against deletion:** not part of this; #115.

## Consequences

- **Supersedes:** Q57's HEAD base, and 0007's "since the last green is since git HEAD for now". Changed lines no longer come from git's diff text, as in 0005.
- **Checkpoints still get a base commit** (before a commit, in CI) and judge against it through the same diff code (#562).
- **A lost or deleted record is a first run:** the tree before that check becomes T0, and the cache fills again step by step. Deleting the record skips the gate once for the changes since the last green; that gap is accepted.
- **Ignore rules stay git's for now.** A PHP project that is not a repository gets `vendor/` classified as code (gap).
- **All rules live in one package `base`,** with unit tests. `check` gets mutant-free wiring only, plus one new corpus scenario (`logic-in-another-file` without git).
- **Speed:** small in todd's own repo (it commits at every green), larger in projects that don't.
