package contract

import (
	"maps"
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
)

// The coverage map's run tells why a unit broke if no check of its test
// failed, for each way go lets a test crash (#2096).
func TestMapRunTellsWhyAUnitBroke(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	files := map[string]string{
		"go.mod": "module example.com/m\n\ngo 1.24\n",
		"a/a_test.go": `package a

import (
	"os"
	"testing"
	"time"
)

var none *int

func TestPanics(t *testing.T) { panic("boom") }

func TestPanicsInASubtest(t *testing.T) {
	t.Run("sub", func(t *testing.T) { panic("boom") })
}

func TestPanicsInAGoroutine(t *testing.T) {
	go panic("boom")
	time.Sleep(time.Hour)
}

func TestNilPointer(t *testing.T) { t.Log(*none) }

func TestHangs(t *testing.T) { time.Sleep(time.Hour) }

func TestExits(t *testing.T) { os.Exit(1) }

func TestRecovers(t *testing.T) {
	defer func() { _ = recover() }()
	panic("boom")
}

func TestFails(t *testing.T) { t.Error("want 1, got 2") }
`,
	}
	for name, content := range files {
		write(t, filepath.Join(dir, name), content)
	}
	got := map[string]string{}
	// A run of its own with a short limit for the test that hangs: the limit of
	// the others must hold on a loaded machine too.
	for limit, tests := range map[time.Duration][]string{
		time.Second: {"TestHangs"},
		time.Minute: {"TestPanics", "TestPanicsInASubtest", "TestPanicsInAGoroutine", "TestNilPointer", "TestExits", "TestRecovers", "TestFails"},
	} {
		var only []lang.Unit
		for _, test := range tests {
			only = append(only, lang.Unit{Package: "example.com/m/a", Test: test})
		}
		a := golang.Go{}.Units(limit, only)
		for name, content := range a.Files {
			write(t, filepath.Join(dir, name), string(content))
		}

		m, err := golang.Go{}.ParseUnits(unseenRun(t, dir, a.Argv))

		if err != nil {
			t.Fatal(err)
		}
		for _, u := range m.Units {
			got[u.Test] = u.Broke
			if passes := u.Test == "TestRecovers"; u.Failed == passes {
				t.Errorf("%s: failed %v, want %v", u.Test, u.Failed, !passes)
			}
		}
	}
	want := map[string]string{
		"TestPanics":               "panic",
		"TestPanicsInASubtest/sub": "panic",
		"TestPanicsInAGoroutine":   "panic",
		"TestNilPointer":           "panic",
		"TestHangs":                "timeout",
		"TestExits":                "package-failed",
		"TestRecovers":             "",
		"TestFails":                "",
	}
	if !maps.Equal(got, want) {
		t.Errorf("broke %q, want %q", got, want)
	}
}
