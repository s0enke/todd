// Package covcache keeps the coverage map between checks and says which of
// its units must run again after the code changed (#145).
package covcache

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
)

// file is where the cache of the project at root lives: in the user's cache
// dir (like Go's build cache), never in the project.
func file(root, name string) (string, error) {
	dir, err := os.UserCacheDir()
	abs, err2 := filepath.Abs(root) // "." is the project of the working dir (#306)
	if err = errors.Join(err, err2); err != nil {
		return "", err
	}
	sum := sha256.Sum256([]byte(abs))
	return filepath.Join(dir, "todd", hex.EncodeToString(sum[:]), name), nil
}

// Path is where the file name of the cache of the project at root lives.
func Path(root, name string) (string, error) {
	return file(root, name)
}

// Drop deletes the cache of the project at root.
func Drop(root string) {
	dir, _ := file(root, "") // no cache dir: "", which RemoveAll leaves alone
	_ = os.RemoveAll(dir)
}

// Remove deletes the file name of the cache of the project at root.
func Remove(root, name string) {
	path, _ := file(root, name) // no cache dir: "", which Remove leaves alone
	_ = os.Remove(path)
}

// LoadHead reads the map of git HEAD (#194), kept apart from the latest map
// so checks of a dirty tree compare with HEAD.
func LoadHead(root string) (c covermap.Cache, ok bool) {
	return Read[covermap.Cache](root, "head-map.json")
}

// SaveHead writes c as the map of git HEAD.
func SaveHead(root string, c covermap.Cache) error {
	return Write(root, "head-map.json", c)
}

// LoadKillers reads the unit (package, test) that last detected each
// mutant, by the mutant's ID (#230, #231, Q68); none if there is no store
// or it cannot be read.
func LoadKillers(root string) map[string]lang.UnitID {
	m, ok := Read[map[string]lang.UnitID](root, "killers.json")
	if !ok {
		return map[string]lang.UnitID{}
	}
	return m
}

// SaveKillers writes m as the units that last detected each mutant.
func SaveKillers(root string, m map[string]lang.UnitID) error {
	return Write(root, "killers.json", m)
}

func Read[T any](root, name string) (v T, ok bool) {
	path, err := file(root, name)
	if err != nil {
		return v, false
	}
	b, _ := os.ReadFile(path) // no file: no JSON
	if json.Unmarshal(b, &v) != nil {
		var zero T
		return zero, false
	}
	return v, true
}

// Write renames a complete temp file into place, so a check running at the
// same time never reads half a cache.
func Write(root, name string, c any) error {
	path, err := file(root, name)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	b, _ := json.Marshal(c) // a Cache or the killers map: they always marshal (#556)
	tmp, err := os.CreateTemp(filepath.Dir(path), "coverage-map-*.json")
	if err != nil {
		return err
	}
	_, err = tmp.Write(b)
	if err := errors.Join(err, tmp.Close()); err != nil {
		_ = os.Remove(tmp.Name())
		return err
	}
	return os.Rename(tmp.Name(), path)
}
