export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd $W/repo
python3 - <<'PY'
p='internal/testrun/cached/maps.go'
s=open(p).read()
a="// Store is where the adapter keeps its maps"
b='''// Runs is the coverage run the adapter asks: the coverage of only in the
// tree of root with files set, of every unit if only is nil.
type Runs interface {
	Units(root string, files map[string]string, only []lang.Unit) testrun.MapA
}

'''
assert a in s; s=s.replace(a,b+a); open(p,'w').write(s)
p='internal/testrun/plain/mapsport.go'
s=open(p).read()
a='''// PassesStored is inner with'''
b='''// Units is the coverage of only in the tree of root with files set, of
// every unit if only is nil.
func (p PlainMaps) Units(root string, files map[string]string, only []lang.Unit) testrun.MapA {
	dir, problem := p.Copies.Of(testrun.MapQ{Root: root, Files: files})
	if problem != "" {
		return testrun.MapA{Problem: problem}
	}
	werr, timedOut, err, cov, perr := runner.CoverageUnits(p.L, p.C, only, dir)
	if err := errors.Join(werr, err, perr); err != nil || timedOut {
		return testrun.MapA{TimedOut: timedOut, Problem: "todd could not build the coverage map (" + fmt.Sprint(err) + ")"}
	}
	return testrun.MapA{Map: cov, Ran: cov.Units}
}

'''
assert a in s; s=s.replace(a,b+a)
a='''	Inner testrun.Maps
	VCS   vcs.VCS'''
b='''	Inner interface {
		Map(q testrun.MapQ) testrun.MapA
		Units(root string, files map[string]string, only []lang.Unit) testrun.MapA
	}
	VCS vcs.VCS'''
assert a in s; s=s.replace(a,b)
a='''// Copies is the one shadow copy'''
b='''func (p PassesStored) Units(root string, files map[string]string, only []lang.Unit) testrun.MapA {
	a := p.Inner.Units(root, files, only)
	if a.Problem != "" {
		return a
	}
	passed := map[lang.UnitID]bool{}
	for _, u := range a.Ran {
		if !u.Failed {
			passed[lang.UnitID{u.Package, u.Test}] = true
		}
	}
	runner.PutResults(p.VCS, p.C, files, passed, "")
	return a
}

'''
assert a in s; s=s.replace(a,b+a); open(p,'w').write(s)
PY
