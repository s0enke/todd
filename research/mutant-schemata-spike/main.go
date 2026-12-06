// Command schemata is a throwaway spike (research/mutant-schemata-spike.md):
// mutant schemata for todd's pass one.
//
//	schemata plan   -root R -pkg P -listing report.json -out D
//	schemata covmap -bin cover.test -dir R/P -out cov.json
//	schemata run    -plan D/plan.json -bin schemata.test -dir R/P -root R -pkg P -variant A|B [-cov cov.json] -t0 10s -out res.json
//	schemata repeat -bin B -dir R/P -n 20 [-env TODD_MUTANT=0] -out rep.json
package main

import (
	"flag"
	"fmt"
	"os"
	"runtime"
	"time"
)

func main() {
	fs := flag.NewFlagSet(os.Args[1], flag.ExitOnError)
	root := fs.String("root", "", "module root")
	pkg := fs.String("pkg", "", "package dir, relative to root")
	listing := fs.String("listing", "", "mutago report.json of an --exec=true run")
	out := fs.String("out", "", "output dir or file")
	bin := fs.String("bin", "", "test binary")
	dir := fs.String("dir", "", "the package dir to run tests in")
	plan := fs.String("plan", "", "plan.json")
	variant := fs.String("variant", "A", "A: all tests, B: covering tests")
	cov := fs.String("cov", "", "covmap json (variant B)")
	t0 := fs.Duration("t0", 10*time.Second, "the unmutated tests' time (variant A limit)")
	scale := fs.Float64("limit-scale", 1, "multiply every limit (to provoke timeouts)")
	workers := fs.Int("workers", runtime.GOMAXPROCS(0), "pool size")
	whole := fs.Bool("whole-if-uncovered", false, "B: a mutant on a line no block holds runs every test")
	n := fs.Int("n", 20, "repeat: runs")
	env := fs.String("env", "", "repeat: one KEY=VALUE")
	_ = fs.Parse(os.Args[2:])
	var err error
	switch os.Args[1] {
	case "plan":
		err = cmdPlan(*root, *pkg, *listing, *out, *workers)
	case "covmap":
		err = cmdCovmap(*bin, *dir, *out, *workers)
	case "run":
		err = cmdRun(*plan, *bin, *dir, *root, *pkg, *variant, *cov, *out, *workers, *t0, *scale, *whole)
	case "repeat":
		var e []string
		if *env != "" {
			e = []string{*env}
		}
		err = cmdRepeat(*bin, *dir, *out, *n, *workers, e)
	default:
		err = fmt.Errorf("unknown command %s", os.Args[1])
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
