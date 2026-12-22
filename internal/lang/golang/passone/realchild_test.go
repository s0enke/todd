package main

import (
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
)

// realRunner's copy of the tree (#1740) has the switched sources on its disk,
// so a test that builds the program there, or copies its sources and builds
// the copy, detects a mutant and misses an equivalent one. A copy that does
// not build, or whose tests fail with no mutant, is a problem.
func TestRealRunnerChild(t *testing.T) {
	files := map[string]string{
		"go.mod":      "module example.com/prog\n\ngo 1.25\n",
		"cmd/main.go": "package main\n\nimport \"os\"\n\nfunc add(a, b int) int { return a + b }\n\nfunc main() { os.Exit(add(2, 3)) }\n",
		"cmd/main_test.go": `package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func exits5(t *testing.T, dir string) {
	bin := filepath.Join(t.TempDir(), "prog")
	build := exec.Command("go", "build", "-o", bin, ".")
	build.Dir = dir
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	run := exec.Command(bin)
	if _ = run.Run(); run.ProcessState.ExitCode() != 5 {
		t.Errorf("exit %d, want 5", run.ProcessState.ExitCode())
	}
}

func TestBuilds(t *testing.T) { exits5(t, ".") }

func TestCopies(t *testing.T) {
	dir := t.TempDir()
	for from, to := range map[string]string{"../go.mod": "go.mod", "main.go": "main.go"} {
		b, _ := os.ReadFile(from)
		if err := os.WriteFile(filepath.Join(dir, to), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	exits5(t, dir)
}

func TestNotInACopy(t *testing.T) {
	if wd, _ := os.Getwd(); strings.Contains(wd, ".todd-passone") {
		t.Error("in a copy")
	}
}
`,
		".todd-passone/overlays/1.go":   "package main\n\nimport \"os\"\n\nfunc add(a, b int) int { return a - b }\n\nfunc main() { os.Exit(add(2, 3)) }\n",
		".todd-passone/overlays/1.json": `{"Replace":{"cmd/main.go":".todd-passone/overlays/1.go"}}`,
		".todd-passone/overlays/2.go":   "package main\n\nimport \"os\"\n\nfunc add(a, b int) int { return b + a }\n\nfunc main() { os.Exit(add(2, 3)) }\n",
		".todd-passone/overlays/2.json": `{"Replace":{"cmd/main.go":".todd-passone/overlays/2.go"}}`,
	}
	for _, c := range []struct {
		name, run, extra string
		wantProblem      string // a part of it
	}{
		{name: "builds in place", run: "^(TestBuilds)$"},
		{name: "copies the sources", run: "^(TestCopies)$"},
		{name: "red with no mutant", run: "^(TestNotInACopy)$", wantProblem: "fail in the copy of the tree with no mutant"},
		{name: "does not build", run: "^(TestBuilds)$", extra: "package main\n\nvar toddos = 1\n", wantProblem: "toddos"},
	} {
		t.Run(c.name, func(t *testing.T) {
			all := maps.Clone(files)
			if c.extra != "" {
				all["cmd/extra.go"] = c.extra
			}
			root := fixture.Committed(t, all)
			if err := os.MkdirAll(filepath.Join(root, ".todd-passone", "bin"), 0o755); err != nil {
				t.Fatal(err)
			}
			t.Chdir(root)
			rr := realRunner(root)
			var plan []mutant
			for n := range 2 {
				plan = append(plan, mutant{N: n + 1, LimitMs: 60000, ChildRuns: []string{c.run}})
			}
			if fell, out := rr.oneBuildOutput(plan, "cmd"); len(fell) != 0 || out != "" {
				t.Fatalf("one build: fell %v, output %q; want both mutants switched", fell, out)
			}

			start := time.Now()
			problem := rr.tree(plan, "cmd")
			wall := time.Since(start).Milliseconds()

			if !strings.Contains(problem, c.wantProblem) || (problem == "") != (c.wantProblem == "") {
				t.Fatalf("problem %q, want one with %q", problem, c.wantProblem)
			}
			built := c.extra == ""
			checkTreeLine(t, root, problem, built, wall)
			if problem != "" {
				return
			}
			if a, b := rr.child(plan[0], "cmd"), rr.child(plan[1], "cmd"); a != "killed" || b != "escaped" {
				t.Errorf("a - b %s, b + a %s; want killed, escaped", a, b)
			}
			if _, testMs := rr.split(); testMs == 0 {
				t.Error("no test ms for the child's runs")
			}
		})
	}
}

