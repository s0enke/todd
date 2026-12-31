package golang

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
)

// The units command gets the tests to run on stdin (#1808): null is every
// test, an empty list none.
func TestUnitsListOnStdin(t *testing.T) {
	for name, c := range map[string]struct {
		only []lang.Unit
		want string
	}{
		"every test":   {nil, "null"},
		"no test":      {[]lang.Unit{}, "[]"},
		"listed tests": {[]lang.Unit{{Package: "p", Test: "TestA"}}, `[{"Package":"p","Test":"TestA"}]`},
	} {
		if got := string(Go{}.Units(time.Minute, c.only).Stdin); got != c.want {
			t.Errorf("%s: stdin %s, want %s", name, got, c.want)
		}
	}
}
