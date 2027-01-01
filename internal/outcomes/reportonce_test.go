package outcomes

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
)

// A question about a report builds the command of its key once, also on a hit,
// where the clone of the report is read too (#2084).
func TestAReportQuestionBuildsItsCommandOnce(t *testing.T) {
	c := &Check{store: Open(t.TempDir()), base: Run{Root: "/p", Tree: Tree{"a.go": "1111"}}}
	built := 0
	mutago := func(func([]lang.Unit) time.Duration) []string {
		built++
		return []string{"mutago"}
	}
	c.PutReport(nil, mutago, []byte("a report"))
	built = 0

	if _, _, ok := c.ReportFrom(nil, mutago); !ok || built != 1 {
		t.Errorf("hit %v, the command built %d times; want a hit and 1", ok, built)
	}
}
