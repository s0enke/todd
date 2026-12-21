package check

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/toddignore"
)

// testNotBuilt says whether no test build compiles the test file, before
// the edit or after it (#1410): its tests can't run, so the edit runs none.
// The listing with the edit runs first; the one before it only for a file
// on disk the edit leaves unbuilt. An adapter that can't say, or a listing
// that fails or does not parse, is unknown: false, today's path.
func testNotBuilt(l lang.Language, c runner.Config, root, file, content string) bool {
	b, ok := l.(lang.BuiltTestFileser)
	if !ok {
		return false
	}
	shadow, problem := runner.ShadowWith(toddignore.VCS, root, map[string]string{file: content}, runner.VendorOf(l)...)
	if problem != "" {
		return false
	}
	defer func() { _ = os.RemoveAll(shadow) }()
	if built, ok := builtTestFiles(l, b, c, shadow); !ok || built[filepath.Clean(file)] {
		return false
	}
	if _, err := os.Stat(filepath.Join(root, file)); errors.Is(err, fs.ErrNotExist) {
		return true // a new file: no build compiled it before
	}
	built, ok := builtTestFiles(l, b, c, root)
	return ok && !built[filepath.Clean(file)]
}

// builtTestFiles are the test files l's listing of the tree in dir says a
// test build compiles; ok is false if the listing fails or does not parse.
func builtTestFiles(l lang.Language, b lang.BuiltTestFileser, c runner.Config, dir string) (map[string]bool, bool) {
	stdout, exit, timedOut, err := c.Run(dir, c.TestTimeout, l.DepsCommand())
	if err != nil || exit != 0 || timedOut {
		return nil, false
	}
	built, err := b.BuiltTestFiles(stdout)
	return built, err == nil
}
