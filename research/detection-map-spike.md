# Detection map: reuse per-test detections across test edits

Question (2026-11-15, grilled for #568 and #374): can todd keep which test detected which mutant, so that a test edit (above all a scenario-test cut) runs no mutant whose answer it already knows? Spike: an offline simulation on the judge kill matrix (`redundant-tests-reduction.md`), plus the hook metrics since 2026-11-12. The scripts live in a scratch dir and were not committed.

**Short answer:**

- **It works in principle.** On a warm map the judge simulation needs 0 mutant runs per root-unit deletion, against 151 s of pass 1 plus about 60 s of pass 2 today.
- **Pass 1 has to fill it, not only pass 2.** mutago doesn't name the detecting test, so pass 1's entries read "detected by package X's tests", valid while all of X's test ids are unchanged. Filled from pass 2 alone, the map saves next to nothing: pass 1 was 942 of the 973 s of after-tree mutant time in the 2026-11-15 13:55 check.
- **Keyed on all production code, it is mostly cold.** 5 of 7 root test-only checks since 2026-11-12 came right after a production edit. In normal TDD a production edit comes before almost every test edit. A per-package build-closure key (allowed by the 2026-11-12 grilling for tests that start no programs) would keep part of it warm; how much is not measured.
- **For the rest of thinning, batching cuts saves more.** The map would save ~4.4 h over ~25–29 cuts, or ~1 h if the cuts are batched. Batching alone (~25 → ~10 checks) saves ~6 h with nothing to build. Decided: batch the cuts, and park the map.

## Grilled (2026-11-15)

- **Term:** detection map (`CONTEXT.md`), not "kill map": "detected" covers confirmed timeouts (Q77).
- **Entry:** for one production state P, test id → mutants it detected (first detector, Q80), plus the mutants no covering test detected; pass-1 entries hold a package's test set.
- **Test id:** the `lang.Shape` hash (Q85) of the test function, plus the shapes of its package's shared test code (helpers, `TestMain`, vars), plus the test-only packages (Q93). The hash ignores comments and formatting.
- **Per mutant, on a test edit:**
  - if an unchanged-id test detected it, it is kept and needs no run;
  - if no covering test detected it, it isn't lost and needs no run;
  - if every unchanged covering test is recorded as not detecting it, only the changed or new tests run on it;
  - otherwise (e.g. its only recorded detector is gone: pass 2 stops at the first failure, Q80, so the others were never tried), the remaining covering tests run as today, minus those recorded as not detecting it. Q89's confirmation follows if it is lost.
- **Holds because** a test edit changes nothing the unchanged tests read. Test-on-test dependence is the accepted gap that remains.
- **Use:** every check that can read it should (deletion / test-edit check, "only a test added" check, pass 1), in small slices.
- **Later idea:** a per-row id for table tests, so that removing a row keeps the other rows' detections.
- **P (decided in Q94: whole production first; closure key #661 after a measurement):** keyed on everything but test code, any production edit makes the whole map cold. The 2026-11-12 grilling (Q1/Q2) already allows a narrower key for a package's tests that start no programs: their test binary's build closure (`go list -deps -test`) plus the files they open. A pass-1 entry "detected by package X's tests" would then stay valid after a production edit outside X's closure. Tests that start programs (root scenarios, `internal/check`) keep the whole-tree key. Not measured: how much of the map such a key keeps warm after the production edits seen during thinning.

## Numbers

| Root test-only check | Total s | Pass 1 wall s | After-tree pass 2 s | Before-tree s | Production edit before it? |
|---|---|---|---|---|---|
| 11-12 14:16 plumbing, deny todd-error | 7207 | 1911 | 4277 | 489 | yes (first one) |
| 11-14 13:32 plumbing, allow | 2982 | 565 | 1365 | 768 | yes |
| 11-14 21:22 plumbing, deny todd-error | 7203 | 927 | 4624 | 0 | yes |
| 11-14 22:54 plumbing, allow | 4572 | 752 | 1883 | 1684 | no |
| 11-15 01:31 plumbing, allow | 1429 | 845 | 47 | 16 | yes |
| 11-15 02:33 e2e, allow | 1162 | 435 | 458 | 13 | no |
| 11-15 13:55 e2e, allow | 1246 | 942 | 31 | 17 | yes |

- After-tree mutant runs were 19,060 of the 25,800 s in total (74 %). That is the map's upper bound.
- Consecutive checks mutated 37–100 % of the same functions (by name).
- The 48 non-root test-refactor allows (13,117 s) get no help: the tests that changed are their own package's.
- **Build cost of the minimal slice:**
  - the slice: test id, store, pass-1 writes and skips, test-only refactor check reads, one root wiring test;
  - ~24–26 guarded edits in 3 PRs;
  - ~1.3–2 h of guard time at the median check times since 2026-11-12, about a day of builder time.
