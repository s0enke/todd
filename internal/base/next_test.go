package base

import (
	"crypto/sha256"
	"encoding/hex"
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/lang/toy"
)

func hash(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

// The record moves only on a step that found green after judging every
// change since it (Q86): an allowed green whose gate judged the production
// changes, or a green test edit while no production file differs from the
// record. Without a record, every production file is unjudged.
func TestNext(t *testing.T) {
	calc, test := "add() {\n\techo $(($1 + $2))\n}\n", ". ./calc.toy\ntest_add() {\n\tadd 2 3\n}\n"
	more := calc + "sub() {\n\techo $(($1 - $2))\n}\n"
	moreTests := test + "test_more() {\n\tadd 1 1\n}\n"
	green := Record{Files: map[string]string{"calc.toy": hash(calc), "calc_test.toy": hash(test)}, Contents: map[string]string{hash(calc): calc}}
	judged := Step{Allowed: true, Green: true, Judged: true}
	testEdit := Step{Allowed: true, Green: true}
	for _, tc := range []struct {
		name  string
		r     Record
		files map[string]string
		s     Step
		moves bool
	}{
		{"an allowed green that judged everything", green, map[string]string{"calc.toy": more, "calc_test.toy": test}, judged, true},
		{"a deny", green, map[string]string{"calc.toy": more, "calc_test.toy": test}, Step{Green: true, Judged: true}, false},
		{"an allowed step that is not green", green, map[string]string{"calc.toy": more, "calc_test.toy": test}, Step{Allowed: true, Judged: true}, false},
		{"a green test edit, production as at the record", green, map[string]string{"calc.toy": calc, "calc_test.toy": moreTests}, testEdit, true},
		{"a green test edit while a production change is unjudged", green, map[string]string{"calc.toy": more, "calc_test.toy": moreTests}, testEdit, false},
		{"a green test edit after a production file went", green, map[string]string{"calc_test.toy": moreTests}, testEdit, false},
		{"a green test edit without a record", Record{}, map[string]string{"calc.toy": calc, "calc_test.toy": moreTests}, testEdit, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			next, moves := Next(toy.Toy{}, tc.r, tc.files, tc.s)

			want := Record{Files: map[string]string{}, Contents: map[string]string{}}
			for f, content := range tc.files {
				want.Files[f] = hash(content)
				want.Contents[hash(content)] = content // production and test files, as all of these
			}
			if moves != tc.moves || moves && !reflect.DeepEqual(next, want) {
				t.Errorf("got %v, %v; want moves %v (to %v)", next, moves, tc.moves, want)
			}
		})
	}
}
