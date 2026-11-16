package toy

import (
	"maps"
	"slices"

	"github.com/s0enke/todd/internal/lang"
)

// ChangedFuncs names the functions of src that hold a changed line, or nil
// for the whole package: a change outside any function.
func (Toy) ChangedFuncs(src []byte, changed map[int]bool) ([]string, error) {
	shape, _ := Toy{}.Shape(src) // unparsed: the functions it closes
	funcs := shape.Funcs
	names := map[string]bool{}
	for l := range changed {
		name, ok := funcAt(funcs, l)
		if !ok {
			return nil, nil
		}
		names[name] = true
	}
	return slices.Sorted(maps.Keys(names)), nil
}

// funcAt is the function whose lines hold line l.
func funcAt(funcs map[string]lang.Func, l int) (string, bool) {
	for name, f := range funcs {
		if f.From <= l && l <= f.To {
			return name, true
		}
	}
	return "", false
}

// StatementLines maps each body line of a function to itself: in toy, each
// line is a statement of its own.
func (Toy) StatementLines(src []byte) (map[int]int, error) {
	shape, _ := Toy{}.Shape(src) // unparsed: the functions it closes
	funcs := shape.Funcs
	lines := map[int]int{}
	for _, f := range funcs {
		for l := f.From + 1; l < f.To; l++ {
			lines[l] = l
		}
	}
	return lines, nil
}
