package toy

import "strings"

// Deleted: whether new is old with lines deleted, by toy's words (#1000),
// and the lines of old it deleted. The lines of new, without the space
// around them, must be a subsequence of old's; each is matched to the
// earliest copy left in old, so the same files always give the same lines.
func (Toy) Deleted(old, new []byte) (map[int]bool, bool) {
	was := wordLines(old)
	kept, ok := keptLines(was, wordLines(new))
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
func keptLines(was, now []wordLine) (map[int]int, bool) {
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

// wordLine is a line of a file without the space around it.
type wordLine struct {
	line int
	text string
}

// wordLines are the lines of src that have words.
func wordLines(src []byte) []wordLine {
	var lines []wordLine
	for i, text := range strings.Split(string(src), "\n") {
		if text = strings.TrimSpace(text); text != "" {
			lines = append(lines, wordLine{line: i + 1, text: text})
		}
	}
	return lines
}
