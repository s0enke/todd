#!/bin/sh
# Fake-clock spike: internal/runner suite time on main vs the spike, then
# hand mutants against both trees.
export GOMODCACHE=/go/pkg/mod GOFLAGS=-mod=readonly CGO_ENABLED=0 TODD_EXEC=
for v in main spike; do mkdir -p /tmp/$v && tar -C /w/$v --exclude=.git -cf - . | tar -C /tmp/$v -xf -; done
cat > /tmp/sum.go <<'X'
//go:build ignore

package main

import ("bufio";"encoding/json";"fmt";"os";"sort")

func main() {
	type ev struct{ Action, Test string; Elapsed float64 }
	el := map[string]float64{}
	pkg := 0.0
	fails := 0
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(make([]byte, 1<<20), 1<<24)
	for sc.Scan() {
		var e ev
		if json.Unmarshal(sc.Bytes(), &e) != nil { continue }
		if e.Action == "fail" && e.Test != "" { fails++ }
		if e.Action != "pass" && e.Action != "fail" { continue }
		if e.Test == "" { pkg = e.Elapsed; continue }
		el[e.Test] = e.Elapsed
	}
	tot := 0.0
	var ks []string
	for k, v := range el { tot += v; ks = append(ks, k) }
	sort.Slice(ks, func(i, j int) bool { return el[ks[i]] > el[ks[j]] })
	fmt.Printf("package wall %.2f s, test sum %.2f s, %d tests, %d failed\n", pkg, tot, len(el), fails)
	for _, k := range ks[:8] { fmt.Printf("  %.2f %s\n", el[k], k) }
}
X
for v in main spike; do
	cd /tmp/$v
	go test -c -o /tmp/$v.test ./internal/runner >/dev/null || { echo "$v: no build"; continue; }
	for i in 1 2; do
		echo "== $v run $i"
		go test -json -count=1 ./internal/runner 2>&1 | GOFLAGS= go run /tmp/sum.go
	done
done
echo "== hand mutants"
for v in main spike; do
	cd /tmp/$v
	cp internal/runner/run.go /tmp/run.go.orig; cp internal/runner/exec.go /tmp/exec.go.orig
	sed -i 's/^\tAlone\.Lock()$/\t_ = 0/; s/^\tdefer Alone\.Unlock()$/\t_ = 0/' internal/runner/run.go
	printf "%s no Alone.Lock: " $v; go test -count=1 -run '^(TestAllTestsRunAlone|TestConfirmRunsAlone)$' ./internal/runner 2>&1 | grep -E "^(--- FAIL|ok|FAIL)" | tr '\n' ' '; echo
	cp /tmp/run.go.orig internal/runner/run.go
	sed -i 's/^\t\treturn nil, 0, true, nil$/\t\treturn nil, 0, false, nil/' internal/runner/exec.go
	printf "%s timedOut false: " $v; go test -count=1 -run '^(TestNamedResultTimeoutAndStartFailure|TestRunTestsKilledAtTimeoutIsTimeout|TestCoverageMapTimedOutIsProblem)$' ./internal/runner 2>&1 | grep -E "^(--- FAIL|ok|FAIL)" | tr '\n' ' '; echo
	cp /tmp/exec.go.orig internal/runner/exec.go
done
echo "== done"
