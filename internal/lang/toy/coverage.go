package toy

import "strings"

// profile is where the coverage run writes the functions it counts as run.
const profile = ".todd-toy-cover"

// cover lists the functions of the production files, one per line.
const cover = `for f in *.toy; do
	case "$f" in *_test.toy) continue ;; esac
	sed -n 's/^\([A-Za-z0-9_]*\)() {$/\1/p' "$f"
done > "$1"`

// Coverage is coarse, as the coverage map is: a toy test sources the
// production files, so the tests count as running every function of them.
func (Toy) Coverage(dir string, tests []string) ([]string, string) {
	return []string{"bash", "-c", cover, "bash", profile}, profile
}

// Covered reads the profile: the functions the tests ran.
func (Toy) Covered(root, dir string, profile []byte) ([]string, error) {
	return strings.Fields(string(profile)), nil
}