// checkTreeLine checks the progress line of a copy for 2 mutants that took
// wall ms: its problem, and each step's own time, the tests' if it built.
func checkTreeLine(t *testing.T, root string, problem string, built bool, wall int64) {
	var line struct {
		Event, Problem          string
		Mutants                 int
		CopyMs, BuildMs, TestMs *int64
	}
	if err := load(filepath.Join(root, ".todd-passone", "progress.jsonl"), &line); err != nil {
		t.Fatal(err)
	}
	if line.Event != "tree" || line.Mutants != 2 || line.Problem != problem || line.CopyMs == nil || line.BuildMs == nil {
		t.Errorf("progress %+v, want the tree's line for 2 mutants with the copy's and the build's ms and problem %q", line, problem)
	} else if line.TestMs == nil {
		if built {
			t.Error("no testMs, though the copy built")
		}
	} else if sum := *line.CopyMs + *line.BuildMs + *line.TestMs; sum > wall {
		t.Errorf("the steps took %d ms of %d ms; want each step's own time", sum, wall)
	}
}

// A mutated file that is a link gets its switched source in the link's place
// (#1740): what the link names keeps its content, which may lie outside the
// copy.
func TestSwitchTreeLink(t *testing.T) {
	root := fixture.Committed(t, map[string]string{
		"real/calc.go":                  "package calc\n",
		".todd-passone/sw_calc_calc.go": "package calc\n\nvar On = toddMutant == 1\n",
		".todd-passone/sw_overlay.json": `{"Replace":{"calc/calc.go":".todd-passone/sw_calc_calc.go","calc/toddmutant.go":".todd-passone/sw_toddmutant_calc.go"}}`,
	})
	if err := os.Mkdir(filepath.Join(root, "calc"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("../real/calc.go", filepath.Join(root, "calc", "calc.go")); err != nil {
		t.Fatal(err)
	}

	switchTree(root, root)

	if b, _ := os.ReadFile(filepath.Join(root, "real", "calc.go")); string(b) != "package calc\n" {
		t.Errorf("the link's file reads %q; want it unchanged", b)
	}
	if b, _ := os.ReadFile(filepath.Join(root, "calc", "calc.go")); !strings.Contains(string(b), "var toddMutant63616c632e676f, _ =") {
		t.Errorf("calc.go reads %q; want the variable named after the file", b)
	}
	if _, err := os.Stat(filepath.Join(root, "calc", "toddmutant.go")); !os.IsNotExist(err) {
		t.Errorf("toddmutant.go: %v; want none", err)
	}
}

// The copy's run with no mutant takes every child test of the plan at once,
// each pattern one time, under four times the sum of the limits of the mutants
// that add a pattern: its builds find a cold cache (#1740).
func TestTreeRun(t *testing.T) {
	pattern, limit := treeRun([]mutant{
		{LimitMs: 1000, ChildRuns: []string{"^(TestA)$", "^(TestB)$/^(x)$"}},
		{LimitMs: 3000, ChildRuns: []string{"^(TestA)$"}},
		{LimitMs: 2000, ChildRuns: []string{"^(TestC)$"}},
	})
	if want := "^(TestA)$|^(TestB)$/^(x)$|^(TestC)$"; pattern != want || limit != 12*time.Second {
		t.Errorf("got %q under %v, want %q under 12s", pattern, limit, want)
	}
}
