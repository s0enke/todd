# Last checked tree: would picking affected tests from a newer map pay?

Question (2026-11-15, grilled for #671): a production edit on a red tree runs its affected tests (run 1) chosen by diffing with git HEAD's coverage map. The coverage-map refresh (run 2) diffs with the latest saved map. Would diffing both with a newer tree save much? That newer tree was first the tree the last allowed verdict left, and after the review the newest map's own tree. The spike was read-only, over the hook metrics from 2026-11-12 00:00 to 11-15 19:35. The scripts live in a scratch dir and were not committed.

**Short answer:**

- **Not worth building now.**
  - Best estimate of its own gain: about 13–36 min in 3.8 days, ≤ 1.2 % of guard time.
  - Upper bound: 109 min, if every repeat could be avoided.
  - Not counted here: #673 (added-only test files) and Q88 (stored results per tree).
- **The first idea was unsafe.** It carried results forward from the last allowed verdict's tree:
  - The map isn't refreshed on red edits, so a diff from a newer tree read against an older map can miss a broken test. Example: edit 1 makes `Total` call `Cap`, and edit 2 breaks `Cap` for `Total`'s input. The diff sees only `Cap`, the map says only `TestCap` runs it, and `TestTotal` isn't rerun.
  - Early-returning runs (red test edits, compile errors) leave reached tests unrun, so carrying their old result forward is wrong.
  - A files-only key would carry results across a toolchain or env change, which Q88 rejected.
  - Only diffing against the map's own tree is sound. That is what Stale already does.
- **Run 2's shared slot is overwritten rarely.** That slot is overwritten by the test-only refactor check's map of the tree before its edit. Of 9 test-only refactor checks, one is followed by a whole-package map rerun with nothing else in between (7.9 min).

## Method

- **Checks:** each `check` line takes the tool runs that ended inside its window. 511 checks, 7 of which overlap. Runs are told apart by argv:
  - the map run is the units helper;
  - run 1 is a units script without `-failfast` after the dirty-tests run, with no `package time` lines.
- **Worktree:** argv holds no paths, so each check was matched to the transcript edit of the same file under the main repo (476/511). Unmatched checks were left out.
- **Cycle:** no HEAD move in that worktree's reflog.
- **Repeat:** a run-1 unit that the previous allowed production check in the same cycle also ran.
- **Minutes are estimates:** the log has no per-unit times, so run 1's time is split over its units by their elapsed time in the latest saved map.
- **Lower bound:** only units that ran none of the edited functions. For edits outside function bodies, also none in the edited package or its importers.

## Numbers

- **Run 1:** 195 production checks, 440 min.
  - First in their cycle: 100 checks, 212 min.
  - Unmatched: 27 checks, 58 min.
  - With a same-cycle predecessor: 68 checks, 170 min (41 of them full repeats, 83 min).
- **Own gain, lower / upper:**
  - body edits (n=35): 12.9 / 60.0 min;
  - edits outside bodies (n=17): 0.1 / 26.5 min, where the fallback reruns the importers anyway;
  - unknown (n=16): 0.2 / 22.9 min.
- **Test-file share** (overlaps #673): 2.4–35.6 min, plus up to 9.6 min in first-in-cycle checks.
- **Run 2:** 9 test-only refactor checks.
  - The next map run was small after 5 of them (0.7 min).
  - It was big after 4 (29.1 min). Three of those came after rebases, branch switches or 90 min of other work.
- **Scale:** 2969 min of check wall time over 511 checks.
  - Production checks: 1054 min, of which run 1 took 440 and the map refresh 324.

## What the log can't tell

- Why a unit was affected.
- Per-unit run-1 times.
- Which units a map run reran.
- Tree changes made outside the guard.
- Edit kind was read lexically from the transcript.
- The map used is from 11-15 and may have drifted.

## Decided (2026-11-15)

Parked as Q96: no ADR, no build ticket. Measure again once #673 and Q88's stored results (#593, #594) have landed.
