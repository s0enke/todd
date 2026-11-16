package toy

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

func TestParse(t *testing.T) {
	for _, c := range []struct {
		stdout string
		result lang.Result
		cause  string
	}{
		{"pass calc_test.toy\n", lang.Green, ""},
		{"pass calc_test.toy\nfail sub_test.toy\n", lang.Red, ""},
		{"", lang.Amber, "zero-tests"},
		{"build-failed calc_test.toy\n", lang.Amber, "compile-error"},
	} {
		if r, cause := (Toy{}).Parse([]byte(c.stdout)); r != c.result || cause != c.cause {
			t.Errorf("Parse(%q) = %v, %q; want %v, %q", c.stdout, r, cause, c.result, c.cause)
		}
	}
}
