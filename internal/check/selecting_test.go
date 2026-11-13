package check

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/mutation"
	"github.com/s0enke/todd/internal/runner"
)

// vendoring is an adapter with a vendor folder that cannot run only some
// tests, as PHP's.
type vendoring struct{ lang.Language }

func (vendoring) Vendor() (dir, lock string) { return "vendor", "composer.lock" }

// An adapter that cannot run only some tests stays itself (#497): a wrapper
// would hide its other abilities, as the vendor folder PHP's mutation run
// needs in the shadow copy.
func TestTestsSelectingLeavesOtherAdaptersAlone(t *testing.T) {
	l := vendoring{}

	got := mutation.Selecting(l, func(string, []string) lang.Language { return l })

	if dirs := runner.VendorOf(got); !slices.Equal(dirs, []string{"vendor"}) {
		t.Errorf("vendor folders %q, want [vendor]", dirs)
	}
}
