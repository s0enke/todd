package toy

// DepsCommand lists the project's packages: a toy project has one, so
// there is nothing to run.
func (Toy) DepsCommand() []string { return []string{"true"} }

// ParseDeps: the one package ".", which links only itself.
func (Toy) ParseDeps([]byte) (map[string][]string, error) {
	return map[string][]string{".": {"."}}, nil
}
