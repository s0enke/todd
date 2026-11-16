package toy

import (
	"strings"

	"github.com/s0enke/todd/internal/lang"
)

// Shape is a production file's functions and the rest, its skeleton.
func (Toy) Shape(src []byte) (lang.Shape, error) {
	funcs, skeleton, _ := parse(src)
	return lang.Shape{Skeleton: skeleton, Funcs: funcs}, nil
}

// Tests are a test file's test_ functions.
func (Toy) Tests(src []byte) (map[string]string, error) {
	funcs, _, _ := parse(src)
	tests := map[string]string{}
	for name, f := range funcs {
		if isTest(name) {
			tests[name] = f.Body
		}
	}
	return tests, nil
}

// NonTests is a test file without its tests.
func (Toy) NonTests(src []byte) (string, error) {
	_, _, nonTests := parse(src)
	return nonTests, nil
}

// parse splits toy source by toy's own grammar: a function is a line
// "name() {" up to the next line "}". skeleton is the rest, nonTests all
// but the test_ functions.
func parse(src []byte) (funcs map[string]lang.Func, skeleton, nonTests string) {
	funcs = map[string]lang.Func{}
	var name, body string
	var from, n int
	for line := range strings.Lines(string(src)) {
		n++
		if name != "" {
			body += line
			if line == "}\n" {
				funcs[name] = lang.Func{Body: body, From: from, To: n}
				if !isTest(name) {
					nonTests += body
				}
				name = ""
			}
			continue
		}
		if head, ok := strings.CutSuffix(line, "() {\n"); ok {
			name, body, from = head, line, n
			continue
		}
		skeleton += line
		nonTests += line
	}
	return funcs, skeleton, nonTests
}

// isTest says whether the function name is a test's.
func isTest(name string) bool { return strings.HasPrefix(name, "test_") }
