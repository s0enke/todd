package golang

import (
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
)

var _ lang.Preparer = Go{}

// A package's mutation runs share one preamble (#974): its argv is a run's
// with --todd-prepare, and it leaves the time of its tests in
// .todd-preamble.json. A base-repo prefix may lead. A prepared run with
// todd's own limit keeps it, whatever limit core gives (#1136).
func TestPreparer(t *testing.T) {
	timed, _ := Go{}.Mutation("calc", []string{"Add"})
	timed = append([]string{"base"}, timed...)
	limited, _ := Go{}.TestsMutation("calc", nil, []string{"TestAdd"}, 30*time.Second)

	argv, file := Go{}.Preamble(timed)

	if want := []string{"base", "sh", "-c", mutagoRun, "sh", "--todd-limit=0", "--todd-run=", "--todd-prepare", "--match=^(Add)$", "./calc"}; !slices.Equal(argv, want) || file != ".todd-preamble.json" {
		t.Errorf("Preamble = %q, %q; want %q, .todd-preamble.json", argv, file, want)
	}
	if got, want := (Go{}).Planned(limited, lang.MutationRun{Limit: 15 * time.Second}), []string{"sh", "-c", mutagoRun, "sh", "--todd-limit=30", "--todd-run=^(TestAdd)$", "--todd-checked", "./calc"}; !slices.Equal(got, want) {
		t.Errorf("todd's limit: Planned = %q, want %q", got, want)
	}
}
