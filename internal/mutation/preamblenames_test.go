package mutation

import (
	"time"
)

// timesApartPreparing is a preparing toy whose preamble's tests' timed run
// and own time differ.
type timesApartPreparing struct{ preparing }

func (timesApartPreparing) Times([]byte) (time.Duration, time.Duration, error) {
	return 7 * time.Millisecond, 50 * time.Millisecond, nil
}
