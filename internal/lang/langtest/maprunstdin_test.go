package langtest

import (
	"fmt"
	"maps"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// unitsStdin is toy whose units command prints what it gets on stdin.
type unitsStdin struct{ toy.Toy }

func (unitsStdin) Units(time.Duration, []lang.Unit) *lang.Analysis {
	return &lang.Analysis{Stdin: []byte("package piped\n"), Argv: []string{"cat"}}
}

// The run of the coverage map gets the Stdin of its analysis (#1808).
func TestMapRunPassesStdin(t *testing.T) {
	t.Parallel()

	m, err := mapRun(unitsStdin{}, t.TempDir(), runner.Exec{}, fmt.Errorf)

	if want := map[string]string{".": ".", "piped": "piped"}; err != nil || !maps.Equal(m.Packages, want) {
		t.Errorf("packages %v (%v), want %v", m.Packages, err, want)
	}
}
