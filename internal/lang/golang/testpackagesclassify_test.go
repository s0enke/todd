package golang

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// The .go files of a test package are test code (#629): only that package's,
// not one below it, and a file that is no Go code stays other.
func TestClassifyWithTestPackages(t *testing.T) {
	l := Go{}.WithTestPackages([]string{"fixture"})
	for path, want := range map[string]lang.Kind{
		"fixture/fixture.go":      lang.Test,
		"fixture/fixture_test.go": lang.Test,
		"fixture/seed/seed.go":    lang.Production,
		"calc.go":                 lang.Production,
		"fixture/README.md":       lang.Other,
	} {
		if got := l.Classify(path); got != want {
			t.Errorf("%s: got %v, want %v", path, got, want)
		}
	}
}
