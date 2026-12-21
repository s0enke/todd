package covcache

import (
	"errors"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/s0enke/todd/internal/cachedir"
	"github.com/s0enke/todd/internal/lang"
)

// A cache file that cannot be created is an error: here the cache dir is
// so deep that its temp file's path is longer than the OS takes, which
// root cannot override either.
func TestSaveCannotCreate(t *testing.T) {
	cache := t.TempDir()
	// The project's cache dir is cache/todd/<64 hex>: 70 more. At 4085 it
	// can be made, a file in it can't.
	for len(cache)+70 < 4085 {
		cache = filepath.Join(cache, strings.Repeat("c", min(200, 4085-70-len(cache)-1)))
	}
	t.Setenv("XDG_CACHE_HOME", cache)

	err := cachedir.SaveKillers(t.TempDir(), map[string]lang.UnitID{})

	if !errors.Is(err, syscall.ENAMETOOLONG) {
		t.Errorf("got %v, want the path too long", err)
	}
}
