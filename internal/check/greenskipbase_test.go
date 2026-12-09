package check

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/toy"
)

const greenAdd = "add() {\n\techo $(($1 + $2))\n}\n"

// greenProject is a committed project whose tests pass.
func greenProject(t *testing.T) string {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	return fixture.Committed(t, map[string]string{
		"calc.toy":      greenAdd,
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
	})
}

// skipBaseCalc is calc.toy in root's T0; ok is false without a T0.
func skipBaseCalc(t *testing.T, root string) (string, bool) {
	r, ok := base.SkipBase(root)
	if !ok {
		return "", false
	}
	b, err := r.File(root, "calc.toy")
	if err != nil {
		t.Fatal(err)
	}
	return string(b), true
}

// A production edit on a green tree that does not build is allowed amber
// and writes T0, the green tree (#606, Q119).
func TestGreenEditThatDoesNotBuildWritesSkipBase(t *testing.T) {
	root := greenProject(t)

	v := checkEdit(toy.Toy{}, skipBaseConfig(), root, "calc.toy", "add() {\n")

	if got, ok := skipBaseCalc(t, root); v.Cause != "amber" || !ok || got != greenAdd {
		t.Errorf("got %+v, T0's calc.toy %q, %v; want amber and the green calc.toy", v, got, ok)
	}
}

// A production edit on a green tree that builds writes no T0 (#606).
func TestGreenEditThatBuildsWritesNoSkipBase(t *testing.T) {
	root := greenProject(t)

	v := checkEdit(toy.Toy{}, skipBaseConfig(), root, "calc.toy", "add() {\n\techo $(($2 + $1))\n}\n")

	if _, ok := base.SkipBase(root); v.Verdict != "allow" || ok {
		t.Errorf("got %+v, a T0 %v; want allowed and none", v, ok)
	}
}

// A green tree ends an older T0 (#606): T0 is the green tree before the
// edit that does not build.
func TestGreenTreeEndsAnOlderSkipBase(t *testing.T) {
	root := greenProject(t)
	fixture.WriteFile(t, filepath.Join(root, "calc.toy"), "add() {\n\techo $(($2 + $1))\n}\n")
	if err := base.Skipped(toy.Toy{}, root); err != nil {
		t.Fatal(err)
	}
	fixture.WriteFile(t, filepath.Join(root, "calc.toy"), greenAdd)

	checkEdit(toy.Toy{}, skipBaseConfig(), root, "calc.toy", "add() {\n")

	if got, _ := skipBaseCalc(t, root); got != greenAdd {
		t.Errorf("T0's calc.toy %q; want the green tree's", got)
	}
}
