# One mutation pass: can mutago v2.10.37 just list the mutants?

#132 wants one mutation pass instead of two. todd keeps its own parallel loop, the one pass 2 already has: apply the mutant's diff to the file in a shadow copy, then run the tests that cover the mutant's line. mutago's only job would be to **list** the mutants (file, line, mutator, unified diff), fast and without running tests. [one-pass-mutation-tools.md](one-pass-mutation-tools.md) found that `--dry-run` only counts, `--no-exec` writes no report, and `--exec` forces one worker. This note checks whether mutago can still list mutants cheaply, and how.

**Short answer:** yes, with no upstream change. **`--exec=true`** (or `--exec=false`) gives the list. mutago then runs `/usr/bin/true` as the "test" for every mutant, and every mutant lands in `report.json` as killed (or escaped), with `id`, `mutatorName`, `originalFilePath`, `originalStartLine` and `diff`.
- **Speed:** 571 mutants of `./cmd/todd` in 1.0–1.4 s with the prebuilt binary, and 3.4 s through todd's own warm `go run …@v2.10.37` (measured). The normal run takes 122 s.
- **Same mutants:** the set matches a normal run's report.json exactly, on both fixtures (measured).
- **Serial is fine:** the one worker that `--exec` forces costs about 2 ms per mutant, because the script does nothing.
- **What the other routes give:**
  - `--no-exec` plus `--do-not-remove-tmp-folder` (B) does let todd rebuild the diffs. It loses the mutator name and the stable ID, and gets about 4% of the lines wrong.
  - No other flag lists mutants (C).
- **Upstream (D):** only needed to make the trick official. See the request below.

```
todd one-pass loop (per gated edit)
───────────────────────────────────────────────────────────────────────────
shadow copy (edit applied)
  │
  ├─ coverage map: per-test line coverage across packages   (#118 slice 2)
  │
  ├─ mutago --exec=true --no-diffs --output-statuses=x ./<pkg>   ~1–3 s, serial, no tests
  │     └─ report.json .killed[] = every mutant: id, file, line, mutator, diff
  │
  ├─ keep mutants on changed lines             (lines map, as today)
  │
  └─ parallel, GOMAXPROCS slots (survivingAllTests as today):
        applyDiff(file, m.Diff) → own shadow
          covered line   → run the tests that covered it
          uncovered/embed→ whole test run
        green → survivor → deny "over-implemented"
```

Sources: mutago at tag v2.10.37 (commit c4818e6), read from a shallow clone. Base URL: `https://github.com/quality-gates/mutago/blob/v2.10.37/`.

**How the runs were made.** Each result is marked **measured** (with the command), **from source**, or **inference**. All runs were in Docker on this machine (4 cores):
- `docker run --rm -v <fixture>:/w -w /w -v todd-go:/go -e GOCACHE=/go/cache -e CGO_ENABLED=0 golang:1.26` (Go 1.26.10);
- todd's config (`json_output: true`, `skip_without_test: false`, `skip_with_build_tags: false` and the 15 enabled mutators from `internal/lang/golang/mutation.go`), written to `.todd-mutago.yaml`, plus `--exec-timeout=60`;
- a binary built once from the tag, unless "go run" is stated.

Wall times are taken inside the container around the mutago call only, so Docker start-up is not included.

**Contention.** Another Docker job (`golang:1.26`, another PoC) ran during the re-timed runs. Those numbers are marked "under contention". Earlier runs were not checked for contention, and they gave the same numbers.

**Fixtures:**
1. A module with one package `calc`: `Price(n, unit)` with `*`, `if n >= 10`, `-`, `/`, `+ 1`, and one test. 14 mutants.
2. A clone of todd at `488c693` (main), target `./cmd/todd` (`main.go`, `shadow.go`; the package has no tests of its own). 571 mutants.

## Comparison

