package git

import "testing"

// With a relative TMPDIR the patterns count too: git reads their file from
// another dir (#1670, roborev 3979).
func TestAdapterExcludesWithARelativeTempDir(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("TMPDIR", ".")

	if !(Adapter{}).Excludes("newpkg/\n", "newpkg/a.toy") {
		t.Error("got not excluded, want excluded")
	}
}
