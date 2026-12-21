package mutation

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/toddignore"
)

// TestHelperRunCPULimit (#1439): a run of selected tests carries the
// selection's CPU limit; a run of every test carries none, so the helper
// measures its baseline.
func TestHelperRunCPULimit(t *testing.T) {
	for _, tc := range []struct {
		name string
		pl   helperRun
		want time.Duration
	}{
		{"the selection's", helperRun{tests: []string{"test_add"}, limit: time.Minute, cpu: 3 * time.Second, selected: true}, 3 * time.Second},
		{"none for every test", helperRun{cpu: 3 * time.Second}, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			l := preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, ""}, "", ""}

			por, problem := helperRunOf(toddignore.VCS, l, runner.Config{}, t.TempDir(), ".", nil, []byte("7"), nil, tc.pl)

			if problem != "" {
				t.Fatal(problem)
			}
			if por.CPULimit != tc.want {
				t.Errorf("CPU limit %v; want %v", por.CPULimit, tc.want)
			}
		})
	}
}
