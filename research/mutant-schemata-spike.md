# Mutant schemata for pass one: compile once per package, switch mutants at run time

#121 proposes mutant schemata: compile every mutant of a package into one test binary, then pick the active one at run time. #464 found that pass one's per-mutant `go test -c` build dominated for `internal/check`. #1075 (serial preamble) and #1076 (fixed parts that finish unevenly) are about the same run. This spike asks two questions. Can schemata plus a todd-owned worker pool replace mutago's runner in pass one with the same survivors? And is it much faster?

**Short answer:** yes, with the same survivors, but the speed-up depends on the package.
- **Same survivors.** Schemata gave exactly today's survivors on both packages: 5 of 502 mutants in `internal/runner` and 4 of 609 in `internal/covcache` (measured). The mutants that don't compile were the same 56 and 67 in both arms (measured).
- **Build-bound packages gain a lot.** `internal/covcache` has a 0.06 s suite. Pass one took 342 s there today, and **about 39 s** with schemata, 8.8× faster (measured). CPU time fell from 1242 s to about 30 s for the runs (measured).
- **Sleep-bound packages gain little from schemata alone.** `internal/runner` has a 10 s suite that mostly waits. Pass one took 872 s today. Schemata with 4 workers took 702 s in all, at most 1.24× faster (measured; the baseline started under more load). That package needs two other levers:
  - more workers than cores: 12 workers instead of 4 took 389 s instead of 702 s, 1.8× from the pool's width alone (a 12-part baseline was not measured);
  - only the covering tests per mutant: 254 s, 3.4× against the baseline.
- **Hanging mutants cost the most now.** Their serial rerun alone took 155–189 s of the runner runs (measured).
- **Encoding.** Every switch is derived from mutago's own diff, so no mutator is re-implemented. 978 of 988 compiling mutants took a switch. The other 10 are package-level `const` values and fall back to today's per-mutant build (measured).
- **Overhead.** The switches cost nothing measurable in run time (measured).
- **Recommendation:** build it, in four slices (below). mutago then only lists the mutants.

```
pass one per package (proposed)
──────────────────────────────────────────────────────────────────────────
mutago --exec=true ./pkg            list: id, mutator, file, line, diff   ~2 s
  │
schemata plan (go/types, in the toolchain's container)
  │   each mutant alone type-checks?      no  → skipped (= mutago's skipped)
  │   site from mutago's diff → switch    no  → fallback: per-mutant overlay build
  │   switched package type-checks once
  │
go test -c -overlay=schemata.json ./pkg   ONE build                       ~1 s
  │
pool of W workers, one queue (#1076), per mutant:
  TODD_MUTANT=N ./pkg.test -test.run=^(covering units)$ -test.failfast
  limit = 2 × (covering units' map times) + 10 s  (Q84, no preamble: #1075)
  exit 0 → survived, ≠0 → killed, limit → rerun alone (Q77)
```

## How the runs were made

- **Box:** a 4-core box shared with other agents' jobs. Docker was denied, so everything ran on the host with `GOTOOLCHAIN=go1.27.3` (go1.27.3), `CGO_ENABLED=0` and `GOMAXPROCS=4`.
  - The shell exports `GOMAXPROCS=12`. A first baseline started with 12 parts on 4 cores, at a load of 33, and was stopped.
  - Every number below comes from a run with 4 parts or 4 workers, unless it says otherwise.
  - The load average is given at the start and end of each timed run. No two timed runs overlapped.
- **Tree:** a clone of `origin/main` at 93f62ee, copied without `.git`. mutago v2.10.37 is todd's pin, with todd's config: the 15 mutators and `ignore_source_lines` of `mutagoRun`.
- **Baseline:** today's pass one. A throwaway test (`baseline_driver_test.go.txt`) calls `mutation.Set(golang.Go{}, golang.Go{}, …)` on the whole package. That is the real `mutagoRun`, run the way todd runs it:
  - the listing and the deal into GOMAXPROCS parts (`.todd-skip`);
  - the `--todd-prepare` preamble (timing and self-check);
  - the parts in parallel through `.todd-exec.sh`, then the reruns alone of unconfirmed mutants.
  - Survivor ids come from `Set`. Per-mutant outcomes come from the `pass 1 mutant` and `pass 1 rerun` log lines.
