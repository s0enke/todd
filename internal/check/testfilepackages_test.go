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

// surePackager is scriptPackager that names a package for each file, whatever
// the command printed.
type surePackager struct{ scriptPackager }

func (surePackager) ParseTestFilePackages(files []string, _ []byte) (map[string]string, error) {
	out := map[string]string{}
	for _, f := range files {
		out[f] = "pkg"
	}
	return out, nil
}

// The language's command runs in the tree with the edit (#1917). One that
// can't start, exits non-zero, times out or does not parse names no package,
// also if the language would name one for its output; nor does one for a tree
// todd can't copy.
func TestTestFilePackages(t *testing.T) {
	const names = `for f in "$@"; do echo "$f $(cat "$f")"; done`
	expired := func(time.Duration) <-chan time.Time { // the timeout is up at once
		fired := make(chan time.Time, 1)
		fired <- time.Time{}
		return fired
	}
	for name, tc := range map[string]struct {
		l     lang.Language
		exec  runner.Exec
		file  string
		tests []string
		want  map[string]string
	}{
		"the tree with the edit":        {scriptPackager{script: names}, runner.Exec{}, "a_test.x", []string{"a_test.x", "b_test.x"}, map[string]string{"a_test.x": "edited", "b_test.x": "disk"}},
		"a file the command leaves out": {scriptPackager{script: `echo "$1 pkg"`}, runner.Exec{}, "a_test.x", []string{"a_test.x", "b_test.x"}, map[string]string{"a_test.x": "pkg"}},
		"no file to ask for":            {scriptPackager{script: `echo "a_test.x pkg"`}, runner.Exec{}, "a_test.x", nil, nil},
		"a command that exits non-zero": {surePackager{scriptPackager{script: "echo printed; exit 1"}}, runner.Exec{}, "a_test.x", []string{"a_test.x"}, nil},
		"a command that times out":      {surePackager{scriptPackager{script: "exec sleep 60"}}, runner.Exec{After: expired}, "a_test.x", []string{"a_test.x"}, nil},
		"a command that can't start":    {surePackager{scriptPackager{script: ":"}}, runner.Exec{ExecPrefix: "./no-such-program"}, "a_test.x", []string{"a_test.x"}, nil},
		"output that does not parse":    {scriptPackager{script: names, err: errors.New("cut")}, runner.Exec{}, "a_test.x", []string{"a_test.x"}, nil},
		"a tree todd can't copy":        {scriptPackager{script: `echo "$1 pkg"`}, runner.Exec{}, "b_test.x/a_test.x", []string{"a_test.x"}, nil},
		"a language without the fact":   {struct{ lang.Language }{}, runner.Exec{}, "a_test.x", []string{"a_test.x"}, nil},
	} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			for _, f := range []string{"a_test.x", "b_test.x"} {
				if err := os.WriteFile(filepath.Join(root, f), []byte("disk"), 0o644); err != nil {
					t.Fatal(err)
				}
			}

			got := testFilePackages(git.Adapter{}, tc.l, runner.Config{Exec: tc.exec, TestTimeout: time.Minute}, root, map[string]string{tc.file: "edited"}, tc.tests)

			if !maps.Equal(got, tc.want) {
				t.Errorf("testFilePackages = %q, want %q", got, tc.want)
			}
		})
	}
}
