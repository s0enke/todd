package git

import (
	"maps"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// The adapter matches patterns as git's --exclude-from does, not pattern by
// pattern (#1085): a trailing space is trimmed, a # line is a comment, a
// blank line matches nothing, a dir/* with a later !dir/keep re-includes
// keep, and a gitignored file a pattern lists is listed (Q78).
func TestAdapterIgnoredByGitSyntax(t *testing.T) {
	root := fixture.Committed(t, map[string]string{
		".gitignore":  "*.log\n",
		"calc.go":     "p\n",
		"#x":          "p\n",
		"gen/a.go":    "p\n",
		"gen/keep.go": "p\n",
		"main.go":     "p\n",
	})
	fixture.WriteFile(t, filepath.Join(root, "run.log"), "gitignored\n")

	got := Adapter{}.IgnoredBy(root, "calc.go \n#x\ngen/*\n!gen/keep.go\n\n*.log\n")

	if want := map[string]bool{"calc.go": true, "gen/a.go": true, "run.log": true}; !maps.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
