package main

import (
	"bytes"
	"slices"
	"testing"
)

// A test file becomes code coverage instruments (#224, research
// coverage-of-test-files.md §3): one package, its tests renamed and called
// from wrappers, every line where it was so blocks map back 1:1.
func TestAsCode(t *testing.T) {
	src := "package calc_test\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tcheck(t, 2+3, 5)\n}\n\nfunc check(t *testing.T, got, want int) {\n\tif got != want {\n\t\tt.Fatal(got)\n\t}\n}\n"
	want := "package calc\n\nimport \"testing\"\n\nfunc covTestAdd(t *testing.T) {\n\tcheck(t, 2+3, 5)\n}\n\nfunc check(t *testing.T, got, want int) {\n\tif got != want {\n\t\tt.Fatal(got)\n\t}\n}\n"

	out, wrappers, err := asCode([]byte(src))

	if err != nil || string(out) != want {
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
	_, wrappers, _ = asCode([]byte(kinds))
	if !slices.Equal(wrappers, []string{"func BenchmarkAdd(b *testing.B) { covBenchmarkAdd(b) }", "func FuzzAdd(f *testing.F) { covFuzzAdd(f) }", "func Test(t *testing.T) { covTest(t) }"}) {
		t.Errorf("wrappers = %q", wrappers)
	}

	// A method is no test, whatever its name.
	method := "package calc_test\n\ntype suite struct{}\n\nfunc (suite) TestAdd() {}\n"
	if out, wrappers, _ := asCode([]byte(method)); !bytes.Contains(out, []byte("func (suite) TestAdd()")) || len(wrappers) != 0 {
		t.Errorf("a method was taken for a test: %q, %q", out, wrappers)
	}
	if _, _, err := asCode([]byte("package")); err == nil {
		t.Error("a file that does not parse: want an error")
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
