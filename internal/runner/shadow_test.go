package runner

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/toddignore"
)

// The shadow copy leaves out .git, a directory in a main checkout and a
// file (gitdir pointer) in a linked worktree (#135, ADR 0005).
func TestShadowCopyLeavesOutGit(t *testing.T) {
	for _, c := range []struct {
		name string
		git  func(root string) error
	}{
		{"directory", func(root string) error {
			if err := os.Mkdir(filepath.Join(root, ".git"), 0o755); err != nil {
				return err
			}
			return os.WriteFile(filepath.Join(root, ".git", "HEAD"), []byte("ref: refs/heads/main\n"), 0o644)
		}},
		{"file", func(root string) error {
			return os.WriteFile(filepath.Join(root, ".git"), []byte("gitdir: /elsewhere/.git/worktrees/w\n"), 0o644)
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			root := t.TempDir()
			if err := c.git(root); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module m\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			shadow, err := ShadowCopy(toddignore.VCS, root)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = os.RemoveAll(shadow) }()
			if _, err := os.Lstat(filepath.Join(shadow, ".git")); !os.IsNotExist(err) {
				t.Errorf(".git in the shadow copy: %v", err)
			}
			if _, err := os.Stat(filepath.Join(shadow, "go.mod")); err != nil {
				t.Errorf("go.mod missing from the shadow copy: %v", err)
			}
		})
	}
}

// A shadow copy that fails leaves no temp folder behind.
func TestShadowCopyFailsClean(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)

	if _, err := ShadowCopy(toddignore.VCS, filepath.Join(tmp, "gone")); err == nil {
		t.Fatal("got no error for a root that is not there")
	}
	if left, _ := filepath.Glob(filepath.Join(tmp, "todd-shadow-*")); len(left) > 0 {
		t.Errorf("left %v", left)
	}
}

// The vendor folder an adapter names stays out of the shadow copy: the exec
// prefix mounts it (#287). Without a name it is copied, as Go's vendor/.
func TestShadowCopyLeavesOutVendor(t *testing.T) {
	for _, c := range []struct {
		name   string
		vendor []string
		copied bool
	}{
		{"named", []string{"vendor"}, false},
		{"not named", nil, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			root := t.TempDir()
			if err := os.MkdirAll(filepath.Join(root, "vendor", "a"), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(root, "vendor", "a", "B.php"), []byte("<?php\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(root, "C.php"), []byte("<?php\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			shadow, err := ShadowCopy(toddignore.VCS, root, c.vendor...)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = os.RemoveAll(shadow) }()
			_, err = os.Lstat(filepath.Join(shadow, "vendor"))
			if copied := err == nil; copied != c.copied {
				t.Errorf("vendor/ in the shadow copy: %v, want %v", copied, c.copied)
			}
			if _, err := os.Lstat(filepath.Join(shadow, "C.php")); err != nil {
				t.Errorf("C.php, beside vendor/, is not in the shadow copy: %v", err)
			}
		})
	}
}

// A directory keeps its permissions in the shadow copy, made writable by its
// owner so the copy can fill it; nothing beyond that is added.
func TestShadowCopyDirMode(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "ro"), 0o500); err != nil {
		t.Fatal(err)
	}
	shadow, err := ShadowCopy(toddignore.VCS, root)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.RemoveAll(shadow) }()
	info, err := os.Stat(filepath.Join(shadow, "ro"))
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode().Perm(); got != 0o700 {
		t.Errorf("mode %o, want 700", got)
	}
}

// Without a temp folder there is no shadow copy.
func TestShadowCopyWithoutTempDir(t *testing.T) {
	root := t.TempDir()
	t.Setenv("TMPDIR", filepath.Join(root, "gone"))

	if shadow, err := ShadowCopy(toddignore.VCS, root); err == nil {
		t.Errorf("got %q, want an error", shadow)
	}
}

