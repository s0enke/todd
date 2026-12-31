package mutation

import (
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/testrun/cached"
)

// decidedIDs is onlyIDs that gives back its marked dirs as the test
// packages the check decided (lang.TestPackager).
type decidedIDs struct{ onlyIDs }

func (d decidedIDs) TestPackages() []string { return d.marked }

// The test-only shapes come from the test packages the check decided for
// the tree it judges, not from the last green's map (#1684, Q93): a dir the
// check decided and the map lacks gives its shapes, a dir only the map has
// gives none.
func TestPackageTestIDsTakeTheDecidedTestPackages(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir()) // macOS's os.UserCacheDir ignores it: HOME too
	t.Setenv("HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\tadd 2 3\n}\n",
		"helper/h.toy":  "helped() {\n\techo 1\n}\n",
		"old/o.toy":     "olded() {\n\techo 0\n}\n",
	})
	if err := cached.SaveHead(root, covermap.Taken{TestPackages: []string{"old"}}); err != nil {
		t.Fatal(err)
	}
	want, err := ided{}.Shape([]byte("helped() {\n\techo 1\n}\n"))
	if err != nil {
		t.Fatal(err)
	}
	var got []lang.Shape
	l := decidedIDs{onlyIDs{got: &got, marked: []string{"helper"}}}

	_, ok := packageTestIDs(l, l, root, ".", nil)

	if !ok || !reflect.DeepEqual(got, []lang.Shape{want}) {
		t.Errorf("test-only shapes %v, ok %v; want helper/h.toy's only, %v", got, ok, want)
	}
}
