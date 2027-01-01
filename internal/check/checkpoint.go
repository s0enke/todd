package check

import (
	"maps"
	"slices"
	"time"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/mutants/mode"
	"github.com/s0enke/todd/internal/parsing"
	"github.com/s0enke/todd/internal/result"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/vcs"
)

// CheckTree judges a checkpoint: the working tree of the project at root
// against the base tree-ish (#276). An adapter that parses through the exec
// prefix (lang.Parser) parses from root, once for all its files (#305).
func CheckTree(broker runner.MapsBroker, kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root, base string) (verdict judge.Verdict) {
	defer func(start time.Time) {
		loads, loading := c.Listings.Loads() // of the type checker (#2234)
		c.LogLine("checkpoint", "base", base, "verdict", verdict.Verdict, "cause", verdict.Cause, "ms", time.Since(start).Milliseconds(), "mutants_off", c.Mutants == mode.Off, "bindings_loads", loads, "bindings_ms", loading.Milliseconds())
	}(time.Now())
	port := watch(vcs, root)
	vcs = port
	defer func() { verdict = port.or(verdict) }()
	if l == nil {
		return judge.Denied("todd-error", "todd found no project root at or above "+root+": run todd inside a project (a go.mod marks one)")
	}
	if c.Bad != nil {
		return judge.Denied("todd-error", c.Bad.Error())
	}
	c = runner.WithProject(vcs, c, root)
	c.Base = "HEAD" // until #280
	c.Listings = &runner.Listings{}
	c.Checkpoint = &runner.OutcomeCache{Lang: l, Root: root}
	l = parsing.Wrap(l, root, func(stdin []byte, argv []string) ([]byte, error) {
		c := c
		c.Stdin = stdin
		stdout, _, _, err := c.Run(root, c.TestTimeout, argv)
		return stdout, err
	})
	if !vcs.Knows(root, base) {
		return judge.Denied("todd-error", "git does not know the base "+base+": pass a branch, tag or commit")
	}
	// A changed lock file: the mounted vendor folder may not match it (#287).
	if v, ok := l.(lang.Vendored); ok {
		dir, lock := v.Vendor()
		differs, err := vcs.Differs(root, base, lock)
		if err != nil { // no run can change this verdict
			return uncompared(lock, err)
		}
		if differs {
			return judge.Verdict{Verdict: "allow", Cause: "skipped", Reason: lock + " differs from " + base + ": the mounted " + dir + "/ may not match it, so todd skips this checkpoint"}
		}
	}
	if cycle.CodeUnchangedSince(vcs, l, root, c.Base) {
		return judge.Allow("code-unchanged")
	}
	if failed := port.first.Load(); failed != nil { // no run can change this verdict
		return *failed
	}
	headMap(kept, vcs, l, c, root) // HEAD's map of HEAD's own kinds
	// A testing helper's code is test code where the candidate tree's
	// listing and the base's tree's both mark its dir (#1684).
	l, problem := judgedKinds(vcs, l, c, root, nil, func() ([]string, string) { return revTestPackages(vcs, l, c, root, c.Base) })
	if problem != "" {
		return judge.Denied("todd-error", problem)
	}
	after, problem := result.State(kept, vcs, l, c, root, nil, false)
	if problem != "" {
		return judge.Denied("todd-error", problem)
	}
	if after.Result != lang.Green {
		return judge.Denied(after.Result.String(), "a checkpoint needs a green tree: make the tests pass, then check again")
	}
	files := cycle.ChangedFiles(vcs, l, root, c.Base, lang.Production)
	if len(files) == 0 {
		return testsSinceBase(broker, kept, vcs, l, c, root)
	}
	// The base is HEAD until #280. From red, the whole change since the
	// base meets the over-implemented rule. With no test changed, or changed
	// tests that pass on the base's production code, it is a refactor and
	// meets the untested-change rule (Q75).
	before, problem := baseState(kept, vcs, l, c, root)
	if problem != "" {
		return judge.Denied("todd-error", problem)
	}
	file := slices.Min(slices.Collect(maps.Keys(files)))
	return prodEditSteps(broker, kept, vcs, l, c, root, file, files[file], before, after)
}

// baseState is the state before the whole change since the base. A problem
// means that todd does not know it.
func baseState(kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root string) (before judge.State, problem string) {
	if len(cycle.ChangedFiles(vcs, l, root, c.Base, lang.Test)) == 0 {
		return judge.State{Result: lang.Green}, ""
	}
	green, problem := baseGreen(kept, vcs, l, c, root)
	if green {
		return judge.State{Result: lang.Green}, problem
	}
	return judge.State{Result: lang.Red}, problem
}
