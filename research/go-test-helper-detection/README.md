# Telling Go test-helper packages from production code

Researched 2026-11-20 against Go 1.27.3 (and 1.26.10 for comparison), tool repos at the commits linked below.

**Summary**

1. Go has no first-class "test-only package". `go list` only splits *files* (`GoFiles` vs `TestGoFiles`/`XTestGoFiles`). The stdlib keeps its own test-only list by hand in `go/build/deps_test.go`. It enforces that list with a dependency DAG: production may not import those packages. That is the same shape as the second half of rule (d).
2. Stdlib `xxxtest` packages split on the first half. `httptest` (since 1.27), `slogtest`, `cryptotest`, `synctest` and `nettest` import `testing`. `iotest`, `fstest`, `quick` and `mlkemtest` don't. So the verdict for `httptest` flips with the toolchain.
3. Big helper libraries often avoid importing `testing` on purpose. testify `assert`/`require`/`mock`, gotest.tools, zaptest, goleak, gomock, client-go fakes and klog `ktesting` all define their own `TestingT`-style interface. In-repo `testutil` packages (moby, etcd, k8s, consul) mostly do import `testing`.
4. Coverage and mutation tools have no notion of helper packages. `go test -cover` reports them at 0%, and `-coverpkg` counts them. Every mutation tool checked filters by path (`_test.go` suffix, `testdata`/`vendor`, user regex/prefix/gitignore lists) or by sibling-file existence. None uses imports or the dependency graph.
5. Rule (d) is stricter and more structural than anything in the ecosystem. Its main gaps: helpers that don't import `testing` (false negatives); `package main`/leaf tools that import `testing` (false positives: goimports, geth `evm`); helpers mixed into production packages (vault, consul); and chains of helpers importing helpers.

---

## 1. Go's own conventions

**Naming.** No Go doc defines the `xxxtest` suffix as a rule. It is a stdlib habit: each package's doc comment says it supports testing, e.g. "Package httptest provides utilities for HTTP testing" (package doc, [net/http/httptest](https://go.googlesource.com/go/+/refs/tags/go1.27.3/src/net/http/httptest/)). The only test-related name with meaning for the go command is the `_test` package-name suffix in `*_test.go` files ([`go help packages`](https://pkg.go.dev/cmd/go#hdr-Package_lists_and_patterns); [alldocs.go L3297–3313](https://go.googlesource.com/go/+/refs/tags/go1.27.3/src/cmd/go/alldocs.go#3297)).

