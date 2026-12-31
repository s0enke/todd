package base

import (
	"errors"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun"
)

// keptFull is a store that cannot save the map of the last green (#1726).
type keptFull struct{ testrun.KeptMaps }

func (keptFull) SaveLastGreen(string, covermap.Taken) error { return errors.New("the store is full") }

// fillKept makes the store of the test a keptFull. The test is not parallel.
func fillKept(t *testing.T) {
	was := runner.Kept
	t.Cleanup(func() { runner.Kept = was })
	runner.Kept = keptFull{was}
}
