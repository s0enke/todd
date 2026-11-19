package toy

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// A panic record makes the run amber panic (#815), before a failed test
// and before a package that does not build, as Go's Parse reads a panic.
func TestParsePanic(t *testing.T) {
	for _, stdout := range []string{
		"panic test_boom\n",
		"fail test_sub\npanic test_boom\n",
		"build-failed geo/geo.toy\npackage e2e\npanic test_boom\n",
	} {
		if r, cause := (Toy{}).Parse([]byte(stdout)); r != lang.Amber || cause != "panic" {
			t.Errorf("Parse(%q) = %v, %q; want amber, panic", stdout, r, cause)
		}
	}
}
