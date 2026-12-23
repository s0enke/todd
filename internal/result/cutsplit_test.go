package result

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang/toy"
)

// cutOff is toy whose listing prints a record and then runs script.
type cutOff struct {
	toy.Toy
	script string
}

func (k cutOff) DepsCommand() []string {
	return []string{"sh", "-c", "echo 'built\tcalc.toy'; " + k.script}
}

// The package links of a listing that exits non-zero or times out after some
// output are not known: a part of them would leave affected tests out.
func TestSplitDepsOfACutListing(t *testing.T) {
	for _, c := range []struct {
		name, script string
		known        bool
	}{{"whole", "exit 0", true}, {"exits non-zero", "exit 1", false}, {"times out", "exec sleep 30", false}} {
		t.Run(c.name, func(t *testing.T) {
			conf := config()
			if c.name == "times out" {
				conf.After = func(time.Duration) <-chan time.Time { // the timeout is up at once
					fired := make(chan time.Time, 1)
					fired <- time.Time{}
					return fired
				}
			}

			test, build := splitDeps(cutOff{script: c.script}, conf, t.TempDir())

			if (test != nil) != c.known || (build != nil) != c.known {
				t.Errorf("got %v and %v, want known %v", test, build, c.known)
			}
		})
	}
}
