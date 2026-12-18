package cycle

import (
	"testing"

	"github.com/s0enke/todd/internal/lang/toy"
)

// A test file put back byte for byte as the last green held it is back,
// even when the file before the edit does not parse (#1493).
func TestBackToTheLastGreenByteForByte(t *testing.T) {
	const a = "test_a() {\nassert 1\n}\n"

	if !BackTo(toy.Toy{}, []byte(a), []byte("test_a() {\n"), []byte(a)) {
		t.Error("BackTo = false, want true: the file is the last green's again")
	}
}
