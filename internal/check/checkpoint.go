package check

import (
	"maps"
	"slices"
	"time"

	basepkg "github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/mutation"
	"github.com/s0enke/todd/internal/parsing"
	"github.com/s0enke/todd/internal/refactor"
	"github.com/s0enke/todd/internal/result"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runport"
	"github.com/s0enke/todd/internal/vcs"
)

// CheckTree judges a checkpoint: the working tree of the project at root
// against the base tree-ish (#276). An adapter that parses through the exec
// prefix (lang.Parser) parses from root, once for all its files (#305).
func CheckTree(vcs vcs.VCS, l lang.Language, c runner.Config, root, base string) (verdict judge.Verdict) {
	defer func(start time.Time) {
		c.LogLine("checkpoint", "base", base, "verdict", verdict.Verdict, "cause", verdict.Cause, "ms", time.Since(start).Milliseconds())
	}(time.Now())
	if l == nil {
		return judge.Denied("todd-error", "todd found no project root at or above "+root+": run todd inside a project (a go.mod marks one)")
	}
	if c.Bad != nil {
		return judge.Denied("todd-error", c.Bad.Error())
	}
	c = runner.WithRoot(c, root)
	c.Base = "HEAD" // until #280
	l = parsing.Wrap(l, root, func(stdin []byte, argv []string) ([]byte, error) {
		c := c
		c.Stdin = stdin
		stdout, _, _, err := c.Run(root, c.TestTimeout, argv)
		return stdout, err
	})
	if !git.KnownBase(root, base) {
		return judge.Denied("todd-error", "git does not know the base "+base+": pass a branch, tag or commit")
	}
	// A changed lock file: the mounted vendor folder may not match it (#287).
	if v, ok := l.(lang.Vendored); ok {
		if dir, lock := v.Vendor(); git.LockDiffers(root, base, lock) {
			return judge.Verdict{Verdict: "allow", Cause: "skipped", Reason: lock + " differs from " + base + ": the mounted " + dir + "/ may not match it, so todd skips this checkpoint"}
		}
	}
	if cycle.CodeUnchangedSince(l, root, c.Base) {
		return judge.Allow("code-unchanged")
	}
	headMap(result.Kept, Kept, vcs, l, c, root)
	r, _, problem := result.Of(result.Kept, vcs, l, c, root, nil)
	if problem != "" {
		return judge.Denied("todd-error", problem)
	}
	if r != lang.Green {
		return judge.Denied(r.String(), "a checkpoint needs a green tree: make the tests pass, then check again")
	}
	files := cycle.ChangedFiles(vcs, l, root, c.Base, lang.Production)
	if len(files) == 0 {
		return testsSinceBase(result.Kept, mutation.Kept, refactor.Kept, Kept, basepkg.Kept, vcs, l, c, root)
	}
	// The base is HEAD until #280. From red, the whole change since the
	// base meets the over-implemented rule. With no test changed, or changed
	// tests that pass on the base's production code, it is a refactor and
	// meets the untested-change rule (Q75).
	before := baseState(result.Kept, vcs, l, c, root)
	file := slices.Min(slices.Collect(maps.Keys(files)))
	return checkRed(result.Kept, mutation.Kept, refactor.Kept, Kept, basepkg.Kept, vcs, l, c, root, file, files[file], before)
}

func baseState(kept runport.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root string) judge.State {
	before := judge.State{Result: lang.Red}
	if len(cycle.ChangedFiles(vcs, l, root, c.Base, lang.Test)) == 0 || baseGreen(kept, vcs, l, c, root) {
		before.Result = lang.Green
	}
	return before
}
