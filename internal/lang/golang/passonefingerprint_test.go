package golang

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"
)

// PassOneFingerprint is the sha256 of the embedded helper source (#1099), which
// the outcome store folds into the helper report's key so a report an older
// helper wrote is not reused.
func TestPassOneFingerprint(t *testing.T) {
	sum := sha256.Sum256(passOneHelper)
	if got, want := (Go{}).PassOneFingerprint(), hex.EncodeToString(sum[:]); got != want {
		t.Errorf("PassOneFingerprint = %q, want %q (the sha256 of the embedded helper)", got, want)
	}
}
