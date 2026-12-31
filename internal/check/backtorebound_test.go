package check

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/cachedir"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// sourceBound is toy whose imports are the source lines, as those of Go are
// no part of the skeleton. test_add uses the file that the first line of
// calc_test.toy names, or always the same one. With unread, a tree whose
// first line names other.toy gives no answer.
type sourceBound struct {
	toy.Toy
	same, unread bool
}

func (sourceBound) Shape(src []byte) (lang.Shape, error) {
	first, rest, ok := strings.Cut(string(src), "\n")
	if !ok || !strings.HasPrefix(first, ". ") {
		return toy.Toy{}.Shape(src)
	}
	s, err := toy.Toy{}.Shape([]byte(rest))
	s.Imports = first
	return s, err
}

func (sourceBound) BindingsCommand() *lang.Analysis {
	return &lang.Analysis{Argv: []string{"head", "-n", "1", "calc_test.toy"}}
}

func (l sourceBound) ParseBindings(stdout []byte) (lang.Bindings, error) {
	from := string(stdout)
	if l.unread && strings.Contains(from, "other.toy") {
		return nil, errors.New("no package list")
	}
	if l.same {
		from = "same"
	}
	return lang.Bindings{"calc_test.toy": {"test_add": {{Name: "add", Path: from}}}}, nil
}

// A test edit that makes a red tree green by its import alone does not put
// its tests back to the last green, if a test that it leaves alone is not
// that of the last green and now uses another package (#2232). Without the
// bindings of the tree before the edit todd cannot say it: a todd-error.
func TestImportBackBesideAChangedTest(t *testing.T) {
	const testMore = "test_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n\t[ \"$(add 1 1)\" = 2 ]\n}\n"
	for _, tc := range []struct {
		name                   string
		l                      sourceBound
		verdict, cause, reason string
	}{
		{"another package", sourceBound{}, "deny", "test-passes", ""},
		{"the same package", sourceBound{same: true}, "allow", "red", ""},
		{"no answer", sourceBound{unread: true}, "deny", "todd-error", "todd could not read the bindings of the code (no package list)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := greenAt(t, map[string]string{"calc.toy": sumCode, "other.toy": "add() {\n\techo 0\n}\n", "calc_test.toy": sumTest})
			// the cycle in judged steps, so the check below makes no start that reads the bindings
			for _, step := range [][2]string{
				{"calc_test.toy", ". ./other.toy\n" + testMore},
				{"calc.toy", strings.Replace(sumCode, "$1 + $2", "$2 + $1", 1)},
			} {
				if v := checked(sourceBound{same: tc.l.same}, root, step[0], step[1]); v.Verdict != "allow" || v.Cause != "red" {
					t.Fatalf("the step of %s: got %+v, want allow red", step[0], v)
				}
				fixture.WriteFile(t, filepath.Join(root, step[0]), step[1])
			}
			if tc.l.unread {
				cachedir.Remove(root, "maps.json") // a kept map has the bindings of the tree before the edit (#2234)
			}

			v := checked(tc.l, root, "calc_test.toy", ". ./calc.toy\n"+testMore)

			if v.Verdict != tc.verdict || v.Cause != tc.cause || !strings.Contains(v.Reason, tc.reason) {
				t.Errorf("got %s %q (reason %q), want %s %q (%q)", v.Verdict, v.Cause, v.Reason, tc.verdict, tc.cause, tc.reason)
			}
		})
	}
}
