package main

import (
	"bytes"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// A test file becomes code coverage instruments (#224, research
// coverage-of-test-files.md §3): one package, its tests renamed and called
// from wrappers, every line where it was so blocks map back 1:1.
func TestAsCode(t *testing.T) {
	src := "package calc_test\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tcheck(t, 2+3, 5)\n}\n\nfunc check(t *testing.T, got, want int) {\n\tif got != want {\n\t\tt.Fatal(got)\n\t}\n}\n"
	want := "package calc\n\nimport \"testing\"\n\nfunc covTestAdd(t *testing.T) {\n\tcheck(t, 2+3, 5)\n}\n\nfunc check(t *testing.T, got, want int) {\n\tif got != want {\n\t\tt.Fatal(got)\n\t}\n}\n"

	out, wrappers, keep, err := asCode([]byte(src))

	if err != nil || keep || string(out) != want {
		t.Errorf("asCode = %q, %v; want %q", out, err, want)
	}
	if bytes.Count(out, []byte("\n")) != bytes.Count([]byte(src), []byte("\n")) {
		t.Error("lines moved: blocks would not map back")
	}
	if !slices.Equal(wrappers, []string{"func TestAdd(t *testing.T) { covTestAdd(t) }"}) {
		t.Errorf("wrappers = %q", wrappers)
	}

	// Benchmarks and fuzz tests are tests too; Testdata is not (go test's
	// rule: no lower-case letter after the prefix).
	kinds := "package calc\n\nimport \"testing\"\n\nfunc BenchmarkAdd(b *testing.B) {}\n\nfunc FuzzAdd(f *testing.F) {}\n\nfunc Test(t *testing.T) {}\n\nfunc Testdata() string { return \"x\" }\n"
	_, wrappers, _, _ = asCode([]byte(kinds))
	if !slices.Equal(wrappers, []string{"func BenchmarkAdd(b *testing.B) { covBenchmarkAdd(b) }", "func FuzzAdd(f *testing.F) { covFuzzAdd(f) }", "func Test(t *testing.T) { covTest(t) }"}) {
		t.Errorf("wrappers = %q", wrappers)
	}

	// //go:build counts only above the package clause.
	late := "package calc_test\n\n//go:build php\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {}\n"
	if _, wrappers, _, _ := asCode([]byte(late)); len(wrappers) != 1 {
		t.Errorf("a //go:build comment below the package clause kept the file: %q", wrappers)
	}

	// A method is no test, whatever its name.
	method := "package calc_test\n\ntype suite struct{}\n\nfunc (suite) TestAdd() {}\n"
	if out, wrappers, _, _ := asCode([]byte(method)); !bytes.Contains(out, []byte("func (suite) TestAdd()")) || len(wrappers) != 0 {
		t.Errorf("a method was taken for a test: %q, %q", out, wrappers)
	}
	if _, _, _, err := asCode([]byte("package")); err == nil {
		t.Error("a file that does not parse: want an error")
	}
}

// A package's test files go in place as code, with their wrappers, and
// restore puts every file back as it was.
func TestAsCodeDir(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"calc.go":        "package calc\n\nfunc Add(a, b int) int { return a + b }\n",
		"calc_test.go":   "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {}\n",
		"tagged_test.go": "//go:build php\n\npackage calc_test\n\nimport \"testing\"\n\nfunc TestPHP(t *testing.T) {}\n",
		"helper_test.go": "package calc\n\nfunc twice(n int) int { return 2 * n }\n", // no tests: its helper needs coverage too
	}
	for name, src := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	restore, err := asCodeDir(dir, []string{"calc_test.go", "helper_test.go", "tagged_test.go"})
	if err != nil {
		t.Fatal(err)
	}
	got := read(t, dir)
	want := map[string]string{
		"calc.go":             files["calc.go"],
		"calc_test_todd.go":   "package calc\n\nimport \"testing\"\n\nfunc covTestAdd(t *testing.T) {}\n",
		"helper_test_todd.go": files["helper_test.go"],
		"tagged_test.go":      "//go:build php\n\npackage calc\n\nimport \"testing\"\n\nfunc TestPHP(t *testing.T) {}\n",
		"zz_todd_test.go":     "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) { covTestAdd(t) }\n",
	}
	if !maps.Equal(got, want) {
		t.Errorf("as code: %q, want %q", got, want)
	}

	if err := restore(); err != nil {
		t.Fatal(err)
	}
	if got := read(t, dir); !maps.Equal(got, files) {
		t.Errorf("restored: %q, want %q", got, files)
	}

	// Only kept files: no wrappers, so no wrapper file (its import would be
	// unused).
	if _, err := asCodeDir(dir, []string{"tagged_test.go"}); err != nil {
		t.Fatal(err)
	}
	if _, ok := read(t, dir)["zz_todd_test.go"]; ok {
		t.Error("a wrapper file without wrappers")
	}

	broken := t.TempDir()
	if err := os.WriteFile(filepath.Join(broken, "x_test.go"), []byte("package"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := asCodeDir(broken, []string{"x_test.go"}); err == nil {
		t.Error("a test file that does not parse: want an error")
	}
}

// read is every file in dir by name.
func read(t *testing.T, dir string) map[string]string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for _, e := range entries {
		b, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		out[e.Name()] = string(b)
	}
	return out
}

// A file that must stay a test file keeps its tests; only its package
// clause changes: under a build constraint a wrapper could call a test that
// is not built, and examples run only from test files.
func TestAsCodeKeeps(t *testing.T) {
	for name, src := range map[string]string{
		"build constraint": "//go:build php\n\npackage calc_test\n\nimport \"testing\"\n\nfunc TestPHP(t *testing.T) {}\n",
		"example":          "package calc_test\n\nimport \"fmt\"\n\nfunc ExampleAdd() {\n\tfmt.Println(5)\n\t// Output: 5\n}\n",
	} {
		out, wrappers, keep, err := asCode([]byte(src))
		want := strings.Replace(src, "package calc_test", "package calc", 1)
		if err != nil || !keep || string(out) != want || wrappers != nil {
			t.Errorf("%s: asCode = %q, %q, %v; want %q, no wrappers", name, out, wrappers, err, want)
		}
	}
}

// A unit runs with the environment it inherits plus coverage: flags the
// project sets in GOFLAGS (e.g. -buildvcs=false for builds in TestMain)
// stay (#118).
func TestCoverEnvKeepsInheritedGoflags(t *testing.T) {
	t.Setenv("GOFLAGS", "-buildvcs=false")

	env := coverEnv("/cov")

	if !slices.Contains(env, "GOFLAGS=-buildvcs=false -cover") {
		t.Errorf("GOFLAGS should keep the inherited flags and add -cover: %q", env)
	}
	if !slices.Contains(env, "GOCOVERDIR=/cov") {
		t.Errorf("GOCOVERDIR should be the unit's dir: %q", env)
	}
}

// A unit's run is timed (#396): pass 2 derives its limits from it. The test
// binary here only sleeps.
func TestRanTimesTheUnit(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "slow.test")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\nsleep 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	u := &unit{Package: "example.com/calc", Test: "TestSlow", dir: t.TempDir(), binary: bin}

	_ = ran(u, filepath.Join(t.TempDir(), "cov"), "1m", nil) // no counters: reading them fails after the run

	if u.Elapsed.Seconds() < 1 {
		t.Errorf("elapsed %v, want at least the binary's 1 s sleep", u.Elapsed)
	}
}
