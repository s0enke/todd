package git

// lsFiles are the lsFiles of root that git tracks or does not ignore, as git
// ls-lsFiles -z gives them: NUL-separated and relative to root. Outside a
// repository git fails, and so does lsFiles.
func lsFiles(root string) ([]byte, error) {
	out, err := command(root, "ls-files", "--cached", "--others", "--exclude-standard", "-z").Output()
	return out, err
}
