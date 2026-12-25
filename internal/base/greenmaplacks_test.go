package base

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/git"
)

// A green test edit moves the record and not the map (TestEdited), so the
// map lacks each test of the last green it has no coverage of in that
// shape: one changed since the map, one new in its file, and each of a
// test file new since the map (#1318). By name.
func TestGreenMapLacks(t *testing.T) {
	const more = "test_more() {\n\tadd 1 1\n}\ntest_also() {\n\tadd 2 2\n}\n"
	for _, tc := range []struct {
		name          string
		green, mapped map[string]string
		want          []string
	}{
		{"the map's shapes in another version of the file", map[string]string{"calc_test.toy": tested}, map[string]string{"calc_test.toy": "# older\n" + tested}, nil},
		{"a test changed since the map", map[string]string{"calc_test.toy": tested}, map[string]string{"calc_test.toy": ". ./calc.toy\ntest_add() {\n\tadd 1 1\n}\n"}, []string{"test_add"}},
		{"tests new in their file since the map", map[string]string{"calc_test.toy": tested + more}, map[string]string{"calc_test.toy": tested}, []string{"test_also", "test_more"}},
		{"a test file new since the map", map[string]string{"calc_test.toy": tested}, nil, []string{"test_add"}},
		{"a test deleted since the map", map[string]string{"calc_test.toy": tested}, map[string]string{"calc_test.toy": tested + more}, nil},
		{"a test file the last green does not have", nil, map[string]string{"calc_test.toy": tested}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := greenMapOf(t, tc.green, tc.mapped, nil).Lacks(git.Adapter{}, "calc_test.toy"); !slices.Equal(got, tc.want) {
				t.Errorf("Lacks = %q, want %q", got, tc.want)
			}
		})
	}
}
