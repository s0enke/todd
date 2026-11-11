package fixture

import (
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
)

// Committed writes files into a temp dir and commits them as HEAD.
func Committed(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		WriteFile(t, filepath.Join(dir, name), content)
	}
	for _, args := range [][]string{
		{"init", "-q"},
		{"add", "."},
		{"-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "-m", "start"},
	} {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	return dir
}

func WriteFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// Recorded is Go that keeps the units of each run of named units.
type Recorded struct {
	golang.Go
	Mu   *sync.Mutex
	Runs *[][]lang.Unit
}

func (r Recorded) UnitsCommand(timeout string, units []lang.Unit) []string {
	return r.UnitsCommandD(text(timeout), units)
}

// UnitsCommandD keeps the units of each run.
func (r Recorded) UnitsCommandD(limit func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	r.Mu.Lock()
	defer r.Mu.Unlock()
	*r.Runs = append(*r.Runs, units)
	return r.Go.UnitsCommandD(limit, units)
}

// FirstFailureCommand keeps its run's units too (Q80).
func (r Recorded) FirstFailureCommand(timeout string, units []lang.Unit) []string {
	return r.FirstFailureCommandD(text(timeout), units)
}

// FirstFailureCommandD keeps its run's units too.
func (r Recorded) FirstFailureCommandD(limit func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	r.Mu.Lock()
	defer r.Mu.Unlock()
	*r.Runs = append(*r.Runs, units)
	return r.Go.FirstFailureCommandD(limit, units)
}

// text is the limit timeout (a Go duration) for every call: the text
// commands until their callers take a limit function (#522).
func text(timeout string) func([]lang.Unit) time.Duration {
	d, _ := time.ParseDuration(timeout)
	return func([]lang.Unit) time.Duration { return d }
}
