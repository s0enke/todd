package base

import (
	"bytes"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf8"
)

// maxKept is the largest content of a file that is no code the record
// keeps (#1624); above it the record keeps only the hash.
const maxKept = 1 << 20

// atHead is r with the commit of root's HEAD as its Head, and with the
// content of each file of files (path -> content) that r lists only the
// hash of and whose blob at that commit is another, up to maxKept bytes
// and valid UTF-8 (#1624, roborev 2077): so the record gives the last
// green's content where git can't. The record's JSON changes any other
// byte, so other content stays hash-only. A file reached through a link
// stays hash-only too: the copy would write it through the link (roborev
// 2113). Without a commit no blob is HEAD's, so each such file is kept.
func atHead(root string, r Record, files map[string]string) Record {
	r.Head = gitOut(root, "rev-parse", "-q", "--verify", "HEAD")
	var names []string
	top, _ := filepath.EvalSymlinks(root)
	for f, content := range files {
		h, listed := r.Files[f]
		at, err := filepath.EvalSymlinks(filepath.Join(root, f))
		linked := err == nil && at != filepath.Join(top, f)
		if _, kept := r.Contents[h]; listed && !kept && len(content) <= maxKept && utf8.ValidString(content) && !linked {
			names = append(names, f)
		}
	}
	at := blobs(root, r.Head, names)
	for _, f := range names {
		if b, ok := at[f]; !ok || b != files[f] {
			r.Contents[r.Files[f]] = files[f]
		}
	}
	return r
}

// blobs are the blobs at rev of names, relative to root (path -> content),
// from one git cat-file --batch; a name git has no blob of is not in it,
// nor is one with a newline, which the batch can't ask for. None without
// rev or git, or when git fails.
func blobs(root, rev string, names []string) map[string]string {
	at := map[string]string{}
	var in strings.Builder
	var asked []string
	for _, n := range names {
		if rev != "" && !strings.Contains(n, "\n") {
			asked = append(asked, n)
			in.WriteString(rev + ":./" + n + "\n")
		}
	}
	cmd := exec.Command("git", "cat-file", "--batch")
	cmd.Dir = root
	cmd.Stdin = strings.NewReader(in.String())
	out, err := cmd.Output()
	if err != nil {
		return at // a failed batch: what came may be cut short (roborev 2083)
	}
	for n, b := range batchOut(out, asked) {
		at[n] = b
	}
	return at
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
