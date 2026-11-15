# Removing redundant scenario tests without losing mutation score

Question (2026-11-15, for #374 and #420): how can todd find and remove redundant tests from its slow scenario tests (corpus, plumbing, e2e: ~290 root tests, ~92 % of serial suite time) while keeping what they detect, measured by mutation score? Today each test is thinned by hand: find its "unique pin", move it into a unit test, delete the test.

Method: a deep-research run (6 search angles, 22 sources fetched, 83 claims, the top 25 put to a 3-vote adversarial check: 23 confirmed, 2 refuted). Almost all evidence is Java (PIT, MuJava, Descartes) or C (SIR), 2009–2021; none is about Go.

**Short answer:**

- **Reduce on killed mutants, not on coverage.** Coverage-preserving reduction loses killed mutants: a median of 3.5 %, up to 20.5 %. Reduction on killed mutants keeps the score exactly, at reduction time.
- **Add covered statements as a second requirement (SMAR).** It keeps both coverage and score, for ~2.7 pp less size reduction than mutants alone.
- **The algorithm barely matters.** Greedy set cover, HGS, GRE and exact ILP land within ~5 pp of each other. At ~290 tests, exact ILP is cheap.
- **The cost is the matrix.** Reduction needs every killer of every mutant (no stop at the first kill), but only over the tests that cover each mutant, which todd's coverage map already gives.
- **Coverage from scenario tests says little about what they pin.** Pseudo-tested methods (covered, but no test fails when the body is gutted) are about three times as common under system tests as under unit tests.
- **Moving a unique check down works**, as carving unit tests from system tests shows, with known gaps.

## Findings

- **Coverage-based reduction loses score; mutant-based keeps it** (high, 3-0).
  - Shi et al. (FSE 2014), 18 Java projects, 261,235 tests: greedy on statement coverage cut size by a median of 62.9 % and lost a median of 3.5 % (max 20.5 %) of killed mutants. On killed mutants: 0 % lost at a median 51.0 % cut. ([FSE 2014](https://mir.cs.illinois.edu/gyori/pubs/fse14reduction.pdf))
  - Zhang et al. (ISSRE 2011), 19 versions of 4 JUnit programs: coverage-based reduction removed 12.5–65.5 % of tests and lost 1.47–5.33 % of killed mutants on average. ([ISSRE 2011](https://personal.utdallas.edu/~lxz144130/cs6301-readings/zhang-issre11.pdf))
  - Nemo (ICSE 2018): optimal suites with full statement coverage still lost faults in 4 of 5 programs (Grep: 746 tests, 54 faults → 59 tests, 36 faults). ([Nemo](https://seal.ics.uci.edu/publications/2018_ICSE_Nemo.pdf))
- **SMAR: statements plus killed mutants** (medium, 3-0, single source). Median size reduction 48.3 % vs 51.0 % for mutants alone. Mutants alone lost up to 14.9 % of statement coverage (median 2.1 %). Zero loss holds on the reduced version only; the suite drifts as the code changes. (FSE 2014)
- **Algorithm choice** (high, 3-0). Shi et al.: Greedy, GE, GRE, HGS and ILP (CPLEX) differ by at most 5.26 pp. Zhang et al.: 65.13 (Greedy), 65.49 (HGS), 65.52 (GRE), 65.52 (ILP); technique p ≈ 0.999 in the ANOVA, while granularity and criterion were significant.
- **Exact optimisation on the kill matrix** (medium, 3-0). Nemo with a 5 % size budget kept 37 of 746 Grep tests and all 54 faults. In-sample: the same mutants are optimised and measured.
- **The matrix** (medium, 3-0, single source). Regression mutation testing (Zhang et al., ISSTA 2012) uses four states per cell: unknown, not reached, reached but not killed, killed. An exact score needs one kill per killed mutant; removing tests safely needs every kill cell, or a rerun of the kept tests on mutants whose only known killer goes. Running only the tests that reach the mutated statement cut executions from >5 M to ~0.02 M (Barbecue) and ~33.4 M to ~93 K (Commons-Lang); those are the best cases, others drop ~5x (JDepend, Jaxen) to ~87x (Joda-Time). ([ISSTA 2012](https://userweb.cs.txstate.edu/~rp31/papersSSE/regrMuteTest.pdf))
- **Dynamic subsumption shrinks the mutant side** (high, 3-0). A subsumes B for test set T if some test kills A and every test that kills A also kills B; keeping one mutant per group keeps the score for T. It depends on T, so recompute after each round of deletions. Static subsumption by symbolic execution was impractical (Kurtz, Ammann, Offutt 2015). ([Parsai & Demeyer](https://ar5iv.labs.arxiv.org/html/1809.02435), [Kurtz et al.](https://static.aminer.org/pdf/20170130/pdfs/sigsoft/kzosn6qxipvywdr2rouveghmpbaw7qnt.pdf))
- **Pseudo-tested code** (high, 3-0; one claim 2-1). Niedermayr et al. (2016), 14 Java projects: 35.48 % of covered methods pseudo-tested under system tests, 11.41 % under unit tests (confounded: different projects). Vera-Pérez et al. (EMSE 2019), 21 projects: 9 % of 28,808 methods, 1–46 % per project. Industrial case (AST 2021): 14 %. ([2016](https://arxiv.org/pdf/1611.07163.pdf), [EMSE 2019](https://arxiv.org/pdf/1807.05030), [Descartes](https://ar5iv.arxiv.org/html/1811.03045), [AST 2021](https://ar5iv.arxiv.org/html/2103.08480))
- **Extreme mutation as a cheap first pass** (medium, 2-1/3-0). Descartes (body removal, fixed return values) needs 5.5–20x fewer mutants and 1.6–23x less time than operator-level PIT, but it is a weaker target. The timings stop at the first kill, so they are not a full matrix.
- **Carving checks down** (medium, 3-0/2-1). Elbaum et al. (TSE 2009), Siena: carved differential unit tests replayed in ~2 % of the system suite's time; most carved suites (depth k ≥ 1) found as many seeded faults. One version was missed at k = 1 (needed deeper heap state); per-test detection mostly >90 %, not 100 %. Oracles are differential (recorded results), one artefact. ([Carving](https://www.cs.uoregon.edu/events/icse2009/specialSessions/Carving%20and%20Replaying%20Differential%20Unit%20Test%20Cases%20from%20System%20Test%20Cases.pdf))
- **Mutation vs coverage as the criterion** (low, 2-1). Weak evidence that mutation score tracks defect density better than coverage (Tengeri et al., 4 projects, no significance test); Papadakis et al. (ICSE 2018) find only a weak link once suite size is controlled.

## What fits todd (synthesis, not tested by any source)

1. **Requirements:** the mutants the scenario tests kill, plus the statements they cover as a check (SMAR). Unit tests count too: their kills meet requirements, so a scenario test is redundant when unit tests and other scenario tests meet all its requirements.
2. **Data:** the coverage map (which tests reach each mutant) and a **complete** kill matrix over those covering tests: pass 2 without stopping at the first kill, unit tests included. Optionally collapse mutants by dynamic subsumption.
3. **Algorithm:** exact ILP or greedy set cover over ~290 tests.
4. **A test's unique pin** is the requirements only it meets. Carve each into a unit test (today's hand method), then delete the tests whose unique set is empty. Recompute after each round.
5. **Cost:** one full matrix run over the covered mutant × test pairs, plus a rerun per deletion round. Not measured for todd; on the guard host it would be a long run, so measure a sample first.

**Risks:** flaky or nondeterministic kills corrupt cells (run cells twice or drop unstable ones); order-dependent tests change kill sets; wiring checks no mutant reaches (hook, CLI, exit codes, the exec prefix) must stay as requirements of their own, one wiring test per path as CLAUDE.md asks; equivalent or unkilled mutants say nothing about a test's value; zero loss is in-sample and drifts; carved oracles may be shallower than the scenario tests'.

## Spike on todd: a complete kill matrix for internal/judge (measured, 2026-11-15)

Local Docker, mutago v2.10.37 with todd's config, a busy machine (load 12–44 on 4 cores), so times are pessimistic.

- **Mutants:** 91 of judge's 181 (every second one): 80 killed, 2 survived, 9 don't compile. The survivors are `judge.go:45` `MaxListed = 10` → 9 / 11: a const has no coverage block, so no unit is selected, and judge's tests use it symbolically.
- **Covering units per mutant:** median 10, max 45 (16 sampled root units: median 5, max 15).
- **Cost:** 382 go test calls, 72 min summed, ~45 min wall. Non-root ~25 s per mutant; root (16 units) ~21 s per mutant. No timeouts (every call had `-timeout` = 3× the units' time, ≥ 60 s).
- **Key result:** judge's own unit tests kill **80 of 80** killed mutants. All 41 mutants a sampled root unit kills are also killed by a judge unit test. All 16 sampled root units (7 corpus, 3 checkpoint, 3 plumbing, 3 e2e) have **zero unique kills** on judge's mutants. This covers judge only: root units also pin golang, runner, check, mutation and others.
- **Extrapolation:** judge with all ~90 covering root units ≈ 4 h on the remote runner; all 2988 production mutants ≈ 3–4 machine-days. An offline batch job, not part of the guard.
- **Findings on the way:**
  - The e2e units can't be measured: the hook starts `todd check` as a grandchild, and the runner drops `GOCOVERDIR`, so judge's counters never arrive. The same blind spot is in todd's own coverage map.
  - A real run needs `-vet=off` (as mutago runs): go test's default vet stopped judge's own test build on one mutant, which first made a root unit look like its only killer.
  - Mutants with no coverage block (consts, types) need a fallback: run the package's own tests.

**Cheaper order (inference):** a root unit's kill is unique only on a mutant no non-root test kills. So run the non-root tests first, and the root units only on the mutants they leave alive. For judge that set was empty, so no root run would have been needed. That is pass 1 / pass 2 again, without the stop at the first kill.

## Caveats and open questions

- No claim about Go survived, and no open-source minimization tool for Go was found: Go-specific costs are unknown.
- Industrial experience (Google, Facebook, Microsoft), test smells and assertion-free tests had no surviving claims.
- Several findings rest on one source (SMAR, the RMT matrix costs, carving on Siena).
- **Refuted:** reducing against dominator mutants alone keeps the full score (1-2); method coverage is valid only for unit tests (0-3).
- **Open:**
  - What a complete kill matrix over the covering tests costs for todd's root tests, and whether todd's own pass 2 can record it (no stop at the first kill).
  - How to state wiring and contract checks as requirements, so a reduction cannot delete the last test of an integration path.
  - How fast a reduced suite drifts, and how often to rebuild the matrix.

Related: #374, #420, #377, [equivalent-mutants.md](equivalent-mutants.md), [exact-pruning-survivors.md](exact-pruning-survivors.md), [remt-regression-mutation-testing.md](remt-regression-mutation-testing.md).
