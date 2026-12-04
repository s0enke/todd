package golang

import "github.com/s0enke/todd/internal/lang"

// ReachTestIDs is each test's id for the detection map from the test code
// it reaches (#699).
func (Go) ReachTestIDs(srcs map[string]string, testOnly []lang.Shape) (map[string]string, bool) {
	return nil, true
}
