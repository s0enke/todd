# What exactly does ReMT reuse, why is it safe, and what carries over to todd?

ReMT ("Regression Mutation Testing", Zhang, Marinov, Zhang, Khurshid, ISSTA 2012) is the only scheme found that reuses (mutant, test) cells across program versions with a correctness argument. Earlier notes read only the paper, and called the proof unreachable. This note reads the paper, the tech report with the full proof, and Zhang's 2014 dissertation, looks for code, surveys the follow-up work, and asks what it means for #431 (one outcome per mutant × unit on Q74's exact-tree key) and for reuse across changed trees in Go.

**Short answer:**

- **The full proof is public and short.** The "dead" tech-report link lives on as [lingming.cs.illinois.edu/publications/tr2012a.pdf](https://lingming.cs.illinois.edu/publications/tr2012a.pdf). The dissertation's §4.4.5 repeats it word for word.
  - **What it proves:** Theorem 4.1 says every reused test has an "equivalent execution" on the mapped old mutant.
  - **What it assumes:** nothing is stated. The proof steps rest on determinism, on each test being its own root with no state from other tests, on all behaviour being inside the analysed Java CFG, on a sound static analysis, on one sequential trace, and on statement-level mutants.
  - **Tests together versus alone:** nothing is said, in the paper, the TR or the dissertation.
- **The algorithm reuses per (mutant, test) cell. Cells are U, E, N or K.**
  - **Reuse rule:** a cell is copied from the mapped old mutant when the test covers the mutated node in the new version, existed before, and is not selected by `DReachabilityCheck`.
  - **Dynamic check:** the old coverage *before* the first hit of the mutated node meets a dangerous edge.
  - **Static check:** CFL reachability from the mutated node to a dangerous edge, per test, over the old inter-procedural CFG. It follows calls, and returns into the test's callers.
  - **Dangerous edges:** old CFG edges into syntactically changed statements, or with a changed dispatch label. Granularity is statement and edge.
- **The evaluation** covers 30 revisions of 6 Java projects in full mode: executions −58.8% in total (median −77.3%), time −49.6% (36.4 h → 18.4 h).
  - It ranges from −0.08% (a central class touched) to −100% (unreachable change).
  - There is no split between the static and dynamic checks, no ordering-only baseline, and no unchanged-version run.
- **ReMT's code is not public.** The authors' group says "there is no practical tool support for ReMT" (ICST 2018).
- **Follow-up work gives up safety for simplicity:**
  - **ICST 2018** copies whole test columns after file-level regression test selection. It admits that this is unsafe once a mutant diverges the run. Measured: 0.04% score error and about 370 wrong cells per revision, for 91–92% of cells saved.
  - **Others:** Cachia and Bajada's incremental mutation testing rests on an assumption it admits it breaks. Commit-aware work selects mutants and reuses nothing. Google and Meta rerun.
  - **Flakiness:** Shi et al. (ISSTA 2019) show that the shared determinism assumption fails in practice: 9% of mutant-test pairs have an unknown status.
- **For #431:** on an exact tree, ReMT's dangerous-edge set is empty, so every cell may be reused. The matrix rule (any K → detected; all N → survived; U → run) carries over unchanged.
  - **Company:** ReMT gives no argument. Its own implementation mixes cells from different companies, and its equality check against plain Javalanche found no difference on 30 revisions. That is weak, Java-only evidence for #431's assumption.
- **For reuse across changed Go trees:** `covcache` is ReMT's dynamic check at function granularity (sound, coarser). The static check is missing.
  - **The cheaper sound fill:** record each mutated run's own coverage, which ReMT's Case I argument supports under determinism.
  - **A static fill:** x/tools' call graphs, which are unsound for reflection and `unsafe` and blind to assembly, cgo, children and non-code inputs. It would add the most work exactly where todd's edits land: hub code, the Jaxen-2 case.

Sources, all read 2026-11-07:
- **Paper:** [ISSTA 2012 PDF](https://lingming.cs.illinois.edu/publications/issta2012.pdf), the same size (429,603 bytes) as the [Marinov-group copy](https://mir.cs.illinois.edu/marinov/publications/ZhangETAL12RegressionMutationTesting.pdf) and the Texas State copy the earlier notes used. Cited as "paper §x".
- **Tech report:** [tr2012a.pdf](https://lingming.cs.illinois.edu/publications/tr2012a.pdf), 12 pages, PDF created 2012-06-16. It is the paper plus Theorem 4.1 and its proof on p. 7; a word diff of the two texts shows nothing else new. Cited as "TR p. x".
- **Dissertation:** L. Zhang, *Unifying Regression Testing with Mutation Testing*, UT Austin, May 2014. UT's repository ([handle 2152/25055](https://hdl.handle.net/2152/25055)) and CORE's mirror return 403 (a bot check). Read from the [Wayback capture of 2017-08-16](https://web.archive.org/web/20170816131924/https://repositories.lib.utexas.edu/bitstream/handle/2152/25055/ZHANG-DISSERTATION-2014.pdf?sequence=1). Chapter 4 (pp. 73–109) is ReMT. Its §4.4.5 (pp. 95–98) has the same theorem (numbered 4.4.1) and the same proof, word for word. Cited as "diss. p. x".
- Text was extracted with pypdf. Tables were checked against the extracted text, not against the rendered page.

## Algorithm

### Definitions (paper §2)

- **Mutant execution matrix** (Def. 2.1): a function M × T → {U, E, N, K}.
  - **U:** t has not run on m, so the result is unknown.
  - **E:** t cannot reach the mutated statement, so it cannot kill m.
  - **N:** t runs the mutated statement but does not kill m.
  - **K:** t kills m.
- **A mutant needs only part of its row** (§2.1): one K (the rest may be E, N or even U), or all cells E or N. "Partial" mutation testing stops a mutant at its first kill and leaves U cells. "Full" mutation testing fills every cell. ReMT supports both, and does not need a full old matrix.
- **Inter-procedural CFG** (Defs. 2.2, 2.3): nodes N and edges E. It is made of intra-procedural CFGs, each with one entry and one exit node, joined by invocation and return edges.
  - **Dispatch labels:** "each invocation edge is labeled with a run-time receiver object type to identify dangerous edges caused by dynamic dispatch changes".
  - **Tests are part of the graph:** Fig. 2 includes the test methods' own CFGs. The changed assertion in `test3` (node 40) makes ⟨return, 40⟩ a dangerous edge (§3).
- **Dangerous edges** EΔ ⊆ E of the *old* CFG (Def. 2.4): "edges whose target nodes have been changed to non-equivalent nodes or whose edge labels have been changed". Node equivalence is "syntactic equivalence of the associated statements" (§2.2), found by a DFS over both versions' CFGs, as in Rothermel–Harrold and Harrold et al.'s Java RTS (refs. 17, 34, 37).
- **Node mapping** mapN: N′ → N ∪ {⊥} (Def. 2.5), built by the same DFS. **Mutant mapping** mapM: M′ → M ∪ {⊥} (Def. 2.6): m′ maps to m if their mutated nodes map, and both use "the same mutation operator at the same location".
- **Dangerous-edge reachability** reach ⊆ N × T (Def. 2.7): reach(n, t) holds "iff an execution path of t could potentially go through node n and reach a dangerous edge after n". It is per test: m1 at n4 can't reach a dangerous edge from `test1` but can from `test2` (§3).
- **Partial coverage** trace(t, n) (Def. 2.8): the nodes and edges t covers *before the first execution of n*. trace(t, ⊥) is all of t's coverage.

### Granularity

- **Statements and edges.** Nodes are statements in the example (Fig. 2). The implementation takes intra-procedural CFGs from Sofya and inter-procedural facts (overriding, type hierarchy) from Eclipse JDT (§5).
- **Coverage:** node coverage comes from Javalanche. Edge coverage is assumed to be "available for any system using regression test selection" (§6.5.1, fn. 3).
- **Mutants:** statement-level operators only: "ReMT only works for traditional mutation operators that change statements in methods" (§4.5). Javalanche's four operators are: replace numerical constant, negate jump condition, replace arithmetic operator, omit method calls (§5).

### The static check: CFL reachability (§4.2.2)

- **Labels:** every intra-procedural edge gets e, every dangerous edge d, and call site i's invocation and return edges get (ᵢ and )ᵢ.
- **Two grammars.** `matched` is the balanced-parenthesis language (grammar 1). `dangerous → matched dangerous | (ᵢ dangerous | d` (grammar 2) is "partially balanced": a path may go deeper into calls and never return, as long as it ends on a dangerous edge.
- **Why CFL:** plain graph reachability "would mix invocation and return edges". In the example it would enter the `Account` constructor from `test1`, return to `test3` and wrongly reach n40.
- **Per test, once:** reach(n, t) holds if n lies on an L(dangerous)-path from t's root node. The general dynamic-programming CFL algorithm (Melski–Reps) records every node on a dangerous path, per test. "ReMT does not repeat this static analysis for each mutant-test pair."
- **On the old version** P, not the new one, because EΔ are edges of P.

### The dynamic check, and Algorithm 1 (§4.3, p. 6)

`DReachabilityCheck(EΔ, T′c, m, P, P′) = { t ∈ T′c | trace(t, mapN(nm)) ∩ EΔ ≠ ∅ ∨ reach(mapN(nm), t) }`

- The first disjunct is the dynamic check: t's *old* coverage before it first reaches the mutated node hits a dangerous edge.
- The second disjunct is the static check: from the mutated node, t can reach a dangerous edge.
- If nm has no mapped node, trace(t, ⊥) is used. Then "there must be a dangerous edge before nm", so the test is selected (§4.3.2).

Algorithm 1 in plain words, per mutant m of the new version P′:

1. Set every cell of m's row to U (lines 2–4).
2. `MCoverageCheck`: the tests whose coverage on the *new, unmutated* P′ includes nm (line 5). Every other test gets E (lines 7–8).
3. Keep the covering tests that also exist in the old suite: T′c = Tc ∩ T (line 9). "Exist" means the same test, by identity. A changed test is still an old test, and its change shows up as dangerous edges.
4. Run `DReachabilityCheck` to get Tr, the tests that may be influenced (line 10).
5. For each test in T′c − Tr, copy the old cell matrix(mapM(m), t) (lines 11–12). U cells can be copied too, from a partial old matrix (§4.3.1).
6. Partial mode only: if a copied cell is K, m is done; go to the next mutant (lines 13–15).
7. Run every covering test whose cell is still U (lines 16–18): new tests, influenced tests, and copied U's. Partial mode stops at the first K (line 19).

**Mutation-specific test prioritisation** (MTP, §4.4) orders the remaining tests per mutant by the pair ⟨killed mapM(m) in the old version ? 1 : 0, number of times t covers nm in P′⟩, then by suite order. It is ordering only: it never changes a result. It is the prior art Q68 cites for last killer first.

## Correctness

**What the paper says** (§4.5): "We need to show that for each mutant-test result reused from the old version, the same result would be obtained if the corresponding mutant and test were run on the new version. Intuitively, ReMT is correct as it works similarly to regression test selection … Due to space limitation, we do not show a detailed correctness proof here, but it can be found online." The footnote link (webspace.utexas.edu/lz3548/…/tr2012a.pdf) returns 404, and the Wayback availability API reports no capture of it (its prefix listing was offline). The same file is live on Zhang's Illinois page.

**The theorem** (TR p. 7, Theorem 4.1; diss. p. 96, Theorem 4.4.1), verbatim: "For every mutant m of P′, the influenced test set Tr that ReMT (Line 10) selects from T′c is such that every test t not selected (i.e., t ∈ T′c − Tr) has an equivalent execution on the corresponding mutant mapM(m) of P."

**The proof** is by contradiction: assume some t ∈ T′c − Tr has no equivalent execution.
- **Case I, mapM(m) = ⊥.** Then mapN(nm) = ⊥. If t's old trace covered no dangerous edge, "t would have exactly the same execution trace on P and P′, and thus could not cover nm". That contradicts t ∈ T′c. So the trace hits EΔ, and the first disjunct selects t.
- **Case II, mapM(m) ≠ ⊥.** A different execution must cover changed nodes or edges. There are three sub-cases:
  - (i) *During* the first execution of nm: then nm itself changed, so it has no mapping. Contradiction.
  - (ii) *Before* it: some edge of trace(t, mapN(nm)) is in EΔ, so the first disjunct selects t.
  - (iii) *After* it: some dangerous edge is reachable from mapN(nm), "otherwise the execution of t on m after nm would be exactly the same … (because it does not even have a CFG path leading to the changed nodes or edges)". So the second disjunct selects t.
- **Conclusion:** "ReMT only reuses results that are exactly the same on both versions, and is thus safe."

**What the theorem shows, and what it doesn't:**
- **It is about executions, not verdicts.** It proves that the execution is equivalent. That the copied cell is then right follows only if the same execution always gives the same verdict (inference).
- **Its scope is the copied cells only.** E cells come from the new version's own coverage (step 2). That is the standard argument: execution before nm is the unmutated one.

**Assumptions.** None are stated, in the paper, the TR or the dissertation. These are implicit in the proof's steps (inference unless marked):

1. **Determinism.** "No dangerous edge on the trace ⇒ exactly the same execution trace" holds only if a test's execution depends on nothing but the code in the CFG. Time, randomness, thread scheduling, files, env and network must not matter.
2. **Each test is a root.** reach is computed from "the root node of each test", and the trace is one sequential path n1 … nl. State that earlier tests left in the same JVM is not in the model. Javalanche runs a mutant's tests one after another in one JVM (mutation-result-reuse-source.md, Javalanche). So a reused cell can come from a run where t followed other tests, and be combined with fresh cells from a run of only Tr, in a different company. **The papers say nothing about tests run together versus alone, about test order, or about flaky tests.** The only order discussed is MTP's.
3. **All behaviour is in the analysed CFG.** Native code, child processes and resources (files, config) are outside the model. Only code changes become dangerous edges.
4. **Sound static analysis.** Sub-case (iii) needs reach to over-approximate every CFG path, including reflection and dispatch. The implementation resolves dispatch from the JDT type hierarchy (§5); reflection is not discussed. "Sound" here is a requirement of the proof, not a property the papers claim for their implementation.
5. **One sequential trace.** Sub-cases (ii)/(iii) split the trace at "the first execution of nm". With threads, code after that point in time can run on another thread, outside the path from nm. The proof doesn't model threads.
6. **Statement-level mutants** (§4.5, stated). A class-level mutant changes the hierarchy, so the CFG of P plus one changed node no longer describes it.
7. **Syntactic node equivalence** finds every behaviour change. A statement that reads a changed constant or field initializer looks unchanged at source level. In bytecode, javac inlines constants, so the change shows there.

**Empirical check:** "our experimental study verified that the incrementally collected mutation testing results by ReMT are the same as (non-incrementally collected) mutation testing results by Javalanche" (§5). That covers 30 revisions, both scenarios, and in partial mode 20 random test orders each. It is evidence that, on these six Java projects, neither stale cells nor changed company flipped a result. The paper doesn't say whether it compared cells or only mutation scores (gap).

## Evaluation (paper §6)

- **Subjects** (Table 4): JDepend (2.7K source + 1.2K test LoC), Time&Money (2.7K+3.1K), Barbecue (5.4K+3.3K), Jaxen (14.0K+8.8K), Commons-Lang (23.3K+32.5K), Joda-Time (32.9K+55.9K). Five recent revisions each, 30 in total. Same-day commits are merged into one revision. 53–3,834 tests, 1,067–36,419 mutants (Table 5).
- **Machine and baseline:** one 8-core i7 at 2.8 GHz, Windows 7. The baseline is Javalanche, which already skips tests that don't reach the mutant and runs mutants in parallel (§5).
- **Full scenario** (Table 5, my sums over its rows):
  - **Executions:** 13.58 M (Javalanche) → 5.59 M (ReMT), −58.8%. Per revision the median is −77.3%. 18 of 30 revisions are above 50% and 12 of 30 above 90%; the paper: "more than 50% on the majority", ">90% on 12 of the 30".
  - **Time:** 36.4 h → 18.4 h, −49.6%. Per revision from −1.05% (Jaxen-2) to −78.85% (Joda-Time-5), median −63.0%.
  - **Preprocessing** (mapping and CFL analysis) takes at most 3 min 33 s (Joda-Time-1).
  - **Worst case:** Jaxen-2 saves 0.08% of executions and runs 1.05% *slower*. An import patch touched every method of `XPathLexer`, "a central class used by nearly all the tests".
  - **Best case:** Time&Money-3 and -4 need 0 executions. The changes were in "two source files that cannot be reached by any tests". Their time still drops only 76.34% (9:18 → 2:12): the rest is Javalanche's fixed cost.
  - **Time doesn't track executions:** time per execution varies, the reachability check costs extra time, and Javalanche's threading and database add their own (§6.5.1).
- **Partial scenario** (Fig. 4a, 20 random orders): the reductions follow the full scenario, and are "slightly greater" on 23 of 30 revisions. The standard deviation across orders is 0–5.33 points. Only box plots are given, no table.
- **MTP over ReMT** (Fig. 4b): a further reduction on 26 of 30 revisions. The standard deviation is 0–24.60 points, and Joda-Time-5 ranges 0.00–72.97% across orders. MTP "can even execute more tests than the original test order". It costs under 1 s per revision for four projects, 2.43 s for Joda-Time and 3.58 s for Jaxen.
- **Not measured:**
  - **Static versus dynamic check:** there is no ablation. Only the example (§3) separates them: of 27 cells, coverage leaves 14 to run, and ReMT's reuse leaves 7 (full) or at most 5 (partial).
  - **Ordering alone:** MTP without reuse versus plain Javalanche. FaMT (ISSTA 2013) studies that later; see Follow-up work.
  - **The same-version case:** no unchanged revision was run. Time&Money-3 and -4 (no test reaches the change, 0 executions) are the closest.

## Implementation

- **No public code found.**
  - **GitHub:** repository searches for "regression mutation testing", "remt" and "javalanche". The hits are a 2023 student exercise (`yellowsub12/RegressionMutationTesting`: a quicksort and its tests), ReSuMo (below), Javalanche itself and forks with nothing but `.gitignore`.
  - **Code search** for `DReachabilityCheck` and for "dangerous edge" in Java finds nothing relevant.
  - **Zhang's accounts:** `lingming` has 17 repositories (forks, PraPR, UniAPR, course code), and `ise-uiuc` has none on mutation reuse.
  - **His publication page** links PDFs for ReMT, no code. FaMT has a "Data" page (see Follow-up work).
- **The paper names the parts** (§5): Javalanche, Sofya for intra-procedural CFGs, and Eclipse JDT for the inter-procedural facts.
- **ReSuMo** (Barboni et al., Solidity, [GitHub](https://github.com/MorenaBarboni/ReSuMo), `main` at `0000ff6`, 2022-11-25) is the only public tool that calls itself "regression mutation testing". It was read from a shallow clone; nothing was built or run. It is *not* ReMT:
  - **Selection is static and file-level.** Checksums plus an import dependency graph pick the contracts to mutate (changed ones, their dependencies and dependants) and the test files to rerun (`src/resume/resume.js`; `resumeContractSelection` and `resumeTestSelection` in `src/mutationRunner.js` L377–L444).
  - **Cells are per mutant × test *file*:** `killers` and `nonKillers` lists, from mochawesome reports (`src/reporter.js` L834–L877).
  - **Mutants of unselected contracts** are copied whole from the baseline, live or killed (`integrateUnchangedMutants`, `src/reporter.js` L916–L963).
  - **A re-tested mutant inherits every old killer.** The old `killers` are merged in and the status is set to `killed` (L887–L903). This holds even if that killer file changed and now passes, so a stale kill can hide a survivor (inference, not run).
  - **A likely bug:** `testFileIsKiller` is set once before the loop over test files and never reset (L832–L873). After the first failing file, every later file counts as a killer (inference).
  - **The paper is unread:** QUATIC 2022, extended in Software Quality Journal 2024, DOI 10.1007/s11219-023-09637-1. Springer redirected to a login, and the UNICAM thesis PDF returned 403.

## Follow-up work

### Zhang's group and close collaborators

**Chen & Zhang, "Speeding up Mutation Testing via Regression Test Selection: An Extensive Study", ICST 2018** ([PDF](https://lingming.cs.illinois.edu/publications/icst2018.pdf)). This is the only follow-up from the group that reuses cells across versions.
- **What it reuses:** whole test columns. Their Algorithm 1 (§III-A) runs regression test selection (RTS) once per revision. For every mutant, a selected test runs, and an unselected test's cell is copied from the old matrix. There is no per-mutant check. New tests are always selected.
- **The RTS tools:**
  - Ekstazi: dynamic, class-file level;
  - STARTS: static class firewall;
  - FaultTracer: dynamic, method level.
  - Static method-level RTS was left out as "both imprecise and unsafe".
- **On ReMT:** "due to the fine-grained analysis and complicated design, there is no practical tool support for ReMT" (§I, repeated in §V). It is not compared.
- **Safety, admitted lost** (§III-B):
  - Ekstazi is safe for regression testing "(unless the code is non-deterministic)". But a mutant may "diverge" the execution into changed code, "making Ekstazi unsafe for mutation testing". This is ReMT's disjunct 2, dropped.
  - The static RTS argument is informal: mutants "usually cannot diverge program execution to the statically unreachable code". STARTS still erred "due to the unsafe STARTS test selection incurred by the use of Java reflections" (§IV-D1).
- **Setup:** 20 GitHub Java projects, 1,513 revisions, PIT 1.1.5 with all 16 operators, full matrices forced, with PIT's full run as ground truth.
- **Errors in full matrices** (Table VI), average per revision:

  | | Wrong cells | Mutation-score error |
  |---|---|---|
  | Ekstazi | 381.93 | 0.0423% (max 0.29%) |
  | STARTS | 356.23 | 0.0364% (max 0.22%) |
  | Copy the whole old matrix, no RTS (Table VII) | 5,919 | 0.2183% (max 3.33%) |

  Matrices average about 4.98 M cells (Table VIII).
- **Savings** (Table VIII): Ekstazi saves 92.07% of cells (78.30% at test level), STARTS 90.80%.
- **Finer is worse** (RQ3, Table IX): method-level FaultTracer is more wrong (448.49 cells, 0.0494%) without a clear gain, because a test's method-level dependencies "may very likely be diverged" by the mutant.
- **Determinism and order:** non-determinism is mentioned only for dynamic dependencies (§II-B). Test order and company are not discussed.

**FaMT: Zhang, Marinov, Khurshid, "Faster Mutation Testing Inspired by Test Prioritization and Reduction", ISSTA 2013** ([PDF](https://lingming.cs.illinois.edu/publications/issta2013a.pdf); also diss. ch. 5).
- **It reuses nothing across runs or versions.** Its history is that of "other mutants … in the same mutation testing task" (§3.2).
- **Prioritisation** is "precise in that it computes exactly the same mutation score". It saves up to 46–47.5% of executions on killed mutants, against a theoretical best of 67.8% (Tables 6–7).
- **Reduction** is "approximate", an under-approximation of the score. It saves about 50% at about 0.50% error (Tables 8–9).
- **This is the "ordering only" comparison ReMT lacks.** On a single version, ordering alone saves about half of the kill runs, never survivor runs: for a survivor, "we must run every test".
- **The support page** lists subject zips and result PDFs, no code. Read from the [Wayback copy](http://web.archive.org/web/20240420060704/https://personal.utdallas.edu/~lxz144130/issta13support.html) of the old UTD path; the paper's own URL and the Illinois URL return 404.

**HyRTS: Zhang, "Hybrid Regression Test Selection", ICSE 2018** ([PDF](https://lingming.cs.illinois.edu/publications/icse2018.pdf)).
- **Not about mutation.** Its Theorem 3.1 is safety for regression test selection only.
- **Selection is at test-class level,** "since test methods can be hard to isolate in practice" (§3.1.2).

**Predictive Mutation Testing, ISSTA 2016** ([PDF](https://lingming.cs.illinois.edu/publications/issta2016.pdf)), as contrast.
- **It predicts instead of reusing.** A classifier trained on old versions predicts killed or survived without running mutants: above 0.90 precision, recall and AUC for 36 of 39 cross-version predictions, 15.2–151.4× faster (Table 2).
- **No safety claim.**

**Shi, Bell, Marinov, "Mitigating the Effects of Flaky Tests on Mutation Testing", ISSTA 2019** ([PDF](https://par.nsf.gov/servlets/purl/10104340)). It reuses nothing, but it is the closest primary source on the assumption ReMT and #431 share.
- **The assumption:** "Mutation testing implicitly assumes that tests exhibit deterministic behavior, in terms of their coverage and the outcome" (abstract).
- **Flakiness without failures:** with no test failure in any run, 22% of statements are covered non-deterministically (Table 1, total). Mutation scores vary by four percentage points on average between repeated runs, and 9% of mutant-test pairs have an unknown status (abstract).
- **Mutant-order dependencies** (§3.2, p. 4): PIT runs all mutants of a class in one JVM, so "test-order dependencies may be present". The risk "may be much higher with mutants than the original code, because a mutation might inadvertently corrupt some shared state".
- **The fix and its cost:** isolating each mutant-test pair in its own JVM costs about 52× per pair (p. 7). Reruns plus isolation cut unknown mutants by 79.4%.

### Other work, 2013–2026

**Incremental mutation testing (Malta).** It carries verdicts over by part of the program, with a theorem whose assumption the method itself breaks.
- **Cachia, Micallef, Colombo, "Towards Incremental Mutation Testing", ENTCS 294 (2013)** ([PDF](http://staff.um.edu.mt/__data/assets/pdf_file/0004/517216/Towards_incremental_mutation_testing.pdf); ScienceDirect returned 403). It does not cite ReMT.
  - **The rule:** mutants are generated only in changed methods, and only tests that call a changed method run. The adequacy of the unchanged part is carried over.
  - **The theorem** (Thm 3.2, p. 6) assumes the changed and unchanged parts "can be tested independently". The paper then says: "Admittedly, this instantiation is naïve since it does not consider the interconnections across methods" (§4).
  - **Numbers:** on Commons CLI it generates 46–91% fewer mutants and saves 88–91% of the time. Survivors *rose* in two of three scenarios, 15 → 51 and 97 → 126 (Table 2).
- **Bajada, Micallef, Colombo, IWPSE 2015** ([PDF](https://www.um.edu.mt/library/oar/bitstream/123456789/30676/1/Using_control_flow_analysis_to_improve_the_effectiveness_of_incremental_mutation_testing.pdf)):
  - **The admission:** "Clearly, this approach does not satisfy our assumption … changed methods might be called from unchanged methods, or unchanged methods may share global variables with changed ones" (§2.1).
  - **The fix and its limits:** it adds callers up to depth d from a static call graph. Polymorphic and runtime-resolved calls are ignored (§4.2).
  - **Speed:** from 0.8× (slower than a full run) to 2.7× (Tables 2–5).

**Commit-aware mutation testing (Papadakis group).** These works select mutants. They reuse no results.
- **Commit relevance is defined by running both versions:**
  - Ojdanić et al., EMSE 2022 ([preprint](https://mpapad.github.io/publications/pdfs/ESE_2021_extension.pdf)), Def. 2;
  - Ojdanić et al., TOSEM 2023 ([arXiv 2112.14566](https://arxiv.org/abs/2112.14566)), Def. 3.1.
- **The numbers:**
  - Relevant mutants range from 0.5% to 47% per commit (EMSE §5.1).
  - **81% of commit-relevant mutants lie outside the changed lines** (TOSEM, abstract and RQ). Diff-only selection misses most mutants a change affects. That is empirical support for ReMT's reachability conditions (inference).
- **MuDelta** (Ma, Chekam, Papadakis, Harman, ICSE 2021, [PDF](https://discovery.ucl.ac.uk/10138491/1/RelevantMutantPrediction.pdf)) predicts relevant mutants from static features: precision 0.63, recall 0.32.
- **Mutant identity across versions:**
  - **Long-standing mutants** (Ojdanić, Papadakis, Harman, ESEC/FSE 2023, [arXiv 2212.11762](https://arxiv.org/abs/2212.11762)) map mutants by git line mapping. PIT is re-executed at each point.
  - **Latent mutants** (Sohn, Soremekun, Papadakis, [arXiv 2501.01873](https://arxiv.org/abs/2501.01873)): 364 of 10,383 live mutants (3.5%) were killed later, within 365 days (Table 3). An old "survived" goes stale through *new tests*, not only through code changes.

**Seshat** (Kim, Jeon, Hong, Yoo, TOSEM 2022, [arXiv 2104.10865](https://arxiv.org/abs/2104.10865)) uses an old kill matrix only as training data. Average F-score 0.83, no guarantee. Its critique of ReMT (§5.4): "if intervals become longer, changes will accumulate, making ReMT increasingly inefficient".

**Dextool mutate** (C/C++, a tool; README and README_ci at [joakim-brannstrom/dextool](https://github.com/joakim-brannstrom/dextool) `32bdcad`, docs only).
- **What it reuses:** per-mutant status in SQLite, for files whose content didn't change. A removed test resets the mutants it alone killed. New tests can re-test all alive mutants.
- **The admission:** "dextool mutate can't 'see' if a test case implementation has changed". The hedge is re-testing a share of the oldest mutants on each run (`oldest_mutants_percentage`).

**Industry: no reuse.**
- **Google** reruns mutation on every review snapshot, on changed and covered lines: "we rerun mutation testing on the new code and report new mutants" (Petrović et al., TSE 2021, §3.2.4, [arXiv 2102.11378](https://arxiv.org/abs/2102.11378)). Its only cache is between version control and build (§2.3).
- **Meta** submits each mutant as a diff through normal CI, with ML test selection (Beller et al., ICSE-SEIP 2021, §III.B, [arXiv 2010.13464](https://arxiv.org/abs/2010.13464)). Against flakiness, a logging statement inside the mutation proves that a failing test reached it (p. 9).

**Reuse within one run** (contrast; nothing is kept across runs):
- **State infection** (Just, Ernst, Fraser, ISSTA 2014): mutants with the same infected state share one execution, for −40% runtime.
- **AccMut** (Wang et al., ISSTA 2017): shares a process while states are equivalent, 2.56× faster than split-stream.
- **MeMu** (Ghanbari, Marcus, [arXiv 2102.11559](https://arxiv.org/abs/2102.11559)): memoises expensive methods, not for methods that call a mutated one, with a determinacy analysis. It gains +18.15%, and "memoizing non-deterministic methods adversely affects the mutation score".

Not read: Commit-Aware Mutation Testing (ICSME 2020; CORE returned HTML, ORBilu failed TLS), Ojdanić's ESEC/FSE 2022 doctoral paper (ACM returned HTML), and ReSuMo's paper.

## What this means for todd

### (a) #431: one outcome per mutant × unit on the exact-tree key

**What carries over directly:**
- **The matrix and the verdict rule** (Def. 2.1, §2.1): a mutant is detected if any cell is K, and survived only if every covering unit's cell is N. A missing cell is U, and only U cells run (Alg. 1, lines 16–18). That is #431's rule as written. ReMT confirms that a partial matrix is enough.
- **E from current coverage** (lines 5–8). todd already does this: pass 2 runs only the units that cover the mutant.
- **No change analysis is needed on an exact tree.** With an empty EΔ, both disjuncts of `DReachabilityCheck` are false for every test, and every old cell may be copied. #431's exact-tree key is ReMT with EΔ = ∅. The proof's Case II then needs only determinism (inference from the proof).
- **Test identity:** a unit is identified by name and must be the same unit. On an exact tree its source is identical by construction.
- **MTP** is already Q68.

**What ReMT says about company: nothing.** Its own implementation mixes companies, though:
- An old cell was observed in a Javalanche run of all covering tests in one JVM. It is combined with fresh cells from runs of only Tr and the new tests (inference from Alg. 1 and Javalanche's driver).
- The authors' check that the results equal plain Javalanche's (§5) found no difference on 30 revisions.
- That is the only evidence, and it is Java with JUnit. It supports, without proving it, #431's choice to record company-independence as an assumption under the accepted gap for order-dependent tests.
- The theorem can't carry it: each test is a root of its own, and state from other tests is not in the model (assumption 2).
- **Against it:** Shi et al. (ISSTA 2019) found "mutant-order dependencies" (state a mutant corrupts for the tests after it) to be a real effect in PIT. They also found 9% of mutant-test pairs flaky even where the plain suite never failed.
  - **What that means for todd:** a cell reused on an exact tree carries the run conditions it was observed under, so a flaky K or N becomes sticky. Q74 already accepts this for whole commands (amber sticks, #301). Per cell, the same holds at finer grain (inference).
  - **The measurement #431 plans** (each pass-2 unit alone versus in its group) is the direct test of this assumption. Neither ReMT nor its follow-ups ran it.

**Cells must be single observations, as todd already plans.** #431's pitfalls 2–3 (only units that ran and reported get a cell; no cells from a run that timed out, failed to build or panicked in `TestMain`) fit Def. 2.1. Such a run has no per-test verdict, so every cell stays U.

**One difference from ReMT.** ReMT copies U cells from a partial matrix (§4.3.1). todd must not store "absent" at all, which amounts to the same thing: absent means U (inference).

### (b) Reuse across changed trees in Go

**What todd already has, in ReMT's terms:**
- **The dynamic check (disjunct 1):** `covcache` records, per unit, the line blocks it ran *alone and unmutated* (`lang.Unit.Ran`; the units helper runs "each top-level test alone with coverage, binaries it builds included", `internal/lang/golang/units.go` L19). `covcache.Stale` marks a unit stale when it ran a changed function body, and stales by package for a change outside bodies.
  - This is disjunct 1 with trace(t, ⊥) instead of trace(t, nm), and functions instead of edges. Coverage before nm is a subset of the whole run, so that is coarser but sound (inference).
  - Go's coverprofile has no order, so trace(t, nm) can't be had from it anyway.
- **The static check (disjunct 2) is missing.** This is the gap mutation-result-cache.md already named; PoC scenario 11 is the case: the mutant opens a path into a changed function.

**Two ways to close disjunct 2:**

1. **Dynamic: record the mutated run's own coverage** (Q68 PoC "fix 1"; with the deps rule it had 0 wrong in the fixture).
   - ReMT's proof supports it. If t's execution on the old mutant covered no dangerous edge *anywhere*, the Case I argument gives an identical execution on the new version, under determinism.
   - This replaces both disjuncts with an exact, per-cell observation (inference from the proof).
   - The catch for Go: coverage counters are per process, so per-unit coverage of a mutated run needs one process per unit. The units helper already works that way, but pass 2 groups units. Running cells alone would also settle #431's company question (inference).
2. **Static: a call graph from x/tools** (v0.52.0, read from source):
   - **CHA** "is sound to run on partial programs, such as libraries without a main or test function", at the price of spurious edges (`go/callgraph/cha/cha.go` L5–L22).
   - **RTA** works from given roots, but its call graph "does not include edges for calls made via reflection" (`rta.go` L53–L56). Only `Reachable` adds exported methods of runtime types. Its handling of `reflect.Value.Call` "isn't perfect" (L190–L210).
   - **VTA** is "sound, modulo use of reflection and unsafe, if the initial call graph is sound", and is marked experimental (`vta/vta.go` L11–L12, L73–L75).
   - **Generics:** CHA and VTA carry TODOs for generic function bodies (cha.go L25, vta.go L57). VTA needs `ssa.InstantiateGenerics`.
   - **External functions:** a function whose `Blocks` is nil has "no Go source code" (assembly, `go:linkname` bodies, cgo), and "clients performing whole-program analysis must handle external functions specially" (`go/ssa/ssa.go` L276–L279).

**What a sound static check would need for Go** (inference throughout):
- **Roots:** the test function plus `TestMain`, every `init` and package-level initialiser of every linked package, and, in a shared process, every test that runs before it (assumption 2).
- **The cheap version:** "some changed function is reachable from the roots" means no reuse for that unit. It is sound but coarse. It loses ReMT's "only after nm" precision: in ReMT's own example, `test2` reaches `withdraw`, whose body changed, so no cell of `test2` could be reused, while ReMT reuses m6–m9 for it.
- **The precise version:** CFL reachability over SSA blocks (IFDS-style tabulation), with panics, `defer` and `recover` edges. That is a real implementation project.
- **Dangerous edges for Go:**
  - Changed SSA bodies, not source text. Constants are folded into instructions there, which covers PoC scenarios 12–13: an inlined const and a var literal.
  - Changed method sets and interface satisfaction, on interface call edges. This is ReMT's label rule, and the reason Q66 still falls back on new methods.
  - Changed `init` code and initialisers.
- **Gaps that remain even with a sound call graph:**
  - **Reflection and `unsafe`:** not covered by VTA or RTA's graph.
  - **External functions:** nil `Blocks` must count as "reaches everything".
  - **Goroutines:** a `go` call is an edge, but "after nm" is not a path once goroutines interleave (assumption 5). Use whole-run reachability, never the before/after split.
  - **Child processes and non-code inputs:** `go run`, binaries a test builds, testdata, embeds, env, time. These have no call edge, and ReMT assumes them away. todd sees Go children only through `GOCOVERDIR` (#118); the rest is #341. A reachable `os/exec` or `os.StartProcess` would have to mean "no reuse".
  - **Flakiness:** ReMT assumes determinism. A reused flaky K is a hidden survivor.
- **A reachability check must include returns.** ReMT's reach(n, t) is about paths from t's root that pass n. After nm, the run can return into t's callers and go on into changed code from there. A check of "changed function reachable from the mutant's function" that follows only callees is weaker than ReMT and unsound (inference from grammar 2).
- **The cheap unsafe alternative is measured.** ICST 2018 copies whole unit columns after selecting the affected tests. That is what reusing cells on `covcache.Stale` alone would be (inference).
  - At file level it was wrong in about 370 cells per revision, a 0.04% score error.
  - At method level (FaultTracer, the closest to `covcache`'s function granularity) it was wrong in 448.49 cells, 0.0494%. For a statistic that is small. For a guard every wrong cell is a hidden survivor or a false block, so it doesn't fit todd's contract (inference).
- **Payoff:** ReMT saved 58.8% of executions on Java libraries with five revisions each. todd's own PoC saved 14–28% with the dynamic rules (mutation-cache-poc.md). Its real edits keep touching `scenario_test.go`, `check.go` and `lang.Shape`, which most units run. That is the Jaxen-2 case (a central class used by nearly all tests: 0.08% saved). So a static check would add the most work for the least gain exactly where todd's edits land (inference).

## Contradictions with earlier notes

- **The proof was not unreachable.**
  - mutation-result-cache.md and mutation-result-reuse-source.md say the tech report is dead and the proof unread. Only the footnote URL is dead. The same file is on Zhang's Illinois page.
  - The dissertation, which returned 403 at UT, is readable from a 2017 Wayback capture.
- **Option b in mutation-result-cache.md is weaker than ReMT.** It treats a kill as stale when a changed function is "statically reachable from M". ReMT's reach is from the test's root through nm, including returns into callers. Callees of M alone are not enough (see (b)).
- **mutation-cache-key.md's gap on Zhang's later work is filled.** It found nothing that survived. ICST 2018 is exactly the "per-test staleness, copy the rest" scheme, measured against ground truth, and admitted unsafe.
- **One addition to mutation-result-reuse-source.md.** It says Def. 2.1 treats a cell as independent of the other tests. That still holds, and ReMT's implementation also *relies* on it: it merges old cells with fresh ones from a smaller company.

## Gaps

- **ReMT's code:** not found. Nothing was built or run.
- **The proof's inputs:** the TR proof shows equivalent *execution*. Whether the authors' equality check (§5) compared cells or only scores is not said.
- **The partial scenario:** only box plots, no per-revision numbers.
- **ReSuMo's paper:** not read (Springer login, UNICAM 403); its code was read, not run.
- **For todd, not measured:**
  - the hit rate of #431, and whether todd's units' outcomes change with their company (#431's "first step");
  - how often a dangerous function is call-graph-reachable from todd's units, which would tell whether a static disjunct 2 could ever pay off.
