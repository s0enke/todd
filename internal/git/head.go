package git

import (
	"bytes"
	"strconv"
	"strings"
)

// AtHead says whether content is the content of path, relative to root, in
// HEAD of the repo at root (#1575): git gives HEAD's blob there, and its
// bytes are content's. No filter runs, so one in .gitattributes makes no
// other content equal (roborev 1774). The index does not count. A path HEAD
// lacks, a repo with no commit or no repo is not: git gives no blob.
// Without git there is no answer, so it is not either. A path that is a dir
// at HEAD has no blob, so the tree's listing is not HEAD's content (#1635).
func AtHead(root, path string, content []byte) bool {
	head, err := Show("HEAD", path, root)
	return err == nil && bytes.Equal(head, content)
}

// OffHead are the files under root, relative to it, that a checkout of HEAD
// puts back: changed since, staged or not, or deleted. None without a
// commit or a repo.
func (Adapter) OffHead(root string) []string { return OffHead(root) }

// OffHead names the files, relative to root and slash-separated, that
// git checkout HEAD -- would put back (#1575): content on disk that differs
// from HEAD, staged or not, or deleted since. A file new since HEAD is not
// one; without a repo or a commit there are none.
func OffHead(root string) []string {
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
