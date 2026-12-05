package golang

import (
	"go/scanner"
	"go/token"
)

// Deleted: whether new is old with lines deleted, by Go's tokens (#1000),
// and the lines of old it deleted. The lines of new, as tokens without
// comments, must be a subsequence of old's; each is matched to the earliest
// copy left in old, so the same files always give the same lines.
func (Go) Deleted(old, new []byte) (map[int]bool, bool) {
	was := tokenLines(old)
	deleted := map[int]bool{}
	i := 0
	for _, l := range tokenLines(new) {
		for i < len(was) && was[i].text != l.text {
			deleted[was[i].line] = true
			i++
		}
		if i == len(was) {
			return nil, false
		}
		i++
	}
	for ; i < len(was); i++ {
		deleted[was[i].line] = true
	}
	return deleted, true
}

// tokenLine is a line of a file as its tokens.
type tokenLine struct {
	line int
	text string
}

// tokenLines are the lines of src that have tokens, comments dropped.
func tokenLines(src []byte) []tokenLine {
	fset := token.NewFileSet()
	f := fset.AddFile("", fset.Base(), len(src))
	var s scanner.Scanner
	s.Init(f, src, nil, 0)
	var lines []tokenLine
	for pos, tok, lit := s.Scan(); tok != token.EOF; pos, tok, lit = s.Scan() {
		n := f.Line(pos)
		if len(lines) == 0 || lines[len(lines)-1].line != n {
			lines = append(lines, tokenLine{line: n})
		}
		lines[len(lines)-1].text += tok.String() + lit
	}
	return lines
}
