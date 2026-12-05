package check

import (
	"os"
	"path/filepath"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/result"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testedit"
)

func checkEdit(l lang.Language, c runner.Config, root, file, content string) judge.Verdict {
	c.LogLine("check start", "file", file, "root", root) // before any tool runs: which file is under check (#891)
	if !filepath.IsLocal(file) {
		return judge.Denied("todd-error", "the file "+file+" is not inside the project "+root)
	}
	raw := l.Classify(file)                   // the adapter's own kind, before #629 reclassification
	l = classified(l, c, root, file, content) // a testing helper's code is test code (#629)
	kind := l.Classify(file)
	if kind == lang.Other {
		return judge.Allow("other")
	}
	if cycle.CodeUnchangedBy(l, root, file, content) {
		return judge.Allow("code-unchanged")
	}
	if kind == lang.Test {
		// Only a _test.go file (raw Test): nothing outside its package can use
		// what it adds, so one dir's tests are every use, and an addition no test
		// names (#1052) or a method the flip analysis proves adds no interface
		// (#1054) runs nothing. A test package (#629, raw Production reclassified)
		// is imported from other dirs, so it keeps the judged path.
		if raw == lang.Test && (testedit.UnusedAddition(l, root, file, content) || flipUnused(l, c, root, file, content)) {
			return judge.Allow("unused-addition")
		}
		return checkTest(l, c, root, file, content)
	}
	before, problem := result.Before(l, c, root)
	if problem != "" {
		return judge.Denied("todd-error", problem)
	}
	if o := judge.Transition(lang.Production, before, judge.State{}); o.Next == judge.Final {
		return o.Verdict
	}
	if before.Result == lang.Green { // one run for the verdict and the map (Q91, #548)
		after, problem := result.AfterGreen(l, c, root, map[string]string{file: content})
		if problem != "" {
			return judge.Denied("todd-error", problem)
		}
		// A removal (#1000): the last green's map says which tests ran
		// the lines the edit deletes. A new file has none to delete.
		m, _ := base.Map(root)
		old, _ := os.ReadFile(filepath.Join(root, file))
		return judgeAfter(before, removal(l, m, file, old, []byte(content), after), l, c, root, file, content, true)
	}
	return checkRed(l, c, root, file, content, before)
}

// flipUnused: an edit that only gives old test types methods lands those types
// in Decls (the #1053 rule), so UnusedAddition misses it. Run the flip analysis
// over the method names the edit adds and let FlipUnused fold the types it
// proves gain no interface; a language without the analysis folds nothing. An
// analysis that cannot run leaves the types out of noflip, which FlipUnused
// treats as flips, the fail-safe (#1054).
func flipUnused(l lang.Language, c runner.Config, root, file, content string) bool {
	flip := runner.Flip(l, c, root, map[string]string{file: content})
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
