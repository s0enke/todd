package git

import (
	"bytes"
	"strconv"
	"strings"
)

// OffHead are the files under root, relative to it, that a checkout of HEAD
// puts back: changed since, staged or not, or deleted. None without a
// commit or a repo.
func (Adapter) OffHead(root string) []string {
	out, _ := command(root, "diff", "--name-only", "--relative", "--no-renames", "--diff-filter=a", "-z", "HEAD", "--").Output()
	var files []string
	for f := range bytes.SplitSeq(out, []byte{0}) {
		if len(f) > 0 {
			files = append(files, string(f))
		}
	}
	return files
}

// batchOut are the blobs of asked in out, git cat-file --batch's output for
// them in order (path -> content). Where out is cut short, the names it no
// longer holds are not in it (roborev 2077).
func batchOut(out []byte, asked []string) map[string]string {
	at := map[string]string{}
	for _, n := range asked {
		var line []byte
		line, out, _ = bytes.Cut(out, []byte("\n"))
		f := strings.Fields(string(line)) // "<oid> <type> <size>"; else "<name> missing" or the like
		if len(f) != 3 {
			continue
		}
		size, err := strconv.Atoi(f[2])
		if err != nil || size < 0 || len(out) <= size { // "<rev>:./a b missing", or cut short
			continue
		}
		if f[1] == "blob" {
			at[n] = string(out[:size])
		}
		out = out[size+1:] // the content ends with a newline
	}
	return at
}
