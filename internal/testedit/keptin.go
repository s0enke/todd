package testedit

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// OldTestsKeptIn is OldTestsKept with c, which lists what the package's
// tests link before the edit (#985).
func OldTestsKeptIn(l lang.Language, c runner.Config, root, file, content string) (kept bool, problem string) {
	if _, err := os.Stat(filepath.Join(root, file)); !errors.Is(err, os.ErrNotExist) {
		return OldTestsKept(l, root, file, content)
	}
	return newOnlyAddsIn(l, c, root, file, content), ""
}

// newOnlyAddsIn is newOnlyAdds, but an import may be of anything the
// package's tests link before the edit (Q95, #985): its init runs for the
// old tests already. The list runs only when that is what newOnlyAdds
// misses; one that fails or doesn't read lets nothing in.
func newOnlyAddsIn(l lang.Language, c runner.Config, root, file, content string) bool {
	if newOnlyAdds(l, root, file, content) {
		return true
	}
	d, ok := l.(declarer)
	t, listed := l.(lang.TestDepser)
	if !ok || !listed {
		return false
	}
	is, _ := d.Decls([]byte(content)) // does not parse: none, so not only adds
	any := map[string]bool{}
	for _, x := range is {
		any[x.Import] = true
	}
	if !covcache.NewOnlyAdds(is, any) {
		return false // not for an import: no list lets it in
	}
	stdout, exit, _, _ := c.Run(root, c.TestTimeout, l.DepsCommand()) // root is the tree before the edit; a run that errs has no stdout, so no deps
	if exit != 0 {
		return false
	}
	deps, err := t.TestDeps(stdout, filepath.Dir(file))
	return err == nil && covcache.NewOnlyAdds(is, deps)
}
