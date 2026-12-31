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

// A file a package embeds (//go:embed) is listed in the coverage map's
// Unseen, by its path from the module root (#118): a test may run a copy
// of it where coverage cannot see, so its mutants meet the whole test run.
// GOFLAGS is cleared, as for the contract rows (#166).
func TestEmbeddedFileListed(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"go.mod":          "module example.com/calc\n\ngo 1.24\n",
		"cmd/neg/main.go": "package main\n\nfunc main() {}\n",
		"neg.go":          "package calc\n\nimport _ \"embed\"\n\n//go:embed cmd/neg/main.go\nvar NegSrc []byte\n",
		"neg_test.go":     "package calc\n\nimport \"testing\"\n\nfunc TestNegSrc(t *testing.T) {\n\tif len(NegSrc) == 0 {\n\t\tt.Fatal(\"empty\")\n\t}\n}\n",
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
	if !slices.Equal(m.Unseen, []string{"cmd/neg/main.go"}) {
		t.Errorf("embedded %q, want [cmd/neg/main.go]", m.Unseen)
	}
}
