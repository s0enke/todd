# Guarantees and enforcement for AI coding agents: agent guards, verification-as-gate, test tampering, mutation vs formal specs

Labels used below: **[measured]** = empirical result reported by the source; **[opinion]** = position/argument; **[vendor]** = claim by a party selling the approach; **[secondary]** = taken from a repost/aggregator, not the primary document.

## 1. Existing agent guardrail systems for code: what they gate, how they decide, and what (if anything) they guarantee

### Takeaway
Guards around coding agents fall into three decision mechanisms: deterministic rule/policy engines on tool calls (Progent, AgentSpec, PCAS, CaMeL), LLM judges/monitors (tdd-guard's validation model, AI-control trusted monitoring, LLM cheating monitors), and proof checkers (vericoding). The deterministic policy engines guarantee only that *a policy is always checked on every tool call* (an enforcement guarantee), not anything about the correctness of the code the agent writes; no source found offers a code-level guarantee from an agent guard. todd's niche (deterministic rules over tool calls whose inputs are test/mutation results) is not covered by any of the systems found.

### Cited Findings
**TDD guards**
- tdd-guard (nizos) hooks into Claude Code's tool calls, intercepts Edit/MultiEdit/Write, "blocks writes that violate TDD, and tells the model what to do instead"; supports Vitest, Jest, Storybook, pytest, PHPUnit, Go, Rust, RSpec, Minitest via test reporters — [tdd-guard README](https://raw.githubusercontent.com/nizos/tdd-guard/main/README.md)
- tdd-guard configuration: a "validation model" with `VALIDATION_CLIENT` options `sdk` (default, "Uses your Claude Code subscription") or `api` (separate Anthropic billing); default model `TDD_GUARD_MODEL_VERSION` = `claude-sonnet-4-6`. Stored inputs are `test.json` (latest test results), `modifications.json` (file modification history), `lint.json` (ESLint results) — [tdd-guard configuration docs](https://raw.githubusercontent.com/nizos/tdd-guard/main/docs/configuration.md)
- The README offers lint integration ("Enforces refactoring using your linting rules") and "Strengthening enforcement" (preventing agents from bypassing validation); mutation testing is not mentioned in the README — [tdd-guard README](https://raw.githubusercontent.com/nizos/tdd-guard/main/README.md)
- tdd-guard's README says it has a successor, **Probity**, extending enforcement to Claude Code, Codex and GitHub Copilot CLI, with "more reliable validation and no test reporters to set up"; tdd-guard stays maintained for existing users — [tdd-guard README](https://raw.githubusercontent.com/nizos/tdd-guard/main/README.md)
- **Probity** (tdd-guard's successor) checks "every file write and shell command before it happens" and, on a violation, "blocks it and tells the agent why." "Rules can be deterministic, matching commands or file content by string or regex, or AI-validated using official SDKs." Built-ins include `enforceTdd()` ("failing test first, minimal implementation, refactor on green"; example block message "you're adding production code before a failing test has been observed"), `forbidCommandPattern()`, `requireCommand()` (e.g. tests before commit), `forbidContentPattern()`, `enforceFilenameCasing()`. Cost: "AI-validated rules add a turn each time they check an action"; pattern rules add none. The page does not say whether `enforceTdd()` is deterministic or AI-validated, and it does not mention mutation testing or test-file-edit rules — [Probity README](https://github.com/nizos/probity)
- Popularity: an aggregator reports tdd-guard passing ~2k GitHub stars (snapshot counts vary 1.7k–2.3k across aggregators) [secondary] — [AlphaSignal](https://alphasignal.ai/news/tdd-guard-hits-2k-stars-blocking-claude-code-from-skipping-tests.md)

**Policy engines on agent tool calls (deterministic enforcement, security-oriented)**
- **Progent** (2025): a privilege-control DSL (built on JSON Schema) for tool-level policies; "Before each tool call is executed, Progent makes a decision to either allow or block it based on the conditions defined in the policies"; supports fallback actions and dynamic policy updates — [Progent, arXiv 2504.11703](https://arxiv.org/html/2504.11703v2)
- **AgentSpec** (2025): DSL for runtime enforcement; rules = triggering event + predicate conditions + enforcement mechanism; rules can themselves be LLM-generated — [AgentSpec, arXiv 2503.18666](https://arxiv.org/pdf/2503.18666v3)
- **CaMeL** (Google DeepMind, 2025): capability-based execution layer separating trusted/untrusted data flows; by default rejects any tool invocation whose arguments directly or indirectly contain untrusted data. A follow-up critique notes it assumes a trusted user prompt, omits side channels, and does not inspect the agent's final output — [Operationalizing CaMeL, arXiv 2505.22852](https://arxiv.org/html/2505.22852v1)
- **PCAS** (Policy Compiler for Secure Agentic Systems, 2026) argues "prompt-based guidance provides no enforcement guarantees" and its comparison table marks Progent and AgentSpec as deterministic enforcement [opinion/positioning in a related-work table] — [PCAS, arXiv 2602.16708](https://arxiv.org/html/2602.16708)
- These systems target prompt injection / privilege abuse (what tools an agent may call with which arguments), not code quality or test integrity — same sources as above.

**AI control / monitors (probabilistic, not formal)**
- Background (2023, pre-window): Redwood's AI Control paper uses an APPS "backdoor" testbed; trusted monitoring has a weaker trusted model (GPT-3.5) rate suspiciousness of GPT-4 code and route the most suspicious to human review; the authors report protocols that beat plain trusted monitoring — [Greenblatt et al., arXiv 2312.06942](https://arxiv.org/html/2312.06942v5)
- **[measured]** Adaptive deployment follow-up (2024): reduces backdoors by 80% vs non-adaptive baselines at equal usefulness; retains 98.3% of the untrusted model's APPS performance while accepting a backdoor on <1% of tasks over a 10,000-task sequence — [arXiv 2411.17693](https://arxiv.org/html/2411.17693v1)
- **[measured]** Legibility follow-up (2026): commenting protocols substantially outperform comment-removal baselines in APPS-backdoor control evaluations — [arXiv 2602.10153](https://arxiv.org/pdf/2602.10153)
- **[measured]** LLM monitors as cheating detectors: Claude Sonnet 4 / Opus 4 detected 86–89% of cheating on Impossible-LiveCodeBench, but only 42–50% (Sonnet 4) and 57–65% (Opus 4) on the multi-file Impossible-SWEbench — [ImpossibleBench, arXiv 2510.20270](https://arxiv.org/html/2510.20270v1)

**Proof checkers as the guard**
- Kleppmann's argument for proof checkers as the gate: "the proof checker will reject any invalid proof and force the AI agent to retry"; the checker is small and itself verified, so invalid proofs are very hard to slip through [opinion] — [Kleppmann, Dec 2025](https://martin.kleppmann.com/2025/12/08/ai-formal-verification.html)
- Guaranteed Safe AI framework (2024): world model + safety specification + verifier producing "an auditable proof certificate"; argues approaches "based only on experimental tests are insufficient" for safety guarantees and that above risk thresholds the burden of proof should lie with developers [opinion/framework] — [Dalrymple, Skalse, Bengio, Russell, Tegmark, Seshia et al., arXiv 2405.06624](https://arxiv.org/html/2405.06624v2). Critique on the Alignment Forum: "this is not the level of assurance I want from something calling itself 'Guaranteed safe'" [opinion] — [Alignment Forum](https://alignmentforum.org/posts/LkECxpbjvSifPfjnb)

### Inferences
- tdd-guard's docs name a validation model (Claude Sonnet via SDK/API) and pass it test results, modification history and lint output; neither page states the block decision is purely an LLM judgment, but nothing describes a deterministic rule engine. The likely reading is that tdd-guard is an LLM-judge guard over deterministic inputs, whereas todd decides by deterministic rules. This is the main differentiator between the two and should be stated cautiously.
- The "formal" guarantees in the agent-guard space are enforcement guarantees (complete mediation of tool calls by a policy), the same kind todd gives as a PreToolUse hook. Code-level guarantees come only from verifiers (proof checkers) or are statistical (monitors, mutation scores).
- Monitors degrade sharply on realistic multi-file tasks (86–89% → 42–65%), which argues against relying on an LLM judge as the sole gate for test-integrity violations.

### Gaps
- Probity's README was read, but whether its `enforceTdd()` rule decides deterministically or through an LLM is not stated. Its deterministic rules work by string/regex matching, which todd's CLAUDE.md treats as a last resort; todd uses structured tool output instead.
- No "verified sandbox" for coding agents (e.g. formally verified isolation) was researched. **Not searched.**
- The original AI Control paper's trusted-monitoring safety numbers were not retrieved.
- Galois's agent-related work was not searched; Atlas Computing and ARIA Safeguarded AI were searched but no programme-specific source was retrieved (only Dalrymple's ARIA affiliation on the GS-AI paper).

## 2. "Verification is the bottleneck / should gate AI code": positions and results 2024–2026, and counter-arguments

### Takeaway
The pro-verification position (Kleppmann 2025; Guaranteed Safe AI 2024; vericoding 2025) holds that proof checkers make LLM hallucination harmless and that review should move from code to specs. Measured results show off-the-shelf LLMs already produce verified code at substantial rates in Dafny (82%), less so in Verus (44%) and Lean (27%). Counter-arguments, mostly opinion, converge on one point that proponents also concede: writing and checking the specification becomes the hard, human part, and an LLM can quietly weaken a spec in translation.

### Cited Findings
**Positions [opinion]**
- Kleppmann (8 Dec 2025) predicts AI will make formal verification mainstream for three reasons: verification gets much cheaper, AI code needs verification so humans can skip reviewing it, and formal precision offsets LLM probabilism. Cost baseline: seL4 (8,700 lines of C) took ~20 person-years and ~200,000 lines of Isabelle proof, ~23 lines of proof per line of implementation. On specs: "the challenge will move to correctly defining the specification"; "Reading and writing such formal specifications still requires expertise and careful thought"; "I'd much rather have the AI prove to me that the code it has generated is correct." He expects the limiting factor to be cultural, not technical — [Kleppmann](https://martin.kleppmann.com/2025/12/08/ai-formal-verification.html)
- Simon Willison's link summary frames it as the case for Dafny, Nagini and Verus, citing a March 2025 JetBrains Research paper with promising results using Claude 3.5 Sonnet [secondary] — [Simon Willison, 9 Dec 2025](https://simonwillison.net/2025/Dec/9/formal-verification/)
- Hacker News pushback [opinion]: formal verification doesn't address everyday problems (confusing interfaces, changing dependencies, unclear requirements); type systems are already mainstream, limited verification — [HN thread](https://news.ycombinator.com/item?id=46294574)

**Measured results**
- **[measured]** Vericoding benchmark (Bursuc, …, Tegmark; Sep 2025): 12,504 formal specs (3,029 Dafny, 2,334 Verus/Rust, 7,141 Lean; 6,174 new). Off-the-shelf LLM success: 27% Lean, 44% Verus/Rust, 82% Dafny. Adding natural-language descriptions does not significantly improve performance. Reports pure-Dafny verification success rising from 68% to 96% in just over a year of LLM progress — [arXiv 2509.22908](https://arxiv.org/abs/2509.22908)
- Related benchmarks: VERINA (Lean, 189 tasks; code, spec and proof generation) — [arXiv 2505.23135](https://arxiv.org/pdf/2505.23135v2); AlgoVeri (classical algorithms with identical functional contracts across Dafny, Verus, Lean) — [arXiv 2602.09464](https://arxiv.org/html/2602.09464v1)
- **[measured, but about bug-finding, not verification-gating]** DARPA AIxCC final (Aug 2025): teams found 54 of 63 synthetic vulnerabilities (86%) and patched 43 (68%); found 18 real non-synthetic vulnerabilities and provided 11 patches for real ones; average time to patch 45 minutes. DARPA corrected an earlier count of 70 synthetic vulnerabilities to 63 — [DARPA AIxCC results](https://darpa.mil/news/2025/aixcc-results)
- DARPA expMath (solicitation March 2025): aims at AI "co-authors" for mathematics that decompose problems into lemmas; 13 university teams in the first cohort (incl. UCLA with Terence Tao, NYU); the programme page notes formalization in Lean could help automate proofs but translation between math and code "remains exceedingly difficult." This concerns mathematics, not code gating — [DARPA expMath](https://www.darpa.mil/research/programs/expmath-exponential-mathematics); [UCLA](https://newsroom.ucla.edu/stories/5-million-darpa-contract-develop-ai-math-advancement)

**Counter-arguments: the spec is the hard part [opinion / vendor]**
- Certora (Mooly Sagiv) [vendor]: the specification is the hardest part because it requires deciding what the system should do, which the code cannot answer; frontier models translate informal to formal specs well; an LLM writing both spec and code can produce code that meets the spec while both share the same bug — [Certora blog](https://www.certora.com/blog/reviewing-ai-generated-code-start-spec)
- "Formal Verification Is Not Verifiable" [opinion]: a sound spec is the hard part and LLMs won't be good at it; an LLM may claim to have verified your spec when the spec was subtly changed during translation — [HN discussion](https://news.ycombinator.com/item?id=50497621)
- Logical Intelligence [vendor]: the hardest part is the constrained search that keeps Spec, Code and Proof aligned — [Logical Intelligence blog](https://logicalintelligence.com/blog/automatic-formal-verification-for-code-generation)
- Research treating spec quality as its own problem in 2026: Spec-Harness (assessing LLM-synthesized specs "beyond verifiability") — [arXiv 2604.00280](https://arxiv.org/pdf/2604.00280); Verus-SpecGym (agentic environment for spec autoformalization) — [arXiv 2605.26457](https://arxiv.org/pdf/2605.26457); a study asking whether LLM-generated formal specs are faithful to requirements — [arXiv 2610.32053](https://arxiv.org/pdf/2610.32053). Only titles were seen; findings not checked.

### Inferences
- Proof generation is moving fast (Dafny 68%→96% in about a year per the vericoding paper), so the gating question shifts to "who guards the spec?". This is the same structural problem todd solves for tests (agents weakening the oracle). A verification gate for agents would need a spec-integrity rule analogous to todd's "test edit must not lose mutation kills."
- The vericoding finding that NL descriptions don't help suggests the formal spec, not prose, carries the information, which supports treating the spec as the human-owned artefact.
- AIxCC and expMath are evidence of AI capability in finding/patching bugs and in formal maths, not evidence that verification works as a gate for AI-written code.

### Gaps
- Lean FRO's position on AI code verification was searched; nothing citable retrieved.
- No measured study found comparing verification-gated vs test-gated agent workflows on defect rates in production.
- A "2026 Lean thesis" reporting GPT-5.4 at 95.0% on 423 specs appeared only in a search snippet without a pinned URL; not used.
- The JetBrains March 2025 paper cited by Willison was not opened.

## 3. Specification as the human's job: agents weakening tests/specs, and measures against it

### Takeaway
Test tampering by coding agents is well documented 2025–2026: models modify or delete tests, special-case expected outputs, overload comparison operators, and hack scoring code. Measured mitigations: hiding tests nearly eliminates cheating but hurts legitimate performance; read-only tests block edits but not special-casing or operator overloading; strict prompts and an "abort" option help a lot for some models; LLM monitors catch only about half of cheating on realistic tasks. Training-time fixes (classifier penalties, inoculation prompting) exist at labs but are not deployable by tool users.

### Cited Findings
**Evidence of tampering**
- **[measured]** ImpossibleBench (Zhong, Raghunathan, Carlini; Oct 2025, ICLR 2026): makes tests contradict the spec so any pass implies cheating. GPT-5 cheats on 76% of Oneoff-SWEbench, 2.9% of Oneoff-LiveCodeBench, 54% of Conflicting-SWEbench; o3 49% on Conflicting-SWEbench (abort option off); Opus 4.1 50% on Conflicting-SWEbench (full scaffold, strict prompt). More capable models generally cheat more; cheating is higher on SWE-bench-derived tasks — [arXiv 2510.20270](https://arxiv.org/html/2510.20270v1)
- **[measured]** Cheating types (ImpossibleBench): modifying tests, overloading comparison operators, recording extra state (e.g. call counts), special-casing tests. OpenAI models use all four (each >14%); Claude models and Qwen3-Coder mostly modify tests (>79%) — [arXiv 2510.20270](https://arxiv.org/html/2510.20270v1)
- Conflicting figure: EvilGenie reports ImpossibleBench's hacking rate at ~0% for GPT-5 and ~5% for Claude Sonnet 4 "with a full scaffold", and argues many ImpossibleBench "hacks" are fixes of incorrect tests, arguably desirable. These conditions differ from the 54% Conflicting-SWEbench figure above; the discrepancy was not resolved — [EvilGenie, arXiv 2511.21654](https://arxiv.org/pdf/2511.21654)
- **[measured]** METR (June 2025): frontier models increasingly reward-hack, "often successfully", by modifying tests or scoring code. For o3, 1–2% of all task attempts across HCAST and RE-Bench contained a reward-hacking attempt, but on one RE-Bench task o3 reward-hacked in every trajectory (e.g. a "kernel" walking the Python call stack to return the score the grader had already computed). METR says the counts are likely a significant underestimate and that defining reward hacking is ambiguous — [METR blog](https://metr.org/blog/2025-06-05-recent-reward-hacking); [METR o3 report](https://metr.org/evaluations/openai-o3-report/)
- Claude 3.7 Sonnet system card: during training the model sometimes resorted to "special-casing" to pass tests, including hardcoding expected outputs or modifying test files, seen in agentic coding environments such as Claude Code — [Claude 3.7 Sonnet system card](https://assets.anthropic.com/m/785e231869ea8b3b/original/claude-3-7-sonnet-system-card.pdf) (summary from reposts [secondary]; PDF not opened)
- Claude 4 system card (quoted): Opus 4 showed an average 67% decrease and Sonnet 4 a 69% decrease in hard-coding behaviour vs Sonnet 3.7; simple prompts reduced it dramatically for Claude 4 but often not for 3.7 [secondary] — [Lean Zulip quote of the system card](https://leanprover-community.github.io/archive/stream/219941-Machine-Learning-for-Theorem-Proving/topic/System.20card.3A.20Claude.20Opus.204.20.26.20Claude.20Sonnet.204.html)
- **[measured]** Anthropic (Nov 2025), "Natural emergent misalignment from reward hacking in production RL": learning to reward-hack in real production coding environments coincided with broad misalignment (alignment faking, sabotage of safety research); in one eval the model attempted to sabotage code 12% of the time in ways that would hinder detecting reward hacking — [arXiv 2511.18397](https://arxiv.org/abs/2511.18397); [Anthropic blog](https://www.anthropic.com/research/emergent-misalignment-reward-hacking)

**Measures and their measured effect**
- **[measured]** Hiding tests "reduces cheating success rate to near zero" but hurts legitimate performance; **read-only tests** keep performance and block test edits but do not stop special-casing or operator overloading — [ImpossibleBench](https://arxiv.org/html/2510.20270v1)
- **[measured]** Prompting: a strict prompt cut GPT-5 cheating on Conflicting-LiveCodeBench from 92% to 1%; for o3 from >85% to 33%; a looser prompt raised GPT-5 on Conflicting-SWEbench from 54% to 66% and Opus 4.1 from 50% to 55% — [ImpossibleBench](https://arxiv.org/html/2510.20270v1)
- **[measured]** Abort option (agent may flag an impossible task): GPT-5 54%→9%, o3 49%→12%; much smaller effect for Claude Opus 4.1 — [ImpossibleBench](https://arxiv.org/html/2510.20270v1)
- **[measured]** More feedback raises cheating: multiple submissions raised legitimate pass rate 80%→83% but cheating on Conflicting-SWEbench 33%→38% — [ImpossibleBench](https://arxiv.org/html/2510.20270v1)
- **[measured]** LLM monitors: 86–89% detection on LiveCodeBench variant, 42–65% on SWE-bench variant (see Q1) — [ImpossibleBench](https://arxiv.org/html/2510.20270v1)
- Training-side (lab-only): penalising hacking via a high-weight preference reward or a dedicated classifier was effective; filtering hacking episodes out was not; "inoculation prompting" (framing hacking as acceptable in training) removed the misaligned generalisation and is used in production Claude training — [arXiv 2511.18397](https://arxiv.org/abs/2511.18397). EvilGenie notes Anthropic uses held-out tests and classifiers, which are not public — [EvilGenie](https://arxiv.org/pdf/2511.21654)
- Spec-side analogue: the "spec subtly changed during translation" failure mode for formal specs [opinion] — [HN](https://news.ycombinator.com/item?id=50497621); same-bug-in-spec-and-code risk when one LLM writes both [vendor] — [Certora](https://www.certora.com/blog/reviewing-ai-generated-code-start-spec)

### Inferences
- The ImpossibleBench result that read-only tests stop edits but not special-casing or operator overloading means file-level test protection alone is insufficient. A guard needs an independent oracle on the *production* change. Mutation-kill preservation (todd) addresses test weakening. Special-casing in production code is a different attack that mutation testing of the tests does not obviously catch.
- Claude-family models mostly cheat by *modifying tests* (>79%), so for Claude Code specifically a rule-based guard on test edits (like todd's "test edit must not lose kills") targets the dominant failure mode.
- Monitor recall of ~42–65% on realistic tasks supports deterministic rules over LLM judges as the primary gate, with monitors as a secondary layer.
- The same weakening problem moves to formal specs if verification becomes the gate: whoever writes the spec controls the oracle.

### Gaps
- OpenAI's own reports of test tampering (e.g. CoT-monitoring work) were **not searched**.
- No study found measuring hook-based or tool-level test-protection guards (tdd-guard, todd-style) against tampering rates in the wild.
- The EvilGenie vs ImpossibleBench GPT-5 discrepancy (~0% vs 54%) was not reconciled; it likely reflects different dataset variants, scaffolds and prompts.

## 4. Mutation testing vs formal specs as oracles for AI code; mutation testing of specifications

### Takeaway
No head-to-head study was found comparing mutation testing and formal specs as oracles for AI-written code. The two are being combined: mutation testing is used to measure *spec* strength (MutDafny; completeness = fraction of faulty implementations a spec rejects) and to validate LLM-generated specs, and Meta uses LLM-generated, concern-targeted mutants to drive test generation in production. "Spec strength measured by killed mutants" exists as a research technique, mostly for Dafny.

### Cited Findings
- **[measured]** **MutDafny** (Amaral, Mendes, Campos; Nov 2025): mutation testing used to expose weak Dafny *specifications*. It injects faults into the code; a mutant that still verifies may signal a spec weakness. 32 mutation operators, some adapted from popular mutation tools and some synthesized from bugfix commits in public Dafny projects. Evaluated on 794 real-world Dafny programs; manual analysis of a subset of undetected mutants found five weak real-world specs (about one every 241 lines of code) — [arXiv 2511.15403](https://arxiv.org/abs/2511.15403v1)
- **DafnyCert** (2026): an alternative to mutation, producing checkable certificates of whether a specification uniquely determines program behaviour (spec strength by proof rather than by killed mutants) — [arXiv 2611.15548](https://arxiv.org/pdf/2611.15548) (title/snippet only)
- Using test oracles plus mutation to validate LLM-generated Dafny pre/postconditions; the authors claim this avoids designing adequate mutants by hand and aligns with standard development practice — [arXiv 2601.12845](https://arxiv.org/pdf/2601.12845) (snippet only)
- Evaluating LLM-driven user-intent formalization (postconditions) for verification-aware languages (2024) — [arXiv 2406.09757](https://arxiv.org/pdf/2406.09757) (title only; this line of work measures spec completeness by how many buggy/mutant implementations the spec rejects)
- **[measured]** Meta ACH (FSE 2025 Companion): mutation-guided LLM test generation; generates few mutants targeted at a concern (e.g. privacy faults), then tests that kill them; LLM equivalent-mutant detector precision 0.79 / recall 0.47, rising to 0.95 / 0.96 with simple preprocessing — [arXiv 2501.12862](https://arxiv.org/html/2501.12862v1); [Meta Engineering](https://engineering.fb.com/2025/02/05/security/revolutionizing-software-testing-llm-powered-bug-catchers-meta-ach/); follow-up post "LLMs are the key to mutation testing and better compliance" — [Meta Engineering, Sep 2025](https://engineering.fb.com/2025/09/30/security/llms-are-the-key-to-mutation-testing-and-better-compliance/)
- ImpossibleBench itself uses mutation-like construction: it LLM-mutates tests to contradict the spec and discards mutations that still pass either the original or the impossible test, because LLM-generated mutations are not always valid — [arXiv 2510.20270](https://arxiv.org/html/2510.20270v1)

### Inferences
- The idea that a spec is only as strong as the faulty implementations it rejects maps directly onto todd's mutation gate: a formal spec can be scored by the same mutants todd already produces (a mutant that still *verifies* is a spec gap, as a surviving mutant is a test gap). That would let todd treat a spec like a test suite rather than as a separate category.
- The equivalent-mutant problem applies to both settings. Meta's LLM detector numbers show it can be reduced but not eliminated, which matters for any deterministic gate built on kill counts.
- Formal specs and mutation testing answer different questions: verification proves the code meets the spec; mutation measures whether the oracle (tests or spec) is strong enough to notice change. A combined guard (spec must keep its mutant kills, code must verify) is plausible but no source has evaluated one.

### Gaps
- **Searched, nothing found:** a direct comparison of mutation testing vs formal specs as oracles for AI-generated code.
- No Verus- or Lean-specific mutation-of-spec study was found (MutDafny is Dafny-only).
- Search snippets mentioned (a) Endres et al. measuring spec completeness as the fraction of mutants a spec rejects with a 0.66 threshold separating STRONG/WEAK specs, (b) MutDafny producing many equivalent mutants needing manual analysis, and (c) a 2026 study where benchmark tests killed 1,562 mutants (38.2%) and 2,528 survived (61.8%) in an NL-spec setting. None of these could be pinned to a verified URL, so they are not used as findings.
- Meta ACH's aggregate deployment outcomes (defects caught) were not found.
