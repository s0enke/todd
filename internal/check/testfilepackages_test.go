package check

import (
	"errors"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// scriptPackager is a language whose command is script, with the test files
// as its arguments. A line "file package" of its output names a package.
type scriptPackager struct {
	lang.Language
	script string
	err    error
}

func (s scriptPackager) TestFilePackagesCommand(files []string) []string {
	return append([]string{"sh", "-c", s.script, "sh"}, files...)
}

func (s scriptPackager) ParseTestFilePackages(_ []string, stdout []byte) (map[string]string, error) {
	out := map[string]string{}
	for line := range strings.Lines(string(stdout)) {
		if f, pkg, ok := strings.Cut(strings.TrimSpace(line), " "); ok {
			out[f] = pkg
		}
	}
	return out, s.err
}

// The language's command runs in the tree with the edit (#1917). One that
// exits non-zero, times out or does not parse names no package, also if it
// printed one; nor does one for a tree todd can't copy.
func TestTestFilePackages(t *testing.T) {
	const names = `for f in "$@"; do echo "$f $(cat "$f")"; done`
	for name, tc := range map[string]struct {
		l     lang.Language
		file  string
		tests []string
		want  map[string]string
	}{
		"the tree with the edit":        {scriptPackager{script: names}, "a_test.x", []string{"a_test.x", "b_test.x"}, map[string]string{"a_test.x": "edited", "b_test.x": "disk"}},
		"a file the command leaves out": {scriptPackager{script: `echo "$1 pkg"`}, "a_test.x", []string{"a_test.x", "b_test.x"}, map[string]string{"a_test.x": "pkg"}},
		"no file to ask for":            {scriptPackager{script: `echo "a_test.x pkg"`}, "a_test.x", nil, nil},
		"a command that exits non-zero": {scriptPackager{script: names + "; exit 1"}, "a_test.x", []string{"a_test.x"}, nil},
		"a command that times out":      {scriptPackager{script: names + "; exec sleep 60"}, "a_test.x", []string{"a_test.x"}, nil},
		"output that does not parse":    {scriptPackager{script: names, err: errors.New("cut")}, "a_test.x", []string{"a_test.x"}, nil},
		"a tree todd can't copy":        {scriptPackager{script: `echo "$1 pkg"`}, "b_test.x/a_test.x", []string{"a_test.x"}, nil},
		"a language without the fact":   {struct{ lang.Language }{}, "a_test.x", []string{"a_test.x"}, nil},
	} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			for _, f := range []string{"a_test.x", "b_test.x"} {
				if err := os.WriteFile(filepath.Join(root, f), []byte("disk"), 0o644); err != nil {
					t.Fatal(err)
				}
			}

			got := testFilePackages(git.Adapter{}, tc.l, runner.Config{TestTimeout: 2 * time.Second}, root, map[string]string{tc.file: "edited"}, tc.tests)

			if !maps.Equal(got, tc.want) {
				t.Errorf("testFilePackages = %q, want %q", got, tc.want)
			}
		})
	}
}
