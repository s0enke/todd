//go:build php

package contract

import (
	"bytes"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/php"
	"github.com/s0enke/todd/internal/parsing"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/start"
)

// The way from a start to the PHP tools: a file that no test loads does not
// parse, as a pull may bring it. All tests pass, so the start is green, but
// without a map. After the repair the next start has a map (#2097).
func TestStartOfAPulledFileThatDoesNotParse(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // os.UserCacheDir ignores XDG_CACHE_HOME on macOS
	root := vendored(t, coverage(true))
	c := runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=120s", "TODD_EXEC=[ -e vendor ] || ln -s /opt/todd-php/vendor vendor;", "TODD_CACHE=" + t.TempDir()})
	l := parsing.Wrap(php.PHP{}, root, func(stdin []byte, argv []string) ([]byte, error) {
		cmd := exec.Command(argv[0], argv[1:]...)
		cmd.Dir, cmd.Stdin = root, bytes.NewReader(stdin)
		return cmd.Output()
	})
	for _, step := range []struct {
		name, pulled string
		mapped       bool
	}{
		{"the pull", "<?php\nnamespace Kata;\n\nfinal class\n{\n", false},
		{"the repair", "<?php\nnamespace Kata;\n\nfinal class Pulled\n{\n}\n", true},
	} {
		fixture.WriteFile(t, filepath.Join(root, "src/Pulled.php"), step.pulled)

		s, started, problem := start.Before(git.Adapter{}, l, c, root)

		if !started || problem != "" || s.Result != lang.Green {
			t.Errorf("%s: got %v %q, started %v, problem %q; want a start, green", step.name, s.Result, s.Cause, started, problem)
		}
		if _, mapped := covcache.Read[covermap.Taken](root, "last-green-map.json"); mapped != step.mapped {
			t.Errorf("%s: mapped %v, want %v", step.name, mapped, step.mapped)
		}
	}
}
