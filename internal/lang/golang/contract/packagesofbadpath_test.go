package contract

import (
	"maps"
	"testing"
)

// go list matches a folder whose name is no import path, but gives its package
// no dir and no module (#2201): its file is absent, and the other files are
// present.
func TestPackagesOfBesideABadImportPath(t *testing.T) {
	t.Parallel()

	got := packagesOf(t, map[string]string{
		"go.mod":       "module example.com/calc\n\ngo 1.24\n",
		"calc.go":      "package calc\n",
		"foo bar/x.go": "package x\n",
	})

	if want := map[string]string{"calc.go": "example.com/calc"}; !maps.Equal(got, want) {
		t.Errorf("packages %v, want %v", got, want)
	}
}
