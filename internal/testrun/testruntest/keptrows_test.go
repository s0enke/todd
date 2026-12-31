package testruntest

import (
	"errors"
	"testing"

	"github.com/s0enke/todd/internal/testrun"
)

// The Check of a KeptRow takes the answers that the row wants, and tells other
// answers and a save that failed (#1726).
func TestKeptRowCheck(t *testing.T) {
	saves := func(err error) func(testrun.KeptMaps, string, string) error {
		return func(testrun.KeptMaps, string, string) error { return err }
	}
	sees := func(_ testrun.KeptMaps, root, other string) []string { return []string{root, other} }
	for name, c := range map[string]struct {
		row  KeptRow
		fine bool
	}{
		"the wanted answers": {KeptRow{Do: saves(nil), See: sees, Want: []string{"/a", "/b"}}, true},
		"another answer":     {KeptRow{Do: saves(nil), See: sees, Want: []string{"/a", "/c"}}, false},
		"a failed save":      {KeptRow{Do: saves(errors.New("full")), See: sees, Want: []string{"/a", "/b"}}, false},
	} {
		t.Run(name, func(t *testing.T) {
			if err := c.row.Check(nil, "/a", "/b"); (err == nil) != c.fine {
				t.Errorf("Check gives %v, want fine: %v", err, c.fine)
			}
		})
	}
}
