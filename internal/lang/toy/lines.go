package toy

import (
	"maps"
	"slices"
	"strings"

	"github.com/s0enke/todd/internal/lang"
)

// ChangedFuncs names the functions of src that hold a changed line, or nil
// for the whole package: a change outside any function.
func (Toy) ChangedFuncs(src []byte, changed map[int]bool) ([]string, error) {
	shape, _ := Toy{}.Shape(src) // unparsed: the functions it closes
	funcs := shape.Funcs
	names := map[string]bool{}
	for l := range changed {
		name, ok := funcAt(funcs, l)
		if !ok {
			return nil, nil
		}
		names[name] = true
	}
	return slices.Sorted(maps.Keys(names)), nil
}

// funcAt is the function whose lines hold line l.
func funcAt(funcs map[string]lang.Func, l int) (string, bool) {
	for name, f := range funcs {
		if f.From <= l && l <= f.To {
			return name, true
		}
	}
	return "", false
}

// StatementLines maps each body line of a function to the line bash's
// trace numbers its statement by (#260, #782): in toy, each line is a
// statement of its own, but an else belongs to its if, which decides to
// run it. A one-line if opens nothing. A case's pattern lines, its ;;
// lines and its esac are no statements: the trace never numbers them
// (#874), nor a comment line (#1648).
func (Toy) StatementLines(src []byte) (map[int]int, error) {
	shape, _ := Toy{}.Shape(src) // unparsed: the functions it closes
	funcs := shape.Funcs
	srcLines := strings.Split(string(src), "\n")
	lines := map[int]int{}
	for _, f := range funcs {
		var ifs []int    // the lines of the ifs open here
		var cases []bool // the cases open here: a pattern comes next
		for i, text := range srcLines[f.From : f.To-1] {
			l := f.From + 1 + i
			if comment(text) { // no statement (#1648)
				continue
			}
			lines[l] = l
			switch word := strings.TrimSpace(text); {
			case strings.HasPrefix(word, "if ") && !strings.HasSuffix(word, "fi"):
				ifs = append(ifs, l)
			case word == "fi" && len(ifs) > 0:
				ifs = ifs[:len(ifs)-1]
			case word == "else" && len(ifs) > 0:
				lines[l] = ifs[len(ifs)-1]
			case strings.HasPrefix(word, "case "):
				cases = append(cases, true)
			case word == "esac" && len(cases) > 0:
				delete(lines, l)
				cases = cases[:len(cases)-1]
			case word == ";;" && len(cases) > 0:
				delete(lines, l)
				cases[len(cases)-1] = true
			case len(cases) > 0 && cases[len(cases)-1] && strings.HasSuffix(word, ")"):
				delete(lines, l)
				cases[len(cases)-1] = false
			case len(cases) > 0:
				cases[len(cases)-1] = strings.HasSuffix(word, ";;")
			}
		}
	}
	return lines, nil
}
