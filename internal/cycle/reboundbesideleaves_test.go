package cycle

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// A test that leaves with its import takes its bindings with it: it is no
// declaration that the edit leaves alone, also if the code outside functions
// is not that of the last green (#2232, #1957).
func TestReboundBesideOfATestThatLeaves(t *testing.T) {
	const (
		file = "calc_test.toy"
		kept = "limit=1\ntest_a() {\nassert 1\n}\n"
		gone = "test_b() {\nassert 2\n}\n"
	)
	limit := []lang.Binding{{Name: "x.F", Path: "x"}}
	was := lang.Bindings{file: {"limit": limit, "test_b": {{Name: "y.F", Path: "y"}}}}
	is := lang.Bindings{file: {"limit": limit}}

	got, err := ReboundBeside(importing{}, file, nil, []byte(". ./x.toy\n. ./y.toy\n"+kept+gone), []byte(". ./x.toy\n"+kept), func() (lang.Bindings, lang.Bindings, error) {
		return was, is, nil
	})

	if got || err != nil {
		t.Errorf("got %v and the error %v, want false", got, err)
	}
}
