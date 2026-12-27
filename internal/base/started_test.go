package base

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// startDeps is toy whose dependency list is calc.toy as the tree it runs in
// has it: package p depends on it.
type startDeps struct{ toy.Toy }

func (startDeps) DepsCommand() []string { return []string{"cat", "calc.toy"} }

func (startDeps) ParseDeps(stdout []byte) (map[string][]string, error) {
	return map[string][]string{"p": {string(stdout)}}, nil
}

// startVendor is toy with a vendor folder.
type startVendor struct{ toy.Toy }

func (startVendor) Vendor() (dir, lock string) { return "vendor", "toy.lock" }

// DiskFiles are the files the record lists, with their content: outside a
// repository the vendor folder is left out (#2044).
func TestDiskFiles(t *testing.T) {
	root := t.TempDir()
	fixture.WriteFiles(t, root, map[string]string{"calc.toy": add, "notes.md": "notes", "vendor/dep.toy": sub})

	got := DiskFiles(noRepoAt(t, root), startVendor{}, root)

	if want := map[string]string{"calc.toy": add, "notes.md": "notes"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

// A start's record is of the tree it ran, whatever its result, with HEAD's
// commit, the upstream base and the content HEAD does not have, as each
// record. Beside it is the latest map, the run's, with that tree's deps. A
// run that built no map leaves none: the map there is of an older tree
// (#2044).
func TestWriteStart(t *testing.T) {
	older := covcache.Cache{Map: lang.CoverageMap{Units: []lang.Unit{{Package: ".", Test: "test_older"}}}}
	latest := covcache.Cache{Map: lang.CoverageMap{Units: []lang.Unit{{Package: ".", Test: "test_add"}}}}
	for _, tc := range []struct {
		name   string
		mapped bool
	}{
		{"a run with a map", true},
		{"a run without a map", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("TODD_TEST_TIMEOUT", "60s")
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			t.Setenv("HOME", t.TempDir()) // os.UserCacheDir ignores XDG_CACHE_HOME on macOS
			root, repo := vcstest.Committed(t, map[string]string{"calc.toy": add, "notes.md": "notes"})
			repo.UpstreamID = "upstream"
			fixture.WriteFile(t, filepath.Join(root, "notes.md"), "changed")
			if err := covcache.Write(root, mapFile, older); err != nil {
				t.Fatal(err)
			}
			if err := covcache.Save(root, latest); err != nil {
				t.Fatal(err)
			}

			if err := WriteStart(repo, startDeps{}, runner.LoadConfig(), root, map[string]string{"calc.toy": add, "notes.md": "changed"}, tc.mapped); err != nil {
				t.Fatal(err)
			}

			got, _ := Load(root)
			want := Record{
				Files:    map[string]string{"calc.toy": covcache.FileHash([]byte(add)), "notes.md": covcache.FileHash([]byte("changed"))},
				Contents: map[string]string{covcache.FileHash([]byte(add)): add, covcache.FileHash([]byte("changed")): "changed"},
				Base:     "upstream",
				Head:     repo.HeadID,
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("record %v, want %v", got, want)
			}
			m, ok := covcache.Read[covcache.Cache](root, mapFile)
			wantMap := covcache.Cache{}
			if tc.mapped {
				wantMap = latest
				wantMap.Deps = map[string][]string{"p": {add}}
			}
			if ok != tc.mapped || !reflect.DeepEqual(m, wantMap) {
				t.Errorf("map %v (%v), want %v (%v)", m, ok, wantMap, tc.mapped)
			}
		})
	}
}
