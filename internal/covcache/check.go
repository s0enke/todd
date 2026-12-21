package covcache

func CopyHead(root string, dir string) {
	if head, ok := LoadHead(root); ok {
		_ = SaveHead(dir, head)
	}
}

func HeadAsLatest(root string, base string) {
	if head, ok := LoadHead(root); ok {
		_ = Save(base, head)
	}
}
