# File reads before the tests start: how to get them into Go's test log (#2054)

Question (2026-12-27, #2054): Go's test log starts at `m.Run`. It misses the files that a package reads in `init`, in a package variable or in `TestMain`, and a folder change there. todd wants to close this gap. Which way: **A**, replace `internal/testlog/log.go` through the build overlay; **B**, a static check that marks such packages, which then rerun whole; or something else?

Builds on [test-result-cache.md](test-result-cache.md), [process-tree-file-tracing.md](process-tree-file-tracing.md), [go-reachability-tools.md](go-reachability-tools.md) and [incremental-test-selection-prior-art.md](incremental-test-selection-prior-art.md); not repeated here.

How claims are marked:
- **[S]** read in the source or issue that the link names. Go links are pinned to go1.27.3 unless they say otherwise.
- **[P]** measured by the first proof of concept of #2054.
- **[M]** measured for this note: Docker, `golang:1.27-bookworm` (Go 1.27.4), no network, small fixtures, one run each. See "Runs for this note".
- **[I]** inferred, not shown by a run.

## Short answer

**Take A, in the form that replaces only `log.go` and writes its own file (v2). Change three things in it first.** Keep "the package runs whole" as the answer whenever A cannot be sure.

- **Overlaying the standard library is supported.** The maintainer of the flag: "yes `-overlay` works for the standard library. That shouldn't change." ([golang/go#71783](https://github.com/golang/go/issues/71783), 2025-02-18) [S]
- **The file we replace hardly moves.** `log.go` changed twice since 2017. It is byte-identical in 1.24.13, 1.25.0, 1.26.11, 1.27.3, 1.27.5, 1.28rc1 and master. [S]
- **The late start is a known defect, not a design goal.** It is open since 2018, in the backlog, with no change under review. So waiting for Go is no plan. [S]
- **B is too coarse as a gate.** With a call graph that follows interfaces, 25 of 43 packages of this repo are flagged. With one that doesn't, a read behind an interface is missed. [M]

**What must change in v2 before it is used:**

1. **It can lose reads without a sign, and write into a test's own file.** v2 keeps one file descriptor open. A test that closes descriptors it doesn't know breaks it: the reads were gone, and the log line landed in the file the test opened next. [M] Fix: open, append and close for each line, and panic if that fails. It then logged correctly. Cost: 100,000 opens took 0.96 to 1.04 s, against 0.63 to 0.65 s with v2 and 0.49 to 0.52 s with Go's own file. [M]
2. **It fails open when the log file can't be created.** v2 then logs nothing. If another process of the same unit did write a file, nobody notices. [S: POC code] [I] Fix: end the process.
3. **It should check what it replaces.** Compare the toolchain's `log.go` with the known content hash (`116a7674…`, git blob `d8b9dcf`). Another hash: no overlay, and packages run whole on a changed data file. This is a deterministic version gate. [I]

**The best alternative we had missed is `-toolexec`.** It is documented, needs no link and is not hit by the GOMODCACHE rule. It works. [M] It costs the same rebuild and one more process per tool call. It is the fallback if Go ever closes the link route.

**What would change the recommendation:**
- Go fixes [#44625](https://github.com/golang/go/issues/44625): use Go's log from that version on.
- Go resolves links before its GOMODCACHE check: go to `-toolexec`, or mirror the one folder with a real file in it.
- `log.go` changes shape: the hash gate turns A off for that version until someone looks.

## 1. Is the late start intended?

**No. It is known, wanted fixed, and unowned.**

- [#24122](https://github.com/golang/go/issues/24122) "testing: start test log for caching before TestMain", open since 2018, moved from Go 1.11 to the backlog. Ian Lance Taylor: "I think it's pretty clearly desirable if there is a clean and safe way to implement it." The obstacle he names: code before `TestMain` would have to read the flags without calling `flag.Parse`. [S]
- [#44625](https://github.com/golang/go/issues/44625) "dependencies in init functions are not recorded in the 'go test' cache key", open since 2021, backlog. Bryan Mills calls it "an unfortunate interaction". [S]
  - Two designs are sketched there: an environment variable that makes package `os` buffer early operations and replay them in `SetLogger`; or a variable set at link time. The first is what our v1 does.
  - The open worry is unbounded memory if nobody ever calls `SetLogger`. v2 has no buffer, so it doesn't have this problem.
  - On 2026-06-17 Daniel Martí wrote that CUE hit this "for years" and added a workaround. He adds: "Cached test runs that succeed incorrectly are very easy to not notice."
- Closed as duplicates: [#24589](https://github.com/golang/go/issues/24589), [#59849](https://github.com/golang/go/issues/59849) (environment in `TestMain`), [#47305](https://github.com/golang/go/issues/47305) (`os.Chdir`, our case 6). [S]
- The code comment knows a smaller version of the gap: goroutines started during init give "limited visibility into exactly what those goroutines do" ([log.go L23-L29](https://github.com/golang/go/blob/go1.27.3/src/internal/testlog/log.go#L23-L29)). [S]
- I found no change under review: a Gerrit search for both issue numbers returned nothing. I found no proposal for a public API.

**How stable is it?**

| File | Changes since 2017 | State |
|---|---|---|
| `internal/testlog/log.go` | 2: created ([29be20a](https://github.com/golang/go/commit/29be20a111d8)), `atomic.Pointer` ([49dd772](https://github.com/golang/go/commit/49dd7726a9e2), 2024) | the same blob from 1.24 to master |
| `testing/internal/testdeps/deps.go` | about 30, mostly fuzzing and coverage | changed again for 1.28 |

- **New in Go 1.28:** the log skips repeated entries ([aa41282](https://github.com/golang/go/commit/aa41282c4f5b), 2026-10-05). The entries since the last `chdir` are kept in a map. Header and operation names stay. Our reader is not affected. [S] This is one more reason for v2: v1 patches `deps.go`, v2 doesn't.
- The flag's help text says "for use only by cmd/go" ([testing.go L479](https://github.com/golang/go/blob/go1.27.3/src/testing/testing.go#L479)). There is no promise. [S]
- But the Go team knows that other build systems use this package: `SetPanicOnExit0` is open to linkname for them, "Do not remove or change the type signature" ([exit.go](https://github.com/golang/go/blob/go1.27.3/src/internal/testlog/exit.go)). `SetLogger` has no such note. [S]
- Fixes do land. `(*File).Chdir` was not logged until 2026-05 ([c7e6da5](https://github.com/golang/go/commit/c7e6da5ca596)); it was backported to 1.25 and 1.26. Go 1.24.13 and 1.25.0 don't have it. `t.Chdir` uses it when it goes back. [S]

## 2. Is `-overlay` on the standard library supported?

**Yes, by a maintainer's word. The documentation doesn't say it.**

- `go help build` names the limits: cgo includes, `go run`/`go test` at run time, and "files beneath GOMODCACHE may not be replaced" ([alldocs.go L213-L224](https://github.com/golang/go/blob/go1.27.3/src/cmd/go/alldocs.go#L213-L224)). The standard library is not mentioned. [S]
- The author of Ebitengine asked whether it is guaranteed. Michael Matloob's answer is quoted above. [S]
- The flag was made for gopls ([#39958](https://github.com/golang/go/issues/39958), Go 1.16). The team calls it "a low level primitive" and a "special-purpose machine-generated tool", and won't extend it ([#76839](https://github.com/golang/go/issues/76839), 2025-12). todd's use fits that. [S]

**The GOMODCACHE rule**
- It came with Go 1.25: [CL 650475](https://go.dev/cl/650475), commit [3f46587](https://github.com/golang/go/commit/3f46587fe05f), for #71783 and #71075. Reason: the go command treats the module cache as immutable and doesn't look at its files again. [S]
- Before 1.25 such an overlay was not refused; it was ignored in part. [S]
- **It compares path text only.** `DirContainsReplacement` cleans the path and compares prefixes; it resolves no links ([fsys.go](https://github.com/golang/go/blob/go1.27.3/src/cmd/go/internal/fsys/fsys.go#L523-L547), [init.go L69](https://github.com/golang/go/blob/go1.27.3/src/cmd/go/internal/work/init.go#L69)). 1.28rc1 has the same code. [S] Confirmed: refused by the direct path, accepted through a link. [M]
- So the route could be closed by one `EvalSymlinks`. I found no sign that someone plans it. The reason for the rule (the module index skips the files) does not hold for our path: a GOROOT outside GOMODCACHE by name is indexed by name, time and size of each file, read through the overlay ([read.go L78-L116](https://github.com/golang/go/blob/go1.27.3/src/cmd/go/internal/modindex/read.go#L78-L116)). [S]

**A GOROOT that is a link**
- I found no documented rule. But cmd/go has a regression test for a GOROOT whose `src` is a link, made for Debian's layout ([list_goroot_symlink.txt](https://github.com/golang/go/blob/go1.27.3/src/cmd/go/testdata/script/list_goroot_symlink.txt), [#57754](https://github.com/golang/go/issues/57754)). It broke once, in Go 1.20rc2, and was fixed. [S]
- An explicit `GOROOT` is only cleaned, never resolved ([cfg.go L554-L564](https://github.com/golang/go/blob/go1.27.3/src/cmd/go/internal/cfg/cfg.go#L554-L564)). [S]
- **The link's path goes into the test binary.** Without `-trimpath`, the linker stores GOROOT ([main.go L188](https://github.com/golang/go/blob/go1.27.3/src/cmd/link/internal/ld/main.go#L188)), and `runtime.GOROOT()` in the test then returns the link ([S], [M]). A test that compares it with `go env GOROOT` would see two paths. [I]
- **Use one fixed link per toolchain, not one per run.** The path is part of the package index key, so a new path makes new index entries each time. [S] What that costs was not measured.
- No link is needed when GOROOT is outside GOMODCACHE, as in the `golang` images. [M]

**Together with other build settings**

| Setting | Result |
|---|---|
| `-cover -coverpkg=./...` | works [P] [M] |
| `-coverpkg` that covers `internal/testlog` itself (`all`, `std`) | the cover tool reads the file on disk and **silently ignores the overlay** ([#73802](https://github.com/golang/go/issues/73802), open; the fix was abandoned 2026-07). [S] Then no log appears, and the POC's reader says "reads everything". [I] |
| `-trimpath` | works; `runtime.GOROOT()` is empty, as always. Its own rebuild of the standard library, 11.9 s [M] |
| `GOFIPS140=v1.0.0` | works [M] |
| cgo package, through the link | builds and runs [M] |
| `-race` | not checked for this note |
| build cache | the key holds each file's content through the overlay, so patched and plain builds don't mix ([buildid.go L390](https://github.com/golang/go/blob/go1.27.3/src/cmd/go/internal/work/buildid.go#L390)). [S] |
| vendoring | the overlay touches no module file, so no effect. [I] |
| `go vet` | `go test -c` runs vet too ([test.go L1307-L1364](https://github.com/golang/go/blob/go1.27.3/src/cmd/go/internal/test/test.go#L1307-L1364)). [S] No complaint in any run. [M] |

**A limit for todd's other overlays.** #73802 also says: with `-cover`, a replaced non-test file of a covered package is built from disk, and a file that is only in the overlay breaks the build. The units helper's own comments know this.

## 3. Who does this in practice?

| Tool | How it changes the standard library | Go versions, and what broke |
|---|---|---|
| [garble](https://github.com/burrowers/garble/blob/6ee5eb1c7cfa5890fd0e5b9fe5bd43c3b88962b3/internal/patcher/patcher.go#L265-L335) | patches cmd/link, cmd/compile, cmd/go and builds them with `-overlay` | **Mirrors GOROOT with links for the same reason as we do**: "go build overlays cannot replace files at module-cache paths. Mirror the selected GOROOT outside GOMODCACHE". One patch folder per Go version; an unknown version is an error |
| [Hitsumabushi](https://github.com/hajimehoshi/hitsumabushi/tree/0d5811fe33f01bf257c51da6018fbb4994b99730) (Ebitengine) | writes an overlay JSON for `runtime`, `syscall` and others | one folder per version, 1.19 to 1.27. Point releases broke it: 1.23.7, 1.24.1 |
| [xgo](https://github.com/xhd2015/xgo/tree/fb8645074fc2bb9d3b191999e71a45a8e7df6bf5) | copies GOROOT and patches the copy; `-overlay` for user code since v1.1 | versions are listed in code; others are refused. Broke: [added imports in module-cache packages](https://github.com/xhd2015/xgo/issues/318), [`-cover` drops the overlay](https://github.com/xhd2015/xgo/issues/300) |
| [TinyGo](https://github.com/tinygo-org/tinygo/blob/v0.45.0/loader/goroot.go) | builds a GOROOT of links, cached by content hash | replaces whole packages only, because part replacement "would lead to a dependency on implementation details" |
| [Orchestrion](https://github.com/DataDog/orchestrion/tree/1c98d5b60e663518ff7f819ebf745be40092d7a5) | `-toolexec`; adds a fingerprint to the tool version | says GOMODCACHE makes `-overlay` "unsuitable" for it ([#69887](https://github.com/golang/go/issues/69887)) |
| [OpenTelemetry compile instrumentation](https://github.com/open-telemetry/opentelemetry-go-compile-instrumentation) | `-toolexec`, moving to `-overlay` for added imports | Go 1.28 broke it: `go list -export` no longer returns compiler archives ([#1740](https://github.com/open-telemetry/opentelemetry-go-compile-instrumentation/issues/1740)). Its new rule: no new imports into a downloaded GOROOT ([#2038](https://github.com/open-telemetry/opentelemetry-go-compile-instrumentation/issues/2038)) |
| [rules_go](https://github.com/bazel-contrib/rules_go/blob/dcedf932fdc9f6fd42e3d0db13e193bcec2144e6/go/tools/bzltestutil/chdir/init.go) | users can patch the SDK (`patches`); no use of the test log found | has the init-first trick of section 4 |

All rows [S].

**Lessons**
- What breaks these tools is patching `runtime`, the compiler or the linker, and adding imports. We replace one small leaf file that has changed twice in nine years.
- v2 adds one import, `syscall`. `os` needs it anyway, and it worked in every overlay run. [P] [M]
- Serious tools refuse an unknown version. That supports the hash gate.

**Tools that use the test log, and how they treat this gap** [S]
- [gremlins](https://github.com/go-gremlins/gremlins/blob/d1a387a45bb1498c4a482fddd862602f9c460e34/internal/cache/cache.go#L17-L42) (Go mutation testing) is the nearest relative. It knows the gap and widens the key: every file in the folders of all linked packages of the module, and the whole environment. Reads outside those folders stay a documented hole, with a manual `--cache-salt`.
- [gofresh](https://github.com/greatliontech/gofresh/blob/93bbd74f00204f4c32a4f3bf5cbcfb52a5a6af18/internal/toolchain/audit_testdeps.go) checks the shape of the toolchain's `testdeps` and `testlog` source by AST before it trusts the log. A hash does the same job more simply.
- I found no tool that overlays `internal/testlog`. A would be new.

## 4. Alternatives

| Way | Works? | Limits |
|---|---|---|
| **`-toolexec`** swaps the file for the compiler | yes, with v1; also with GOROOT below GOMODCACHE and no link. Cold 11.9 s, warm 0.1 s. A plain build afterwards had Go's own log. [M] | **Can't add an import**: v2 failed with "could not import syscall", because cmd/go lists the allowed imports first. [M] So it needs v1 (two files), or v2 without `syscall`. The wrapper must change the `-V=full` answer, or patched and plain packages share a cache key ([buildid.go L113-L160](https://github.com/golang/go/blob/go1.27.3/src/cmd/go/internal/work/buildid.go#L113-L160)). [S] |
| **Init-first package** that sets its own logger by linkname, with `-ldflags=-checklinkname=0` | yes. No rebuild of the standard library: 0.6 s. [M] | See below. **Not sound.** |
| **strace or ptrace, once per package** with no test selected | should work [I]; also sees raw syscalls, cgo and child processes | 2 to 4 times slower on builds, needs strace in the image. Numbers in [process-tree-file-tracing.md](process-tree-file-tracing.md) |
| Wider key, as gremlins | yes | a data file in any linked package reruns the package; reads outside those folders are missed |
| Injected `TestMain` | no | runs after all `init`; a package can have only one |
| GODEBUG, runtime hooks | nothing found that reports file reads | `GODEBUG=inittrace=1` shows init times only |
| Own GOROOT copy | yes (xgo, TinyGo) | same effect as the link, more files |

**Why the init-first package is not sound**
- Go starts packages in order of import path, as soon as their imports are ready ([spec](https://go.dev/ref/spec#Program_initialization)). So the injected package must sort before every other package that reads. rules_go uses this trick, and its comment lists the traps. [S]
- Measured: named `0todd`, it saw the read in another package's initialiser. Named `zzz`, it missed it. [M] A normal module path can't be sure to sort first. [I]
- It needs a changed go.mod. A vendored module then fails with "inconsistent vendoring". [M]
- `SetLogger` panics on a second call, so it can't run together with `-test.testlogfile`. [M]
- The linker flag is meant "for debugging and experimenting purposes" ([Go 1.23 notes](https://go.dev/doc/go1.23#linker)). [S]

**How others treat reads before the tests start**
- Go's own cache: misses them (section 1).
- Bazel, Buck2: the question doesn't arise. Files are declared, and an undeclared one is the user's error. [S: test-result-cache.md]
- testtrim: strace over each test's process, so early reads are in ([README L34](https://codeberg.org/testtrim/testtrim/src/tag/v0.14.11/README.md)). [S] for the tracing, [I] for early reads.
- assay: a data file counts for the package whose folder holds it. No read record. [S]
- Ekstazi, testmon: not settled here.

## 5. Risks of A

**Wrong answers that only A brings**

| Risk | Effect | Answer |
|---|---|---|
| test closes unknown descriptors | reads lost, a log line in the test's own file [M] | open per line. Go had the same trouble with its own log: [#24285](https://github.com/golang/go/issues/24285), [#35469](https://github.com/golang/go/issues/35469) |
| log file can't be opened (chroot, other user, full disk) | silent loss [I] | end the process; a failed unit already counts as "reads everything" |
| the test sees a new variable `TODD_READS`, new files, another GOROOT | a test could behave differently [I] | the unit fails or passes in the map run only; same class as today's `GOCOVERDIR` |

**Gaps that Go's log has too, and A keeps** [S]
- **`os.Readlink` and `Root.Readlink` are not logged** ([file.go L446](https://github.com/golang/go/blob/go1.27.3/src/os/file.go#L446)). A test that only reads where a link points leaves nothing. Confirmed. [M]
- **Raw syscalls:** `syscall.Open`, `golang.org/x/sys/unix`. Confirmed for `syscall.Open`. [P]
- **Package `time`** opens zone files and reads `TZ` through `syscall` ([sys_unix.go L28](https://github.com/golang/go/blob/go1.27.3/src/time/sys_unix.go#L28)). Go has a fresh issue for `TZ`: [#84363](https://github.com/golang/go/issues/84363). It matters only for zone files inside the module.
- **cgo and `plugin`** (`dlopen`). Confirmed for a C `fopen`. [M]
- **`syscall.Chdir`:** later relative names resolve against the wrong folder. Also `(*File).Chdir` before its fix.
- **`os.Root` after a folder change:** the log joins the name the root was opened with. The source says: "This won't be right if r's name has changed since it was opened, but it's the best we can do" ([root.go L276-L290](https://github.com/golang/go/blob/go1.27.3/src/os/root.go#L276-L290)).
- **A relative program path with `cmd.Dir`** is logged as given, so it resolves against the wrong folder. [I]
- **Child programs that are not Go test binaries.** By decision 5 of #1530 these don't count. The start itself is logged (`open <program>`).

**Not a gap:** `net`, `mime`, `os/user`, `crypto/x509` and `go/build` read through `os`. `os.DirFS`, `os.Root`, `filepath.Glob` and `filepath.WalkDir` are logged. [S] [P] An mmap needs an open first, so it is seen if that open goes through `os`. [I]

**Where A is better than Go's log**
- A crash or `os.Exit` keeps the lines written so far. Go's log is buffered and stays empty. [S] [P for `os.Exit` in `TestMain`]
- A test binary that starts itself again is seen, also from an initialiser. [P] Not if it gets a clean environment: then the child has no `TODD_READS`. [M]
- Reads after `m.Run` are seen. [P]
- Names with a newline: Go drops them silently ([deps.go L100-L103](https://github.com/golang/go/blob/go1.27.3/src/testing/internal/testdeps/deps.go#L100-L103)). v2 writes an unknown operation, which means "reads everything". An empty name is dropped by both and opens nothing. [S]

**Goroutines:** operations of one process are appended one by one, so none is lost. A folder change in one goroutine and a relative open in another can be logged in the wrong order. Go's log has the same race. [I]

**What A does not cost:** no rebuild after the first one per toolchain and flag set. That first one was 12.2 s here. [M] A CI job without a kept cache pays it each time. [I]

## 6. B: the static check

**Not realistic as a sound and useful gate.** Measured with x/tools v0.52.0. Start: initialisers and `TestMain`. Goal: any function of `os` or `syscall` that opens, stats, lists, changes folder or starts a program. The standard library's own initialisers were left out, and the walk stopped at `m.Run`. [M]

| Call graph | Fixtures | This repo: 43 test binaries |
|---|---|---|
| static calls only | finds `var x, _ = os.ReadFile(…)`; **misses** a read behind an interface | flags 1 (the root package) |
| RTA | finds both; **flags** `var s = fmt.Sprint(1)` and `regexp.MustCompile("a")` | flags 25 |
| CHA | as RTA | flags 25 |

- By the ticket's own reading of the source, only the root package does such work before its tests, and it only starts a program. So about 24 of the 25 are false alarms. [I]
- **Why so many:** an initialiser that formats text or compiles a regular expression can call any `String` or `Error` method in the program. One of them reaches a file.
- **The end points matter.** With raw syscalls as the goal, RTA and CHA flagged all 43, because `os` opens its files through a function value. The static graph then missed even a plain `os.ReadFile`. [M]
- Without the stop at `m.Run`, every package with a `TestMain` is flagged: `testing` itself opens files. [M] A stop there is a hand-made rule.
- Soundness: the packages' own docs exclude reflection and `unsafe`; see [go-reachability-tools.md](go-reachability-tools.md). Assembly and cgo are not seen either. [S]
- `go/types` `InitOrder` gives the order of variables in one package. It says nothing about what a call does. [S]
- Time: about 9 to 12 s for load, SSA and all graphs. [M] #207's spike took about 5 s with a smaller rule.

**A doesn't need B as a helper.** When A is off (unknown `log.go`), "every package may read early" is simpler and safe.

## Runs for this note

- The user allowed Docker for this work on 2026-12-27. Scratch only; nothing of the repo was changed.
- Scripts: throwaway, not in the repo.
- "GOROOT below GOMODCACHE" was made by setting `GOMODCACHE=/usr/local`, with GOROOT at `/usr/local/go`. No downloaded toolchain was used here; the first POC did that.
- The call graphs ran on the scratch copy of this repo from the first POC, not on today's main.

## Gaps

- Not run: the changed v2 (open per line, panic on failure) inside todd's helper, on todd's own tests, or with Go 1.28.
- Not measured: the cost of a changing link path, VTA as call graph, strace once per package.
- Not checked: `-race` for this note, Windows, macOS.
- Not found: a documented rule for a GOROOT that is a link; any plan to close the link route; use of the test log in Buck2; early reads in Ekstazi and testmon.
- gVisor and fake-clock tools were not looked at. Loongsuite's repo was only listed: no overlay code by file name.
- Dated facts (open issues, master, 1.28rc1) are as of 2026-12-27.
