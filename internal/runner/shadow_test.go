package runner

import (
	"os"
	"path/filepath"
	"testing"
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
			shadow, err := ShadowCopy(root)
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

	if _, err := ShadowCopy(filepath.Join(tmp, "gone")); err == nil {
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
			shadow, err := ShadowCopy(root, c.vendor...)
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
	shadow, err := ShadowCopy(root)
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

// A symlink stays a symlink in the shadow copy, with the same target.
func TestShadowCopyKeepsSymlinks(t *testing.T) {
	root := t.TempDir()
	if err := os.Symlink("lib", filepath.Join(root, "lib64")); err != nil {
		t.Fatal(err)
	}
	shadow, err := ShadowCopy(root)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.RemoveAll(shadow) }()
	if got, err := os.Readlink(filepath.Join(shadow, "lib64")); err != nil || got != "lib" {
		t.Errorf("lib64 in the shadow copy links to %q (%v), want lib", got, err)
	}
}
