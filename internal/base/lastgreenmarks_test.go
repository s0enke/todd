package base

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/cachedir"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun/cached"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// unlisted is toy whose dependency listing fails: a check that lists
// shows it as a problem.
type unlisted struct{ toy.Toy }

func (unlisted) DepsCommand() []string { return []string{"sh", "-c", "exit 1"} }

const (
	helper       = "helped() {\n\techo 1\n}\n"
	markedHelper = "#toy:testing\n" + helper
)

// The test packages of an edit check's base (Q104, #1684) are those of the
// last green's own map file, else those of one listing of the base's tree:
// the record's, else T0's (Q86). HEAD's map is no source, and a failed
// listing is a problem, never "no marks".
func TestLastGreenTestPackages(t *testing.T) {
	recorded := func(files map[string]string) func(t *testing.T, root string) {
		return func(t *testing.T, root string) {
			r, _ := Next(toy.Toy{}, Record{}, files, Step{Allowed: true, Green: true, Judged: true})
			if err := Save(root, r); err != nil {
				t.Fatal(err)
			}
		}
	}
	for _, tc := range []struct {
		name    string
		repo    bool
		disk    string // helper/h.toy now
		setup   func(t *testing.T, root string)
		l       toyLike
		want    []string
		problem string
	}{
		{name: "the map's, no listing", repo: true, disk: helper, setup: func(t *testing.T, root string) {
			recorded(map[string]string{"helper/h.toy": helper})(t, root)
			if err := cachedir.Write(root, mapFile, covermap.Taken{Deps: map[string][]string{".": {"."}}, TestPackages: []string{"helper"}}); err != nil { // a map whose listing ran
				t.Fatal(err)
			}
		}, l: unlisted{}, want: []string{"helper"}},
		{name: "no map: the record's tree marks it", repo: true, disk: helper,
			setup: recorded(map[string]string{"helper/h.toy": markedHelper}), l: toy.Toy{}, want: []string{"helper"}},
		{name: "no map: the record's tree does not mark it", repo: true, disk: markedHelper,
			setup: recorded(map[string]string{"helper/h.toy": helper}), l: toy.Toy{}},
		{name: "no record: T0 marks it", repo: true, disk: markedHelper, l: toy.Toy{}, want: []string{"helper"}},
		{name: "no record: T0 does not mark it", repo: true, disk: helper, l: toy.Toy{}},
		{name: "only HEAD's map marks it", repo: true, disk: helper, setup: func(t *testing.T, root string) {
			recorded(map[string]string{"helper/h.toy": helper})(t, root)
			if err := cached.SaveHead(root, covermap.Taken{TestPackages: []string{"helper"}}); err != nil {
				t.Fatal(err)
			}
		}, l: toy.Toy{}},
		{name: "no repository", disk: markedHelper, l: toy.Toy{}, want: []string{"helper"}},
		{name: "the listing fails", repo: true, disk: helper,
			setup: recorded(map[string]string{"helper/h.toy": markedHelper}), l: unlisted{}, problem: "exit 1"},
		{name: "the tree can't be copied", repo: true, disk: markedHelper, setup: func(t *testing.T, root string) {
			t.Setenv("TMPDIR", filepath.Join(root, "missing"))
		}, l: toy.Toy{}, problem: "could not copy"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("TODD_EXEC", "")
			t.Setenv("TODD_TEST_TIMEOUT", "60s")
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			t.Setenv("HOME", t.TempDir())
			root := t.TempDir()
			repo := noRepoAt(t, root)
			if tc.repo {
				root, repo = vcstest.Committed(t, map[string]string{"calc.toy": add})
				repo.Paths = append(repo.Paths, "helper/h.toy")
			}
			fixture.WriteFile(t, filepath.Join(root, "helper", "h.toy"), tc.disk)
			if tc.setup != nil {
				tc.setup(t, root)
			}

			got, problem := LastGreenTestPackages(repo, tc.l, tc.l, runner.LoadConfig(), root)

			if !slices.Equal(got, tc.want) || (tc.problem == "") != (problem == "") || !strings.Contains(problem, tc.problem) {
				t.Errorf("got %q, problem %q; want %q, a problem with %q", got, problem, tc.want, tc.problem)
			}
		})
	}
}

// toyLike is an adapter that lists test packages, as toy does.
type toyLike interface {
	lang.Language
	lang.TestPackager
}
