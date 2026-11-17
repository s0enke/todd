package check

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/php"
	"github.com/s0enke/todd/internal/runner"
)

// A PHP checkpoint on a tree whose composer.lock differs from the base is
// skipped, before any tool runs: the mounted vendor/ may not match it
// (#287, #383).
func TestPHPCheckpointSkipsChangedLock(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"composer.json": "{}\n", "composer.lock": "{}\n", "src/Calc.php": "<?php\n"})
	fixture.WriteFile(t, filepath.Join(root, "composer.lock"), "{\"packages\": []}\n")

	got := CheckTree(php.New(root), runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s", "TODD_EXEC=false"}), root, "HEAD")

	if got.Verdict != "allow" || got.Cause != "skipped" || !strings.Contains(got.Reason, "composer.lock") {
		t.Errorf("got %s %q (%s), want allow skipped naming composer.lock", got.Verdict, got.Cause, got.Reason)
	}
}

// A PHP checkpoint runs its tests without vendor/ in the shadow copy: the
// exec prefix mounts it (#287). This prefix reports green only when vendor/
// is not there, and otherwise runs Codeception, which is not there either.
func TestPHPShadowCopyLeavesOutVendor(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"composer.json": "{}\n", ".gitignore": "vendor/\n", "src/Calc.php": "<?php\n"})
	fixture.WriteFile(t, filepath.Join(root, "vendor", "autoload.php"), "<?php\n")
	prefix := `TODD_EXEC=[ ! -e vendor ] && echo '<testsuites><testsuite tests="1"/></testsuites>' && exit 0;`

	got := CheckTree(php.New(root), runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s", prefix}), root, "HEAD")

	if got.Verdict != "allow" || got.Cause != "green" {
		t.Errorf("got %s %q (%s), want allow green", got.Verdict, got.Cause, got.Reason)
	}
}
