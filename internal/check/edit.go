package check

import (
	"path/filepath"

	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

func checkEdit(l lang.Language, c runner.Config, root, file, content string) judge.Verdict {
	if !filepath.IsLocal(file) {
		return judge.Denied("todd-error", "the file "+file+" is not inside the project "+root)
	}
	switch l.Classify(file) {
	case lang.Other:
		return judge.Allow("other")
	case lang.Test:
		return checkTest(l, c, root, file, content)
	}
	before, problem := beforeResult(l, c, root)
	if problem != "" {
		return judge.Denied("todd-error", problem)
	}
	if o := judge.Transition(lang.Production, before, judge.State{}); o.Next == judge.Final {
		return o.Verdict
	}
	return checkRed(l, c, root, file, content, before)
}
