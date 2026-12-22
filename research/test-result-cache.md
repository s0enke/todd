# Caching test results without a stale PASS

todd runs the project's tests in shadow copies, often many times per edit. Go's test result cache is fast, but it gave a stale PASS (#128): a test that runs `go run ./cmd/x`, or builds a binary in `TestMain` and executes it, depends on code the cache key never sees. With `-trimpath` the shadow copy with an edit and the real tree without it hash the same, so the cached PASS crosses over. `-count=1` fixed it but gave up the speed.

The prior art splits into four families: declared inputs (Bazel, Gradle, Nx), traced inputs (BuildXL, tup, Rattle), coverage-based test selection (testmon, Ekstazi, TIA), and whole-tree content keys. **Only two are correct by construction when tests spawn child processes:** a key over the whole input tree, and tracing that follows the whole process tree. Coverage-based selection is correct only to the extent that the children are instrumented too. Every coverage tool that is careful about this says so: Ekstazi calls itself unsafe outside the JVM process, and TIA falls back to running everything when it can't follow the code. todd can still get most of the speed back, because #118 already makes errors in test *selection* self-correcting (a missed test gives a survivor, which is rechecked before a deny). Silent errors happen only where a cached *verdict* is reused. Those reuses need an exact key.

## Go: the key covers the test process, not its children

`go test` caches only in package list mode, and only when every test flag is in a fixed cacheable set: `-benchtime, -coverprofile, -cpu, -failfast, -fullpath, -list, -outputdir, -parallel, -run, -short, -skip, -timeout, -v`. Any other flag disables caching, and "the idiomatic way to disable test caching explicitly is to use -count=1" ([test.go L127-140, go1.27.3](https://github.com/golang/go/blob/go1.27.3/src/cmd/go/internal/test/test.go#L127-L140); the check is at [L1851-L1880](https://github.com/golang/go/blob/go1.27.3/src/cmd/go/internal/test/test.go#L1851-L1880)). `-coverprofile` and `-outputdir` are cacheable but don't go into the key. Flags given through `GOFLAGS` are injected before the explicit arguments ([testflag.go L365-L367](https://github.com/golang/go/blob/go1.27.3/src/cmd/go/internal/test/testflag.go#L365-L367)), so `GOFLAGS=-count=1` should disable caching too. That last point is an inference from the source; it wasn't tested.

The lookup has two levels ([test.go L1882-L1918](https://github.com/golang/go/blob/go1.27.3/src/cmd/go/internal/test/test.go#L1882-L1918)):

1. **testID** = hash of the test binary (or of its linker inputs), the cacheable args and the exec wrapper: `"test binary %s args %q execcmd %q"`. Under that ID the go command stores the *test log* from the last run.
2. **testInputsID** = hash of what that log lists ([`computeTestInputsID`, L2018-L2076](https://github.com/golang/go/blob/go1.27.3/src/cmd/go/internal/test/test.go#L2018-L2076)):
   - `GODEBUG`, always.
   - `getenv NAME`: the variable's value.
   - `chdir`, `stat`: the stat result.
   - `open`: size, mode and mtime only. Content is not hashed ("assume the mtime and size … are good enough", [L2094-L2130](https://github.com/golang/go/blob/go1.27.3/src/cmd/go/internal/test/test.go#L2094-L2130)). A file younger than 2 s makes the result uncacheable.
   - Opened or stat'ed files outside the module, GOPATH or GOROOT root are skipped ([L2052, L2061](https://github.com/golang/go/blob/go1.27.3/src/cmd/go/internal/test/test.go#L2052)).

The log comes from `-test.testlogfile`, which the go command passes to the test binary ([L1592-L1595](https://github.com/golang/go/blob/go1.27.3/src/cmd/go/internal/test/test.go#L1592-L1595)). Only that binary installs the logger, via `testlog.SetLogger` in `testing/internal/testdeps` ([deps.go L117-L126](https://github.com/golang/go/blob/go1.27.3/src/testing/internal/testdeps/deps.go#L117-L126)). The hooks are `os.Getenv/LookupEnv` ([env.go](https://github.com/golang/go/blob/go1.27.3/src/os/env.go#L102)), `os.Open`-family ([file.go](https://github.com/golang/go/blob/go1.27.3/src/os/file.go#L411)), and `os.StartProcess`, which logs only `open <executable>` ([exec.go L271-L273](https://github.com/golang/go/blob/go1.27.3/src/os/exec.go#L271-L273)).

**Confirmed: child-process inputs are not in the key.** A child is a separate process with no logger. Its env reads, its file opens, and the module sources that `go build`/`go run` compile are never logged. The only trace a spawn leaves is the executable path. For `go` that path is outside the module and skipped. For a binary built into `t.TempDir()` it is also outside, and also skipped. Even inside the module it would count only through size and mtime. The cache also skips the test log entirely when `work.ExecCmd` (a `-exec` wrapper) is set ([L1593](https://github.com/golang/go/blob/go1.27.3/src/cmd/go/internal/test/test.go#L1593)). Two side effects for shadow copies follow from this code (inference, untested). Opened paths are absolute, so a test that reads `testdata/` gets a different key in every shadow copy. And freshly copied files are younger than 2 s unless mtimes are preserved, so those results are not cached at all.

Upstream knows about the gap, but there is no fix:
- [golang/go#60057](https://github.com/golang/go/issues/60057) (open): "the variables accessed by the subprocess … do not end up recorded in the cache key".
- [golang/go#23799](https://github.com/golang/go/issues/23799) (open proposal): let a test mark itself uncacheable. Today only the caller can do that (`-count=1`).
- [golang/go#60182](https://github.com/golang/go/issues/60182) (open): coverage from other binaries is not collected in tests.
- [golang/go#69566](https://github.com/golang/go/issues/69566) (open): `go run` invoked from `go test` can corrupt the build cache. Watch it, since todd's own `TestMain` builds `./cmd/todd`.

Debug knobs ([`go help cache`, alldocs.go L2390-L2405](https://github.com/golang/go/blob/go1.27.3/src/cmd/go/alldocs.go#L2390-L2405)):
- `GODEBUG=gocachetest=1` prints each reuse decision.
- `gocachehash=1` prints the hash inputs.
- `gocacheverify=1` bypasses the cache and checks that results match.
- `GOCACHEPROG` plugs in an external cache, but it sees the same keys, so it inherits the same gap.

The build cache (compiled packages) is a separate, content-keyed layer and stays shared under `-count=1`.

## Declared inputs: Bazel, Buck2, Pants, Gradle, Nx, Turborepo

**How it works.** The user or a rule declares every input. The cache key is a hash of the command plus the declared inputs' contents.

**Bazel.** With `--cache_test_results=auto` (the default), Bazel reruns a test only if "Bazel detects changes in the test or its dependencies", the test is tagged `external`, `--runs_per_test` is set, or the test failed ([user manual](https://bazel.build/docs/user-manual)). Tag `external` forces execution, and `no-cache` never caches the test, locally or remotely ([common definitions](https://bazel.build/reference/be/common-definitions)). The test encyclopedia makes hermeticity a contract: tests "ought to access only those resources on which they have a declared dependency" and must reach inputs through runfiles ([test encyclopedia](https://bazel.build/reference/test-encyclopedia)). Child processes are covered *because* the binary a test runs is itself a declared `data` dependency, so its content hash is in the test's key. The sandbox enforces this only partly. Actions see an execroot of declared inputs, but sandboxing "doesn't hide the host environment", and "processes can freely access all files on the file system" by absolute path ([sandboxing](https://bazel.build/docs/sandboxing)).

**Pants and Buck2.** Pants infers dependencies from imports, caches each test file's result separately, and builds `runtime_package_dependencies` into the test chroot, for example a `.pex` the test runs as a subprocess ([Pants test goal](https://www.pantsbuild.org/stable/docs/python/goals/test)). Buck2 caches actions by an action digest over command and inputs ([glossary](https://buck2.build/docs/concepts/glossary/), [remote execution](https://buck2.build/docs/users/remote_execution)). Buck2 does not reuse a `buck2 test` result by default (settled 2026-12-22): the test stage reads the remote action cache only when the rule's test provider sets `supports_test_execution_caching` (default off), and "We never upload local test executions" ([orchestrator.rs L1684-L1740](https://github.com/facebook/buck2/blob/588f3e828a606321a670492562b4f4c7697f2201/app/buck2_test/src/orchestrator.rs#L1684-L1740), [external_runner_test_info.rs L129-L130](https://github.com/facebook/buck2/blob/588f3e828a606321a670492562b4f4c7697f2201/app/buck2_build_api/src/interpreter/rule_defs/provider/builtin/external_runner_test_info.rs#L129-L130)).

**Gradle, Nx, Turborepo.** Gradle fingerprints declared inputs and outputs, and warns that an undeclared input means "the task will be considered up to date when it's not" ([incremental build](https://docs.gradle.org/current/userguide/incremental_build.html)). Nx hashes declared file globs, runtime commands, env vars and external dependencies ([Nx inputs](https://nx.dev/docs/reference/inputs)). Turborepo combines a global hash with a task hash that by default covers "all source-controlled files in the package directory", and "assumes that your tasks are deterministic" ([Turborepo caching](https://turborepo.dev/docs/crafting-your-repository/caching)).

**Catches / misses.** It catches child processes exactly when someone declared what they run. An undeclared input means a stale PASS. Declarations live in the project (BUILD files, `inputs`), which todd cannot require.

## Traced inputs: BuildXL, tup, Rattle, fabricate, Shake

**How it works.** These tools run the command, observe every file it reads, and key the cache on those files' contents. The trace includes child processes.

- **BuildXL** hooks Win32 file APIs with Detours. On Linux it interposes libc, which "only applies to executables that are dynamically linked to libc". It names Go binaries as the notable exception ([Sandboxing.md](https://github.com/microsoft/BuildXL/blob/78e115548673330e42978820aeb41bce851f293c/Documentation/Specs/Sandboxing.md)). For static binaries it falls back to a ptrace+seccomp tracer, chosen at each `exec` ([PTraceSandbox.md](https://github.com/microsoft/BuildXL/blob/78e115548673330e42978820aeb41bce851f293c/Documentation/Wiki/LinuxDevelopment/PTraceSandbox.md)), and an eBPF sandbox is being rolled out. Cache lookup has two phases: a *weak fingerprint* (declared inputs) selects candidate *pathsets* (observed reads, probes and enumerations), and the *strong fingerprint* adds the hashes of the files in that pathset ([Two-Phase-Cache-Lookup.md](https://github.com/microsoft/BuildXL/blob/78e115548673330e42978820aeb41bce851f293c/Documentation/Wiki/Advanced-Features/Two-Phase-Cache-Lookup.md)). This is the same structure as Go's testID → testlog → testInputsID. The difference is that BuildXL's pathset includes the children.
- **tup** monitors each command's file accesses (FUSE, or a degraded mode without it), records every read as a dependency, and reports reads of generated files that were not declared as errors ([tup manual](https://gittup.org/tup/manual.html)).
- **Rattle** ([Spall, Mitchell, Tobin-Hochstadt, "Build Scripts with Perfect Dependencies", OOPSLA 2020](https://arxiv.org/abs/2007.12737)) captures dependencies "by tracing execution", so they are "always correct by construction". It uses [fsatrace](https://github.com/jacereda/fsatrace/tree/4d4a967293eed5bd2a0298c5be6858e3f7fccb28) (LD_PRELOAD / DLL injection), and its README warns: "If you use Go compiled binaries on Linux or guard host then it's unlikely to be traced", and the same holds for static binaries and SIP-protected macOS binaries. For those cases it points to ptrace-based tools such as Bigbro ([rattle README](https://github.com/ndmitchell/rattle/blob/3c935ca004ec8557ad6edb92d42f8bdf5bc78f46/README.md)). Shake's `LintFSATrace` and `AutoDeps` use the same fsatrace ([Shake docs](https://hackage-content.haskell.org/package/shake-0.19.9/docs/Development-Shake.html)).
- **fabricate** uses strace, falls back to file access times, and checks inputs with MD5 hashes rather than timestamps ([fabricate](https://github.com/brushtechnology/fabricate)).

**Catches / misses.** Done properly (ptrace/eBPF/Detours over the whole process tree), tracing catches child processes, including a child `go build` reading module sources. LD_PRELOAD tracing misses todd's exact case: `go` and the binaries it builds are static Go programs. Tracing also needs ptrace or eBPF rights inside the container (Docker's default seccomp profile restricts ptrace; unverified for current Docker versions). It sees nothing over the network, and on a remote machine via `TODD_EXEC` the trace has to be shipped back. This is a large amount of machinery for todd.

## Coverage-map test selection: testmon, Jest/Vitest, Ekstazi, STARTS, TIA, Launchable

**How it works.** Record which code (or which files) each test executed. After a change, rerun only the tests that touched changed code.

- **pytest-testmon** runs each test under coverage.py, splits code into blocks, stores block checksums, and reruns a test if any block it executed changed. "The limits and reliability of this method are pretty much the same as limits of coverage.py" ([testmon.org](https://testmon.org/blog/determining-affected-tests/)). Its collector creates one in-process `Coverage` object restricted to the rootdir ([testmon_core.py L487-L525](https://github.com/tarpas/pytest-testmon/blob/dccc58d2ed8edec98096ff1974acb7c07d3e3482/testmon/testmon_core.py#L487-L525)). The key also includes Python version, installed packages and an `environment` string ([L201-L245](https://github.com/tarpas/pytest-testmon/blob/dccc58d2ed8edec98096ff1974acb7c07d3e3482/testmon/testmon_core.py#L201-L245)). I found no subprocess handling, so child processes are invisible (inference from source).
- **Jest** `--onlyChanged` "requires a static dependency graph (ie. no dynamic requires)" ([Jest CLI](https://jestjs.io/docs/cli)). **Vitest** `related` "works with static imports … but not the dynamic ones". Its `experimental.recordDependencies` records runtime dependencies "instead of the static module graph" ([Vitest CLI](https://vitest.dev/guide/cli)). Neither tool sees child processes.
- **Ekstazi** ([Gligoric, Eloussi, Marinov, ISSTA 2015](https://users.ece.utexas.edu/~gligoric/papers/abstracts/GligoricETAL15Ekstazi.txt)) instruments the JVM to record the `.class` files and other files each test touches, plus files it *tried* to open that did not exist. It reruns a test when any checksum changes. The dissertation's safety section says: "Ekstazi is unsafe if tests execute unmanaged code or access network. In other words, Ekstazi does not collect dependencies outside of a JVM process" ([Gligoric PhD thesis, §3.2.4](https://users.ece.utexas.edu/~gligoric/papers/Gligoric15PhD.pdf)). The same section rejects fabricate-style OS tracing as too coarse, because it can't separate tests that share one JVM.
- **STARTS** is *static* class-level selection for Maven ([README](https://github.com/TestingResearchIllinois/starts/blob/a01412c4aae5dd472101fd00cf7aad2fc584f4ed/README.md)), which by design misses reflection and children.
- **Microsoft TIA** builds per-test dependency maps for managed code. It has a "safe fallback": for "commits and scenarios that TIA can't understand, it falls back to running all tests" (for example HTML/CSS changes or unknown file types). It supports only a single-machine topology, offers "run all tests at a configured periodicity", and recommends checking the selection by running the selected tests and then all tests ([TIA docs](https://learn.microsoft.com/en-us/azure/devops/pipelines/test/test-impact-analysis)).
- **Launchable** ranks tests with a model trained on history. "Confidence" is "the probability that the subset will catch a failing session" ([Launchable docs](https://help.launchableinc.com/features/predictive-test-selection/how-launchable-selects-tests/)). It is not sound by design and has no place in a guard.

**Catches / misses.** All of these can miss a test whose behaviour comes from an uninstrumented child process, from non-code files (unless file opens are tracked, as Ekstazi does), from the environment, or from the network. The habits worth copying are Ekstazi's "track files that don't exist yet", TIA's "unknown change → run all" and periodic full runs, and testmon's toolchain and package fingerprint.

## Whole-tree content keys: git write-tree, Nix

**How it works.** Hash *everything* the test could read inside the project. Add the toolchain identity, the command and the environment. Reuse a result only on an exact match.

- **git.** `git write-tree` creates a tree object from the index ([git-write-tree](https://git-scm.com/docs/git-write-tree)). With `GIT_INDEX_FILE` pointing at a scratch index ([git env vars](https://git-scm.com/docs/git#Documentation/git.txt-codeGITINDEXFILEcode)), `git add -A` followed by `git write-tree` hashes the shadow copy, including untracked files, without touching the user's index. Ignored files (build output, `node_modules`) are left out, so they belong in the key separately or must be guaranteed absent.
- **Nix.** Input-addressed store paths are derived from the derivation, meaning all inputs and the builder, rather than from the output ([Nix store paths](https://nix.dev/manual/nix/latest/store/store-path)). A Nix check is reused only for byte-identical inputs. This is the same idea taken to whole toolchains.

**Catches / misses.** It catches every child-process input that lives in the tree, because the edit changes the tree hash: #128 cannot happen. It misses state outside the tree (network, clock, `$HOME`, host files) and toolchain drift, unless the toolchain identity is in the key. With Docker, the image ID from `docker image inspect --format '{{.Id}}'` (structured output) covers that. Reuse is coarse: only a byte-identical tree hits. That still covers todd's repeats, such as `todd result` after an allow, the Stop hook, a re-run of the same mutant, and the real tree versus a shadow copy without an edit. It gives no reuse across *different* mutants.

## Subprocess coverage per language (adapter feasibility)

| Language | Mechanism | Reaches children? | Source |
|---|---|---|---|
| Go | `go build -cover` / `GOFLAGS=-cover`. Binaries write to `GOCOVERDIR` on `os.Exit`/return from main, and data is lost on panic or fatal signal. `go tool covdata` merges and converts. | Yes, if the child inherits `GOCOVERDIR` and was built with `-cover`. `go test -cover` sets its own temp `GOCOVERDIR` "to help with tests that run go build", which is why #118 runs the test binary directly. | [build-cover](https://go.dev/doc/build-cover), [test.go L1602-L1630](https://github.com/golang/go/blob/go1.27.3/src/cmd/go/internal/test/test.go#L1602-L1630), [#60182](https://github.com/golang/go/issues/60182) |
| Python | coverage.py `[run] patch = subprocess`, or `COVERAGE_PROCESS_START` plus a `.pth` hook, then `parallel = True` and `coverage combine`. | Yes, for Python children, including `os.system` and the exec/spawn families. The env var must survive. | [coverage.py subprocess](https://coverage.readthedocs.io/en/latest/subprocess.html) |
| Node | `NODE_V8_COVERAGE=dir` (c8 builds on it). | Yes: it "will automatically propagate to subprocesses" of the `child_process.spawn()` family. | [node cli.md v26.12.1](https://github.com/nodejs/node/blob/v26.12.1/doc/api/cli.md#node_v8_coveragedir) |
| PHP | pcov/Xdebug collect in-process (`\pcov\start/collect`). | No built-in env-driven dump. A child PHP process needs an `auto_prepend_file` shim to start and save coverage (inference, unverified). | [pcov README](https://github.com/krakjoe/pcov/blob/e8b16fae2dbb56e1cfd6f2be6d56c74c4eb1823b/README.md) |

A child written in another language (a shell script, `jq`, a database) is invisible to all of these.

## Comparison

| Approach | Catches child-process inputs? | Can give stale PASS? | Reuse granularity | Needs project changes? | Language-neutral? |
|---|---|---|---|---|---|
| Go test cache (`-trimpath`) | No | **Yes** (#128) | package | no | Go only |
| `-count=1` (status quo) | n/a, nothing reused | No | none | no | yes |
| Bazel / Buck2 / Pants (declared) | Only if declared as data deps | Yes, on an undeclared input | target / test file | yes (BUILD files) | yes |
| Gradle / Nx / Turborepo inputs | Only if declared | Yes, on an undeclared input | task / package | yes (config) | yes |
| Tracing via LD_PRELOAD (fsatrace, Rattle, Shake lint) | Dynamic binaries only, **not Go** | Yes, for Go/static children | command | no | partly |
| Tracing via ptrace/eBPF/Detours (BuildXL) | Yes | Only outside FS (network, clock) | process / pip | no | yes, but heavy, needs privileges |
| Coverage selection (testmon, Ekstazi, TIA) | Only instrumented children | Yes, if a child or non-code input is missed | test / test file | no | per-adapter work |
| #118 coverage index + child coverage | Go/Python/Node children that inherit env | Yes, for uninstrumented children, unless used only to *select* | test file | no | per-adapter work |
| Whole-tree hash (git write-tree, Nix) | Yes, inside the tree | Only from out-of-tree state or toolchain drift | whole run | no | yes |

## Recommendation for todd

1. **Keep `-count=1` as the correctness baseline (#128), and measure before optimising.** Go's key is per-process by design, and upstream has no fix ([#60057](https://github.com/golang/go/issues/60057), [#23799](https://github.com/golang/go/issues/23799)). Re-enabling it per package needs proof that no test of that package reaches module code through a child, and todd has no deterministic source for that proof. The build cache stays shared, so measure the cost of `-count=1` on todd and on one larger repo first.
2. **Never reuse a cached *verdict* without an exact whole-tree key.** For any reused PASS or FAIL (baseline green/red, `todd result`, Stop hook), the key is: `git write-tree` over the shadow copy with a scratch `GIT_INDEX_FILE`, plus the adapter command, the env todd passes, and the toolchain identity (Docker image ID, `go version`). All of these are structured outputs, with no text parsing. This is language-neutral, works through `TODD_EXEC`, and makes #128 impossible. A remote machine only needs the same tree hash and image ID.
3. **Use coverage (#118) only to *select* tests for mutants, never to skip a verdict.** A missed test there yields a survivor, and #118 already refreshes entries and reruns survivors before any deny, so selection errors cost time, not correctness. Ekstazi's and TIA's own soundness caveats ("unsafe … outside a JVM process", "falls back to running all tests") are why selection stays on the self-correcting side.
4. **Make #118's index child-aware per adapter, from coverage profiles.**
   - Go: run the test binary directly with `GOFLAGS=-cover` and `GOCOVERDIR` (the PoC), and read `go tool covdata` output.
   - Python: `patch = subprocess` plus `parallel`.
   - Node: `NODE_V8_COVERAGE`.
   - PHP: a prepend shim, still to be verified.

   Index entries are keyed, as #118 proposes, by content hashes of the test file, the executed files, each executed package's file list, and `go.mod`/`go.sum`/`testdata`/embeds. Add the toolchain identity, and record missing files that were probed, as Ekstazi does. Keep testmon's package and toolchain fingerprint idea. An adapter without child coverage is still correct under rule 3; it just selects less precisely.
5. **Keeping it fresh.**
   - Refresh an entry when its hashes mismatch on use.
   - Rewrite entries after each allowed edit or in the Stop hook (as in #118).
   - Run a periodic or `--full` run that compares selected and full results. This is TIA's recommended validation, and a mismatch is a structured signal to file a `false-block` or `false-allow` issue.
   - Content-addressed entries need no invalidation, only LRU garbage collection. Deleting the cache costs time only.
6. **Reject syscall tracing for now.** LD_PRELOAD tracers miss Go binaries, which is todd's exact case ([rattle README](https://github.com/ndmitchell/rattle/blob/3c935ca004ec8557ad6edb92d42f8bdf5bc78f46/README.md), [BuildXL Sandboxing.md](https://github.com/microsoft/BuildXL/blob/78e115548673330e42978820aeb41bce851f293c/Documentation/Specs/Sandboxing.md)). ptrace or eBPF tracing needs container privileges and remote plumbing that cost more than recommendations 2–4 combined. Revisit only if whole-tree keys turn out to hit too rarely.
