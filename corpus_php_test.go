//go:build php

package todd_test

import (
	"path/filepath"
	"testing"
)

// The PHP corpus (#276) needs PHP and Codeception, so it runs only in the php
// compose service: make corpus-php.

// phpExec is the corpus's exec prefix for PHP (#282): a base tree has no
// vendor/, the php service keeps a pinned Codeception in /opt/todd-php.
// Users keep their one TODD_EXEC.
const phpExec = "TODD_EXEC=ln -sfn /opt/todd-php/vendor vendor &&"

// Every PHP base tree is green. The checkpoint cases derived from the
// catalogue follow with #283.
func TestCorpusPHPBases(t *testing.T) {
	bases, err := filepath.Glob(filepath.Join(corpusDir, "php", "base", "*.yaml"))
	if err != nil || len(bases) == 0 {
		t.Fatalf("no PHP base trees (%v)", err)
	}
	for _, path := range bases {
		t.Run(filepath.Base(path), func(t *testing.T) {
			t.Parallel()
			var base struct{ Files map[string]string }
			readYAML(t, path, &base)
			dir := gitRepo(t, base.Files)

			stdout, stderr, code := toddResult(t, dir, append(corpusEnv, phpExec)...)

			if code != 0 {
				t.Fatalf("exit %d, stderr %q", code, stderr)
			}
			wantResult(t, stdout, "green", "")
		})
	}
}
