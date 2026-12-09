package mutation

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// limitCapturingPassOne is a preparingPassOne that records the run Set hands
// its PassOneFor (#1135).
type limitCapturingPassOne struct {
	preparingPassOne
	got *lang.PassOneRun
}

func (p limitCapturingPassOne) PassOneFor(run lang.PassOneRun) lang.Language {
	*p.got = run
	return p.preparingPassOne.PassOneFor(run)
}

// Core sends pass one's limit on every run (#1135): a run without a selection
// carries Q84's limit for the preamble's timed run, so the adapter derives
// none of its own.
func TestSetPassOneSendsTheLimit(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	dir := t.TempDir()
	argvs, log := filepath.Join(dir, "argvs"), filepath.Join(dir, "log")
	base := preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, argvs}, log, "echo 7 > pre"}
	var got lang.PassOneRun
	l := limitCapturingPassOne{preparingPassOne{base, resolveRun{script: "printf 'e e1\\n' > report"}}, &got}
	c := runner.Config{MutationTimeout: time.Minute, PassOne: true}

	if _, problem := Set(l, l, c, parseStatus("e"), root, ".", nil, []string{"A"}); problem != "" {
		t.Fatal(problem)
	}

	if want := runner.Limit(7 * time.Millisecond); got.Limit != want || got.Tests != nil {
		t.Errorf("run limit %v, tests %v; want %v for all the tests", got.Limit, got.Tests, want)
	}
}
