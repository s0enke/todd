package testedit_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testedit"
)

// closureGo is Go whose package list is script's output, an import path
// per word ("broken" makes it unreadable), each run logged to the file log.
type closureGo struct {
	golang.Go
	script, log string
}

func (g closureGo) DepsCommand() []string {
	return []string{"sh", "-c", `echo run >> "$0"; ` + g.script, g.log}
}

func (closureGo) TestDeps(stdout []byte, _ string) (map[string]bool, error) {
	deps := map[string]bool{}
	var err error
	for _, p := range strings.Fields(string(stdout)) {
		if p == "broken" {
			err = errors.New("broken")
		}
		deps[p] = true
	}
	return deps, err
}

// A new test file may import what its package's tests link before the
// edit (#985, Q95): its init runs for the old tests already. todd lists
// that only for an import its dir's code doesn't link, the one thing the
// list can let in; a list that fails or doesn't read lets nothing in. An
// old file's edit is OldTestsKept's.
func TestOldTestsKeptIn(t *testing.T) {
	test := "func TestSub(t *testing.T) {}\n"
	linked := "package calc\n\nimport \"testing\"\n\n" + test
	withExec := "package calc\n\nimport (\n\t\"os/exec\"\n\t\"testing\"\n)\n\nfunc run() { _ = exec.Command(\"true\") }\n\n" + test
	for _, c := range []struct {
		name, file, content, script string
		kept, listed                bool
	}{
		{"imports only what its dir links", "sub_test.go", linked, "echo testing", true, false},
		{"an import its tests link", "sub_test.go", withExec, "echo os/exec testing", true, true},
		{"an import its tests don't link", "sub_test.go", withExec, "echo testing", false, true},
		{"an init, with an import its tests link", "sub_test.go", withExec + "\nfunc init() {}\n", "echo os/exec testing", false, false},
		{"a list that fails", "sub_test.go", withExec, "echo os/exec testing; exit 1", false, true},
		{"a list that doesn't read", "sub_test.go", withExec, "echo os/exec testing broken", false, true},
		{"an old file's test changed", "calc_test.go", "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) { t.Log() }\n", "echo testing", false, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			root := t.TempDir()
			for name, content := range map[string]string{
				"calc.go":      "package calc\n\nfunc Add(a, b int) int { return a + b }\n",
				"calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {}\n",
			} {
				if err := os.WriteFile(filepath.Join(root, name), []byte(content), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			log := filepath.Join(t.TempDir(), "log")
			l := closureGo{script: c.script, log: log}

			kept, problem := testedit.OldTestsKeptIn(l, runner.Config{TestTimeout: time.Minute}, root, c.file, c.content)

			b, _ := os.ReadFile(log)
			if kept != c.kept || problem != "" || (len(b) > 0) != c.listed {
				t.Errorf("got %v, problem %q, list runs %q; want %v, listed %v", kept, problem, b, c.kept, c.listed)
			}
		})
	}
}

// unlistedGo is Go that splits declarations but can't list what tests
// link: its TestDeps is hidden.
type unlistedGo struct{ lang.Language }

func (unlistedGo) Decls(src []byte) ([]lang.Decl, error) { return golang.Go{}.Decls(src) }

// An adapter that can't list what tests link lets no new import in (#985).
func TestOldTestsKeptInUnlisted(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "calc_test.go"), []byte("package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	withExec := "package calc\n\nimport (\n\t\"os/exec\"\n\t\"testing\"\n)\n\nfunc run() { _ = exec.Command(\"true\") }\n\nfunc TestSub(t *testing.T) {}\n"

	kept, problem := testedit.OldTestsKeptIn(unlistedGo{golang.Go{}}, runner.Config{TestTimeout: time.Minute}, root, "sub_test.go", withExec)

	if kept || problem != "" {
		t.Errorf("got %v, problem %q; want not kept", kept, problem)
	}
}
