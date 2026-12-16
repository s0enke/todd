package mutation

// fileRun is a mutation run that reports the content of edited.txt in its
// tree as an escaped mutant's id.
type fileRun struct{ fingerprinted }

func (fileRun) Mutation(string, []string) ([]string, string) {
	return []string{"sh", "-c", `echo "e $(cat edited.txt)" > report`}, "report"
}
