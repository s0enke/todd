package git

import "os/exec"

func Show(base string, name string, root string) []byte {
	show := exec.Command("git", "show", base+":./"+name) // from root, not the repo's top
	show.Dir = root
	head, _ := show.Output()
	return head
}
