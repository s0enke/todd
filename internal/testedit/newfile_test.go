package testedit_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/testedit"
)

// A new test file keeps every old test when it only adds what no old test
// can use (#165, Q95), as an edit to an old file does: no init or
// TestMain, no var (its initializer may run code), a method only on a type
// it adds itself, an import only of what its dir's code links already.
func TestOldTestsKeptNewFile(t *testing.T) {
	head := "package calc\n\nimport \"testing\"\n\n"
	test := "func TestSub(t *testing.T) {}\n"
	for _, c := range []struct {
		name, content string
		want          bool
	}{
		{"only a test", head + test, true},
		{"its own type with a method", head + "type pair struct{}\n\nfunc (pair) String() string { return \"\" }\n\n" + test, true},
		{"an init", head + "func init() {}\n\n" + test, false},
		{"a TestMain", head + "func TestMain(m *testing.M) { m.Run() }\n\n" + test, false},
		{"a var that runs code", head + "var _ = Add(1, 2)\n\n" + test, false},
		{"a method on an old type", head + "func (T) String() string { return \"\" }\n\n" + test, false},
		{"an import its dir doesn't link", "package calc\n\nimport (\n\t\"os/exec\"\n\t\"testing\"\n)\n\nfunc run() { _ = exec.Command(\"true\") }\n\n" + test, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			root := t.TempDir()
			for name, content := range map[string]string{
				"calc.go":      "package calc\n\ntype T struct{}\n\nfunc Add(a, b int) int { return a + b }\n",
				"calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {}\n",
			} {
				if err := os.WriteFile(filepath.Join(root, name), []byte(content), 0o644); err != nil {
					t.Fatal(err)
				}
			}

			kept, problem := testedit.OldTestsKept(golang.Go{}, root, "sub_test.go", c.content)

			if kept != c.want || problem != "" {
				t.Errorf("got %v, problem %q; want %v", kept, problem, c.want)
			}
		})
	}
}
