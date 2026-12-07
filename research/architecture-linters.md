# Architecture linters for the adapter boundary

The modularity review of 2026-12-07 (`docs/modularity-review/2026-12-07/`) found the core leaking into the Go language adapter. `internal/lang/golang/passone.go` imported `internal/mutation` for `PlanEntry` and `Plan`. In the other direction, `internal/mutation` type-asserts the adapter to four private interfaces (`passOner`, `passOneRerunner`, `passOneFingerprinter`, `passOneSelector`). Can an architecture tool, like ArchUnit for Java or deptrac for PHP, catch this automatically?

**Short answer.** For imports, yes. All three Go tools tried flag `passone.go:16` and exit 1:
- depguard, inside golangci-lint;
- go-arch-lint;
- arch-go.

None catches the private-interface assertions. Go satisfies an interface by method set alone, so the adapter fits `passOner` without importing anything. go-arch-lint's `deepScan` is the only option aimed at calls rather than imports, and it doesn't flag them either (measured). That half needs a small custom `go/analysis` check, or no check at all once the prefactor before #1118 replaces the four interfaces with one `lang` capability.

**Recommendation.** Use depguard. golangci-lint v2.15.0 is already pinned in `compose.yaml` and runs in CI through `make check`, so it is about 25 lines of `.golangci.yml` and no new tool. Use go-arch-lint only if the whole package map should become a written rule (see "What go-arch-lint found besides").

## Setup (measured)

- Tree: `main` at 709ebc4, which still has the `golang → mutation` import.
- Everything in Docker:
  - golangci-lint: `golangci/golangci-lint:v2.15.0`;
  - go-arch-lint v1.14.0 and arch-go v1.7.0: `go install` inside `golang:1.27-bookworm`.
- Configs: [architecture-linters-spike/](architecture-linters-spike/).
- Rules:
  1. Adapter production code (`internal/lang/golang/**`, `internal/lang/php/**`) may import only `internal/lang`, `internal/runner`, `internal/judge` and its own subpackages.
  2. Only `cmd/todd` imports an adapter (depguard config only).

## Results (measured)

| Tool | Flags `golang → mutation` | Location | Exit | Wall time | Output |
|---|---|---|---|---|---|
| depguard (golangci-lint v2.15.0) | yes | `internal/lang/golang/passone.go:16:2` | 1 | 0.6 s (warm cache) | text; golangci-lint also has JSON/SARIF output |
| go-arch-lint v1.14.0 | yes | `/internal/lang/golang/passone.go:16` | 1 | 1.4 s | text, or `--json` with `ComponentName`, `ResolvedImportName`, `Reference.Line` |
| arch-go v1.7.0 | yes | package only (`internal/lang/golang`), no file or line | 1 | 1.5 s | text table plus compliance and coverage rates |

Rule 2 holds on `main` today: only `cmd/todd` imports `internal/lang/golang` or `internal/lang/php` from production code.

### Tool notes

**depguard**
- Allow lists or deny lists per file glob, with `$gostd`, `$test` and `!` negation.
- `list-mode: strict` makes everything not on the allow list an error.
- Only imports.
- The rule runs where golangci-lint runs: `make lint` and CI. The guard hook doesn't run the linter.

**go-arch-lint**
- Every Go file must belong to a component. Files outside any component are "notices", not errors, so `poc/`, `research/` and `reports/` were excluded.
- Each component lists what it may depend on (`mayDependOn`, or `anyProjectDeps`).
- This is the closest to deptrac: a layer map of the whole repo.
- `deepScan` checks implementations injected through function arguments. A type assertion `l.(passOner)` isn't an injection, so it stays unflagged.

**arch-go**
- Rules per package pattern: `shouldOnlyDependsOn`, `shouldNotDependsOn`, function size and naming rules.
- Reports the package, not the line.
- Its "coverage rate" (27% here) counts packages that no rule covers, which turns a partial rule set into a FAIL.
- It checked `internal/lang/golang/contract` as passing. The `contract` package imports `mutation` only in `_test.go` files, so test files appear to be outside its scan. Inferred from this run, not checked in arch-go's source.

## What go-arch-lint found besides (measured)

A first, guessed component map allowed `internal/runner` to import only `lang` and `judge`. go-arch-lint then flagged five more imports, all in `internal/runner`:
- `outcomes`: `dirty.go:9`, `run.go:15`, `storedunits.go:8`;
- `covcache`: `run.go:13`;
- `toddignore`: `shadow.go:8`.

They aren't bugs. They show that no written layer rule exists yet for the shared packages: is `runner` infrastructure below the core, or part of it? A full component map would force that decision. depguard's adapter-only rule doesn't.

## Test files

- `internal/lang/golang/ignore_test.go` and `contract/survivors_test.go` import `mutation` on purpose: they run the core against the adapter.
- depguard (`!$test`) and go-arch-lint (`excludeFiles: ^.*_test\.go$`) were set to skip test files.
- arch-go appears to skip them by default (see above).
- If test imports should count too, those tests need their own package outside the adapter.

## The private-interface half (not built)

A `go/analysis` analyzer:
- reports a `TypeAssertExpr`, or a type-switch case, whose operand's static type is an interface declared in package `lang`, and whose asserted type is an interface declared elsewhere;
- uses only `types.Info`, with no text matching;
- is about 50 lines, run through `go vet -vettool` or a `singlechecker` binary.

On `main` it would report four sites in `internal/mutation/mutation.go`: lines 130, 153, 211 and 215. Inferred from the source, not run. The prefactor's step 3 removes those sites, so the analyzer would only guard against the pattern coming back.

## Where a rule runs

| Place | Catches the import when |
|---|---|
| CI (`make check`) | always, on the PR |
| guard hook | only if the rule is a Go test in a package whose test binary the edit changes (Q66: an import change reruns the importing packages' tests). A linter config isn't run by the guard. |

Related: [hexagonal-architecture-fit.md](hexagonal-architecture-fit.md) (where ports belong), [go-fitness-functions-dup-complexity.md](go-fitness-functions-dup-complexity.md) (other golangci-lint gates), `reports/Architecture diagrams checked against the code.md` (its open question 1 is answered here for imports).
