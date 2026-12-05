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
)

func checkEdit(l lang.Language, c runner.Config, root, file, content string) judge.Verdict {
	c.LogLine("check start", "file", file, "root", root) // before any tool runs: which file is under check (#891)
	if !filepath.IsLocal(file) {
		return judge.Denied("todd-error", "the file "+file+" is not inside the project "+root)
	}
	l = classified(l, c, root, file, content) // a testing helper's code is test code (#629)
	kind := l.Classify(file)
	if kind == lang.Other {
		return judge.Allow("other")
	}
	if cycle.CodeUnchangedBy(l, root, file, content) {
		return judge.Allow("code-unchanged")
	}
	if kind == lang.Test {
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
