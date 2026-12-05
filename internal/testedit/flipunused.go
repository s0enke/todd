package testedit

import (
	"os"
	"path/filepath"

	"github.com/s0enke/todd/internal/lang"
)

// FlipUnused: the edit to the test file file only gives old test types methods
// that cause no interface flip (noflip: the types the flip analysis proved gain
// no interface) and that no test in the dir names, so it runs nothing (#1054).
// A methoded type the analysis left out (it flips, or it could not tell) or any
// other changed decl keeps the edit a judged change. The added method names,
// with any other added names, are searched against the dir's test files as
// UnusedAddition searches an addition's names.
func FlipUnused(l lang.Language, root, file, content string, noflip map[string]bool) bool {
	old, _ := os.ReadFile(filepath.Join(root, file))
	e, _ := Changes(l, old, []byte(content))
	if len(e.Methoded) == 0 {
		return false
	}
	names := append([]string{}, e.Added...)
	for _, d := range e.Decls {
		methods, methoded := e.Methoded[d]
		if !methoded || !noflip[d] {
			return false
		}
		names = append(names, methods...)
	}
	if len(e.Helpers) != 0 {
		return false
	}
	was, _ := l.Tests(old)
	now, _ := l.Tests([]byte(content))
	if len(now) != len(was) {
		return false
	}
	for name, src := range was {
		if now[name] != src {
			return false
		}
	}
	dir := filepath.Dir(file)
	files := map[string][]byte{}
	entries, _ := os.ReadDir(filepath.Join(root, dir))
	for _, entry := range entries {
		if f := filepath.Join(dir, entry.Name()); l.Classify(f) == lang.Test {
			files[f], _ = os.ReadFile(filepath.Join(root, f))
		}
	}
	tests, helpers, whole, err := l.(lang.Additive).Mentions(files, names)
	return err == nil && len(tests) == 0 && len(helpers) == 0 && !whole
}
