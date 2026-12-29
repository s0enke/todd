package langtest

import (
	"errors"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/corpus"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// nameless is toy that has each file, with no name.
type nameless struct{ toy.Toy }

func (nameless) PackagesOf(_ []byte, files []string) (map[string]string, error) {
	return map[string]string{files[0]: ""}, nil
}

// runsLister is toy with another command for its listing, and an error of the
// parse of it.
type runsLister struct {
	toy.Toy
	argv []string
	err  error
}

func (k runsLister) DepsCommand() []string { return k.argv }

func (k runsLister) PackagesOf([]byte, []string) (map[string]string, error) { return nil, k.err }

// mapless is toy whose coverage map does not parse.
type mapless struct{ toy.Toy }

func (mapless) ParseUnits([]byte) (lang.CoverageMap, error) {
	return lang.CoverageMap{}, errors.New("no map")
}

// A row's runs fact is the dir of the package that PackagesOf names for the
// step's file, as the adapter's own map run places the package, or none, in the
// tree after the step, all changes of a bash step and a denied one's too (#2201).
// An adapter that has the file but not the name satisfies each dir. A failure
// names the row and the field.
func TestCheckRuns(t *testing.T) {
	test := corpus.Change{File: "calc_test.toy", Append: "test_step() {\n\t:\n}\n"}
	ignored := corpus.Change{File: "e2e_test.toy", Write: "#toy:build ignore\ntest_e2e() {\n\t:\n}\n"}
	bash := corpus.Change{File: "geo/geo.toy", Write: "area() {\n\techo 6\n}\n"}
	bash.More = &corpus.Change{File: "geo/geo_test.toy", Write: ". ./geo/geo.toy\ntest_area() {\n\t[ \"$(area)\" = 6 ]\n}\n"}
	for _, tc := range []struct {
		name string
		l    lang.Language
		step corpus.Change
		runs string
		err  string // in the error; "" none
	}{
		{"the root's package", toy.Toy{}, test, ".", ""},
		{"a bash step", toy.Toy{}, bash, "geo", ""},
		{"not run", toy.Toy{}, ignored, "none", ""},
		{"run, want none", toy.Toy{}, test, "none", "s/step2: runs of calc_test.toy: true, want none"},
		{"not run, want a dir", toy.Toy{}, ignored, ".", "s/step2: runs of e2e_test.toy: false, want ."},
		{"another dir", toy.Toy{}, test, "geo", `s/step2: runs of calc_test.toy: ".", its dir ".", want "geo"`},
		{"no name", nameless{}, test, "geo", ""},
		{"no name, want none", nameless{}, test, "none", "s/step2: runs of calc_test.toy: true, want none"},
		{"no such step", toy.Toy{}, corpus.Change{File: "calc.toy", Old: "no such text", New: "x"}, ".", "s/step2: runs: the tree: "},
		{"the listing fails after output", runsLister{argv: []string{"sh", "-c", "echo x; exit 1"}}, ignored, "none", "s/step2: runs: the listing: exit 1"},
		{"the listing can't start", runsLister{argv: []string{"./no-such-program"}}, ignored, "none", "s/step2: runs: the listing: "},
		{"the listing does not parse", runsLister{argv: []string{"true"}, err: errors.New("cut")}, ignored, "none", "s/step2: runs: cut"},
		{"the map fails", mapless{}, test, ".", "s/step2: runs: the map: no map"},
		{"no field", runsLister{argv: []string{"false"}}, test, "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("TODD_EXEC", "")
			files := map[string]string{"calc.toy": "add() {\n\techo 5\n}\n", "calc_test.toy": calcTest}
			before := []corpus.Change{{File: "calc_test.toy", Append: "test_before() {\n\t:\n}\n"}}
			r := Row{Name: "s/step2", Files: files, Before: before, Step: tc.step, Runs: tc.runs}

			err := r.checkRuns(tc.l, t.TempDir(), nil)

			if tc.err == "" && err != nil || tc.err != "" && (err == nil || !strings.Contains(err.Error(), tc.err)) {
				t.Errorf("got %v, want an error with %q", err, tc.err)
			}
		})
	}
}
