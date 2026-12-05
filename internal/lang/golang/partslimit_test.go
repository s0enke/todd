package golang

import (
	"fmt"
	"slices"
	"testing"
)

// Pass one's parts and reruns take their limit from Q84's rule (#754):
// runner.Limit of the preamble's timed run, twice that plus 10 s, rounded
// to the second. A shard (--todd-limit=0) and a rerun (--todd-limit=alone,
// after Rerun) get the same one, so they agree (Q77). Concrete numbers,
// not the rule mirrored: 7.3 s is 2*7.3+10 = 24.6, rounded to 25; 7.2 s is
// 24.4, rounded to 24.
func TestPartsLimitFromRule(t *testing.T) {
	timed, _ := Go{}.Mutation("calc", []string{"Add"})
	rerun := Go{}.Rerun(timed, "m1")
	for _, c := range []struct {
		name   string
		testns int64
		want   string
	}{
		{"rounds up", 7300000000, "--todd-limit=25"},
		{"rounds down", 7200000000, "--todd-limit=24"},
	} {
		prepared, _, err := Go{}.Prepare([]byte(fmt.Sprintf(`{"test_ns": %d, "ns": 1}`, c.testns)))
		if err != nil {
			t.Fatalf("%s: Prepare: %v", c.name, err)
		}
		if got := prepared(timed); !slices.Contains(got, c.want) {
			t.Errorf("%s: parts = %q, want %s", c.name, got, c.want)
		}
		if got := prepared(rerun); !slices.Contains(got, c.want) {
			t.Errorf("%s: rerun = %q, want %s", c.name, got, c.want)
		}
	}
}
