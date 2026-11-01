# PoC #224: coverage of test helpers (rename trick)

Question: can todd's coverage map say which tests ran a test helper? Go never instruments `_test.go` files (`research/coverage-of-test-files.md` §1), so the research proposed a rewrite in the shadow copy (§3) and flagged it as never run, with todd's own root package (`package todd_test`, test files only) as the case to check.

`run.sh` does that rewrite on a copy of todd and runs one test with coverage:

1. every `package todd_test` becomes `package todd` (one package, so helpers may live in non-test files);
2. each test file moves to a non-test name (`corpus_test.go` → `corpus_cov.go`) with its lines unchanged; only the `Test*`/`Benchmark*`/`Fuzz*` declarations are renamed (`covTestCorpus`), by go/parser, never code inside strings;
3. a generated `zz_cov_test.go` wraps them (`func TestCorpus(t *testing.T) { covTestCorpus(t) }`), so names and `-run` stay the same;
4. a `//go:build` test file (`corpus_php_test.go`) stays a test file, only its package clause changes.

## Result (2026-11-01, todd at a5f0a79, go1.26 in Docker)

`go vet` is clean, 70 wrappers, and `TestCorpusIntegrity` with `-cover -coverpkg=./...` reports exactly the helpers it ran:

```
corpus_cov.go: covTestCorpusIntegrity, fixturePath, readCatalogue, readOptOut, readYAML (+ one method)
e2e_cov.go:    covTestMain
```

The plumbing helpers, which it does not call, show no counter. Lines map 1:1 back to the test files.

## Not checked yet

- per data set (`t.Run`): the per-unit map runs each data set alone (#156), so it should follow; not run here
- the layouts §3 says can't work: an external `foo_test` next to a base package `foo`, files with `Example` + `// Output:` (fall back to the whole package, #224)
- the rewrite at scale: the whole suite under it, timings
