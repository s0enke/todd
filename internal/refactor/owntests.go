package refactor

import (
	"cmp"
	"path/filepath"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// ownTestsFailed runs the named tests, the cycle's own that the edit of
// file to content touches, on the tree before the edit and with the edit
// at the last green's production, for judge.OwnTestsFailed (#1403). A run
// that can't start is a todd-error.
func ownTestsFailed(l lang.Language, c runner.Config, root, file, content string, names []string) judge.Outcome {
	since := base.For(l, root, c)
	files := map[string]string{file: content}
	for _, f := range since.Changed(root) {
		if l.Classify(f) != lang.Production {
			continue
		}
		files[filepath.FromSlash(f)] = runner.Removed // not there at the last green
		if old, err := since.File(root, f); err == nil {
			files[filepath.FromSlash(f)] = string(old)
		}
	}
	r, cause, units, problem := runner.NamedUnits(l, c, root, nil, names)
	before := judge.State{Result: r, Cause: cause, Units: units}
	r, cause, units, atLastGreen := runner.NamedUnits(l, c, root, files, names)
	if problem := cmp.Or(problem, atLastGreen); problem != "" {
		return judge.Outcome{Next: judge.Final, Verdict: judge.Denied("todd-error", problem)}
	}
	return judge.OwnTestsFailed(names, before, judge.State{Result: r, Cause: cause, Units: units})
}
