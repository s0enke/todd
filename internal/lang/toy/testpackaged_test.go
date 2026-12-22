package toy

import (
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// Toy gives back the dirs WithTestPackages set, as Go does (#1684); none
// for none.
func TestTestPackagesAreTheDirsSet(t *testing.T) {
	for _, dirs := range [][]string{{"fixture", "helper"}, nil} {
		p, ok := Toy{}.WithTestPackages(dirs).(lang.TestPackager)
		if !ok {
			t.Fatal("toy is no lang.TestPackager")
		}
		if got := p.TestPackages(); !reflect.DeepEqual(got, dirs) {
			t.Errorf("TestPackages() = %#v, want %#v", got, dirs)
		}
	}
}
