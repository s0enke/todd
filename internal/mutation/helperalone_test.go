package mutation

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// aloneHelper is a pass-one helper whose run ends at once and leaves no
// report.
type aloneHelper struct{ toy.Toy }

func (aloneHelper) Mutation(string, []string) ([]string, string) {
	return []string{"true"}, "report"
}

// A package's helper run waits while a rerun alone holds Q77's lock, so
// with packages at once (#1427) none runs beside it.
func TestHelperSetWaitsForARerunAlone(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n"})
	l := preparingPassOne{helper: aloneHelper{toy.Toy{}}}
	c := runner.Config{MutationTimeout: time.Minute, TestTimeout: time.Minute}
	done := make(chan struct{})

	runner.Alone.Lock()
	go func() {
		defer close(done)
		helperSet(l, l, l, c, l.ParseMutation, root, ".", nil, nil, nil, nil, helperRun{})
	}()
	select {
	case <-done:
		t.Error("the helper ran while a rerun alone held the lock")
	case <-time.After(500 * time.Millisecond):
	}
	runner.Alone.Unlock()
	<-done
}
