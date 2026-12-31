package check

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
)

// silentOnce is sourceBound that gives no answer the first time it is asked
// for the bindings of a tree whose tests read other.toy.
type silentOnce struct {
	sourceBound
	asked *int
}

func (l silentOnce) ParseBindings(stdout []byte) (lang.Bindings, error) {
	if strings.Contains(string(stdout), "other.toy") {
		if *l.asked++; *l.asked == 1 {
			return nil, errors.New("no package list")
		}
	}
	return l.sourceBound.ParseBindings(stdout)
}

// Whether a test edit puts its tests back to the last green matters only if
// the tests pass after it. Then a missing answer of the bindings is a
// todd-error, also if a later question gets one (Q168). After a red result
// todd asks nothing and the edit stays red (#2232).
func TestImportBackAsksOnlyAfterGreen(t *testing.T) {
	const testMore = "test_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n\t[ \"$(add 1 1)\" = 2 ]\n}\n"
	for _, tc := range []struct {
		name, sum              string
		verdict, cause, reason string
		asked                  int
	}{
		{"green after", "$2 + $1", "deny", "todd-error", "todd could not read the bindings of the code (no package list)", 1},
		{"red after", "$2 - $1", "allow", "red", "", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := greenAt(t, map[string]string{"calc.toy": sumCode, "other.toy": "add() {\n\techo 0\n}\n", "calc_test.toy": sumTest})
			for _, step := range [][2]string{
				{"calc_test.toy", ". ./other.toy\n" + testMore},
				{"calc.toy", strings.Replace(sumCode, "$1 + $2", tc.sum, 1)},
			} {
				if v := checked(sourceBound{}, root, step[0], step[1]); v.Verdict != "allow" || v.Cause != "red" {
					t.Fatalf("the step of %s: got %+v, want allow red", step[0], v)
				}
				fixture.WriteFile(t, filepath.Join(root, step[0]), step[1])
			}
			covcache.Remove(root, "maps.json") // a kept map has the bindings of the tree before the edit (#2234)
			asked := 0

			v := checked(silentOnce{asked: &asked}, root, "calc_test.toy", ". ./calc.toy\n"+testMore)

			if v.Verdict != tc.verdict || v.Cause != tc.cause || !strings.Contains(v.Reason, tc.reason) {
				t.Errorf("got %s %q (reason %q), want %s %q (%q)", v.Verdict, v.Cause, v.Reason, tc.verdict, tc.cause, tc.reason)
			}
			if asked != tc.asked {
				t.Errorf("asked %d times for the tree before the edit, want %d", asked, tc.asked)
			}
		})
	}
}
