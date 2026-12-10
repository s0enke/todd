package lang

import (
	"reflect"
	"testing"
)

// A unit's identity is a type of its own (#1230): a map or slice of
// [2]string does not stand in for one of units unconverted. It holds the
// unit's package and test, no more.
func TestUnitIDIsANamedPair(t *testing.T) {
	typ := reflect.TypeFor[UnitID]()
	if typ.Name() != "UnitID" || typ.Len() != 2 {
		t.Errorf("got %v named %q of length %d, want a type UnitID of a package and a test", typ, typ.Name(), typ.Len())
	}
}
