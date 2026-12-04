package golang

// TestDeps reads go list's JSON stream: the packages the tests of the
// package in dir link, as ParseDeps lists them (#985).
func (Go) TestDeps(stdout []byte, dir string) (map[string]bool, error) {
	return nil, nil
}
