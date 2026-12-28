package golang

import (
	"maps"
	"testing"
)

// A file a listed package embeds, its tests too, is no built file, also
// when a build compiles it (#1913): a test may run a copy of it without
// linking it. Embedded paths are relative to the embedding package's dir.
func TestBuiltFilesLeaveOutEmbeddedFiles(t *testing.T) {
	stdout := []byte(`{"ImportPath": "example.com/calc", "Dir": "/m/calc", "Module": {"Dir": "/m"}, "Match": ["./..."], "GoFiles": ["calc.go"], "EmbedFiles": ["neg/main.go"], "TestEmbedFiles": ["in/main.go"], "XTestEmbedFiles": ["ex/main.go"]}
{"ImportPath": "example.com/calc/neg", "Dir": "/m/calc/neg", "Module": {"Dir": "/m"}, "Match": ["./..."], "GoFiles": ["main.go", "neg.go"]}
{"ImportPath": "example.com/calc/in", "Dir": "/m/calc/in", "Module": {"Dir": "/m"}, "Match": ["./..."], "GoFiles": ["main.go"]}
{"ImportPath": "example.com/calc/ex", "Dir": "/m/calc/ex", "Module": {"Dir": "/m"}, "Match": ["./..."], "GoFiles": ["main.go"]}
`)

	got, err := Go{}.BuiltFiles(stdout)

	if want := map[string]bool{"calc/calc.go": true, "calc/neg/neg.go": true}; err != nil || !maps.Equal(got, want) {
		t.Errorf("BuiltFiles = %v, %v; want %v", got, err, want)
	}
}
