# One pass over all tests: how other mutation tools pick tests per mutant

todd's over-implemented gate runs Go mutation in two passes. Pass 1 is mutago, which tests each mutant only against the mutated package's tests. Then todd keeps only mutants on changed lines. Pass 2 applies each survivor in a shadow copy and runs it against the tests that executed its line, taken from todd's own per-test coverage map. #132 asks whether this can be one pass through mutago `--exec`. This note checks how other tools solve the same problem, and what mutago `--exec` really does at v2.10.37.

**Short answer:**

**Who does what.**
- **One pass over the whole suite, with per-mutant test selection from per-test coverage:** StrykerJS, mutmut 3, Infection and PIT.
- **One pass over the whole suite, but no selection** (every mutant runs the whole test command): cosmic-ray, cargo-mutants (`--test-workspace`) and gremlins (`--integration`).
- **No whole-project pass:** mutago and go-mutesting test only the mutated package. mutago's `--per-test` map holds only the tests of that package (and its subpackages).

**The weak spot they share.** Every tool with selection treats "no test covered this mutant" as final. The mutant is marked NoCoverage / no tests / NOT_COVERED / NO_COVERAGE and is never run. Coverage that happens in a child process is never counted. That holds for Stryker, mutmut, Infection, PIT and gremlins.

**Who sees the mutant in a child process.** Only two kinds of tool do:
- tools that write the mutant to disk in a copy that the tests rebuild from (cosmic-ray, cargo-mutants, gremlins, go-mutesting);
- tools that switch mutants through an inherited env var (Stryker's `command` runner, partly mutmut).

Bytecode hot-swap (PIT), an in-process include interceptor (Infection) and Go's `-overlay` (mutago's built-in runner) do not reach a child. A measured Stryker run shows what this costs. A mutant that only a child process could detect came out **Survived**, not NoCoverage: a silent false result.

**What this means for todd's adapter.** The design in #132 adds two things on top of the tool: a changed-line filter, and a fallback to the whole test run for code that coverage cannot see. No tool has that fallback. So todd keeps it, and the tool's job shrinks to three things:
1. list the mutants on changed lines, with a structured location;
2. apply one mutant so that child processes see it;
3. report a verdict through exit codes or JSON.

Selection should stay in todd for two reasons:
- todd's coverage map is the only one that spans packages;
- the "unseen by coverage → whole run" rule must apply exactly where the tools give up.

**mutago `--exec` can carry this, with three costs found in the source:**
- **It runs one mutant at a time.** `--exec` forces `--workers` to 1.
- **The script must apply the mutant itself.** The reference script overwrites the real file in place.
- **A timeout counts as an error, not a kill.** In custom-exec mode a timeout gives exit code 3, which mutago records as errored.

So the merge removes the wasted pass 1, but it loses pass 2's parallelism unless the script does its own isolation and todd splits the work into several mutago runs.

Sources: release tags as linked; source read from shallow clones. "Measured" marks small `docker run --rm` experiments on toy projects (python:3.12-slim, node:22, golang:1.23-alpine). Everything else is from docs, from source, or marked as inference.

## Comparison

Q1: whole project in one pass. Q2: test selection per mutant. Q3: how the mutant is applied, and whether a child process sees it. Q4: changed-line filter without `.git`. Q5: per-mutant command hook. Q6: structured report per mutant. Q7: test command through a Docker prefix.

