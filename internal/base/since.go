package base

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/toddignore"
	"github.com/s0enke/todd/internal/vcs"
)

// Since is the base a check of the project at root finds its changes
// against: its record, or rev, a git tree-ish, without one.
func Since(root, rev string) cycle.Base {
	if r, ok := Load(root); ok {
		return r
	}
	return cycle.Rev(rev)
}

// Of is the base a check of the project at root finds its changes against:
// its record or, without one, T0, the tree of the first check, saved beside
// it (Q86, #560). T0 names HEAD's commit and keeps what HEAD does not have,
// as a record does (atHead, #1624).
func Of(l Classifier, root string) cycle.Base {
	if r, ok := Load(root); ok {
		return r
	}
	if t0, ok := covcache.Read[Record](root, t0File); ok {
		return t0
	}
	files := onDisk(root, vendorOf(l)...)
	t0, _ := Next(l, Record{}, files, Step{})
	t0 = atHead(root, t0, files)
	_ = covcache.Write(root, t0File, t0) // not saved: the next check is a first run again
	return t0
}

// vendorOf is l's vendor folder as the shadow copy leaves it out
// (runner.VendorOf); none if l is no language adapter.
func vendorOf(l Classifier) []string {
	a, _ := l.(lang.Language)
	return runner.VendorOf(a)
}

// For is the base of a check with c: Of for an edit's check (c.T0, #560),
// else Since c.Base, a checkpoint's (#562).
func For(l Classifier, root string, c runner.Config) cycle.Base {
	if c.T0 {
		return Of(l, root)
	}
	return Since(root, c.Base)
}

// File is file's content at the last green; fs.ErrNotExist if the last
// green had no such file, ErrNoContent if the record keeps only its hash
// (a file that is no code whose content HEAD has, or that atHead does not
// keep), and bare ErrNoContent for content atHead kept (OffHead) of a file
// that root reaches through a link now: the copy would write it through
// the link (roborev 2122). #1534 owns the lasting rule at the writer.
// Known limit: the mark is by hash, so content that a code file of the
// green holds too is given through a link, as on main (roborev 2131 #2).
func (r Record) File(root, file string) ([]byte, error) {
	hash, had := r.Files[filepath.ToSlash(file)]
	content, ok := r.Contents[hash]
	if !had {
		return nil, fs.ErrNotExist
	}
	if !ok {
		return nil, NoContentError{Hash: hash, Head: r.Head, Base: r.Base}
	}
	if slices.Contains(r.OffHead, hash) && throughLink(root, file) {
		return nil, ErrNoContent
	}
	return []byte(content), nil
}

// throughLink says whether root reaches file through a link: the file or a
// directory on its path below root is one, whether or not its target is
// there. A missing part below a link is found at the link.
func throughLink(root, file string) bool {
	for at := filepath.Clean(file); at != "."; at = filepath.Dir(at) {
		if fi, err := os.Lstat(filepath.Join(root, at)); err == nil && fi.Mode()&fs.ModeSymlink != 0 {
			return true
		}
	}
	return false
}

// ErrNoContent is Record.File's error for a file the last green had that
// the record keeps only the hash of (#1589).
var ErrNoContent = errors.New("the record of the last green holds no content of the file")

// NoContentError is ErrNoContent with the file's hash at the last green,
// so a caller with only a cycle.Base can compare a file to it (#1589), and
// the record's Head and Base, the commits to look in (#1624).
type NoContentError struct {
	Hash, Head, Base string
}

func (e NoContentError) Error() string { return ErrNoContent.Error() }

// Is makes errors.Is(err, ErrNoContent) hold for it.
func (e NoContentError) Is(target error) bool { return target == ErrNoContent }

