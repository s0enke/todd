// Package mode says which mutant questions a check asks (TODD_MUTANTS, Q163).
// A new mode is one more row of the table.
package mode

// Question is a mutant question (GLOSSARY.md).
type Question string

const (
	Undetected Question = "undetected"      // which mutants of a production change no test detects
	Lost       Question = "lost detections" // which detections a test edit lost
	New        Question = "new detections"  // which detections only the added tests bring
)

// Mode is a value of TODD_MUTANTS; the zero value is On.
type Mode string

const (
	On  Mode = "on"
	Off Mode = "off"
)

// Parse is the mode that v names: On for "".
func Parse(string) (Mode, error) { return "", nil }

// Asks says whether a check in mode m asks q.
func (m Mode) Asks(Question) bool { return false }
