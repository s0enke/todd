package check

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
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
	if codeUnchanged(l, root, file, content) {
		return judge.Allow("code-unchanged")
	}
	if kind == lang.Test {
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

// codeUnchanged: the file's code stays the same with content, as the
// adapter's shape sees it (Q85): the same skeleton, imports and function
// bodies, line numbers aside. No test can change, so nothing runs. A new
// file, or a version that does not parse, has no shape to compare.
func codeUnchanged(l lang.Language, root, file, content string) bool {
	old, _ := os.ReadFile(filepath.Join(root, file)) // a new file: none
	was, err1 := l.Shape(old)
	is, err2 := l.Shape([]byte(content))
	if errors.Join(err1, err2) != nil || was.Skeleton != is.Skeleton || was.Imports != is.Imports || len(was.Funcs) != len(is.Funcs) {
		return false
	}
	for k, f := range was.Funcs {
		if is.Funcs[k].Body != f.Body {
			return false
		}
	}
	return true
}
