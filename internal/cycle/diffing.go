package cycle

import (
	"maps"
	"path/filepath"
	"time"

	"github.com/s0enke/todd/internal/lang"
)

// baseRepo runs the command that follows in a throwaway git repo in the
// shadow copy, built where the command runs (in the container): its HEAD
// holds the HEAD versions of the cycle's changed files (.todd-base/), its
// index adds the new files (.todd-new), so `git diff HEAD` is the cycle's
// change. Only those files are in the repo; the rest of the tree is
// untracked. No system or global git config is read, and safe.directory is
// open: the container user need not own the shadow copy. .git goes when
// the shell exits, as the host user may not remove it; the command's exit
// code stays (poc/361-git-diff-lines).
const baseRepo = `set -e
export GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=safe.directory GIT_CONFIG_VALUE_0='*'
trap 'rm -rf .git' EXIT
git init -q
mkdir -p .todd-base
git --work-tree=.todd-base add -A
git -c user.name=todd -c user.email=todd@localhost commit -q --allow-empty -m base
if [ -s .todd-new ]; then xargs -0 git add -N -- < .todd-new; fi
rm -rf .todd-base .todd-new
set +e
"$@"`

// Diffing is l with a mutation run on only the lines the cycle changes
// against b, when l has one (#361, ADR 0010), and files (path -> content,
// the cycle's changed production files) with what that run needs in the
// shadow copy: their base versions and the list of new files. Otherwise it
// is l and files.
func Diffing(l lang.Language, root string, b Base, files map[string]string) (lang.Language, map[string]string) {
	d, ok := l.(lang.DiffMutator)
	if !ok {
		return l, files
	}
	heads, added := Heads(root, b, files)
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

// Mutation ignores funcs: the diff names the lines.
func (l diffing) Mutation(dir string, _ []string) ([]string, string) {
	argv, report := l.d.DiffMutation(dir)
	return append([]string{"sh", "-c", baseRepo, "sh"}, argv...), report
}

// TestsMutation is Mutation with only tests run against each mutant, each
// run stopped after limit (#496).
func (l diffing) TestsMutation(dir string, _, tests []string, limit time.Duration) ([]string, string) {
	argv, report := l.d.TestsDiffMutation(dir, tests, limit)
	return append([]string{"sh", "-c", baseRepo, "sh"}, argv...), report
}
