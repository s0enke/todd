# Go fitness functions: duplicate code, complexity, architecture

Question (2026-11-14): which Go tools detect copy-paste, cyclomatic and
cognitive complexity, and other architecture fitness functions? Which of them
work as deterministic, fast gates for coding agents, with exit codes or JSON
instead of parsed text, and ideally only on new code?

Method: a deep-research run (5 search angles, 23 sources fetched, 25 claims
put to a 3-vote adversarial check, 19 confirmed, 6 refuted). **Only duplicate
detection and complexity got confirmed claims.** Architecture rules, new-code
modes, speed and the "Building Evolutionary Architectures" angle came back
empty; see "Gaps".

todd today: `.golangci.yml` runs golangci-lint v2's default linters (errcheck,
govet, ineffassign, staticcheck, unused) plus gofmt. None of the tools below
is enabled.

## Duplicate code

| tool | detects by | default threshold | gate contract | suppression |
|---|---|---|---|---|
| dupl (golangci-lint `dupl`) | suffix tree over serialized AST **node types**; identifiers and literals ignored | 150 "tokens" (= AST nodes) in golangci-lint, 100 standalone | golangci-lint's exit code and JSON | golangci-lint excludes / nolint |
| PMD CPD | lexer **token stream**, Karp-Rabin rolling hash | `--minimum-tokens` is required, no default | exit 0 clean, **4 duplication**, 1 exception, 2 usage, 5 file failed to lex (7.3.0+, can hide duplicates) | `// CPD-OFF` … `// CPD-ON` |
| jscpd v4 | token stream, Rabin-Karp | 50 tokens and 5 lines | exits 0 even with clones unless `--exitCode N` or `--threshold P` (%) | — |

- **dupl** is AST-based, and its threshold is counted in "tokens" that are
  really AST nodes. Its README admits false positives: matches that are too
  small, or whose values differ completely. Because values are ignored, rows
  of a table-driven test are a likely false positive. That last point follows
  from how dupl works and isn't documented or measured.
  [mibk/dupl](https://github.com/mibk/dupl),
  [syntax.go](https://github.com/mibk/dupl/blob/master/syntax/syntax.go),
  [golangci-lint settings](https://golangci-lint.run/docs/linters/configuration/).
- **CPD** has the cleanest gate contract of the three, and Go code can fence
  off deliberate repetition.
  [CPD docs](https://docs.pmd-code.org/latest/pmd_userdocs_cpd.html),
  [Go support](https://docs.pmd-code.org/latest/pmd_languages_go.html).
  Example: `pmd cpd --language go --minimum-tokens 100 --dir . --format xml`.
- **jscpd** facts hold for v4.0.9. v5, a Rust rewrite, reportedly renames the
  flag to `--exit-code` and adds `--fail-on-new-clones` with a baseline or
  `--changed`, which would be a native new-code gate. Only one verifier
  confirmed that, so it's medium confidence.
  [README v4.0.9](https://cdn.jsdelivr.net/npm/jscpd@4.0.9/README.md).

## Complexity

- **What golangci-lint ships:** gocyclo (cyclomatic, per function), cyclop
  (cyclomatic, optionally averaged per package) and gocognit (cognitive,
  SonarSource spec).
  - Defaults: gocyclo and gocognit are at 30, but the docs say "we recommend
    10-20". cyclop is at 10, with its package average off.
  - Sources: [linters](https://golangci-lint.run/docs/linters/),
    [reference config](https://github.com/golangci/golangci-lint/blob/main/.golangci.reference.yml),
    [cyclop analyzer](https://github.com/bkielbasa/cyclop/blob/main/pkg/analyzer/analyzer.go).

  ```yaml
  linters:
    settings:
      gocyclo: {min-complexity: 15}
      gocognit: {min-complexity: 15}
      cyclop: {max-complexity: 10, package-average: 0.5}
  ```

- **Standalone gocognit as a gate:** `gocognit -over N` exits 1 when any
  function exceeds N. `-json` keeps that exit code. `-over 0`, the default,
  never fails.
  [cmd/gocognit/main.go](https://github.com/uudashr/gocognit/blob/master/cmd/gocognit/main.go).

**What the research says about these metrics:**
- **Cognitive complexity** correlates with how long comprehension takes and
  with subjective understandability ratings. Results are mixed on whether
  readers understand the code *correctly* (a meta-analysis of about 24,000
  evaluations). [arXiv 2007.12520](https://arxiv.org/abs/2007.12520).
- **Cyclomatic complexity is not just size.** In 17.6M Java methods and 6.3M
  C functions, raw R² between CC and SLOC was only 0.40 and 0.44, though the
  rank correlation is strong (0.80 and 0.83). So a complexity gate next to a
  length gate (funlen) carries information.
  [Landman et al.](https://homepages.cwi.nl/~jurgenv/papers/JSEP-2015.pdf).
- **As a defect predictor, CC is weak.** In 3,659 NAG Fortran subroutines with
  30 years of defect history, CC alone explained an adjusted R² of about 0.2,
  and no single metric reached 0.25. This is an unreviewed preprint, and it
  overstates its own result.
  [arXiv 1912.04014](https://arxiv.org/pdf/1912.04014).

Refuted: "CC is roughly linear in lines, so funlen and gocyclo duplicate each
other" (0-3). Also refuted: the claim that dupl is token-based (0-3).

## What this means for todd

- **Gate contract:** golangci-lint already gives todd an exit code and JSON in
  Docker, so dupl, gocyclo, cyclop and gocognit come at no extra
  tool cost. CPD's exit code 4 is the one standalone tool with a clean
  contract.
- **Duplicates in tests:** dupl's AST method will likely flag table-driven
  test rows. Run it on production files only, or use CPD with `CPD-OFF`
  regions for deliberate repetition.
- **Complexity is a readability guard, not defect prevention.** The research
  supports gating it for comprehension cost, which is the agent-steering
  argument. It does not support it for bug counts.
- **Fit with todd's rules:** a lint gate is deterministic (exit code, JSON)
  and fits "deterministic sources first". New-code-only use is the open part.
  todd already knows each check's changed lines (`cycle.ScopeOf`) and could
  filter golangci-lint's JSON issues by them, instead of relying on
  golangci-lint's `new-from-*` modes, which depend on git.

## Gaps

No confirmed claims on:
- import and architecture rules: depguard, go-arch-lint, arch-go,
  go-cleanarch, gomodguard, `internal/` packages;
- Martin's package metrics (Ca, Ce, instability) for Go, cycle detection,
  interfacebloat, nestif, funlen, maintidx;
- golangci-lint's `new-from-rev`, `new-from-patch` and `new-from-merge-base`,
  baselines, and speed on medium repos;
- fitness-function evidence from "Building Evolutionary Architectures", and
  ArchUnit-like tools for Go;
- the token-vs-AST precision trade-off. Bellon et al.'s comparison was
  refuted 1-2 as cited.

Open: whether dupl in new-code mode finds a clone whose other half sits in
unchanged code. Whether any threshold (10-20) has been validated on Go's
early-return / `if err != nil` style.
