// Package mode says which mutant questions a check asks (TODD_MUTANTS, Q163).
// A new mode is one more row of the table.
package mode

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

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

var asked = map[Mode][]Question{
	On:  {Undetected, Lost, New},
	Off: {},
}

// Parse is the mode that v names: On for "".
func Parse(v string) (Mode, error) {
	if v == "" {
		return On, nil
	}
	if _, ok := asked[Mode(v)]; !ok {
		return On, fmt.Errorf("%q is not %s", v, names())
	}
	return Mode(v), nil
}

func names() string {
	var all []string
	for _, m := range slices.Backward(slices.Sorted(maps.Keys(asked))) {
		all = append(all, string(m))
	}
	return strings.Join(all, " or ")
}

// Asks says whether a check in mode m asks q.
func (m Mode) Asks(q Question) bool {
	if m == "" {
		m = On
	}
	return slices.Contains(asked[m], q)
}
