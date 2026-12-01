package golang

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

var _ lang.Partitioner = Go{}

// sum is a fake MD5 checksum, 32 characters as mutago's blacklist needs.
func sum(c string) string { return strings.Repeat(c, 32) }

// listing is a report.json of mutago's listing run with an entry per
// checksum in each list.
func listing(lists map[string][]string) []byte {
	var parts []string
	for name, sums := range lists {
		var es []string
		for _, s := range sums {
			es = append(es, fmt.Sprintf(`{"checksum": %q, "mutator": {"mutatorName": "branch/if"}}`, s))
		}
		parts = append(parts, fmt.Sprintf("%q: [%s]", name, strings.Join(es, ", ")))
	}
	return []byte(`{"stats": {"totalMutantsCount": 5}, ` + strings.Join(parts, ", ") + "}")
}

// A whole package's run splits by its listing's checksums (#980): sorted,
// each one once, dealt round robin, from every list (a listing's mutants
// are killed, but any list counts). Part k's run reads the blacklist
// .todd-skip, which lists every other part's checksums, so each mutant runs
// in exactly one part. The same listing gives the same parts.
func TestParts(t *testing.T) {
	a := listing(map[string][]string{"killed": {sum("3"), sum("1"), sum("3")}, "escaped": {sum("2")}, "errored": {sum("4")}, "notCovered": {sum("5")}})
	b := listing(map[string][]string{"killed": {sum("5"), sum("4"), sum("2"), sum("1"), sum("3")}})
	want := []map[string]string{
		{".todd-skip": sum("2") + "\n" + sum("4") + "\n"},
		{".todd-skip": sum("1") + "\n" + sum("3") + "\n" + sum("5") + "\n"},
	}

	for _, l := range [][]byte{a, b} {
		if parts, err := (Go{}).Parts(l, 2); err != nil || !reflect.DeepEqual(parts, want) {
			t.Errorf("Parts(%s) = %q, %v; want %q", l, parts, err, want)
		}
	}
	if _, err := (Go{}).Parts([]byte("not json"), 2); err == nil {
		t.Error("Parts of a broken listing: no error")
	}

	whole, _ := Go{}.Mutation("calc", nil)
	if got, want := (Go{}).Part(append([]string{"base"}, whole...)), slices.Insert(append([]string{"base"}, whole...), len(whole), "--blacklist=.todd-skip"); !slices.Equal(got, want) {
		t.Errorf("Part = %q, want %q", got, want)
	}
}
