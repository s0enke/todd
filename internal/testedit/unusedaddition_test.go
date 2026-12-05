package testedit_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/testedit"
)

// UnusedAddition is true when the edit to the test file only adds test code
// (helpers, types, consts) that no test in its package names, so it runs
// nothing (#1052). The added code is searched against the dir's test files
// as they are on disk (the edited file pre-edit): the names can be reached
// only by old code or by other added code, and no test is added or changed,
// so a name found there is an existing use (a red-before edit), not a no-op.
// A changed old test, a new test, a non-add change, a missing file, a parse
// error or a Mentions error is not the shortcut.
func TestUnusedAddition(t *testing.T) {
	const prod = "package calc\n\nfunc Add(a, b int) int { return a + b }\n"
	const old = "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) { _ = Add(1, 2) }\n"
	const helper = "func near() int { return 1 }\n"
	for _, c := range []struct {
		name     string
		file     string // the edited file; "" means calc_test.go
		siblings map[string]string
		content  string
		want     bool
	}{
		{"a lone added helper", "", nil, old + "\n" + helper, true},
		{"an added type and const", "", nil, old + "\ntype box struct{}\n\nconst unit = 1\n", true},
		{"B uses A, both added", "", nil, old + "\nfunc a() int { return 1 }\n\nfunc b() int { return a() }\n", true},
		{"nothing added", "", nil, old, false},
		{"a non-add change", "", nil, strings.Replace(old, "import \"testing\"", "import (\n\t_ \"embed\"\n\t\"testing\"\n)", 1), false},
		{"a new file", "new_test.go", nil, old + "\n" + helper, false},
		{"a helper added and an old test changed", "", nil, strings.Replace(old, "Add(1, 2)", "Add(2, 2)", 1) + "\n" + helper, false},
		{"a helper and a new test added", "", nil, old + "\n" + helper + "\nfunc TestSub(t *testing.T) { _ = Add(1, 1) }\n", false},
		{"new content does not parse", "", nil, "package calc\nfunc {\n", false},
		{"a sibling test calls the added helper", "", map[string]string{"more_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestMore(t *testing.T) { _ = near() }\n"}, old + "\n" + helper, false},
		{"a sibling helper calls the added helper", "", map[string]string{"more_test.go": "package calc\n\nfunc other() int { return near() }\n"}, old + "\n" + helper, false},
		{"a sibling init calls the added helper", "", map[string]string{"init_test.go": "package calc\n\nfunc init() { _ = near() }\n"}, old + "\n" + helper, false},
		{"a sibling does not parse", "", map[string]string{"bad_test.go": "package calc\nfunc {\n"}, old + "\n" + helper, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			root := t.TempDir()
			write := map[string]string{"calc.go": prod, "calc_test.go": old}
			for n, s := range c.siblings {
				write[n] = s
			}
			for n, s := range write {
				if err := os.WriteFile(filepath.Join(root, n), []byte(s), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			file := c.file
			if file == "" {
				file = "calc_test.go"
			}
			if got := testedit.UnusedAddition(golang.Go{}, root, file, c.content); got != c.want {
				t.Errorf("UnusedAddition = %v, want %v", got, c.want)
			}
		})
	}
}
