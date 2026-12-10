package lang

import (
	"reflect"
	"testing"
)

// A unit's identity is a type of its own (#1230): a bare [2]string or a
// pair of strings does not stand in for a unit unconverted. It holds the
// unit's package and test, no more.
func TestUnitIDIsANamedPair(t *testing.T) {
	typ := reflect.TypeFor[UnitID]()
	if typ.Name() != "UnitID" || typ.Len() != 2 {
		t.Errorf("got %v named %q of length %d, want a type UnitID of a package and a test", typ, typ.Name(), typ.Len())
	}
}
