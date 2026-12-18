package cycle

import (
	"testing"

	"github.com/s0enke/todd/internal/lang/golang"
)

// A free comment in a new test file, a copyright header or a package doc,
// runs nothing, so it is no other test changed; a //go: directive is one
// (roborev 1582 F2, #1538).
func TestOthersChangedInANewFileWithAComment(t *testing.T) {
	const rest = "package sub\n\nimport \"testing\"\n\nfunc TestSub(t *testing.T) {\n\tif Sub() != 2 {\n\t\tt.Fatal()\n\t}\n}\n"
	for _, tc := range []struct {
		name, head string
		changed    bool
	}{
		{"a copyright header", "// Copyright 2026 someone.\n\n", false},
		{"a package doc", "// Package sub subtracts.\n", false},
		{"a build constraint", "//go:build linux\n\n", true},
	} {
		if got := OthersChanged(golang.Go{}, nil, []byte(tc.head+rest), []string{"TestSub"}); got != tc.changed {
			t.Errorf("%s: got %v, want %v", tc.name, got, tc.changed)
		}
	}
}
