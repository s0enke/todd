# Declaration-line mutants: spike (2026-11-19)

The question: can the Go adapter tell, from `go/parser` and `go/types` alone, which lines are non-executable declarations, and which executable lines use what each one declares? With that, the core can give such a mutant the tests that cover those lines, where today `covcache.PlanFor` skips it (no coverage block) and counts it as survived (#315, #650).

The tool (scratch, not in the repo) is about 200 lines on `golang.org/x/tools/go/packages` (`NeedSyntax|NeedTypes|NeedTypesInfo`, with tests).

- **Non-executable line:** every line of a `const`, `var` or `type` spec outside any function body or function literal. Struct fields and interface methods also own their own lines.
- **Use:** every `TypesInfo.Uses` identifier and `Selections` selector inside a body.
- **Indirect use:** a declaration that uses another one passes it on, as in `const B = A + 1`; the uses close transitively.

## Results on main (todd's own non-test code)

| | lines |
|---|--:|
| non-executable declaration lines | 2,136 |
| with at least one executable use | 2,128 (99.6 %) |
| without | 8 (two interfaces, `base.Classifier` and `cycle.Base`) |

Checked afterwards: the 8 lines are the `type X interface {` header, the closing brace and the doc comments inside those two interfaces. They belong only to the type name, which is used only in signatures (never on an executed line). The method lines between them did resolve, for example `Classify` to `base.go:41` and `52`. None of the 8 holds anything a mutator changes, so every declaration line with a possible mutant found a use.

- **`judge.go:45` `const MaxListed = 10`** (#650's case): production uses at `judge.go:114`, `118` and `119`. In judge's coverage profile, line 45 is in no block, while 114, 118 and 119 are in blocks that ran. So the coverage map already holds the tests for those use lines. There are 6 more uses in `judge_test.go`.
- **`lang.go:203` (`FailureOutput.FailedOutput`, the interface signature from #802):** uses at `runner/failures.go:15` and `19`.
- **Cost:** the typed load of `./...` takes 0.85 s, and one package 0.28 s (warm build cache, local Docker). Uses of an exported name sit in other packages, so the load needs the whole module.

## PHP (todd-php image: Codeception 5.3.7, Xdebug 3.5.3, `--coverage-phpunit`)

A spike copy of `internal/lang/php/testdata/coverage`: `Calc` gains `public const LIMIT = 10` (used in `add`) and `private int $offset = 3` (used in `shifted`). `testMultiplies` takes its data from a provider that calls `Calc::pairs()`. The coverage XML (`<line nr><covered by>`, which Infection's coverage also reads) gives:

| line | coverage XML |
|---|---|
| 6 `const LIMIT = 10` | no entry (not executable) |
| 7 `private int $offset = 3` | no entry |
| 11 (`add`, uses LIMIT) | covered by `CalcTest:testAdds` |
| 16 (`shifted`, uses $offset) | covered by `CalcTest:testShifted` |
| 21–25 (`pairs`, run only by the data provider) | `executed="0"`: no test |
| 30 (`mul`) | covered by `CalcTest:testMultiplies`, count 2 (data sets are not named) |

So there are two gaps on PHP, and the tools don't close either:

1. **Constants and property defaults:** the same gap as Go's declaration lines. Their uses are covered.
2. **Code run only by a data provider:** PHPUnit runs providers before the tests and credits the coverage to none. A mutant in `pairs()` changes the expected products, so `testMultiplies` would kill it. Yet coverage gives it no test, `PlanFor` skips it, and it counts as survived: a false block.

Both fit one adapter answer, "the lines that stand for this line": for a constant, the lines that use it; for a provider-only line, the test method whose `DataProvider` names that provider. Since the second lands in a test file, the test-file-line mapping (below) is needed for both languages.

## Findings for the design

- **Who does what:** detection lives in the adapter, logic in the core. The adapter answers "for this file:line, the lines that stand for it", or nothing for an executable line or a language without the answer (toy, PHP). The core takes the covering tests of those lines from the map, as for any mutant.
- **Uses in test files:** the coverage map holds production lines only. A use in a `_test.go` file needs mapping to its test function (the adapter's Shape knows the functions), or reuse of `Mentions`. To decide in the spec.
- **Fallback:** a declaration with no executable use (the 8 lines) falls back to the package's tests. In practice those are interface method lines, whose type mutants don't compile anyway (dropped, Q101).
- **When to answer:** only for mutants `PlanFor` would skip, so checks without declaration mutants pay nothing.
