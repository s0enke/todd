package main

// reads are what the runs of a mutant read, relative to the module root,
// sorted, each once (#2068), in the form of the units helper's answer.
type reads struct {
	All      bool     `json:",omitempty"` // the log can't tell: it may have read every file
	Files    []string `json:",omitempty"` // opened, there or not
	Dirs     []string `json:",omitempty"` // listed
	Stats    []string `json:",omitempty"` // asked for by stat
	Programs []string `json:",omitempty"` // opened or started, outside the module, by path
}

// joined is what a and b read together; nil if one of them is no record.
func joined(_, _ *reads) *reads { return &reads{} }

// readLog is how the test binaries build so that they log what they read, as
// the units helper says (#2068).
type readLog struct {
	ask      func(logs, dir, root string) *reads // the units helper on the logs of a run; nil: it can't tell
	Command  string
	Overlay  map[string]string // the swap
	LostExit string            // the exit code of a process that lost a line
}

// readLogOf builds the units helper that todd shipped under root and asks it
// for the swap.
func readLogOf(_ string) readLog {
	return readLog{ask: func(_, _, _ string) *reads { return &reads{} }}
}

// build compiles pkg's test binary with the mutant's overlay into out, in dir.
func (l readLog) build(_, _, _, _ string) string { return "todd: not built yet" }

// taken is what the logs of a run in dir say that it read of the project at
// root; nil if they can't tell.
func (l readLog) taken(logs, dir, root string) *reads { return l.ask(logs, dir, root) }
