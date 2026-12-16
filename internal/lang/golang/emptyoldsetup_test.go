package golang

import "testing"

// A new test file with a TestMain or an init runs before every test of
// its package, so it is Other (#1196).
func TestTestFileEditFromAnEmptyFileWithSetup(t *testing.T) {
	for name, setup := range map[string]string{
		"TestMain": "func TestMain(m *testing.M) {}\n",
		"init":     "func init() {}\n",
	} {
		e, err := Go{}.TestFileEdit(nil, []byte("package calc\n\nimport \"testing\"\n\n"+setup))
		if err != nil || !e.Other {
			t.Errorf("%s: got %+v, %v; want Other", name, e, err)
		}
	}
}
