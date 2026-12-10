package base

import (
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// gitIn runs git with args in dir and returns its trimmed output.
func gitIn(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@t"}, args...)...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// When the upstream base under the record moved, the files upstream
// delivered are those changed between the bases whose content is the new
// base's blob; one the cycle changed after is not (#1254).
func TestUpstreamMoved(t *testing.T) {
	origin := fixture.Committed(t, map[string]string{"a.go": "package a\n", "b.go": "package b\n", "c.go": "package c\n"})
	clone := filepath.Join(t.TempDir(), "clone")
	gitIn(t, origin, "clone", "-q", origin, clone)
	r := Record{Base: gitIn(t, clone, "rev-parse", "HEAD")}
	fixture.WriteFile(t, filepath.Join(origin, "a.go"), "package a\n\nvar A = 1\n")
	fixture.WriteFile(t, filepath.Join(origin, "b.go"), "package b\n\nvar B = 1\n")
	gitIn(t, origin, "commit", "-q", "-am", "upstream")
	gitIn(t, clone, "pull", "-q", "--ff-only")
	fixture.WriteFile(t, filepath.Join(clone, "b.go"), "package b\n\nvar B = 2\n")

	base, files := r.UpstreamMoved(clone)

	if want := gitIn(t, clone, "rev-parse", "HEAD"); base != want || !reflect.DeepEqual(files, []string{"a.go"}) {
		t.Errorf("UpstreamMoved = %q, %v; want %q, [a.go]", base, files, want)
	}
}

// Without an upstream, or without a stored base, nothing moved (#1254).
func TestUpstreamMovedWithout(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"a.go": "package a\n"})
	head := gitIn(t, root, "rev-parse", "HEAD")
	for _, r := range []Record{{Base: head}, {}} {
		if base, files := r.UpstreamMoved(root); base != "" || files != nil {
			t.Errorf("record base %q: UpstreamMoved = %q, %v; want nothing", r.Base, base, files)
		}
	}
}
