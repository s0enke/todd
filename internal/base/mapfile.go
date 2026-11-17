package base

import (
	"os"
	"path/filepath"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// The coverage map of the last green lives beside the record: it is too
// big to read on every check that only needs the record.
const mapFile = "last-green-map.json"

// Recorded writes the record of root's tree, with file set to content,
// after v, a verdict of the green gate, which judged every production
// change since the record: an allow moves the record there (Next), and
// beside it the latest coverage map (the gate's run built it) with the
// deps of that tree (Q66, #559). It returns v.
func Recorded(l lang.Language, c runner.Config, root, file, content string, v judge.Verdict) judge.Verdict {
	files := map[string]string{}
	for _, name := range listed(root) {
		if b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(name))); err == nil { // a tracked file that is gone is not in the tree
			files[name] = string(b)
		}
	}
	files[filepath.ToSlash(filepath.Clean(file))] = content
	r, _ := Load(root)
	next, moves := Next(l, r, files, Step{Allowed: v.Verdict == "allow", Green: v.After == lang.Green.String(), Judged: true})
	if !moves {
		return v
	}
	_ = Save(root, next) // not saved: the next check is a first run
	if m, ok := covcache.Load(root); ok {
		m.Deps = deps(l, c, root, file, content)
		_ = covcache.Write(root, mapFile, m) // not saved: HEAD's map, or every test
	}
	return v
}

// deps is l's dependency tree of root with file set to content; nil if it
// cannot be listed.
func deps(l lang.Language, c runner.Config, root, file, content string) map[string][]string {
	shadow, problem := runner.ShadowWith(root, map[string]string{file: content}, runner.VendorOf(l)...)
	if problem != "" {
		return nil
	}
	defer func() { _ = os.RemoveAll(shadow) }()
	stdout, _, _, err := c.Run(shadow, c.TestTimeout, l.DepsCommand())
	d, perr := l.ParseDeps(stdout)
	if err != nil || perr != nil {
		return nil
	}
	return d
}

// Map is the coverage map of the last green; without one, HEAD's (#194).
func Map(root string) (covcache.Cache, bool) {
	if m, ok := covcache.Read[covcache.Cache](root, mapFile); ok {
		return m, true
	}
	return covcache.LoadHead(root)
}
