package runner

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy/toytest"
)

// failedLines is an adapter whose runs failed with these lines.
type failedLines struct {
	lang.Language
	out []lang.Failure
}

func (f failedLines) FailedOutput([]byte) []lang.Failure { return f.out }

// Each failed unit leaves a "failing test" line with its last 100 output
// lines and how many it cut (#802); an adapter that reads no output leaves
// none.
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
			"p T " + strings.Join(long[50:], "\n") + " 50 c1",
			"p U a\nb 0 c1",
		}},
		"no output read": {nil, nil},
	} {
		t.Run(name, func(t *testing.T) {
			log := filepath.Join(t.TempDir(), "log.jsonl")

			LogFailures(c.l, Exec{Log: log, CheckID: "c1"}, []byte("stdout"))

			var got []string
			for _, r := range toytest.Records(t, log) {
				if r["msg"] == "failing test" {
					got = append(got, fmt.Sprint(r["package"], " ", r["test"], " ", r["output"], " ", r["truncated"], " ", r["check_id"]))
				}
			}
			if slices.Sort(got); fmt.Sprint(got) != fmt.Sprint(c.want) {
				t.Errorf("got %q, want %q", got, c.want)
			}
		})
	}
}
