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

// A run asked for a data set of a test proves nothing of the test itself,
// also if it was asked for the test or its package too; every other result it
// reports is whole (#1077).
func TestOfWhole(t *testing.T) {
	results := map[lang.UnitID]bool{{"p", "a"}: true, {"p", "a/x"}: true, {"p", "b"}: true}
	for _, tc := range []struct {
		name  string
		units []lang.Unit
		gone  bool // a's own result
	}{
		{"all", nil, false},
		{"a data set", []lang.Unit{{Package: "p", Test: "a/x"}}, true},
		{"the test", []lang.Unit{{Package: "p", Test: "a"}}, false},
		{"a data set and the test: either may have reported it last", []lang.Unit{{Package: "p", Test: "a/x"}, {Package: "p", Test: "a"}}, true},
		{"the package", []lang.Unit{{Package: "p"}}, false},
		{"the package and a data set", []lang.Unit{{Package: "p"}, {Package: "p", Test: "a/x"}}, true},
		{"another package's data set", []lang.Unit{{Package: "q", Test: "a/x"}}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			want := maps.Clone(results)
			if tc.gone {
				delete(want, lang.UnitID{"p", "a"})
			}

			if got := ofWhole(results, tc.units); !maps.Equal(got, want) {
				t.Errorf("got %v, want %v", got, want)
			}
		})
	}
}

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

// Only a run by name that shows every package built stores it (#1077).
func TestPutBuilds(t *testing.T) {
	for _, tc := range []struct {
		name   string
		result lang.Result
		cause  string
		exit   int
		stored bool
	}{
		{"green", lang.Green, "", 0, true},
		{"green, exit 3", lang.Green, "", 3, false},
		{"a test failed", lang.Red, "", 1, true},
		{"a package failed outside its tests", lang.Red, "package-failed", 1, false},
		{"zero tests", lang.Amber, "zero-tests", 0, true},
		{"zero tests, exit 3", lang.Amber, "zero-tests", 3, false},
		{"a package does not build", lang.Amber, "compile-error", 1, false},
		{"a package does not build, exit 0", lang.Amber, "compile-error", 0, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n"})
			c := LoadConfig()
			c.Cache = t.TempDir()
			c.Outcomes = &OutcomeCache{Lang: askedNames{}, Root: root} // its fingerprint lets it store

			putBuilds(git.Adapter{}, c, nil, tc.result, tc.cause, tc.exit)

			if _, stored := c.Outcomes.Start(git.Adapter{}, c).Get(nil, buildsCommand); stored != tc.stored {
				t.Errorf("stored %v, want %v", stored, tc.stored)
			}
		})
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
