package runner

import (
	"fmt"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
)

// A long unit list, a unit repeated once per stale cause, is cut down in
// well under a second (#1532): once ran 18+ minutes on one in a hook.
func TestOnceTakesALongListFast(t *testing.T) {
	var units []lang.Unit
	for i := range 100_000 {
		units = append(units, lang.Unit{Package: fmt.Sprintf("p%d", i%10), Test: fmt.Sprintf("T%d/x%d", i%500, i%7)})
	}

	done := make(chan []lang.Unit, 1)
	go func() { done <- once(units) }()

	select {
	case got := <-done:
		if len(got) != 3500 { // 500 tests (each in one package) × 7 data sets
			t.Errorf("once kept %d units, want 3500", len(got))
		}
	case <-time.After(time.Second):
		t.Fatal("once took over a second on 100k units")
	}
}
