package vcstest

import (
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/vcs"
)

// OffHead are the tracked files under root whose content on disk is not
// HEAD's, relative to root; none without a commit.
func (m Memory) OffHead(root string) []string {
	names, _ := m.changed("HEAD")
	return m.below(root, names)
}

// Ignored are the Excluded paths under root, relative to root; an error with
// NoRepo.
func (m Memory) Ignored(root string) ([]string, error) {
	if m.NoRepo {
		return nil, fmt.Errorf("vcstest: no repo holds %s", root)
	}
	return m.below(root, m.Excluded), nil
}

// Knows says rev is HeadID, also by the name HEAD, or EarlierID, or in a
// repo any full object id: 40 hex digits.
func (m Memory) Knows(root, rev string) bool {
	_, ok := m.at(rev)
	return ok || !m.NoRepo && len(rev) == 40 && strings.Trim(rev, "0123456789abcdef") == ""
}

// Differs says the content of name, relative to root, at rev is not that
// of the tracked file on disk; an error at an unknown rev.
func (m Memory) Differs(root, rev, name string) (bool, error) {
	names, ok := m.changed(rev)
	if !ok {
		return false, fmt.Errorf("vcstest: no commit %q", rev)
	}
	return slices.Contains(m.below(root, names), name), nil
}

// Excludes says a line of patterns is a name or a path of name, or of a
// dir that holds it; one that ends in "/" is a dir's only. A name counts at
// every depth, a path from the top. Any other form fails T (ExcludesRows).
func (m Memory) Excludes(patterns, name string) bool {
	excluded := false
	for line := range strings.SplitSeq(patterns, "\n") {
		if line == "" {
			continue
		}
		p, dirOnly := strings.CutSuffix(line, "/")
		if !plain(p) {
			m.T.Fatalf("vcstest: no contract row pins the pattern %q against git; add a row first", line)
			return false
		}
		in := "/" + name + "/"
		if dirOnly {
			in = "/" + path.Dir(name) + "/"
		}
		if strings.Contains(p, "/") {
			excluded = excluded || strings.HasPrefix(in, "/"+p+"/")
		} else {
			excluded = excluded || strings.Contains(in, "/"+p+"/")
		}
	}
	return excluded
}

