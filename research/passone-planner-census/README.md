# passone planner census (#1128)

A census of the pass-one planner: for every mutant mutago lists in todd's own
packages, does the planner switch it in place, or does it fall back, and for
which reason. #1128 widens the planner (AST diff, then `block` and `clause`
switch kinds) so that statement and branch mutants switch instead of arriving as
whole-file fallbacks. The acceptance criteria are before/after fallback counts,
so the same measurement tool has to run at both points. This is that tool, kept
so the "after" run is the same code as the "before".

## Where the code is

`internal/lang/golang/passone/census_test.go`, behind `//go:build census`.

It calls the unexported `switchFile` and `mutantOverlay`, so it lives in the
`passone` package: the owning tool answers, with no hand-copy of the planner's
rules (repo rule in CLAUDE.md). The build tag keeps it out of `go test ./...`
where the tag is not set, and out of the self-guard's build; it compiles only
under `-tags census`. The refactor service sets the tag (#1683), so a
`go test ./...` there runs the census.

## How to run it (go service)

```
docker compose run --rm go \
  go test -tags census -run TestCensus -v -count=1 -timeout=40m \
  ./internal/lang/golang/passone/
```

It lists each product package with mutago, applies each mutant's diff to form
the overlay, and runs the real `switchFile`, tallying switched against fallback
by reason. It reads no toolchain of its own beyond mutago and prints totals, a
fallback-reason histogram, and a per-package table. `switchFile` is a pure
go/ast function and the mutago listing is deterministic, so the counts do not
depend on the service; the php shadow gives the same numbers.

Dot-dirs, `testdata`, `vendor` and the `poc/` spike fixtures are skipped, which
leaves todd's 30 product packages. Set `TODD_CENSUS_PKGS` (comma-separated,
module-relative, e.g. `internal/judge,internal/runner`) to measure a subset.

## Results: baseline (2026-12-08)

5747 mutants over 30 packages:

| outcome | count | share |
|---------|------:|------:|
| switched in place | 1435 | 25.0% |
| fell back | 4312 | 75.0% |

Fallback reasons (share of the 4312 fallbacks):

| count | share | reason |
|------:|------:|--------|
| 2063 | 47.8% | statement in a header slot |
|  801 | 18.6% | non-boolean expression |
|  796 | 18.5% | overlapping site |
|  310 |  7.2% | constant context |
|  291 |  6.7% | unswitchable statement |
|   51 |  1.2% | replacement is not an expression |

`statement in a header slot` is the reason #1128 targets. Today a `statement`
or `branch` mutant of a top-level statement trims to the enclosing function body
(`*ast.BlockStmt`), which is not in a statement list, so `classify` returns this
reason. The AST diff plus the `block` and `clause` kinds are what move those
into a switch. This bucket also holds genuine header-slot statements (for-init,
if-init, and so on) that the AST diff will not switch, so 2063 is an upper bound
on the win. `non-boolean expression` (801) is #1105's domain. `overlapping
site` (796) is the single-switch-per-place limit of the scheme. The rest are the
tail.

## Results: after the AST diff (2026-12-08, #1128 step 1)

`siteOf` now walks the original and overlay parse trees to the deepest differing
pair and classifies that node (commit `1e734ad`), in place of the byte trim and
the innermost-node lookup. The `block` and `clause` switch kinds are step 2, so
a mutant whose deepest pair is a block or clause — a branch/if mutant among them
— still falls back.

5826 mutants over 30 packages:

| outcome | count | share |
|---------|------:|------:|
| switched in place | 3387 | 58.1% |
| fell back | 2439 | 41.9% |

Fallback reasons (share of the 2439 fallbacks):

| count | share | reason |
|------:|------:|--------|
|  862 | 35.3% | overlapping site |
|  820 | 33.6% | non-boolean expression |
|  365 | 15.0% | statement in a header slot |
|  310 | 12.7% | constant context |
|   82 |  3.4% | unswitchable statement |

The switched share rose from 25.0% to 58.1%. `statement in a header slot` fell
from 2063 to 365: a statement/remove mutant lands on its own statement now
rather than the enclosing function body, so it switches. The 365 that remain are the genuine
header-slot statements and the branch/if mutants that land on a block.
`unswitchable statement` fell from 291 to 82. `overlapping site` rose from 796 to
862, since more switchable mutants compete for the same place. `replacement is
not an expression` (51) is gone. The mutant set grew by 79 (5747 to 5826)
because astdiff.go, added by this change, is itself a measured package's source.

## Results: after the block and clause kinds (2026-12-08, #1128 step 2)

`classify` now returns a `block` or `clause` site for a mutant whose deepest
differing pair is an `*ast.BlockStmt` or `*ast.CaseClause`, and `siteOf` takes
the inner statement-list range so the switch keeps the braces or the case header
the grammar needs. `keep` takes sites smallest span first and keeps each one
that overlaps nothing kept so far, so a block or clause switches only when no
smaller site inside it is switched.

5848 mutants over 30 packages:

| outcome | count | share |
|---------|------:|------:|
| switched in place | 3905 | 66.8% |
| fell back | 1943 | 33.2% |

Fallback reasons (share of the 1943 fallbacks):

| count | share | reason |
|------:|------:|--------|
|  827 | 42.6% | non-boolean expression |
|  806 | 41.5% | overlapping site |
|  310 | 16.0% | constant context |

The switched share rose from 58.1% to 66.8%. `statement in a header slot` (365)
and `unswitchable statement` (82) are gone: a statement or branch mutant whose
deepest pair is a block or clause now switches that statement list instead of
falling back. `overlapping site` fell from 862 to 806: smallest span first keeps
the smaller of two overlapping sites, so an expression or statement inside a
block switches and the block around it falls back, where the start-order rule
had kept the block and dropped the inner site. `non-boolean expression` (827)
and `constant context` (310) are unchanged, as those mutants were never a block
or clause. No mutant fell back with `block or clause changed kind`, the reason
`siteOf` returns when the overlay replaces a block or clause with a statement of
another kind: the case is real but does not arise in todd's own source. The
mutant set grew by 22 (5826 to 5848) because plan.go, widened by this change, is
itself a measured package's source.

## Results: after nesting overlapping sites (2026-12-10, #1251)

Before this change (main 8e893205), 1392 of 6331 mutants fell back as
`overlapping site`. Every one was a site holding kept sites; none overlapped a
kept site partly. The largest shapes were an expression around an expression
(906), a block around a statement (135) and a statement around an expression
(123). Now a site that holds kept sites switches too: its mutant arm is its
mutated text, and its original arm holds the switches of the sites inside it.
Only one mutant is active per test run, so the inner switches take their
original there. A site that partly overlaps a kept site still falls back with
`overlapping site`.

6407 mutants over 30 packages:

| outcome | count | share |
|---------|------:|------:|
| switched in place | 6123 | 95.6% |
| fell back | 284 | 4.4% |

Fallback reasons (share of the 284 fallbacks):

| count | share | reason |
|------:|------:|--------|
|  255 | 89.8% | constant context |
|   16 |  5.6% | unnameable type |
|    9 |  3.2% | constant operand of a constant expression |
|    2 |  0.7% | statement in a header slot |
|    2 |  0.7% | untyped expression |

The switched share rose from 73.6% to 95.6%. No site fell back as
`overlapping site`, so no partial overlap arises in todd's own source. No two
switched groups share a place with different kinds, so the kind order nest uses
for that case is pinned only by its unit test. internal/check went from 78 to
16 fallbacks (352 to 360 mutants), internal/cycle from 98 to 3. The mutant set
grew by 76 (6331 to 6407) because main moved on and the planner itself grew.
