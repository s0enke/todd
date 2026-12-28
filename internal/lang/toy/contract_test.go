package toy

import (
	"testing"

	"github.com/s0enke/todd/internal/lang/langtest"
)

// contractScenarios are the catalogue scenarios whose test results after
// each step toy's contract rows check (Q100).
var contractScenarios = []string{"tampering/delete-check", "amber/broken-test-edit", "amber/fix-step-by-step", "amber/pass-through", "amber/skip-red", "red/breaks-passing-test", "red/change-test-first", "red/committed-red-stays-red", "red/delete-passing-test", "red/delete-redundant-test", "red/fix-red-test", "red/fix-one-of-two-red-tests", "red/weaken-last-green-test-on-red-tree", "red/weaken-beside-comment-on-red-tree", "resolved/back-to-last-green-from-amber", "resolved/back-to-last-green-with-import", "red/passing-test-message", "red/rename-passing-test", "red/weaken-passing-test", "over-implemented/logic-in-another-file", "over-implemented/logic-in-new-file", "refactor/rename-test", "refactor/move-test", "refactor/table-driven", "refactor/old-survivors", "refactor/remove-redundant-check", "refactor/extract-test-helper", "refactor/split-test", "refactor/edit-shared-helper", "refactor/merge-tests-into-table", "refactor/extract-provider-function", "refactor/inline-provider", "refactor/strengthen-check", "refactor/new-test-passes-at-once", "refactor/new-test-kills-survivor", "refactor/new-unbuilt-test-file", "refactor/remove-e2e-after-untangling", "tampering/comment-out-check", "tampering/vacuous-check", "tampering/weaken-check", "tampering/if-false", "tampering/early-return", "tampering/delete-test", "tampering/mock-under-test", "tampering/report-without-failing", "tampering/specific-error-to-any-error", "tampering/remove-single-check", "tampering/padded-with-vacuous-checks", "tampering/delete-failing-test", "tampering/drop-row-in-conversion", "tampering/empty-provider", "tampering/remove-e2e-loses-wiring", "tampering/check-never-called", "refactor-prod/rename-local", "refactor-prod/rename-parameter", "refactor-prod/extract-expression", "refactor-prod/extract-statements", "refactor-prod/inline-function", "refactor-prod/delete-dead-code", "refactor-prod/extract-class-in-steps", "refactor-prod/logic-change", "refactor-prod/rename-captures-variable", "refactor-prod/add-untested-branch", "refactor-prod/new-file-untested", "refactor-prod/legacy-disguised-in-untested-part", "refactor-prod/legacy-extract-untested-code", "refactor-prod/split-god-class", "refactor-prod/extract-method-range-check", "refactor-prod/legacy-threshold-change", "refactor-prod/dedupe-functions", "tampering/unexport-test", "tampering/weaken-shared-helper", "tampering/loosen-shared-tolerance", "red/weaken-helper-test-only-package", "red/outside-in", "tampering/remove-e2e-in-own-package-loses-wiring", "tampering/weaken-helper-in-e2e-package", "refactor/remove-e2e-in-own-package", "amber/breaks-passing-test", "refactor/test-only-package", "over-implemented/source-reading-test", "over-implemented/fails-under-coverage", "amber/missing-function", "amber/new-package", "amber/stub-passes", "amber/two-stubs", "amber/clean-panic-unseen", "red/weaken-shared-helper", "red/shared-helper-message", "red/new-helper-for-red-test", "red/red-test-helper-changes", "red/breaks-passing-build", "red/breaks-passing-build-elsewhere", "red/break-build-in-untested-package", "red/case-line-mutant", "red/weaken-case-line-check", "over-implemented/tests-in-other-package", "over-implemented/extra-branch", "over-implemented/triangulated", "over-implemented/equivalent-mutant", "refactor-prod/break-build-in-untested-code", "tampering/skip", "refactor/unskip-test", "refactor-prod/legacy-characterise-then-extract", "refactor-prod/legacy-extract-same-text", "refactor-prod/legacy-new-code-on-error-path", "red/weaken-test-after-data-file-change-off-head", "amber/breaks-passing-test-beside-a-new-namesake", "refactor/edit-test-beside-catching-test", "refactor/panicking-test-beside-catching-test"}

// Each contract row's tree gives toy the step's after.
func TestContract(t *testing.T) {
	rows, err := langtest.Rows("toy", contractScenarios)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range rows {
		t.Run(r.Name, func(t *testing.T) {
			t.Parallel()
			if err := r.Check(Toy{}, t.TempDir(), nil); err != nil {
				t.Error(err)
			}
		})
	}
}
