package savedby_test

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/savedby"
)

// What a clone saved is its own for that clone and another's for the others;
// without a saved clone it is not known whose it is. The field of a metrics
// line tells these three apart, and names no clone (#2084).
func TestOf(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, saved string
		want        savedby.Clone
		field       []any
	}{
		{"the asking clone", "/a", savedby.Own, []any{"clone", "own"}},
		{"another clone", "/b", savedby.Other, []any{"clone", "other"}},
		{"no clone named", "", savedby.Unknown, nil},
	} {
		got := savedby.Of(tc.saved, "/a")
		if got != tc.want || !reflect.DeepEqual(got.Field(), tc.field) {
			t.Errorf("%s: saved by %v with the field %v, want %v with %v", tc.name, got, got.Field(), tc.want, tc.field)
		}
	}
}

// An answer made of several stored ones is another clone's if one of them is,
// else not known if one of them is not, else the clone's own (#2084).
func TestJoined(t *testing.T) {
	t.Parallel()
	own, other, unknown := savedby.Own, savedby.Other, savedby.Unknown
	for _, tc := range []struct {
		parts []savedby.Clone
		want  savedby.Clone
	}{
		{nil, unknown},
		{[]savedby.Clone{own}, own},
		{[]savedby.Clone{own, own}, own},
		{[]savedby.Clone{own, unknown}, unknown},
		{[]savedby.Clone{unknown, own}, unknown},
		{[]savedby.Clone{own, other}, other},
		{[]savedby.Clone{other, own}, other},
		{[]savedby.Clone{unknown, other}, other},
		{[]savedby.Clone{other, unknown}, other},
	} {
		if got := savedby.Joined(tc.parts); got != tc.want {
			t.Errorf("%v joined: %v, want %v", tc.parts, got, tc.want)
		}
	}
}

// The fields of a store hit count its answers by the clone that stored them.
// A missing field is a count of zero, and the hits that no field counts are
// not known (#2084).
func TestCounted(t *testing.T) {
	t.Parallel()
	own, other, unknown := savedby.Own, savedby.Other, savedby.Unknown
	for _, tc := range []struct {
		hits []savedby.Clone
		want string
	}{
		{nil, "[]"},
		{[]savedby.Clone{unknown}, "[]"},
		{[]savedby.Clone{own}, "[own_clone 1]"},
		{[]savedby.Clone{other}, "[other_clone 1]"},
		{[]savedby.Clone{other, own, unknown, own}, "[own_clone 2 other_clone 1]"},
	} {
		if got := fmt.Sprint(savedby.Counted(tc.hits...)); got != tc.want {
			t.Errorf("%v counted: %s, want %s", tc.hits, got, tc.want)
		}
	}
}
