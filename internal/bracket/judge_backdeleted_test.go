package bracket

import "testing"

// A call that deletes a test file new since the last green, and leaves no
// code file different from it, is back at the last green (#1493).
func TestJudgeTreeKeepsADeletionBackToTheLastGreen(t *testing.T) {
	last := record{files: map[string]string{"a_test.go": "green"}}
	deletes := Call{Before: "t1", After: "t2", Changes: []Change{{Path: "b_test.go", Status: Deleted}}}
	check := &treeCheck{cause: "test-passes"}

	got := JudgeTree(deletes, last, "/p", isGo, tree(map[string]string{"a_test.go": "green", "b_test.go": "red"}), check.check)

	if got != "" || len(check.calls) != 0 {
		t.Errorf("JudgeTree = %q after %d tree checks, want it kept and none", got, len(check.calls))
	}
}

// Every path the call changed counts, not the last one: a file the last
// green lacks before one it holds still goes back (#1493).
func TestJudgeTreePutsBackAFileTheLastGreenLacksBeforeOneItHolds(t *testing.T) {
	last := record{files: map[string]string{"a_test.go": "green"}}
	two := Call{Before: "t1", After: "t2", Changes: []Change{{Path: "research/x.go", Status: Modified}, {Path: "a_test.go", Status: Modified}}}
	check := &treeCheck{}

	got := JudgeTree(two, last, "/p", isGo, tree(map[string]string{"research/x.go": "old", "a_test.go": "red"}), check.check)

	if cause(got) != "bash-put-back" {
		t.Errorf("JudgeTree = %q, want a put-back: the last green has no research/x.go", got)
	}
}
