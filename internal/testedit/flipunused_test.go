package testedit_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/testedit"
)

// FlipUnused is true when the edit only gives old test types methods that the
// flip analysis proved cause no interface flip (noflip) and that no test in the
// dir names, so the edit runs nothing (#1054). A methoded type the analysis
// left out (it flips, or it could not tell), any other changed decl, a changed
// or added test, a changed old helper, or any caller of an added name keeps the
// edit a judged change.
func TestFlipUnused(t *testing.T) {
	const prod = "package calc\n\nfunc Add(a, b int) int { return a + b }\n"
	const old = "package calc\n\nimport \"testing\"\n\ntype fake struct{}\n\nconst unit = 1\n\nfunc (fake) do() {}\n\nfunc TestAdd(t *testing.T) { _ = Add(unit, 2); _ = fake{} }\n"
	const method = "\nfunc (fake) more() {}\n"
	const helper = "\nfunc near() int { return 1 }\n"
	for _, c := range []struct {
		name     string
		siblings map[string]string
		content  string
		noflip   map[string]bool
		want     bool
	}{
		{"a method proven not to flip, no caller", nil, old + method, map[string]bool{"fake": true}, true},
		{"a method the analysis left out", nil, old + method, map[string]bool{}, false},
		{"a method and an unused helper", nil, old + method + helper, map[string]bool{"fake": true}, true},
		{"no method, a lone helper", nil, old + helper, nil, false},
		{"another decl changed too", nil, strings.Replace(old, "const unit = 1", "const unit = 2", 1) + method, map[string]bool{"fake": true}, false},
		{"an old helper changed too", nil, strings.Replace(old, "func (fake) do() {}", "func (fake) do() { _ = 1 }", 1) + method, map[string]bool{"fake": true}, false},
		{"an old test changed", nil, strings.Replace(old, "Add(unit, 2)", "Add(unit, 3)", 1) + method, map[string]bool{"fake": true}, false},
		{"a new test added", nil, old + method + "\nfunc TestNew(t *testing.T) {}\n", map[string]bool{"fake": true}, false},
		{"a sibling test calls the method", map[string]string{"more_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestMore(t *testing.T) { _ = fake{}.more() }\n"}, old + method, map[string]bool{"fake": true}, false},
		{"a sibling helper calls the added helper", map[string]string{"more_test.go": "package calc\n\nfunc other() int { return near() }\n"}, old + method + helper, map[string]bool{"fake": true}, false},
		{"a sibling init calls the method", map[string]string{"init_test.go": "package calc\n\nfunc init() { var f fake; f.more() }\n"}, old + method, map[string]bool{"fake": true}, false},
		{"a sibling does not parse", map[string]string{"bad_test.go": "package calc\nfunc {\n"}, old + method, map[string]bool{"fake": true}, false},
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
			if got := testedit.FlipUnused(golang.Go{}, root, "calc_test.go", c.content, c.noflip); got != c.want {
				t.Errorf("FlipUnused = %v, want %v", got, c.want)
			}
		})
	}
}
