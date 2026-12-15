package refactor

import (
	"slices"

	"github.com/s0enke/todd/internal/lang"
)

// editedBy keeps the units of the edited tests: those of pkg named by tests
// (nil: all of pkg's), a subtest by its top test (Q125, #1267).
func editedBy(pkg string, tests []string) func(lang.Unit) bool {
	return func(u lang.Unit) bool {
		return u.Package == pkg && (tests == nil || slices.Contains(tests, lang.TopTest(u.Test)))
	}
}
