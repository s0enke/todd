package git

import "os"

// Adapter is the Git adapter as one value: its methods answer the VCS
// port's questions (internal/vcs) with git. The Configurator builds it
// and gives it to the core.
type Adapter struct{}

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
	return IgnoredBy(root, f.Name())
}
