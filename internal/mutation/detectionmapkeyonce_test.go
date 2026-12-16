package mutation

// counted is mapped whose mutation runs of one function it counts: a
// selecting mutator may load the coverage map for each.
type counted struct {
	mapped
	single *int
}

func (c counted) Mutation(pkg string, funcs []string) ([]string, string) {
	if len(funcs) == 1 {
		*c.single++
	}
	return c.mapped.Mutation(pkg, funcs)
}
