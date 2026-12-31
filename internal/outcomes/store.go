package outcomes

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/rogpeppe/go-internal/cache"
	"github.com/s0enke/todd/internal/lang"
)

// Expired says whether an entry that nobody used for age is past the age limit
// of the store: the one of the library's trim, which does not export it.
func Expired(age time.Duration) bool {
	return age > 5*24*time.Hour
}

// Outcome is a test run's result.
type Outcome struct {
	Result lang.Result
	Cause  string               // why amber, or red from no unit, as the adapter's code
	Units  map[lang.UnitID]bool // whether each unit (package, test) passed
}

// entry is an Outcome as stored: JSON has no array map keys.
type entry struct {
	Result lang.Result
	Cause  string
	Passed []lang.UnitID
	Failed []lang.UnitID
}

// Store keeps outcomes by run key in Go's build cache format: safe across
// processes and kills. A nil Store keeps nothing.
type Store struct{ c *cache.Cache }

// Dir is the store's directory: cache (TODD_CACHE) when set, else
// todd/outcomes in the user cache dir, shared by all projects.
func Dir(cache string) (string, error) {
	if cache != "" {
		return cache, nil
	}
	dir, err := os.UserCacheDir()
	return filepath.Join(dir, "todd", "outcomes"), err
}

// Open opens the store in dir, made if missing; nil when it can't. It
// drops entries unused for days, at most once a day (Go's build cache
// trim); a failed trim keeps them.
func Open(dir string) *Store {
	_ = os.MkdirAll(dir, fs.ModePerm) // still missing: Open fails
	c, err := cache.Open(dir)
	if err != nil {
		return nil
	}
	_ = c.Trim()
	return &Store{c}
}

// Get is the outcome stored for key; a miss when none can be read.
func (s *Store) Get(key [32]byte) (Outcome, bool) {
	if s == nil {
		return Outcome{}, false
	}
	b, _, err := s.c.GetBytes(key)
	var e entry
	if err != nil || json.Unmarshal(b, &e) != nil {
		return Outcome{}, false
	}
	o := Outcome{Result: e.Result, Cause: e.Cause, Units: map[lang.UnitID]bool{}}
	for _, u := range e.Passed {
		o.Units[u] = true
	}
	for _, u := range e.Failed {
		o.Units[u] = false
	}
	return o, true
}

// Report is the report stored for key, as written; a miss when none can be
// read.
func (s *Store) Report(key [32]byte) ([]byte, bool) {
	if s == nil {
		return nil, false
	}
	b, _, err := s.c.GetBytes(key)
	return b, err == nil
}

// PutReport stores report for key. A failed write is dropped: the next try
// runs again.
func (s *Store) PutReport(key [32]byte, report []byte) {
	if s != nil {
		_ = s.c.PutBytes(key, report)
	}
}

// Put stores o for key, unless it is a timeout, no result or zero tests
// (which Parse also gives for output it can't read): those run again. A
// failed write is dropped: the next try runs again.
func (s *Store) Put(key [32]byte, o Outcome) {
	if s == nil || o.Result == 0 || o.Cause == "timeout" || o.Cause == "zero-tests" {
		return
	}
	e := entry{Result: o.Result, Cause: o.Cause}
	for u, passed := range o.Units {
		if passed {
			e.Passed = append(e.Passed, u)
		} else {
			e.Failed = append(e.Failed, u)
		}
	}
	b, _ := json.Marshal(e) // a struct of strings and ints: no error
	_ = s.c.PutBytes(key, b)
}
