package passone

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
)

// The helper puts no mutant into a program that a test builds and runs (Q147):
// the mutant of a constant of that program survives the test. It is not
// unconfirmed (#2019), which would cost it a run of its own and keep the
// report out of the store. GOFLAGS is cleared, as for the contract rows (#166).
func TestMutantOfABuiltProgramSurvives(t *testing.T) {
	t.Parallel()
	program := "package main\n\nimport (\n\t\"fmt\"\n\t\"os\"\n\t\"strconv\"\n)\n\nconst factor = 2\n\nfunc main() {\n\ta, _ := strconv.Atoi(os.Args[1])\n\tfmt.Println(a * factor)\n}\n"
	root := t.TempDir()
	fixture.WriteFiles(t, root, map[string]string{
		"go.mod":             "module example.com/calc\n\ngo 1.24\n",
		"cmd/double/main.go": program,
		"double_test.go":     "package calc\n\nimport (\n\t\"os/exec\"\n\t\"testing\"\n)\n\nfunc TestDoubleBinary(t *testing.T) {\n\tout, err := exec.Command(\"go\", \"run\", \"./cmd/double\", \"3\").Output()\n\tif err != nil || string(out) != \"6\\n\" {\n\t\tt.Fatalf(\"got %q (%v), want 6\", out, err)\n\t}\n}\n",
	})
	m := lang.Mutant{File: "cmd/double/main.go", Line: 9, Mutator: "numbers/incrementer", Diff: "-const factor = 2\n+const factor = 3\n", ID: "m1"}
	helper := golang.Go{}.PassOneFor(lang.PassOneRun{
		Mutants:  []lang.PassOneMutant{{Mutant: m, Tests: []string{"TestDoubleBinary"}}},
		Limit:    time.Minute,
		CPULimit: time.Minute,
		Mutated:  map[string]string{m.ID: strings.Replace(program, "factor = 2", "factor = 3", 1)},
	})
	files := map[string]string{}
	for name, content := range helper.(interface {
		MutationFiles(pkg string, funcs []string) map[string][]byte
	}).MutationFiles(".", nil) {
		files[name] = string(content)
	}
	fixture.WriteFiles(t, root, files)

	argv, _ := helper.Mutation(".", nil)
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Dir, cmd.Env = root, append(os.Environ(), "GOFLAGS=")
	cmd.Stdin = bytes.NewReader(helper.(interface {
		MutationStdin(pkg string, funcs []string) []byte
	}).MutationStdin(".", nil))
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("helper: %v\n%s%s", err, out, stderr.Bytes())
	}
	lines := bytes.Split(bytes.TrimSpace(out), []byte("\n"))
	var event struct{ Report json.RawMessage }
	if err := json.Unmarshal(lines[len(lines)-1], &event); err != nil {
		t.Fatalf("stdout %q: %v; want the report as its last line", out, err)
	}

	survived, err := golang.Go{}.ParseSurvivors(event.Report)
	if err != nil || !slices.Equal(survived, []lang.Mutant{m}) {
		t.Errorf("survived %v, %v; want the constant's mutant\n%s", survived, err, event.Report)
	}
}
