package base

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/cachedir"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun/cached"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// listsCalc is toy whose dependency list is calc.toy as the tree it runs in
// has it: package p depends on it.
type listsCalc struct{ toy.Toy }

func (listsCalc) DepsCommand() []string { return []string{"cat", "calc.toy"} }

func (listsCalc) ParseDeps(stdout []byte) (map[string][]string, error) {
	return map[string][]string{"p": {string(stdout)}}, nil
}

// mapWith is a map of the unit test, of the tree with calc.toy as content.
func mapWith(test, content string) covermap.Taken {
	return covermap.Taken{
		Tree: covermap.Tree{Files: map[string]string{"calc.toy": covermap.FileHash([]byte(content))}},
		Map:  lang.CoverageMap{Units: []lang.Unit{{Package: ".", Test: test}}},
	}
}

// startRepo is a repository with calc.toy and a changed notes.md, in a cache
// of its own that has the older map beside the record and the nearest one kept.
func startRepo(t *testing.T) (root string, repo vcstest.Memory, disk map[string]string) {
	t.Helper()
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // os.UserCacheDir ignores XDG_CACHE_HOME on macOS
	root, repo = vcstest.Committed(t, map[string]string{"calc.toy": add, "notes.md": "notes"})
	repo.UpstreamID = "upstream"
	fixture.WriteFile(t, filepath.Join(root, "notes.md"), "changed")
	if err := cachedir.Write(root, mapFile, mapWith("test_older", sub)); err != nil {
		t.Fatal(err)
	}
	if err := cached.Save(root, mapWith("test_kept", add)); err != nil {
		t.Fatal(err)
	}
	return root, repo, map[string]string{"calc.toy": add, "notes.md": "changed"}
}

// The record of a start is of the tree that the start ran, with the commit of
// HEAD, the upstream base and the content that HEAD does not have, as each
// record. The map beside it is the one that the start gives, of its own run,
// with the deps of that tree, also when a kept map is as near (#1700). A start
// that gives no map leaves none: the map there is of an older tree (#2044).
func TestSaveStart(t *testing.T) {
	own := mapWith("test_own", add)
	mapped := own
	mapped.Deps = map[string][]string{"p": {add}}
	for _, tc := range []struct {
		name string
		give *covermap.Taken
		want covermap.Taken
	}{
		{"a run with a map", &own, mapped},
		{"a run without a map", nil, covermap.Taken{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root, repo, disk := startRepo(t)
			c := runner.LoadConfig()
			c.Read, c.Until = disk, time.Now().Add(time.Hour)

			saved := SaveStart(repo, listsCalc{}, c, root, disk, tc.give)

			got, _ := Load(root)
			want := Record{
				Files:    map[string]string{"calc.toy": covermap.FileHash([]byte(add)), "notes.md": covermap.FileHash([]byte("changed"))},
				Contents: map[string]string{covermap.FileHash([]byte(add)): add, covermap.FileHash([]byte("changed")): "changed"},
				Base:     "upstream",
				Head:     repo.HeadID,
			}
			if !saved || !reflect.DeepEqual(got, want) {
				t.Errorf("saved %v, record %v; want %v", saved, got, want)
			}
			if m, ok := cachedir.Read[covermap.Taken](root, mapFile); ok != (tc.give != nil) || !reflect.DeepEqual(m, tc.want) {
				t.Errorf("map %v (%v), want %v", m, ok, tc.want)
			}
		})
	}
}

// A start saves nothing, and the map there stays, if the tree is no longer
// the one that the check read, if the deadline of the check is past (Q157),
// or if the record cannot be saved (#2044).
func TestSaveStartSavesNothing(t *testing.T) {
	for _, tc := range []struct {
		name  string
		spoil func(t *testing.T, root string)
		until time.Duration
	}{
		{"a file changed", func(t *testing.T, root string) { fixture.WriteFile(t, filepath.Join(root, "calc.toy"), sub) }, time.Hour},
		{"past the deadline", func(*testing.T, string) {}, -time.Second},
		{"the record cannot be saved", func(t *testing.T, root string) {
			path, err := cachedir.Path(root, recordFile)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.MkdirAll(filepath.Join(path, "in the way"), 0o755); err != nil { // no file can take a directory's place
				t.Fatal(err)
			}
		}, time.Hour},
	} {
		for _, give := range []*covermap.Taken{nil, {}} {
			t.Run(tc.name, func(t *testing.T) {
				root, repo, disk := startRepo(t)
				c := runner.LoadConfig()
				c.Read, c.Until = disk, time.Now().Add(tc.until)
				tc.spoil(t, root)

				saved := SaveStart(repo, listsCalc{}, c, root, disk, give)

				if _, ok := Load(root); saved || ok {
					t.Errorf("saved %v, record there %v; want nothing saved", saved, ok)
				}
				if m, ok := cachedir.Read[covermap.Taken](root, mapFile); !ok || !reflect.DeepEqual(m, mapWith("test_older", sub)) {
					t.Errorf("map %v (%v), want the one that was there", m, ok)
				}
			})
		}
	}
}
