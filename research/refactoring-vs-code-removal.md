# Refactoring vs. code removal: what AST diffs can and can't tell

Deep research for #807, the design for #157, feature removal. It ran on 2026-11-18 with 5 search angles and 19 sources fetched. It extracted 89 claims and checked 25 of them with 3 votes each: 19 were confirmed and 6 refuted. The raw result is kept in the session scratchpad; this file is the summary.

## Question

How can a tool tell, automatically and deterministically, a behaviour-preserving refactoring from a code removal, using AST or tree diffs rather than text? In particular: is a "delete-only" edit script, where a deleted node's children move up, a sound test for "pure removal", including removing an else-if branch and unwrapping a block from an if?

## Findings

1. **What "delete-only" means depends on the edit model.** (high, 3-0)
   - In Zhang-Shasha tree edit distance, deleting a node splices its children, in order, into its parent. So a delete-only script also covers unwrapping: delete the `if` and its condition, and the block's statements become unconditional.
   - A move costs a delete plus an insert, so no move ever looks delete-only.
   - The draft in #807 used this model, so it would accept unwraps.
   - Source: [Shasha, tree edit distance](https://cs.nyu.edu/~shasha/papers/tree.html).
2. **Chawathe-style differs show an unwrap as moves plus a delete.** (high, 3-0)
   - GumTree has 4 actions: update, add, delete and move. Delete removes a leaf only, and a move carries its whole subtree.
   - ChangeDistiller's own worked example turns `if (d != null) { d.foo(); d.bar(); }` into `d.foo(); d.bar();`. It reports 2 moves and 1 delete.
   - So "only deletes, no move, insert or update" is close to "only whole subtrees removed". GumTree's TreeDelete action groups the deletes of one subtree.
   - The claim that Chawathe 1996 itself has a splice delete was refuted, 0-3.
   - Sources: [GumTree, ASE 2014](https://www.labri.fr/perso/xblanc/data/papers/ASE14.pdf), [ChangeDistiller slides](https://www.ifi.uzh.ch/dam/jcr:00000000-5852-3622-0000-00002e62bcc9/SWEvol-ChangeDistiller.pdf).
3. **The matching is heuristic, so the classification is only as deterministic as the pinned differ.** (high, 3-0)
   - A minimum edit script with moves is NP-hard. GumTree aims for scripts that reflect the developer's intent, using thresholds (minHeight, minDice, maxSize).
   - Its 2024 heuristic gives median scripts 50% smaller than before on the same changes.
   - A guard built on it has to pin the version and its parameters.
   - Sources: [GumTree, ASE 2014](https://www.labri.fr/perso/xblanc/data/papers/ASE14.pdf), [Falleri and Martinez, ICSE 2024](https://conf.researchr.org/details/icse-2024/icse-2024-research-track/148/Fine-grained-accurate-and-scalable-source-differencing).
4. **Syntax doesn't establish semantics.** (medium, 3-0)
   - ChangeDistiller's authors say it "is not capable of explaining changes in semantics".
   - Its significance levels, from NONE to CRUCIAL, estimate possible impact; they don't prove it.
   - Semantic differencing (PASDA) leaves 10–15% of cases Unknown.
   - So any AST rule is a conservative proxy, and behaviour must be confirmed some other way, for example by tests.
   - Source: [Fluri et al., retrospective, 2025](https://pinzger.github.io/papers/Fluri2025-retrospective.pdf).
5. **Refactoring detectors have no "remove element" operation.** (high, 3-0)
   - RefactoringMiner models extract, inline, move, rename, merge and split. Its REMOVE_* types cover only parameters, modifiers, annotations and thrown exceptions.
   - A deletion that no refactoring accounts for is whatever the tool leaves over.
   - Source: [RefactoringMiner](https://github.com/tsantalis/RefactoringMiner).
6. **PurityChecker comes closest to "was this refactoring behaviour-preserving?".** (medium, 3-0)
   - It counts a statement removal as pure only when an overlapping refactoring, such as Inline Variable, explains it.
   - It covers 8 method-level types, in Java only.
   - Source: [PurityChecker](https://github.com/pedramnoori/RefactoringMiner).
7. **Entity-level detectors treat deletion as whatever is unmatched, under similarity thresholds.** (medium, 3-0)
   - RefDiff uses TF-IDF-weighted Jaccard similarity, with τ from 0.1 to 0.9 depending on the refactoring type.
   - Ref-Finder has deletion facts such as deleted_conditional and deleted_trycatch, which it matches against refactoring templates.
   - Sources: [RefDiff](https://arxiv.org/pdf/1704.01544), [Ref-Finder](https://web.cs.ucla.edu/~miryung/Publications/fse10-reffindertool.pdf), [detector survey](https://arxiv.org/pdf/1808.02320).
8. **Refactoring catalogues explain only a minority of real equivalent rewrites.** (medium, 3-0)
   - On 100 functionally equivalent Java method pairs, RefactoringMiner explained on average 0.200 of the token-level difference, and fully decomposed only 2 pairs.
   - Source: [FEMP study, 2025](https://arxiv.org/pdf/2508.11993).

## Not found

- **Feature removal and dead-code removal studies** (how often they happen, how tests go with them): no claim survived verification.
- **Mutation testing, test impact analysis and TDD or CI guards** facing deleted code and deleted tests: no claim survived either.
- So no source backs or rejects a rule like "delete production code, watch exactly those tests fail, then delete exactly those tests". todd's rule would be new.

## What this means for #807

- **Use the strict model, not the splice model.** A pure removal is one where every node either stays unchanged in place, or goes together with all its descendants. No moves, inserts or updates. That excludes unwrapping (finding 2). The splice model from the draft would let unwraps through (finding 1).
- **But the strict model also excludes the elseif example.** Removing `else if b {B}` while keeping `else {C}` moves C up from the inner `If` into the outer `If`'s else slot: `If(a, A, else: If(b, B, else: C))` → `If(a, A, else: C)`. That's a move, so the strict rule calls it not a removal. To allow it, todd would need a named exception, such as "hoist an else-chain's tail into the deleted link's slot". The grilling has to decide whether that exception is worth having, since C now also runs for the inputs b used to catch.
- **Behaviour comes from the tests, not from the diff** (finding 4). The broken-set rule from the draft does that job.
- **A todd-native alternative** (the report's open question 4, not in any source): a removal is sound if the removed code was run only by the tests the removal breaks. The coverage map already records which tests ran which lines, so this is deterministic without any AST differ, and it covers both the elseif and the unwrap case through the tests. Worth grilling alongside, or instead of, the AST rule.
- **Pin the differ.** If an AST rule is used, its matcher has to be part of the adapter and pinned (finding 3), the way the Go adapter's `shape.go` is today.

## Caveats

- Most evidence is for Java: RefactoringMiner, PurityChecker, RefDiff 1.0, Ref-Finder, and the GumTree and ChangeDistiller examples.
- How Go's AST maps onto these models (`IfStmt.Else` chains, `BlockStmt`) wasn't checked.
- Several sources are written by the tools' own authors.
- The list of pitfalls (removed guard clause, removed else branch, removed error handler, removed side-effecting call) is synthesis, rated low.
