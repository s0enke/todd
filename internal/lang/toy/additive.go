package toy

import "github.com/s0enke/todd/internal/lang"

func (Toy) TestFileEdit(old, new []byte) (lang.TestFileEdit, error) {
	return lang.TestFileEdit{}, nil
}
