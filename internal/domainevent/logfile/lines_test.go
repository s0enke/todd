package logfile

import (
	"strings"
	"sync"
	"testing"

	"github.com/s0enke/todd/internal/domainevent"
)

// Each event is one more line, in the form of the log file, with its origin
// at the end.
func TestLinesKeepALineForEachEvent(t *testing.T) {
	l := NewLines()

	l.Hear(domainevent.Origin{CheckID: "c1", Route: "weakened"}, domainevent.TestsSelected{Package: "calc", Whole: "new"})
	l.Hear(domainevent.Origin{}, domainevent.StoreMissOfPackage{Store: "red", Package: "calc"})

	got := strings.SplitAfter(l.String(), "\n")
	want := []string{
		`,"level":"INFO","msg":"selection","package":"calc","whole":"new","check_id":"c1","route":"weakened"}` + "\n",
		`,"level":"INFO","msg":"store miss","store":"red","package":"calc"}` + "\n",
		"", // after the last line
	}
	if len(got) != len(want) {
		t.Fatalf("lines %q, want the ends %q", got, want)
	}
	for i := range want {
		if !strings.HasSuffix(got[i], want[i]) {
			t.Errorf("line %q, want the end %q", got[i], want[i])
		}
	}
}

// Work that a check leaves behind at its deadline still emits while the
// lines are read: each event keeps its whole line.
func TestLinesHearAndReadAtOnce(t *testing.T) {
	l := NewLines()
	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() {
			l.Hear(domainevent.Origin{}, domainevent.TestsSelected{Package: "calc"})
			_ = l.String()
		})
	}
	wg.Wait()

	if got := strings.Count(l.String(), `"msg":"selection","package":"calc","whole":""}`+"\n"); got != 50 {
		t.Errorf("%d whole lines, want 50", got)
	}
}
