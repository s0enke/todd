package git

import (
	"os"
	"path/filepath"
	"strings"
)

// Delivered are the files, named from root, that git changed between the
// commits from and to whose content on disk is to's blob, by git's object
// ids (#1254). One gone from both counts too, and a rename is both names.
// None without a repo or either commit. Git runs once for the diff and
// once to hash the files on disk.
func Delivered(root string, from string, to string) []string {
	raw := strings.FieldsFunc(Out(root, "diff", "--raw", "--no-abbrev", "--no-renames", "--relative", "-z", from, to), func(c rune) bool { return c == 0 })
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
	for i, id := range strings.Fields(Out(root, append([]string{"hash-object", "--"}, on...)...)) {
		disk[on[i]] = id
	}
	var files []string
	for _, name := range names {
		if blob[name] == disk[name] {
			files = append(files, name)
		}
	}
	return files
}
