package golang

import "testing"

// Reclassified marks a .go file (not a _test.go) in a test package: #629
// turned its kind from Production to Test. A file outside a test package, a
// _test.go, a non-.go file and the adapter with no test packages are not
// reclassified (#1053).
func TestReclassified(t *testing.T) {
	g := Go{testPackages: []string{"lt"}}
	for _, c := range []struct {
		path string
		want bool
	}{
		{"lt/fake.go", true},
		{"lt/fake_test.go", false},
		{"other/x.go", false},
		{"lt/data.txt", false},
	} {
		if got := g.Reclassified(c.path); got != c.want {
			t.Errorf("Reclassified(%q) = %v, want %v", c.path, got, c.want)
		}
	}
	if (Go{}).Reclassified("lt/fake.go") {
		t.Error("with no test packages, nothing is reclassified")
	}
}
