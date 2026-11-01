// PoC for #329, part 3: github.com/rogpeppe/go-internal/cache (an exported
// copy of Go's build cache) as todd's outcome store.
//
//	gocache mutants <dir> <mutants> <ms>   simulated caught(), 12 at a time
//	gocache twophase <dir>                 two-phase lookup across tree versions
//	gocache damage <dir>                   a damaged entry reads as a miss
package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/rogpeppe/go-internal/cache"
)

func open(dir string) *cache.Cache {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		die(err)
	}
	c, err := cache.Open(dir)
	if err != nil {
		die(err)
	}
	return c
}

func die(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}

// id hashes parts into an action id.
func id(parts ...string) cache.ActionID {
	h := sha256.New()
	for _, p := range parts {
		fmt.Fprintf(h, "%d:%s", len(p), p)
	}
	return cache.ActionID(h.Sum(nil))
}

func mutants(dir string, n, ms int) {
	c := open(dir)
	var ran, reused atomic.Int64
	slots := make(chan struct{}, 12)
	var wg sync.WaitGroup
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			k := id("outcome", "tree-with-mutant-"+strconv.Itoa(i), "example.com/calc TestAdd", "15m")
			if _, _, err := c.GetBytes(k); err == nil {
				reused.Add(1)
				return
			}
			slots <- struct{}{}
			time.Sleep(time.Duration(ms) * time.Millisecond) // the run
			<-slots
			if err := c.PutBytes(k, []byte(strconv.FormatBool(i%3 != 0))); err != nil {
				die(err)
			}
			ran.Add(1)
		}()
	}
	wg.Wait()
	fmt.Printf("ran=%d reused=%d\n", ran.Load(), reused.Load())
}

// The two-phase lookup (Go's test cache, BuildXL): phase 1 maps the unit
// and its own source to the inputs it had last time; phase 2 keys the
// outcome by those inputs' hashes as they are now.
type tree map[string]string // path -> content hash

func lookup(c *cache.Cache, unit string, t tree, run func() (inputs []string, outcome string)) (outcome string, hit bool) {
	p1 := id("inputs", unit, t[unit+"_test.go"])
	if b, _, err := c.GetBytes(p1); err == nil {
		var inputs []string
		_ = json.Unmarshal(b, &inputs)
		if b, _, err := c.GetBytes(p2(p1, inputs, t)); err == nil {
			return string(b), true
		}
	}
	inputs, outcome := run()
	b, _ := json.Marshal(inputs)
	if err := c.PutBytes(p1, b); err != nil {
		die(err)
	}
	if err := c.PutBytes(p2(p1, inputs, t), []byte(outcome)); err != nil {
		die(err)
	}
	return outcome, false
}

func p2(p1 cache.ActionID, inputs []string, t tree) cache.ActionID {
	parts := []string{"outcome", string(p1[:])}
	for _, in := range slices.Sorted(slices.Values(inputs)) {
		parts = append(parts, in, t[in])
	}
	return id(parts...)
}

func twophase(dir string) {
	c := open(dir)
	runs := 0
	unit := "calc"
	run := func() ([]string, string) { runs++; return []string{"calc.go", "go.mod"}, "caught" }
	a := tree{"calc.go": "a1", "calc_test.go": "t1", "go.mod": "m1", "README.md": "r1", "other/x.go": "x1"}
	b := tree{"calc.go": "a2", "calc_test.go": "t1", "go.mod": "m1", "README.md": "r1", "other/x.go": "x1"}
	unrelated := tree{"calc.go": "a1", "calc_test.go": "t1", "go.mod": "m1", "README.md": "r2", "other/x.go": "x2"}
	for _, step := range []struct {
		name string
		t    tree
	}{{"A (cold)", a}, {"A again", a}, {"unrelated files changed", unrelated}, {"B: an input changed", b}, {"back to A", a}, {"B again", b}} {
		_, hit := lookup(c, unit, step.t, run)
		fmt.Printf("  %-26s hit=%v runs so far=%d\n", step.name, hit, runs)
	}
}

// damage cuts every output file of the cache short and reads again.
func damage(dir string) {
	c := open(dir)
	k := id("outcome", "damaged")
	if err := c.PutBytes(k, []byte("true-and-some-padding")); err != nil {
		die(err)
	}
	_ = filepath.Walk(dir, func(p string, info os.FileInfo, err error) error {
		if err == nil && !info.IsDir() && filepath.Ext(p) == "" && len(info.Name()) > 2 && info.Name()[len(info.Name())-2:] == "-d" {
			return os.Truncate(p, 3)
		}
		return err
	})
	b, _, err := c.GetBytes(k)
	fmt.Printf("  after damage: data=%q err=%v\n", b, err)
}

func main() {
	switch os.Args[1] {
	case "mutants":
		n, _ := strconv.Atoi(os.Args[3])
		ms, _ := strconv.Atoi(os.Args[4])
		mutants(os.Args[2], n, ms)
	case "twophase":
		twophase(os.Args[2])
	case "damage":
		damage(os.Args[2])
	}
}
