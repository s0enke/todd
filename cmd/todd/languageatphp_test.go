package main

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
)

// languageAt builds the PHP adapter with the paths git ignores (#1665):
// in a repository an ignored vendor/ is no code; outside one nothing is
// ignored, so a .php file under vendor/ is production code.
func TestLanguageAtPHPIgnoresWhatGitIgnores(t *testing.T) {
	repo := fixture.Committed(t, map[string]string{"composer.json": "{}\n", ".gitignore": "vendor/\n"})
	fixture.WriteFile(t, filepath.Join(repo, "vendor", "a", "B.php"), "<?php\n")
	plain := t.TempDir()
	fixture.WriteFile(t, filepath.Join(plain, "composer.json"), "{}\n")

	for dir, want := range map[string]lang.Kind{repo: lang.Other, plain: lang.Production} {
		l, _ := languageAt(dir)
		if got := l.Classify("vendor/a/B.php"); got != want {
			t.Errorf("%s: Classify(vendor/a/B.php) = %v, want %v", dir, got, want)
		}
	}
}
