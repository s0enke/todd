package toy

import (
	"errors"
	"slices"
	"strconv"
	"strings"

	"github.com/s0enke/todd/internal/lang"
)

// Shape is a production file's functions and the rest, its skeleton.
func (Toy) Shape(src []byte) (lang.Shape, error) {
	funcs, skeleton, _, err := parse(src)
	return lang.Shape{Skeleton: skeleton, Funcs: funcs}, err
}

// Tests are a test file's test_ functions.
func (Toy) Tests(src []byte) (map[string]string, error) {
	funcs, _, _, err := parse(src)
	tests := map[string]string{}
	for name, f := range funcs {
		if isTest(name) {
			tests[name] = f.Body
		}
	}
	return tests, err
}

// NonTests is a test file without its tests.
func (Toy) NonTests(src []byte) (string, error) {
	_, _, nonTests, err := parse(src)
	return nonTests, err
}

// parse splits toy source by toy's own grammar: a function is a line
// "name() {" up to the next line "}"; outside functions, a line starting
// with "#" is a comment, no code, as inside one (a "#" after blanks), except a first line "#toy:build ignore",
// which the runner acts on (#1410), and a line "#toy:testing" anywhere, which
// the dependency listing acts on (#1684): in a function too, it joins the
// skeleton and stays in the body. skeleton is the rest, nonTests all but
// the test_ functions. A function's layout is the line of each of its code
// lines relative to its first (#1648). A function with no "}" does not parse.
func parse(src []byte) (funcs map[string]lang.Func, skeleton, nonTests string, err error) {
	funcs, skeleton, nonTests, _, err = parseTwice(src)
	return funcs, skeleton, nonTests, err
}

// parseTwice is parse that also says whether src declares a test twice
// (#1582): funcs holds the last function of a name, as bash runs it.
func parseTwice(src []byte) (funcs map[string]lang.Func, skeleton, nonTests string, twice bool, err error) {
	funcs, skeleton, nonTests, repeated, err := parseRepeated(src)
	return funcs, skeleton, nonTests, slices.ContainsFunc(repeated, isTest), err
}

// parseRepeated is parse that also names the functions that src declares
// again (#2069): funcs lacks their earlier bodies.
func parseRepeated(src []byte) (funcs map[string]lang.Func, skeleton, nonTests string, repeated []string, err error) {
	funcs = map[string]lang.Func{}
	var name, body, layout string
	var from, n int
	for line := range strings.Lines(string(src)) {
		n++
		marker := strings.TrimSuffix(line, "\n") == "#toy:testing" // as the listing's grep -x counts it
		if name != "" {
			if marker {
				skeleton += line // a later function of its name would overwrite the body
			}
			if comment(line) && !marker { // in the body too: its place there is code (roborev 2701)
				continue
			}
			body += line
			layout += " " + strconv.Itoa(n-from)
			if line == "}\n" {
				if _, ok := funcs[name]; ok {
					repeated = append(repeated, name)
				}
				funcs[name] = lang.Func{Body: body, Layout: layout, From: from, To: n}
				if !isTest(name) {
					nonTests += body
				}
				name = ""
			}
			continue
		}
		if head, ok := strings.CutSuffix(line, "() {\n"); ok {
			name, body, layout, from = head, line, "0", n
			continue
		}
		if strings.HasPrefix(line, "#") && (n > 1 || line != "#toy:build ignore\n") && !marker {
			continue
		}
		skeleton += line
		nonTests += line
	}
	if name != "" {
		err = errors.New("toy: " + name + " has no closing }")
	}
	return funcs, skeleton, nonTests, repeated, err
}

// comment: a line inside a function whose first non-blank character is
// "#", no code (#1648).
func comment(line string) bool { return strings.HasPrefix(strings.TrimLeft(line, " \t"), "#") }

// isTest says whether the function name is a test's.
func isTest(name string) bool { return strings.HasPrefix(name, "test_") }
