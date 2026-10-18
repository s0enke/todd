# Prior art, round 2: has anyone tried this before?

Short answer: the pieces exist, the combination does not. Nothing found enforces TDD on agents
step by step, deterministically, with mutation testing as the "minimal implementation" check.

## Closest pieces

| idea in todd | prior art | difference |
|---|---|---|
| revert on bad step (Q8) | TCR "test && commit \|\| revert" (Beck 2018); tools: murex/tcr (Go), joejag/tcr, IntelliJ auto-revert; Limbo | TCR reverts on red; no rules on step content |
| red vs. error (Q13) | cyber-dojo traffic lights: red = assertion failed, **amber** = could not run (syntax/compile), green; per-language `rag_lambda` classifier | classification only, no enforcement |
| mutation inside the TDD cycle (R3) | TDD+M (Roman & Mnich, SQJ 2020, 22 students); "Mutation TDD" blog: RED, GREEN, MUTATE, REFACTOR | human practice, not a gate |
| mutation on diff only | Google: diff-based mutation in code review (ICSE-SEIP 2018, TSE 2021), suppression of unproductive mutants (MuRS) | review comments, not blocking; no TDD |
| green-at-once test must kill a mutant (R1) | TestForge (Meta ACH reproduction): LLM test accepted only if it kills >= 1 surviving mutant | test generation, not TDD |
| mutation gate in CI for agent code | Gulliby issue #636, Matlan1/localm #1894 (baseline ratchet) | after the fact, whole PR |
| TDD conformance from history | Zorro, Besouro, Auburn dissertation (TDD + TPP conformance of student code) | post-hoc analysis |
| agent hooks with deterministic rules | GitGuardian AI Hooks, Earthly Lunar, OpenAPPA, nah | security/policy, not tests |

## Formal-verification parallels

| todd | formal methods | note |
|---|---|---|
| tests = specification by examples | programming by example | |
| triangulation, one example per step | **Test-Driven Synthesis** (Perelman, Gulwani et al., PLDI 2014): synthesizer consumes I/O examples one at a time; CEGIS loop: failing test = counterexample | TDD with the agent as the synthesizer |
| fake it / minimal code | PBE ranks candidates by simplicity (Occam) | todd checks minimality instead of searching |
| R1: test must kill >= 1 mutant (no empty tests) | **vacuity checking** (Beer et al.; Kupferman "Sanity checks in formal verification"): a spec that holds trivially is flagged by mutating the spec | same idea, mutation of the property |
| R3: 0 surviving mutants on changed code | **mutation-based coverage** in model checking: a state is covered if mutating it makes the spec fail | same idea, mutation of the system |
| verifier-in-the-loop for agents | Clover (closed-loop: code, docstring and spec must agree), AxDafny/DafnyProver 2026 | proofs instead of tests |

So todd is "vacuity + mutation coverage" from model checking, applied to example-based specs
(tests), checked at every step of a test-driven synthesis loop where the synthesizer is the agent.

## Sources
- TCR: https://medium.com/@tom-010/tcr-variants-test-commit-revert-bf6bd84b17d3, https://github.com/murex/tcr, https://github.com/joejag/tcr/, https://github.com/dkandalov/auto-revert-plugin, https://repo.hex.pm/preview/tcr/0.1.1/README.md
- cyber-dojo: https://blog.cyber-dojo.org/2014/10/cyber-dojo-traffic-lights.html
- Google: https://research.google/pubs/state-of-mutation-testing-at-google/, https://research.google/pubs/practical-mutation-testing-at-scale-a-view-from-google/
- TDD+M: https://link.springer.com/article/10.1007/s11219-020-09534-x
- Mutation TDD: https://medium.com/@shub-sharma/mutation-test-driven-development-47f04afedb37
- TestForge: https://github.com/Luz7818/testforge
- CI gates: https://github.com/Gulliby-development/baked/issues/636, https://github.com/Matlan1/localm/pull/1894
- TPP conformance: https://etd.auburn.edu/handle/10415/6890, https://blog.cleancoder.com/uncle-bob/2013/05/27/TheTransformationPriorityPremise.html
- Agent guards: https://securityboulevard.com/2026/10/ai-coding-assistants-are-unpredictable-gitguardian-ai-hooks-give-you-control/, https://earthly.dev/ai-agent-guardrails/, https://github.com/archestra-ai/OpenAPPA
- Test-Driven Synthesis: https://www.microsoft.com/en-us/research/publication/test-driven-synthesis/
- Vacuity: https://cris.huji.ac.il/en/publications/sanity-checks-in-formal-verification/, https://www.springerprofessional.de/en/vacuity-in-testing/2958252
- Clover: https://arxiv.org/pdf/2310.17807; AxDafny: https://arxiv.org/abs/2606.32007

## Deep dive: Google's mutant suppression (TSE 2021, arXiv 2102.11378)
- Only changed, covered lines are mutated. At most 1 mutant per line; max 7 reported per file.
- **Arid nodes** (never mutated), 100+ hand-curated rules from developer feedback: logging (`LOG(INFO)`, `console.log`), memory/capacity calls, monitoring counters, time/deadline/sleep, tracing/debug asserts, pipeline-building code, no-op arithmetic, zero/null/float comparisons. Compound node is arid if all children are arid.
- Other suppressed classes: uncompilable, equivalent (e.g. Java `size() == 0` -> `<= 0`, removing memoization), unproductive-but-killable, redundant.
- Operators: AOR, LCR, ROR, UOI, SBR (statement block removal, ~68% of mutants). ABS dropped as unproductive.
- Median mutants per change: 820 (all) -> 77 (1 per line) -> 7 (+ arid suppression).
- Developer feedback "useful": ~15% early -> 82-89% after suppression rules.

## Deep dive: TCR
- Known problems: build/compile failure triggers revert (variant: build first, revert only on test failure); test code lost on revert (variant "relaxed TCR": revert only src).
- Thoughtworks Radar (Nov 2025, Trial): TCR worth evaluating for GenAI-assisted workflows.
- Sources: https://www.thoughtworks.com/radar/techniques/tcr-test-commit-revert, https://ar5iv.labs.arxiv.org/html/2102.11378
