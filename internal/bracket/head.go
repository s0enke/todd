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