| Tool (tag) | Q1 | Q2 | Q3 | Q4 | Q5 | Q6 | Q7 |
|---|---|---|---|---|---|---|---|
| **mutago** v2.10.37 (Go) | no: package (+ subpackages with `--test-recursive`) | `--per-test`: package tests only; turned off under `--exec` | built-in: `go test -overlay`, so a child `go build` does **not** see the mutant; `--exec`: the script decides (reference script overwrites in place) | no: `--git-diff-lines` needs git; `--match` is a function-name regex | `--exec`, env `MUTATE_*`; 0 killed, 1 escaped, 2 skipped, other/timeout → errored; runs serially | `report.json`: mutator, file, AST line, diff | `--exec` is any command |
| **StrykerJS** v10.0.0 (JS/TS) | yes (jest: related tests only by default) | `coverageAnalysis: perTest`: covering tests; 0 tests → NoCoverage, not run | mutant schemata; `__STRYKER_ACTIVE_MUTANT__` env with the `command` runner and jest; mocha sets only an in-process global | yes: `--mutate file:start-end` | `command` runner: 0 survived, ≠0 killed, own timer → Timeout; gets only the env var; no selection | JSON schema: mutator, location, replacement, killedBy/coveredBy; no diff | not documented; run Stryker inside the container |
| **mutmut** 3.8.0 (Python) | yes | stats run: tests that called the function; none → "no tests" (exit 33), not run | trampolines plus `MUTANT_UNDER_TEST` in a `mutants/` copy; child coverage not counted (measured) | no line filter; mutant-name globs | none (pytest runs in-process in a fork) | `.meta` JSON has no line, mutator or diff | no (needs fork); run mutmut inside the container |
| **cosmic-ray** 8.7.0 (Python) | yes | none: whole `test-command` per mutant | file rewritten on disk; child sees it (measured kill) | yes: `cr-filter-lines` (config line ranges, one module path only) | `test-command`: 0 survived, ≠0 killed, timeout → killed (source; docs say incompetent); receives nothing | `cosmic-ray dump`: JSON lines with file, line/col, operator, diff | command can be `docker compose run …` if the mutated tree is mounted (inference) |
| **Infection** 0.35.8 (PHP) | yes | coverage XML: covering test files, fastest first; uncovered → NOT_COVERED, not run | include interceptor (stream wrapper) in a generated bootstrap; child `php` sees the original (inference) | no: `--git-diff-lines` needs git | test-framework adapter class (`getMutantCommandLine`); verdict = exit 0 **and** a regex on PHPUnit output | `logs.json`: mutator, file, line, diff | `phpUnit.customPath` wrapper is allowed; tmp paths must match |
| **PIT** 1.30.1 (Java) | yes per module (`crossModule` for dependencies) | per-test block coverage, ordered by time; none → NO_COVERAGE | bytecode hot-swap in a minion JVM; forked JVMs see the original (inference) | no (commercial Arcmutate `+GIT`); a FILTER `MutationInterceptor` plugin could do it | none (in-JVM plugins only) | `mutations.xml`/CSV: class, method, line, mutator; no diff | `jvm` path, but the minion connects back over localhost; fragile |
| **cargo-mutants** 27.1.0 (Rust) | yes with `--test-workspace` | none: `cargo test` of the package or workspace | tree copied to a scratch dir, file rewritten, rebuilt; children and built binaries see it (inference) | **yes**: `--in-diff FILE`, a plain diff file, no git | none (args only: `--test-tool`, `--cargo-arg`); phases and timeout are structured | `mutants.json`/`outcomes.json`: file, span, genre, replacement, diff | `$CARGO` wrapper possible; not documented |
| **gremlins** 0.6.0 (Go) | yes with `--integration` | coverage run; not covered → never run, even with `--integration` | file rewritten in a temp copy of the module | no: `--diff REF` needs git | none | JSON: file, line, column, status; no diff | not documented |
| **go-mutesting** (avito) 2.3.1 (Go) | no: package | none | in place in the real tree | none | `--exec`, same env and exit codes as mutago; no timeout | `report.json` like mutago | `--exec` is any command |

## mutago v2.10.37

Base: `https://github.com/quality-gates/mutago/blob/v2.10.37/`. All from source, read at the tag.

