package cached

import "github.com/s0enke/todd/internal/covcache"

func CopyHead(root string, dir string) {
	if head, ok := covcache.LoadHead(root); ok {
		_ = covcache.SaveHead(dir, head)
	}
}

func HeadAsLatest(root string, base string) {
	if head, ok := covcache.LoadHead(root); ok {
		_ = covcache.Save(base, head)
	}
}