| Route | Fast (571 mutants of cmd/todd) | File | Line | Mutator | Diff | Stable ID | Structured | Parallel |
|---|---|---|---|---|---|---|---|---|
| **A** `--exec=true` (or `false`), report.json | **yes**: 1.0–1.4 s binary, 3.4 s `go run` warm | yes | yes (AST line, same as a normal run) | yes | yes, byte-identical | yes | **yes**: report.json | mutago serial (about 2 ms per mutant); todd's loop stays parallel |
| B `--no-exec --do-not-remove-tmp-folder` | yes: 0.34–0.40 s, plus rebuilding the diffs | yes (path under the tmp dir) | approximate: the first changed line ≠ AST line for 21 of 545 | **no** | yes, rebuilt byte-identical | **no** (`.<n>` is a per-file counter) | files only, no metadata | no workers (written inline) |
| C1 `--logger-agentic-json` with A | same as A (1.5 s) | yes (module-relative) | yes (physical line) | yes | yes | yes | yes, but only for escaped mutants, so it needs `--exec=false` | as A |
| C2 `--dry-run` | 0.2–0.3 s | per-file heading only | no | counts only | no | no | text table | — |
| C3 `--run-mutant-id` | 0.36 s for one | yes | yes | yes | yes | input | report.json (with A) | one mutant per run |
| C4 `--verbose` / `--debug` | — | text | text | text | text | text | **no**: console text | — |

## A. `--exec` with a script that exits at once

