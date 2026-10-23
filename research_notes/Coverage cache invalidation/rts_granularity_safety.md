# RTS research: granularity and safety of invalidating per-test dependency/coverage data

Primary sources read in full text (PDF → text): Ekstazi ISSTA'15, HyRTS ICSE'18, STARTS-study FSE'16, Rothermel & Harrold TOSEM'97, Yoo & Harman survey (preprint copy), iJaCoCo ASE'24. Only abstracts/secondary snippets were available for Harrold et al. OOPSLA'01, Chianti, Engström et al. 2010 and Bible et al. 2001; claims about them are marked.

Source URLs used below:
- Ekstazi: Gligoric, Eloussi, Marinov, "Practical Regression Test Selection with Dynamic File Dependencies", ISSTA 2015 — https://users.ece.utexas.edu/~gligoric/papers/GligoricETAL15Ekstazi.pdf
- HyRTS: Zhang, "Hybrid Regression Test Selection", ICSE 2018 — https://lingming.cs.illinois.edu/publications/icse2018.pdf
- STARTS study: Legunsen et al., "An Extensive Study of Static Regression Test Selection in Modern Software Evolution", FSE 2016 — https://mir.cs.illinois.edu/marinov/publications/LegunsenETAL16StaticRTS.pdf
- RH97: Rothermel & Harrold, "A Safe, Efficient Regression Test Selection Technique", TOSEM 6(2), 1997 — https://www.cs.purdue.edu/homes/xyzhang/fall07/Papers/p173-rothermel.pdf
- Yoo & Harman survey (preprint, header says 2007; published STVR 22(2) 2012) — https://www.cse.chalmers.se/~feldt/advice/yoo_2010_regression_testing_survey.pdf
- iJaCoCo: Wang, Wang, Nie, "Efficient Incremental Code Coverage Analysis for Regression Test Suites", ASE 2024 — https://arxiv.org/pdf/2410.21798
- Go command docs (test caching) — https://pkg.go.dev/cmd/go

## Ekstazi: why file/class granularity, how it compares with finer granularity, how it detects changes

