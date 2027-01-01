package toy

import (
	"maps"
	"testing"
)

// The content records of TestCallsCommand are no imports and no built files:
// the reach is that of the records of DepsCommand beside them (#2069).
func TestTestDepDirsOfTheListingOfTheCalls(t *testing.T) {
	stdout := []byte("content\tp/p.toy\tYQ==\ncontent\tq/q.toy\tYg==\nbuilt\tp/p.toy\nsources\tp/p.toy\tq/q.toy\nbuilt\tq/q.toy\n")
	for dir, want := range map[string]map[string]bool{
		"p": {"p": true, "q": true},
		".": {},
	} {
		if got, err := (Toy{}).TestDepDirs(stdout, dir); err != nil || !maps.Equal(got, want) {
			t.Errorf("the reach of %s is %v (%v), want %v", dir, got, err, want)
		}
	}
}
