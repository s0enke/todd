package toy

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// A run whose packages hold no test prints only package records: no test
// ran, so it is amber zero-tests (#832), as Go's Parse reads a run without
// a test.
func TestParsePackageRecordsOnly(t *testing.T) {
	r, cause := Toy{}.Parse([]byte("package geo\n"))

	if r != lang.Amber || cause != "zero-tests" {
		t.Errorf("got %v, %q; want amber, zero-tests", r, cause)
	}
}
