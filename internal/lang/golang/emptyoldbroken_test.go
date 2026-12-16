package golang

import "testing"

// A new test file without a package clause does not read (#1196).
func TestTestFileEditFromAnEmptyFileToNoGo(t *testing.T) {
	if _, err := (Go{}).TestFileEdit(nil, []byte("not go\n")); err == nil {
		t.Error("got no error, want one")
	}
}
