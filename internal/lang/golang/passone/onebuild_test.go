package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// switchedRun runs one switched mutant against the one-build binary in its dir
// (#1118): it sets TODD_MUTANT so the switches select this mutant, passes the
// mutant's own -run patterns and limit, and reads the run's outcome as a
// verdict.
func TestSwitchedRun(t *testing.T) {
	var gotDir, gotBin string
	var gotEnv, gotArgs []string
	var gotLimit time.Duration
	run := func(dir string, limit time.Duration, env []string, bin string, args ...string) outcome {
		gotDir, gotLimit, gotEnv, gotBin, gotArgs = dir, limit, env, bin, args
		return outcome{exited: true, code: 1}
	}
	m := mutant{N: 5, Tests: []string{"TestX"}, Runs: []string{"^(TestX)$"}, LimitMs: 2000}

	got := switchedRun("calc", "bin", m, run)

	if got != "killed" {
		t.Errorf("verdict = %q, want killed", got)
	}
	if gotDir != "calc" || gotBin != "bin" {
		t.Errorf("ran dir %q bin %q; want calc, bin", gotDir, gotBin)
	}
	if !slices.Contains(gotEnv, "TODD_MUTANT=5") {
		t.Errorf("env = %v; want TODD_MUTANT=5 set", gotEnv)
	}
	if gotLimit != 2*time.Second {
		t.Errorf("limit = %v; want 2s", gotLimit)
	}
	if !slices.Contains(gotArgs, "-test.run=^(TestX)$") || !slices.Contains(gotArgs, "-test.failfast") {
		t.Errorf("args = %v; want the selection and failfast", gotArgs)
	}
}

// A mutant whose plan carries todd's -run patterns (#1148) runs once per
// pattern, as todd's units run of the same tests does: the first run that does
// not pass decides it. A mutant planned against TestA/x and TestB/y is not
// killed by TestA/y, which a single cross-level pattern would also run.
func TestSwitchedRunPatterns(t *testing.T) {
	a, b := "^(TestA)$/^(x)$", "^(TestB)$/^(y)$"
	for _, tc := range []struct {
		name     string
		outcomes map[string]outcome // by pattern; any other passes
		want     string
		ran      []string
	}{
		{"none fails", map[string]outcome{"^(TestA)$/^(y)$": {exited: true, code: 1}}, "escaped", []string{a, b}},
		{"the second fails", map[string]outcome{b: {exited: true, code: 1}}, "killed", []string{a, b}},
		{"the first fails", map[string]outcome{a: {exited: true, code: 1}}, "killed", []string{a}},
		{"the first times out", map[string]outcome{a: {timedOut: true}}, "timedout", []string{a}},
	} {
		var ran []string
		run := func(_ string, _ time.Duration, _ []string, _ string, args ...string) outcome {
			p := strings.TrimPrefix(args[0], "-test.run=")
			ran = append(ran, p)
			if o, ok := tc.outcomes[p]; ok {
				return o
			}
			return outcome{exited: true}
		}

		got := switchedRun("calc", "bin", mutant{N: 1, Tests: []string{"TestA/x", "TestB/y"}, Runs: []string{a, b}, LimitMs: 1000}, run)

		if got != tc.want || !slices.Equal(ran, tc.ran) {
			t.Errorf("%s: verdict %q after runs %q; want %q after %q", tc.name, got, ran, tc.want, tc.ran)
		}
	}
}

