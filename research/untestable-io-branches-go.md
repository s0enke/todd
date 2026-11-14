# Untestable IO error branches and their mutants in Go

Question (2026-11-14, from #556): how does the Go community test IO error
branches that no normal test reaches, such as `os.WriteFile` failing in a
freshly created private temp dir? How do Go mutation tools treat mutants
there? Which code shapes avoid them?

Method: a deep-research run (5 search angles, 21 sources fetched, 25 claims
put to a 3-vote adversarial check, 21 confirmed, 4 refuted). Every claim below
was confirmed 3-0 against a primary source. Part 3 (code shapes) and the
research on equivalent mutants (TCE) yielded no confirmed claims. See
"Gaps" for what we checked ourselves.

## Findings

**1. The standard library's seam is a package-level function variable.**
`net` declares unexported hooks (`testHookDialTCP`, `testHookLookupIP`,
`testHookSetKeepAlive`) that pass through by default. Tests swap and restore
them. `net/http/export_test.go`, a "bridge package to expose http internals to
tests", is compiled only under `go test` and adds setters such as
`SetEnterRoundTripHook`. The production API gains no exported setter, but the
variables and their nil checks ship in the binary. They are globals, so tests
that swap them can't run in parallel.
Sources: [net/hook.go](https://go.dev/src/net/hook.go),
[net/http/export_test.go](https://go.dev/src/net/http/export_test.go),
[net/dial_test.go](https://go.dev/src/net/dial_test.go).

**2. The standard library has no writable fake filesystem and no writer that
returns errors.** `testing/iotest.ErrReader` covers read errors only.
`TruncateWriter` drops data silently. The proposal for writable `io/fs`
interfaces ([golang/go#45757](https://github.com/golang/go/issues/45757)) was
declined on 2023-08-30, because io/fs is meant to stay a read-only core.
`os.WriteFile` takes a path, not a writer, so failing it needs a seam you
write yourself. Source: [testing/iotest](https://pkg.go.dev/testing/iotest).

**3. Kubernetes hand-writes small interfaces.** `pkg/util/filesystem` has a
`Filesystem` interface with 12 os methods and a narrow `File` ("add more as
necessary"). `DefaultFs` wraps the real os calls. Its only helper,
`NewTempFs`, is not a fault injector. Callers fake the interface themselves
to test error paths. An older afero-based fake was removed.
Sources: [filesystem.go](https://github.com/kubernetes/kubernetes/blob/master/pkg/util/filesystem/filesystem.go),
[defaultfs.go](https://github.com/kubernetes/kubernetes/blob/master/pkg/util/filesystem/defaultfs.go).

**4. etcd's gofail writes failpoints as comments.** A comment pair such as
`// gofail: var syscallError string` / `// return errors.New(syscallError)`
sits before the real call. `gofail enable` rewrites the comments into code,
and `gofail disable` turns them back into comments. A build without the
rewrite carries no failpoint code. Tests switch failpoints with
`gofail.Enable` / `Disable`.
Sources: [gofail](https://github.com/etcd-io/gofail),
[design.md](https://github.com/etcd-io/gofail/blob/master/doc/design.md).

**5. OS-level fault injection:**
- **`RLIMIT_FSIZE` works in Go.** A write past the limit fails with `EFBIG`,
  because the Go runtime handles `SIGXFSZ` itself and the process doesn't die
  (the claim that it kills the process was refuted 0-3). The limit applies to
  the whole process, so it clashes with `t.Parallel` and must be restored.
  Linux and POSIX only. Sources:
  [getrlimit(2)](https://git.tldp.org/LDP/man-pages/src/commit/4a04cd9a4d51151dacb8db703ac18e1a2b4a6c21/man2/getrlimit.2),
  [runtime/sigtab_linux_generic.go](https://go.dev/src/runtime/sigtab_linux_generic.go).
- **`/dev/full`** fails every write with `ENOSPC`, but only at its own path.
  It can't reach a file the code creates in its own temp dir, and it doesn't
  exist on macOS. Source: [full(4)](https://man.archlinux.org/man/full.4).
- **FUSE (unreliablefs)** picks a random errno and needs FUSE privileges in
  Docker. **LD_PRELOAD (libenospace)** can't intercept Go, which calls
  `write` through its own syscall stubs. Sources:
  [unreliablefs](https://github.com/ligurio/unreliablefs),
  [libenospace](https://github.com/msantos/libenospace).

**6. Mutation tools.**
- **go-mutesting (avito):** the family mutago comes from. It offers in-source
  opt-outs as a way to "reduce false positives": `// mutator-disable-func`,
  `// mutator-disable-next-line`, `// mutator-disable-regexp`. Its older MD5
  blacklist is "badly implemented" by the README's own words.
  [avito-tech/go-mutesting](https://github.com/avito-tech/go-mutesting).
- **Gremlins:** no per-line suppression, only file-path regex exclusion and
  per-mutator switches. None of its mutators touches literals, so a mutant
  like `0o600 → 0o601` never comes up there.
  [configuration](https://gremlins.dev/latest/usage/configuration/),
  [mutator.go](https://github.com/go-gremlins/gremlins/blob/main/internal/mutator/mutator.go).

## What this means for todd

- **Where todd stands:** none of the big projects fake the OS for "disk full
  after a successful create". They add a seam (a function variable, a small
  interface, a failpoint) or leave the branch untested. So todd's choice in
  #556 (keep the branch, comment why, don't add a seam just for the mutant)
  matches common practice. The `mkdirTemp` variable we considered is the
  standard-library pattern, with its known cost: a global, no `t.Parallel`.
- **Annotations:** the opt-out comments in the go-mutesting family are a
  documented feature, not an accident. That supports #323: todd has to deny
  or ignore them, because the tool won't.
- **Literal mutants are a tool choice.** mutago mutates `0o600`, Gremlins
  doesn't. Swapping a literal for a named constant from another package
  (`os.ModePerm`) removes the mutant under mutago. We checked this ourselves
  on v2.10.37 in Docker (2 mutants → 0, 2026-11-14), because the research had
  no confirmed source on it.
- **A test-only option exists:** if a branch must be pinned some day,
  `RLIMIT_FSIZE` in a re-executed child process (the self-exec test
  pattern) is the one OS trick that works for Go without a seam. It is
  Linux-only, and the guard may run on macOS.

## Gaps

No confirmed claims on:
- code shapes (named constants, merging error paths, one wrapping point, pipes
  instead of temp files);
- how often equivalent mutants occur, and trivial compiler equivalence (TCE);
- ooze, mutago, moby, HashiCorp.

Refuted: that `testing/iotest` shows a Go-team preference for faults through
readers and writers (0-3), and two claims from Hashimoto's "Advanced Testing
with Go" talk (0-3, 1-2).

Open: whether `RLIMIT_FSIZE` in a self-exec child behaves the same on darwin
and in Docker. Whether any Go tool detects equivalent mutants by comparing
compiled output (TCE, Papadakis et al., ICSE 2015).
