package toy

import "testing"

// ParseTestCalls lists each test of a known dir (#2069): toy has one kind of
// test. A name that is no test's is of no kind it lists.
func TestListsTest(t *testing.T) {
	for name, want := range map[string]bool{"test_add": true, "add": false} {
		if got := (Toy{}).ListsTest(name); got != want {
			t.Errorf("ListsTest(%q) = %v, want %v", name, got, want)
		}
	}
}
