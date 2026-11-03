package check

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
			shadow, err := shadowCopy(root)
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
			shadow, err := shadowCopy(root, c.vendor...)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = os.RemoveAll(shadow) }()
			_, err = os.Lstat(filepath.Join(shadow, "vendor"))
			if copied := err == nil; copied != c.copied {
				t.Errorf("vendor/ in the shadow copy: %v, want %v", copied, c.copied)
			}
		})
	}
}