- **Schemata:** the prototype in [mutant-schemata-spike/](mutant-schemata-spike/) has three commands:
  - `plan`: type-checks, finds the sites and writes the overlays;
  - `run`: the worker pool;
  - `covmap`: one cover profile per test, each test run alone, for variant B.
  - **A** runs all package tests per mutant. **B** runs only the tests whose profile covers the mutant's line.
  - The limit follows Q84: 2× the tests' time + 10 s. A uses the unmutated suite (10 s, giving 30 s). B uses the sum of the covering tests' times.
  - A run that hits the limit is rerun alone after the pool. A second timeout counts as killed (Q77).
- **Caveat on the runner baseline:** the stopped 12-part run had already built some runner mutants, so the 4-part baseline got some build-cache hits. If anything, its build cost is understated. The covcache baseline was cold for every mutant. The runner baseline started at a load of 13.6, while the schemata runs started near 0.5–1.3, so the runner speed-ups are upper bounds.
- **Repeats:** each arm ran once. "Same survivors" compares killed against survived per mutant. It does not compare which test failed first.
- **CPU:** the CPU column counts the test and build processes the run started. For schemata, add the plan's 52–55 s CPU.

## Results

### internal/runner (502 mutants, 105 tests; suite 10 s wall, about 2 s CPU)

| run | survivors | wall | of which | CPU (children) | load start → end |
|---|---|---|---|---|---|
| **baseline**: `mutagoRun`, 4 parts | **5** | **872 s** | listing 2.1 s + preamble 20.3 s + parts 577/578/631/660 s + 6 reruns alone 189 s | 963 s (28 % of 4 cores) | 13.6 → 0.6 |
| **A**, 4 workers | **5, same set** | 702 s | listing 2 s + plan 19 s + build 1.1 s + pool 525 s + 6 reruns 155 s | 420 s (15 %) | 0.5 → 0.6 |
| **A**, 12 workers | **5, same set** | 389 s | listing + plan + build 22 s + pool 187 s + 6 reruns 180 s | 385 s | 1.3 → 0.7 |
| **B**, 4 workers, uncovered line → all tests | **5, same set** | 254 s | 22 s + covmap 3 s + pool 139 s + reruns 89 s | 104 s | 1.1 → 1.3 |
| B, 4 workers, uncovered line survives without a run (naive) | 27 | 242 s | 22 s + 3 s + pool 118 s + reruns 100 s | 82 s | 0.6 → 0.7 |

All numbers measured. "Same set" means the escaped ids are identical to the baseline's (`diff` of the sorted ids).
- **The 5 survivors** are:
  - `numbers/incrementer` and `numbers/decrementer` on `exec.go:150`, switched;
  - the same two mutators on the package-level `const watchdogGrace` at `exec.go:200`, fallback builds;
  - `branch/if` at `run.go:255`, switched.
