# Judging since the last verified state instead of git HEAD

todd judges every check against git HEAD (Q57). Three costs follow from that:

- every test in a dirty test file runs (Q59);
- every production line changed since HEAD is mutated again at each green check (Q33, Q57, #134);
- the coverage map is refreshed against the tree it was last built from (#145), while affected tests come from the map of HEAD (#194, #259).

The question here: could todd keep state the way a bytecode cache does, and judge only what changed since the **last state it verified**? This note collects how other tools pick that baseline and what they store, then maps each cost to todd. It builds on #136, #115, #207 and #227 and doesn't repeat them.

**Short answer:**

- **No mutation tool keeps a "last verified" baseline.** Each one does one of two things:
  - narrows the scope by a diff against a VCS ref and stores nothing (Infection, Gremlins, mutago, cargo-mutants `--in-diff`, Stryker.NET `--since`, arcmutate `+GIT`, Google);
  - reuses the **previous run's** results, rewritten after every run whatever the outcome, partial runs included (StrykerJS, PIT history, mutmut, cargo-mutants `--iterate`).

  A record written only at green verdicts would be new.
- **The closest prior art is test selection that reruns failures.** testmon, Bazel (`auto`), Gradle and Develocity rerun a failed test or task until it passes, so their effective baseline is the **last passing run**. Ekstazi (by default) and STARTS record state after failing runs too. That is the "last edit" baseline the maintainer already ruled out.
- **Build caches key on content, and use stat only as a shortcut with a racy-file rule.** Go's build cache, Bazel's action cache, ccache (default) and checked-hash `.pyc` all hash contents. Stat is trusted only where a rule handles files changed within the timestamp granularity: git's racy-git smudging, Go's and ccache's 2 s cutoffs, Bazel's `TimestampGranularityMonitor`. Timestamp `.pyc` has an open stale-bytecode bug for same-second edits. For todd, stat buys nothing: its scans run on shadow copies with fresh mtimes, and hashing the whole todd checkout takes 0.33 s against checks that take minutes.
- **The saving is in the mutation scope, and #207/#227 don't touch it.** Last killer first (Q68) changes the order of pass 2, not which mutants are in scope. #227 shrinks coverage refreshes. Only a different baseline removes "every function changed since HEAD, at every green check". The coverage map already has a last-run baseline, so a new baseline gains nothing there. Dirty tests shrink only if a coverage map of the recorded green replaces the HEAD map. At a red → green gate that map is already built.
- **For the over-implemented and refactor gates, a recorded green is as sound as HEAD.** todd never mutates committed lines again either. A line verified at a recorded green has the same exposure as a committed line: a later callee or test change can mask its mutants (mutmut#597's case). The record must be keyed by content, though. The base is the green tree's file hashes, so anything changed since then, by todd or by Bash, is in the diff.
- **For test strength it is not sound today.** A test edit that ends red is allowed with no mutation compare ([transition.go L124-L125](../internal/judge/transition.go#L124-L125)). So a green reached through red was verified for production lines, not for test strength. Q56's per-edit compare chains safely only across green → green steps. A checkpoint `test-weakened` (#281) against a recorded green would miss a weakening made in an earlier red phase. Against HEAD it catches it.
- **Recommendation (I):** narrow #136 to the mutation scope of the over-implemented and refactor gates. Record, at each allow that ends green after the gate ran, the HEAD commit plus the tree's per-file sha256, which `covcache.Scan` already computes. Use it as the base while HEAD is unchanged; otherwise fall back to HEAD. Leave dirty tests, affected tests and every `test-weakened` base on HEAD. Measure first with a replay of an uncommitted multi-cycle sequence, as in [mutation-cache-poc.md](mutation-cache-poc.md).

Sources: tags and commits as linked, read 2026-10-31, from shallow clones; nothing was built or run. todd code is cited at `main` = `0b7cf21`. "(I)" marks inference.

## What todd does today

| Cost | Baseline | Code | What runs again |
|---|---|---|---|
| Dirty tests (Q59) | HEAD, per file | `dirtyTests` lists every test in every test file that `git diff --name-only HEAD` or `git ls-files --others` names ([check.go L173-L184](../internal/check/check.go#L173-L184), [cycle.go L77-L102](../internal/cycle/cycle.go#L77-L102)) | All tests of those files, on every check, before the affected tests ([check.go L345](../internal/check/check.go#L345)) |
| Mutation scope (Q33, Q57, #134) | HEAD, per line | `checkRed` takes "every production file changed since HEAD, not only this one" ([check.go L110-L117](../internal/check/check.go#L110-L117)). `ScopeOf` diffs each against `git show HEAD:file` and keeps the lines of functions whose body changed (#271, [scope.go L35-L86](../internal/cycle/scope.go#L35-L86)) | Every function changed since HEAD is mutated, at each production edit that ends green (gate or refactor check) |
| Coverage map (#145) | the tree of the **last map built**, whatever its result | `coverageMap` scans the shadow copy (`Scan`: sha256 of every file, `Shape` of every production file, [covcache.go L41-L72](../internal/covcache/covcache.go#L41-L72)). `Stale` reruns only the units that ran a changed body ([covcache.go L162-L187](../internal/covcache/covcache.go#L162-L187), [check.go L264-L305](../internal/check/check.go#L264-L305)) | Only stale units. This is already a last-run baseline, as in testmon |
| Affected tests (ADR 0007, Q66) | the map of HEAD (`head-map.json`) | `affectedUnits` compares the shadow copy with the HEAD map ([check.go L385-L398](../internal/check/check.go#L385-L398)). The HEAD map is saved whenever todd finds a clean tree ([check.go L411-L432](../internal/check/check.go#L411-L432), #259) | Tests that ran a function changed since HEAD, plus the fallback where the map can't answer |
| Last killer (Q68) | none: a hint, keyed by mutant ID | `killers.json`, read and merged in every pass 2 ([check.go L199-L249](../internal/check/check.go#L199-L249)) | Nothing is skipped; only the order changes |
| Test refactor (Q56) | the tree right before the edit | `checkRefactor` compares the mutants detected before and after **one** edit ([check.go L516-L616](../internal/check/check.go#L516-L616)) | Only the functions the edited file's tests ran (`covered`) |

Two facts matter below:

- **Each green check mutates the whole cycle since HEAD.** The code comment says why: "the others may have changed while the tests stayed red (#134)" ([check.go L110-L111](../internal/check/check.go#L110-L111)). This is the cost the maintainer saw. Since #271 a doc comment adds nothing to the scope itself, but every earlier uncommitted function is mutated again, and every test of a dirty test file runs.
- **A test edit that ends red is allowed with no mutation compare.** `testEdit` returns `Allowed("red")` for any red result, whatever else the edit did ([transition.go L120-L138](../internal/judge/transition.go#L120-L138)). Only green → green test edits get the relative compare (Q56). Q67's "every test reaching the changed test code must fail" is #223, still open.

**Measured here** (workstation, warm page cache, rough): the todd checkout has 16,371 files and 234 MB outside `.git`, most of it in `poc/`. Hashing every file with `sha256sum` takes 0.33 s; `stat` on every file takes 0.07 s. A full copy takes about 1 s. Hashing is not where the minutes go; test and mutation runs are. I measured on the host, not on the guard host where the guard runs (memory `guard-runs-on-mac`).

## What the existing issues already settle

- **#136** (open, needs-triage) is this idea for the over-implemented gate: record the tree at each green verdict and diff against it instead of HEAD.
  - Decided 2026-10-21 (grilling for #134, Q3 = a): **keep HEAD for now**.
  - Left open in the issue: where to store the record, a missing or stale record (fall back to HEAD), changes made outside todd (#10), and the relation to the coverage cache.
  - A second use (skip the before run of a test refactor, #185) was dropped on 2026-10-25, because ADR 0007 made that run cheap.
  - A third reason came from #222: a wrong red test found after the production work is done has no guarded way out. With a recorded last green, a red → green test edit could run the gate against that point.
- **#115** (open, needs-triage): remember every tree hash todd saw green, use the newest as the baseline, and fall back to HEAD. Its acceptance criteria:
  - the agent can't read or write the record;
  - concurrent sessions don't overwrite each other;
  - a red commit is never the baseline.
- **#207 / Q68** (slice 1 built in #233, #234): **last killer first, no reuse.**
  - On 8 real commits, last killer first cut pass-2 unit runs from 1517 to 408 (-73 %).
  - The best reuse rule cut them only to 1095 (-28 %). It needed three staleness rules to stay right: coverage of the mutated run, `go list -deps -test` importers, and children only through `GOCOVERDIR`.
  - Every tool's reuse rule let bugs through in the fixture (12-16 wrong of 311) ([mutation-cache-poc.md](mutation-cache-poc.md)).
  - The tools' reuse rules are in [mutation-result-cache.md](mutation-result-cache.md); their failure cases are in [mutation-cache-scenarios.md](mutation-cache-scenarios.md).
- **#227** (open): a test-file edit should make only its changed tests stale in `covcache.Stale`, not the whole package. In the replay: 1095 unit runs with it, 1302 without.
- **Closed and related open issues:**
  - #271 (closed): comments and formatting count as unchanged in the mutation scope.
  - #259 (closed): the HEAD map is saved on any clean tree.
  - #214 (open): coverage blocks relative to their function.
- **#92, #111** (open): cache a whole mutation run by an exact tree hash. They hit only an exact repeat.
- **#276 / #279 / #281** (open): `todd check-tree <base> [<tree-ish>]` judges a tree against **any** base tree, with every rule that two trees can decide. A recorded last green would then be just another `<base>`.
- **#117 / #10** (open): code written through Bash is not judged per edit.

**What they leave open, and what this note answers:**

1. Which of the three costs a last-verified baseline saves, compared with what #207 and #227 already save.
2. Soundness: what can make a line verified at an earlier green unverified later? Candidates: test changes, red-phase changes, dependency changes, weakening in small steps.
3. The record's key and storage: content hash or stat info, in the light of the bytecode-cache prior art.

## 1. Mutation tools: what they diff against, and when they write state

The reuse rules are in [mutation-result-cache.md](mutation-result-cache.md). This table covers only the baseline.

| Tool | Baseline | State written when | Granularity | A test-only change | Caveat (verbatim) |
|---|---|---|---|---|---|
| StrykerJS v10.1.1 `--incremental` | the previous run's full report, `reports/stryker-incremental.json` ([incremental.md L22-L29](https://github.com/stryker-mutator/stryker-js/blob/v10.1.1/docs/incremental.md#L22-L29)) | after every mutation phase, **before** the threshold check ([mutation-test-report-helper.ts L181-L203](https://github.com/stryker-mutator/stryker-js/blob/v10.1.1/packages/core/src/reporters/mutation-test-report-helper.ts#L181-L203)). Partial results on interrupt ([incremental.md L47-L53](https://github.com/stryker-mutator/stryker-js/blob/v10.1.1/docs/incremental.md#L47-L53)) | mutant span, test span | seen, per test | "Stryker will not detect any changes you've made in files other than mutated files and test files." |
| Stryker.NET 4.14.0 `--since` | **tip** of the target ref (default `master`, matched by substring) against the working tree ([GitInfoProvider.cs L79-L130](https://github.com/stryker-mutator/stryker-net/blob/stryker%404.14.0/src/Stryker.Core/Stryker.Core/Baseline/Providers/GitInfoProvider.cs#L79-L130), [GitDiffProvider.cs L55](https://github.com/stryker-mutator/stryker-net/blob/stryker%404.14.0/src/Stryker.Core/Stryker.Core/DiffProviders/GitDiffProvider.cs#L55)) | no state | file | a test `.cs` reruns the mutants its tests cover; a non-`.cs` file reruns all ([SinceMutantFilter.cs L57-L83](https://github.com/stryker-mutator/stryker-net/blob/stryker%404.14.0/src/Stryker.Core/Stryker.Core/MutantFilters/SinceMutantFilter.cs#L57-L83)) | "Results can contain false positives and false negatives." ([configuration.md L515-L517](https://github.com/stryker-mutator/stryker-net/blob/stryker%404.14.0/docs/configuration.md#L515-L517)) |
| Stryker.NET `--with-baseline` | a stored report under `baseline/<branch>` ([GitInfoProvider.cs L35-L55](https://github.com/stryker-mutator/stryker-net/blob/stryker%404.14.0/src/Stryker.Core/Stryker.Core/Baseline/Providers/GitInfoProvider.cs#L35-L55)), but invalidation still diffs against the **target ref**, not that run | after a completed run, scores not checked ([BaselineReporter.cs L25-L32](https://github.com/stryker-mutator/stryker-net/blob/stryker%404.14.0/src/Stryker.Core/Stryker.Core/Reporters/BaselineReporter.cs#L25-L32)) | file | as `--since` | as above |
| PIT 1.22.1 history | whatever file `historyInputLocation` names; `withHistory` uses one tmpdir file for input and output ([MojoToReportOptionsConverter.java L396-L430](https://github.com/hcoles/pitest/blob/1.22.1/pitest-maven/src/main/java/org/pitest/maven/MojoToReportOptionsConverter.java#L396-L430)) | every run, streamed per result ([ObjectOutputStreamHistory.java L62-L118](https://github.com/hcoles/pitest/blob/1.22.1/pitest-entry/src/main/java/org/pitest/mutationtest/incremental/ObjectOutputStreamHistory.java#L62-L118)) | class bytecode | test-class hash | "it is currently **unproven**" |
| arcmutate `+GIT` (unversioned docs) | `from` (default `HEAD`) to `to` (default: local changes) ([git-integration](https://docs.arcmutate.com/docs/git-integration.html)) | none; history is separate | line or class | ignored in `+git`; `+git_test` / `+git_mixed` "intended for local use" | "The git range is used purely to select which classes to mutate" |
| Infection 0.35.8 `--git-diff-*` | `git merge-base <base> HEAD`, default base `origin/HEAD`, else `origin/master` ([CommandLineGit.php L82-L85, L138-L162](https://github.com/infection/infection/blob/0.35.8/src/Git/CommandLineGit.php#L138-L162)), against the working tree | none | changed lines in source dirs | none run; reported as success (I, [RunCommand.php L398-L403](https://github.com/infection/infection/blob/0.35.8/src/Command/RunCommand.php#L398-L403)) | no soundness statement found |
| cargo-mutants v27.1.0 `--in-diff` | a diff file the user supplies; the example uses `origin/<base>..` ([in-diff.yml L32](https://github.com/sourcefrog/cargo-mutants/blob/v27.1.0/examples/workflows/in-diff.yml#L32)) | none | mutant span against added lines, `.rs` only | none run | "a diff that only deletes or changes test code won't cause any mutants to run, even though it may have a very material effect on test coverage" ([in-diff.md L18-L22](https://github.com/sourcefrog/cargo-mutants/blob/v27.1.0/book/src/in-diff.md#L18-L22)) |
| cargo-mutants `--iterate` | the previous `mutants.out/` ([main.rs L578-L588](https://github.com/sourcefrog/cargo-mutants/blob/v27.1.0/src/main.rs#L578-L588)) | appended per outcome during every run ([output.rs L209-L224](https://github.com/sourcefrog/cargo-mutants/blob/v27.1.0/src/output.rs#L209-L224)) | file, line, column, description | not checked | "`--iterate` is a heuristic … run again without `--iterate`" |
| mutmut 3.8.0 | `mutants/*.meta` from the last run, per function hash; non-Python files: the HEAD commit of the last **full** run ([stats.py L110-L133](https://github.com/boxed/mutmut/blob/3.8.0/src/mutmut/stats.py#L110-L133)) | after every mutant ([`__main__.py` L905-L920](https://github.com/boxed/mutmut/blob/3.8.0/src/mutmut/__main__.py#L905-L920)) | function AST hash | not checked | "you would get cached results that no longer reflect reality" |
| Gremlins v0.6.0 `--diff` | `git diff --merge-base <ref>` ([parse.go L25-L46](https://github.com/go-gremlins/gremlins/blob/v0.6.0/internal/diff/parse.go#L25-L46)) | none | added lines; **an empty diff means everything** ([diff.go L53-L69](https://github.com/go-gremlins/gremlins/blob/v0.6.0/internal/diff/diff.go#L53-L69)) | all skipped (I) | none found |
| mutago v2.10.39 `--git-diff-lines` | merge-base of `--git-diff-base` (default `origin/HEAD`, else `master`) ([gitdiff.go L22-L47](https://github.com/quality-gates/mutago/blob/v2.10.39/internal/gitdiff/gitdiff.go#L22-L47)) | none. A separate known-survivors file is written only on `--update-baseline` ([baseline.go L1-L8](https://github.com/quality-gates/mutago/blob/v2.10.39/internal/baseline/baseline.go#L1-L8)) | changed lines | not mutated (I) | — |
| Google ([Petrović et al., arXiv 2102.11378](https://arxiv.org/abs/2102.11378)) | the changelist against its base, rerun on each snapshot (§2.2, §3.2.4) | no reuse described | covered changed lines | — | — |

**Research:**

- **Cachia et al. 2013** ("Towards incremental mutation testing", ENTCS 294) take "sections of code which have changed since the last mutation run" ([abstract](https://www.um.edu.mt/library/oar/handle/123456789/30668)). That is a last-run baseline. The full text is restricted; I did not read it.
- **Ojdanić et al.** ([arXiv 2112.14566](https://arxiv.org/abs/2112.14566)) find that "commit-relevant mutants are located mainly outside of program commit change (81%)". A changed-lines scope is already a narrowing, whatever the base. Moving the base later narrows it further.
- **Ma et al., ICSME 2020** (commit-aware mutation testing) needs the tests of both the pre- and post-commit versions. I know this only through Ojdanić; I did not read the PDF.

**What this says for todd:**

- **No tool records a "last good" state.** Every stateful tool overwrites its state after each run, failed thresholds and partial runs included. Its state answers "what did the last run see", not "what did I verify".
- **Only mutmut ties anything to a commit,** and only for non-Python files: the HEAD commit of the last full run.
- **The diff-based tools ignore test-only changes.** Under a diff filter, a test-only change runs no mutants (cargo-mutants says so; Infection and Gremlins behave that way by code). todd's Q56 compare covers that case for green → green edits.

## 2. Build and bytecode caches: what they key on, and when stat is trusted

| System | Key | Stat trusted? | Content hashed? | Documented failure mode | Verify mode |
|---|---|---|---|---|---|
| CPython `.pyc`, timestamp mode (the default) | magic + `int(st_mtime)` + size ([_bootstrap_external.py L457-L482, L522-L529](https://github.com/python/cpython/blob/v3.14.10/Lib/importlib/_bootstrap_external.py#L457-L482)) | yes, alone, whole seconds | no | same-second, same-size edit gives stale bytecode: [gh-75953](https://github.com/python/cpython/issues/75953), open | `compileall -f` |
| CPython `.pyc`, checked / unchecked hash (PEP 552) | 64-bit SipHash of the source ([PEP 552 L73-L81](https://github.com/python/peps/blob/e931180fc33ecad5a82e68ee86928f486c9ec3bb/peps/pep-0552.rst?plain=1#L73-L81)) | no | checked: on every import; unchecked: never | unchecked expects "some external system … is responsible for keeping pycs up to date" ([L90-L97](https://github.com/python/peps/blob/e931180fc33ecad5a82e68ee86928f486c9ec3bb/peps/pep-0552.rst?plain=1#L90-L97)) | `--check-hash-based-pycs always` |
| Go build cache (go1.27.3) | action ID: SHA-256 over flags, deps' content IDs and every input file's SHA-256 ([buildid.go L26-L66](https://github.com/golang/go/blob/go1.27.3/src/cmd/go/internal/work/buildid.go#L26-L66), [hash.go L145-L183](https://github.com/golang/go/blob/go1.27.3/src/cmd/go/internal/cache/hash.go#L145-L183)) | no, for sources: "Modification times are no longer consulted" ([Go 1.10](https://go.dev/doc/go1.10#build)) | yes | cgo C libraries not detected ([helpdoc.go L894-L901](https://github.com/golang/go/blob/go1.27.3/src/cmd/go/internal/help/helpdoc.go#L894-L901)) | `GODEBUG=gocacheverify=1` |
| Go test cache | test binary + args, then size/mode/mtime of files the test opened ([test.go L2094-L2131](https://github.com/golang/go/blob/go1.27.3/src/cmd/go/internal/test/test.go#L2094-L2131)) | yes, but refuses files younger than `modTimeCutoff = 2 * time.Second` ([L2090-L2092](https://github.com/golang/go/blob/go1.27.3/src/cmd/go/internal/test/test.go#L2090-L2092)) | no | "a new write might not change the mtime due to file system mtime precision" (same lines) | `-count=1`, `gocachetest=1` |
| ccache v4.14.2 | BLAKE3. Direct mode: a manifest of include files and their content hashes ([manual L1787-L1810](https://github.com/ccache/ccache/blob/v4.14.2/doc/manual.adoc?plain=1#L1787-L1810)) | only with `sloppiness=file_stat_matches` ("May miss content changes with identical timestamps"). The inode cache keys on dev, inode, mtime, ctime and size, with `min_age` 2 s ([inodecache.hpp L55-L75](https://github.com/ccache/ccache/blob/v4.14.2/src/ccache/inodecache.hpp#L55-L75)) | yes, by default | the same-timestamp rewrite race; files newer than invocation + 100 ms are not stored ([ccache.cpp L1218-L1262](https://github.com/ccache/ccache/blob/v4.14.2/src/ccache/ccache.cpp#L1218-L1262)) | `recache` (no compare) |
| Bazel 9.3.1 | action key + SHA-256 input digests ([codebase.md L1025-L1043](https://github.com/bazelbuild/bazel/blob/9.3.1/site/en/contribute/codebase.md?plain=1#L1025-L1043)) | change detection by size, ctime, mtime and inode, because "'mv' preserves mtime" ([FileContentsProxy.java L21-L51](https://github.com/bazelbuild/bazel/blob/9.3.1/src/main/java/com/google/devtools/build/lib/actions/FileContentsProxy.java#L21-L51)). Digest memo flag: "Setting this to 0 ensures correctness because not all file changes can be noted from file metadata" ([ExecutionOptions.java L406-L417](https://github.com/bazelbuild/bazel/blob/9.3.1/src/main/java/com/google/devtools/build/lib/exec/ExecutionOptions.java#L406-L417)) | yes, for the action cache | timestamp granularity, so Bazel waits for the clock to tick; NFS clock skew; FAT's 2 s ([TimestampGranularityMonitor.java L25-L74](https://github.com/bazelbuild/bazel/blob/9.3.1/src/main/java/com/google/devtools/build/lib/util/io/TimestampGranularityMonitor.java#L25-L74)) | `--check_up_to_date` |
| git index v2.56.0 | stat data + object SHA per entry ([gitformat-index L66-L106](https://github.com/git/git/blob/v2.56.0/Documentation/gitformat-index.adoc?plain=1#L66-L106)) | yes: whole-second mtime and ctime, inode, size; ns and dev off by default | only for "racily clean" entries | racy git: "Git can incorrectly think files in the working tree are unmodified". Fix: an entry with mtime ≥ the index's mtime is compared by content, and smudged on write ([racy-git.adoc L56-L124](https://github.com/git/git/blob/v2.56.0/Documentation/technical/racy-git.adoc?plain=1#L56-L124)) | `update-index --really-refresh` |

**What this says for todd:**

- **Where a wrong hit costs correctness, the key is content.** Go's build cache, Bazel's action cache, ccache's default and checked-hash `.pyc` all hash contents.
- **Stat is a shortcut to skip hashing.** Every careful user of it adds a rule for files written within the timestamp granularity: git smudges, Go and ccache use 2 s cutoffs, Bazel waits for the clock to tick. They also key on ctime and inode, not mtime alone (Bazel: "'mv' preserves mtime").
- **todd's record is the "checked hash" case, not the "unchecked" one.** PEP 552 allows unchecked hashes only when "some external system" keeps the cache fresh. todd is that system only for edits it sees, not for Bash writes (#117), git checkouts or a human's editor. So the record must be re-checked against current content at every check. `covcache.Scan` already does that.
- **Stat would buy little in todd** (I):
  - The scans run on shadow copies, whose files `shadowCopy` writes fresh, so no mtime or inode carries over ([shadow.go](../internal/check/shadow.go)).
  - A stat cache would need a scan of the real root with the edit overlaid.
  - It would save about 0.25 s per scan on this checkout (measured above), against minutes of runs.
  - Keep sha256.

## 3. Test selection: VCS ref or last run

| Tool | Baseline | Stored per test | Failing tests rerun? | Limits (verbatim) |
|---|---|---|---|---|
| pytest-testmon v2.2.0 | each test's **own** last run, per environment ([db.py L252-L297](https://github.com/tarpas/pytest-testmon/blob/v2.2.0/testmon/db.py#L252-L297)) | CRC32 of the AST blocks the test ran, plus the file's git-blob SHA1 ([process_code.py L291-L306](https://github.com/tarpas/pytest-testmon/blob/v2.2.0/testmon/process_code.py#L291-L306)). `mtime` is stored but unused | **yes**: "Testmon always re-executes tests which failed last time" ([testmon.org](https://testmon.org/), [pytest_testmon.py L515-L529](https://github.com/tarpas/pytest-testmon/blob/v2.2.0/testmon/pytest_testmon.py#L515-L529)) | "pretty much the same as limits of coverage.py" ([blog](https://testmon.org/blog/determining-affected-tests/)) |
| Jest v30.5.2 `-o`, `--changedSince`, `--watch` | **VCS**: uncommitted changes against HEAD, plus `X...HEAD` ([git.ts L25-L95](https://github.com/jestjs/jest/blob/v30.5.2/packages/jest-changed-files/src/git.ts#L25-L95)). `--watch` recomputes the set from git each run | nothing for selection | no; failures are only sorted first | "requires a static dependency graph (ie. no dynamic requires)" ([CLI](https://jestjs.io/docs/cli)) |
| Vitest v5.0.5 `--changed` | VCS diff. With `recordDependencies`, the modules each file loaded in its last run, outcome not checked ([dependencies.ts L38-L54, L110-L142](https://github.com/vitest-dev/vitest/blob/v5.0.5/packages/vitest/src/node/cache/dependencies.ts#L38-L54)) | module list per test file | no | "A test file without a record always runs." |
| Bazel 9.3.1 `--cache_test_results=auto` | the last run's action-cache entry | test action key + input digests | **yes**: "Execute unconditionally if the previous test result was a failure, as otherwise we can get stuck forever in the event of a flaky failure" ([TestRunnerAction.java L576-L600](https://github.com/bazelbuild/bazel/blob/9.3.1/src/main/java/com/google/devtools/build/lib/analysis/test/TestRunnerAction.java#L576-L600)) | — |
| Gradle v9.8.2 Test task | the last execution's input fingerprints ([incremental build](https://docs.gradle.org/current/userguide/incremental_build.html)) | whole task, not per test | **yes**: "Task has failed previously." ([PreviousSuccessChanges.java L19-L35](https://github.com/gradle/gradle/blob/v9.8.2/platforms/core-execution/execution/src/main/java/org/gradle/internal/execution/history/changes/PreviousSuccessChanges.java#L19-L35)) | task granularity |
| Develocity PTS | Build Scan history (ML) | server side | **yes**: "always be chosen if they're … recently failed" ([guide](https://docs.develocity.ai/2026.3/guides/predictive-test-selection/)) | "trades testing comprehensiveness for faster feedback" |
| Ekstazi @b6ee1f2 | the last run, `.ekstazi` | (file, hash) per test class, **saved for failing tests too** ([Ekstazi.java L144-L159](https://github.com/gliga/ekstazi/blob/b6ee1f2bed42c6bb343e74759078dbd6458f4f5a/org.ekstazi.core/src/main/java/org/ekstazi/Ekstazi.java#L144-L159)) | **no** by default: only with `forcefailing`, default false ([L108-L115](https://github.com/gliga/ekstazi/blob/b6ee1f2bed42c6bb343e74759078dbd6458f4f5a/org.ekstazi.core/src/main/java/org/ekstazi/Ekstazi.java#L108-L115)) | "unsafe if tests execute unmanaged code" (see [test-result-cache.md](test-result-cache.md)) |
| STARTS 1.4 | the last `starts:run`, written **before** the tests run ([RunMojo.java L96-L123](https://github.com/TestingResearchIllinois/starts/blob/starts-1.4/starts-plugin/src/main/java/edu/illinois/starts/jdeps/RunMojo.java#L36-L123)) | class checksums of each test's static graph | no (I: checksums are written before outcomes are known) | static analysis |

**What this says for todd:**

- **Two families.**
  - *Last passing run*: testmon, Bazel `auto`, Gradle, Develocity. A failed result is not established, so it reruns until it passes. Bazel's comment gives the reason: otherwise a flaky failure gets "stuck forever".
  - *Last run, whatever the result*: Ekstazi by default, STARTS. A failing test whose dependencies don't change is skipped next time.

  The first family is the one todd's "last verified green" idea belongs to.
- **testmon's baseline is per test, not per tree.** Deselected tests keep their older rows, so the store mixes each test's own last run. That is sound for selection, because each row describes what that test ran. A verdict about a cycle needs one consistent tree instead (I).
- **Jest and Vitest have no record at all.** `--watch` recomputes "changed since HEAD" on every run, as todd does today. The VCS ref is the only baseline they know. Outdated for Vitest since v5.1.0 (checked 2026-12-22): the experimental `--since-last-run` selects against each test file's own last run and reruns a failed file "until it passes" ([cli.md L277-L295](https://github.com/vitest-dev/vitest/blob/v5.1.2/docs/guide/cli.md#L277-L295)); see [incremental-test-selection-prior-art.md](incremental-test-selection-prior-art.md).

## 4. Mapping to todd

### 4.1 Mutation scope: the big saving, and as sound as HEAD

**What changes.** `ScopeOf` and `ChangedProduction` would diff against the recorded green tree instead of `git show HEAD:file`. That is the glossary's own definition: a cycle's "changes are everything changed since that last green" ([CONTEXT.md](../CONTEXT.md)); HEAD only stands in for it (Q57).

**The maintainer's case.** A doc-comment edit on a green tree after earlier allowed cycles. The base is the tree right before the edit, the diff is a comment, and #271 already leaves nothing to mutate. Mutation drops to zero. Today the check mutates every function changed since HEAD (I, from [check.go L110-L117](../internal/check/check.go#L110-L117)).

**What #207 and #227 save here: nothing in scope.** Last killer first makes each in-scope mutant cheaper; it doesn't drop mutants from the scope. #227 is about coverage refresh. The savings stack: a smaller scope, and each remaining mutant cheaper.

**Soundness for over-implemented and refactor (Q33, Q57).** A line verified at a recorded green T1 is in the same position as a committed line:

- todd never mutates committed lines again. A later change can mask their mutants, and HEAD accepts that today. Example: a callee normalises the value, so the old branch's mutant becomes equivalent. This is mutmut#597's case ([mutation-cache-scenarios.md](mutation-cache-scenarios.md)).
- The record adds no new kind of staleness. It only moves verified-but-uncommitted lines into the same class as committed ones (I).
- The record must say "verified", not "seen". Write it only after a verdict whose gate covered **every** production change since the previous base. That holds for:
  - allows from `checkRed` that end green: the gate or the refactor check, over the scope since the base;
  - a clean tree: the base is HEAD.
- After a green → green **test** refactor, write it only if the production files' hashes equal the base's. Otherwise a Bash write to production made while green would be laundered into the base by a test edit (I).
- Changes made outside todd (#10, #117) stay in the diff, because the base is the recorded **content**, not "the last edit todd saw".

**What a test change does to stored kills.** The record stores no kills, only a tree. So no kill goes stale. What can happen is the HEAD case again: a later test edit makes an earlier line's mutants survive. That is a **test-strength** question, next.

### 4.2 Test strength: weakening in small steps

- **Q56 compares one edit: detected before ⊆ detected after.** Over a chain of green → green test edits on the same production code that relation is transitive, so small steps can't add up to a loss (I). This holds within each step's scope: the edited file's package, and the functions its tests ran (`covered`, [check.go L653-L715](../internal/check/check.go#L653-L715)). Cross-package detection is #74. Neither depends on the baseline.
- **The chain breaks in red phases.** A test edit that ends red is allowed with no compare ([transition.go L124-L125](../internal/judge/transition.go#L124-L125)). Example: one edit adds a failing assertion to a passing test and deletes another assertion from it. The red → green gate then mutates only the changed production lines, so a mutant on unchanged lines that only the deleted assertion detected is lost unseen. This holds today, with HEAD as the base too (I).
- **A checkpoint `test-weakened` (#281) catches it, but only against a base before the red phase.**
  - Against HEAD: caught.
  - Against a recorded green: caught only if the weakening came after the record. A weakening inside an earlier red phase that ended at the record is never compared, because the gate at that green checked production lines, not test strength.
  - So the record vouches for "no over-implemented or untested production line since the base". It doesn't vouch for "no lost detection". Keep `test-weakened` bases at HEAD, or record test strength separately, once red-phase test edits get a compare (#223 is a step toward it).

### 4.3 Dirty tests: saves only with a map of the recorded green

- **What changes.** Dirty tests would be those in test files changed since the record, not since HEAD. In cycle 2 and later, cycle 1's test files are no longer dirty.
- **What it needs.** The HEAD map doesn't know tests added since HEAD. A test that is no longer dirty is then selected by nothing (I, from [check.go L385-L398](../internal/check/check.go#L385-L398)). So `head-map.json` must become the map of the recorded green.
- **Cheap at a red → green gate.** The gate already builds the coverage map of the new green tree ([check.go L120](../internal/check/check.go#L120), saved at [L303](../internal/check/check.go#L303)), so it could be saved as the base map at no extra cost.
- **Not free on a refactor allow.** A test refactor does not always build the map.
- **Soundness.** The same as the HEAD map today. Selection errors cost CI reds, not a wrong gate (ADR 0007). A missed dirty test can also hide a `breaks-passing-test` (Q67) for a test that was green at the record and isn't selected by the base map's coverage. That is the same gap as a committed test today (I).
- **Compared with #227.** #227 makes a test-file edit stale only for its changed tests in the coverage map. Q59 deliberately runs whole dirty files, so a changed helper's callers run. A last-green base and #227 are independent.

### 4.4 Coverage map: no gain

`coverage-map.json` is already incremental against the last map built, whatever the result ([check.go L264-L305](../internal/check/check.go#L264-L305)). That is the testmon model. It is sound because the map is a fact about a tree ("what each unit ran"), not a verdict. #227 and #214 are the levers here. Hashing is sub-second (§ "What todd does today").

### 4.5 Storage and key

Three options; recommendation (I): (c).

| Option | Key | Notes |
|---|---|---|
| (a) git objects: `git write-tree` with a scratch `GIT_INDEX_FILE` plus a private ref | git tree SHA | Exact and cheap to diff. It writes objects and a ref into the user's `.git`, which #136 already declined ("temp dir, not `.git/todd/`"). ADR 0005 keeps git on the host, so this would be possible |
| (b) a full copy of the green tree in the cache dir | path | Simple and large: 234 MB per record on this checkout |
| (c) `covcache.Tree` of the green tree (sha256 per file, already computed by `Scan`) + the content of the files that differ from HEAD + the HEAD commit | sha256 per file, plus the commit | Small. Line diffs need the base content only for files that differ from HEAD; all others **are** HEAD. Fits next to `coverage-map.json` and `killers.json` in the user cache dir, written by atomic rename (`covcache.save`) |

**Validity (I):**

- Use the record only while `git rev-parse HEAD` equals the recorded commit. A commit, checkout, rebase or reset falls back to HEAD, as today. A red commit then behaves as it does today (#115's concern), no worse.
- The record lives per project root (the cache dir is keyed by root). Worktrees get their own record. Two sessions on one root share one tree anyway; last writer wins, and both write only verified trees.
- If the current file hashes show a file at neither its record nor its HEAD content, that is ordinary change since the base. It is in the diff and gets judged.

**Tampering (#115: "the agent cannot read or write the record").** The agent can write the user cache dir through Bash, as it can `coverage-map.json` today. A forged record shrinks the scope and so fails open. But the agent can already shrink the scope the same way with `git commit` mid-cycle, because HEAD is the base. The record adds no new kind of bypass, only a less visible one (I). Signing doesn't help against a process running as the same user. Q20's write protection (`todd.yaml`) is the place to decide this.

## 5. Options

**A. Keep HEAD; stack #207, #227, #185 and checkpoints.**
- No new state, no new soundness question.
- The observed cost stays: every green check re-mutates all uncommitted cycles. A process workaround: commit at each green, which makes HEAD the last green. That costs the agent nothing in code, but it is outside todd's control, and red commits are #115's concern.

**B. Last-green record for the mutation scope only (narrowed #136).**
- Record as in §4.5 (c) at allows that end green after the gate. `ScopeOf`/`ChangedProduction` diff against it while HEAD is unchanged; otherwise HEAD.
- Dirty tests, affected tests and `test-weakened` stay on HEAD.
- Saves the largest repeated cost. Sound to the same degree as HEAD for the production gates (§4.1).
- One new file, one new fallback. #136's #222 use (gate a red → green test edit against the last green) comes with it.

**C. B plus a map of the recorded green (dirty and affected tests since the record).**
- Also saves re-running earlier cycles' test files.
- Needs the base map at every record: free at red → green, a coverage run at refactor allows.
- More state to keep consistent. The gain is unmeasured.

**D. Per-file or per-mutant verified state (bytecode style).**
- Per-file hashes written only at green collapse to B, because they are the tree record split up.
- Per-file hashes written per edit are the "last edit" baseline: unsound (§4.1, Ekstazi's default).
- Per-mutant reuse is what Q68 measured and rejected (-28 % at best, three staleness rules).

## Recommendation (I)

**B.** It is the only option that removes the "every function since HEAD at every green check" cost, and #207/#227 don't touch that cost. For the over-implemented and refactor gates it is as sound as HEAD, provided the record is content-keyed, written only after a gate that covered everything since the previous base, and dropped when HEAD moves. Keep every test-strength base (Q56 checkpoints, #281) on HEAD until red-phase test edits get a mutation compare.

**Before building it:**

1. **Measure.** Replay a sequence of uncommitted cycles, as `poc/207-mutation-cache` did, and compare mutants in scope and wall time with HEAD vs the record as base.
2. **Pin the red-phase weakening gap in the corpus.** One test edit, red → red, adds a failing assertion and deletes another; then a production edit makes it green. Expected: allowed today. That makes the gap visible whichever base is chosen.

## Open questions

1. Should a refactor allow (green → green test edit) write a record when production is unchanged since the base? It needs no map, only the hash compare in §4.1.
2. Does the record need its own write protection (Q20), or is "no worse than `git commit`" enough?
3. Option C's gain: how much of a typical check is dirty tests from earlier cycles? #75 (metrics) would answer it.
4. Unverified here:
   - Infection's line filter under `--git-diff-filter` (it looks line-level by code, which contradicts its docs);
   - Ma et al. and Cachia et al., full texts not read;
   - the go-mutesting jonbaldie fork's diff mode.
