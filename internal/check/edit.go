package check

import (
	"os"
	"path/filepath"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/result"
	"github.com/s0enke/todd/internal/runner"
)

func checkEdit(l lang.Language, c runner.Config, root, file, content string) judge.Verdict {
	if !filepath.IsLocal(file) {
		return judge.Denied("todd-error", "the file "+file+" is not inside the project "+root)
	}
	kind := l.Classify(file)
	if kind == lang.Other {
		return judge.Allow("other")
	}
	old, _ := os.ReadFile(filepath.Join(root, file)) // a new file: none
	unchanged := !cycle.Unbuilt(l, file) && cycle.SameCode(l, old, []byte(content))
	if unchanged {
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
	return checkRed(l, c, root, file, content, before)
}
