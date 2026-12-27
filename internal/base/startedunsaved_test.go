package base

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// A start's record that cannot be saved is an error, and the map beside it
// stays: it goes with the record that is there (#2044).
func TestWriteStartSaysTheRecordIsNotSaved(t *testing.T) {
	older := covcache.Cache{Map: lang.CoverageMap{Units: []lang.Unit{{Package: ".", Test: "test_older"}}}}
	for _, mapped := range []bool{true, false} {
		t.Setenv("XDG_CACHE_HOME", t.TempDir())
		t.Setenv("HOME", t.TempDir()) // os.UserCacheDir ignores XDG_CACHE_HOME on macOS
		root, repo := vcstest.Committed(t, map[string]string{"calc.toy": add})
		if err := covcache.Write(root, mapFile, older); err != nil {
			t.Fatal(err)
		}
		path, err := covcache.Path(root, recordFile)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(filepath.Join(path, "in the way"), 0o755); err != nil { // no file can take a directory's place
			t.Fatal(err)
		}

		err = WriteStart(repo, toy.Toy{}, runner.LoadConfig(), root, map[string]string{"calc.toy": add}, mapped)

		if m, ok := covcache.Read[covcache.Cache](root, mapFile); err == nil || !ok || !reflect.DeepEqual(m, older) {
			t.Errorf("mapped %v: error %v, map %v (%v); want an error and the map as it was", mapped, err, m, ok)
		}
	}
}