### Takeaway
Ekstazi records, per test entity, the *files* (class files plus any files opened, even ones that didn't exist) it touched, along with their checksums. A test is rerun only if one of those checksums changed. File granularity selects more tests than method/edge-level RTS, but it was faster end-to-end, because finer granularity makes analysis (diffing old and new versions) and collection expensive, and *safe* fine-grained RTS needs extra data (overriding, field accesses).

### Cited Findings
- Terms: *selection granularity* (the unit tests are tracked and selected at: test method or test class) vs. *dependency granularity* (the unit changes are detected at). Ekstazi uses files/classes for dependency granularity and either methods or classes for selection granularity (§2) — [Ekstazi](https://users.ece.utexas.edu/~gligoric/papers/GligoricETAL15Ekstazi.pdf)
- Why naive method-level is unsafe: "An RTS technique that just intersects methods that are in the set of dependencies with the changes … is unsafe". Examples: (a) adding method `D.m` that overrides `C.m`: a naive intersection selects nothing, but t2's outcome can change, since it depends on the *absence* of `D.m`; (b) changing the value of a final field read by an unchanged method needs collected field accesses (§2) — [Ekstazi](https://users.ece.utexas.edu/~gligoric/papers/GligoricETAL15Ekstazi.pdf)
- So safe method-level RTS has to collect more than the methods it used (slower collection, more tests selected) and needs "sophisticated, expensive comparison of the old and new revisions" (slower analysis). Class-level can be safe "by simply collecting all used classes" and checking only the new revision. Classes alone aren't safe when tests depend on external files, "hence Ekstazi uses files as dependencies" (§2) — [Ekstazi](https://users.ece.utexas.edu/~gligoric/papers/GligoricETAL15Ekstazi.pdf)
- Superclass rule: a test that depends on D also depends on every superclass of D (§2) — [Ekstazi](https://users.ece.utexas.edu/~gligoric/papers/GligoricETAL15Ekstazi.pdf)
- Analysis phase: for each test entity, check whether the checksums of all its used files are still the same. No diff of old vs. new versions and no old version needed. An executable can stay the same when the source changes (local variable rename, syntactic sugar), and it can change when the source doesn't (compiler change). New tests with no dependency info are always selected (§3.1) — [Ekstazi](https://users.ece.utexas.edu/~gligoric/papers/GligoricETAL15Ekstazi.pdf)
- Collection: records files that were read or written, plus files whose access was *attempted* but that didn't exist ("if those files are added later, the behavior can change"). Instrumented points: start of constructor, start of static initializer, start of static method, static field access, class literal use, reflection invocations, invokeinterface. Instance methods aren't instrumented, because the object's construction already captured the class. Dynamically generated classes aren't tracked. Dependencies collected in the constructor and setUp are appended to each test method (§3.3) — [Ekstazi](https://users.ece.utexas.edu/~gligoric/papers/GligoricETAL15Ekstazi.pdf)
- Smart checksum: computed from bytecode, so it already ignores some source changes (`i++` vs `i+=1`). Optionally it also ignores "compile-time annotations and other debug info" (e.g. a blank line changes line-number debug info). Trade-off: slower A/C phases, faster E phase. Caveat: tests that observe line numbers (e.g. through exceptions) could change (§3.5) — [Ekstazi](https://users.ece.utexas.edu/~gligoric/papers/GligoricETAL15Ekstazi.pdf)
- Smart-checksum results (Fig. 7, 9 projects): avg test methods selected 17% → 13%, AEC time 60% → 54%, AE time 45% → 41% of RetestAll. It sometimes slows things down when no revision changes only debug info. Further possible improvement: ignore annotation order (§4.4) — [Ekstazi](https://users.ece.utexas.edu/~gligoric/papers/GligoricETAL15Ekstazi.pdf)
- Safety claim: "Ekstazi technique is safe for any code change and any change on the file system", argued (not formally proven) from the proven safety of class-dependency RTS (Skoglund & Runeson) and file-dependency partial builds (Christakis et al.). Formal proof is left as future work (§3) — [Ekstazi](https://users.ece.utexas.edu/~gligoric/papers/GligoricETAL15Ekstazi.pdf)
- Determinism assumption: Christakis et al.'s proof assumes "code behaves deterministically (e.g., there is no network access)" (§7). Flaky/non-deterministic tests: Ekstazi collects dependencies for a single run and only guarantees selection if one of *those* dependencies changes, "the common approach in RTS" (§5) — [Ekstazi](https://users.ece.utexas.edu/~gligoric/papers/GligoricETAL15Ekstazi.pdf)
- Not handled: non-file dependencies (databases, web services) (§7) — [Ekstazi](https://users.ece.utexas.edu/~gligoric/papers/GligoricETAL15Ekstazi.pdf)
- Headline numbers: 615 revisions of 32 projects, ~4.94M LOC. Average test entities selected 14%. AEC (online) time 68% and AE time 53% of RetestAll. Long-running suites: 46% / 34%. All slowdowns were on short-running (<1 min) suites; AEC ranged 9%–138% (Fig. 4, §4.3) — [Ekstazi](https://users.ece.utexas.edu/~gligoric/papers/GligoricETAL15Ekstazi.pdf)
- Selection granularity (Fig. 8): method selection avg 13% selected, AEC 87%, AE 61%. Class selection avg 14% selected, AEC 77%, AE 59%. Conclusion: class selection "should be the default" (§4.5) — [Ekstazi](https://users.ece.utexas.edu/~gligoric/papers/GligoricETAL15Ekstazi.pdf)
- Dependency granularity vs. FaultTracer (dependencies on extended-CFG edges, Eclipse-based source diff), 6 projects (Fig. 9): FaultTracer selects 5% of methods but takes 279% of RetestAll time (slower than running everything). Ekstazi selects 14% and takes 76%. FaultTracer's ECFG collection on CommonsMath was stopped after 1 hour. Ekstazi usually selected a superset of FaultTracer's tests; it selected fewer only because of the smart checksum or source changes invisible in bytecode (§4.6, §5) — [Ekstazi](https://users.ece.utexas.edu/~gligoric/papers/GligoricETAL15Ekstazi.pdf)
- FaultTracer limitations listed: no external-file dependencies, no reflection tracking, newly added tests not selected, test-code changes not detected, needs both source revisions (§4.6) — [Ekstazi](https://users.ece.utexas.edu/~gligoric/papers/GligoricETAL15Ekstazi.pdf)
- Sparse collection (collecting every n-th revision) stays safe as long as analysis compares against the last revision whose dependencies were collected; it is just less precise (§5) — [Ekstazi](https://users.ece.utexas.edu/~gligoric/papers/GligoricETAL15Ekstazi.pdf)
- Apache CXF case study: 189 revisions, ~54h with Ekstazi vs ~148h RetestAll (2.74×) (§4.7) — [Ekstazi](https://users.ece.utexas.edu/~gligoric/papers/GligoricETAL15Ekstazi.pdf)

### Inferences
- todd's "invalidate per file" option is Ekstazi's dependency granularity. For Go, "file" would be the `.go` source file (or package) that holds a covered block, plus non-Go files the test opened. Ekstazi's safety argument rests on (1) recording *every* file the test touched, including missing ones, and (2) a deterministic test. Go `-cover` counters only see executed blocks of instrumented packages. They don't record files opened, env vars, or code in packages that weren't instrumented, so per-file invalidation based only on cover data is weaker than Ekstazi's.
- Ekstazi compares *compiled* artifacts. A Go analogue of the "smart checksum" would hash a normalized form (e.g. AST without positions/comments) rather than raw bytes, so whitespace/comment edits don't invalidate anything.

### Gaps
- The formal proof that Ekstazi is safe was explicitly not given. Christakis et al.'s partial-build proof was not read directly.

## Method-, statement/block-level RTS: definition of "safe", assumptions, and which changes break fine-grained safety

### Takeaway
"Safe" (Rothermel & Harrold) means selecting every *modification-traversing* test. That only implies selecting every fault-revealing test under *controlled regression testing* (same environment, deterministic). Fine-grained RTS is only safe with extra machinery for changes outside executed statements: declarations/types, overriding and dispatch (lookup changes), field/constant values, initializers, reflection, deleted code, new switch cases.

### Cited Findings
- Definitions: an execution trace is the sequence of statements executed. Test t is *modification-traversing* iff its traces on P and P′ are nonequivalent, where nonequivalent means different length or a lexicographically different element (whitespace ignored). Goal: tests that "(1) execute code that is new or modified for P′ or (2) executed code in P that is no longer present in P′" (§3) — [RH97](https://www.cs.purdue.edu/homes/xyzhang/fall07/Papers/p173-rothermel.pdf)
- Safe = selects every fault-revealing test. That can't be decided in general, but "under controlled regression testing, the modification-traversing tests are a superset of the fault-revealing tests". So selecting all modification-traversing tests is safe (Theorem 3.1.2.1). Controlled regression testing = "testing P′ under conditions equivalent to those that were used to test P … holding all other factors that might affect program behavior constant" (§3.1.2) — [RH97](https://www.cs.purdue.edu/homes/xyzhang/fall07/Papers/p173-rothermel.pdf)
- Precision limit: selecting exactly the modification-traversing tests is PSPACE-hard. Their CFG-walk algorithm can over-select when the "multiply-visited-node condition" holds, which they believe is rare in practice (§3.1) — [RH97](https://www.cs.purdue.edu/homes/xyzhang/fall07/Papers/p173-rothermel.pdf)
- Declarations: "A change in a variable or type declaration may render a test fault-revealing, even though that test executes no changed program statements other than the declaration" (example: Fortran `Real*16`→`Real*8`). The fix is a "declaration" node at procedure entry that every test entering the procedure traverses. Drawback: "may unnecessarily force selection of all tests". Refinement: track affected variables and select only tests that reach statements referencing them (§3.1.4) — [RH97](https://www.cs.purdue.edu/homes/xyzhang/fall07/Papers/p173-rothermel.pdf)
- Switch/case: an added case can redirect tests that took the default edge, so those tests are selected. A removed case selects tests that traversed that edge (§3.1.4) — [RH97](https://www.cs.purdue.edu/homes/xyzhang/fall07/Papers/p173-rothermel.pdf)
- Empirical conclusions: savings hold even with analysis cost counted. Interprocedural selection saves more than intraprocedural. Savings grow with program size. Some program/change/suite combinations give "little in the way of savings". Effectiveness depends on program structure, the kind of modification, and coverage type (§4.2.4) — [RH97](https://www.cs.purdue.edu/homes/xyzhang/fall07/Papers/p173-rothermel.pdf)
- Survey view: Rothermel & Harrold admitted controlled regression testing "may not be always practical". Non-determinism and time dependencies are hard to control. A safe technique "is not safe from all possible faults; however, it is safe in a sense that, if there exists a modification-traversing test case … it will definitely be selected" (§4) — [Yoo & Harman](https://www.cse.chalmers.se/~feldt/advice/yoo_2010_regression_testing_survey.pdf)
- Survey examples of unsafe fine-grained designs: Bates & Horwitz PDG slicing does not select tests that exercised *deleted* statements, so it is not safe. Benedusi path analysis selects nothing for new/cancelled paths, so it is not safe. TestTube (entities = functions plus variables, types, macros) is safe only if pointer arithmetic is "well-bounded". The cluster technique "sacrifices precision in order to achieve safety" (§4.7–4.11) — [Yoo & Harman](https://www.cse.chalmers.se/~feldt/advice/yoo_2010_regression_testing_survey.pdf)
- Method-level atomic changes (Chianti, FaultTracer, as described by HyRTS): CM = change to a method body. *LC (lookup change)* ⟨X, Y.m()⟩ = a call to Y.m() on runtime type X may now resolve to a different method; generated whenever instance methods are added or deleted. Safe method-level RTS annotates each instance-method dependency with runtime and static receiver types, which costs extra at collection time (§2) — [HyRTS](https://lingming.cs.illinois.edu/publications/icse2018.pdf)
- Field changes "do not need to be traced, since all field changes will reflect in the corresponding method-level changes (e.g., initializer changes) at the bytecode level" (citing Chianti) (§3.1.1) — [HyRTS](https://lingming.cs.illinois.edu/publications/icse2018.pdf)
- Harrold et al. OOPSLA'01 is described as "the first safe regression-test-selection technique that … handles the features of the Java language", including incomplete programs that use external libraries. (Only abstract/secondary text seen; dangerous-edge/JIG details **unverified**.) — [Harrold et al. 2001 (abstract via search)](https://personal.utdallas.edu/~lxz144130/cs6301-readings/harrold-oopsla01.pdf)

### Inferences
- What breaks block-level safety for todd, mapped to Go (inference, not from a Go-specific paper):
  - Package-level `var`/`const`/`type` declarations and struct fields are RH97's "declaration" case. A constant is inlined at the use site (like Java's final-field example in Ekstazi), so no covered block's text changes.
  - `init()` and package-level var initializers are the static-initializer case.
  - Adding or removing a method on a type can change interface satisfaction, type switches and assertions, and embedding promotion. That is the Go analogue of the LC/overriding problem, where a test depends on code it never executed.
  - Reflection, `go:embed`, files and env vars are the external-resource case.
  - Deleted blocks must still invalidate the tests that covered them.
- RH97's fallback (a declaration node that every test entering the procedure traverses) and HyRTS's CH ("file head" change → file-level) are both precedents for todd's plan: "per block, with file/package-level fallback for changes outside function bodies".

### Gaps
- Harrold et al. 2001 full text (dangerous edges in the JIG, exception and library handling) and the Chianti paper itself were not read. Bible, Rothermel, Rosenblum TOSEM 2001 (coarse function-level TestTube vs. fine CFG-level DejaVu) wasn't accessible; its results are unknown here.

## Hybrid RTS (HyRTS): mixing file and method granularity

### Takeaway
HyRTS keeps file-level checksums as the first filter. It computes method-level changes only inside changed files, and treats additions, deletions and class-header changes as whole-file changes. This selected fewer tests than file-level RTS (18.35% vs 27.18%). Going finer (basic blocks) did not pay off. The best variant (HyRTS^F) also pushes instance-method additions/deletions to file level, which removes the need for expensive dispatch tracking.

### Cited Findings
- Algorithm 1: store per-file and per-method smart checksums (debug info stripped). If a file's checksum is unchanged, copy its method checksums forward without analysis. File-level changes are AF (add file), DF (delete file) and CH (change file *head*: interface/superclass changes or recompilation under a newer JDK, "to avoid returning all enclosing methods as changed"). AF/DF/CH select every test that executed the file. For other changed files (CF), compute method-level diffs (§3.1.1, Table 2) — [HyRTS](https://lingming.cs.illinois.edu/publications/icse2018.pdf)
- Method-level change types: add/delete/change static initializer (ASI/DSI/CSI), instance initializer (AI/DI/CI), static method (ASM/DSM/CSM), instance method (AIM/DIM/CIM). AIM/DIM also produce LC changes (Table 2) — [HyRTS](https://lingming.cs.illinois.edu/publications/icse2018.pdf)
- Dependencies are recorded only at the fine level; file-level dependencies are derived offline from them (method A.m() ⇒ file A). Selection is at test-class level, "since test methods can be hard to isolate in practice" (§3.1.2) — [HyRTS](https://lingming.cs.illinois.edu/publications/icse2018.pdf)
- Safety: "basic transformation" (mark coarse element changed when *all* children changed) and "aggressive transformation" (mark coarse element changed when *any* child changed). Theorem 3.1: hybrid RTS via change transformation "cannot introduce new safety issues for dynamic RTS" if each level's RTS is safe. Coarsening only adds imprecision (§3.3) — [HyRTS](https://lingming.cs.illinois.edu/publications/icse2018.pdf)
- Why AIM/DIM → file-level is safe: if adding A.m() affects T, then T must have invoked m() on an object of type A or a subtype. Constructing that object runs A's initializer, so T already depends on file A, and "simply recording file A as changed will be sufficient" (§3.2.3) — [HyRTS](https://lingming.cs.illinois.edu/publications/icse2018.pdf)
- Setup: 2,707 revisions, 32 projects, 124,764,602 LoC total (summed over revisions) (§4.2, Table 3) — [HyRTS](https://lingming.cs.illinois.edu/publications/icse2018.pdf)
- RQ1 basic HyRTS vs FRTS: selected tests 18.35% vs 27.18% (8.83pp). Offline AE time 42.87% vs 54.35% of original (31.60s vs 40.06s, 21.1% faster). Online AEC 53.66% vs 58.67%, but HyRTS is sometimes slower than FRTS online, because method-level dependency collection with runtime receiver types is costly (§5.1) — [HyRTS](https://lingming.cs.illinois.edu/publications/icse2018.pdf)
- RQ2 impact of coarsening each change type to file-level (avg increase in selected-test ratio, Table 4): initializers ≈0–0.41% ("whenever a test accesses a class, it usually also has to invoke the class's static initializer or instance initializer"); ASM 1.09%; CSM 1.53%; DIM 0.54%; AIM 2.14%; CIM 3.68% (highest); full FRTS 8.83%. Method-body changes (CIM/CSM) dominate (§5.2) — [HyRTS](https://lingming.cs.illinois.edu/publications/icse2018.pdf)
- Noise case: reordering two methods in a class file changes the file checksum with no behavioral change (mapdb) (§5.2) — [HyRTS](https://lingming.cs.illinois.edu/publications/icse2018.pdf)
- RQ3 (Table 6 averages): HyRTS^B (adds basic-block analysis for CIM/CSM) selects 20.43%, AE 29.73s (40.33%), AEC 46.41s (62.96%). That is worse online than FRTS (43.25s), and block instrumentation crashed on huge methods (JVM 64KB limit) → fallback rerun-all. Conclusion: "including finer-grained analysis may not be a good direction". Most method-body changes hit the method's first basic block anyway — [HyRTS](https://lingming.cs.illinois.edu/publications/icse2018.pdf)
- HyRTS^F (AIM/DIM → file level, no LC/runtime-type tracking): 20.74% selected, AE 33.38s (45.28%), AEC 35.58s (48.26%). It is never significantly worse than FRTS, and is 16.7%/17.7% faster than FRTS in AE/AEC (§5.3) — [HyRTS](https://lingming.cs.illinois.edu/publications/icse2018.pdf)
- Prior result cited: file-level RTS "may select twice as many tests as method-level RTS on five GitHub Java projects" (citing Ekstazi) (§1) — [HyRTS](https://lingming.cs.illinois.edu/publications/icse2018.pdf)

### Inferences
- HyRTS is close to todd's plan: file checksum gate → finer diff only inside changed files → anything structural (file add/delete, "header" change) goes to file level. The data say most of the precision gain comes from body-level changes (CIM/CSM). Coarsening rarer structural changes (initializers, method add/delete) to file level costs little precision and removes the hardest safety cases.
- A Go "file head" analogue: imports, package-level decls, type/method sets. Block-level for Go would correspond to HyRTS^B, which did *not* pay off over method-level in Java. Go cover blocks are free (already collected), so the collection-cost argument against HyRTS^B may not apply to todd. The Java precision result (block ≈ method) probably still holds.

### Gaps
- No HyRTS data on test-method-level selection or on non-Java languages.

## Static RTS (STARTS study) vs dynamic: safety/precision trade-offs

### Takeaway
Class-level static RTS (class-firewall over a type-dependency graph) had about the same end-to-end time as Ekstazi and was rarely unsafe (reflection was the main cause). Method-level static RTS (call graphs) was slower than RetestAll, less precise, and more often unsafe. Finer granularity did not make static RTS safer.

### Cited Findings
- Setup: 985 revisions of 22 projects. ClassSRTS (intertype relation graph: use + inheritance edges, transitive closure) and MethSRTS (WALA call graphs: CHA, RTA, 0-CFA, 0-1-CFA) compared against Ekstazi — [STARTS study](https://mir.cs.illinois.edu/marinov/publications/LegunsenETAL16StaticRTS.pdf)
- End-to-end time vs RetestAll, averages (Table 2): Ekstazi offline 64.0%, online 68.2%; ClassSRTS offline 62.5%, online 65.3%; MethSRTS 695.3% — [STARTS study](https://mir.cs.illinois.edu/marinov/publications/LegunsenETAL16StaticRTS.pdf)
- Safety/precision vs Ekstazi (violation = |E\T|/|E∪T| or |T\E|/|E∪T|): ClassSRTS unsafe in 0.2% of revisions (2 projects) and imprecise in 33.0%. MethSRTS unsafe in 10.6% (14 projects) and imprecise in 55.7% (§4.2.3) — [STARTS study](https://mir.cs.illinois.edu/marinov/publications/LegunsenETAL16StaticRTS.pdf)
- Causes: safety issues "usually due to reflection and library exclusion". Example: commons-math, a class name built by string replacement and loaded reflectively; both static techniques missed 9 tests that Ekstazi selected. ClassSRTS imprecision comes from dynamic dispatch: static edges that are never executed (§4.2.4, §4.3) — [STARTS study](https://mir.cs.illinois.edu/marinov/publications/LegunsenETAL16StaticRTS.pdf)
- Reasons dynamic RTS can be unsuitable: no prior dependencies on first use, costly collection, real-time systems where instrumentation breaks timing, and non-determinism ("dependencies collected dynamically may not cover all possible traces, leading to dynamic RTS being unsafe") (§1) — [STARTS study](https://mir.cs.illinois.edu/marinov/publications/LegunsenETAL16StaticRTS.pdf)
- Recommendation: keep improving static RTS "at the coarser granularity … (at least at the level of classes if not modules or projects)" (§1) — [STARTS study](https://mir.cs.illinois.edu/marinov/publications/LegunsenETAL16StaticRTS.pdf)

### Inferences
- For todd, static analysis is a candidate *fallback* for changes outside function bodies. On a package-level declaration change, select every test whose covered blocks lie in packages that (transitively) import the changed one, or reference the identifier via `go/types`. That is ClassSRTS-like and was found nearly safe at class granularity. Go has much less reflection-driven class loading than Java, though `reflect` and `go:embed` remain holes.

### Gaps
- The STARTS tool's own docs (github.com/TestingResearchIllinois/starts) were not read.

## Surveys (Yoo & Harman 2012; Engström et al. 2010) on granularity and safety

### Takeaway
Yoo & Harman frame RTS safety as Rothermel's modification-traversing criterion under controlled regression testing, and catalogue techniques that lose safety by mishandling deletions, new paths or pointers. They discuss granularity mostly for prioritization, not selection.

### Cited Findings
- Safety framing and the practicality caveat (porting, non-determinism, time dependencies) (§4) — [Yoo & Harman](https://www.cse.chalmers.se/~feldt/advice/yoo_2010_regression_testing_survey.pdf)
- Technique families listed: integer programming, data flow, symbolic execution, dynamic slicing, CFG graph-walk, textual difference, SDG slicing, path analysis, modification-based (TestTube), firewall, cluster identification, design-based (§4) — [Yoo & Harman](https://www.cse.chalmers.se/~feldt/advice/yoo_2010_regression_testing_survey.pdf)
- Firewall (Leung & White): treating modules as atoms is "very conservative": it selects all modification-traversing tests plus extra ones (§4.10) — [Yoo & Harman](https://www.cse.chalmers.se/~feldt/advice/yoo_2010_regression_testing_survey.pdf)
- Granularity results the survey reports are about prioritization (Elbaum et al.: statement vs function level), per Yoo & Harman §5 and Ekstazi §7. They are out of scope here — [Yoo & Harman](https://www.cse.chalmers.se/~feldt/advice/yoo_2010_regression_testing_survey.pdf); [Ekstazi](https://users.ece.utexas.edu/~gligoric/papers/GligoricETAL15Ekstazi.pdf)

### Inferences
- Neither survey gives a measured block-vs-file comparison for *selection*. The measured comparisons come from Ekstazi (2015), STARTS (2016) and HyRTS (2018).

### Gaps
- Engström, Runeson, Skoglund 2010 systematic review: full text not obtained, nothing from it verified. Bible et al. 2001 (the classic coarse-vs-fine *safe* RTS comparison, cited in Yoo & Harman ref. 4) was not accessible.

## Incremental update of coverage data (closest to todd's problem) and Go-specific work

### Takeaway
iJaCoCo shows that "rerun RTS-selected tests and merge" is *not* enough to keep a coverage map correct. You must also rerun every test that covered any class the selected tests depend on, overwrite those classes' coverage, and union the rest. Correctness reduces to the safety of the underlying RTS. No Go-specific RTS paper was found. Go's own `go test` cache is a coarse, Ekstazi-style file/env-dependency memoization.

### Cited Findings
- Correctness counter-example: if a change removes c2's call into c1, RTS selects only t2, but c1's coverage must shrink. So the selection is expanded to T_sel = all tests depending on any class in C_upd (the classes the RTS-selected tests depend on). Update rule: D′ = {(c ↦ P) ∈ D | c ∉ C_upd} ∪ D_Δ, G′ = {(t ↦ c) ∈ G | t ∉ T_sel} ∪ G_Δ (§4.2–4.4) — [iJaCoCo](https://arxiv.org/pdf/2410.21798)
- Theorem: incremental coverage analysis is correct if the underlying RTS is safe (§4.5) — [iJaCoCo](https://arxiv.org/pdf/2410.21798)
- Per-test coverage rejected: ~76% overhead in their preliminary study. Static initializers and other code executed once per process are recorded only for the first test that runs them, so per-test coverage can be missing (§4.2) — [iJaCoCo](https://arxiv.org/pdf/2410.21798)
- Results: 1,122 versions of 22 repos, avg 1.86× (up to 8.20×) faster than JaCoCo. Built on Ekstazi (class level) (abstract) — [iJaCoCo](https://arxiv.org/pdf/2410.21798)
- Go test cache: caches successful package results in package-list mode when the run "involves the same test binary" and only cacheable flags (including `-coverprofile`) are used. "Tests that open files within the package's module or that consult environment variables only match future runs in which the files and environment variables are unchanged". `-count=1` disables it — [Go cmd docs](https://pkg.go.dev/cmd/go)

### Inferences
- todd keeps a per-test-unit coverage map, which is the design iJaCoCo rejected. The per-process "first test wins" problem applies to Go `init()`, package var initializers and `sync.Once` when several tests share a test binary. A block run once per process would be attributed only to the first test that ran it. Invalidating by block would then miss later tests that implicitly depend on it. This argues for treating init-time code as a package-level dependency of every test in that binary, which matches the "fallback outside function bodies".
- Go's test cache is effectively Ekstazi at package × test-binary granularity (the binary hash covers all transitively compiled code) plus files/env read. It is a deterministic, structured baseline todd could compare against.

### Gaps
- No academic RTS work for Go found (searches for Go/Golang RTS returned only generic or other-language results). Whether Go's `-cover` instruments package-level var initializer expressions was not verified from a primary source.
