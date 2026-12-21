package mutation

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/toddignore"
)

// deferringPassOne is a pass-one helper whose run lists t1 as timed out
// ("t"), and whose alone run lets it escape; it keeps each run it was given
// in runs.
type deferringPassOne struct {
	preparingPassOne
	runs *[]lang.PassOneRun
}

func (d deferringPassOne) PassOneFor(run lang.PassOneRun) lang.Language {
	*d.runs = append(*d.runs, run)
	if run.Reruns == "alone" {
		return resolveRun{script: "printf 'e t1\\n' > report"}
	}
	return resolveRun{script: "printf 'e e1\\nk k1\\nt t1\\n' > report"}
}

func (deferringPassOne) PassOneStats(b []byte) lang.PassOneStats {
	var s lang.PassOneStats
	for _, id := range reportIDs(b, "t") {
		s.TimedOut = append(s.TimedOut, lang.Mutant{ID: id, File: "calc.toy", Line: 2})
	}
	return s
}

// Resolve: a timed-out mutant takes its rerun's verdict, e or k.
func (deferringPassOne) Resolve(b []byte, reruns map[string][]byte) ([]byte, error) {
	var out []string
	for _, line := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		if st, id, _ := strings.Cut(line, " "); st == "t" {
			switch {
			case slices.Contains(reportIDs(reruns[id], "e"), id):
				line = "e " + id
			case slices.Contains(reportIDs(reruns[id], "k"), id):
				line = "k " + id
			default:
				return nil, fmt.Errorf("no verdict for %s", id)
			}
		}
		out = append(out, line)
	}
	return []byte(strings.Join(out, "\n") + "\n"), nil
}

// TestSetByRerunsTimedOutAlone through SetBy (#1427): a helper report that
// lists a mutant as timed out reruns it in one helper run of its own, on its
// own, and the rerun's verdict counts: t1 escaped.
func TestSetByRerunsTimedOutAlone(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	dir := t.TempDir()
	argvs, log := filepath.Join(dir, "argvs"), filepath.Join(dir, "log")
	var runs []lang.PassOneRun
	l := deferringPassOne{preparingPassOne{preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, argvs}, log, "echo 7 > pre"}, nil}, &runs}
	c := runner.Config{MutationTimeout: time.Minute, PassOne: true}

	set, problem := SetBy(toddignore.VCS, l, plainSelection(l, c, root), c, parseStatus("e"), root, ".", nil, []string{"A"})
	if problem != "" {
		t.Fatal(problem)
	}

	if !set[lang.Mutant{ID: "t1"}] || !set[lang.Mutant{ID: "e1"}] || len(set) != 2 {
		t.Errorf("set = %v; want e1 and t1, which escaped its rerun alone", set)
	}
	if len(runs) != 2 || runs[1].Reruns != "alone" || len(runs[1].Mutants) != 1 || runs[1].Mutants[0].Mutant.ID != "t1" {
		t.Errorf("helper runs = %+v; want a second, alone, of t1 only", runs)
	}
}
