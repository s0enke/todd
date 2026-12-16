# Lightweight formal methods for todd's guard state machine and its incremental caches

Scope: which formal and semi-formal techniques would catch todd-style bugs, what they cost, and what industry reports. Two bug classes are in view. One is a broken invariant between the "last green" record and the per-test coverage/detection maps ("the map must hold the record's version of every test it is read for"). The other is cache-key soundness ("an answer may be reused only if every input it used is unchanged"). The pure transition function (green/red/amber × causes) is also in scope.

Note on sources: both fetches of the 2025 AWS CACM/Queue article (Brooker & Desai) returned HTTP 403, so everything from it below comes from search snippets only. The 2014/2015 AWS TLA+ paper was read from the full PDF (MIT course mirror). The text extraction dropped some characters, so garbled passages are paraphrased.

## 1. Model checking specs of the guard's rules (TLA+/PlusCal, Alloy 6, P, Quint, FizzBee): industrial evidence and effort/payoff

### Takeaway
Model-checking a small state-machine spec has the strongest industrial record of any technique here. AWS applied TLA+ to 10 large systems and reported value in every case. Engineers became productive in 2–3 weeks, and specs ran 100–1,000 lines. The evidence is mostly about concurrent and distributed protocols. A single-process rule engine with caches is a smaller target, closer to the "data model with invariants" use AWS also reports.

