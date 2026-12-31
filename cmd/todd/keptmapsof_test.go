package main

import (
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/php"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/testrun/cached"
)

// The clones of a project share the file store's maps (#2081). A map does not
// say what is installed in a vendor folder (Q78), so an adapter with one keeps
// the maps of each clone apart, as a root without a project does. Each store is
// the file store: another one would lose the maps when the process of the hook
// ends (#1727).
func TestKeptMapsOfAProject(t *testing.T) {
	for name, c := range map[string]struct {
		l       lang.Language
		project string
		want    testrun.KeptMaps
	}{
		"a project":               {toy.Toy{}, "roots:", cached.Files{Project: "roots:"}},
		"no repository":           {toy.Toy{}, "", cached.Files{}},
		"a vendor folder":         {fixture.Vendoring{Language: toy.Toy{}}, "roots:", cached.Files{}},
		"PHP":                     {php.PHP{}, "roots:", cached.Files{}},
		"no language, no project": {nil, "", cached.Files{}},
	} {
		if got := keptMapsOf(c.l, runner.Config{Project: c.project}); got != c.want {
			t.Errorf("%s: the store is %#v, want %#v", name, got, c.want)
		}
	}
}
