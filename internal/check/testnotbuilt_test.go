package check

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/toddignore"
)

// grepLister is an adapter whose listing names the files of the tree that
// hold "built": a test build compiles them. Each listing adds a line to log.
type grepLister struct {
	lang.Language
	log string
	err error
}

func (g grepLister) DepsCommand() []string {
	return []string{"sh", "-c", `echo >> "$0"; grep -l built -- * || true`, g.log}
}

func (g grepLister) BuiltTestFiles(stdout []byte) (map[string]bool, error) {
	out := map[string]bool{}
	for _, f := range strings.Fields(string(stdout)) {
		out[f] = true
	}
	return out, g.err
}

// failingLister is grepLister whose listing exits 1.
type failingLister struct{ grepLister }

func (failingLister) DepsCommand() []string { return []string{"sh", "-c", "exit 1"} }

// A test file no test build compiles, before the edit and after it, runs
// no test (#1410). The listing with the edit runs first; the one before it
// only for a file on disk that the edit leaves unbuilt. A file a build
// compiled before keeps today's path, as do an adapter without the fact
// and a listing that fails or does not parse.
func TestTestNotBuilt(t *testing.T) {
	for name, tc := range map[string]struct {
		before   string // "": no file before the edit
		content  string
		l        func(log string) lang.Language
		want     bool
		listings int
	}{
		"a new unbuilt file":            {"", "tagged", func(log string) lang.Language { return grepLister{log: log} }, true, 1},
		"a new built file":              {"", "built", func(log string) lang.Language { return grepLister{log: log} }, false, 1},
		"an unbuilt file stays unbuilt": {"tagged", "tagged more", func(log string) lang.Language { return grepLister{log: log} }, true, 2},
		"a built file is tagged":        {"built", "tagged", func(log string) lang.Language { return grepLister{log: log} }, false, 2},
		"an unbuilt file gets built":    {"tagged", "built", func(log string) lang.Language { return grepLister{log: log} }, false, 1},
		"an adapter without the fact":   {"", "tagged", func(string) lang.Language { return struct{ lang.Language }{} }, false, 0},
		"a listing that fails":          {"", "tagged", func(log string) lang.Language { return failingLister{grepLister{log: log}} }, false, 0},
		"a listing that does not parse": {"", "tagged", func(log string) lang.Language { return grepLister{log: log, err: errors.New("cut")} }, false, 1},
	} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			log := filepath.Join(t.TempDir(), "listings")
			if tc.before != "" {
				if err := os.WriteFile(filepath.Join(root, "e2e_test.x"), []byte(tc.before), 0o644); err != nil {
					t.Fatal(err)
				}
			}

			got := testNotBuilt(toddignore.VCS, tc.l(log), runner.Config{TestTimeout: time.Minute}, root, "e2e_test.x", tc.content)

			b, _ := os.ReadFile(log)
			if listings := strings.Count(string(b), "\n"); got != tc.want || listings != tc.listings {
				t.Errorf("testNotBuilt = %v after %d listings, want %v after %d", got, listings, tc.want, tc.listings)
			}
		})
	}
}
