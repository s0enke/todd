package contract

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
)

// A program's test runs it as a child (go run), outside the import graph
// (#194): the units helper counts the child's code in that test's
// coverage, and once the program links a new package, go list's build
// deps say so (Q66). GOFLAGS is cleared, as for the contract rows (#166).
func TestProgramRunAsChildCountsInItsTestsCoverage(t *testing.T) {
	neg := func(imports string) string {
		return "package main\n\nimport (\n\t\"fmt\"\n\t\"os\"\n\t\"strconv\"\n" + imports + ")\n\nfunc main() {\n\ta, _ := strconv.Atoi(os.Args[1])\n\tfmt.Println(-a)\n}\n"
	}
	dir := t.TempDir()
	files := map[string]string{
		"go.mod":          "module example.com/calc\n\ngo 1.24\n",
		"cmd/neg/main.go": neg(""),
		"lib/lib.go":      "package lib\n\nfunc init() {}\n",
		"neg_test.go":     "package calc\n\nimport (\n\t\"os/exec\"\n\t\"testing\"\n)\n\nfunc TestNegBinary(t *testing.T) {\n\tout, err := exec.Command(\"go\", \"run\", \"./cmd/neg\", \"3\").Output()\n\tif err != nil || string(out) != \"-3\\n\" {\n\t\tt.Fatalf(\"got %q (%v), want -3\", out, err)\n\t}\n}\n",
	}
	a := golang.Go{}.Units(time.Minute, nil)
	for name, content := range a.Files {
		files[name] = string(content)
	}
	for name, content := range files {
		write(t, filepath.Join(dir, name), content)
	}
	e := runner.Exec{ExecPrefix: os.Getenv("TODD_EXEC"), Env: []string{"GOFLAGS="}, Stdin: a.Stdin}

	out, exit, _, err := e.Run(dir, 5*time.Minute, a.Argv)
	if err != nil || exit != 0 {
		t.Fatalf("units helper: exit %d (%v)\n%s", exit, err, out)
	}
	m, err := golang.Go{}.ParseUnits(out)
	if err != nil {
		t.Fatal(err)
	}
	var ran []string
	for _, u := range m.Units {
		if u.Test == "TestNegBinary" {
			for _, b := range u.Ran {
				ran = append(ran, b.File)
			}
		}
	}
	if !slices.Contains(ran, "cmd/neg/main.go") {
		t.Errorf("TestNegBinary ran %q, want cmd/neg/main.go among them", ran)
	}

	write(t, filepath.Join(dir, "cmd/neg/main.go"), neg("\n\t_ \"example.com/calc/lib\"\n"))
	out, exit, _, err = e.Run(dir, 5*time.Minute, golang.Go{}.DepsCommand())
	if err != nil || exit != 0 {
		t.Fatalf("deps: exit %d (%v)\n%s", exit, err, out)
	}
	deps, err := golang.Go{}.ParseBuildDeps(out)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(deps["example.com/calc/cmd/neg"], "example.com/calc/lib") {
		t.Errorf("cmd/neg links %q, want example.com/calc/lib among them", deps["example.com/calc/cmd/neg"])
	}
}

// write writes content to path, making its dir.
func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
