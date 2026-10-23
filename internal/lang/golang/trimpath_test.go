package golang

import (
	"strings"
	"testing"
	"time"
)

// Mutation and coverage runs build with -trimpath, child builds included:
// shadow copies differ in path, and without it every run misses Go's build
// cache and adds to it (#138).
func TestToolBuildsTrimPaths(t *testing.T) {
	mutation, _ := Go{}.Mutation("calc", time.Second, nil)
	coverage, _ := Go{}.Coverage("calc", []string{"TestAdd"})
	for name, argv := range map[string][]string{
		"mutation": mutation,
		"coverage": coverage,
		"units":    Go{}.Units("1m", nil).Argv,
	} {
		if !strings.Contains(strings.Join(argv, " "), `GOFLAGS="-trimpath $GOFLAGS"`) {
			t.Errorf("%s should run with -trimpath in GOFLAGS: %q", name, argv)
		}
	}
}