// made is the mode of a folder made with 0755 and of a file made with 0644,
// under this process's umask.
func made(t *testing.T) (dir, file os.FileMode) {
	ref := t.TempDir()
	if err := os.Mkdir(filepath.Join(ref, "d"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(ref, "f"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	d, _ := os.Stat(filepath.Join(ref, "d"))
	f, _ := os.Stat(filepath.Join(ref, "f"))
	return d.Mode(), f.Mode()
}

// written checks that dir holds sub/b.go with content b, in a new folder
// of mode 0755 and a file of 0644.
func written(t *testing.T, dir string) {
	t.Helper()
	wantDir, wantFile := made(t)
	if b, err := os.ReadFile(filepath.Join(dir, "sub", "b.go")); err != nil || string(b) != "b" {
		t.Errorf("sub/b.go: %q (%v), want b", b, err)
	}
	if d, err := os.Stat(filepath.Join(dir, "sub")); err != nil || d.Mode() != wantDir {
		t.Errorf("sub/: %v, want mode %v", err, wantDir)
	}
	if f, err := os.Stat(filepath.Join(dir, "sub", "b.go")); err != nil || f.Mode() != wantFile {
		t.Errorf("sub/b.go: %v, want mode %v", err, wantFile)
	}
}

// ShadowWith sets each of files in a new copy of root, a new file with mode
// 0644 in new folders of 0755 (before the umask).
func TestShadowWith(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a.go"), []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}

	shadow, problem := ShadowWith(toddignore.VCS, root, map[string]string{"a.go": "new", "sub/b.go": "b"})

	if problem != "" {
		t.Fatal(problem)
	}
	defer func() { _ = os.RemoveAll(shadow) }()
	if b, err := os.ReadFile(filepath.Join(shadow, "a.go")); err != nil || string(b) != "new" {
		t.Errorf("a.go: %q (%v), want new", b, err)
	}
	written(t, shadow)
}

// ShadowWith fails, and leaves no copy behind, when root does not copy or a
// file cannot be written.
func TestShadowWithFails(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)

	for name, c := range map[string]struct {
		root  string
		files map[string]string
	}{
		"a root that is not there": {filepath.Join(root, "gone"), nil},
		"a file under a file":      {root, map[string]string{"a/b": "x"}},
	} {
		if shadow, problem := ShadowWith(toddignore.VCS, c.root, c.files); shadow != "" || problem == "" {
			t.Errorf("%s: got %q, problem %q; want no copy and a problem", name, shadow, problem)
		}
	}
	if left, _ := filepath.Glob(filepath.Join(tmp, "todd-shadow-*")); len(left) > 0 {
		t.Errorf("left %v", left)
	}
}

// WriteFiles writes each of files into dir, a new file with mode 0644 in
// new folders of 0755 (before the umask).
func TestWriteFiles(t *testing.T) {
	dir := t.TempDir()

	if err := WriteFiles(dir, map[string][]byte{"sub/b.go": []byte("b")}); err != nil {
		t.Fatal(err)
	}

	written(t, dir)
}

// WriteFiles fails on a file it cannot write.
func TestWriteFilesFails(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "d"), 0o755); err != nil {
		t.Fatal(err)
	}

	if err := WriteFiles(dir, map[string][]byte{"d": []byte("x")}); err == nil {
		t.Error("wrote over a folder")
	}
}

// A symlink stays a symlink in the shadow copy, with the same target.
func TestShadowCopyKeepsSymlinks(t *testing.T) {
	root := t.TempDir()
	if err := os.Symlink("lib", filepath.Join(root, "lib64")); err != nil {
		t.Fatal(err)
	}
	shadow, err := ShadowCopy(toddignore.VCS, root)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.RemoveAll(shadow) }()
	if got, err := os.Readlink(filepath.Join(shadow, "lib64")); err != nil || got != "lib" {
		t.Errorf("lib64 in the shadow copy links to %q (%v), want lib", got, err)
	}
}
