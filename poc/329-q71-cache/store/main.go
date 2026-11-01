// PoC for #329: a store of mutant outcomes that grows while the runs go on,
// so a check killed partway leaves what it finished.
//
//	store <file> <mutants> <ms per run>
//
// simulates caught(): <mutants> runs, 12 at a time, each <ms> long; a run
// whose key is in the store is skipped. Prints ran=<n> reused=<n>.
//
// One record is one JSON line, appended with a single write to a file opened
// O_APPEND (one process: a mutex; several: the kernel appends each write
// whole). Load takes every line that parses; after a torn last line (a kill
// during the write) a newline goes first, so the next record stays whole.
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type record struct {
	K      string `json:"k"`
	Caught bool   `json:"caught"`
}

type store struct {
	mu    sync.Mutex
	f     *os.File
	known map[string]bool
}

func open(path string) (*store, error) {
	b, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	s := &store{known: map[string]bool{}}
	for _, line := range bytes.Split(b, []byte("\n")) {
		var r record
		if json.Unmarshal(line, &r) == nil && r.K != "" {
			s.known[r.K] = r.Caught
		}
	}
	if s.f, err = os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644); err != nil {
		return nil, err
	}
	if len(b) > 0 && b[len(b)-1] != '\n' {
		_, err = s.f.Write([]byte("\n"))
	}
	return s, err
}

func (s *store) get(k string) (caught, ok bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	caught, ok = s.known[k]
	return caught, ok
}

func (s *store) put(k string, caught bool) error {
	line, _ := json.Marshal(record{k, caught})
	s.mu.Lock()
	defer s.mu.Unlock()
	s.known[k] = caught
	_, err := s.f.Write(append(line, '\n'))
	return err
}

// key is an outcome's identity: the input files as the run saw them (path ->
// hash of content and mode, the mutant applied), the units, the test timeout
// and the exec prefix. The mutant needs no field of its own: it is in the
// files. Which files count is the open question (README).
func key(files map[string]string, units []string, timeout, exec string) string {
	h := sha256.New()
	for _, p := range slices.Sorted(maps.Keys(files)) {
		fmt.Fprintf(h, "%s\x00%s\n", p, files[p])
	}
	fmt.Fprintf(h, "units\x00%s\ntimeout\x00%s\nexec\x00%s\n", strings.Join(slices.Sorted(slices.Values(units)), "\x00"), timeout, exec)
	return hex.EncodeToString(h.Sum(nil))
}

func main() {
	n, _ := strconv.Atoi(os.Args[2])
	ms, _ := strconv.Atoi(os.Args[3])
	s, err := open(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	base := map[string]string{"go.mod": "a1", "calc.go": "b2", "calc_test.go": "c3"}
	var ran, reused atomic.Int64
	slots := make(chan struct{}, 12)
	var wg sync.WaitGroup
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			files := maps.Clone(base)
			files["calc.go"] = "mutant-" + strconv.Itoa(i) // calc.go with mutant i applied
			k := key(files, []string{"example.com/calc TestAdd"}, "15m", "remote.sh")
			if _, ok := s.get(k); ok {
				reused.Add(1)
				return
			}
			slots <- struct{}{}
			time.Sleep(time.Duration(ms) * time.Millisecond) // the run
			<-slots
			if err := s.put(k, i%3 != 0); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			ran.Add(1)
		}()
	}
	wg.Wait()
	fmt.Printf("ran=%d reused=%d\n", ran.Load(), reused.Load())
}
