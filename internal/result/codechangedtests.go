package result

import (
	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/vcs"
)

// CodeChangedTests are the tests of each test file, with files set, whose
// code differs from the one at b (lang.SameCode, Q85), by file: an edit
// that changes no code changes no test of the file (#1542). A file new since
// b keeps its tests: it has no shape there.
func CodeChangedTests(vcs vcs.VCS, l lang.Language, root string, b cycle.Base, files map[string]string) map[string][]string {
	return testsOfChanged(vcs, l, root, b, files, func(f, content string) bool {
		old, _ := b.File(vcs, root, f) // a new file: none
		return !lang.SameCode(l, old, []byte(content))
	})
}

// testsOfChanged are the tests of each test file that differs from b or is
// new, with files set, and that counts, by file.
func testsOfChanged(vcs vcs.VCS, l lang.Language, root string, b cycle.Base, files map[string]string, counts func(f, content string) bool) map[string][]string {
	changed := cycle.ChangedSince(vcs, l, root, b, lang.Test)
	for f, content := range files {
		if l.Classify(f) == lang.Test {
			changed[f] = content
		}
	}
	out := map[string][]string{}
	for f, content := range changed {
		if counts(f, content) {
			tests, _ := l.Tests([]byte(content)) // unreadable: it does not build either
			for name := range tests {
				out[f] = append(out[f], name)
			}
		}
	}
	return out
}
