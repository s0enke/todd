package runner

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// unitsUnderLink is toy whose units helper lies in the directory helper and
// whose units command leaves the file ran.
type unitsUnderLink struct {
	toy.Toy
	ran string
}

func (u unitsUnderLink) Units(time.Duration, []lang.Unit) *lang.Analysis {
	return &lang.Analysis{Files: map[string][]byte{"helper/x": []byte("x\n")}, Argv: []string{"touch", u.ran}}
}

// A helper that can't be written, here under a link of the project, stops the
// coverage run before its command starts (#1480).
func TestCoverageUnitsRunsNothingOnAWriteError(t *testing.T) {
	t.Parallel()
	shadow, outside := setDir(t)
	linkAt(t, filepath.Join(shadow, "helper"), outside)
	ran := filepath.Join(t.TempDir(), "ran")

	werr, timedOut, err, cov, perr := CoverageUnits(unitsUnderLink{ran: ran}, ConfigFrom(nil), nil, shadow)

	if !errors.Is(werr, UnderLinkError{File: "helper/x", Link: "helper"}) {
		t.Errorf("write error %v, want helper/x under the link helper", werr)
	}
	if timedOut || err != nil || perr != nil || cov.Units != nil {
		t.Errorf("timed out %v, run error %v, parse error %v, units %v; want none", timedOut, err, perr, cov.Units)
	}
	if _, err := os.Stat(ran); !os.IsNotExist(err) {
		t.Errorf("the command ran (%v)", err)
	}
	holds(t, filepath.Join(outside, "x"), "now\n")
}
