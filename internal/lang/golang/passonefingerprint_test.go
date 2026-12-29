package golang

import (
	"testing"
)

// PassOneFingerprint folds every shipped helper file into the key (#1099,
// #1118), not only main.go, so the outcome store does not reuse a report an
// older helper with a different plan.go or onebuild.go wrote.
func TestPassOneFingerprint(t *testing.T) {
	want := fingerprint(map[string][]byte{
		"main.go":       passOneHelper,
		"plan.go":       passOnePlan,
		"onebuild.go":   passOneOneBuild,
		"typecheck.go":  passOneTypeCheck,
		"astdiff.go":    passOneAstDiff,
		"types.go":      passOneTypes,
		"vetarm.go":     passOneVetArm,
		"emptyif.go":    passOneEmptyIf,
		"tree.go":       passOneTree,
		"readlog.go":    passOneReadLog,
		"units/main.go": unitsSrc,
	})
	if got := (Go{}).PassOneFingerprint(); got != want {
		t.Errorf("PassOneFingerprint = %q, want the fingerprint of every shipped file %q", got, want)
	}
}
