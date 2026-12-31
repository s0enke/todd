package runwire

import (
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// echoUnits is toy whose coverage map run prints one unit for each unit it
// is asked for, test_add and test_sub when asked for all, instead of running
// a toolchain. It records what each run was asked for.
type echoUnits struct {
	toy.Toy
	asked *[][]string
}

func (k echoUnits) Units(_ time.Duration, only []lang.Unit) *lang.Analysis {
	names := []string{"test_add", "test_sub"}
	if only != nil {
		names = nil
		for _, u := range only {
			names = append(names, u.Test)
		}
	}
	*k.asked = append(*k.asked, names)
	units := ""
	for _, n := range names {
		units += "pass " + n + "\n"
	}
	return &lang.Analysis{Argv: []string{"printf", "%s", units}}
}
