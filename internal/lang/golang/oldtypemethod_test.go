package golang

import (
	"slices"
	"testing"
)

// End to end for #1053: an edit that gives an old fake a method reports the
// fake (TestFileEdit), and Mentions then names only the tests that use the
// fake, not the whole package. TestUses holds a fake value; TestOther does
// not, so it is left out.
func TestMethodOnOldTypeReachesItsUsers(t *testing.T) {
	const old = `package calc

import "testing"

type fake struct{}

func (fake) do() {}

func TestUses(t *testing.T) { _ = fake{} }

func TestOther(t *testing.T) {}
`
	edit := old + "\nfunc (fake) more() {}\n"

	e, err := Go{}.TestFileEdit([]byte(old), []byte(edit))
	if err != nil || !slices.Equal(e.Decls, []string{"fake"}) {
		t.Fatalf("TestFileEdit Decls = %v, %v; want [fake]", e.Decls, err)
	}

	tests, _, whole, err := Go{}.Mentions(map[string][]byte{"calc_test.go": []byte(edit)}, e.Decls)
	if err != nil || whole || !slices.Equal(tests, []string{"TestUses"}) {
		t.Errorf("Mentions = %v, whole %v, %v; want [TestUses], the one test that uses the fake", tests, whole, err)
	}
}
