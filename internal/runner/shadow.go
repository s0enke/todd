package runner

import (
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"syscall"

	"github.com/s0enke/todd/internal/toddignore"
	"github.com/s0enke/todd/internal/vcs"
)

// ShadowCopy copies the project root (without .git, a directory or, in a
// linked worktree, a file: #135) to a new temp folder. The caller removes
// it. vendor, if given, is a folder the exec prefix mounts: not copied
// (#287).
func ShadowCopy(vcs vcs.VCS, root string, vendor ...string) (string, error) {
	dst, err := os.MkdirTemp("", "todd-shadow-")
	if err != nil {
		return "", err
	}
	err = CopyTree(vcs, root, dst, vendor...)
	if err != nil {
		_ = os.RemoveAll(dst)
		return "", err
	}
	return dst, nil
}

// CopyTree copies src, a folder or a file, to dst as shadowCopy does, but
// what src's .toddignore lists (Q78).
func CopyTree(vcs vcs.VCS, src, dst string, vendor ...string) error {
	abs, _ := filepath.Abs(src) // ponytail: no working dir; the walk reports it
	return copyFS(os.DirFS(filepath.Dir(abs)), filepath.Base(abs), dst, toddignore.Listed(vcs, src), vendor...)
}

// CopyPath copies path, a folder or a file of the project at root by slash
// path, to dst as CopyTree does, but it reads no file of listed, the files the
// project's .toddignore lists (Q78). An error names the path from root.
func CopyPath(root, path, dst string, listed map[string]bool) error {
	if listed[path] {
		return nil
	}
	below := map[string]bool{}
	for f := range listed {
		rel, _ := filepath.Rel(path, f) // no error: both are from root
		below[filepath.ToSlash(rel)] = true
	}
	return copyFS(os.DirFS(root), path, dst, below)
}

// copyFS is CopyTree of name in fsys (#453): a seam for the read errors a
// real tree gives only in a race or to a non-root user. The root is
// Lstat'ed, as fs.WalkDir would follow a link there.
func copyFS(fsys fs.FS, name, dst string, listed map[string]bool, vendor ...string) error {
	visit := func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(name, path)
		target := filepath.Join(dst, rel)
		info, err := d.Info()
		if err != nil {
			return err
		}
		switch {
		case d.IsDir() && d.Name() == ".git":
			return filepath.SkipDir
		case d.Name() == ".git": // a linked worktree's gitdir file: skip it
		case len(vendor) > 0 && rel == vendor[0]: // a folder or a link to one
			if d.IsDir() {
				return filepath.SkipDir
			}
		case listed[filepath.ToSlash(rel)]: // a file: git lists no directory
		case d.IsDir():
			return os.MkdirAll(target, info.Mode().Perm()|0o700)
		case d.Type()&fs.ModeSymlink != 0:
			link, err := fs.ReadLink(fsys, path)
			if err != nil {
				return err
			}
			return os.Symlink(link, target)
		case d.Type().IsRegular():
			b, err := fs.ReadFile(fsys, path)
			if err != nil {
				return err
			}
			return os.WriteFile(target, b, info.Mode().Perm())
		}
		return nil // sockets, devices: skip
	}
	info, err := fs.Lstat(fsys, name)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return visit(name, fs.FileInfoToDirEntry(info), nil)
	}
	return fs.WalkDir(fsys, name, visit)
}

// ShadowWith copies root to a new shadow copy, with each of files (relative
// path -> content) set or, for Removed, removed, and vendor (VendorOf) left out. The caller removes it.
// The files are set as SetFiles sets them: nothing goes through a link.
func ShadowWith(vcs vcs.VCS, root string, files map[string]string, vendor ...string) (shadow, problem string) {
	shadow, err := ShadowCopy(vcs, root, vendor...)
	if err != nil {
		return "", "todd could not copy the project to run the tests (" + err.Error() + ")"
	}
	if err := SetFiles(shadow, files, 0o644); err != nil {
		_ = os.RemoveAll(shadow)
		return "", "todd could not write the shadow copy (" + err.Error() + ")"
	}
	return shadow, ""
}

