package base

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// upstreamBase is git's merge base of root's HEAD with its upstream
// (#1254); "" without a repo, an upstream or a merge base.
func upstreamBase(root string) string {
	return gitOut(root, "merge-base", "HEAD", "@{upstream}")
}

// UpstreamMoved is the upstream base now, and the files upstream delivered
// when it moved from r's (#1254): those git changed between the two bases
// whose content on disk is the new base's blob, by git's object ids, named
// from root as the record's are. One gone from both counts too, and a
// rename is both names. None without a repo, an upstream or r's base. Git
// runs once for the diff and once to hash the files on disk.
func (r Record) UpstreamMoved(root string) (string, []string) {
	now := upstreamBase(root)
	raw := strings.FieldsFunc(gitOut(root, "diff", "--raw", "--no-abbrev", "--no-renames", "--relative", "-z", r.Base, now), func(c rune) bool { return c == 0 })
	blob := map[string]string{} // the new base's blob of a path; none when it is gone there
	var names, on []string
	for i := 0; i < len(raw); i += 2 {
		name, id := raw[i+1], strings.Fields(raw[i])[3]
		names = append(names, name)
		if strings.Trim(id, "0") != "" {
			blob[name] = id
		}
		if info, err := os.Stat(filepath.Join(root, name)); err == nil && info.Mode().IsRegular() { // git hashes no directory (a submodule), and fails on all
			on = append(on, name)
		}
	}
	disk := map[string]string{}
	for i, id := range strings.Fields(gitOut(root, append([]string{"hash-object", "--"}, on...)...)) {
		disk[on[i]] = id
	}
	var files []string
	for _, name := range names {
		if blob[name] == disk[name] {
			files = append(files, name)
		}
	}
	return now, files
}

// gitOut is git's trimmed output of args in root; "" when git fails: it
// writes nothing to stdout.
func gitOut(root string, args ...string) string {
	cmd := exec.Command("git", args...)
	cmd.Dir = root
	out, _ := cmd.Output()
	return strings.TrimSpace(string(out))
}
