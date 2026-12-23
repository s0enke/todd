package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// A test that reaches os.Exit(0) fails its unit, as under `go test` and in
// the mutation wrapper (#1790): the unit's result stands for their
// unmutated run.
func TestRanFailsATestThatExitsWithZero(t *testing.T) {
	dir := t.TempDir()
	for name, content := range map[string]string{
		"go.mod":       "module example.com/calc\n\ngo 1.24\n",
		"calc_test.go": "package calc\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n\nfunc TestExits(t *testing.T) { os.Exit(0) }\n\nfunc TestPasses(t *testing.T) {}\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	bin := filepath.Join(t.TempDir(), "calc.test")
	build := exec.Command("go", "test", "-c", "-cover", "-o", bin, ".")
	build.Dir = dir
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	for test, failed := range map[string]bool{"TestExits": true, "TestPasses": false} {
		u := &unit{Package: "example.com/calc", Test: test, dir: dir, binary: bin}

		if err := ran(u, filepath.Join(t.TempDir(), "cov"), "1m", nil); err != nil {
			t.Fatal(err)
		}

		if u.Failed != failed {
			t.Errorf("%s: failed %v, want %v; output %q", test, u.Failed, failed, u.Output)
		}
	}
}