- **The 6 timeouts** were the same 6 mutant ids in the baseline and in A (`exec.go:111,125`, `run.go:197–199,211`). Both arms count them as killed after the rerun alone.
- **Why the naive B differs: line mapping, not schemata.**
  - 8 of its 24 "uncovered" mutants sit on package-level `const` lines, which no coverage block holds.
  - 16 sit on `case` expression lines in `shadow.go`, which no block holds either. Go's cover blocks start after a clause's colon.
  - With "no block → all tests" (the row above it), B matches the baseline exactly.
  - todd's own map would treat the two kinds differently.
    - For the `const` lines, its standing lines are the answer (#852). From source: `internal/covcache/coveringtests.go` gives a line with no units of its own the units of the lines standing for it. `internal/lang/golang/standing.go` answers which lines use a declaration.
    - For `case` lines, standing lines do not help (inference): a case line gets units of its own from the block that ends on it, and those can be the wrong ones (see covcache below).

### internal/covcache (609 mutants, 85 tests; suite 0.06 s)

| run | survivors | wall | of which | CPU (children) | load start → end |
|---|---|---|---|---|---|
| **baseline**: `mutagoRun`, 4 parts | **4** | **342 s** | listing 2.0 s + preamble 0.7 s + parts 319/322/324/328 s + 1 rerun alone 10.9 s | 1242 s (91 %) | 1.3 → 9.8 |
| **A**, 4 workers | **4, same set** | **39 s** | listing 2 s + plan 15 s + build 0.9 s + pool 10.6 s + 1 rerun 10.2 s | 30 s (runs) | 7.7 → 6.7 |
| B, 4 workers, uncovered line → all tests | 5 | 38 s | as A, covmap 0.2 s, pool 10.2 s, rerun 10.1 s | 23 s | 6.7 → 5.2 |

All numbers measured.
- **Killed mutants are fast:** a median of 19 ms per killed mutant in A.
- **The extra survivor in B is again line mapping.**
  - It is `expression/remove` on the `case` line `covcache.go:320`.
  - The naive map credits that line to the 6 tests whose previous clause body ends on it.
  - The one test that evaluates the case and kills the mutant, `TestStaleThroughGoneUnseen`, has no block on that line (measured with `-test.v` on `TODD_MUTANT=173`).
  - The line has units of its own, so neither "no block → all tests" nor standing lines rescue it. A mutant on a `case` expression needs the units that ran its switch statement (inference). That gap belongs to any covering-tests pass one (#464), with or without schemata.

### Build once versus per mutant, overhead, flakes

- **Build:**
  - One schemata build of `internal/runner`, with the runner package recompiled and the test binary linked: 1.1 s, measured twice on an idle box. covcache: 0.9 s.
  - A fresh per-mutant overlay build of runner: 1.2 s (one sample). The fallback builds of the spike: 0.32–0.46 s each, with dependencies cached.
  - Today's pass one in covcache costs 1242 s CPU for 542 mutants: **2.3 s CPU per mutant** for the build, mutago and `go` start-up. Schemata's runs cost about 0.05 s CPU per mutant there (measured).
- **Switch overhead:** 20 runs each of the unmutated suite, 4 at a time.

  | binary | wall per run | CPU per run |
  |---|---|---|
  | plain build | 10.14 s | 2.01 s |
  | schemata, `TODD_MUTANT=0` | 10.15 s | 1.96 s |

  - That is no measurable difference (measured).
  - The instrumented runner source grows from 1144 to 3078 lines. The test binary grows by 0.6 %, from 7.59 to 7.64 MB.
  - Inference: hot loops in dense code could show overhead. The paper's CppCheck figure was 0.81×.
- **False kills:** 0 of 20 runs failed for either binary (measured).
- **Plan cost:**
  - Type-checking each mutant alone, then each switched site alone, takes 15–19 s wall, with 52–55 s CPU on 4 cores (measured). That's half of covcache's total.
  - Inference: the per-site checks could become one check of all switched sites together, with bisection on failure. That roughly halves the plan. The "alone" check must stay for every mutant (see the 3 constant-index mutants below).

### Where the time goes now (runner)

- **Busy share:** the baseline used 28 % of 4 cores, and schemata A used 15 %. The suite mostly sleeps: timeouts, watchdogs and `sleep` children. Builds are not what bounds runner, so more workers help (#1076): 12 workers cut the pool from 525 s to 187 s with the same verdicts.
- **Hanging mutants:** the 6 hanging mutants then cost about half the wall. Each one is rerun alone after the pool, at the full limit: 6 × 30 s.
  - B's limits are shorter, 10–29 s. Its covering-test runs cut the pool to 139 s.
  - Inference: reruns at B's limits, run in parallel at a low worker count instead of strictly alone, would take another 100–150 s off.

## How the prototype encodes mutago's mutators

**No mutator is re-implemented.**
1. For each listed mutant, the prototype applies mutago's diff.
2. It parses both files and walks the two ASTs in parallel, ignoring positions and comments, down to the deepest node pair that holds every difference.
3. The switch's mutated branch is mutago's node, printed with `go/printer`.

So with `TODD_MUTANT=N` the binary runs mutago's code for that node and the original everywhere else (by construction). From the node pair, it climbs to the nearest node a switch can hold:

| kind | rewrite | used when |
|---|---|---|
| expr | `func() T { switch toddMutant { case N: return M … }; return O }()` | a value expression whose type the file can name (untyped constants get their default type). Not an assignment target, `&x`, a call's function, a `go`/`defer` call, a `recover()` call, or anything in a const or type context |
| stmt | `if toddMutant == N { M } else if … { … } else { O }` | a statement in a block or case body, other than `:=`, a declaration or a labelled statement. An `if` chain, not a `switch`, so `break`/`continue` keep their target |
| block | `{ if toddMutant == N { M… } else { O… } }` | a block whose statement list changed; `:=` scope stays inside |
| clause | `case x: if toddMutant == N { M… } else { O… }` | a case or comm clause body, with an unchanged case list |

Several mutants on one node share one switch. A switch nested inside another switch's original branch keeps working. One generated file adds `var toddMutant = <atoi(os.Getenv("TODD_MUTANT"))>`.

The 15 enabled mutators, over both packages (measured; mutago's semantics from source at v2.10.37):

| mutator | what mutago does | encoding (count) | not compiled alone |
|---|---|---|---|
| arithmetic/assignment | `x op= y` → `x = y` | stmt (4) | – |
| arithmetic/base | `+ − * / %` swapped | expr (15), fallback const (2) | – |
| arithmetic/bitwise | `& \| ^ &^ << >>` swapped | expr (5) | – |
| branch/case | case body → no-op using its vars | stmt (18), clause (5) | – |
| branch/else | else body → no-op | stmt (2) | – |
| branch/if | if body → no-op (keeps a terminating return) | stmt (120), block (61) | – |
| conditional/negated | `< > <= >= == !=` negated | expr (160) | – |
| expression/comparison | `<`↔`<=`, `>`↔`>=` | expr (24) | – |
| expression/logical | `&&`↔`\|\|` | expr (83) | – |
| expression/remove | an operand of `&&`/`\|\|` → `true`/`false` | expr (126) | – |
| loop/break | `continue`↔`break` | stmt (9) | – |
| loop/condition | `for` condition → `1 < 1` | expr (3) | – |
| numbers/decrementer | int/float literal − 1 | expr (64), fallback const (4) | 60 (array lengths in types and composite literals, e.g. `[2]string`) |
| numbers/incrementer | int/float literal + 1 | expr (66), fallback const (4) | 63 (60 array lengths, 3 constant indices `u[1]` → `u[2]` into a `[2]string`) |
| statement/remove | statement → `_, _ = vars` no-op | stmt (213) | – |

- **Semantics match** for all 15 mutators. The mutated node is mutago's own, so the switch can only differ through evaluation context. The closure evaluates its operands in the same order and exactly once. The `if` chain doesn't capture `break` or `continue`. 978 switched mutants gave exactly the baseline verdicts (measured). Two mutators produced no mutant in runner (`branch/else`, `loop/condition`). covcache had 2 and 3, so all 15 were exercised.
- **The compile check matches mutago's.** The "not compiled alone" column is the prototype's own `go/types` check of each mutant with the package's internal tests. It matched mutago's skipped set exactly: 56 of 56 and 67 of 67 (measured).
  - **This check matters.** A mutant that doesn't compile alone can compile inside a switch, and then get a verdict that today's run never gives.
  - Here that's 3 mutants: `u[1]` → `u[2]` on a `[2]string`. The compiler rejects the constant index alone. In a closure the index is no longer constant, so the switched build would compile it and panic at run time, which counts as "killed".
  - An unused variable would behave the same way.
- **Const contexts:** the 10 fallbacks are all package-level `const` values (`watchdogGrace`, `killGrace`, `keptLines`, `keptMaps`). The array lengths here never compiled mutated, so they are skipped, not fallback. Inference: a local `const` would take a block switch, and a package-level `var` initializer could take an expr switch, which the prototype doesn't do yet.
- **Switches that didn't type-check:** 0 of 978 (measured). The switched packages type-checked and built at the first try.

## Risks

- **Semantics.** By construction, and on 988 mutants measured. The prototype excludes cases that are known to differ:
  - `recover()` inside a closure;
  - `go`/`defer` calls, whose evaluation time would change;
  - assignment targets and `&x` (addressability).
  - Not yet seen, so it relies on the type-check and the fallback (inference): duplicated labels in a block switch (a compile error), and `fallthrough` at the end of a switched clause body.
- **Init order.** `toddMutant` is a package variable whose initializer reads only the environment. Go orders package initialization by dependency, including references through functions. So any initializer that reaches a switch runs after `toddMutant` is set (Go spec; neither package has such an initializer, so not measured).
- **Inlining.** The closures are immediately called. The overhead was not measurable on runner (above).
- **Goroutines.** `toddMutant` is written once before `main` and only read afterwards. That's race-free, and goroutines see the same mutant.
- **Child processes:**
  - runner's tests re-exec `os.Args[0]`, for example `TestPipeHolder`. `Exec` builds the child's environment from `os.Environ()` (`internal/runner/exec.go:102`), so the child inherits `TODD_MUTANT` and runs the same mutant. That is what today's mutated binary does.
  - A test that sets `cmd.Env` without inheriting would run its child unmutated. That would be a new divergence, and none was seen here.
  - A child `go build` sees neither mutago's overlay nor the schemata, so nothing changes there (pass two still covers it, #118).
- **Leaked processes.** `TestPipeHolder` starts a holder with its own session. A mutant run that is killed at its limit can leave it orphaned, since a process-group kill doesn't reach it. That happens today too (`timeout -k`).
- **One bad site breaks the whole build.** That is why there's a type-check before the build, and a per-mutant fallback. If `go/types` and the compiler disagree, the schemata build fails, and todd must then fall back to per-mutant builds for the package (inference; not seen here).
- **Exec prefix (`TODD_EXEC`, Docker): inference, since Docker was denied.**
  - The plan needs export data from `go list -export`. That data lives in the container's `GOCACHE`, so the planner must run where the toolchain is. Two ways: a pinned todd helper started with `go run` through `TODD_EXEC`, as mutago is today, or the plan inside the same `sh -c` program.
  - The pool must run inside **one** container call per package. Inside it, either the helper's pool or `xargs -P W` over `TODD_MUTANT=N timeout L ./pkg.test …` writes one exit code per mutant into a JSON file. That keeps the verdict structured and needs no message text.
  - One `docker compose run` per mutant would add a container start to each of hundreds of runs (not measured).
- **Coverage for B.** Variant B is only as good as its line map. The naive map gave 24 and 1 false survivors (measured).
  - `const` lines: todd's standing lines answer them (#852, from source).
  - `case` lines: not answered by standing lines. They need the units that ran the switch (inference).
  - Where no line can be placed, keep the whole package's tests, as pass two does.
- **Flakes.** 0 of 20 in either arm. The runner suite's sleeps and kills under 12 workers gave the same verdicts (measured).

## What remains of mutago, and of #400

- **mutago keeps only the listing:** `--exec=true` gives id, mutator, file, line and diff (research/one-pass-poc.md). The wrapper `.todd-exec.sh` goes, and so do:
  - `--todd-limit`, `--todd-run` and `--todd-prepare`/`--todd-checked`;
  - the preamble and the self-check (the `TODD_MUTANT=0` run is the self-check, and map times give the limit, #1075);
  - the parts and `.todd-skip` (#980);
  - reruns by `--run-mutant-id`;
  - `Resolve`.
- **#400 shrinks.** Its typed run plan stops being an argv protocol around a shell program. It becomes plain data in Go: the listed mutants, each one's status (switched, fallback or skipped), covering units and limit, and the pool's results.
  - The store key can name the package's mutant set, or each mutant, instead of a "part i/n deal 2" (#1076).
  - Most of #400's argv-order hazards disappear with the argv: `Rerun` before `prepared`, the "package dir last" assumption, and the wrapper types that hide interfaces. The listing call keeps a small argv, `--match`/`--git-diff-lines`.

## Recommendation

**Build it.** The survivors match, the encoding needs no mutator code of todd's own, and build-bound packages get 8–9× faster. Sleep-bound packages need the pool and covering tests on top. Slices, each with the corpus verdicts unchanged:
1. **Planner as a todd helper run through `TODD_EXEC`:**
   - list → type-check every mutant alone → sites from mutago's diff → overlay;
   - per-mutant fallback for package-level constants and failed switches.
   - Red tests: one fixture per mutator, plus an equivalence test asserting that a switched mutant's verdict equals its per-mutant build's.
2. **One build and one in-container pool per package,** replacing the parts and the preamble:
   - a queue, not a deal (#1076);
   - a structured exit code per mutant;
   - Q84's limit from map times (#1075);
   - more workers than cores when the suite is mostly idle (the busy share is known from the map).
3. **Covering tests per mutant from todd's coverage map** (#464):
   - standing lines for declaration lines (#852);
   - the switch's units for `case` lines (a gap, measured in covcache);
   - "no line → the package's tests".
   - This is where runner's 3.4× comes from. It shipped only with "no block → all tests" in the spike.
4. **Cheaper timeouts:**
   - rerun hanging mutants at B's limits;
   - run the reruns concurrently at a low width instead of under `runner.Alone`, keeping Q77's "second timeout = killed".
   - Measure on the guard host (8 cores) before and after, on a check of `internal/runner` and one of `internal/check`.

Not measured here: the guard host, Docker, `internal/check`, diff mode (`--git-diff-lines`, Q76) and function-scoped runs (`--match`). The listing call takes the same flags, so the plan inherits them (inference).

## Addendum 2026-12-06: the guard host, in the container, small runs

Closes the gaps above: Go 1.26.10 inside `todd-shadow-ro` (golang:1.26-bookworm, read-only repo, tmpfs), the guard's normal run sizes, `--match` and `--git-diff-lines`. Script: [mutant-schemata-spike/run.sh.txt](mutant-schemata-spike/run.sh.txt). Tree: main at f8d313a. GOMAXPROCS 8, 8 workers. One run each. The guard host was loaded by the builder's guard checks: load 16 during the baselines, 34 during the schemata arms (against schemata).

| run | mutants listed / compiled | today (`mutation.Set`, 8 parts) | schemata total | of which plan / build / run | survivors |
|---|---|---|---|---|---|
| F: `--match=^(StaleBy\|StaleThrough)$` | 52 / 39 | 11.2 s | 6.3 s | 1.8 / 3.9 / 0.1 s | 1 = 1, same id |
| W: whole internal/covcache | 609 / 542 | 74.8 s | 29.0 s | 7.5 / 0.4 / 20.1 s | 4 = 4, same ids |
| D: `--git-diff-lines` on 0a0bc00 | 24 / 17 | not run | 1.4 s | 0.6 / 0.5 / 0.0 s | 0 |

All measured.
- **Same survivors** as today's pass one on the toolchain the guard runs, in the container. Skipped = mutago's: 13, 67 and 7.
- **The plan scales with the run:** 0.6 s for 24 mutants, 1.8 s for 52, 7.5 s for 609. The guard's median run is 14 mutants (guard host metrics since 2026-12-01).
- W's run includes one rerun alone at its 10 s limit, as on the 4-core box. W's 2 fallbacks are package-level consts.
- **Still not spiked:** the planner as a helper wired into `mutation.Set`; reruns under the host's `runner.Alone`; a diff-mode baseline.

## Addendum 2026-12-06 (#121 grilling, guard host, Go 1.26.10, in container)

- **Reruns (Q2):** covcache with every limit scaled to about 20 ms, so mutants time out on purpose. The helper reran 192 timeouts in 4.3 s, queue included. One new call per rerun would add about 78 ms of rebuild plus 0.63 s of container start each, about 136 s in total. 189 of 192 verdicts matched; the 3 differences are timing noise around the artificial limit under load (inferred). A spike limit rounded to `0.000` ran unbounded for an hour, because `timeout 0` means no limit. So limits travel as whole durations and are never 0.
- **Covering tests (Q3):** with todd's own map plus standing lines, there was one extra survivor (`166ed150…`, `expression/remove` on `covcache.go:320`, a `case` condition). It is killed only by `TestStaleThroughGoneUnseen`, which checks that case, finds it false and runs the next one. Go's cover tool counts only a case's body, so that test isn't a covering test of line 320: a false deny, filed as #1088.
- **Every package:** plan and build across todd's 31 packages. 9 failed: 8 on vet's bools check (`go test -c` runs vet; 14 `||`<->`&&` mutants such as `k == lang.Production && k == lang.Test`), and 1 has no listing (`internal/lang/golang/contract`, mutago exit 3). With `-vet=off` all 8 build. Mutants needing their own build: 2 to 8 in each of 6 packages.
