package vcstest

import "testing"

// The in-memory adapter gives each contract row git's answer (#1666).
func TestContract(t *testing.T) {
	for _, r := range Rows {
		t.Run(r.Name, func(t *testing.T) {
			m := Memory{T: t, Top: "/repo", Paths: append(append([]string{}, r.State.Tracked...), r.State.Untracked...), NoRepo: r.State.NoRepo}
			if err := r.Check(m, "/repo"); err != nil {
				t.Error(err)
			}
		})
	}
}

// The in-memory adapter gives each Head row git's answer (#1668).
func TestHeadContract(t *testing.T) {
	for _, r := range HeadRows {
		t.Run(r.Name, func(t *testing.T) {
			m, revs := r.State.Memory(t, "/repo")
			if err := r.Check(m, "/repo", revs); err != nil {
				t.Error(err)
			}
		})
	}
}

// The in-memory adapter gives each UpstreamBase row git's answer (#1668).
func TestUpstreamBaseContract(t *testing.T) {
	for _, r := range UpstreamBaseRows {
		t.Run(r.Name, func(t *testing.T) {
			m, revs := r.State.Memory(t, "/repo")
			if err := r.Check(m, "/repo", revs); err != nil {
				t.Error(err)
			}
		})
	}
}

// The in-memory adapter gives each Files row git's answer (#1668).
func TestFilesContract(t *testing.T) {
	for _, r := range FilesRows {
		t.Run(r.Name, func(t *testing.T) {
			m, _ := r.State.Memory(t, "/repo")
			if err := r.Check(m, "/repo"); err != nil {
				t.Error(err)
			}
		})
	}
}

// The in-memory adapter gives each Delivered row git's answer (#1668).
func TestDeliveredContract(t *testing.T) {
	for _, r := range DeliveredRows {
		t.Run(r.Name, func(t *testing.T) {
			m, revs := r.State.Memory(t, "/repo")
			if err := r.Check(m, "/repo", revs); err != nil {
				t.Error(err)
			}
		})
	}
}

// The in-memory adapter gives each Blobs row git's answer (#1668).
func TestBlobsContract(t *testing.T) {
	for _, r := range BlobsRows {
		t.Run(r.Name, func(t *testing.T) {
			m, revs := r.State.Memory(t, "/repo")
			if err := r.Check(m, "/repo", revs); err != nil {
				t.Error(err)
			}
		})
	}
}
