package runner

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
)

// loggedUnits is Go whose units run only appends to log.
type loggedUnits struct {
	golang.Go
	log string
}

func (k loggedUnits) Units(time.Duration, []lang.Unit) *lang.Analysis {
	return &lang.Analysis{Argv: []string{"sh", "-c", `echo map >> "$1"`, "sh", k.log}}
}

// A production file that does not parse leaves the shadow copy unread: a
// problem, and no map is built (#640).
func TestCoverageMapUnparsedFile(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"go.mod": "module example.com/calc\n\ngo 1.24\n", "calc.go": "package calc\n\nfunc ("})
	k := loggedUnits{log: filepath.Join(t.TempDir(), "runs")}

	_, _, problem := CoverageMap(k, ConfigFrom(nil), root, nil)

	ran, _ := os.ReadFile(k.log) // no log: no run
	if !strings.Contains(problem, "todd could not read the shadow copy (") || len(ran) > 0 {
		t.Errorf("problem %q, runs %q; want the shadow copy's read, and no run", problem, ran)
	}
}
