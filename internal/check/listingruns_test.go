package check

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// listingOf is toy whose dependency listing is the shell script in it.
type listingOf struct {
	toy.Toy
	script string
}

func (k listingOf) DepsCommand() []string { return []string{"sh", "-c", k.script} }

// A listing that times out, never starts or exits non-zero after printing
// gives no kind: the kind is unknown, never production (#1684).
func TestListingThatTimesOutOrNeverStartsIsAProblem(t *testing.T) {
	t.Setenv("TODD_EXEC", "")
	for _, tc := range []struct {
		name, script string
		dir          func(t *testing.T) string
		want         string
	}{
		{"it times out", "sleep 60", func(t *testing.T) string { return t.TempDir() }, "timed out true"},
		{"it never starts", "sleep 60", func(t *testing.T) string { return filepath.Join(t.TempDir(), "gone") }, "no such file or directory"},
		{"it prints and exits 3", "echo built; exit 3", func(t *testing.T) string { return t.TempDir() }, "exit 3"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := runner.LoadConfig()
			if tc.script == "sleep 60" {
				c.After = func(time.Duration) <-chan time.Time { // the timeout is up at once
					fired := make(chan time.Time, 1)
					fired <- time.Time{}
					return fired
				}
			}
			l := listingOf{script: tc.script}

			dirs, problem := base.TestPackagesIn(l, l, c, tc.dir(t))

			if dirs != nil || !strings.Contains(problem, tc.want) {
				t.Errorf("got %v, %q; want no dirs and a problem with %q", dirs, problem, tc.want)
			}
		})
	}
}
