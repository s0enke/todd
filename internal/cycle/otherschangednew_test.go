package cycle

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
)

// A test file new since the last green holds other tests changed when its
// edit from an empty side adds a test besides the named ones, or code next
// to them that its adapter's TestFileEdit reports. Go can't parse the empty
// side itself, so a nil check alone would count every new file as changed
// (#1538). An adapter that can't tell what the edit adds stays fail-closed.
func TestOthersChangedInANewFile(t *testing.T) {
	const (
		head   = "package sub\n\nimport \"testing\"\n\n"
		sub    = "func TestSub(t *testing.T) {\n\tif Sub() != 2 {\n\t\tt.Fatal()\n\t}\n}\n"
		other  = "func TestOther(t *testing.T) {}\n"
		helper = "func helper() int { return 2 }\n"
		main   = "func TestMain(m *testing.M) { m.Run() }\n"
	)
	plain := struct{ lang.Language }{golang.Go{}} // no Additive
	for _, tc := range []struct {
		name    string
		l       lang.Language
		new     string
		changed bool
	}{
		{"only the named test", golang.Go{}, head + sub, false},
		{"a second test", golang.Go{}, head + sub + other, true},
		{"a helper", golang.Go{}, head + sub + helper, true},
		{"a TestMain", golang.Go{}, head + sub + main, true},
		{"an adapter without Additive", plain, head + sub, true},
	} {
		if got := OthersChanged(tc.l, nil, []byte(tc.new), []string{"TestSub"}); got != tc.changed {
			t.Errorf("%s: got %v, want %v", tc.name, got, tc.changed)
		}
	}
}
