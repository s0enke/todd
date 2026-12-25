package check

import (
	"maps"
	"os"
	"path/filepath"
	"slices"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/result"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testedit"
	"github.com/s0enke/todd/internal/toddignore"
	"github.com/s0enke/todd/internal/vcs"
)

func checkEdit(vcs vcs.VCS, l lang.Language, c runner.Config, root, file, content string) judge.Verdict {
	c.LogLine("check start", "file", file, "root", root) // before any tool runs: which file is under check (#891)
	if !filepath.IsLocal(file) {
		return judge.Denied("todd-error", "the file "+file+" is not inside the project "+root)
	}
	raw := l.Classify(file) // the adapter's own kind, before #629 reclassification
	if raw == lang.Other {
		if filepath.Clean(file) == ".toddignore" {
			return toddignored(vcs, l, root, content)
		}
		return judge.Allow("other")
	}
	if toddignore.Hides(vcs, root, file) {
		return judge.Denied("toddignore-hides-code", "the .toddignore hides "+filepath.ToSlash(file)+" from the guard, a production or test file (#1085): keep code out of .toddignore")
	}
	if cycle.CodeUnchangedBy(l, root, file, content) {
		return judge.Allow("code-unchanged")
	}
	// Only a _test.go file (raw Test): nothing outside its package can use
	// what it adds, so one dir's tests are every use, and an addition no test
	// names (#1052) or a method the flip analysis proves adds no interface
	// (#1054) runs nothing. A test package (#629, raw Production reclassified)
	// is imported from other dirs, so it keeps the judged path.
	if raw == lang.Test && (testedit.UnusedAddition(l, root, file, content) || flipUnused(vcs, l, c, root, file, content)) {
		return judge.Allow("unused-addition")
	}
	if raw == lang.Test && testNotBuilt(vcs, l, c, root, file, content) { // no build compiles it: it runs no test (#1410)
		return judge.Allow("test-not-built")
	}
	// A testing helper's code is test code (#629) where the judged tree's
	// listing and the last green's own tree both mark its dir (#1684).
	l, problem := judgedKinds(vcs, l, c, root, map[string]string{file: content}, func() ([]string, string) {
		return base.LastGreenTestPackages(vcs, l, l.(lang.TestPackager), c, root)
	})
	if problem != "" {
		return judge.Denied("todd-error", problem)
	}
	if l.Classify(file) == lang.Test {
		v := checkTest(vcs, l, c, root, file, content)
		if raw == lang.Production && v.Cause == "test-passes" { // a testing helper: a way out that needs no commit (Q135)
			v.Reason += ". A testing helper is test code (Q104), so no red test earns its change: take the red test back, and any production code no test runs with it, change the helper while the tests are green, then add the test again (#1684)"
		}
		return v
	}
	before, problem := result.BeforeOf(vcs, l, c, root, map[string]string{file: content})
	if problem != "" {
		return judge.Denied("todd-error", problem)
	}
	if o := judge.Transition(lang.Production, before, judge.State{}); o.Next == judge.Final {
		return o.Verdict
	}
	if before.Result == lang.Green { // one run for the verdict and the map (Q91, #548)
		after, problem := result.AfterGreen(vcs, l, c, root, map[string]string{file: content})
		if problem != "" {
			return judge.Denied("todd-error", problem)
		}
		// A removal (#1000): the last green's map says which tests ran
		// the lines the edit deletes. A new file has none to delete.
		m, _ := base.Map(l, c, root)
		old, _ := os.ReadFile(filepath.Join(root, file))
		v := judgeAfter(vcs, before, removal(l, m, file, old, []byte(content), after), l, c, root, file, content, true)
		base.Checked(root) // a green tree ends the skip base (#606)
		return sinceSkipBase(vcs, l, c, root, map[string]string{file: content}, after, after.Cause == "compile-error", v)
	}
	return checkRed(vcs, l, c, root, file, content, before)
}

// toddignored guards an edit to .toddignore. Since #1082 the base honors it,
// so an edit that makes it newly list a production or test file would hide
// that file from the guard: no coverage, no mutants, allowed unjudged (#1085).
// Such an edit is denied; unlisting a file, or listing only non-code, stays an
// allowed other edit.
func toddignored(vcs vcs.VCS, l lang.Language, root, content string) judge.Verdict {
	was := toddignore.Listed(vcs, root)
	for _, f := range slices.Sorted(maps.Keys(toddignore.Lists(vcs, root, content))) {
		if !was[f] && l.Classify(filepath.FromSlash(f)) != lang.Other {
			return judge.Denied("toddignore-hides-code", ".toddignore would newly hide "+f+" from the guard, a production or test file (#1082): keep code out of .toddignore")
		}
	}
	return judge.Allow("other")
}

// toddignoreHides reports whether root's current .toddignore hides file from
// the guard, even a file that does not exist yet (#1085): git.Excludes asks
// git's own matcher with that .toddignore as the only excludes, so .gitignore
// and tracked files do not count. Where git gives no answer it hides nothing.
func toddignoreHides(root, file string) bool {
	ti := filepath.Join(root, ".toddignore")
	return git.Excludes(ti, file)
}

// flipUnused: an edit that only gives old test types methods lands those types
// in Decls (the #1053 rule), so UnusedAddition misses it. Run the flip analysis
// over the method names the edit adds and let FlipUnused fold the types it
// proves gain no interface; a language without the analysis folds nothing. An
// analysis that cannot run leaves the types out of noflip, which FlipUnused
// treats as flips, the fail-safe (#1054).
func flipUnused(vcs vcs.VCS, l lang.Language, c runner.Config, root, file, content string) bool {
	flip := runner.Flip(vcs, l, c, root, map[string]string{file: content})
	if flip == nil {
		return false
	}
	old, _ := os.ReadFile(filepath.Join(root, file))
	e, _ := testedit.Changes(l, old, []byte(content))
	if len(e.Methoded) == 0 {
		return false
	}
	noflip, _ := flip(filepath.Dir(file), e.Methoded)
	return testedit.FlipUnused(l, root, file, content, noflip)
}
