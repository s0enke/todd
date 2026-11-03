package check

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
)

// Pass 2 times each set of units once on the unmutated code (#390), and each
// set gets its own limit: twice that run plus 10 s. TestSlow marks each run.
func TestTimedLimitPerSetOfUnits(t *testing.T) {
	marks := filepath.Join(t.TempDir(), "marks")
	root := committed(t, map[string]string{
		"go.mod":       "module example.com/calc\n\ngo 1.24\n",
		"calc_test.go": "package calc\n\nimport (\n\t\"os\"\n\t\"testing\"\n\t\"time\"\n)\n\nfunc TestFast(t *testing.T) {}\n\nfunc TestSlow(t *testing.T) {\n\tf, err := os.OpenFile(" + strconv.Quote(marks) + ", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)\n\tif err != nil {\n\t\tt.Fatal(err)\n\t}\n\t_, _ = f.WriteString(\"x\")\n\t_ = f.Close()\n\ttime.Sleep(10 * time.Second)\n}\n",
	})
	l, c := golang.Go{}, LoadConfig()
	slowUnits := []lang.Unit{{Package: "example.com/calc", Test: "TestSlow"}}
	limit := timedLimit(l, c, root, nil)

	slow := limit(slowUnits)
	fast := limit([]lang.Unit{{Package: "example.com/calc", Test: "TestFast"}})
	again := limit(slowUnits)

	if d, err := time.ParseDuration(slow.testTimeout); err != nil || d < 30*time.Second {
		t.Errorf("TestSlow's limit %q, want at least twice its 10 s run plus 10 s", slow.testTimeout)
	}
	if d, err := time.ParseDuration(fast.testTimeout); err != nil || d >= 30*time.Second {
		t.Errorf("TestFast's limit %q, want its own: twice its run plus 10 s, under TestSlow's", fast.testTimeout)
	}
	if again.testTimeout != slow.testTimeout {
		t.Errorf("TestSlow's limit %q, then %q: want the first timing kept", slow.testTimeout, again.testTimeout)
	}
	if b, err := os.ReadFile(marks); err != nil || len(b) != 1 {
		t.Errorf("TestSlow ran %q times (%v), want once: a set is timed once", b, err)
	}
}
