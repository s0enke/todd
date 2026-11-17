package base

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
)

// Judged writes the record of root's tree, with file set to content, after
// v, a verdict of the green gate, which judged every production change
// since the record: an allow moves the record there (Next). It returns v.
func Judged(l Classifier, root, file, content string, v judge.Verdict) judge.Verdict {
	files := map[string]string{}
	for _, name := range listed(root) {
		if b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(name))); err == nil { // a tracked file that is gone is not in the tree
			files[name] = string(b)
		}
	}
	files[filepath.ToSlash(filepath.Clean(file))] = content
	r, _ := Load(root)
	if next, moves := Next(l, r, files, Step{Allowed: v.Verdict == "allow", Green: v.After == lang.Green.String(), Judged: true}); moves {
		_ = Save(root, next) // not saved: the next check is a first run
	}
	return v
}

// listed are the files of root that git tracks or does not ignore,
// slash-separated; without git: none.
func listed(root string) []string {
	ls := exec.Command("git", "ls-files", "--cached", "--others", "--exclude-standard", "-z")
	ls.Dir = root
	out, _ := ls.Output()
	return strings.FieldsFunc(string(out), func(c rune) bool { return c == 0 })
}
