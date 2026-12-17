package langtest

import (
	"errors"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/corpus"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// unlisted is toy with lang.Language's methods only: no reach, no built
// files.
type unlisted struct{ lang.Language }

// unlistable is toy whose listing fails.
type unlistable struct{ toy.Toy }

func (unlistable) DepsCommand() []string { return []string{"false"} }

// partlyListed is toy whose listing fails after output.
type partlyListed struct{ toy.Toy }

func (partlyListed) DepsCommand() []string { return []string{"sh", "-c", "echo calc_test.toy; exit 1"} }

// unparsable is toy whose listing does not parse.
type unparsable struct{ toy.Toy }

func (unparsable) TestDepDirs([]byte, string) (map[string]bool, error) {
	return nil, errors.New("no reach")
}

func (unparsable) BuiltFiles([]byte) (map[string]bool, error) {
	return nil, errors.New("no built files")
}

// A row's reach and built facts hold in the tree after its step, a denied
// one's too (#1409): reach, for each package dir it names, is exactly the
// dirs the adapter's listing says its tests link, so a missed dir and an
// extra one both fail; built says whether the listing's build compiles the
// step's file. A failure names the row and the field. An adapter that
// can't tell skips the field; one whose listing fails fails it.
func TestCheckListing(t *testing.T) {
	geo := "area() {\n\techo $(($1 * $2))\n}\n"
	room := corpus.Change{File: "room_test.toy", Write: ". ./geo/geo.toy\n. ./calc.toy\ntest_room() {\n\t[ \"$(add \"$(area 2 3)\" 1)\" = 7 ]\n}\n"}
	area := corpus.Change{File: "geo/geo.toy", Old: "$1 * $2", New: "$2 * $1"}
	yes, no := true, false
	for _, tc := range []struct {
		name   string
		l      lang.Language
		step   corpus.Change
		denied bool
		reach  map[string][]string
		built  *bool
		err    string // in the error; "" none
	}{
		{"reach: the step's import", toy.Toy{}, room, false, map[string][]string{".": {".", "geo"}, "geo": {"geo"}}, nil, ""},
		{"reach: a denied step's", toy.Toy{}, room, true, map[string][]string{".": {".", "geo"}}, nil, ""},
		{"reach: a missed dir", toy.Toy{}, room, false, map[string][]string{".": {"."}}, nil, `s/step1: reach of ".": [. geo], want [.]`},
		{"reach: an extra dir", toy.Toy{}, room, false, map[string][]string{".": {".", "geo", "lib"}}, nil, `s/step1: reach of ".": [. geo], want [. geo lib]`},
		{"built: a production file", toy.Toy{}, area, false, nil, &yes, ""},
		{"built: a test file", toy.Toy{}, room, false, nil, &no, ""},
		{"built: not so", toy.Toy{}, room, false, nil, &yes, "s/step1: built: false, want true"},
		{"built: not so, reach so", toy.Toy{}, room, false, map[string][]string{".": {".", "geo"}}, &yes, "s/step1: built: false, want true"},
		{"no listing", unlisted{toy.Toy{}}, room, false, map[string][]string{".": {"."}}, &yes, ""},
		{"the listing fails", unlistable{}, room, false, map[string][]string{".": {"."}}, nil, "s/step1: the listing"},
		{"the listing fails after output", partlyListed{}, room, false, map[string][]string{".": {"."}}, nil, "s/step1: the listing: exit 1"},
		{"reach: unparsable", unparsable{}, room, false, map[string][]string{".": {"."}}, nil, `s/step1: reach of ".": no reach`},
		{"built: unparsable", unparsable{}, room, false, nil, &no, "s/step1: built: no built files"},
		{"a step that can't apply", toy.Toy{}, corpus.Change{File: "calc.toy"}, true, map[string][]string{".": {"."}}, nil, "s/step1: the tree: calc.toy: change has no old"},
		{"no field", unlistable{}, room, false, nil, nil, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("TODD_EXEC", "")
			r := Row{Name: "s/step1", Want: "green", Files: map[string]string{"calc.toy": calc, "calc_test.toy": calcTest, "geo/geo.toy": geo}, Step: tc.step, Reach: tc.reach, Built: tc.built}
			if !tc.denied {
				r.Changes = []corpus.Change{tc.step}
			}

			err := r.Check(tc.l, t.TempDir(), nil)

			if tc.err == "" && err != nil || tc.err != "" && (err == nil || !strings.Contains(err.Error(), tc.err)) {
				t.Errorf("got %v, want an error with %q", err, tc.err)
			}
		})
	}
}
