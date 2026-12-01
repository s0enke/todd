package golang

import (
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
)

var _ lang.Preparer = Go{}

// A package's mutation runs share one preamble (#974): its argv is a run's
// with --todd-prepare, and it leaves the limits and the time of its tests
// in .todd-preamble.json. A prepared run (a shard, or a rerun after Rerun)
// takes those limits in place of a timed one, a run's for 0 and a rerun's
// for alone, and skips the self-check (--todd-checked); todd's own limit
// stays. A base-repo prefix may lead.
func TestPreparer(t *testing.T) {
	timed, _ := Go{}.Mutation("calc", []string{"Add"})
	timed = append([]string{"base"}, timed...)
	limited, _ := Go{}.TestsMutation("calc", nil, []string{"TestAdd"}, 30*time.Second)

	argv, file := Go{}.Preamble(timed)

	if want := []string{"base", "sh", "-c", mutagoRun, "sh", "--todd-limit=0", "--todd-run=", "--todd-prepare", "--match=^(Add)$", "./calc"}; !slices.Equal(argv, want) || file != ".todd-preamble.json" {
		t.Errorf("Preamble = %q, %q; want %q, .todd-preamble.json", argv, file, want)
	}

	prepared, tests, err := Go{}.Prepare([]byte(`{"limit": 4, "alone": 15, "ns": 2500000000}`))

	if err != nil || tests != 2500*time.Millisecond {
		t.Fatalf("Prepare: %v, %v; want 2.5s", tests, err)
	}
	for _, c := range []struct {
		name       string
		argv, want []string
	}{
		{"timed", timed, []string{"base", "sh", "-c", mutagoRun, "sh", "--todd-limit=4", "--todd-run=", "--todd-checked", "--match=^(Add)$", "./calc"}},
		{"rerun", Go{}.Rerun(timed, "m1"), []string{"base", "sh", "-c", mutagoRun, "sh", "--todd-limit=15", "--todd-run=", "--todd-checked", "--match=^(Add)$", "--run-mutant-id=m1", "./calc"}},
		{"todd's limit", limited, []string{"sh", "-c", mutagoRun, "sh", "--todd-limit=30", "--todd-run=^(TestAdd)$", "--todd-checked", "./calc"}},
	} {
		if got := prepared(c.argv); !slices.Equal(got, c.want) {
			t.Errorf("%s: prepared = %q, want %q", c.name, got, c.want)
		}
	}
	if _, _, err := (Go{}).Prepare([]byte("not json")); err == nil {
		t.Error("Prepare of a broken preamble: no error")
	}
}