// SetFiles sets each of files (relative path -> content) in dir, a shadow
// copy, or removes it for Removed; a file dir does not have gets the mode
// perm. Nothing goes through a link (#1534): a file under a link that files does not
// remove is an UnderLinkError before any change, and a file that is a link
// is set as a regular file. It removes first, then writes, each in sorted
// order, so no step reads map order and a parent sorts before its child
// (roborev 2113). After a file it can't set it sets the rest, and returns
// the first error; a link it can't remove ends it, as a later file may lie
// under that link.
func SetFiles(dir string, files map[string]string, perm fs.FileMode) error {
	names := slices.Sorted(maps.Keys(files))
	for _, file := range names {
		if link := linkAbove(dir, files, file); link != "" {
			return UnderLinkError{File: file, Link: link}
		}
	}
	var first error
	for _, removals := range []bool{true, false} {
		for _, file := range names {
			if (files[file] == Removed) != removals {
				continue
			}
			path := filepath.Join(dir, file)
			if isLink(path) {
				if err := unlink(path); err != nil {
					return err
				}
			}
			if err := setFile(path, files[file], perm); first == nil {
				first = err
			}
		}
	}
	return first
}

// SetFile is SetFiles of the one file, with the mode 0644 for a new one.
func SetFile(dir, file, content string) error {
	return SetFiles(dir, map[string]string{file: content}, 0o644)
}

// UnderLinkError is SetFiles' error for File, which lies under Link, a link
// in the copy.
type UnderLinkError struct {
	File, Link string
}

func (e UnderLinkError) Error() string {
	return e.File + " is under a link (" + e.Link + "), and todd sets no file back through a link. Replace " + e.Link + " with a file or directory that is no link (as at the last green; a directory if it was a link then), and repeat the edit"
}

// unlink removes a link SetFiles replaces: a seam for the failure a test
// can't make with a real tree (the shadow's directories are always
// writable to its owner).
var unlink = os.Remove

// linkAbove is the topmost directory of file's path in dir that is a link
// files does not remove; "" with none. What lies behind a link files
// removes is gone with it.
func linkAbove(dir string, files map[string]string, file string) (link string) {
	for at := filepath.Dir(file); at != "."; at = filepath.Dir(at) {
		if isLink(filepath.Join(dir, at)) {
			link = at
			if files[at] == Removed {
				link = ""
			}
		}
	}
	return link
}

// isLink says whether path itself is a link.
func isLink(path string) bool {
	fi, err := os.Lstat(path)
	return err == nil && fi.Mode()&fs.ModeSymlink != 0
}

// Removed, as a file's content in a files map, means the file is removed
// (#1224): no source file holds a NUL. Only setFile writes it, as a
// removal.
const Removed = "\x00todd:removed"

// setFile writes content, a files-map value, to path, with the mode perm for
// a new file, or removes the file for Removed.
func setFile(path, content string, perm fs.FileMode) error {
	if content == Removed {
		if err := os.Remove(path); !os.IsNotExist(err) && !errors.Is(err, syscall.ENOTDIR) {
			return err
		}
		return nil
	}
	_ = os.MkdirAll(filepath.Dir(path), 0o755) // a failure fails WriteFile right after (#453)
	return os.WriteFile(path, []byte(content), perm)
}

// WriteFiles writes files (relative path -> content) into dir, as SetFiles
// does. It cannot remove a file: Removed is an error, so the marker is never
// written.
func WriteFiles(dir string, files map[string][]byte) error {
	set := map[string]string{}
	for name, content := range files {
		if string(content) == Removed {
			return &fs.PathError{Op: "write", Path: filepath.Join(dir, name), Err: fs.ErrInvalid}
		}
		set[name] = string(content)
	}
	return SetFiles(dir, set, 0o644)
}
