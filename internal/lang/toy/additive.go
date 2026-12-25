package toy

import (
	"errors"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/s0enke/todd/internal/lang"
)

// TestFileEdit: what the edit from old to new of a toy test file changes
// next to its test_ functions (#784), as Go's does (#298): the old lines of
// each other function it changes or removes (helpers), the variables it
// changes or removes (decls), and whether it changes or adds any other
// line that runs when the file is sourced (other). Comments and blank
// lines run nothing; a new function is one no old test can call (#814).
// One difference from Go: a variable the edit adds is a decl too. In bash
// an old test can read any name, and an unset one reads as empty, so a
// new variable can change what an old test does. In the edit that creates
// or deletes the file, a source line is no other change (#1538): each test
// runs in a subshell that sources its own file only (run), so the line
// reaches no old test, as Go's imports in a new file reach none (#1196).
// One that leaves an old file is none either (#1957), as Go's import that
// leaves with the tests that used it (#484). Toy has no build that proves
// the line unused. The test run after the edit shows a call that is now
// missing. It does not show a kept test that read a variable of the sourced
// file, or ran its redefinition of a function: a known limit of toy (#1957).
func (Toy) TestFileEdit(old, new []byte) (lang.TestFileEdit, error) {
	was, err1 := nonTestParts(old)
	now, err2 := nonTestParts(new)
	if err := errors.Join(err1, err2); err != nil {
		return lang.TestFileEdit{}, err
	}
	e := lang.TestFileEdit{Helpers: map[int]bool{}}
	created := len(old) == 0 // the edit creates the file (#1538)
	decls := map[string]bool{}
	added := map[string]bool{}
	changed := map[string]bool{} // the names of the helpers it changes or removes
	for text, parts := range was {
		for _, p := range parts[min(len(now[text]), len(parts)):] { // changed or removed
			switch {
			case p.fn != nil:
				changed[p.name] = true
				for l := p.fn.From; l <= p.fn.To; l++ {
					e.Helpers[l] = true
				}
			case p.name != "":
				decls[p.name] = true
			case sourceLine.MatchString(text): // toy's import, gone with the tests that used it, as Go's in #484 (#1957)
			default:
				return lang.TestFileEdit{Other: true}, nil
			}
		}
	}
	for text, parts := range now {
		for _, p := range parts[min(len(was[text]), len(parts)):] { // added
			switch {
			case p.fn != nil:
				if !changed[p.name] {
					added[p.name] = true
				}
			case p.name != "":
				decls[p.name] = true
			case created && sourceLine.MatchString(text): // toy's import, as Go's in #1196
			default:
				return lang.TestFileEdit{Other: true}, nil
			}
		}
	}
	e.Decls = slices.Sorted(maps.Keys(decls))
	e.Added = slices.Sorted(maps.Keys(added))
	return e, nil
}

// sourceLine is a top-level toy line that only sources a toy file by a
// plain path: toy's import, as DepsCommand's sed reads it, with no other
// command on the line (roborev 1585 F1).
var sourceLine = regexp.MustCompile(`^\. \./[A-Za-z0-9_./-]+\.toy\n?$`)

// assignment is a top-level toy line that sets a variable, its name first.
var assignment = regexp.MustCompile(`^([A-Za-z_][A-Za-z0-9_]*)=`)

// part is a piece of a toy test file but its tests: a function, or a line
// outside functions, with the variable it sets, if any.
type part struct {
	fn   *lang.Func
	name string
}

// nonTestParts are a toy test file's parts but its tests, by their text;
// comments and blank lines are none.
func nonTestParts(src []byte) (map[string][]part, error) {
	funcs, skeleton, _, err := parse(src)
	if err != nil {
		return nil, err
	}
	parts := map[string][]part{}
	for name, f := range funcs {
		if !isTest(name) {
			parts[f.Body] = append(parts[f.Body], part{fn: &f, name: name})
		}
	}
	for line := range strings.Lines(skeleton) {
		if strings.TrimSpace(line) == "" {
			continue
		}
		var name string
		if m := assignment.FindStringSubmatch(line); m != nil {
			name = m[1]
		}
		parts[line] = append(parts[line], part{name: name})
	}
	return parts, nil
}
