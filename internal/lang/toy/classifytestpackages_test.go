package toy

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// The .toy files of a test package are test code (#629, #1684): only that
// dir's, not one below it, and a file that is no toy code stays other.
func TestClassifyWithTestPackages(t *testing.T) {
	l := Toy{}.WithTestPackages([]string{"fixture"})
	for path, want := range map[string]lang.Kind{
		"fixture/fixture.toy":      lang.Test,
		"fixture/fixture_test.toy": lang.Test,
		"fixture/seed/seed.toy":    lang.Production,
		"calc.toy":                 lang.Production,
		"fixture/README.md":        lang.Other,
	} {
		if got := l.Classify(path); got != want {
			t.Errorf("%s: got %v, want %v", path, got, want)
		}
	}
}
