package vcstest

import (
	"fmt"
	"io/fs"
	"maps"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// Memory is the in-memory adapter of the VCS port: a repository as data.
// It starts no process and reads no disk. It answers only for the pattern
// forms that a contract row pins against git (Rows): a name, which matches
// a file of that name in any dir, and a path, which matches that file from
// the repo top. Any other form fails the test T, so no copy of git's rules
// grows past what git was asked.
type Memory struct {
	T      testing.TB
	Top    string            // the repo top's dir
	Paths  []string          // the repo's files, tracked and untracked, by slash path from Top
	NoRepo bool              // no repo holds Paths
	HeadID string            // the commit of HEAD; "" without a commit or a repo
	AtHead map[string]string // HEAD's content of each tracked file, by slash path from Top

	UpstreamID string // the merge base of HEAD with its upstream; "" without one

	EarlierID string            // the commit before HEAD; "" without one
	AtEarlier map[string]string // EarlierID's content of each file, by slash path from Top
	OnDisk    map[string]string // the content on disk of each file, by slash path from Top
}

// Files are the Paths under root, relative to root; false with NoRepo.
func (m Memory) Files(root string) ([]string, bool) {
	if m.NoRepo {
		return nil, false
	}
	rel, _ := filepath.Rel(m.Top, root)
	under := ""
	if rel != "." {
		under = filepath.ToSlash(rel) + "/"
	}
	var files []string
	for _, p := range m.Paths {
		if strings.HasPrefix(p, under) {
			files = append(files, strings.TrimPrefix(p, under))
		}
	}
	return files, true
}

// Delivered are the files, named from root, whose content differs between
// the commits from and to, HeadID or EarlierID, and whose OnDisk content
// is to's; one gone at to counts when it is gone on disk too. None at any
// other commit.
func (m Memory) Delivered(root, from, to string) []string {
	at := map[string]map[string]string{m.HeadID: m.AtHead, m.EarlierID: m.AtEarlier}
	delete(at, "") // the id of a commit the repo lacks
	a, okFrom := at[from]
	b, okTo := at[to]
	if !okFrom || !okTo {
		return nil
	}
	rel, _ := filepath.Rel(m.Top, root)
	under := ""
	if rel != "." {
		under = filepath.ToSlash(rel) + "/"
	}
	paths := map[string]bool{}
	for p := range a {
		paths[p] = true
	}
	for p := range b {
		paths[p] = true
	}
	var files []string
	for _, p := range slices.Sorted(maps.Keys(paths)) {
		was, inFrom := a[p]
		now, inTo := b[p]
		disk, onDisk := m.OnDisk[p]
		if strings.HasPrefix(p, under) && (inFrom != inTo || was != now) && onDisk == inTo && disk == now {
			files = append(files, strings.TrimPrefix(p, under))
		}
	}
	return files
}

// Head is HEAD's commit, HeadID, for any root in the repo.
func (m Memory) Head(root string) string { return m.HeadID }

// UpstreamBase is UpstreamID, for any root in the repo.
func (m Memory) UpstreamBase(root string) string { return m.UpstreamID }

// Blobs are the AtHead content of names, relative to root (path ->
// content), when rev is HEAD's commit; none at any other rev. Without a
// commit AtHead is empty.
func (m Memory) Blobs(root, rev string, names []string) map[string]string {
	at := map[string]string{}
	if rev != m.HeadID {
		return at
	}
	rel, _ := filepath.Rel(m.Top, root)
	for _, n := range names {
		if c, ok := m.AtHead[path.Join(filepath.ToSlash(rel), n)]; ok {
			at[n] = c
		}
	}
	return at
}

// File is the content of name, relative to root, at rev, HeadID or
// EarlierID: fs.ErrNotExist when that commit has no such file, another
// error at any other rev. A dir is no file here; no contract row pins one.
func (m Memory) File(root, rev, name string) ([]byte, error) {
	files, ok := map[string]map[string]string{m.HeadID: m.AtHead, m.EarlierID: m.AtEarlier}[rev]
	if !ok {
		return nil, fmt.Errorf("vcstest: no commit %q", rev)
	}
	rel, _ := filepath.Rel(m.Top, root)
	c, ok := files[path.Join(filepath.ToSlash(rel), name)]
	if !ok {
		return nil, fs.ErrNotExist
	}
	return []byte(c), nil
}

// IgnoredBy are the Paths under root that patterns match, by slash path
// relative to root. A root outside Top, by its path relative to Top, fails T.
func (m Memory) IgnoredBy(root, patterns string) map[string]bool {
	rel, _ := filepath.Rel(m.Top, root)
	if !filepath.IsLocal(rel) {
		m.T.Fatalf("vcstest: root %s is outside the repo top %s", root, m.Top)
		return nil
	}
	under := ""
	if rel != "." {
		under = filepath.ToSlash(rel) + "/"
	}
	set := map[string]bool{}
	for line := range strings.SplitSeq(patterns, "\n") {
		if line == "" {
			continue
		}
		if !m.pinned(line) {
			m.T.Fatalf("vcstest: no contract row pins the pattern %q against git; add a row first", line)
			return nil
		}
		if m.NoRepo {
			continue
		}
		for _, f := range m.Paths {
			if (f == line || path.Base(f) == line) && strings.HasPrefix(f, under) {
				set[strings.TrimPrefix(f, under)] = true
			}
		}
	}
	return set
}

// pinned says line is a name or a path of a file in Paths, with no
// character that git reads as more than itself.
func (m Memory) pinned(line string) bool {
	if line != path.Clean(line) || strings.HasPrefix(line, ".") || strings.HasPrefix(line, "/") || strings.ContainsAny(line, "*?[\\!# \r\xef\xbb\xbf") {
		return false
	}
	for _, f := range m.Paths {
		if strings.Contains("/"+f, "/"+line+"/") {
			return false // a dir
		}
	}
	return true
}
