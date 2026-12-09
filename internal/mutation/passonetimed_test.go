package mutation

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// timedApartPassOne is a limitCapturingPassOne whose preamble's own time
// (build and self-check) is longer than its tests' timed run.
type timedApartPassOne struct{ limitCapturingPassOne }

func (timedApartPassOne) Times([]byte) (time.Duration, time.Duration, error) {
	return 7 * time.Second, 50 * time.Second, nil
}

// Pass one's limit has the prepared runs' base (#1075): Q84's rule of the
// unmutated tests' timed run, not of the preamble's own time.
func TestSetPassOneLimitIsOfTheTimedRun(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	dir := t.TempDir()
	argvs, log := filepath.Join(dir, "argvs"), filepath.Join(dir, "log")
	base := preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, argvs}, log, "echo 7 > pre"}
	var got lang.PassOneRun
	l := timedApartPassOne{limitCapturingPassOne{preparingPassOne{base, resolveRun{script: "printf 'e e1\\n' > report"}}, &got}}
	c := runner.Config{MutationTimeout: time.Minute, PassOne: true}

	if _, problem := Set(l, l, c, parseStatus("e"), root, ".", nil, []string{"A"}); problem != "" {
		t.Fatal(problem)
	}

	if want := runner.Limit(7 * time.Second); got.Limit != want {
		t.Errorf("run limit %v, want %v of the timed run", got.Limit, want)
	}
}
