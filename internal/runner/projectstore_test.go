package runner

import (
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy/toytest"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// copyUnits is toytest.AskedUnits for the tests of two copies of a project: its own
// type, so the shared fake stays as it is.
type copyUnits struct{ toytest.AskedUnits }

// A check takes what a check of another copy of its project stored (#2079),
// and the coverage maps of the two are built in one environment. The rule of
// #1295 compares roots: a run in the other copy, in a check of the first,
// neither stores nor takes.
func TestACheckTakesWhatAnotherCopyOfItsProjectStored(t *testing.T) {
	units := []lang.Unit{{Package: ".", Test: "a"}, {Package: ".", Test: "b"}}
	for _, tc := range []struct {
		name     string
		project  string // of the other copy; the first is "one:"
		offRoot  bool   // the second run is in the other copy, in a check of the first
		asked    []string
		sameMaps bool
	}{
		{"the same project", "one:", false, []string{"a b"}, true},
		{"another project", "two:", false, []string{"a b", "a b"}, false},
		{"the same project off the check's root", "one:", true, []string{"a b", "a b"}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files := map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n"}
			first, other := fixture.Committed(t, files), fixture.Committed(t, files)
			k := copyUnits{toytest.AskedUnits{Asked: filepath.Join(t.TempDir(), "asked")}}
			cache := t.TempDir()
			config := func(root, project string) Config {
				c := WithRoot(ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s", "TODD_CACHE=" + cache}), root)
				c.Project = project
				c.Outcomes = &OutcomeCache{Lang: k, Root: root}
				return c
			}
			a, b := config(first, "one:"), config(other, tc.project)
			if got := MapEnvironment(k, a, first) == MapEnvironment(k, b, other); got != tc.sameMaps {
				t.Errorf("one environment for the maps of both: %v, want %v", got, tc.sameMaps)
			}
			if tc.offRoot {
				b = config(first, "one:")
			}
			if _, _, _, problem := UnitsRunBy(git.Adapter{}, k, a, first, nil, units); problem != "" {
				t.Fatal(problem)
			}
			if _, _, _, problem := UnitsRunBy(git.Adapter{}, k, b, other, nil, units); problem != "" {
				t.Fatal(problem)
			}

			if asked := toytest.AskedLines(t, k.Asked); !slices.Equal(asked, tc.asked) {
				t.Errorf("asked %q, want %q", asked, tc.asked)
			}
		})
	}
}

// The exec prefix gets the real path of the root as TODD_ROOT, also when the
// root has a project (#2079).
func TestTheExecPrefixGetsTheRealPath(t *testing.T) {
	root := t.TempDir()
	c := ConfigFrom([]string{"TODD_EXEC=env PREFIX=1"})
	c = WithProject(vcstest.Memory{T: t, Top: root, RootIDs: []string{"one"}}, c, root)

	out, _, _, err := c.Run(root, time.Minute, []string{"sh", "-c", "printf %s \"$PREFIX $TODD_ROOT\""})

	if want := "1 " + root; err != nil || string(out) != want || c.Project != "one:" {
		t.Errorf("the prefixed run of project %q saw %q (%v), want %q", c.Project, out, err, want)
	}
}