**Q1, Q2: the built-in runner and `--per-test`.**
- The built-in runner runs `go test` on the mutant's package, with `-run` set from the per-test map ([engine.go L1727-L1765](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/engine/engine.go#L1727-L1765), [L1861-L1870](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/engine/engine.go#L1861-L1870)).
- The map lists the tests of `pkgPath`, plus the tests below it with `--test-recursive`. Each test binary is built with `-coverpkg=pkgPath` ([coverage.go L303-L312](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/coverage/coverage.go#L303-L312), [L363-L369](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/coverage/coverage.go#L363-L369)). Tests in other packages, such as todd's root-package tests that build `cmd/todd`, never enter the map.
- A line no test covers gets an empty filter, so the whole package suite runs ([L1861-L1870](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/engine/engine.go#L1861-L1870)). If any profile is missing, the map is dropped and the full suite runs ([L1045-L1083](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/engine/engine.go#L1045-L1083)). Both fallbacks stay inside the package.
- **`--per-test` is off under `--exec`.** `perTestForPackage` returns nil when `len(r.exec.execs) != 0` ([L537-L542](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/engine/engine.go#L537-L542)). So in exec mode, test selection is entirely the script's job.

**Q3: how the mutant is applied.**
- mutago writes each mutant to a temp file `<tmp>.<id>` ([L840-L842](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/engine/engine.go#L840-L842), [L1625-L1628](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/engine/engine.go#L1625-L1628)).
- The built-in runner swaps it in with a `go test -overlay` JSON file ([L1674-L1693](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/engine/engine.go#L1674-L1693), [L1841-L1859](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/engine/engine.go#L1841-L1859), [gotest.go L120](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/engine/gotest.go#L120)). The overlay belongs to that one `go` command. A `go build ./cmd/todd` started by a test (inference from how `-overlay` works) builds the **original** file.
- With `--exec`, mutago only passes the temp path. The reference script moves the original aside, copies the mutant over it, runs `go test`, and moves it back ([scripts/exec/test-mutated-package.sh](https://github.com/quality-gates/mutago/blob/v2.10.37/scripts/exec/test-mutated-package.sh)). That is an in-place write. Child builds then see the mutant, but two mutants can never run in the same tree at once.
- **`--exec` forces one worker:** `calcNumWorkers` sets `n = 1` when execs are given ([L1086-L1095](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/engine/engine.go#L1086-L1095)). The flag help says the same ([options.go L15](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/models/options.go#L15)).

**Q4: limiting mutation to changed lines.**
- Mutants are admitted through `mutantScope.Admit`, which applies, in order: the git diff, `--run-mutant-id`, the `--blacklist` checksums, and duplicates ([scope.go L37-L60](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/engine/scope.go#L37-L60)).
- The only line source is `--git-diff-lines`, which needs git ([shadow-copy-with-git.md](shadow-copy-with-git.md)).
- `--match` is a regex over function *names* ([L608-L624](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/engine/engine.go#L608-L624)), so it can narrow only to whole functions.
- `--run-mutant-id` takes one stable ID ([options.go L40](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/models/options.go#L40)).
- There is no line-list or diff-file input.
- So in exec mode the script has to skip unchanged lines itself (exit 2 = skipped). It is not told the line. It must work the line out by comparing `MUTATE_ORIGINAL` with `MUTATE_CHANGED`, as #132 already notes. The report's line, by contrast, comes from the AST position ([L685-L695](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/engine/engine.go#L685-L695)).

**Q5: the `--exec` hook.**
- **What the script gets:** the environment of mutago plus `MUTATE_CHANGED`, `MUTATE_DEBUG`, `MUTATE_ORIGINAL`, `MUTATE_PACKAGE`, `MUTATE_TIMEOUT`, `MUTATE_VERBOSE`, and `TEST_RECURSIVE=true` when set ([L1799-L1811](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/engine/engine.go#L1799-L1811)). It runs with no `Dir`, so it inherits mutago's working directory.
- **Exit codes:** 0 killed, 1 escaped, 2 skipped, anything else errored ([L1895-L1906](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/engine/engine.go#L1895-L1906)).
- **Failures and timeouts:** a start failure, a timeout of `--exec-timeout`, or a wait error all return 3, which is errored ([L1813-L1827](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/engine/engine.go#L1813-L1827)). This differs from Q39 in `00-decisions.md` (timeout counts as killed), so the script must enforce its own, shorter timeout and exit 0.
- **No baseline check:** under a custom exec, the clean-run check is skipped ([L877-L886](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/engine/engine.go#L877-L886)). todd already runs the suite green first, so this costs nothing.
- **Do not add `--coverage` with `--exec`.** `--coverage` still runs with exec ([L888-L892](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/engine/engine.go#L888-L892)), and `runExecJob` marks a mutant not covered *before* calling the script ([L1613-L1623](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/engine/engine.go#L1613-L1623)). That coverage is package coverage. So mutants reached only from other packages would never reach todd's script.

**Q6: the report.**
- `report.json` is written when `json_output` is set in the config ([L1300-L1305](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/engine/engine.go#L1300-L1305)). It lists mutants under escaped / killed / skipped / errored / notCovered, each with `id`, `mutatorName`, `originalFilePath`, `originalStartLine`, physical and coverage `location`, and `diff` ([report.go L19-L96](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/models/report.go#L19-L96)).
- In exec mode the diff is mutago's own `diff -u` ([L1783-L1788](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/engine/engine.go#L1783-L1788)).
- `--no-exec` only writes the mutants and skips all reports ([options.go L38](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/models/options.go#L38), [mode.go L28-L37](https://github.com/quality-gates/mutago/blob/v2.10.37/internal/engine/mode.go#L28-L37)).

**Q7: running through the exec prefix.** `--exec` is any command. Inside the container the script calls `go test` directly; going through `TODD_EXEC` again would mean docker-in-docker (inference).

**Lineage.** mutago is a fork of avito-tech/mutago, which is itself a fork of zimmski/go-mutesting ([README.md L87](https://github.com/quality-gates/mutago/blob/v2.10.37/README.md#L87)). avito-tech/go-mutesting v2.3.1 has the same `--exec` env and exit codes, but no exec timeout ("TODO timeout here", [main.go L537](https://github.com/avito-tech/go-mutesting/blob/v2.3.1/cmd/go-mutesting/main.go#L537)). It also mutates in place ([main.go L449-L458](https://github.com/avito-tech/go-mutesting/blob/v2.3.1/cmd/go-mutesting/main.go#L449-L458)) and has no diff filter.

## StrykerJS v10.0.0

**Q1, Q2: one pass, and how tests are chosen.**
- In one `stryker run`, Stryker instruments everything once, does one dry run that also collects coverage, then plans every mutant ([mutant-test-planner.ts L78-L86](https://github.com/stryker-mutator/stryker-js/blob/v10.0.0/packages/core/src/mutants/mutant-test-planner.ts#L78-L86)).
- `planMutant` decides per mutant ([L88-L138](https://github.com/stryker-mutator/stryker-js/blob/v10.0.0/packages/core/src/mutants/mutant-test-planner.ts#L88-L138)):
  - With no coverage data (`off`, or the `command` runner), every mutant runs all tests.
  - With `perTest`, only the covering tests run.
  - A static mutant (hit while the module loads) runs all tests with a reload, or is `Ignored` with `ignoreStatic`.
- A filter of zero tests makes the mutant **NoCoverage**, and it is never run ([4-mutation-test-executor.ts L137-L148](https://github.com/stryker-mutator/stryker-js/blob/v10.0.0/packages/core/src/process/4-mutation-test-executor.ts#L137-L148)).
- Jest narrows further by default: `enableFindRelatedTests: true` runs only tests related through the import graph ([jest-test-runner.ts L177-L179](https://github.com/stryker-mutator/stryker-js/blob/v10.0.0/packages/jest-runner/src/jest-test-runner.ts#L177-L179)).

**Q3: how mutants are applied.**
- All mutants are compiled in at once (mutant schemata). The active one comes from the `__stryker__` global, or else from the env var `__STRYKER_ACTIVE_MUTANT__` ([instrument.ts L6-L14](https://github.com/stryker-mutator/stryker-js/blob/v10.0.0/packages/api/src/core/instrument.ts#L6-L14), [syntax-helpers.ts L24-L36](https://github.com/stryker-mutator/stryker-js/blob/v10.0.0/packages/instrumenter/src/util/syntax-helpers.ts#L24-L36)).
- Coverage is counted in the process where the code runs, and is never sent back from a child ([L38-L53](https://github.com/stryker-mutator/stryker-js/blob/v10.0.0/packages/instrumenter/src/util/syntax-helpers.ts#L38-L53)).
- Which runners pass the env var to children:
  - the `command` runner sets it on the spawned shell ([command-test-runner.ts L95-L106](https://github.com/stryker-mutator/stryker-js/blob/v10.0.0/packages/core/src/test-runner/command-test-runner.ts#L95-L106));
  - jest sets `process.env` ([jest-test-runner.ts L190-L207](https://github.com/stryker-mutator/stryker-js/blob/v10.0.0/packages/jest-runner/src/jest-test-runner.ts#L190-L207));
  - mocha sets only the global ([mocha-test-runner.ts L162-L176](https://github.com/stryker-mutator/stryker-js/blob/v10.0.0/packages/mocha-runner/src/mocha-test-runner.ts#L162-L176)).
- **Measured** (node:22): a test that checks `add.js` only through `execFileSync(node …)`, with 2 mutants:
  - `command` runner: 2/2 Killed.
  - mocha + `perTest`: 2/2 **Survived**, not NoCoverage. The parent never loaded the module, so it reported no coverage and all tests ran. The child never saw the mutant.
- Code in a `node:vm` context without `process` never sees the mutant ([#6238](https://github.com/stryker-mutator/stryker-js/issues/6238), open).

**Q4: changed lines.** `--mutate file:start[:col]-end[:col]` restricts mutation to line ranges without git. Several ranges per file are merged ([project-reader.ts L295-L334](https://github.com/stryker-mutator/stryker-js/blob/v10.0.0/packages/core/src/fs/project-reader.ts#L295-L334), [docs](https://github.com/stryker-mutator/stryker-js/blob/v10.0.0/docs/configuration.md#L423-L445)). `--incremental` also needs no git: it compares against the previous JSON report. But with no coverage it reuses verdicts at unchanged locations even when tests changed ([incremental-differ.ts L398-L404](https://github.com/stryker-mutator/stryker-js/blob/v10.0.0/packages/core/src/mutants/incremental-differ.ts#L398-L404)). That is unsafe for a guard.

**Q5: the `command` runner as a hook.**
- It runs a shell command in the sandbox, adding only `__STRYKER_ACTIVE_MUTANT__=<id>`.
- Exit 0 means Survived. Any other code, or a signal, means Killed ([L149-L182](https://github.com/stryker-mutator/stryker-js/blob/v10.0.0/packages/core/src/test-runner/command-test-runner.ts#L149-L182)).
- Stryker's own timer kills the process tree and reports **Timeout** ([L125-L128](https://github.com/stryker-mutator/stryker-js/blob/v10.0.0/packages/core/src/test-runner/command-test-runner.ts#L125-L128)).
- It reports no coverage, so there is no selection ([docs](https://github.com/stryker-mutator/stryker-js/blob/v10.0.0/docs/configuration.md#L160-L162)).
- Measured: `tree-kill` needs `ps`, so on `node:22-slim` Stryker crashed with `spawn ps ENOENT`.

**Q6: the report.** The mutation-testing-report-schema has per mutant `id`, `mutatorName`, `location{start,end}`, `status`, `replacement`, `killedBy` and `coveredBy`, plus the file's `source`. It has no diff field ([schema v3.9.0 L27-L100](https://github.com/stryker-mutator/mutation-testing-elements/blob/v3.9.0/packages/report-schema/src/mutation-testing-report-schema.json#L27-L100)).

**Q7: a Docker prefix.** Not documented. Expected problems (inference):
- the working directory is `.stryker-tmp/sandbox-*`;
- `node_modules` is a symlink to an absolute host path;
- the env var must be passed with `-e`;
- `tree-kill` kills only the docker client.

Running Stryker itself in the container avoids all four.

## mutmut 3.8.0

Base: `https://github.com/boxed/mutmut/blob/3.8.0/`.

**Q1, Q2: one pass, and how tests are chosen.**
- A stats run executes the selected tests (all by default), and trampolines record which tests called each function ([harness.py L137-L169](https://github.com/boxed/mutmut/blob/3.8.0/src/mutmut/runners/harness.py#L137-L169), [trampoline.py L92-L104](https://github.com/boxed/mutmut/blob/3.8.0/src/mutmut/mutation/trampoline.py#L92-L104)).
- Each mutant runs the tests recorded for its function, from anywhere in the project ([\_\_main\_\_.py L1020-L1035](https://github.com/boxed/mutmut/blob/3.8.0/src/mutmut/__main__.py#L1020-L1035)).
- A mutant with no recorded tests gets exit code 33, "no tests", and is never run ([stats.py L15-L36](https://github.com/boxed/mutmut/blob/3.8.0/src/mutmut/stats.py#L15-L36)).

**Q3: how mutants are applied.**
- Mutants live behind trampolines in a `mutants/` copy. `MUTANT_UNDER_TEST` (in `os.environ` and a process-local variable) selects the active one ([trampoline.py L34-L58](https://github.com/boxed/mutmut/blob/3.8.0/src/mutmut/mutation/trampoline.py#L34-L58)).
- `mutants/` reaches the import path only through in-process `sys.path` ([file_utils.py L80-L92](https://github.com/boxed/mutmut/blob/3.8.0/src/mutmut/utils/file_utils.py#L80-L92)).
- **Measured:** a function reached only through `subprocess` (`python lib.py 2 3`) came out "no tests" and was never run, because the stats live in the parent's memory.

**Q4: changed lines.** There is no line filter. The options are file-level `only_mutate` / `do_not_mutate` ([configuration.py L141-L184](https://github.com/boxed/mutmut/blob/3.8.0/src/mutmut/configuration.py#L141-L184)), `# pragma: no mutate`, and `mutmut run <glob>` over function-level mutant names.

**Q5: hook.** None. pytest runs in-process via `pytest.main` in a forked child ([harness.py L125-L136](https://github.com/boxed/mutmut/blob/3.8.0/src/mutmut/runners/harness.py#L125-L136)). The mutmut 2 `--runner` option is gone ([#373](https://github.com/boxed/mutmut/issues/373)).

**Q6: report.** `mutants/<file>.meta` holds exit codes and durations per key, but no line, mutator or diff ([data.py L101-L125](https://github.com/boxed/mutmut/blob/3.8.0/src/mutmut/mutation/data.py#L101-L125)). The diff is only available as text from `mutmut show`.

**Q7: Docker prefix.** Doesn't fit. "Must be run on a system with `fork` support" ([README.rst L35](https://github.com/boxed/mutmut/blob/3.8.0/README.rst#L35)), and tests run in-process, so mutmut has to run inside the container.

## cosmic-ray 8.7.0

Base: `https://github.com/sixty-north/cosmic-ray/blob/release/v8.7.0/`.

**Q1, Q2: one pass, but no selection.** Every mutant runs the session's whole `test-command` ([local.py L25-L32](https://github.com/sixty-north/cosmic-ray/blob/release/v8.7.0/src/cosmic_ray/distribution/local.py#L25-L32), [config.py L71-L78](https://github.com/sixty-north/cosmic-ray/blob/release/v8.7.0/src/cosmic_ray/config.py#L71-L78)). The issue to add coverage is still open ([#85](https://github.com/sixty-north/cosmic-ray/issues/85)).

**Q3: how mutants are applied.** The mutated AST is written to the real file and restored afterwards ([mutating.py L113-L115](https://github.com/sixty-north/cosmic-ray/blob/release/v8.7.0/src/cosmic_ray/mutating.py#L113-L115), [L182-L190](https://github.com/sixty-north/cosmic-ray/blob/release/v8.7.0/src/cosmic_ray/mutating.py#L182-L190)). **Measured:** a mutant reached only through a child process was killed.

**Q4: changed lines.** `cr-filter-lines` reads per-file line ranges from config, needs no git, and marks the other mutants SKIPPED in the session database ([line_filter.py L39-L52](https://github.com/sixty-north/cosmic-ray/blob/release/v8.7.0/src/cosmic_ray/tools/filters/line_filter.py#L39-L52), [L151-L178](https://github.com/sixty-north/cosmic-ray/blob/release/v8.7.0/src/cosmic_ray/tools/filters/line_filter.py#L151-L178)). Measured: it works. It rejects more than one `module-path` entry ([L29-L37](https://github.com/sixty-north/cosmic-ray/blob/release/v8.7.0/src/cosmic_ray/tools/filters/line_filter.py#L29-L37)). `cr-filter-git` runs `git diff` ([git.py L31-L34](https://github.com/sixty-north/cosmic-ray/blob/release/v8.7.0/src/cosmic_ray/tools/filters/git.py#L31-L34)).

**Q5: the hook.** `test-command` is run without a shell, in its own process group, and gets no information about the mutant ([testing.py L55-L68](https://github.com/sixty-north/cosmic-ray/blob/release/v8.7.0/src/cosmic_ray/testing.py#L55-L68)). Its outcomes ([L70-L82](https://github.com/sixty-north/cosmic-ray/blob/release/v8.7.0/src/cosmic_ray/testing.py#L70-L82)):
- exit 0 → SURVIVED;
- any other exit → KILLED;
- timeout → KILLED (the docs say "incompetent", [concepts.rst L172-L178](https://github.com/sixty-north/cosmic-ray/blob/release/v8.7.0/docs/source/concepts.rst#L172-L178));
- failure to launch → INCOMPETENT.

For a per-mutant command, `cosmic-ray mutate-and-test <module> <operator> <occurrence> <cmd>` applies one mutant and prints a JSON result ([cli.py L280-L313](https://github.com/sixty-north/cosmic-ray/blob/release/v8.7.0/src/cosmic_ray/cli.py#L280-L313)).

**Q6: report.** `cosmic-ray dump` writes one JSON line per mutant with module path, operator, occurrence, start/end row and column, outcome, output and diff ([cli.py L202-L229](https://github.com/sixty-north/cosmic-ray/blob/release/v8.7.0/src/cosmic_ray/cli.py#L202-L229), [work_db.py L220-L246](https://github.com/sixty-north/cosmic-ray/blob/release/v8.7.0/src/cosmic_ray/work_db.py#L220-L246)).

**Q7: Docker prefix.** Inference: `docker compose run --rm app pytest` works as `test-command` if the container mounts the tree that cosmic-ray mutates. Parallel runs need separate copies ([distributed docs L146-L148](https://github.com/sixty-north/cosmic-ray/blob/release/v8.7.0/docs/source/tutorials/distributed/index.rst#L146-L148)).

## Infection 0.35.8

Base: `https://github.com/infection/infection/blob/0.35.8/`. Docs are from infection/site at commit e95e69f.

**Q1, Q2: one pass, and how tests are chosen.**
- The initial run is the full PHPUnit suite, with coverage XML and JUnit output ([PhpUnitAdapter.php L203-L220](https://github.com/infection/infection/blob/0.35.8/src/TestFramework/PhpUnit/Adapter/PhpUnitAdapter.php#L203-L220)).
- Each mutant gets a generated phpunit.xml that lists its covering test files, fastest first ([MutationConfigBuilder.php L216-L277](https://github.com/infection/infection/blob/0.35.8/src/TestFramework/PhpUnit/Config/Builder/MutationConfigBuilder.php#L216-L277)). `--only-covering-test-cases` narrows this to test methods.
- Uncovered mutants become NOT_COVERED and are never run ([MutationTestingRunner.php L152-L163](https://github.com/infection/infection/blob/0.35.8/src/Process/Runner/MutationTestingRunner.php#L152-L163)). Without `--with-uncovered`, uncovered files are not even mutated ([FileMutationGenerator.php L88-L90](https://github.com/infection/infection/blob/0.35.8/src/Mutation/FileMutationGenerator.php#L88-L90)).

**Q3: how mutants are applied.** A bootstrap generated for each mutant calls `IncludeInterceptor::intercept(original, mutant)`, which re-registers the `file://` stream wrapper inside the PHPUnit process ([MutationConfigBuilder.php L140-L188](https://github.com/infection/infection/blob/0.35.8/src/TestFramework/PhpUnit/Config/Builder/MutationConfigBuilder.php#L140-L188), [IncludeInterceptor.php L81-L92](https://github.com/infection/include-interceptor/blob/1.0.0/src/IncludeInterceptor.php#L81-L92)). Inference: a child `php bin/console` does not load that bootstrap, so it runs the original code.

**Q4: changed lines.** `--git-diff-lines` / `--git-diff-base` shell out to `git diff --unified=0` ([CommandLineGit.php L322-L358](https://github.com/infection/infection/blob/0.35.8/src/Git/CommandLineGit.php#L322-L358)). A matcher for explicit ranges exists, but only the debug command uses it ([Container.php L615-L628](https://github.com/infection/infection/blob/0.35.8/src/Container/Container.php#L615-L628)).

**Q5: the hook.**
- A composer-registered test-framework adapter implements `getMutantCommandLine($coverageTests, $mutatedFilePath, $mutationHash, $originalFilePath, $extraOptions)` ([TestFrameworkAdapter.php L42-L68](https://github.com/infection/abstract-testframework-adapter/blob/0.5.1/src/TestFrameworkAdapter.php#L42-L68)).
- Verdicts: exit >100 is an error. ESCAPED needs exit 0 *and* `testsPass($output)`. Anything else is KILLED ([TestFrameworkMutantExecutionResultFactory.php L96-L125](https://github.com/infection/infection/blob/0.35.8/src/Mutant/TestFrameworkMutantExecutionResultFactory.php#L96-L125)).
- For PHPUnit, `testsPass` is a regex on the output text ([PhpUnitAdapter.php L271-L294](https://github.com/infection/infection/blob/0.35.8/src/TestFramework/PhpUnit/Adapter/PhpUnitAdapter.php#L271-L294)). That is the kind of string heuristic the rules here forbid.

**Q6: report.** `logs.json` holds per mutant the mutator name, original and mutated source, file, start line, diff and process output ([JsonReporter.php L63-L110](https://github.com/infection/infection/blob/0.35.8/src/Reporter/JsonReporter.php#L63-L110)).

**Q7: Docker prefix.** An executable `phpUnit.customPath` is run directly, "so folks can use, say, a bash wrapper over phpunit" ([CommandLineBuilder.php L81-L89](https://github.com/infection/infection/blob/0.35.8/src/TestFramework/Common/CommandLineBuilder.php#L81-L89)). Inference: the container must see Infection's tmp dir at the same path. Coverage needs pcov or xdebug in the project's PHP, so in practice all of Infection runs in the container.

## PIT 1.30.1

Base: `https://github.com/hcoles/pitest/blob/1.30.1/`.

**Q1, Q2: one pass, and how tests are chosen.**
- One run covers all `targetTests` of a module. `crossModule` adds the modules it depends on ([PitMojo.java L356-L360](https://github.com/hcoles/pitest/blob/1.30.1/pitest-maven/src/main/java/org/pitest/maven/PitMojo.java#L356-L360)).
- Tests per mutant are the union of the tests covering the mutant's blocks, sorted by time ([DefaultTestPrioritiser.java L23-L50](https://github.com/hcoles/pitest/blob/1.30.1/pitest-entry/src/main/java/org/pitest/mutationtest/build/DefaultTestPrioritiser.java#L23-L50)).
- A mutant with no covering tests becomes NO_COVERAGE before any minion runs ([MutationTestUnit.java L46-L56](https://github.com/hcoles/pitest/blob/1.30.1/pitest-entry/src/main/java/org/pitest/mutationtest/build/MutationTestUnit.java#L46-L56)).

**Q3: how mutants are applied.** The mutant is swapped in with `Instrumentation.redefineClasses` inside the minion JVM ([HotSwapAgent.java L26-L46](https://github.com/hcoles/pitest/blob/1.30.1/pitest/src/main/java/org/pitest/boot/HotSwapAgent.java#L26-L46)). Inference: a forked JVM or a built jar loads the original classes.

**Q4: changed lines.** Open-source PIT has no line or diff filter, and the `scmMutationCoverage` goal was removed in 1.18.0 ([README.md L169-L174](https://github.com/hcoles/pitest/blob/1.30.1/README.md#L169-L174)). There are two other routes:
- A FILTER `MutationInterceptor` plugin receives the mutants and could drop them by line ([MutationInterceptor.java L10-L27](https://github.com/hcoles/pitest/blob/1.30.1/pitest-entry/src/main/java/org/pitest/mutationtest/build/MutationInterceptor.java#L10-L27)). Inference.
- Arcmutate's `+GIT` is commercial and works from git refs ([docs](https://docs.arcmutate.com/docs/git-integration.html)).

**Q5: hook.** None outside the JVM. `TestPluginFactory` runs inside the minion ([TestPluginFactory.java L8-L12](https://github.com/hcoles/pitest/blob/1.30.1/pitest/src/main/java/org/pitest/testapi/TestPluginFactory.java#L8-L12)).

**Q6: report.** `mutations.xml` has the file name only (`sourceFile`), plus class, method, line, mutator, status and killing test. It has no diff, because the mutation is in bytecode ([XMLReportListener.java L78-L108](https://github.com/hcoles/pitest/blob/1.30.1/pitest-entry/src/main/java/org/pitest/mutationtest/report/xml/XMLReportListener.java#L78-L108)).

**Q7: Docker prefix.** `jvm` / `jvmPath` sets the java executable ([PitMojo.java L295-L300](https://github.com/hcoles/pitest/blob/1.30.1/pitest-maven/src/main/java/org/pitest/maven/PitMojo.java#L295-L300)). But minions connect back to `localhost:<port>` ([MutationTestMinion.java L143](https://github.com/hcoles/pitest/blob/1.30.1/pitest/src/main/java/org/pitest/mutationtest/execute/MutationTestMinion.java#L143)), so a `docker run` wrapper needs host networking and identical paths (inference). Run PIT inside the container instead.

## cargo-mutants 27.1.0

Base: `https://github.com/sourcefrog/cargo-mutants/blob/v27.1.0/`.

**Q1, Q2: one pass, but no selection.**
- By default each mutant runs only the tests of its own package. With `--test-workspace`, it runs the whole workspace ([options.rs L206-L218](https://github.com/sourcefrog/cargo-mutants/blob/v27.1.0/src/options.rs#L206-L218), [lab.rs L245-L252](https://github.com/sourcefrog/cargo-mutants/blob/v27.1.0/src/lab.rs#L245-L252), [book: workspaces](https://github.com/sourcefrog/cargo-mutants/blob/v27.1.0/book/src/workspaces.md)).
- There is no coverage step.
- Each mutant runs in phases: check, then build (`--no-run`), then test. "Unviable" is decided by the build phase's exit status, not by parsing output ([lab.rs L272-L300](https://github.com/sourcefrog/cargo-mutants/blob/v27.1.0/src/lab.rs#L272-L300)).

**Q3: how mutants are applied.** The tree is copied to a scratch directory per job (without `.git` and `target/`), and the mutated file is overwritten there ([mutant.rs L296-L299](https://github.com/sourcefrog/cargo-mutants/blob/v27.1.0/src/mutant.rs#L296-L299), [build_dir.rs L93-L106](https://github.com/sourcefrog/cargo-mutants/blob/v27.1.0/src/build_dir.rs#L93-L106)). Inference: cargo then rebuilds, so binaries that tests build and run (`CARGO_BIN_EXE_*`) and `include_str!` contain the mutant.

**Q4: changed lines.** `--in-diff FILE` takes a plain unified diff and needs no git. A mutant is kept if any line of its span is a changed line ([in_diff.rs L119-L135](https://github.com/sourcefrog/cargo-mutants/blob/v27.1.0/src/in_diff.rs#L119-L135)). Deletions mark the lines next to them ([L213-L263](https://github.com/sourcefrog/cargo-mutants/blob/v27.1.0/src/in_diff.rs#L213-L263)). It fails hard if the diff does not match the current source ([L93-L103](https://github.com/sourcefrog/cargo-mutants/blob/v27.1.0/src/in_diff.rs#L93-L103)). This is the closest match to what todd would pass.

**Q5: hook.** None. Only argument hooks exist: `--test-tool=nextest`, `--cargo-arg`, `--cargo-test-arg` ([main.rs L240-L256](https://github.com/sourcefrog/cargo-mutants/blob/v27.1.0/src/main.rs#L240-L256)). Outcomes are an enum: Caught, Missed, Unviable, Timeout ([outcome.rs L331-L338](https://github.com/sourcefrog/cargo-mutants/blob/v27.1.0/src/outcome.rs#L331-L338)).

**Q6: report.**
- `mutants.out/mutants.json` has, per mutant, name, package, file, function, span, replacement, genre and diff ([mutant.rs L325-L351](https://github.com/sourcefrog/cargo-mutants/blob/v27.1.0/src/mutant.rs#L325-L351)).
- `outcomes.json` adds the phase results ([outcome.rs L177-L185](https://github.com/sourcefrog/cargo-mutants/blob/v27.1.0/src/outcome.rs#L177-L185)).
- Docs say the format is "subject to change" ([book](https://github.com/sourcefrog/cargo-mutants/blob/v27.1.0/book/src/mutants-out.md)).

**Q7: Docker prefix.** argv[0] is `$CARGO`, or else `cargo` ([cargo.rs L86-L91](https://github.com/sourcefrog/cargo-mutants/blob/v27.1.0/src/cargo.rs#L86-L91)). Inference: a `docker run` wrapper would have to mount every scratch dir at the same path. Not documented.

## gremlins 0.6.0

Base: `https://github.com/go-gremlins/gremlins/blob/v0.6.0/`.

**Q1, Q2: one pass, and how tests are chosen.**
- `--integration` runs `./...` for each mutant instead of the package ([executor.go L198-L206](https://github.com/go-gremlins/gremlins/blob/v0.6.0/internal/engine/executor.go#L198-L206)).
- First, one coverage run marks positions as covered. A mutant starts as NotCovered and runs only if covered ([engine.go L188-L200](https://github.com/go-gremlins/gremlins/blob/v0.6.0/internal/engine/engine.go#L188-L200)). So code reached only from other packages or from child binaries is skipped, even with `--integration` (inference from that source).
- Verdicts come from the exit code: 1 = Killed, 2 = NotViable, other = Lived ([L258-L266](https://github.com/go-gremlins/gremlins/blob/v0.6.0/internal/engine/executor.go#L258-L266)). Measured: `go test` exits 1 for a compile error too, so a mutant that does not compile counts as Killed.

**Q3: how mutants are applied.** Each worker gets a copy of the module, and the mutant is written into that copy ([workdir.go L71-L89](https://github.com/go-gremlins/gremlins/blob/v0.6.0/internal/engine/workdir/workdir.go#L71-L89)).

**Q4: changed lines.** `--diff REF` runs `git diff --merge-base` ([parse.go L25-L45](https://github.com/go-gremlins/gremlins/blob/v0.6.0/internal/diff/parse.go#L25-L45)).

**Q5–Q7.**
- No hook; `go` is hardcoded from PATH.
- The JSON output has file, line, column and status, but no diff ([structure.go L37-L46](https://github.com/go-gremlins/gremlins/blob/v0.6.0/internal/report/internal/structure.go#L37-L46)).
- Docker: not documented.

## What todd can take from this

All inference from the sections above:
- **Selection by per-test coverage is standard.** Stryker, mutmut, Infection and PIT all do it, and todd's pass 2 does the same. What is new in todd is that coverage is built across packages, and that "covered by nothing" means "run the whole suite", not "skip".
- **Giving the tool a list of changed lines without git is solved twice:** `cargo-mutants --in-diff` and Stryker `--mutate file:a-b`. cosmic-ray reads ranges from config. mutago has no such input. A `--lines file:a-b` or `--in-diff` flag upstream would make the shadow `.git` from ADR 0005 unnecessary and shrink the exec script.
- **The mutant must reach child processes.** Tools that write to disk in an isolated copy (cargo-mutants, gremlins) are the safe model. mutago's built-in `-overlay` does not reach `go build` inside a test. That is exactly why pass 2 exists. An exec script that applies the mutant itself fixes this, but in-place writes make a parallel run unsafe.
- **Hook verdicts.** Every hook maps "exit 0 = tests passed = survived". Only Stryker and cargo-mutants give timeouts their own status. mutago's custom-exec timeout becomes *errored*, so todd's script must own the timeout.
- **For #132:** one mutago run per package with `--exec` gives one pass. But it is serial, and selection, the changed-line skip and the fallback all live in the script. An alternative with the same result: keep todd's own loop (todd already applies mutants in shadow copies, in parallel) and use mutago only to enumerate mutants. mutago has no list-only mode with a report, though: `--dry-run` only counts, and `--no-exec` skips reports. That would need an upstream flag too.

## Open questions

- mutago: would upstream accept (a) `--per-test` with `--exec` passing the covering tests, (b) a line-list / diff-file filter, (c) a JSON list of mutants with `--no-exec`, or (d) workers > 1 with `--exec`? Each would remove a piece of the exec script.
- mutago `--exec`: is there a way to get the mutant's line other than comparing `MUTATE_ORIGINAL` with `MUTATE_CHANGED`? `MUTATE_*` carries no line or ID. `MUTATE_CHANGED` ends in `.<n>`, but that is a per-file counter, not the stable `id` (from source, L840-L842; not tested).
- Why does `--exec` force one worker? Probably because scripts write in place (inference). There is no comment at L1086-L1095.
- cosmic-ray: is timeout → killed (source) or → incompetent (docs) the intended behaviour?
- Stryker: do the vitest, tap and jasmine runners set `process.env` like jest, or only the global like mocha? Not checked.
- Infection: does the include interceptor stay active in PHPUnit `@runInSeparateProcess` tests? Not verified.
- cargo-mutants: does a `CARGO=` docker wrapper cope with per-job build dirs and process-group timeout kills? Untested.
- The repo `avito-tech/mutago`, named in mutago's README as its upstream, returns 404. avito-tech/go-mutesting is the live upstream.
