# Sound mutant filters: what tools drop, and what a Go guard could

Question (2026-11-15): which mutant filters do mutation testing tools apply that are **sound**, meaning they drop only mutants that are provably equivalent or cannot change observable behaviour? Which of them could todd state over Go's AST and type information? The stakes: todd has no "accept" escape, so an equivalent survivor costs a rewrite or a false block, and each survivor reruns every covering test in pass 2.

Method: a deep-research run over 5 angles: Google's arid nodes, PIT and Stryker, Go tools, TCE/duplicates, and academic redundancy rules. It fetched 22 sources and extracted 99 claims. The top 25 claims went to a 3-vote adversarial check: 20 were confirmed and 5 refuted. The evidence is Google, PIT and Stryker only. Nothing about the Go tools, TCE or sufficient operator sets survived verification.

**Short answer:**

- **Few filters are sound.** Only rules that match exact constant values or exact symbols with full type information are.
- **The sound core for todd is small:**
  1. drop a mutant whose result is constant-equal to the original, or the same AST;
  2. skip calls that resolve by type to an exact list of side-effect-only functions, which is sound only under stated assumptions.
- **Most industrial filtering is heuristic.** Google's gain in usefulness came mostly from unsound rules, and Google accepts suppressing killable mutants. Under todd's no-accept rule each such rule would turn a possible false block into a missed test gap.
- **One mutant per line and coverage filters are cost filters, not proofs.** One per line would hide a surviving boundary mutant next to a killed one.

## Findings, ranked by soundness

