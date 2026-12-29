package toy

import (
	"slices"
	"strings"
	"unicode"

	"github.com/s0enke/todd/internal/lang"
)

// parsedFile is a toy file parse split: its functions and skeleton, and for
// Mentions its path.
type parsedFile struct {
	path     string
	funcs    map[string]lang.Func
	skeleton string
}

// Mentions: the tests of the toy test files files (path -> source) that
// name one of names as a word, and the lines (file -> lines) of the other
// functions that do (#784), also through the variables set from one, in
// any order: a larger scope is safe. A local of the same name counts too.
// whole: another line that runs when a file is sourced names one.
func (Toy) Mentions(files map[string][]byte, names []string) (tests []string, helpers map[string]map[int]bool, whole bool, err error) {
	var parsed []parsedFile
	for path, src := range files {
		funcs, skeleton, _, err := parse(src)
		if err != nil {
			return nil, nil, false, err
		}
		parsed = append(parsed, parsedFile{path, funcs, skeleton})
	}
	named := map[string]bool{}
	for _, n := range names {
		named[n] = true
	}
	widen(parsed, named)
	helpers = map[string]map[int]bool{}
	for _, f := range parsed {
		for line := range strings.Lines(f.skeleton) {
			if !assignment.MatchString(line) && mentions(line, named) {
				return nil, nil, true, nil
			}
		}
		for name, fn := range f.funcs {
			switch {
			case !mentions(fn.Body, named):
			case isTest(name):
				tests = append(tests, name)
			default:
				if helpers[f.path] == nil {
					helpers[f.path] = map[int]bool{}
				}
				for l := fn.From; l <= fn.To; l++ {
					helpers[f.path][l] = true
				}
			}
		}
	}
	slices.Sort(tests)
	return tests, helpers, false, nil
}

// widen adds to named each variable that a line outside functions sets
// from a named one, until none is left, in any order.
func widen(parsed []parsedFile, named map[string]bool) {
	for grew := true; grew; {
		grew = false
		for _, f := range parsed {
			for line := range strings.Lines(f.skeleton) {
				if m := assignment.FindStringSubmatch(line); m != nil && !named[m[1]] && mentions(line, named) {
					named[m[1]], grew = true, true
				}
			}
		}
	}
}

// mentions says whether src names one of named as a word.
func mentions(src string, named map[string]bool) bool {
	for _, w := range strings.FieldsFunc(src, func(r rune) bool { return r != '_' && !unicode.IsLetter(r) && !unicode.IsDigit(r) }) {
		if named[w] {
			return true
		}
	}
	return false
}
