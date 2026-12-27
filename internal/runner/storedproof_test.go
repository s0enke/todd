package runner

import (
	"maps"
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/outcomes"
)

// An entry of the kind "tests" is from before #1077: a run of one data set
// may have stored its test's pass, so it proves nothing and is not taken.
func TestStoredResultsTakeNoOldEntry(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n"})
	c := LoadConfig()
	c.Cache = t.TempDir()
	c.Outcomes = &OutcomeCache{Lang: askedNames{}, Root: root} // its fingerprint lets it store
	old := func(func([]lang.Unit) time.Duration) []string { return []string{"tests", "p", "a"} }
	c.Outcomes.Start(git.Adapter{}, c).Put(nil, old, outcomes.Outcome{Result: lang.Green, Units: map[lang.UnitID]bool{{"p", "a"}: true}})
	putResults(git.Adapter{}, c, nil, map[lang.UnitID]bool{{"p", "b"}: true}, "")

	known, rest := storedResults(git.Adapter{}, c, nil, []lang.Unit{{Package: "p", Test: "a"}, {Package: "p", Test: "b"}})

	if want := map[lang.UnitID]bool{{"p", "b"}: true}; !maps.Equal(known, want) || len(rest) != 1 || rest[0].Test != "a" {
		t.Errorf("took %v, left %v; want %v and a left", known, rest, want)
	}
}

// A before-run by name stores that the tree builds, as the dirty run does
// (#1077); one that fails after a pass does not.
func TestNamedResultStoresBuilds(t *testing.T) {
	for name, want := range map[string]bool{"d": true, "late_x": false} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("TODD_EXEC", "") // the tests run on the host
			root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n"})
			k := askedPackages{askedNames{asked: filepath.Join(t.TempDir(), "asked")}}
			c := LoadConfig()
			c.Cache = t.TempDir()
			c.Outcomes = &OutcomeCache{Lang: k, Root: root}

			NamedResult(git.Adapter{}, k, c, root, nil, []string{name})

			if _, stored := c.Outcomes.Start(git.Adapter{}, c).Get(nil, buildsCommand); stored != want {
				t.Errorf("stored %v, want %v", stored, want)
			}
		})
	}
}
