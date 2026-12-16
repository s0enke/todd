package mutation

import (
	"time"
)

// timedApartPassOne is a limitCapturingPassOne whose preamble's own time
// (build and self-check) is longer than its tests' timed run.
type timedApartPassOne struct{ limitCapturingPassOne }

func (timedApartPassOne) Times([]byte) (time.Duration, time.Duration, error) {
	return 7 * time.Second, 50 * time.Second, nil
}
