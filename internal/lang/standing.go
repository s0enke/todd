package lang

// Line is a line of a file, by its path from the project root.
type Line struct {
	File string
	Line int
}

// Stand is what stands for a line no test can run (Q102): the lines
// standing for it, whose covering tests count as its own, and the tests
// that stand for it directly, as units of the coverage map (by Package and
// Test).
type Stand struct {
	Lines []Line
	Tests []Unit
}

// Stands is Standing with its answer as Stand (#857), lines and tests.
// Temporary name: it becomes Standing once every adapter answers Stand.
type Stands interface {
	// StandingCommand asks, for each of lines, what stands for it.
	StandingCommand(lines []Line) *Analysis
	// ParseStands reads its stdout: each asked line no test can run ->
	// what stands for it, neither lines nor tests if nothing uses it
	// (ignored). A line it leaves out is one a test can run.
	ParseStands(stdout []byte) (map[Line]Stand, error)
}

// Standing is an adapter that knows which lines stand for a line no test
// can run (Q102, covering test): a declaration's uses, also through other
// declarations.
type Standing interface {
	// StandingCommand asks, for each of lines, the lines standing for it.
	StandingCommand(lines []Line) *Analysis
	// ParseStanding reads its stdout: each asked line no test can run ->
	// the lines standing for it, none if nothing uses it (ignored). A line
	// it leaves out is one a test can run.
	ParseStanding(stdout []byte) (map[Line][]Line, error)
}