**From source:**
- **Exit codes.** `--exec` is split with `strings.Fields` ([engine.go L860-L868](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/engine/engine.go#L860-L868)), so `--exec=true` runs `true` from PATH. The script's exit code is the verdict: 0 killed, 1 escaped, 2 skipped, anything else errored ([L1895-L1906](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/engine/engine.go#L1895-L1906)). A start failure or a timeout gives 3, which is errored ([L1813-L1828](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/engine/engine.go#L1813-L1828)).
- **The diff and the line.** Before the script starts, mutago writes the mutant file ([L1626-L1628](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/engine/engine.go#L1626-L1628)). It then computes `mutant.Diff` with its own `diff --label=Original --label=New -u` ([L1784-L1788](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/engine/engine.go#L1784-L1788)). The mutator name, the file and the AST line were already set at discovery ([L685-L695](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/engine/engine.go#L685-L695)), and so was the stable ID ([L705-L710](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/engine/engine.go#L705-L710)). The script's job therefore adds nothing to the report entry except the verdict.
- **The report.** `report.json` is written after the run whenever `json_output` is set ([L1250-L1269](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/engine/engine.go#L1250-L1269), [L1300-L1305](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/engine/engine.go#L1300-L1305)). It is the whole `Report` marshalled ([maker.go L137-L159](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/reportmaker/maker.go#L137-L159), [report.go L19-L76](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/models/report.go#L19-L76)).
- **No tests at all.** A custom exec skips the baseline `go test` ([L884-L886](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/engine/engine.go#L884-L886)). It also skips the per-test map ([L537-L542](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/engine/engine.go#L537-L542)). Coverage runs only with `--coverage`, which todd does not pass ([L504-L516](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/engine/engine.go#L504-L516)). So no `go test` runs.
- **Same mutants as a normal run.** Admission (`mutantScope.Admit`: git diff, `--run-mutant-id`, blacklist, duplicates) is the same in every mode ([scope.go L47-L64](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/engine/scope.go#L47-L64)).
- **One worker.** `--exec` forces it ([L1086-L1095](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/engine/engine.go#L1086-L1095)).
- **Quiet console.** `--no-diffs` and `--output-statuses` change only the console ([options.go L11-L12](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/models/options.go#L11-L12)). Diffs of killed mutants are printed only with `--debug` ([L1918-L1929](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/engine/engine.go#L1918-L1929)). Escaped ones are printed unless `--no-diffs` is set ([L1936](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/engine/engine.go#L1936)).

**Measured, fixture 1** (`mutago --config=.todd-mutago.yaml --exec-timeout=60 <args> ./calc`):

| Args | Wall | killed / escaped / skipped / errored |
|---|---|---|
| (normal run) | 3009 ms | 5 / 9 / 0 / 0 |
| `--exec=true` | 102 ms | 14 / 0 / 0 / 0 |
| `--exec=false` | 91 ms | 0 / 14 / 0 / 0 |
| `--exec=/t/skip.sh` (`exit 2`) | 61 ms | 0 / 0 / 14 / 0 |

In all three exec runs, the set of (id, file, originalStartLine, mutatorName, diff) over all categories was **identical** to the normal run's set. The check was `jq` over `[.killed,.escaped,.skipped,.errored,.notCovered]`, then `sort`, then `diff`. Mutago's exit code was 0 every time, since todd sets no quality gate.

**Measured, fixture 2** (`./cmd/todd`, 571 mutants):

| Args | Wall | Notes |
|---|---|---|
| normal run, `--workers=2` | 122 028 ms | 570 escaped, 1 skipped (did not compile) |
| `--exec=false` | 1712–2022 ms (3 runs) | prints 570 escaped diffs, 321 KB stdout |
| `--exec=true --no-diffs --output-statuses=x` | 1007–1366 ms (3 runs); 1297–1357 ms (3 runs **under contention**) | 1 KB stdout, report.json 492 KB |
| `--dry-run`, for the start-up cost | 315 ms; 196–218 ms **under contention** | package load and parse only |
| todd's own `sh -c` line via `go run …mutago@v2.10.37`, `--exec=false` | 6663 ms first, 3383 ms second | `go run` adds about 1.5–2 s when warm |

- **Throughput:** about 410–570 mutants per second for the whole run. The marginal cost is (1300 − 200) ms / 571 ≈ 2 ms per mutant: a fork of `diff` plus a fork of `true`.
- **Same set:** identical to the normal run's set, all 571, including the 1 mutant the normal run skipped as "build failed".
- **Stable IDs:** two `--exec=false` runs gave identical sets.

**What the script gets** (measured with an `env` dump script):
- `MUTATE_CHANGED=/tmp/mutago-<rand>/calc/calc.go.<n>`
- `MUTATE_ORIGINAL=calc/calc.go`
- `MUTATE_PACKAGE=example.com/fix1/calc`
- `MUTATE_TIMEOUT`, `MUTATE_DEBUG`, `MUTATE_VERBOSE`

It gets no line, no mutator and no ID (from source, [L1801-L1808](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/engine/engine.go#L1801-L1808)). For the listing route this does not matter, because the report carries all four fields.

**Caveats:**
- **The verdicts are fake.** `--exec=true` tells mutago that every mutant was killed. todd must read the list from `killed`, and must ignore the summary and MSI (100%). Inference: this relies on two behaviours mutago does not promise. One is that a custom exec skips the baseline (documented in the comment at [L870-L883](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/engine/engine.go#L870-L883)). The other is that its exit code is the verdict. A one-line scenario test in todd would catch a change in either.
- **Mutants that do not compile are now in the list.** The normal run calls them skipped through a text match on `[build failed]` ([L1772-L1777](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/engine/engine.go#L1772-L1777)). Today pass 1 drops them, because they are neither Escaped nor NotCovered. In the one-pass loop they reach `shadowResult`. Inference: a failed build is not green, so they would not count as survivors. But the build failure must not turn into a todd-error (see Open questions).
- **Timeouts don't matter here.** `--exec-timeout` cannot fire, because `true` returns at once. The "timeout counts as errored" cost from the earlier note disappears, since todd's loop owns the timeout.
- **No `.git` in the target.** In the clone, which still had its `.git`, the normal run failed with exit 3: "Cannot resolve the package of [...]" ([L931-L938](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/engine/engine.go#L931-L938)). `go list` hit "error obtaining VCS status", and `goListImportPath` turns any error into "" ([gotest.go L257-L264](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/engine/gotest.go#L257-L264)) (measured). The `--exec` runs were not affected, since they do not call `go list` for the test target. todd's shadow has no `.git`, so this is a PoC artifact. It matters if ADR 0005 ever puts a `.git` into the shadow ([shadow-copy-with-git.md §6](shadow-copy-with-git.md)).

## B. `--no-exec` plus `--do-not-remove-tmp-folder`

**From source:**
- **What gets written.** `--no-exec` selects `generateSink` ([mode.go L28-L37](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/engine/mode.go#L28-L37), [L61-L70](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/engine/mode.go#L61-L70)). It writes each admitted mutant inline, with no workers, to `<tmp>/<file>.<mutationID>` ([mode.go L136-L145](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/engine/mode.go#L136-L145), [engine.go L839-L842](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/engine/engine.go#L839-L842)). The original goes next to it as `<file>.original` ([L573-L583](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/engine/engine.go#L573-L583)).
- **No report.** `finish` writes no report ([mode.go L149-L158](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/engine/mode.go#L149-L158)). The mutant's name, line and ID exist in memory but are thrown away.
- **Where the tmp dir is.** It is `os.MkdirTemp("", "mutago-")` ([L353-L363](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/engine/engine.go#L353-L363)). Setting `TMPDIR` to an empty directory makes it the only child there, so todd can find it without parsing anything. It is kept only with `--do-not-remove-tmp-folder` ([L1240-L1242](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/engine/engine.go#L1240-L1242)).
- **What the file number means.** `mutationID` counts every mutation of the file, rejected ones included ([L642-L658](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/engine/engine.go#L642-L658)). Mutators run in sorted order ([mutator.go L51-L61](https://github.com/quality-gates/mutago/blob/v2.10.37/mutator/mutator.go#L51-L61)). So `.<n>` is not the stable ID and does not name the mutator.

**Measured** (`TMPDIR=/w/.tmpB mutago … --no-exec --do-not-remove-tmp-folder ./cmd/todd`):
- **Speed and output.** 355 and 400 ms, 571 mutant files. The tmp dir is `0700` and owned by root, so todd would need to read it from inside the container.
- **Rebuilding the diffs.** A shell rebuild with `diff --label=Original --label=New -u <f>.original <f>.<n>` per file took 2875 ms. A Go version would be faster (inference). All 571 rebuilt diffs are byte-identical to the normal report's diffs.
- **Line.** Taking the first differing line (`cmp`) as the line matched mutago's `originalStartLine` for 524 of the 545 mutants whose diff is unique. It differed for 21: statement/remove 15, branch/case 3, loop/break 2, branch/else 1, for example line 671 vs 673. `diff` aligns a removed block at the earliest equal context, not at the AST node. Fixture 1: 14 of 14 matched.
- **Mutator: not recoverable.**
  - **Not from the diff.** In cmd/todd, 13 diffs are shared by two mutants each, always one branch/if and one statement/remove, with different IDs. Even the normal report can't be mapped from diff to mutator.
  - **Not from the debug output.** `--debug` prints only `Mutator <name>` once per mutator walk, and nothing per mutant ([L636](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/engine/engine.go#L636); measured on fixture 1). Reconstructing the mutator from that would mean parsing console text, plus guessing how many mutants each mutator produced.
  - **Only with extra runs.** One `--no-exec` run per mutator (`enable_mutators: [x]`) would be structured, but it costs 15 runs, about 15 × 0.35 s (inference).
- **Verdict:** this route needs text work (diff hunks, or first-difference lines) to get a line that is not quite mutago's, and it has no mutator name and no ID. todd's deny message names the mutator. Rejected in favour of A.

## C. Other flags

- **`--logger-agentic-json`** writes `mutago-agentic.json` with `id`, `file`, `line`, `mutator` and `diff`, plus context lines and a kill hint. But it covers **only escaped** mutants ([maker.go L268-L305](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/reportmaker/maker.go#L268-L305)), and it is written in the same post-run step as report.json. So it is route A with `--exec=false`.
  - Measured: 571 entries in 1527 ms. (id, file, line, mutator) equals report.json's escaped (id, physical filename, physical line, mutator). The file is 729 KB.
  - It gains nothing over report.json for todd.
- **`--run-mutant-id=<id>`** admits one mutant ([options.go L40](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/models/options.go#L40), [scope.go L53-L55](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/engine/scope.go#L53-L55)). Measured with `--exec=true`: 364 ms, a report with exactly that one mutant. It is useful to re-fetch one mutant, not to list them.
- **`--dry-run`** counts per file and mutator, and prints a text table ([mode.go L96-L126](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/engine/mode.go#L96-L126)). Measured: "Total: 571 mutation(s)". It has no lines or diffs.
- **`--verbose` / `--debug`** print `KILLED cmd/todd/main.go:140 (arithmetic/base)` lines and diffs ([L1649-L1665](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/engine/engine.go#L1649-L1665)). That is console text, and the repo rule rules it out.
- **`--list-files`, `--print-ast`, `--list-mutators`:** none of them lists mutants ([options.go L23-L29](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/models/options.go#L23-L29)).

## D. Upstream request (optional)

Route A works today. The request only makes the trick official and saves the fork of `diff` plus the fork of `true` per mutant. Draft:

> **`--no-exec` (or a new `--list-mutants`): write the configured reports.** Today `generateSink.finish` skips all reports ([mode.go L149-L158](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/engine/mode.go#L149-L158)), so a tool that drives its own test loop must run `--exec=true` and read every mutant as "killed". Proposal: in `generateSink.admit` ([mode.go L136-L145](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/engine/mode.go#L136-L145)) append `prepared.mutant` with its diff (`computeDiff`, [engine.go L1695-L1714](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/engine/engine.go#L1695-L1714)) to a new `Report.Listed []Mutant` (`json:"listed,omitempty"`, [report.go L19-L32](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/models/report.go#L19-L32)), and in `finish` call `writeAllReports` ([engine.go L1300](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/engine/engine.go#L1300)) without summary or gates. With `--list-mutants`, also skip writing the mutant files. Each entry keeps `id`, `checksum`, `mutatorName`, `originalFilePath`, `originalStartLine`, `location` and `diff`, as in a normal run.

## What would change in todd (inference)

- **`Mutation`** gains a list mode: append `--exec=true --no-diffs --output-statuses=x`, drop `--match`, keep the package target. A new parse reads `Killed` as "all mutants". The entry struct already has every field it needs (`internal/lang/golang/mutation.go`).
- **`checkRed`** replaces `mutantSet(l, l.ParseSurvivors, …)` with the list, filters it by changed lines as today, and passes the result to `survivingAllTests`. That function already applies `m.Diff` with `applyDiff`, in parallel (`cmd/todd/main.go` L153-L166, L272-L305).
- **What it saves on cmd/todd:** the 122 s pass 1 becomes a list call of about 3 s through `go run`. Every mutant on a changed line then runs once, in todd's loop, against the tests the coverage map picks.

## Open questions

- **Build failures.** For a mutant that does not compile (1 of 571 in cmd/todd), does `shadowResult` return red, or a problem string that would deny with todd-error? It must count as detected (not green) without an error. It needs a scenario test with a mutant that does not compile, such as expression/remove at `main.go:327`.
- **Which line.** The report has `originalStartLine` (after `//line` directives) and `location.physical.line`. They were equal for all 571 here. Which one should key into todd's coverage map? The coverage profile uses the adjusted position (inference).
- **Faking the verdict.** Is `--exec=true` (all "killed") acceptable as a documented trick until upstream ships a list mode, or should todd file the request in section D first?
- **Many packages.** This PoC listed only `./cmd/todd`. With several changed packages, one mutago call with several targets should still be one serial list. Its cost grows by about 2 ms per mutant (inference, not measured).
