package contract

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
)

// A removal's broken tests are the units of a real coverage run that ran a
// line Go's Deleter names deleted (#1000, #1035): deleting Rate names
// TestFeeFree, which called it, not TestFee.
func TestRemovalRanDeletedLines(t *testing.T) {
	dir := t.TempDir()
	const fee = "package fee\n\nfunc Fee(n int) int {\n\treturn n / 10\n}\n\nfunc Rate() int {\n\treturn 7\n}\n"
	files := map[string]string{
		"go.mod":      "module example.com/fee\n\ngo 1.24\n",
		"fee.go":      fee,
		"fee_test.go": "package fee\n\nimport \"testing\"\n\nfunc TestFee(t *testing.T) {\n\tif Fee(50) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n\nfunc TestFeeFree(t *testing.T) {\n\tif Rate() != 7 {\n\t\tt.Fatal(\"want 7\")\n\t}\n}\n",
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
	deleted, ok := golang.Go{}.Deleted([]byte(fee), []byte(strings.Replace(fee, "\nfunc Rate() int {\n\treturn 7\n}\n", "", 1)))
	if !ok {
		t.Fatal("deleting Rate is no deletion")
	}

	ran := covermap.RanLines(m.Units, "fee.go", deleted)

	var tests []string
	for u := range ran {
		tests = append(tests, u[1])
	}
	if len(tests) != 1 || tests[0] != "TestFeeFree" {
		t.Errorf("units that ran a deleted line: %v, want only TestFeeFree", tests)
	}
}
