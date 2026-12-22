package git

import (
	"os"
	"path/filepath"
)

// Adapter is the Git adapter as one value: its methods answer the VCS
// port's questions (internal/vcs) with git. The Configurator builds it
// and gives it to the core.
type Adapter struct{}

// Head is the commit of the HEAD of the repo that holds root; "" without a
// commit or a repo.
func (Adapter) Head(root string) string {
	return Out(root, "rev-parse", "-q", "--verify", "HEAD")
}

// Blobs are the blobs at rev of names, relative to root (path -> content);
// a name with no blob there is not in it. None without rev or a repo.
func (Adapter) Blobs(root, rev string, names []string) map[string]string {
	return Blobs(root, rev, names)
}

// IgnoredBy are the files under root that patterns, in .gitignore syntax,
// match, as IgnoredBy matches an exclude file: the adapter writes patterns
// to a temp file for git to read (#1085). No temp file: none.
func (Adapter) IgnoredBy(root, patterns string) map[string]bool {
	f, err := os.CreateTemp("", "todd-patterns-")
	if err != nil {
		return nil
	}
	defer func() { _ = os.Remove(f.Name()) }()
	_, _ = f.WriteString(patterns)
	_ = f.Close()
	name, _ := filepath.Abs(f.Name()) // the temp file exists: its path resolves
	return IgnoredBy(root, name)
}
