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
	kept, ok := keptLines(was, tokenLines(new))
	if !ok {
		return nil, false
	}
	deleted := map[int]bool{}
	for _, l := range was {
		if _, k := kept[l.line]; !k {
			deleted[l.line] = true
		}
	}
	return deleted, true
}

// keptLines matches each line of now to the earliest copy left in was:
// each line of was it kept with its line in now, or not ok if now is no
// subsequence of was.
func keptLines(was, now []tokenLine) (map[int]int, bool) {
	kept := map[int]int{}
	i := 0
	for _, l := range now {
		for i < len(was) && was[i].text != l.text {
			i++
		}
		if i == len(was) {
			return nil, false
		}
		kept[was[i].line] = l.line
		i++
	}
	return kept, true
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
