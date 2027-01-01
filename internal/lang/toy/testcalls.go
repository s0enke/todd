package toy

import (
	"encoding/base64"
	"fmt"
	"maps"
	"path/filepath"
	"strings"

	"github.com/s0enke/todd/internal/lang"
)

// TestCallsCommand prints the content of each .toy file as a record
// "content<tab>file<tab>base64", then the records of DepsCommand (#2069).
func (t Toy) TestCallsCommand([]string) []string {
	return []string{"bash", "-c", `shopt -s globstar nullglob
for f in **/*.toy; do printf 'content\t%s\t%s\n' "$f" "$(base64 < "$f" | tr -d '\n')"; done
` + t.DepsCommand()[2]}
}

// ParseTestCalls reads the functions that each test could call (#2069): those
// that its body names as a word, or the code outside functions of a file that
// its test file sources, also through other files, and those that these name in
// turn. A dir is absent if one of these files is not there, does not parse,
// defines a function twice (its shape has the last body only, and code between
// the two runs the first), or runs a toy file in another way (runsFile).
// An output with a record that lacks a field gives an error. One that ends
// between two records is not seen: the exit code of the command tells that.
// Not seen: a name, of a function or of a file, that a test puts together as
// it runs, and a function in a form that parse does not read as one.
func (t Toy) ParseTestCalls(dirs []string, stdout []byte) (map[string]map[string]map[lang.Function]bool, error) {
	project := sourced{files: map[string]parsedFile{}, sources: map[string][]string{}}
	for line := range strings.Lines(string(stdout)) {
		fields := strings.Split(strings.TrimSuffix(line, "\n"), "\t")
		if (fields[0] == "content" || fields[0] == "sources") && len(fields) != 3 {
			return nil, fmt.Errorf("toy: no whole record: %q", line)
		}
		switch fields[0] {
		case "content":
			src, err := base64.StdEncoding.DecodeString(fields[2])
			if err != nil {
				return nil, fmt.Errorf("toy: the content of %s: %w", fields[1], err)
			}
			if funcs, skeleton, _, repeated, err := parseRepeated(src); err == nil && len(repeated) == 0 {
				project.files[fields[1]] = parsedFile{funcs: funcs, skeleton: skeleton}
			}
		case "sources":
			project.sources[fields[1]] = append(project.sources[fields[1]], fields[2])
		}
	}
	tests, err := t.BuiltTestFiles(stdout)
	out := map[string]map[string]map[lang.Function]bool{}
	for _, dir := range dirs {
		out[dir] = map[string]map[lang.Function]bool{}
	}
	for file := range tests {
		funcs, top, known := project.from(file)
		if calls, asked := out[filepath.Dir(file)]; !known {
			delete(out, filepath.Dir(file))
		} else if asked {
			for name, f := range project.files[file].funcs {
				if isTest(name) {
					could := map[lang.Function]bool{}
					addCalls(could, funcs, top+f.Body)
					delete(could, lang.Function{File: file, Name: name}) // its own first line names it
					maps.Copy(could, calls[name])                        // a test of this name in another file
					calls[name] = could
				}
			}
		}
	}
	return out, err
}

// ListsTest: a test function (#2069), the one kind of test toy has.
func (Toy) ListsTest(name string) bool { return isTest(name) }

// sourced are the project's files by path, and the files that each sources.
type sourced struct {
	files   map[string]parsedFile
	sources map[string][]string
}

// from are the bodies of the functions, and the code outside functions, of
// file and of each file it sources, also through other files; known: all of
// these files are there, and none runs a toy file in another way.
func (s sourced) from(file string) (funcs map[lang.Function]string, top string, known bool) {
	funcs, known = map[lang.Function]string{}, true
	seen := map[string]bool{}
	var add func(path string)
	add = func(path string) {
		seen[path] = true
		f, ok := s.files[path]
		if !ok || f.runsFile() {
			known = false
		}
		top += f.skeleton + "\n" // its last line can lack one
		for name, fn := range f.funcs {
			funcs[lang.Function{File: path, Name: name}] = fn.Body
		}
		for _, next := range s.sources[path] {
			if !seen[next] {
				add(next)
			}
		}
	}
	add(file)
	return funcs, top, known
}

// runsFile: f names a toy file in a function, or outside on a line that does
// more than source it. DepsCommand gives no sources record for such a file.
func (f parsedFile) runsFile() bool {
	for line := range strings.Lines(f.skeleton) {
		if !sourceLine.MatchString(line) && strings.Contains(line, ".toy") {
			return true
		}
	}
	for _, fn := range f.funcs {
		if strings.Contains(fn.Body, ".toy") {
			return true
		}
	}
	return false
}

// addCalls adds to could each function of funcs that src names as a word, and
// those that its body names in turn.
func addCalls(could map[lang.Function]bool, funcs map[lang.Function]string, src string) {
	for f, body := range funcs {
		if !could[f] && mentions(src, map[string]bool{f.Name: true}) {
			could[f] = true
			addCalls(could, funcs, body)
		}
	}
}
