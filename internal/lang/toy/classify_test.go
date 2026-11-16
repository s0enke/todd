package toy

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

func TestClassify(t *testing.T) {
	for path, want := range map[string]lang.Kind{
		"calc_test.toy": lang.Test,
		"calc.toy":      lang.Production,
		"sub/x.toy":     lang.Production,
		"README.md":     lang.Other,
	} {
		if got := (Toy{}).Classify(path); got != want {
			t.Errorf("Classify(%q) = %v, want %v", path, got, want)
		}
	}
}
