package toy

import (
	"slices"
	"strings"
	"testing"
)

// The edit's added helpers a test could call are reported in Added (#1052),
// as Go's are, so the check can tell an addition that nothing uses. A test
// and a variable are not helper names a test calls: a variable is a Decl (an
// old test may read it), a test is not next to the tests. A changed helper's
// new text is not an add.
func TestTestFileEditAdded(t *testing.T) {
	const old = ". ./calc.toy\neq() {\n\t[ \"$1\" = \"$2\" ]\n}\nslack=0\ntest_add() {\n\teq \"$(add 2 3)\" 5\n}\n"
	for _, c := range []struct {
		name, new string
		added     []string
		other     bool
	}{
		{"nothing added", old, nil, false},
		{"a helper added", old + "near() {\n\t:\n}\n", []string{"near"}, false},
		{"two helpers added", old + "near() {\n\t:\n}\nfar() {\n\t:\n}\n", []string{"far", "near"}, false},
		{"a test added", old + "test_sub() {\n\t:\n}\n", nil, false},
		{"a variable added", old + "wide=1\n", nil, false},
		{"a helper changed", strings.Replace(old, "\t[ \"$1\" = \"$2\" ]\n", "\t:\n", 1), nil, false},
		{"a helper changed and one added", strings.Replace(old, "\t[ \"$1\" = \"$2\" ]\n", "\t:\n", 1) + "near() {\n\t:\n}\n", []string{"near"}, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			e, err := Toy{}.TestFileEdit([]byte(old), []byte(c.new))
			if err != nil || e.Other != c.other || !slices.Equal(e.Added, c.added) {
				t.Errorf("TestFileEdit Added = %v, Other = %v, %v; want Added %v, Other %v", e.Added, e.Other, err, c.added, c.other)
			}
		})
	}
}

// A variable added next to a helper is a Decl, not an add (#1052): an old
// test may read it (an unset name reads as empty in bash), so the edit is
// not only-adds and takes no unused-addition shortcut, unlike a lone helper.
func TestTestFileEditAddedVariableIsADecl(t *testing.T) {
	const old = ". ./calc.toy\neq() {\n\t[ \"$1\" = \"$2\" ]\n}\ntest_add() {\n\teq \"$(add 2 3)\" 5\n}\n"
	e, err := Toy{}.TestFileEdit([]byte(old), []byte(old+"near() {\n\t:\n}\nwide=1\n"))
	if err != nil || !slices.Equal(e.Added, []string{"near"}) || !slices.Equal(e.Decls, []string{"wide"}) {
		t.Errorf("Added = %v, Decls = %v, %v; want Added [near], Decls [wide]", e.Added, e.Decls, err)
	}
}
