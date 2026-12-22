package mutation

import (
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
)

// onlyIDs is ided that keeps the test-only shapes it is given in got. As a
// lang.TestPackager the code in the dirs marked is test code, as Go's is
// once an edit to a test-only package classified it (#629).
type onlyIDs struct {
	ided
	got    *[]lang.Shape
	marked []string
}

func (o onlyIDs) TestIDs(pkg, testOnly []lang.Shape) map[string]string {
	*o.got = testOnly
	return o.ided.TestIDs(pkg, testOnly)
}

func (o onlyIDs) Classify(path string) lang.Kind {
	if slices.Contains(o.marked, filepath.Dir(path)) {
		return lang.Test
	}
	return o.ided.Classify(path)
}

func (onlyIDs) ParseTestPackages([]byte) ([]string, error) { return nil, nil }

func (o onlyIDs) WithTestPackages(dirs []string) lang.Language {
	o.marked = dirs
	return o
}

// TestPackages are the dirs marked, as the check decided them (#1684).
func (o onlyIDs) TestPackages() []string { return o.marked }

// onlyReach is onlyIDs with ids by reach (reachIDer).
type onlyReach struct{ onlyIDs }

func (o onlyReach) ReachTestIDs(_ map[string]string, testOnly []lang.Shape) (map[string]string, bool) {
	*o.got = testOnly
	return nil, true
}

// A test's id hashes the test-only packages' code (#1011, Q93, Q94), with
// the edit's in place, so an edit to a testing helper changes the ids of
// the tests that use it. Their own tests are not in other packages' test
// binaries, so they are not in it.
func TestPackageTestIDsTakeTestOnlyCode(t *testing.T) {
	edited := "helped() {\n\techo 2\n}\n"
	root := fixture.Committed(t, map[string]string{
		"calc.toy":          "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy":     ". ./calc.toy\ntest_add() {\n\tadd 2 3\n}\n",
		"helper/h.toy":      "helped() {\n\techo 1\n}\n",
		"helper/h_test.toy": "test_helped() {\n\thelped\n}\n",
	})
	if err := covcache.SaveHead(root, covcache.Cache{TestPackages: []string{"helper"}}); err != nil {
		t.Fatal(err)
	}
	want, err := ided{}.Shape([]byte(edited))
	if err != nil {
		t.Fatal(err)
	}
	var got []lang.Shape
	ids := onlyIDs{got: &got, marked: []string{"helper"}}
	for _, l := range []interface {
		lang.Language
		testIDer
	}{ids, onlyReach{ids}} {
		got = nil

		_, ok := packageTestIDs(l, l, root, ".", map[string]string{"helper/h.toy": edited})

		if !ok || !reflect.DeepEqual(got, []lang.Shape{want}) {
			t.Errorf("%T: test-only shapes %v, ok %v; want helper/h.toy's as edited, %v", l, got, ok, want)
		}
	}
}
