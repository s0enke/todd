package check

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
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

// skipBaseCalc is calc.toy in root's skip base; ok is false without one.
func skipBaseCalc(t *testing.T, root string) (string, bool) {
	r, ok := base.SkipBase(root)
	if !ok {
		return "", false
	}
	b, err := r.File(git.Adapter{}, root, "calc.toy")
	if err != nil {
		t.Fatal(err)
	}
	return string(b), true
}

// A production edit on a green tree that does not build is allowed amber
// and writes the skip base, the green tree (#606, Q119).
func TestGreenEditThatDoesNotBuildWritesSkipBase(t *testing.T) {
	root := greenProject(t)

	v := editVerdict(git.Adapter{}, toy.Toy{}, skipBaseConfig(), root, "calc.toy", "add() {\n")

	if got, ok := skipBaseCalc(t, root); v.Cause != "amber" || !ok || got != greenAdd {
		t.Errorf("got %+v, the skip base's calc.toy %q, %v; want amber and the green calc.toy", v, got, ok)
	}
}

// A production edit on a green tree that builds writes no skip base (#606).
func TestGreenEditThatBuildsWritesNoSkipBase(t *testing.T) {
	root := greenProject(t)

	v := editVerdict(git.Adapter{}, toy.Toy{}, skipBaseConfig(), root, "calc.toy", "add() {\n\techo $(($2 + $1))\n}\n")

	if _, ok := base.SkipBase(root); v.Verdict != "allow" || ok {
		t.Errorf("got %+v, a skip base %v; want allowed and none", v, ok)
	}
}

// A green tree ends an older skip base (#606): the skip base is the green
// tree before the edit that does not build.
func TestGreenTreeEndsAnOlderSkipBase(t *testing.T) {
	root := greenProject(t)
	fixture.WriteFile(t, filepath.Join(root, "calc.toy"), "add() {\n\techo $(($2 + $1))\n}\n")
	if err := base.Skipped(git.Adapter{}, toy.Toy{}, root); err != nil {
		t.Fatal(err)
	}
	fixture.WriteFile(t, filepath.Join(root, "calc.toy"), greenAdd)

	editVerdict(git.Adapter{}, toy.Toy{}, skipBaseConfig(), root, "calc.toy", "add() {\n")

	if got, _ := skipBaseCalc(t, root); got != greenAdd {
		t.Errorf("the skip base's calc.toy %q; want the green tree's", got)
	}
}

// A green tree ends an older skip base also when the run after the edit
// fails (Q119, #1341).
func TestGreenTreeEndsAnOlderSkipBaseWhenTheRunAfterFails(t *testing.T) {
	t.Setenv("HOME", t.TempDir()) // the cache on macOS (#1822)
	root := greenProject(t)
	if err := base.Skipped(git.Adapter{}, toy.Toy{}, root); err != nil {
		t.Fatal(err)
	}
	var maps int

	v := editVerdict(git.Adapter{}, brokenAfter{maps: &maps}, skipBaseConfig(), root, "calc.toy", "add() {\n\techo $(($2 + $1))\n}\n")

	if _, ok := base.SkipBase(root); v.Cause != "todd-error" || maps != 2 || ok {
		t.Errorf("got %+v after %d map runs, a skip base %v; want todd-error after 2 and none", v, maps, ok)
	}
}
