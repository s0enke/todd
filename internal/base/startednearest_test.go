package base

import (
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// The map beside a start's record is the kept one nearest its tree, also
// when a parallel check saved the map of another tree since. With no kept
// map there is none: the map there is of an older tree (#2044).
func TestWriteStartTakesTheNearestMap(t *testing.T) {
	mapOf := func(test, content string) covcache.Cache {
		return covcache.Cache{
			Tree: covcache.Tree{Files: map[string]string{"calc.toy": covcache.FileHash([]byte(content))}},
			Map:  lang.CoverageMap{Units: []lang.Unit{{Package: ".", Test: test}}},
		}
	}
	run := mapOf("test_add", add)
	want := run
	want.Deps = map[string][]string{"p": {add}}
	for _, tc := range []struct {
		name string
		kept []covcache.Cache // oldest first
		want covcache.Cache
		ok   bool
	}{
		{"another tree's map saved since", []covcache.Cache{run, mapOf("test_sub", sub)}, want, true},
		{"no kept map", nil, covcache.Cache{}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("TODD_TEST_TIMEOUT", "60s")
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			t.Setenv("HOME", t.TempDir()) // os.UserCacheDir ignores XDG_CACHE_HOME on macOS
			root, repo := vcstest.Committed(t, map[string]string{"calc.toy": add})
			if err := covcache.Write(root, mapFile, mapOf("test_older", sub)); err != nil {
				t.Fatal(err)
			}
			for _, m := range tc.kept {
				if err := covcache.Save(root, m); err != nil {
					t.Fatal(err)
				}
			}

			err := WriteStart(repo, startDeps{}, runner.LoadConfig(), root, map[string]string{"calc.toy": add}, true)

			if m, ok := covcache.Read[covcache.Cache](root, mapFile); err != nil || ok != tc.ok || !reflect.DeepEqual(m, tc.want) {
				t.Errorf("error %v, map %v (%v); want %v (%v)", err, m, ok, tc.want, tc.ok)
			}
		})
	}
}
