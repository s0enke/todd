package mutation

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// unsplittable is a listedPassOne whose listing does not split.
type unsplittable struct{ listedPassOne }

func (unsplittable) Parts([]byte, int) ([]map[string]string, error) {
	return nil, errors.New("no split")
}

// A listing that does not read stops the helper's run before it starts, with
// that problem (#1137).
func TestSetByHelperListingDoesNotSplit(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	var got lang.PassOneRun
	l := unsplittable{newListedPassOne(t, "", &got)}
	c := runner.Config{MutationTimeout: time.Minute, PassOne: true}

	set, problem := setByAnswering(l, plainSelection(l, c, root), c, parseStatus("e"), root, ".", nil, []string{"A"})

	if set != nil || !strings.Contains(problem, "no split") || got.Limit != 0 {
		t.Errorf("set %v, problem %q, helper run %+v; want only the listing's problem", set, problem, got)
	}
}

// A stored helper report that does not read is the problem of the run, and
// the helper does not run again (#1099).
func TestSetByHelperStoredReportDoesNotRead(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	dir := t.TempDir()
	base := preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, filepath.Join(dir, "argvs")}, filepath.Join(dir, "log"), "echo 7 > pre"}
	l := preparingPassOne{base, resolveRun{script: "exit 3"}}
	c := runner.Config{MutationTimeout: time.Minute, TestTimeout: time.Minute, PassOne: true, Cache: t.TempDir()}
	c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root}
	c.Outcomes.Start(git.Adapter{}, c).PutReport(nil, func(func([]lang.Unit) time.Duration) []string {
		argv, _ := l.Mutation(".", []string{"A"})
		return append(argv, "pass-one helper fp")
	}, []byte("e e1\n"))
	unreadable := func([]byte) ([]lang.Mutant, error) { return nil, errors.New("no report") }

	set, problem := setByAnswering(l, plainSelection(l, c, root), c, unreadable, root, ".", nil, []string{"A"})

	if set != nil || !strings.Contains(problem, "no report") {
		t.Errorf("set %v, problem %q; want only the stored report's problem", set, problem)
	}
}
