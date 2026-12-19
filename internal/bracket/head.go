package bracket

import (
	"bytes"
	"os/exec"
	"path/filepath"
)

// AtHead says whether content is the content of path, relative to root, in
// HEAD of the repo at root (#1575): git hashes content as a blob at path,
// its filters applied, and names HEAD's blob there. The index does not
// count. A path HEAD lacks, a repo with no commit or no repo is not: git
// names no blob. Without git there is no answer, so it is not either.
func AtHead(root, path string, content []byte) bool {
	head, _ := exec.Command("git", "-C", root, "rev-parse", "--verify", "-q", "HEAD:./"+filepath.ToSlash(path)).Output() // none: empty
	hash := exec.Command("git", "-C", root, "hash-object", "--stdin", "--path", filepath.ToSlash(path))
	hash.Stdin = bytes.NewReader(content)
	got, _ := hash.Output()
	return len(head) != 0 && bytes.Equal(got, head)
}

// OffHead names the files, relative to root and slash-separated, that
// git checkout HEAD -- would put back (#1575): content on disk that differs
// from HEAD, staged or not, or deleted since. A file new since HEAD is not
// one; without a repo or a commit there are none.
func OffHead(root string) []string {
	out, _ := exec.Command("git", "-C", root, "diff", "--name-only", "--relative", "--no-renames", "--diff-filter=a", "-z", "HEAD", "--").Output()
	var files []string
	for f := range bytes.SplitSeq(out, []byte{0}) {
		if len(f) > 0 {
			files = append(files, string(f))
		}
	}
	return files
}
