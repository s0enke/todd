// Package vcs is the VCS port (#1659, #1666): the questions the core asks
// of the version control system, as interfaces the core owns: VCS for its
// questions, Store for the Bracket's store (#1667). The Git adapter
// (internal/git) implements them, and so does the in-memory adapter of the
// tests (internal/vcs/vcstest). It imports nothing else of todd.
package vcs

// VCS answers the core's questions about a project in a repository. Each
// method is one question; none passes a command line through.
type VCS interface {
	// IgnoredBy are the files under root that patterns, in .gitignore
	// syntax, match, tracked and untracked, by slash path relative to
	// root. Outside a repo: none.
	IgnoredBy(root, patterns string) map[string]bool
	// Head is the commit of the HEAD of the repo that holds root; ""
	// without a commit or a repo.
	Head(root string) string
	// Blobs are the content at the commit rev of names, relative to root
	// (path -> content), as git stores it; a name with no file there is
	// not in it. None without rev or a repo.
	Blobs(root, rev string, names []string) map[string]string
	// File is name, relative to root, as the revision rev has it;
	// fs.ErrNotExist when rev has no such path, another error when name is a
	// dir there or the VCS cannot tell: an unknown rev, no repo.
	File(root, rev, name string) ([]byte, error)
	// Changed are the files under root that differ on disk from the
	// revision rev, or that the repo neither tracks nor ignores, by slash
	// path relative to root, in no set order; a rename is both names.
	// False when the VCS could not list them all: an unknown rev (the
	// untracked ones still come), no repo.
	Changed(root, rev string) ([]string, bool)
	// ChangedInRepo is Changed for the whole repo that holds root: the
	// files that differ from rev lie anywhere in it, by slash path from
	// its top, and a rename is its new name only. The untracked ones are
	// those under root, relative to root.
	ChangedInRepo(root, rev string) ([]string, bool)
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
	// outside a repo.
	Files(root string) ([]string, bool)
}
