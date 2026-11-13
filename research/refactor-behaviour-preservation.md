# Proving a Go refactor kept behaviour: beyond mutation testing

Deep-research run of 2026-11-13 (`wf_6f5d8a33-dbc`): 5 search angles, 20 sources, 99 claims, the top 25 checked by 3 adversarial votes each (20 confirmed, 5 refuted). Question: besides mutation testing, how can a tool prove, or cheaply give strong evidence, that a Go refactor (extract/inline, rename, move, change signature, introduce parameter, literal to constant) did not change behaviour? Today todd judges a refactor by green tests, mutants on changed lines and an AST shape comparison. Already covered elsewhere and not repeated here: `no-new-logic-prior-art.md` (ChangeDistiller, GumTree, RefactoringMiner/PurityChecker, RefDiff4Go, SafeRefactor, SymDiff, apidiff), `equivalent-mutants.md` (TCE), `deterministic-go-refactoring.md` (how todd uses rf/gopls).

**Short answer:**

- **No Go tool cheaply proves that a typical refactor (extract, move, change signature) keeps behaviour.**
- **The strongest guarantee is refactoring by construction, and only for some operations:**
  - **gopls inline:** behaviour-preserving by design. One stated exception: code that inspects the call stack. It also assumes the code doesn't rely on runtime panics. This is a design claim maintained by the Go team, not a proof, and it has had fixed soundness bugs.
  - **gopls rename:** a type-checked conflict check keeps every identifier pointing at the same thing. Runtime behaviour can still change through reflection, JSON/template field names or type assertions, and the docs themselves say so.
  - **gopls extract:** type-aware, but has shipped output that did not compile (#63287). Whether it can silently change behaviour is still unsettled.
  - **rf:** disclaims correctness ("may break your programs").
- **Normalisation and e-graphs have no Go path.** Equality saturation over a combined graph of both versions is sound but incomplete for checking a before/after pair (Peggy for Java and LLVM, HEC for MLIR), and neither has a Go frontend. The one Go SSA-canonicalising tool (semantic_firewall) is unevaluated and masks constants by default. Its per-function fingerprints change under extract and move.
- **Not found (gaps in this run, not evidence against):** differential fuzzing of before and after, SMT or symbolic Go equivalence tools, and industry practice (Google Rosie/LSCs, Meta, Uber).

**For todd:**
- Output that came straight from gopls inline or rename can be trusted more than a hand edit. Any cleanup afterwards is a hand edit again.
- rf and extract output still needs the usual checks.
- Nothing found replaces mutants on changed lines for extract, move or change signature.

## Findings

- **Inliner, by design** (high, 3-0): "inlining a call must never change the behavior of your program", "barring code that inspects the call stack". The baseline translation (literalization) is documented as correct; tidier reductions are optimisations on top of it. `inline.go` assumes programs "do not encounter run-time panics nor depend on them". `Options.IgnoreEffects` is documented as unsound. A cross-module Go-version hazard is handled by rejecting the inline (#75726). ([Go blog, 2026-03-10](https://go.dev/blog/inliner), [package doc](https://pkg.go.dev/golang.org/x/tools/internal/refactor/inline), [gopls transformations](https://go.dev/gopls/features/transformation))
- **Inliner, conservative** (high, 3-0): when it can't prove arguments free of mutual side effects or shadowing, it keeps an explicit parameter binding. Callees with `defer` get wrapped in a function literal, and `go fix` refuses those. "Its ability to construct the necessary safety proofs is quite limited", so the output is fussier than hand-written code. The cleanup afterwards is outside the guarantee (an inference).
- **Inliner, hazards and bugs** (high, 3-0): these are the documented traps:
  - a dropped implicit conversion (`var x any = f()` with `uint8` must not become `0`);
  - effects that run a different number of times or in a different order;
  - label clashes, shadowing, and `defer` in a call that is not a tail call.

  Real bugs have been fixed in exactly these areas: "reify implicit return conversions" (`func() error { return nil }()` reduced to `nil`), plus #64836 and #62664.
- **Rename** (high, 3-0): before applying anything, rename rejects shadowing, same-block conflicts, a changed referent, and a broken statically visible interface constraint (`refactor/satisfy`). Docs: "Renaming should never introduce a compilation error, but it may introduce dynamic errors … There is no substitute for good judgment and testing."
  - **Gaps:** type errors skip the satisfy check; files excluded by build tags and unloaded packages aren't checked; interfaces satisfied only at runtime (e.g. through `any`) and reflection aren't covered. ([rename_check.go](https://go.googlesource.com/tools/+/refs/heads/master/gopls/internal/golang/rename_check.go))
- **Extract** (medium, 3-0): [golang/go#63287](https://github.com/golang/go/issues/63287): extract-method turned `...any` into `[]any`, so the output didn't compile. Fixed in gopls v0.15.0, CL 555458. This failure was loud (a build error). No confirmed case shows extract silently changing behaviour, and none shows a documented guarantee like the inliner's.
- **rf** (high, 3-0): "Rf is very very rough. Everything is subject to change, and it may break your programs." There are no tags; the latest is pseudo-version `v0.0.0-20260710193434-85dbf8d53aee`. Moves report import cycles instead of fixing them. Build, vet and tests stay necessary. ([rsc.io/rf](https://pkg.go.dev/rsc.io/rf))
- **semantic_firewall** (low, 2-1): turns Go code into SSA, renames values and blocks, sorts commutative operands, hoists loop invariants (so an index loop and a range loop match), and hashes each function's canonical IR with SHA-256.
  - **Guarantee one way only:** equivalent code gives identical fingerprints. There is no proof and no accuracy evaluation.
  - **Masked by default:** string literals, integers outside [-16,16] and floats.
  - **Reach:** v7.5.0, 37 stars, 0 importers. It's built for supply-chain detection.
  - **For todd:** at most extra "logic unchanged" evidence for an edit inside one function, and only with literal masking off. Extract, inline and move all change the fingerprints. ([pkg.go.dev](https://pkg.go.dev/github.com/BlackVectorOps/semantic_firewall))
- **Equality saturation as translation validation** (high, 3-0): both versions go into one E-PEG and axioms are applied until saturation. If the return-value and heap nodes of the two versions end up in the same class, they are equivalent, relative to the axioms and the conversion step. A failure proves nothing.
  - **Results:** Peggy validated 98 % of 3,416 Soot-optimised Java methods (and found 3 Soot bugs), plus LLVM 2.8 on SPEC 2006. Per-function figures for LLVM were refuted, so there are no reliable cost numbers.
  - **Limits:** intraprocedural (extract/inline would need inlining first), from 2009–2011, no Go frontend. ([Tate et al., POPL 2009](https://www.cs.cornell.edu/~ross/publications/eqsat/), [Stepp et al., CAV 2011](https://goto.ucsd.edu/~mstepp/peggy/pubs/cav2011.pdf))
- **HEC** (medium, 3-0/2-1): e-graph equivalence over MLIR. It checked more than 100k lines in about 40 minutes and found 2 mlir-opt bugs. It was evaluated only on loop and datapath rewrites (unrolling, tiling, fusion), not on developer refactors, and it is sound but not complete. No Go path, and minutes per run, not seconds. ([USENIX ATC '25](https://www.usenix.org/conference/atc25/presentation/yin))

## Refuted

- "The gopls docs say Extract is less rigorous than Rename and Inline" (1-2).
- "#77157: extract turned a `goto` into `return 2`" (1-2, wrong source cited).
- "semantic_firewall's Semantic Zipper ignores helper extraction" (0-3).
- "Peggy validated 64–87 % of the functions LLVM changed, at 0.15–1 s each" (1-2).
- "Code motion maps to an identical PEG, no saturation needed" (0-3).

## Open questions

- **Differential fuzzing:** can fuzzing the old and new function side by side in one test binary give strong evidence within a check's budget? How does its cost and kill rate compare with mutants on changed lines?
- **Extract:** does gopls extract have a documented preservation design like the inliner's, and how often has it changed behaviour silently rather than failing to compile?
- **Go equivalence checkers:** is there any SSA-to-e-graph or SMT/Gobra-based checker for one function, or for an extract after inlining the helper back?
- **Industry practice:** what do Google, Uber and Meta rely on to accept automated refactors, and are there published bug rates for refactoring tools?
