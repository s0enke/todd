package outcomes

import "maps"

// Production is c for the detection map (#657, Q94): its keys see the
// root's tree without the files test names, so an edit of test code keeps
// them. The files a caller sets are its own to leave out. A nil Check
// stays nil.
func (c *Check) Production(test func(path string) bool) *Check {
	if c == nil {
		return nil
	}
	p := &Check{store: c.store, base: c.base, clock: c.clock, origin: c.counter()} // its own tree parts, c's lookups (#1591)
	p.base.Tree = maps.Clone(c.base.Tree)
	maps.DeleteFunc(p.base.Tree, func(path, _ string) bool { return test(path) })
	return p
}