**`testing.TB`.** This is "the interface common to [T], [B], and [F]". It has an unexported `private()` method "to prevent users implementing the interface" ([testing.go L972–1001](https://go.googlesource.com/go/+/refs/tags/go1.27.3/src/testing/testing.go#972)). So a helper that takes `testing.TB` must import `testing`. Libraries that want to avoid that dependency define their own interface (§6).

**`t.Helper()`.** "Helper marks the calling function as a test helper function. When printing file and line information, that function will be skipped." ([testing.go L1414–1417](https://go.googlesource.com/go/+/refs/tags/go1.27.3/src/testing/testing.go#1414)). It works on a function, at runtime. It says nothing about which package the function lives in.

**`testing.Testing()`.** "reports whether the current code is being run in a test" ([testing.go L767–772](https://go.googlesource.com/go/+/refs/tags/go1.27.3/src/testing/testing.go#767)). cmd/go sets this through `-X testing.testBinary=1` ([load/test.go L305](https://go.googlesource.com/go/+/refs/tags/go1.27.3/src/cmd/go/internal/load/test.go#305)). It exists so that *non-test* code can import `testing` and branch on it.

**Importing `testing` from production is supported.** Since Go 1.13, "testing flags are now only registered when running a test binary" ([Go 1.13 release notes, testing](https://go.dev/doc/go1.13#testing)). That removed the old cost of linking `testing` into a binary.

**The stdlib's own test-only policy.** [`go/build/deps_test.go`](https://go.googlesource.com/go/+/refs/tags/go1.27.3/src/go/build/deps_test.go#24) is "a statement of policy" (L24–30). "a < b means package b can import package a" (L32). It has a hand-maintained `# Test-only` block ([L717–791](https://go.googlesource.com/go/+/refs/tags/go1.27.3/src/go/build/deps_test.go#717)) and a "Test-only packages can have anything they want" block ([L849](https://go.googlesource.com/go/+/refs/tags/go1.27.3/src/go/build/deps_test.go#849)). The list is declared by people, not detected. A DAG test then rejects any production package that imports one of them.

**Stdlib `xxxtest` packages, measured** (`go list -f` on the non-test package; "own tests" = `len TestGoFiles`/`len XTestGoFiles`):

| package | non-test files import `testing` (1.27.3) | (1.26.10) | own tests | imported by a non-test std pkg |
|---|---|---|---|---|
| net/http/httptest | **yes** (`server.go` L24, `NewTestServer(t testing.TB, …)` L177) | **no** | 3/1 | none |
| testing/iotest | no | no | 3/1 | testing/fstest |
| testing/fstest | no (imports iotest) | no | 2/0 | none |
| testing/quick | no | – | 1/0 | none |
| testing/slogtest | yes | yes | 0/2 | none |
| testing/cryptotest | yes | yes | 1/0 | none |
| testing/synctest | yes | yes | 0/3 | none |
| crypto/mlkem/mlkemtest | no | – | 0/0 | none |
| vendor/golang.org/x/net/nettest | yes | – | 0/0 | none |
| internal/testenv | yes | – | – | cryptotest, testtrace (other helpers) |

Sources: [httptest/server.go L24, L170–186](https://go.googlesource.com/go/+/refs/tags/go1.27.3/src/net/http/httptest/server.go#170). The 1.27 addition is in [api/go1.27.txt L284](https://go.googlesource.com/go/+/refs/tags/go1.27.3/api/go1.27.txt#284) (`func NewTestServer(testing.TB, http.Handler) *Server #76608`). Other packages: [iotest](https://go.googlesource.com/go/+/refs/tags/go1.27.3/src/testing/iotest/), [fstest](https://go.googlesource.com/go/+/refs/tags/go1.27.3/src/testing/fstest/), [quick](https://go.googlesource.com/go/+/refs/tags/go1.27.3/src/testing/quick/quick.go), [slogtest](https://go.googlesource.com/go/+/refs/tags/go1.27.3/src/testing/slogtest/slogtest.go), [mlkemtest](https://go.googlesource.com/go/+/refs/tags/go1.27.3/src/crypto/mlkem/mlkemtest/mlkemtest.go). The "imported by" column comes from `go list -f '{{.Deps}}' std` and covers `std` only, not `cmd`.

## 2. `go list` fields; is there a "test-only package"?

From [`go help list`](https://pkg.go.dev/cmd/go#hdr-List_packages_or_modules) ([alldocs.go L870–916](https://go.googlesource.com/go/+/refs/tags/go1.27.3/src/cmd/go/alldocs.go#870)):

- `GoFiles` excludes `TestGoFiles` and `XTestGoFiles`. `Imports` covers the non-test files only (plus cgo-compiled files).
- `TestImports` and `XTestImports` are the imports of `_test.go` files.
- `Deps` is "all (recursively) imported dependencies" of the non-test package. It does not include test imports.
- `ForTest` is set only on test *variants* that `go list -test` produces (`p [p.test]`). It does not mark helper packages.

**No official notion exists.** Neither `go help list` nor `go help packages` defines a test-only *package*. The only built-in test classification is by file name (`_test.go`) and directory (`testdata` is ignored by patterns, [alldocs.go L3210](https://go.googlesource.com/go/+/refs/tags/go1.27.3/src/cmd/go/alldocs.go#3210)). The pattern `all` explicitly includes "dependencies needed by tests" ([alldocs.go L3255–3257](https://go.googlesource.com/go/+/refs/tags/go1.27.3/src/cmd/go/alldocs.go#3255)). So the go command knows about test-only reachability, but it exposes it only through patterns, not as a field.

**Own experiment** (toy module, golang:1.27.3): `prod` (no imports), `prod_test.go` imports `helper` (imports `testing`) and `builder` (pure data):

```
example.com/m/helper  Imports=[testing] TestImports=[] Deps=[... testing ...]
example.com/m/prod    Imports=[]        TestImports=[example.com/m/builder example.com/m/helper testing] Deps=[]
```

The helper appears only in `prod`'s `TestImports`. `prod`'s `Deps` stays empty. `builder` is indistinguishable from production code except by this reachability.

## 3. Coverage tooling

- **`-cover`.** Coverage covers only the package under test by default. `-coverpkg` applies it "to packages whose import paths match the patterns" ([`go help testflag`](https://pkg.go.dev/cmd/go#hdr-Testing_flags), [alldocs.go L3419](https://go.googlesource.com/go/+/refs/tags/go1.27.3/src/cmd/go/alldocs.go#3419)). Helper packages get no special treatment.
- **Go 1.22 change.** Packages with no test files of their own are now reported as covered at 0% instead of `[no test files]` ([Go 1.22 release notes, Go command](https://go.dev/doc/go1.22#go-command)). Own experiment: `go test -cover ./...` prints `helper coverage: 0.0%` and `builder coverage: 0.0%`. With `-coverpkg=./...` the total drops to 80% because `helper.Equal`'s failure branch is uncovered. Helper code counts as product code in the numbers.
- **Codecov.** It excludes by top-level `ignore:` path patterns (regex/glob, path-based only) ([docs](https://docs.codecov.com/docs/ignoring-paths)).
- **goveralls.** It excludes via `-ignore`, "Comma separated files to ignore" ([goveralls.go L66](https://github.com/mattn/goveralls/blob/3c566820b1872aae28023f455893c0fd4f15198b/goveralls.go#L66)).
- **Pattern.** Exclusion is always a path list the user maintains. No tool inspects imports.

## 4. Go mutation-testing tools

None of them inspects imports, `testing.TB` parameters or the package graph. All select by path.

| tool | built-in exclusion | user exclusion | effect on a helper package |
|---|---|---|---|
| **gremlins** ([b48a4aa](https://github.com/go-gremlins/gremlins/tree/b48a4aad17eff33dc7262e0d1487b1a4d6eec322)) | `.go` files without the `_test.go` suffix ([engine.go L105](https://github.com/go-gremlins/gremlins/blob/b48a4aad17eff33dc7262e0d1487b1a4d6eec322/internal/engine/engine.go#L105)) | `--exclude-files` regexps on the file path ([unleash docs L63–74](https://github.com/go-gremlins/gremlins/blob/b48a4aad17eff33dc7262e0d1487b1a4d6eec322/docs/docs/usage/commands/unleash/index.md#L63-L74); [rules.go](https://github.com/go-gremlins/gremlins/blob/b48a4aad17eff33dc7262e0d1487b1a4d6eec322/internal/exclusion/rules.go)); `--coverpkg` passed to `go test` ([coverage.go L145–153](https://github.com/go-gremlins/gremlins/blob/b48a4aad17eff33dc7262e0d1487b1a4d6eec322/internal/coverage/coverage.go#L145-L153)) | Mutated. Uncovered mutants are reported NOT COVERED and not run ([executor.go L179](https://github.com/go-gremlins/gremlins/blob/b48a4aad17eff33dc7262e0d1487b1a4d6eec322/internal/engine/executor.go#L179)). *Inference, not run:* without `--coverpkg` a helper without its own tests has 0% coverage, so its mutants are NOT COVERED. With `--coverpkg` they run. |
| **go-mutesting** (zimmski, last commit 2021-06, [6d92170](https://github.com/zimmski/go-mutesting/tree/6d9217011a005762bbcf4ac7a60237dc6a99887f)) | `_test` files excluded ([README L81](https://github.com/zimmski/go-mutesting/blob/6d9217011a005762bbcf4ac7a60237dc6a99887f/README.md#L81); [go-tool importing/filepath.go L52](https://github.com/zimmski/go-tool/blob/2dfdc9ac8439ad6a60afbde3c8805b06890878d8/importing/filepath.go#L52)) | per-mutation MD5 `--blacklist` only | Mutated if targeted. |
| **go-mutesting** (avito-tech, [9ce5f73](https://github.com/avito-tech/go-mutesting/tree/9ce5f731e32140feacf391dc683ff8bd32c3aa41)) | `_test.go` suffix; `skip_without_test` (default **true**) skips `foo.go` unless the file `foo_test.go` exists; `skip_with_build_tags` ([filepath.go L62–94](https://github.com/avito-tech/go-mutesting/blob/9ce5f731e32140feacf391dc683ff8bd32c3aa41/internal/importing/filepath.go#L62-L94); [README L434–439](https://github.com/avito-tech/go-mutesting/blob/9ce5f731e32140feacf391dc683ff8bd32c3aa41/README.md#L434-L439)) | `exclude_dirs` path prefixes | Skipped by accident when the helper files have no sibling `_test.go`; mutated if they do. |
| **mutago** (quality-gates, [2bd2db9](https://github.com/quality-gates/mutago/tree/2bd2db93a6f29df290893a233fcd18c71b45c8b6)) | same as avito: `_test.go`, `exclude_dirs` prefix, `skip_without_test` sibling-file check ([filepath.go L92–127](https://github.com/quality-gates/mutago/blob/2bd2db93a6f29df290893a233fcd18c71b45c8b6/internal/importing/filepath.go#L92-L127); [README L869–879](https://github.com/quality-gates/mutago/blob/2bd2db93a6f29df290893a233fcd18c71b45c8b6/README.md#L869-L879)); skips `.`/`_`/`testdata` dirs ([import.go L278](https://github.com/quality-gates/mutago/blob/2bd2db93a6f29df290893a233fcd18c71b45c8b6/internal/importing/import.go#L278)) | `exclude_dirs`, `ignore_source_lines` regexps | Same as avito. |
| **ooze** ([87c15dc](https://github.com/gtramontina/ooze/tree/87c15dcb180492ba96f30278efc0146dd248f09b)) | `_test.go` suffix ([fsrepository.go L55](https://github.com/gtramontina/ooze/blob/87c15dcb180492ba96f30278efc0146dd248f09b/internal/fsrepository/fsrepository.go#L55)); build-context constraints ([readme L30](https://github.com/gtramontina/ooze/blob/87c15dcb180492ba96f30278efc0146dd248f09b/readme.md#L30)) | `IgnoreSourceFiles(regex…)` ([options.go L73–80](https://github.com/gtramontina/ooze/blob/87c15dcb180492ba96f30278efc0146dd248f09b/options.go#L73-L80)) | Mutated. Ooze's own config ignores only `release.go` and `testdata/` ([ooze_mutation_test.go L19](https://github.com/gtramontina/ooze/blob/87c15dcb180492ba96f30278efc0146dd248f09b/ooze_mutation_test.go#L19)), so its own fakes in `internal/oozetesting/*` (no `testing` import) and `oozetesting/test.go` (imports `testing`) are mutated. |
| **gomu** (sivchari, [15c32f9](https://github.com/sivchari/gomu/tree/15c32f98ab6fe873e34471a5e2165d3343106eed)) | `_test.go` suffix; `vendor` and `testdata` path segments ([path_utils.go L22–45](https://github.com/sivchari/gomu/blob/15c32f98ab6fe873e34471a5e2165d3343106eed/internal/analysis/path_utils.go#L22-L45)) | `.gomuignore`, gitignore syntax ([README L160](https://github.com/sivchari/gomu/blob/15c32f98ab6fe873e34471a5e2165d3343106eed/README.md#L160)) | Mutated. |

Not examined (found in search only): gorgon, gomutant, go-mutesting/v2 (jonbaldie), gomutate, turango.

## 5. Linters that recognise helpers

- **thelper** ([c22f7f8](https://github.com/kulti/thelper/tree/c22f7f8279449933331f54baa4096292bc6e1496)). It treats as a helper any `FuncDecl` or `FuncLit` that has a parameter of type `*testing.T`, `*testing.B`, `*testing.F` or `testing.TB`, resolved through type information ([analyzer.go L147–197](https://github.com/kulti/thelper/blob/c22f7f8279449933331f54baa4096292bc6e1496/pkg/analyzer/analyzer.go#L147-L197), `searchFuncParam` in [L374–415](https://github.com/kulti/thelper/blob/c22f7f8279449933331f54baa4096292bc6e1496/pkg/analyzer/analyzer.go#L374-L415)). It skips names prefixed `Test`/`Benchmark` (L379) and funcs passed to `t.Run`/`b.Run`/`f.Fuzz`/`synctest.Test` (L166–188). It looks the `testing` types up among the package's imports ([L718–735](https://github.com/kulti/thelper/blob/c22f7f8279449933331f54baa4096292bc6e1496/pkg/analyzer/analyzer.go#L718-L735)), so it ignores packages that don't import `testing`. It is function-level and doesn't care which file kind the function is in.
- **golangci-lint** ([319b86d](https://github.com/golangci/golangci-lint/tree/319b86d903b57a53a34b6b41a0968d6145b1ed5a)). `run.tests` (default true) only toggles `packages.Config.Tests` ([pkg/lint/package.go L75](https://github.com/golangci/golangci-lint/blob/319b86d903b57a53a34b6b41a0968d6145b1ed5a/pkg/lint/package.go#L75); [.golangci.reference.yml L5040–5042](https://github.com/golangci/golangci-lint/blob/319b86d903b57a53a34b6b41a0968d6145b1ed5a/.golangci.reference.yml#L5040-L5042)), which decides whether `_test.go` files are loaded. Helper packages are always linted as normal code. The only helper-aware settings are thelper's ([L4151–4190](https://github.com/golangci/golangci-lint/blob/319b86d903b57a53a34b6b41a0968d6145b1ed5a/.golangci.reference.yml#L4151)) and testifylint's `suite-thelper` checker (criterion not verified).

## 6. Do shared helper packages import `testing`?

There is no prevalence data. Below are concrete samples. Third-party rows come from `go list -f` in golang:1.27.3 (own run). In-repo rows are **file-level greps for an `"testing"` import line** at the linked commit. They ignore build tags, so they are not `go list` results.

**Import `testing`** (non-test files):
- testify `suite` (v1.12.1); etcd `client/pkg/v3/testutil` (v3.7.4); consul `sdk/testutil` (v0.19.1); `x/tools/go/analysis/analysistest` (v0.53.0); jarcoal/httpmock (v1.4.2); ginkgo/v2 (v2.34.0); go-internal `testscript` (v1.16.0).
- kubernetes [`test/utils/interface.go` L19](https://github.com/kubernetes/kubernetes/blob/22faa13ad67e6d20270977dd8e2c2da54ee992e9/test/utils/interface.go#L19) and [`pkg/controller/testutil/test_utils.go` L26](https://github.com/kubernetes/kubernetes/blob/22faa13ad67e6d20270977dd8e2c2da54ee992e9/pkg/controller/testutil/test_utils.go#L26).
- moby [`internal/testutil/helpers.go` L10](https://github.com/moby/moby/blob/e4a1cf166e421bb6e05ff64b674681dfcf527bb0/internal/testutil/helpers.go#L10) and [`integration/internal/container/container.go` L9](https://github.com/moby/moby/blob/e4a1cf166e421bb6e05ff64b674681dfcf527bb0/integration/internal/container/container.go#L9).
- etcd [`tests/framework/integration/cluster.go` L33](https://github.com/etcd-io/etcd/blob/f872eb465ed3d2d056ec16742a1a2f8e322a5751/tests/framework/integration/cluster.go#L33).

**Do not import `testing` directly:**
- testify `assert`, `require`, `mock` (v1.12.1); gotest.tools/v3 `assert`, `fs` (v3.5.2); zap `zaptest`, `zaptest/observer` (v1.28.0); goleak (v1.3.0); go.uber.org/mock `gomock` (v0.6.0); DATA-DOG/go-sqlmock (v1.5.2); client-go `kubernetes/fake` and `testing` (v0.37.2); klog/v2 `ktesting` (v2.140.0); gomega (v1.44.0).
- Under Go **1.27** testify `assert`/`mock` and gomega still have `testing` in `Deps`, through `net/http/httptest` ([assert/http_assertions.go L6](https://github.com/stretchr/testify/blob/v1.12.1/assert/http_assertions.go#L6)). Under **1.26.10** they don't (own run).
- The deliberate pattern: [mitchellh/go-testing-interface README](https://github.com/mitchellh/go-testing-interface/blob/2d9075ca877095de1f5cd9b142465d2ce0907f84/README.md) says its purpose is "so that you can export test helpers as a public API without depending on the "testing" package".
- In-repo data helpers: kubernetes [`test/utils/image`](https://github.com/kubernetes/kubernetes/tree/22faa13ad67e6d20270977dd8e2c2da54ee992e9/test/utils/image) (image manifest for e2e; no `testing` in `manifest.go`/`csi_manifest.go`); ooze `internal/oozetesting/fake*` (local grep at 87c15dc).

**Helpers inside production packages** (file-level grep):
- vault [`vault/testing.go` L32](https://github.com/hashicorp/vault/blob/e54ebc5cb2c5cff27da96af86a3969b928c344f6/vault/testing.go#L32) (`func TestCore(t testing.TB)` L114) and [`vault/identity_store_util.go` L15](https://github.com/hashicorp/vault/blob/e54ebc5cb2c5cff27da96af86a3969b928c344f6/vault/identity_store_util.go#L15) (`makeEntityForPacker(t *testing.T, …)` L3441). Package `vault` is imported by the HTTP API's [`http/handler.go` L46](https://github.com/hashicorp/vault/blob/e54ebc5cb2c5cff27da96af86a3969b928c344f6/http/handler.go#L46).
- consul [`agent/testagent.go` L17](https://github.com/hashicorp/consul/blob/9225feae6d51cb92b812926f811b6064653c1e3f/agent/testagent.go#L17) in package `agent`, which is imported by [`command/agent/agent.go` L22](https://github.com/hashicorp/consul/blob/9225feae6d51cb92b812926f811b6064653c1e3f/command/agent/agent.go#L22).

## Implications for rule (d)

Rule (d): a package is test code iff its non-test `Imports` contain `testing` **and** it is in no production package's `Deps`.

**Where it agrees with practice.**
- The second clause is exactly how the stdlib polices its test-only set: a DAG that production may not reach ([deps_test.go L717](https://go.googlesource.com/go/+/refs/tags/go1.27.3/src/go/build/deps_test.go#717)). The difference is that Go declares the set by hand.
- Both clauses use only `go list` fields, which is stricter than every tool in §3–4 (all path-based).
- It correctly classifies the typical in-repo `testutil` (moby, etcd, k8s `test/utils`, consul `sdk/testutil`), which imports `testing` and is reached only via `TestImports`.

**False negatives (helpers left as production, so they get mutated):**
- Helpers that avoid `testing` by design: fakes, builders, `TestingT`-interface assertion helpers. Stdlib: `iotest`, `fstest`, `quick`, `mlkemtest`. Libraries: testify `assert`, gomock, zaptest, client-go fakes, klog `ktesting`. In-repo: k8s `test/utils/image`, ooze fakes. Clause 1 is the binding constraint here. Clause 2 alone (not reachable from production `Deps`) would catch them.
- Helpers mixed into production packages: vault `vault/testing.go`, consul `agent/testagent.go`. The package is reachable from production, so (d) correctly says production. The helper functions in it still get mutated. This is a limit of package granularity, and no package-level rule can fix it.
- Toolchain drift: `httptest` passes clause 1 on 1.27.3 and fails it on 1.26.10 ([api/go1.27.txt L284](https://go.googlesource.com/go/+/refs/tags/go1.27.3/api/go1.27.txt#284)). (Only relevant if todd ever classified std or other external packages; within one module the verdict for a given toolchain is stable.)

**False positives (production called test code, so it isn't mutated):**
- `package main` and other leaf packages that import `testing`: "main" packages cannot be imported ([alldocs.go L3304](https://go.googlesource.com/go/+/refs/tags/go1.27.3/src/cmd/go/alldocs.go#3304)), so clause 2 is vacuous for them.
  - `x/tools` [`cmd/goimports/goimports.go` L22/L214](https://github.com/golang/tools/blob/2d18c1f39448674b0c66e6eeac9aad33805f2a80/cmd/goimports/goimports.go#L214) uses `testing.Testing()`.
  - go-ethereum [`cmd/evm/runner.go` L30/L160](https://github.com/ethereum/go-ethereum/blob/44577c84216d9e3ddcba55e57fcf611b31d2ae67/cmd/evm/runner.go#L160) uses `testing.Benchmark`.
  - The same holds for any non-main package nobody in the module imports, e.g. a library's public API package with no internal importer.
- Production packages that import `testing` *and* are imported by production fall correctly into "production":
  - moby [`daemon/libnetwork/ns/init_linux.go` L70](https://github.com/moby/moby/blob/e4a1cf166e421bb6e05ff64b674681dfcf527bb0/daemon/libnetwork/ns/init_linux.go#L70) (`testing.Testing()` guard)
  - dd-trace-go [`internal/env/env.go` L79](https://github.com/DataDog/dd-trace-go/blob/5c733d5900d79178e6b71c36764a70fbabc10aa8/internal/env/env.go#L79)
  - OPA [`cmd/bench.go` L251](https://github.com/open-policy-agent/opa/blob/a4d2f0c0f14977ec8b527da7d248d0ad27e1906c/cmd/bench.go#L251) (`package cmd`, `testing.Benchmark`)
  - gocryptfs [`internal/speed/speed.go` L54](https://github.com/rfjakob/gocryptfs/blob/173e5056ef8beaa461c5a6665b75e1d97503c5ac/internal/speed/speed.go#L54)

  They become false positives only when nothing in the module imports them.

**Circularity in clause 2.** Helpers import helpers: `internal/testenv` is imported by the non-test files of `cryptotest`/`testtrace`, and `iotest` by `fstest`. Read literally ("any non-test package"), a helper used by another helper counts as production. That would make `testenv` and `iotest` production. The intended reading is "not in the `Deps` of any package (d) classifies as production". That has a one-pass, non-circular form because `Deps` is already transitive:

- P0 = packages whose non-test `Imports` lack `testing`.
- production = P0 ∪ ⋃ Deps(P0).
- test = everything else.

Under that form:
- `testenv` (reached only from `cryptotest`/`testtrace`) is test code.
- vault's `vault` is production as soon as any `testing`-free package reaches it. Whether vault's own `http` package is `testing`-free was not checked; its `main` package presumably is, but that is also unverified.
- `iotest` is production anyway, because it is in P0 (the clause-1 false negative above).

The spec should say which reading it means.