- **1. Constant-equal or identical result: sound, low to medium hit rate** (high, 3-0).
  - PIT drops a return mutant when the method already returns that constant (EMPTY/FALSE/TRUE/NULL/PRIMITIVE_RETURNS). It does this by matching the constant load before the return: local and syntactic, sound but incomplete (`x-x` is missed). ([PIT mutators](https://pitest.org/quickstart/mutators))
  - Go analogue (inference): skip a mutant whose mutated expression has the same constant value under `go/types` (`types.TypeAndValue.Value`), or whose rewritten AST equals the original.
  - mutago mutators touched:
    - expression/remove: an `&&`/`||` operand that already is that constant;
    - expression/logical and branch/if/else/case: a compile-time constant condition;
    - never numbers/incrementer or decrementer, which always change the value.
- **2. Exact side-effect-only callees: sound under stated assumptions, medium hit rate** (high, 3-0 / 2-1).
  - Google's appendix gives each arid rule a soundness verdict. Rules using full type information (e.g. exact `java.util.HashMap::size` calls) are sound.
  - Labelled sound: logging (only if the logging code is not under test), monitoring, time, tracing, memory and capacity hints, POD comparison with zero, floating-point threshold equality, infinity constants, insensitive arguments, program flags and low-level APIs.
  - "Statement deletion" is sound only in the sense that the result compiles. ([Practical Mutation Testing at Scale](https://arxiv.org/pdf/2102.11378))
  - Go: resolve the callee with `go/types` (the `types.Func` full name), not by name. Touches statement/remove of the call, and expression/comparison/numbers mutators inside its arguments.
  - Unsound wherever a test captures log output (`log.SetOutput`, an slog handler).
- **3. Name-based logging and similar rules: heuristic, highest hit rate** (high, 3-0).
  - Google marks a call arid if its name starts with `log` or its receiver is named `logger`; 99 of 100 sampled were correct. There are fuzzy rules for over 200 function families.
  - With the deadline and config-flag rules, this rule group lifted perceived usefulness from ~15 % to ~80 %; later rules reached 89 %. ([paper](https://arxiv.org/pdf/2102.11378), [SE Radio 632](https://se-radio.net/2024/09/se-radio-632-goran-petrovic-on-mutation-testing-at-google/))
- **Google's arid nodes overall: curated heuristic** (high, 2-1 to 3-0).
  - An expert function per language marks simple nodes arid, and a compound node is arid iff all its children are. Rules grow from "Not useful" feedback: 100+ in 2021, thousands of instances across 11 languages by 2024.
  - Arid nodes are removed before mutants are generated, and the authors accept suppressing relevant mutants. The compound rule maps directly onto a `go/ast` walk; soundness sits in the expert part.
- **4. Equivalence-aimed shape rules: heuristic** (high, 3-0).
  - Memoisation `if a, ok := x[v]; ok { return a }` is arid with its body. `<` → `!=` in a loop condition is never generated ("usually" equivalent).
  - Both are expressible as `go/ast` shapes, but neither is sound: a test can inspect the cache, and the computation can have side effects. ([Google, ICSE-SEIP 2018](https://web.eecs.umich.edu/~weimerw/2022-481W/readings/mutation-google.pdf))
  - Open: whether mutago's expression/comparison ever produces `!=` (go-mutesting's only swaps boundaries).
- **5. Unsound rules in Google's set** (medium, 2-1): programming-model frameworks, stream flush/close, cached lookups, trivial methods (equals/hashCode/toString), early exits, operator conventions, gate config, DI modules, uncovered block bodies, expression/statement deletion, acceptable bounds. Each drops killable mutants.
- **Cost filters, not equivalence** (high, 3-0).
  - Google mutates only covered and diff lines and generates one mutant per line, choosing the operator from survival and productivity history.
  - One per line rests on an empirical result: in >90 % of lines either all mutants are killed or none. That is not subsumption, and boundary mutants need distinct tests. ([State of Mutation Testing at Google](https://research.google/pubs/state-of-mutation-testing-at-google/), [arXiv 2103.07189](https://arxiv.org/pdf/2103.07189))
- **PIT's filter API checks no soundness** (high, 3-0).
  - Interceptors drop mutants "by any arbitrary criteria". avoidCallsTo (logging by default), excludedMethods/Classes and CLASSLIMIT are unsound or cost-driven; detectInlinedCode is conservative. ([PIT advanced](https://pitest.org/quickstart/advanced), [FAQ](https://pitest.org/faq))
  - The static-initializer skip depends on PIT hot-swapping loaded classes. It does not carry over to mutago, which rebuilds and reruns per mutant, so `init()` and package-var mutants do run there.
- **Stryker has no sound equivalent filter** (high, 3-0).
  - ignoreStatic is a cost filter: static mutants are marked Ignored but are killable in a fresh process.
  - Equivalents (`a < b` → `a <= b` in `max`) are left to config, `// Stryker disable` comments, or ignorer plugins (7.3+, predicates over Babel nodes, inherited by children). ([static mutants](https://stryker-mutator.io/docs/mutation-testing-elements/static-mutants), [disable mutants](https://stryker-mutator.io/docs/stryker-js/disable-mutants/))

## Refuted (0-3)

- **The Go rules as quoted from Google's paper did not hold up.** These claims were refuted:
  - `make()` capacity arguments are sound and arid;
  - `len()` compared with 0 or with negative values gives equivalent or unreachable mutants;
  - `runtime.KeepAlive` and `:=` declarations are arid.
- **Conflict to resolve:** one verifier saw A-E1 (Go memory allocation) labelled sound. The Go appendix needs a direct read.
- **PIT doesn't** keep equivalent-prone operators out of its default set as its filtering policy.

## Gaps and open questions

- Nothing confirmed on gremlins, go-mutesting (avito, zimmski) blacklists and disable comments, ooze, or mutago's own filters. Nothing on TCE or duplicate tools (Mull, Dextool, Major, universalmutator), or whether any Go tool compares compiled output; see `equivalent-mutants.md` for todd's earlier TCE notes. Nothing on sufficient operator sets (Just/Kapfhammer/Schweiggert, Kaminski ROR).
- Every mapping to mutago mutators is inference and needs checking against the v2.10.37 source.
- Hit rates are qualitative: Google reports per rule group, never per rule, and never on Go.
- **For todd:**
  - How often do mutago's mutators yield constant-equal or AST-identical mutants on real diffs? That is the hit rate of the only clearly sound filter, and it can be measured over the hook log's escaped mutants.
  - Is a type-resolved logging/capacity-hint rule acceptable, given it is unsound when a test captures log output? Or does todd stay with constant-equality filters only? That is a rule decision.
