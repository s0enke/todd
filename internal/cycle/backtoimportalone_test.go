package cycle

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// sourcing is toy with a first source line as the shape's imports and an
// adapter's answer that reports nothing beside the tests.
type sourcing struct{ toy.Toy }

func (sourcing) Shape(src []byte) (lang.Shape, error) {
	const line = ". ./a.toy\n"
	if len(src) < len(line) || string(src[:len(line)]) != line {
		return toy.Toy{}.Shape(src)
	}
	s, err := toy.Toy{}.Shape(src[len(line):])
	s.Imports = line
	return s, err
}

func (sourcing) TestFileEdit(_, _ []byte) (lang.TestFileEdit, error) {
	return lang.TestFileEdit{}, nil
}

// An import that leaves alone takes no test back (#1957): the test that stays
// would pass with no red before it.
func TestBackToAnImportThatLeavesAlone(t *testing.T) {
	const stays = ". ./b.toy\ntest_a() {\nassert 1\n}\n"
	if BackTo(sourcing{}, nil, []byte(". ./a.toy\n"+stays), []byte(stays)) {
		t.Error("got true, want false")
	}
}
