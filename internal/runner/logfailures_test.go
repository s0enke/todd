package runner

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/lang"
)

// failedLines is an adapter whose runs failed with these lines.
type failedLines struct {
	lang.Language
	out []lang.Failure
}

func (f failedLines) FailedOutput([]byte) []lang.Failure { return f.out }

// Each failed unit is told with its last 100 output lines and how many it cut
// (#802); an adapter that reads no output tells of none.
func TestLogFailuresKeepsEachFailedUnitsLastLines(t *testing.T) {
	var long []string
	for i := range 150 {
		long = append(long, fmt.Sprint("l", i))
	}
	for name, c := range map[string]struct {
		l    lang.Language
		want []string
	}{
		"failed units": {failedLines{out: []lang.Failure{{Package: "p", Test: "U", Lines: []string{"a", "b"}}, {Package: "p", Test: "T", Lines: long}}}, []string{
			"p T " + strings.Join(long[50:], "\n") + " 50",
			"p U a\nb 0",
		}},
		"no output read": {nil, nil},
	} {
		t.Run(name, func(t *testing.T) {
			var heard domaineventtest.Memory

			LogFailures(c.l, Exec{Events: &heard}, []byte("stdout"))

			var got []string
			for _, e := range eventsOf[domainevent.TestFailed](&heard) {
				got = append(got, fmt.Sprint(e.Package, " ", e.Test, " ", e.Output, " ", e.Truncated))
			}
			if slices.Sort(got); fmt.Sprint(got) != fmt.Sprint(c.want) {
				t.Errorf("got %q, want %q", got, c.want)
			}
		})
	}
}
