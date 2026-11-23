package todd_test

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"
)

// The guard's exec prefix builds its image before each run, quietly:
// compose run never rebuilds an image it has, and build progress on
// stdout would corrupt the tools' output (#895).
func TestGuardExecBuildsQuietly(t *testing.T) {
	t.Parallel()
	b, err := os.ReadFile(".claude/settings.json")
	if err != nil {
		t.Fatal(err)
	}
	var v struct {
		Env struct {
			Exec string `json:"TODD_EXEC"`
		}
	}
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatal(err)
	}
	argv := strings.Fields(v.Env.Exec)
	run := slices.Index(argv, "run")
	if run < 0 {
		t.Fatalf("TODD_EXEC %q: no compose run", v.Env.Exec)
	}
	for _, flag := range []string{"--build", "--quiet-build"} {
		if !slices.Contains(argv[run+1:len(argv)-1], flag) {
			t.Errorf("TODD_EXEC %q: want %s on its run", v.Env.Exec, flag)
		}
	}
}
