package cycle

import (
	"maps"
	"path/filepath"
	"strings"
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/vcs"
)

// Diffing is l with a mutation run on only the lines the cycle changes
// against b, when l has one (#361, ADR 0010), and files (path -> content,
// the cycle's changed production files) with what that run needs in the
// shadow copy: their base versions and the list of new files. Otherwise it
// is l and files.
func Diffing(vcs vcs.VCS, l lang.Language, root string, b Base, files map[string]string) (lang.Language, map[string]string) {
	d, ok := l.(lang.DiffMutator)
	if !ok {
		return l, files
	}
	heads, added := Heads(vcs, root, b, files)
	out := maps.Clone(files)
	for f, head := range heads {
		out[filepath.Join(".todd-base", f)] = head
	}
	var list string
	for _, f := range added {
		list += filepath.ToSlash(f) + "\x00"
	}
	out[".todd-new"] = list
	if x, ok := l.(lang.CrossTester); ok {
		return crossDiffing{diffing{l, d}, x}, out
	}
	return diffing{l, d}, out
}

// Undiffed is files without what Diffing adds for its run (#1789): the
// files of the check alone, for a question about its tree.
func Undiffed(files map[string]string) map[string]string {
	out := maps.Clone(files)
	maps.DeleteFunc(out, func(f, _ string) bool {
		return f == ".todd-new" || strings.HasPrefix(filepath.ToSlash(f), ".todd-base/")
	})
	return out
}

// diffing is a language adapter whose mutation run is its diff mode in the
// base repo.
type diffing struct {
	lang.Language
	d lang.DiffMutator
}

// crossDiffing is diffing that keeps the adapter's reach into other
// packages' tests (#492): the wrapper alone would hide it, and a mutation
// run would pick no tests of another package.
type crossDiffing struct {
	diffing
	x lang.CrossTester
}

func (l crossDiffing) MutationRuns(dir, path string) bool { return l.x.MutationRuns(dir, path) }

// Mutation: the diff names the lines; funcs narrow them where the tool
// can (lang.FuncsDiffMutator, #754), else it ignores them.
func (l diffing) Mutation(dir string, funcs []string) ([]string, string) {
	argv, report := l.d.DiffMutation(dir)
	if f, ok := l.d.(lang.FuncsDiffMutator); ok {
		argv, report = f.DiffMutationOf(dir, funcs)
	}
	return runner.BaseRepo(argv), report
}

// Listing lists the diff's mutants through the diff-mode listing argv, in the
// base repo the run uses (#1102), so the pass-one helper runs exactly the set
// the diff run mutates. l.d lists them; every DiffMutator todd runs the helper
// for is a lang.DiffMutantLister (Go).
func (l diffing) Listing() lang.Language {
	return diffListing{l.Language, l.d.(lang.DiffMutantLister)}
}

// diffListing is a language adapter whose mutation run lists the diff's
// mutants in the base repo.
type diffListing struct {
	lang.Language
	d lang.DiffMutantLister
}

func (l diffListing) Mutation(dir string, funcs []string) ([]string, string) {
	argv, report := l.d.DiffMutantList(dir)
	if f, ok := l.d.(lang.FuncsDiffMutantLister); ok {
		argv, report = f.DiffMutantListOf(dir, funcs)
	}
	return runner.BaseRepo(argv), report
}

// TestsMutation is Mutation with only tests run against each mutant, each
// run stopped after limit (#496).
func (l diffing) TestsMutation(dir string, funcs, tests []string, limit time.Duration) ([]string, string) {
	argv, report := l.d.TestsDiffMutation(dir, tests, limit)
	if f, ok := l.d.(lang.FuncsDiffMutator); ok {
		argv, report = f.TestsDiffMutationOf(dir, funcs, tests, limit)
	}
	return runner.BaseRepo(argv), report
}
