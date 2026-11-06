package golang

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// The mutation tool first runs every test of the package once, unmutated:
// a test slower than the affected ones must not fail that run (#309). Each
// mutant's timeout follows from that run, none is fixed. A real run of the
// pinned tool, moved here from internal/check (#420).
func TestMutationBaselineOutlastsPerMutant(t *testing.T) {
	t.Setenv("GOFLAGS", "") // not the flags of the run around this test
	t.Setenv("GOCOVERDIR", "")
	root := t.TempDir()
	for name, src := range map[string]string{
		"go.mod":       "module example.com/calc\n\ngo 1.24\n",
		"calc.go":      "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n",
		"calc_test.go": "package calc\n\nimport (\n\t\"testing\"\n\t\"time\"\n)\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n\nfunc TestSlow(t *testing.T) {\n\ttime.Sleep(2 * time.Second)\n}\n",
	} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	argv, report := Go{}.Mutation(".", []string{"Add"})
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Dir = root

	out, err := cmd.CombinedOutput()

	if err != nil {
		t.Fatalf("mutation run: %v\n%s", err, out)
	}
	if _, err := os.Stat(filepath.Join(root, report)); err != nil {
		t.Errorf("no report: %v\n%s", err, out)
	}
}
