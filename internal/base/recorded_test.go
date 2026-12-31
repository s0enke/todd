package base

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/cachedir"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun/cached"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// depsOf is toy whose dependency list is the output of argv in the tree it
// runs in: package p depends on it. "broken" does not parse.
type depsOf struct {
	toy.Toy
	argv []string
}

func (k depsOf) DepsCommand() []string { return k.argv }

func (depsOf) ParseDeps(stdout []byte) (map[string][]string, error) {
	if string(stdout) == "broken" {
		return nil, errors.New("broken")
	}
	return map[string][]string{"p": {string(stdout)}}, nil
}

// The green gate judged every production change since the record: its
// allow moves the record to the tree with the edit, and beside it the
// latest coverage map (the gate's run built it, of that tree) with the
// deps of that tree (#559, Q66); its deny leaves both. Deps that cannot be
// listed are none. The verdict passes through.
func TestRecorded(t *testing.T) {
	cat := []string{"cat", "calc.toy"} // the edited file, as the tree after the edit has it
	latest := covermap.Taken{Map: lang.CoverageMap{Units: []lang.Unit{{Package: ".", Test: "test_add"}}}}
	for _, tc := range []struct {
		name    string
		v       judge.Verdict
		argv    []string
		edit    string
		mapped  bool // a latest map
		gone    bool // root cannot be copied
		moves   bool
		mapFile bool
		deps    map[string][]string
	}{
		{"an allow", judge.Allowed("red", judge.State{Result: lang.Green}), cat, add + mul, true, false, true, true, map[string][]string{"p": {add + mul}}},
		{"a deny", judge.Denied("over-implemented", "a mutant survives"), cat, add + mul, true, false, false, false, nil},
		{"an allow, no map", judge.Allowed("red", judge.State{Result: lang.Green}), cat, add + mul, false, false, true, false, nil},
		{"deps that fail", judge.Allowed("red", judge.State{Result: lang.Green}), []string{"sh", "-c", "exit 1"}, add + mul, true, false, true, true, nil},
		{"deps that do not parse", judge.Allowed("red", judge.State{Result: lang.Green}), cat, "broken", true, false, true, true, nil},
		{"a tree that cannot be copied", judge.Allowed("red", judge.State{Result: lang.Green}), []string{"echo", "ran"}, add + mul, true, true, true, true, nil}, // runs anywhere: none, as it never ran
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("TODD_TEST_TIMEOUT", "60s")
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			root, repo := vcstest.Committed(t, map[string]string{"calc.toy": add, "calc_test.toy": tested, "gone.toy": sub})
			if err := os.Remove(filepath.Join(root, "gone.toy")); err != nil {
				t.Fatal(err)
			}
			delete(repo.OnDisk, "gone.toy")
			files := map[string]string{"calc.toy": tc.edit, "calc_test.toy": tested}
			if tc.gone {
				root = filepath.Join(t.TempDir(), "gone")
				repo = noRepoAt(t, root)
				files = map[string]string{"calc.toy": tc.edit}
			}
			if tc.mapped {
				if err := cached.Save(root, latest); err != nil {
					t.Fatal(err)
				}
			}

			v := Recorded(repo, depsOf{argv: tc.argv}, runner.LoadConfig(), root, "calc.toy", tc.edit, tc.v)

			got, ok := Load(root)
			want, _ := Next(toy.Toy{}, Record{}, files, Step{Allowed: true, Green: true, Judged: true})
			want = atHead(repo, root, want, files) // the record names HEAD's commit (#1624)
			m, mapFile := cachedir.Read[covermap.Taken](root, "last-green-map.json")
			wantMap := latest
			wantMap.Deps = tc.deps
			if v != tc.v || ok != tc.moves || tc.moves && !reflect.DeepEqual(got, want) || mapFile != tc.mapFile || mapFile && !reflect.DeepEqual(m, wantMap) {
				t.Errorf("got %v, record %v (%v), map %v (%v); want %v, record %v, map %v (%v)", v, got, ok, m, mapFile, tc.v, tc.moves, wantMap, tc.mapFile)
			}
		})
	}
}

// The map of the last green is the one beside the record; without one, a
// broken one included, HEAD's (#194); without either, none.
func TestMap(t *testing.T) {
	record := covermap.Taken{Map: lang.CoverageMap{Units: []lang.Unit{{Package: ".", Test: "test_record"}}}}
	head := covermap.Taken{Map: lang.CoverageMap{Units: []lang.Unit{{Package: ".", Test: "test_head"}}}}
	for _, tc := range []struct {
		name   string
		record any // what the map file beside the record holds; nil: none
		head   bool
		want   covermap.Taken
		ok     bool
	}{
		{"the record's", record, true, record, true},
		{"no record's: HEAD's", nil, true, head, true},
		{"a broken one: HEAD's", "not a map", true, head, true},
		{"neither", nil, false, covermap.Taken{}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			root := t.TempDir()
			if tc.record != nil {
				if err := cachedir.Write(root, "last-green-map.json", tc.record); err != nil {
					t.Fatal(err)
				}
			}
			if tc.head {
				if err := cached.SaveHead(root, head); err != nil {
					t.Fatal(err)
				}
			}

			got, ok := Map(toy.Toy{}, runner.Config{}, root)

			if ok != tc.ok || !reflect.DeepEqual(got, tc.want) {
				t.Errorf("got %v, %v; want %v, %v", got, ok, tc.want, tc.ok)
			}
		})
	}
}
