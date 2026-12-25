package refactor

import (
	"cmp"
	"os"
	"path/filepath"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/vcs"
)

// ownTestsFailed runs the named tests, the cycle's own that the edit of
// file to content touches, on the tree before the edit and with the edit
// at the last green's production, for judge.OwnTestsFailed (#1403). A run
// that can't start is a todd-error. Another test changed since the last
// green goes with both runs: in another test file, or in the edited file
// as the run reads it (before the edit, one the edit deletes too).
func ownTestsFailed(vcs vcs.VCS, l lang.Language, c runner.Config, root, file, content string, names []string) judge.Outcome {
	since := base.For(vcs, l, root, c)
	files := map[string]string{file: content}
	last, _ := since.FileBy(cycle.VCS, root, file) // nil if none
	others := cycle.OthersChanged(l, last, []byte(content), names)
	changed := since.ChangedBy(vcs, root)
	for _, f := range changed {
		if k := l.Classify(f); k != lang.Production {
			others = others || k == lang.Test && filepath.FromSlash(f) != filepath.Clean(file)
			continue
		}
		files[filepath.FromSlash(f)] = runner.Removed // not there at the last green
		if old, err := since.FileBy(cycle.VCS, root, f); err == nil {
			files[filepath.FromSlash(f)] = string(old)
		}
	}
	onDisk, _ := os.ReadFile(filepath.Join(root, file))
	r, cause, units, problem := runner.NamedUnits(vcs, l, c, root, nil, names)
	before := judge.State{Result: r, Cause: cause, Units: units, OtherTestsChanged: others || cycle.OthersChanged(l, last, onDisk, names)}
	r, cause, units, atLastGreen := runner.NamedUnits(vcs, l, c, root, files, names)
	if problem := cmp.Or(problem, atLastGreen); problem != "" {
		return judge.Outcome{Next: judge.Final, Verdict: judge.Denied("todd-error", problem)}
	}
	return judge.OwnTestsFailed(names, before, judge.State{Result: r, Cause: cause, Units: units, OtherTestsChanged: others, ChangedSinceLastGreen: changed})
}
