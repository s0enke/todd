// Package vcs is the VCS port (#1659, #1666): the questions the core asks
// of the version control system, as interfaces the core owns: VCS for its
// questions, Store for the Bracket's store (#1667). The Git adapter
// (internal/git) implements them, and so does the in-memory adapter of the
// tests (internal/vcs/vcstest). It imports nothing else of todd.
package vcs

import "errors"

// ErrNoFile is the error of File for a path that is no file at the revision:
// a dir or a submodule.
var ErrNoFile = errors.New("no file at the revision")

// ErrNoCommit is the error of File for a revision that names no commit of
// the repo, such as a commit that a rebase left behind and git deleted.
var ErrNoCommit = errors.New("no such commit in the repository")

// VCS answers the core's questions about a project in a repository. Each
// method is one question, but for one command: ReadTree writes a tree's
// files into a dir. None passes a command line through.
type VCS interface {
	// IgnoredBy are the files under root that patterns, in .gitignore
	// syntax, match, tracked and untracked, by slash path relative to
	// root. Outside a repo: none.
	IgnoredBy(root, patterns string) map[string]bool
	// Head is the commit of the HEAD of the repo that holds root; ""
	// without a commit or a repo.
	Head(root string) string
	// Project names the project that root is a copy of: two clones or
	// worktrees of one repo give the same name, two roots in one repo two
	// names. A shallow clone may give another name than a full one, as its
	// history ends at other commits: it then shares nothing (#239). ""
	// without a commit or a repo.
	Project(root string) string
	// Blobs are the content at the commit rev of names, relative to root
	// (path -> content), as git stores it; a name with no file there is
	// not in it. None without rev or a repo.
	Blobs(root, rev string, names []string) map[string]string
	// File is name, relative to root, as the revision rev has it;
	// fs.ErrNotExist when rev has no such path, ErrNoFile when name is a dir
	// or a submodule there, ErrNoCommit when rev names no commit of the
	// repo. These three are answers. Any other error, which holds the VCS's
	// message, is a failure: the VCS cannot tell, as with a broken object or
	// no repo. The empty rev is git's index, and a file it lacks is such a
	// failure.
	File(root, rev, name string) ([]byte, error)
	// Changed are the files under root that differ on disk from the
	// revision rev, or that the repo neither tracks nor ignores, by slash
	// path relative to root, in no set order; a rename is both names.
	// An error, which holds the VCS's message, when it could not list them
	// all: an unknown rev (the untracked ones still come), no repo.
	Changed(root, rev string) ([]string, error)
	// ChangedInRepo is Changed for the whole repo that holds root: the
	// files that differ from rev lie anywhere in it, by slash path from
	// its top, and a rename is its new name only. The untracked ones are
	// those under root, relative to root.
	ChangedInRepo(root, rev string) ([]string, bool)
	// ChangedIn is Changed for a dir outside the repo that holds the files
	// of the tree-ish tree, as a checkout of the repo with tree staged: the
	// files that differ in it from the revision base, and those beside the
	// tree's that neither an ignore file there nor the repo ignores, by
	// slash path relative to root, each once, in no set order; a rename is
	// both names. dir is the dir of root in it, as ReadTree gives it. An
	// error, which holds the VCS's message, when it cannot tell: an unknown
	// base or tree, no dir, no repo.
	ChangedIn(root, base, tree, dir string) ([]string, error)
	// UpstreamBase is the merge base of the HEAD of the repo that holds
	// root with its upstream; "" without a repo, an upstream or a merge
	// base.
	UpstreamBase(root string) string
	// Delivered are the files, named from root, that changed between the
	// commits from and to and whose content on disk is to's: what an
	// upstream move delivered. One gone at to counts when it is gone on
	// disk too. None without a repo or either commit.
	Delivered(root, from, to string) []string
	// Files are the files of root that the repo tracks or does not
	// ignore, by slash path relative to root, in no set order; false
	// outside a repo. A link to a dir is named by its own path, and an
	// untracked repo in the repo by its dir, which ends in "/".
	Files(root string) ([]string, bool)
	// OffHead are the files under root, relative to it, that a checkout of
	// HEAD puts back: changed since, staged or not, or deleted. None
	// without a commit or a repo.
	OffHead(root string) []string
	// Ignored are the untracked paths under root that the VCS ignores, by
	// slash path relative to root, in no set order: a dir ignored as a
	// whole is one entry that ends in "/". An error, which holds the VCS's
	// message, when it could not list them, as without a repo.
	Ignored(root string) ([]string, error)
	// Knows says the repo that holds root knows rev, a revision or another
	// tree-ish; false without a repo. A full object id counts as known,
	// also when the repo has no such object.
	Knows(root, rev string) bool
	// Differs says name, relative to root, differs on disk from its version
	// at rev; false for a file the VCS does not track. An error, which holds
	// the VCS's message, when it cannot tell: an unknown rev, no repo.
	Differs(root, rev, name string) (bool, error)
	// Excludes says patterns, in .gitignore syntax, exclude name, a path
	// that need not exist. Only patterns count: no ignore file of a
	// project, and no tracked file. False when the VCS cannot tell.
	Excludes(patterns, name string) bool
	// ReadTree writes the files of tree, a tree-ish as the repo that holds
	// root names it, into dir, an empty dir, as a checkout has them, and
	// gives the dir of root in it. The repo stays as it is, and dir is in
	// none. The error is the VCS's message, trimmed.
	ReadTree(root, tree, dir string) (string, error)
}
