package cached

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/staleness"
)

// A new production file that imports a path no old production file of its
// dir imports may link a new package, whose init runs: the imports changed,
// and the dependency tree tells whether the links did (Q66, #720). A cache
// without declarations knows no old import. An old file's imports are its
// shape's.
func TestImportsChangedByNewFile(t *testing.T) {
	strings := lang.Decl{Source: "import \"strings\"", Addable: true, Import: "strings"}
	mul := lang.Decl{Source: "func Mul(a, b int) int { return a * b }", Addable: true}
	for _, c := range []struct {
		name    string
		old     map[string][]lang.Decl
		file    string
		decls   []lang.Decl
		changed bool
	}{
		{"an import its dir has", map[string][]lang.Decl{"calc.go": {strings, mul}}, "extra.go", []lang.Decl{strings, mul}, false},
		{"a new import", map[string][]lang.Decl{"calc.go": {strings}}, "extra.go", []lang.Decl{{Source: "import \"net/http\"", Addable: true, Import: "net/http"}}, true},
		{"an import only another dir has", map[string][]lang.Decl{"calc.go": {strings}}, "sub/extra.go", []lang.Decl{strings}, true},
		{"no import, a cache without declarations", nil, "extra.go", []lang.Decl{mul}, false},
		{"an old file, its imports as before", map[string][]lang.Decl{"calc.go": {strings}}, "calc.go", []lang.Decl{{Source: "import \"net/http\"", Addable: true, Import: "net/http"}}, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			old := keptOfCalc()
			old.Tree.Decls = c.old
			now := keptOfCalc().Tree
			if _, ok := now.Shapes[c.file]; !ok {
				now.Files[c.file] = "x1"
				now.Shapes[c.file] = lang.Shape{Skeleton: "s9", Imports: "i9"}
			}
			now.Decls = map[string][]lang.Decl{c.file: c.decls}

			if got := staleness.ImportsChanged(old, now); got != c.changed {
				t.Errorf("got %v, want %v", got, c.changed)
			}
		})
	}
}
