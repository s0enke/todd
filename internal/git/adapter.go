package git

import (
	"os"
	"path/filepath"
	"strings"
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

// Blobs are the blobs at rev of names, relative to root (path -> content),
// from one git cat-file --batch; a name git has no blob of is not in it,
// nor is one with a newline, which the batch can't ask for. None without
// rev or git, or when git fails.
func (Adapter) Blobs(root, rev string, names []string) map[string]string {
	at := map[string]string{}
	var in strings.Builder
	var asked []string
	for _, n := range names {
		if rev != "" && !strings.Contains(n, "\n") {
			asked = append(asked, n)
			in.WriteString(rev + ":./" + n + "\n")
		}
	}
	cmd := command(root, "cat-file", "--batch")
	cmd.Stdin = strings.NewReader(in.String())
	out, err := cmd.Output()
	if err != nil {
		return at // a failed batch: what came may be cut short (roborev 2083)
	}
	for n, b := range batchOut(out, asked) {
		at[n] = b
	}
	return at
}

// UpstreamBase is the merge base of the HEAD of the repo that holds root
// with its upstream; "" without a repo, an upstream or a merge base.
func (Adapter) UpstreamBase(root string) string {
	return UpstreamBase(root)
}

// Delivered are the files, named from root, that git changed between the
// commits from and to whose content on disk is to's blob.
func (Adapter) Delivered(root, from, to string) []string {
	return Delivered(root, from, to)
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