// oneBuild switches the plan's mutants into the package and builds it once
// (#1118): a switchable mutant stays in the switched set, one the planner
// cannot switch (here a package-level const) drops out to its own build, and
// the single build runs over an overlay that folds the switches into the source
// and adds a toddMutant variable the switches read. The build step is injected,
// so this test fakes the slow go build and exercises only the real assembly.
func TestOneBuild(t *testing.T) {
	dir := t.TempDir()
	orig := "package calc\n\nfunc Sign(n int) int {\n\tif n > 0 {\n\t\treturn 1\n\t}\n\treturn 0\n}\n\nconst Max = 100\n"
	swOverlay := "package calc\n\nfunc Sign(n int) int {\n\tif n >= 0 {\n\t\treturn 1\n\t}\n\treturn 0\n}\n\nconst Max = 100\n"
	constOverlay := "package calc\n\nfunc Sign(n int) int {\n\tif n > 0 {\n\t\treturn 1\n\t}\n\treturn 0\n}\n\nconst Max = 101\n"
	files := map[string]string{
		"calc/calc.go":                  orig,
		".todd-passone/overlays/1.go":   swOverlay,
		".todd-passone/overlays/1.json": `{"Replace":{"calc/calc.go":".todd-passone/overlays/1.go"}}`,
		".todd-passone/overlays/2.go":   constOverlay,
		".todd-passone/overlays/2.json": `{"Replace":{"calc/calc.go":".todd-passone/overlays/2.go"}}`,
	}
	for name, content := range files {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(dir)

	var builds int
	var overlayPath string
	build := func(overlay, out string) string {
		builds++
		overlayPath = overlay
		return ""
	}
	switched, failed := oneBuild(dir, "calc", []mutant{{N: 1, ID: "a"}, {N: 2, ID: "b"}}, build)

	if failed {
		t.Error("the fake build succeeded, but oneBuild reported it failed")
	}
	if builds != 1 {
		t.Errorf("the package built %d times, want once", builds)
	}
	if !switched[1] || switched[2] {
		t.Errorf("switched = %v; want mutant 1 switched and 2 (a const) fallen back", switched)
	}

	var ov struct{ Replace map[string]string }
	b, err := os.ReadFile(overlayPath)
	if err != nil {
		t.Fatalf("overlay %q: %v", overlayPath, err)
	}
	if err := json.Unmarshal(b, &ov); err != nil {
		t.Fatalf("overlay %q: %v", b, err)
	}
	sw, ok := ov.Replace["calc/calc.go"]
	if !ok {
		t.Fatalf("overlay Replace %v; want calc/calc.go switched", ov.Replace)
	}
	src, err := os.ReadFile(sw)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(src), "toddMutant") {
		t.Errorf("switched calc.go does not read toddMutant:\n%s", src)
	}
	mv, ok := ov.Replace[filepath.Join("calc", "toddmutant.go")]
	if !ok {
		t.Fatalf("overlay Replace %v; want a toddmutant.go added to the package", ov.Replace)
	}
	if b, err := os.ReadFile(mv); err != nil || !strings.Contains(string(b), "package calc") || !strings.Contains(string(b), "toddMutant") {
		t.Errorf("toddmutant.go = %q (err %v); want it declare package calc and toddMutant", b, err)
	}
}

// oneBuild reads each original file the way go reads an overlay key: relative
// to the working directory, or as an absolute path (#1118). Here the key is
// absolute, so the switchable comparison folds in only when oneBuild finds the
// original at that path rather than joining it onto the root.
func TestOneBuildAbsoluteKey(t *testing.T) {
	dir := t.TempDir()
	absKey := filepath.Join(dir, "calc", "calc.go")
	ov, err := json.Marshal(struct{ Replace map[string]string }{map[string]string{absKey: ".todd-passone/overlays/1.go"}})
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		"calc/calc.go":                  "package calc\n\nfunc Positive(n int) bool { return n > 0 }\n",
		".todd-passone/overlays/1.go":   "package calc\n\nfunc Positive(n int) bool { return n >= 0 }\n",
		".todd-passone/overlays/1.json": string(ov),
	}
	for name, content := range files {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(dir)

	build := func(overlay, out string) string { return "" }
	switched, failed := oneBuild(dir, "calc", []mutant{{N: 1, ID: "a"}}, build)

	if failed {
		t.Error("the fake build succeeded, but oneBuild reported it failed")
	}
	if !switched[1] {
		t.Errorf("switched = %v; want the mutant switched, its original read at the absolute key", switched)
	}
}

// packageName reads the package clause of a source file; junk that does not
// parse yields the empty string rather than a panic.
func TestPackageName(t *testing.T) {
	if got := packageName([]byte("package calc\n\nfunc F() {}\n")); got != "calc" {
		t.Errorf("packageName = %q, want calc", got)
	}
	if got := packageName([]byte("not go source")); got != "" {
		t.Errorf("packageName of junk = %q, want empty", got)
	}
}
