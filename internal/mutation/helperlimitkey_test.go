package mutation

import (
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
)

// The pass-one helper's store key holds the run's test selection and no
// limit (#1743, #1096): a limit 23 s, then 22 s, is one key; another
// selection is another (#1237).
func TestHelperArgvKeysNoLimit(t *testing.T) {
	key := func(tests []string, limit time.Duration) []string {
		m := running{Language: limited{}, t: limited{}, tests: tests, limit: limit}
		return helperArgv(m, preparingPassOne{}, lang.CoverageMap{}, ".", []string{"add"})
	}
	if a, b := key([]string{"test_add"}, 23*time.Second), key([]string{"test_add"}, 22*time.Second); !slices.Equal(a, b) {
		t.Errorf("keys %q and %q differ by the limit alone", a, b)
	}
	if a, b := key([]string{"test_add"}, 23*time.Second), key([]string{"test_add", "test_sub"}, 23*time.Second); slices.Equal(a, b) {
		t.Errorf("another selection has the same key %q", a)
	}
}
