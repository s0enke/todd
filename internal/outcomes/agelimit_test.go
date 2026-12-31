package outcomes

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
)

// The age limit is five days, and an entry of just that age is within it
// (#2082).
func TestExpiredIsPastFiveDays(t *testing.T) {
	if Expired(120 * time.Hour) {
		t.Error("expired at the limit, want not")
	}
	if !Expired(120*time.Hour + 1) {
		t.Error("not expired past the limit, want expired")
	}
}

// Expired has the limit of the library that trims the store, which does not
// export it (#2082). The library adds an hour, because it notes a use at most
// once an hour.
func TestExpiredIsAsTheTrim(t *testing.T) {
	for _, age := range []time.Duration{121*time.Hour - time.Minute, 121*time.Hour + time.Minute} {
		dir, old := t.TempDir(), [32]byte{1}
		Open(dir).Put(old, Outcome{Result: lang.Green})
		used := time.Now().Add(-age)
		err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			if d.Name() == "trim.txt" { // the last trim: none yet
				return os.Remove(path)
			}
			return os.Chtimes(path, used, used)
		})
		if err != nil {
			t.Fatal(err)
		}
		if _, kept := Open(dir).Get(old); kept == Expired(age-time.Hour) {
			t.Errorf("an entry unused for %v: the trim kept it %v, expired %v; want one of them", age, kept, !kept)
		}
	}
}