// Changed are the files whose content differs from the record's: git's
// tracked files and the untracked ones it does not ignore, and the
// record's that are gone (read as empty: an empty file holds no code).
func (r Record) Changed(root string) []string {
	names := maps.Clone(r.Files) // without git: only these
	for _, name := range listed(toddignore.VCS, root, r.Vendor...) {
		names[name] = ""
	}
	var changed []string
	for _, name := range slices.Sorted(maps.Keys(names)) {
		b, _ := os.ReadFile(filepath.Join(root, filepath.FromSlash(name)))
		sum := sha256.Sum256(b)
		if hex.EncodeToString(sum[:]) != r.Files[name] {
			changed = append(changed, name)
		}
	}
	return changed
}

// ChangedBy is Changed with v for the port (#1666).
func (r Record) ChangedBy(v vcs.VCS, root string) []string {
	names := maps.Clone(r.Files) // without git: only these
	for _, name := range listed(v, root, r.Vendor...) {
		names[name] = ""
	}
	var changed []string
	for _, name := range slices.Sorted(maps.Keys(names)) {
		b, _ := os.ReadFile(filepath.Join(root, filepath.FromSlash(name)))
		sum := sha256.Sum256(b)
		if hex.EncodeToString(sum[:]) != r.Files[name] {
			changed = append(changed, name)
		}
	}
	return changed
}

// Restored says whether root's tree, with file set to content, is the
// record's: no file differs from it, as Changed counts them (#957).
func (r Record) Restored(root, file, content string) bool {
	sum := sha256.Sum256([]byte(content))
	if hex.EncodeToString(sum[:]) != r.Files[file] {
		return false
	}
	for _, name := range r.ChangedBy(toddignore.VCS, root) {
		if name != file {
			return false
		}
	}
	return true
}

// TestsSame says whether root's test files are the record's: none of them
// differs from it, as Changed counts them (#643).
func (r Record) TestsSame(l Classifier, root string) bool {
	return TestsSame(l, r, root)
}

// TestsSame says whether root's test files are those of b, the base Since
// picks: none of them is in b's Changed (#643).
func TestsSame(l Classifier, b cycle.Base, root string) bool {
	for _, name := range b.ChangedBy(toddignore.VCS, root) {
		if l.Classify(name) == lang.Test {
			return false
		}
	}
	return true
}

// ProdSame says whether root's production files are the record's: none of them
// differs from it, as Changed counts them (#1104). It is the production side of
// TestsSame.
func (r Record) ProdSame(l Classifier, root string) bool {
	return ProdSame(l, r, root)
}

// ProdSame says whether root's production files are those of b, the base Since
// picks: none of them is in b's Changed (#1104).
func ProdSame(l Classifier, b cycle.Base, root string) bool {
	for _, name := range b.ChangedBy(toddignore.VCS, root) {
		if l.Classify(name) == lang.Production {
			return false
		}
	}
	return true
}

// listed are the files of root that git tracks or does not ignore,
// .toddignore's left out (Q78, #1082), slash-separated; outside a repository
// (git fails): every file on disk (#560) but the adapter's vendor folder, as
// the shadow copy leaves it out (runner.VendorOf, #1213). Other trees that are
// not the project's go in .toddignore.
func listed(vcs vcs.VCS, root string, vendor ...string) []string {
	ls := exec.Command("git", "ls-files", "--cached", "--others", "--exclude-standard", "-z")
	ls.Dir = root
	out, err := ls.Output()
	if err != nil {
		var all []string
		_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			switch {
			case err != nil:
			case d.Name() == ".git" && d.IsDir():
				return filepath.SkipDir
			case d.IsDir() && len(vendor) > 0 && p == filepath.Join(root, vendor[0]):
				return filepath.SkipDir
			case d.Name() != ".git" && d.Type().IsRegular(): // a linked worktree's .git file: not the project's
				rel, _ := filepath.Rel(root, p)
				all = append(all, filepath.ToSlash(rel))
			}
			return nil
		})
		return cycle.NotIgnored(vcs, root, all)
	}
	return cycle.NotIgnored(vcs, root, strings.FieldsFunc(string(out), func(c rune) bool { return c == 0 }))
}