// write writes files, by slash path from top, below top.
func write(top string, files map[string]string) error {
	for p, content := range files {
		f := filepath.Join(top, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(f), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(f, []byte(content), 0o644); err != nil {
			return err
		}
	}
	return nil
}

// plain says line is a name or a path with no character that git reads as
// more than itself.
func plain(line string) bool {
	return line == path.Clean(line) && !strings.HasPrefix(line, ".") && !strings.HasPrefix(line, "/") && !strings.ContainsAny(line, "*?[\\!# \r\xef\xbb\xbf")
}

// Memory is the in-memory adapter of the VCS port: a repository as data.
// It starts no process; of the disk it writes only the dir that ReadTree is
// given, and reads only the one that ChangedIn is given. It answers only for the pattern forms that a contract row
// pins against git (Rows, ExcludesRows): for IgnoredBy a name, which matches
// a file of that name in any dir, and a path, which matches that file from
// the repo top. Any other form fails the test T, so no copy of git's rules
// grows past what git was asked.
type Memory struct {
	Excluded []string // what Ignored names, by slash path from Top: ignored files, and dirs ignored as a whole, which end in "/"

	T      testing.TB
	Top    string            // the repo top's dir
	Paths  []string          // the repo's files, tracked and untracked, by slash path from Top; a link by its own path, a repo in the repo as its dir, which ends in "/"
	NoRepo bool              // no repo holds Paths
	HeadID string            // the commit of HEAD; "" without a commit or a repo
	AtHead map[string]string // HEAD's content of each tracked file, by slash path from Top

	RootIDs []string // the root commits of HEAD; none without a commit

	UpstreamID string // the merge base of HEAD with its upstream; "" without one

	EarlierID string            // the commit before HEAD; "" without one
	AtEarlier map[string]string // EarlierID's content of each file, by slash path from Top
	OnDisk    map[string]string // the content on disk of each file, by slash path from Top

	Submodules []string // the submodules of HeadID, by slash path from Top; only File knows them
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

// File is the content of name, relative to root, at rev, HeadID (also by
// the name HEAD) or EarlierID: fs.ErrNotExist when that commit has no such path,
// vcs.ErrNoFile when it is a dir or one of the Submodules there, and
// vcs.ErrNoCommit at any other rev. The empty rev is the index, which holds
// AtHead: another error when it has no such file, and with NoRepo. The index
// of a repo without a commit fails T: no contract row pins it.
func (m Memory) File(root, rev, name string) ([]byte, error) {
	if rev == "" && m.HeadID == "" && !m.NoRepo {
		m.T.Fatalf("vcstest: no contract row pins the index without a commit (File of %s)", name)
		return nil, fmt.Errorf("vcstest: no commit")
	}
	rel, _ := filepath.Rel(m.Top, root)
	p := path.Join(filepath.ToSlash(rel), name)
	if c, ok := m.AtHead[p]; ok && rev == "" {
		return []byte(c), nil
	}
	files, ok := m.at(rev)
	if !ok && (m.NoRepo || rev == "") {
		return nil, fmt.Errorf("vcstest: no repo, or no %s in the index", name)
	}
	if !ok {
		return nil, vcs.ErrNoCommit
	}
	if c, ok := files[p]; ok {
		return []byte(c), nil
	}
	if rev != m.EarlierID {
		for _, s := range m.Submodules {
			if s == p || strings.HasPrefix(s, p+"/") {
				return nil, vcs.ErrNoFile
			}
		}
	}
	for f := range files {
		if strings.HasPrefix(f, p+"/") {
			return nil, vcs.ErrNoFile
		}
	}
	return nil, fs.ErrNotExist
}

// Changed are the files under root whose content at rev, HeadID (also by
// the name HEAD) or EarlierID, is not that of the tracked file on disk, and the untracked
// Paths under root, relative to root; at any other rev only the untracked
// ones, and an error.
func (m Memory) Changed(root, rev string) ([]string, error) {
	names, ok := m.changed(rev)
	all := append(m.below(root, names), m.untracked(root)...)
	if !ok {
		return all, fmt.Errorf("vcstest: no commit %q", rev)
	}
	return all, nil
}

// ChangedInRepo is Changed with the changed files of the whole repo, by
// path from Top. A changed file that is gone is not named when a new one
// has its content: a rename. Of git's renames it knows this one only; no
// contract row pins another.
func (m Memory) ChangedInRepo(root, rev string) ([]string, bool) {
	names, ok := m.changed(rev)
	was, _ := m.at(rev)
	renamed := map[string]bool{}
	for _, to := range names {
		if _, old := was[to]; old {
			continue
		}
		for _, from := range names {
			if _, there := m.tracked(from); !there && !renamed[from] && was[from] == m.OnDisk[to] {
				renamed[from] = true
				break
			}
		}
	}
	names = slices.DeleteFunc(names, func(p string) bool { return renamed[p] })
	return append(names, m.untracked(root)...), ok
}

// at are the files of the commit rev, HeadID (also by the name HEAD) or
// EarlierID; false at any other rev.
func (m Memory) at(rev string) (map[string]string, bool) {
	if rev == "HEAD" {
		rev = m.HeadID
	}
	files, ok := map[string]map[string]string{m.HeadID: m.AtHead, m.EarlierID: m.AtEarlier}[rev]
	return files, ok && rev != ""
}

// tracked is the content on disk of the file p of HEAD, by path from Top;
// false when it is gone, or HEAD has none.
func (m Memory) tracked(p string) (string, bool) {
	if _, ok := m.AtHead[p]; !ok {
		return "", false
	}
	c, ok := m.OnDisk[p]
	return c, ok
}

// changed are the files, by path from Top in path order, whose content at
// rev is not that of the tracked file on disk; false at an unknown rev.
func (m Memory) changed(rev string) ([]string, bool) {
	files, ok := m.at(rev)
	if !ok {
		return nil, false
	}
	paths := maps.Clone(m.AtHead)
	maps.Copy(paths, files)
	var names []string
	for _, p := range slices.Sorted(maps.Keys(paths)) {
		was, inRev := files[p]
		now, there := m.tracked(p)
		if inRev != there || was != now {
			names = append(names, p)
		}
	}
	return names, true
}

// untracked are the Paths under root that HEAD has not, relative to root.
// Without a commit these are the staged ones too; no contract row pins it.
func (m Memory) untracked(root string) []string {
	if m.NoRepo {
		return nil
	}
	return m.below(root, slices.DeleteFunc(slices.Clone(m.Paths), func(p string) bool {
		_, ok := m.AtHead[p]
		return ok
	}))
}

// below are the paths, by path from Top, that lie under root, relative to
// root.
func (m Memory) below(root string, paths []string) []string {
	rel, _ := filepath.Rel(m.Top, root)
	var names []string
	for _, p := range paths {
		if rel == "." {
			names = append(names, p)
		} else if name, ok := strings.CutPrefix(p, filepath.ToSlash(rel)+"/"); ok {
			names = append(names, name)
		}
	}
	return names
}

// IgnoredBy are the Paths under root that patterns match, by slash path
// relative to root; none for a root outside Top, which no repo holds. A root
// with no path from Top fails T.
func (m Memory) IgnoredBy(root, patterns string) map[string]bool {
	rel, err := filepath.Rel(m.Top, root)
	if err != nil {
		m.T.Fatalf("vcstest: no path from the repo top to root: %v", err)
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
	if !plain(line) {
		return false
	}
	for _, f := range m.Paths {
		if strings.Contains("/"+f, "/"+line+"/") {
			return false // a dir
		}
	}
	return true
}
