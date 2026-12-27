package runner

import "golang.org/x/sync/singleflight"

// Flight holds a check's coverage map questions that are being answered now
// (#2067).
type Flight struct{ group singleflight.Group }

// flight is what c's askers of a coverage map share; nil: each is on its
// own, as outside a check and in a confirmation run, which runs alone (Q89).
func (c Config) flight() *singleflight.Group {
	if c.Flight == nil || c.Confirm {
		return nil
	}
	return &c.Flight.group
}