### Cited Findings
- **AWS (Newcombe et al., tech report version of the CACM 2015 paper):**
  - **Coverage:** TLA+ was applied to "10 large complex real-world systems". In every case it either found "subtle bugs that we are sure we would not have found by other means", or gave enough understanding to make "aggressive performance optimizations without sacrificing correctness". 7 teams were using TLA+ at the time. — [AWS formal methods paper (MIT mirror)](https://6826.csail.mit.edu/2019/papers/formal-methods-amazon.pdf)
  - **Learning curve:** "Engineers from entry level to Principal have been able to learn TLA+ from scratch and get useful results in 2 to 3 weeks", in some cases in their own time and without training. — [AWS formal methods paper](https://6826.csail.mit.edu/2019/papers/formal-methods-amazon.pdf)
  - **Effort/payoff table** (line counts exclude comments) — [AWS formal methods paper](https://6826.csail.mit.edu/2019/papers/formal-methods-amazon.pdf):

    | System and component | Spec size | Result |
    |---|---|---|
    | S3 fault-tolerant low-level network algorithm | 804 lines PlusCal | 2 bugs, plus further bugs in proposed optimizations |
    | S3 background redistribution of data | 645 lines PlusCal | 1 bug, plus a bug in the first proposed fix |
    | DynamoDB replication and group membership | 939 lines TLA+ | 3 bugs, some needing traces of 35 steps |
    | EBS volume management | 102 lines PlusCal | 3 bugs |
    | Internal distributed lock manager, lock-free data structure | 223 lines PlusCal | improved confidence; missed a liveness bug because liveness was not checked |
    | Fault-tolerant replication and reconfiguration | 318 lines TLA+ | 1 bug; verified an aggressive optimization |

  - **DynamoDB bug:** the shortest error trace had 35 high-level steps. The bug had passed through design reviews and code reviews unnoticed. — [AWS formal methods paper](https://6826.csail.mit.edu/2019/papers/formal-methods-amazon.pdf)
  - **Known-bug case:** one engineer spent two weeks learning TLA+ and writing a spec for an algorithm with a known subtle bug. That bug had passed multiple design and code reviews and surfaced only after months of testing. TLC found it in seconds, and then found a bug in the already-reviewed proposed fix. — [AWS formal methods paper](https://6826.csail.mit.edu/2019/papers/formal-methods-amazon.pdf)
  - **PlusCal:** engineers "often find it easier to begin with PlusCal". One S3 engineer wrote two spec versions "over a couple of weeks" and found two subtle bugs. — [AWS formal methods paper](https://6826.csail.mit.edu/2019/papers/formal-methods-amazon.pdf)
  - **Alloy vs TLA+:** AWS evaluated Alloy first and liked its sets-and-relations state model. It found Alloy "not expressive enough for many of our use cases", for example dynamic sequences of nested records, and judged TLA+ "much more expressive". — [AWS formal methods paper](https://6826.csail.mit.edu/2019/papers/formal-methods-amazon.pdf)
  - **Data modeling:** AWS reports TLA+ is "an excellent tool for data modeling", used to design a schema with rich semantic invariants. — [AWS formal methods paper](https://6826.csail.mit.edu/2019/papers/formal-methods-amazon.pdf)
- **AWS 2025 follow-up (snippets only):**
  - Brooker and Desai's CACM article (June 2025, vol. 68 no. 6) surveys TLA+, P, property-based testing, fault injection and event-based simulation at AWS. — [CACM: Systems Correctness Practices at AWS](https://cacm.acm.org/practice/systems-correctness-practices-at-amazon-web-services); [ACM Queue version](https://queue.acm.org/detail.cfm?id=3712057)
  - P has been developed at AWS since 2019. It models designs as "communicating state machines", a mental model familiar to Amazon developers. — [CACM: Systems Correctness Practices at AWS](https://cacm.acm.org/practice/systems-correctness-practices-at-amazon-web-services)
  - As formal methods spread beyond the first teams, many engineers struggled to become productive with TLA+, which motivated P. I did not read the full text, so I have no numbers. — [ACM Queue version](https://queue.acm.org/detail.cfm?id=3712057)
- **Azure Cosmos DB** (Hackett, Rowe, Kuppe; ICSE-SEIP 2023):
  - A concise 390-line client-focused TLA+ spec of Cosmos DB consistency found "a pair of key documentation bugs", which were then corrected in the public docs. — [arXiv 2210.13661](https://arxiv.org/abs/2210.13661v1)
  - It also explained the previously unclear root cause of a 28-day high-priority Azure outage. — [arXiv 2210.13661](https://arxiv.org/abs/2210.13661v1)
  - The findings were documentation and outage-explanation results, not implementation bugs. — [ICSE 2023 SEIP listing](https://conf.researchr.org/details/icse-2023/icse-2023-SEIP/3/Understanding-Inconsistency-in-Azure-Cosmos-DB-with-TLA-)
- **Datadog Courier (2024):**
  - TLC's first run checked 5,515,710 distinct states with no violation of the no-lost-messages property. After a sequencer was added, TLC found a violation. The team judged it acceptable and revised the property rather than the design. — [Datadog: formal modeling and simulation](https://www.datadoghq.com/blog/engineering/formal-modeling-and-simulation/)
  - "We found several bugs by simply thinking through if our implementation was consistent with what was modeled", for example FoundationDB optimistic-concurrency issues, fixed by making transactions idempotent. — [Datadog: formal modeling and simulation](https://www.datadoghq.com/blog/engineering/formal-modeling-and-simulation/)
  - The post gives no effort figures. It says the models are costly to maintain. — [Datadog: formal modeling and simulation](https://www.datadoghq.com/blog/engineering/formal-modeling-and-simulation/)
  - Datadog had earlier used TLA+ to verify idempotency for Husky and to model a replication bug in a cron scheduler. — [Datadog: formal modeling and simulation](https://www.datadoghq.com/blog/engineering/formal-modeling-and-simulation/)
- **Alloy 6:**
  - Adds `var` for mutable signatures and fields, and linear temporal logic with past operators. Signatures and fields without `var` are static. — [alloytools.org Alloy 6](https://alloytools.org/alloy6.html)
  - Unbounded temporal model checking relies on external NuSMV/nuXmv. — [alloytools.org Alloy 6](https://alloytools.org/alloy6.html)
  - Hillel Wayne wrote a first-impressions post at release. Dating the release to about November 2021 is my inference from the post date. — [Hillel Wayne: Alloy 6](https://hillelwayne.com/post/alloy6/)
- **FizzBee:** an alternative to TLA+ with a Python-like (Starlark) spec language aimed at mainstream engineers. It does not translate to TLA+. The only source found is Wikipedia, so this is weak. — [Wikipedia: Temporal logic of actions](https://en.wikipedia.org/wiki/Temporal_logic_of_actions)
- **Quint:** Rust crates exist for model-based testing from Quint specs (`quint-connect`, `#[quint_test]`) and from TLA+/Apalache ITF traces (`tla-connect`). The only sources are the crate docs. — [quint-connect README](https://docs.rs/crate/quint-connect/latest/source/README.md); [tla-connect](https://docs.rs/crate/tla-connect/0.0.4)
- **Decision tables (Hillel Wayne):** a "formal specification" format for branching logic that lets you derive properties such as irrelevance of an input. — [Hillel Wayne: Decision Tables](https://hillelwayne.com/post/decision-tables/)

### Inferences
- **Fit for todd's bugs.** todd's guard is a single-process state machine (states × causes) with persistent caches: the last-green record, the coverage map and the detection map. That is close to AWS's "data modeling with semantic invariants" use and to the small specs in the table (102–939 lines). A TLA+/PlusCal or Alloy 6 model would hold the file tree, record versions, map entries and a nondeterministic edit/test/revert sequence. The invariant "every test read from the map has the record's version" fits that shape well. Small-scope checking of a few files and tests would likely find interleavings like "record updated, map not refreshed, read" quickly.
- **Choosing a tool.** Alloy 6's relational model suits "map keyed by build closure" and "record ⊆ map" invariants. AWS's expressiveness complaint about Alloy (nested records, sequences) matters less for set-shaped cache invariants. TLA+/PlusCal has the larger industrial record. P suits event-driven hooks but has less public evidence.
- **Effort.** Scaling AWS's figures, one engineer could expect about 1–3 weeks for a first useful model. This is extrapolation, not a measured number for a tool like todd.
- **Drift.** The model–code drift problem (section 2) matters more for todd than writing the model. Datadog and AWS both say a model alone does not prove the code follows it.

### Gaps
- I found no published case of model-checking a test-selection or incremental-cache guard, or any single-process rule engine with caches. All the industrial evidence is distributed systems or policy engines.
- I found no defect or effort numbers for P, Quint or FizzBee in industry. The 2025 AWS article might hold P numbers, but the full text returned 403.
- The AWS 2015 CACM final version (as opposed to the tech report I read) may differ slightly in wording or numbers. I did not verify this.
- No effort numbers were found for the Cosmos DB or Datadog specs.

## 2. Keeping model and code in step: model-based testing, trace validation, P runtime checking, deterministic simulation testing

### Takeaway
There are three proven bridges, and each has a mixed record. Generating tests from the model worked where it was applied (MongoDB Realm Sync: 100% branch coverage of the specified algorithm). Checking implementation traces against the spec failed at MongoDB in 2020 but has since succeeded: Inria/Microsoft 2024 found discrepancies in every program they tried, and Datadog FETCh 2026 found a production bug. Deterministic simulation testing is widely praised, but I found no hard bug counts for it.

### Cited Findings
- **MongoDB, "eXtreme Modelling in Practice"** (Davis, Hirschhorn, Schvimer; VLDB 2020):
  - Trace checking of the server's replication protocol, driven by fuzzing and about 300 handwritten JavaScript integration tests, "grew to cost more effort than it was worth" and was cancelled. — [arXiv 2006.00915](https://arxiv.org/abs/2006.00915v1); [Davis blog summary](https://emptysqua.re/blog/extreme-modelling-in-practice/)
  - Model-based test-case generation for Realm Sync succeeded. They enumerated all spec behaviors and generated C++ unit tests, reaching 100% branch coverage of the specified algorithm. — [arXiv 2006.00915](https://arxiv.org/abs/2006.00915v1)
  - The paper attributes the trace-checking failure partly to starting from a complete implementation, whereas the method assumes spec and code are written together. — [arXiv 2006.00915](https://arxiv.org/abs/2006.00915v1)
  - MongoDB later wrote up its conformance-checking work. I did not read that post in detail. — [MongoDB conformance-checking blog](https://www.mongodb.com/company/blog/engineering/conformance-checking-at-mongodb-testing-our-code-matches-our-tla-specs)
- **TLA+ trace validation** (Cirstea, Kuppe, Loillier, Merz; SEFM 2024):
  - Relates program traces to TLA+ specs by reducing the problem to constrained model checking with TLC. — [arXiv 2404.16075](https://arxiv.org/abs/2404.16075v2)
  - The toolkit is a Java instrumentation API, TLA+ operators for relating traces to specs, and scripts that run the checker. — [arXiv 2404.16075](https://arxiv.org/abs/2404.16075v2)
  - Applied to several distributed programs, it found discrepancies between spec and implementation in every case. — [Merz talk abstract, IFIP WG 2.2, 2025](https://www.uni-muenster.de/IFIP-WG22/Web/meeting/Aachen25/merz-abstract.html)
  - TraceLink (OOPSLA 2025) is later work that builds on this; I did not open it. — [TraceLink PDF](https://www.cs.ubc.ca/~bestchai/papers/oopsla25-trace-link.pdf)
- **Datadog FETCh** (Nov 2026):
  - Transpiles TLA+ specs into Rust runtime monitors. Each action in `Next` has its preconditions checked against production telemetry, and a failed precondition means the code has diverged from the spec. — [Datadog: continuous formal spec validation](https://www.datadoghq.com/blog/engineering/continuous-formal-spec-validation/)
  - Overhead was "about 2% CPU" at p90 and memory "below 0.2%" across more than 1,300 pods. Batch checking of "several million placements" took about an hour on one CPU. — [Datadog: continuous formal spec validation](https://www.datadoghq.com/blog/engineering/continuous-formal-spec-validation/)
  - **Bug found:** about a year earlier, a special case had been added that skipped deduplication but still stored conflicting placements (fewer than 0.01% of placements). Two such conflicts were enough to crash backfill during data-loss recovery. Conventional testing missed it because it only surfaced in that rare recovery path. — [Datadog: continuous formal spec validation](https://www.datadoghq.com/blog/engineering/continuous-formal-spec-validation/)
  - **Limitations:** supports only a TLA+ subset; checks preconditions only against the current state; needs instrumentation effort. — [Datadog: continuous formal spec validation](https://www.datadoghq.com/blog/engineering/continuous-formal-spec-validation/)
- **Datadog Courier drift handling:** the team updates the model for big design changes. For routine work it relies on unit, integration and chaos tests, and says judging whether code matches the model "ultimately relies on human judgment". It considered deterministic simulation in CI but found it hard to apply to its Go runtime and multi-binary setup. — [Datadog: formal modeling and simulation](https://www.datadoghq.com/blog/engineering/formal-modeling-and-simulation/)
- **AWS PObserve** (2023): takes structured logs from executions and checks after the fact that they match behaviors the P spec allows, both in testing and in production. — [CACM: Systems Correctness Practices at AWS](https://cacm.acm.org/practice/systems-correctness-practices-at-amazon-web-services) (snippet only)
- **Cedar (AWS), "verification-guided development":**
  - Writes a readable Lean model of each component. Differential random testing (DRT) checks the Rust production code against the model, with "millions of test cases nightly". — [arXiv 2407.01688](https://arxiv.org/abs/2407.01688); [AWS Open Source blog](https://aws.amazon.com/blogs/opensource/lean-into-verified-software-development)
  - Proving validator soundness found 4 bugs. DRT and property-based testing found 21 more bugs across Cedar components at the time of writing (2024). — [arXiv 2407.01688](https://arxiv.org/pdf/2407.01688)
  - A release is blocked unless model, proofs and differential tests are up to date. — [AWS Open Source blog](https://aws.amazon.com/blogs/opensource/lean-into-verified-software-development)
- **Modelator** supports TLC and Apalache for model-based testing in Rust, but its last release is over three years old and it may be stale. — [modelator crate](https://docs.rs/crate/modelator/0.4.2/source/src/lib.rs)
- **Deterministic simulation testing (DST):**
  - TigerBeetle's VOPR is deterministic per seed and Git commit. "One minute of VOPR time is equivalent to days of real-world testing." It injects packet loss, partitions and disk corruption. — [TigerBeetle VOPR docs](https://docs.tigerbeetle.com/about/vopr)
  - Jepsen describes TigerBeetle's control of clock, disk, scheduler and network for reproducibility. — [Jepsen TigerBeetle 0.16.11](https://jepsen.io/analyses/tigerbeetle-0.16.11.pdf)
  - Antithesis generalizes DST at the hypervisor level and is built by FoundationDB alumni. — [Antithesis DST resource](https://antithesis.com/resources/deterministic_simulation_testing/)
  - A 2026 TigerBeetle post contrasts in-process simulation with Antithesis-style external testing. — [TigerBeetle: protocol-aware DST](https://tigerbeetle.com/blog/2026-08-20-protocol-aware-dst)

### Inferences
- **Cedar's approach fits todd's transition function best.** A readable reference model (in Go or a spec language) plus nightly differential random testing is the closest analogue for a pure function. It needs no trace instrumentation, and Cedar's numbers (25 bugs) come from a rule or authorization engine, which resembles todd more than distributed protocols do.
- **FETCh-style checks fit the caches.** Checking an action's precondition and invariant against the current state is cheap and catches drift in production. For todd, the hook would assert "record version == map version for every test read" at read time. That is a runtime-monitor form of the invariant behind the recent false allows/blocks.
- **Start with the model, not after.** MongoDB's lesson applies to a mature codebase. Trace checking bolted onto a complete implementation cost too much. Generating tests from a small model, or a reference model plus property-based testing, was cheaper.
- **Full DST is probably overkill.** todd's nondeterminism is file-system state, tool output and timing, not a network. Faking the runner and file tree with seeded randomness, as todd already does with fakes in unit tests, gives most of DST's benefit.

### Gaps
- I found no quantitative bug counts for FoundationDB, TigerBeetle or Antithesis DST. A "trillion CPU-hours of simulation" figure for FoundationDB came only from a secondary notes page and is unverified, so it is excluded.
- I found no numbers on PObserve's effort or bugs found, because the full 2025 article was not readable.
- I did not read the MongoDB 2025 conformance-checking post in detail.

## 3. Property-based and metamorphic testing of rule engines and caches; stateful PBT (QuickCheck state machines, Hypothesis, Go's rapid)

### Takeaway
Stateful property-based testing is directly available in Go through `pgregory.net/rapid`. Its `T.Repeat`/`StateMachine` API runs random action sequences, checks invariants after every action, and shrinks failures to minimal sequences. That is exactly the shape needed to hit record/map invariant bugs. Industrial evidence comes from AWS: ShardStore's reference-model PBT prevented 16 issues from reaching production, and Cedar's differential testing plus PBT found 21 bugs. Metamorphic testing is established for compilers (EMI). I found no work that uses "cached answer equals from-scratch answer" as a metamorphic relation, although build fuzzing comes close.

### Cited Findings
- **rapid (Go):**
  - `T.Repeat` "executes a random sequence of actions (often called a "state machine" test)". `actions[""]` "is executed before/after every other action invocation" and "should only contain invariant checking code". — [pkg.go.dev rapid](https://pkg.go.dev/pgregory.net/rapid)
  - `StateMachineActions` builds an action map from a `StateMachine` type by reflection. Its `Check(*T)` method runs "after every action and should contain invariant checks". — [pkg.go.dev rapid](https://pkg.go.dev/pgregory.net/rapid)
  - On failure, rapid "presents an automatically minimized version of the failing test case". Failing cases are persisted and rerun. — [pkg.go.dev rapid](https://pkg.go.dev/pgregory.net/rapid); [rapid GitHub](https://github.com/flyingmutant/rapid)
  - `MakeFuzz` turns any rapid test into a target for Go's native fuzzer. — [pkg.go.dev rapid](https://pkg.go.dev/pgregory.net/rapid)
  - The page I read shows v1.3.0 (Mar 30, 2026) but flags it as not the latest version. — [pkg.go.dev rapid](https://pkg.go.dev/pgregory.net/rapid)
- **Hypothesis `RuleBasedStateMachine`:**
  - Rules are decorated functions. Bundles hold generated values for reuse across steps. `initialize` rules run exactly once before any normal rule. — [Hypothesis stateful docs](https://hypothesis.readthedocs.io/en/latest/stateful.html)
  - Preconditions filter out inapplicable rules. `@invariant` runs after every step. — [Hypothesis stateful docs](https://hypothesis.readthedocs.io/en/latest/stateful.html)
  - A failure is printed as "a very short program that will demonstrate the problem". — [Hypothesis stateful docs](https://hypothesis.readthedocs.io/en/latest/stateful.html)
- **Cedar:** DRT and PBT found 21 bugs in Cedar components, including testing "properties against production code that has no analogue in the model". — [arXiv 2407.01688](https://arxiv.org/pdf/2407.01688)
- **Model-based test generation:** MongoDB Realm Sync generated tests from every behavior of a TLA+ spec and reached 100% branch coverage of the specified algorithm. This is the exhaustive cousin of random stateful PBT. — [arXiv 2006.00915](https://arxiv.org/abs/2006.00915v1)
- **AWS ShardStore:** AWS lists property-based testing among its correctness practices, and S3's ShardStore is a named example of lightweight methods. — [CACM: Systems Correctness Practices at AWS](https://cacm.acm.org/practice/systems-correctness-practices-at-amazon-web-services) (snippet only)
- **ShardStore** (Bornholt et al., SOSP 2021):
  - The approach uses executable reference models and property-based testing of random operation sequences. At every step it compares the reference model's key-value mapping with the implementation's ("property-based testing for refinement"), so that "every ShardStore commit can be validated before it reaches production". — [ShardStore poster](https://www.cs.utexas.edu/%7Ebornholt/papers/shardstore-sosp21.poster.pdf); [ShardStore slides](https://www.cs.utexas.edu/%7Ebornholt/papers/shardstore-sosp21.slides.pdf)
  - According to the abstract, the work "prevented 16 issues from reaching production", including subtle crash-consistency and concurrency problems. — [ShardStore paper](https://www.cs.utexas.edu/%7Ebornholt/papers/shardstore-sosp21.pdf); [Murat Demirbas summary](https://muratbuffalo.blogspot.com/2021/10/using-lightweight-formal-methods-to.html)
  - Standard PBT does not explore concurrent interleavings, so concurrency harnesses used stateless model checkers (Loom, Shuttle). — [ShardStore slides](https://www.cs.utexas.edu/%7Ebornholt/papers/shardstore-sosp21.slides.pdf)
  - Caveat: these points come from the abstract, poster, slides and summaries. I did not read the full text, so I have no breakdown of the 16 issues.
- **Metamorphic testing:**
  - In compiler testing, metamorphic testing addresses the oracle problem and complements differential testing when no reference implementation exists. Equivalence Modulo Inputs (EMI) uses "equivalent under a set of inputs" as its metamorphic relation. — [Compiler Testing: A Systematic Literature Analysis](https://arxiv.org/pdf/1810.02718)
  - A 2025 paper applies the approach to GCC/LLVM optimization bugs by comparing original and semantically equivalent transformed programs. — [arXiv 2504.04321](https://arxiv.org/abs/2504.04321)
  - For incremental builds, the nearest work is build fuzzing (incremental vs inferred clean-build dependencies; [Licker & Rice](https://www.cl.cam.ac.uk/~acr31/pubs/licker-buildrules.pdf)). EChecker (2024) detects dependency errors in the incremental setting without costly clean builds. — [arXiv 2404.13295](https://arxiv.org/abs/2404.13295v2)

### Inferences
- **A rapid state machine for todd.**
  - **State:** a fake file tree, fake tests with coverage and detection, and the real `check` / record / map code.
  - **Actions:** edit production file, edit test, add test, delete test, revert, run guard, flip a test's pass/fail.
  - **Model:** a naive oracle that recomputes everything from scratch with no caches.
  - **Invariants, in `Check` or `actions[""]`:** (a) the cached verdict equals the oracle verdict, which is the cache-soundness property in differential form; (b) every test read from the map carries the record's version.

  Rapid's shrinking would turn a failure into a minimal edit sequence, similar to AWS's 35-step traces but found by random search.
- **"Cached vs from-scratch" is the key metamorphic relation.** An incremental answer must equal the clean-recompute answer. This is the same oracle Licker and Rice use for incremental builds (section 4). Further relations: an edit followed by its revert should give back the earlier verdict; a test-only whitespace edit should not change detection.
- **Wiring through todd's existing fakes.** A fake runner and a fake file tree already exist in todd's unit-test style. CLAUDE.md's "a new test gets its own fakes" rule suggests the PBT harness should get its own fake types.

### Gaps
- I found no paper that uses cache-hit vs cache-miss (or incremental vs clean) equivalence as a metamorphic relation, apart from build fuzzing and EChecker. I found no metamorphic testing of rule engines.
- I found no QuickCheck state-machine industrial numbers (Ericsson/Volvo AUTOSAR). Not searched.
- I did not get a per-issue breakdown of ShardStore's 16 issues, because the full paper was not read.
- I found no defect-yield data for rapid in particular.

## 4. Formal treatment of incremental build/test caches and their soundness

### Takeaway
There is solid theory for todd's cache-key soundness rule:
- "Build Systems à la Carte" defines minimality and models trace-based reuse: verifying, constructive and deep constructive traces.
- Rattle's Agda proof shows that memoization, speculation and parallelism preserve "same as running commands in order", and the proof itself found a bug.
- RTS safety (Ekstazi/STARTS) has paper-level safety arguments. A checking framework (RTSCheck) found 27 bugs in three real RTS tools, and build fuzzing found faulty build rules in about 30 projects.

The practical lesson is to check cache soundness differentially (incremental vs from scratch), as Licker and Rice and RTSCheck do.

### Cited Findings
- **Build Systems à la Carte** (Mokhov, Mitchell, Peyton Jones; ICFP 2018, JFP 2020):
  - "Definition 2.1 (Minimality). A build system is minimal if it executes tasks at most once per build and only if they transitively depend on inputs that changed since the previous build." — [JFP version (MSR)](https://www.microsoft.com/en-us/research/uploads/prod/2020/04/build-systems-jfp.pdf); [Cambridge Core](https://resolve.cambridge.org/core/services/aop-cambridge-core/content/view/097CE52C750E69BD16B78C318754C7A4/S0956796820000088a.pdf/build-systems-a-la-carte-theory-and-practice.pdf)
  - **Verifying traces** store dependency hashes from earlier builds and decide whether a key is up to date. Shake and Ninja are modeled this way. — [Hackage build library](https://hackage.haskell.org/package/build/docs/Build-System.html)
  - **Constructive traces** store results, so values can be reconstructed. Bazel and CloudBuild are modeled this way. — [Hackage build library](https://hackage.haskell.org/package/build/docs/Build-System.html)
  - **Deep constructive traces** carry an invariant: "if a DCT contains a trace for a key k, then it must also contain traces for each of its non-input dependencies". Buck is modeled this way. — [Hackage build library](https://hackage.haskell.org/package/build/docs/Build-System.html)
- **Rattle, "Forward Build Systems, Formally"** (Spall, Mitchell, Tobin-Hochstadt; CPP 2022), written entirely in Agda:
  - A forward build system is correct if it behaves identically to running the commands in order. The authors prove that memoization, speculation and parallel execution preserve this, and also show Fabricate and Memoize correct. — [arXiv 2202.05328](https://arxiv.org/abs/2202.05328)
  - "In the process of formalising these proofs we found a small bug in Rattle hazard computations". — [arXiv 2202.05328](https://arxiv.org/abs/2202.05328)
- **RTSCheck** (Zhu, Legunsen, Shi, Gligoric; ICSE 2019):
  - The first framework for checking RTS tools. It feeds evolving programs (auto-generated, from defect databases, and from real histories) to an RTS tool and checks the output against rules. — [ICSE 2019 page](https://2019.icse-conferences.org/details/icse-2019-Technical-Papers/37/A-Framework-for-Checking-Regression-Test-Selection-Tools)
  - Found 27 bugs in Clover, Ekstazi and STARTS. 4 were already known, and developers confirmed 10 of the other 23. — [RTSCheck PDF (Cornell)](https://cs.cornell.edu/~legunsen/pubs/ZhuETAL19RTSCheck.pdf); [NSF PAR](https://par.nsf.gov/servlets/purl/10141733)
- **Ekstazi safety:**
  - The original Ekstazi paper argues its safety follows from proven safety results for class-dependency RTS and for file-dependency partial builds. This is a paper argument, not a mechanized proof. — [Gligoric PhD thesis](https://users.ece.utexas.edu/~gligoric/papers/Gligoric15PhD.pdf)
  - Mansky's Illinois dissertation, which formalizes collection-based RTS in an extended Jinja semantics, reportedly identifies problems that make Ekstazi's collection set "not safe" and proposes a fixed set. Seen as a snippet only; I did not open it. — [IDEALS Illinois](https://www.ideals.illinois.edu/items/117100)
  - Chip, a Coq-verified change-impact analysis extracted to OCaml, was integrated with Ekstazi, iCoq and Tup. Seen as a snippet only; I did not open it. — [Chip (PMC)](https://pmc.ncbi.nlm.nih.gov/articles/PMC7480691)
- **Build fuzzing** (Licker and Rice, ICSE 2019, ACM SIGSOFT Distinguished Paper): modifies files, runs incremental builds, and compares the changed files against a dependency graph inferred by tracing system calls during a clean build. — [Cambridge PDF](https://www.cl.cam.ac.uk/~acr31/pubs/licker-buildrules.pdf)
  - **Conflicting counts:** the abstract says issues were found in 31 projects ([ICSE 2019 page](https://2019.icse-conferences.org/details/icse-2019-Technical-Papers/82/Detecting-Incorrect-Build-Rules)). The PDF's contributions list says "redundant or missing dependencies in 30 of them", including the Linux kernel, MySQL Server and Redis ([Cambridge PDF](https://www.cl.cam.ac.uk/~acr31/pubs/licker-buildrules.pdf)). I could not tell which is final.
- **BuildFS** (Sotiropoulos et al., OOPSLA 2020) models build executions to find faults; the evaluation snippet mentions 612 build executions. — [BuildFS PDF](https://www.spinellis.gr/pubs/conf/2020-OOPSLA-build-bugs/html/SCMS20.pdf)
- **EChecker** (2024) claims to detect build dependency errors more effectively and efficiently than BuildFS. — [arXiv 2404.13295](https://arxiv.org/html/2404.13295v2)

### Inferences
- **"Reuse only if every input it used is unchanged" is the verifying-trace rule.** For todd, the "inputs it used" are the build closure, the test's source version and the tool versions. The soundness risk is the same one RTSCheck and build fuzzing find in practice: an input the trace failed to record.
- **The record/map invariant is a deep-constructive-trace invariant.** "If a trace exists for k, traces exist for its dependencies" corresponds to "if the map is read for a test, it holds the record's version of that test". Naming it this way connects todd to established terminology.
- **Rattle's correctness definition maps cleanly onto todd.** The guard with caches must give the same verdict as the guard recomputing everything from scratch. That makes a clean spec for a model check (section 1) or a differential property test (section 3). The Rattle experience suggests even formalizing it on paper can expose a bug.
- **Cheapest proven technique: RTSCheck-style rule checking.** Generate evolving programs, then compare the selections and verdicts against rules or a from-scratch run. In todd's terms, mutate a corpus repo through edit sequences and compare cached vs uncached verdicts. This fits todd's "the owning tool answers" rule, because the oracle is the real tools run without caches.

### Gaps
- I did not retrieve the formal correctness definition from "Build Systems à la Carte" (§3.6 in the JFP version), only minimality.
- I did not retrieve a precise formal definition of "safe RTS" (Rothermel and Harrold, 1997). It is mentioned only indirectly.
- I could not confirm the per-tool split of RTSCheck's 27 bugs.
- I found no work on verified incremental computation beyond Rattle and Chip (e.g. Adapton or self-adjusting computation proofs). Not searched.
- The Mansky and Chip claims are snippet-level only.

## 5. Proving a pure decision function total and consistent: decision tables, SMT-checking rule sets for overlaps and gaps

### Takeaway
Decision-table analysis has a mature formal basis. Calvanese et al. define "overlapping rules" and "missing rules" for DMN tables and give geometric algorithms that report the specific conflicting or missing cases. They explicitly rejected a plain SMT encoding because it only answers yes/no. At scale, AWS's Zelkova shows SMT-encoded policy (rule-set) analysis answering 99% of queries in under 160 ms. For a small, finite state × cause table like todd's, exhaustive enumeration, or an SMT/Alloy model that enumerates witnesses, is enough.

### Cited Findings
- **Calvanese et al., BPM 2016 ("Semantics and Analysis of DMN Decision Tables"):**
  - Formalizes the semantics and gives algorithms for the two basic checks: overlapping rules (a contradiction) and missing rules (a gap). — [arXiv 1603.07466](https://arxiv.org/pdf/1603.07466)
  - The algorithms use a geometric interpretation in which each rule is a hyper-rectangle in input space. They are implemented in the dmn-js editor and evaluated on tables derived from a credit-lending dataset. — [arXiv 1603.07466](https://arxiv.org/pdf/1603.07466)
  - The authors considered an SMT solver such as Z3 and rejected it because it gives a boolean answer (are the rules satisfiable?) without identifying the specific gaps or overlapping pairs. — [arXiv 1603.07466](https://arxiv.org/pdf/1603.07466)
- **Information Systems 2018 extension:** adds simplification by rule merging. — [Calvanese et al. IS 2018](https://www.inf.unibz.it/~calvanese/papers/calv-etal-IS-2018.pdf)
- **TPLP 2019 "Semantic DMN":** casts the verification tasks as description-logic reasoning with background knowledge. — [Calvanese et al. TPLP 2019](https://www.inf.unibz.it/~calvanese/papers/calv-duma-magg-mont-TPLP-2019.pdf)
- **Earlier precedent:** NASA's 1990s formal-methods reports describe decision tables as a formal specification method. Honeywell's TableWise tool checked completeness and consistency of tables and generated Ada code from them. — [NASA NTRS 1996](https://ntrs.nasa.gov/api/citations/19960023949/downloads/19960023949.pdf); [Honeywell, NASA LaRC FM workshop 1995](https://shemesh.larc.nasa.gov/fm/oldfm/WS95/s02-hwell.html)
- **AWS Zelkova** (FMCAD 2018):
  - Encodes access-policy semantics into SMT to compare policies and verify properties. "99% of policy questions can be answered in less than 160 milliseconds", although the problem is PSPACE-complete. — [FMCAD 2018 paper](https://cs.utexas.edu/~hunt/FMCAD/FMCAD18/papers/paper3.pdf)
  - Used "many millions of times every day". — [FMCAD 2018 paper](https://cs.utexas.edu/~hunt/FMCAD/FMCAD18/papers/paper3.pdf)
  - A later AWS publication reports a billion SMT queries a day. It is a different paper, so the two figures are not directly comparable. — [AWS stratified abstraction paper](https://cdn.amazon.science/0f/23/212ac40144f193bb30fb19bd77af/stratified-abstraction-of-access-control-policies.pdf)
- **Cedar:** a Lean proof of policy-validator soundness found 4 bugs while the formal model was being written and the proof done. — [arXiv 2407.01688](https://arxiv.org/pdf/2407.01688)

### Inferences
- **Small finite domains need no solver.** todd's transition function has small finite inputs: previous state × cause × test outcome × a few flags. Totality and determinism can be checked by enumerating the whole input domain in a Go table test and asserting that exactly one rule fires for each input. That is the brute-force form of Calvanese's overlap/missing-rule check. It reports specific witnesses, which addresses their objection to plain SMT, and it runs as an ordinary unit test under todd's guard.
- **SMT or Alloy only for unbounded inputs.** If rule inputs include unbounded or numeric data (counts, versions, set relations between closures), an Alloy 6 or SMT encoding is warranted. Use witness enumeration (Alloy instances, or Z3 models with blocking clauses) to list the gaps and overlaps rather than just a yes/no answer.
- **Pin the table both ways.** Writing the decision table as data, a single declarative table that the code also executes or that is checked against the code, enables both the totality/overlap check and a readable spec for review. Hillel Wayne's point is that decision tables are themselves formal specs.
- **Totality does not mean correct state transitions.** A table being total and consistent does not catch history-dependent bugs (state × cache invariants). Those need the stateful techniques in sections 1–3.

### Gaps
- I found no paper that uses SMT specifically for overlap/gap detection in decision tables. The Calvanese work uses geometric algorithms and mentions SMT only as a rejected alternative. Zelkova is an analogy: policy equivalence and property checking, not table completeness.
- I found no effort or defect numbers for applying decision-table completeness checks to software rule engines (as opposed to business DMN tables), apart from Cedar's 4 proof-found bugs.
