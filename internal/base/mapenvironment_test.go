package base

import (
	"testing"

	"github.com/s0enke/todd/internal/cachedir"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun/cached"
)

// toolchained is toy with a toolchain whose fingerprint is version.
type toolchained struct {
	toy.Toy
	version string
}

func (l toolchained) Fingerprint() []string { return []string{"echo", l.version} }

// A map built in another environment (toolchain, exec prefix or env) than
// the check's is no map of the last green, as is one from before maps held
// it (#1833). HEAD's map stands in for the last green's on the same terms.
func TestMapInEnvironment(t *testing.T) {
	root := t.TempDir()
	config := func(prefix, env string) runner.Config {
		c := runner.LoadConfig()
		c.ExecPrefix, c.Env = prefix, []string{env}
		return c
	}
	l, c := toolchained{version: "1"}, config("env B=1", "A=1")
	same := runner.MapEnvironment(l, c, root)
	for name, tc := range map[string]struct {
		last, head string // the environment of the map; "none": no map
		want       string // the test of the map given; "": none
	}{
		"the last green's, the same":                       {last: same, head: "none", want: "TestLast"},
		"the last green's, another toolchain":              {last: runner.MapEnvironment(toolchained{version: "2"}, c, root), head: "none"},
		"the last green's, another exec prefix":            {last: runner.MapEnvironment(l, config("env B=2", "A=1"), root), head: "none"},
		"the last green's, another env":                    {last: runner.MapEnvironment(l, config("env B=1", "A=2"), root), head: "none"},
		"the last green's, from before":                    {last: "", head: "none"},
		"HEAD's, the same":                                 {last: "none", head: same, want: "TestHead"},
		"HEAD's, another":                                  {last: "none", head: "another"},
		"the last green's of another, HEAD's of the same":  {last: "another", head: same, want: "TestHead"},
		"the last green's of the same, HEAD's of the same": {last: same, head: same, want: "TestLast"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			t.Setenv("HOME", t.TempDir()) // os.UserCacheDir ignores XDG_CACHE_HOME on macOS
			built := func(test, environment string) covermap.Taken {
				return covermap.Taken{Tree: covermap.Tree{Environment: environment}, Map: lang.CoverageMap{Units: []lang.Unit{{Package: ".", Test: test}}}}
			}
			if tc.last != "none" {
				if err := cachedir.Write(root, mapFile, built("TestLast", tc.last)); err != nil {
					t.Fatal(err)
				}
			}
			if tc.head != "none" {
				if err := cached.SaveHead(root, built("TestHead", tc.head)); err != nil {
					t.Fatal(err)
				}
			}

			m, ok := Map(l, c, root)

			got := ""
			if len(m.Map.Units) > 0 {
				got = m.Map.Units[0].Test
			}
			if got != tc.want || ok != (tc.want != "") {
				t.Errorf("got the map of %q (%v), want %q", got, ok, tc.want)
			}
		})
	}
}
