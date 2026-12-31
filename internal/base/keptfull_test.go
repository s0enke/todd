package base

import (
	"errors"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/testrun"
)

// keptFull is a store that cannot save the map of the last green (#1726).
type keptFull struct{ testrun.KeptMaps }

func (keptFull) SaveLastGreen(string, covermap.Taken) error { return errors.New("the store is full") }
