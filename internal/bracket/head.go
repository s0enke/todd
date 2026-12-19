package bracket

import (
	"bytes"
	"os/exec"
	"path/filepath"
)

// AtHead says whether content is the content of path, relative to root, in
// HEAD of the repo at root (#1575): git gives HEAD's blob there, and its
// bytes are content's. No filter runs, so one in .gitattributes makes no
// other content equal (roborev 1774). The index does not count. A path HEAD
// lacks, a repo with no commit or no repo is not: git gives no blob.
// Without git there is no answer, so it is not either. cycle.Rev.File reads
// the same blob with git show and differs on a path that is a dir at HEAD:
// git show gives the tree's listing, cat-file blob none, so the listing is
// not HEAD's content (#1635).
func AtHead(root, path string, content []byte) bool {
	head, err := exec.Command("git", "-C", root, "cat-file", "blob", "HEAD:./"+filepath.ToSlash(path)).Output()
	return err == nil && bytes.Equal(head, content)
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
