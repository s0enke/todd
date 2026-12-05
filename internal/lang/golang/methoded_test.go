package golang

import (
	"slices"
	"testing"
)

// An edit that only gives an old type a method reports the type and the method
// names it adds in Methoded, as well as the type in Decls, so the flip fold at
// check time can decide whether the methods are a no-op (#1054).
func TestMethodedReportsOldTypeGivenAMethod(t *testing.T) {
	const old = `package calc

type fake struct{}

func (fake) do() {}
`
	edit := old + "\nfunc (fake) more() {}\n"

	e, err := Go{}.TestFileEdit([]byte(old), []byte(edit))
	if err != nil {
		t.Fatal(err)
	}
	if got := e.Methoded; len(got) != 1 || !slices.Equal(got["fake"], []string{"more"}) {
		t.Errorf("Methoded = %v, want {fake: [more]}", got)
	}
	if !slices.Equal(e.Decls, []string{"fake"}) {
		t.Errorf("Decls = %v, want [fake] (a methoded type is a decl until the fold)", e.Decls)
	}
}

// When the edit also adds something that runs on its own (a var, an alias, an
// Example), it is no unused addition whatever the flip says, so Methoded stays
// empty and the edit is judged as a whole (#1054).
func TestMethodedEmptyWhenSomethingRunsOnItsOwn(t *testing.T) {
	const old = `package calc

type fake struct{}

func (fake) do() {}
`
	edit := old + "\nfunc (fake) more() {}\n\nvar seed = 5\n"

	e, err := Go{}.TestFileEdit([]byte(old), []byte(edit))
	if err != nil {
		t.Fatal(err)
	}
	if len(e.Methoded) != 0 {
		t.Errorf("Methoded = %v, want empty (a var runs on its own, so the edit is judged)", e.Methoded)
	}
}
